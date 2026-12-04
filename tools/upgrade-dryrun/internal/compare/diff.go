// Package compare pairs the writes of two phases and finds the fields that changed.
package compare

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// The kinds of a field change.
const (
	KindChanged = "changed" // both sides have the field, with different values
	KindAdded   = "added"   // only the new request has the field
	KindRemoved = "removed" // only the old request has the field
	KindOrder   = "order"   // a list has the same items in another order
)

// RequestPath is the path of the change of the method or the path of a request.
const RequestPath = "(request)"

// Change is one field that differs between two request bodies. Before and After are JSON values;
// nil means that the field is absent on that side (a JSON null is the text "null").
type Change struct {
	Path   string          `json:"path"`
	Kind   string          `json:"kind"`
	Before json.RawMessage `json:"before,omitempty"`
	After  json.RawMessage `json:"after,omitempty"`
	// Expected says why the change is no finding, such as a field that is new in the API. Empty for
	// an unexpected change.
	Expected string `json:"expected,omitempty"`
}

// Diff compares two JSON bodies field by field.
//
//   - An absent field, null, "", [], {}, and false are all different values.
//   - Lists are compared in order. A list with the same items in another order is one change of
//     kind "order"; other lists are compared item by item.
func Diff(before, after []byte) ([]Change, error) {
	var a, b any
	if err := decode(before, &a); err != nil {
		return nil, fmt.Errorf("decode the old body: %w", err)
	}
	if err := decode(after, &b); err != nil {
		return nil, fmt.Errorf("decode the new body: %w", err)
	}
	var changes []Change
	walk("", a, b, len(before) > 0, len(after) > 0, &changes)
	return changes, nil
}

// RequestDiff compares two request bodies as the API reads them: a null or an empty list is the
// same as an absent field. The API decodes JSON into protobuf, where a null leaves a field unset,
// and a list has no presence, so an empty list is no list. An empty object stays: it can select a
// oneOf arm.
func RequestDiff(before, after []byte) ([]Change, error) {
	var a, b any
	if err := decode(before, &a); err != nil {
		return nil, fmt.Errorf("decode the old body: %w", err)
	}
	if err := decode(after, &b); err != nil {
		return nil, fmt.Errorf("decode the new body: %w", err)
	}
	var changes []Change
	walk("", dropUnset(a), dropUnset(b), len(before) > 0, len(after) > 0, &changes)
	return changes, nil
}

// dropUnset removes each object key whose value is null or an empty list, at any depth. List items
// stay, so the length of a list does not change.
func dropUnset(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			if list, isList := item.([]any); item == nil || (isList && len(list) == 0) {
				continue
			}
			out[key] = dropUnset(item)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = dropUnset(item)
		}
		return out
	}
	return value
}

// decode keeps each number as its JSON text, so 1 and 1.0, or a large id that a float64 would
// round, are different values.
func decode(data []byte, out *any) error {
	if len(data) == 0 {
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	return d.Decode(out)
}

func walk(path string, a, b any, hasA, hasB bool, out *[]Change) {
	switch {
	case !hasA && !hasB:
		return
	case !hasA:
		*out = append(*out, Change{Path: path, Kind: KindAdded, After: encode(b)})
		return
	case !hasB:
		*out = append(*out, Change{Path: path, Kind: KindRemoved, Before: encode(a)})
		return
	}

	mapA, isMapA := a.(map[string]any)
	mapB, isMapB := b.(map[string]any)
	if isMapA && isMapB {
		for _, key := range unionKeys(mapA, mapB) {
			valueA, inA := mapA[key]
			valueB, inB := mapB[key]
			walk(join(path, key), valueA, valueB, inA, inB, out)
		}
		return
	}

	listA, isListA := a.([]any)
	listB, isListB := b.([]any)
	if isListA && isListB {
		if reflect.DeepEqual(listA, listB) {
			return
		}
		if sameItems(listA, listB) {
			*out = append(*out, Change{Path: path, Kind: KindOrder, Before: encode(a), After: encode(b)})
			return
		}
		for i := 0; i < max(len(listA), len(listB)); i++ {
			var itemA, itemB any
			if i < len(listA) {
				itemA = listA[i]
			}
			if i < len(listB) {
				itemB = listB[i]
			}
			walk(fmt.Sprintf("%s[%d]", path, i), itemA, itemB, i < len(listA), i < len(listB), out)
		}
		return
	}

	if !reflect.DeepEqual(a, b) {
		*out = append(*out, Change{Path: path, Kind: KindChanged, Before: encode(a), After: encode(b)})
	}
}

func unionKeys(a, b map[string]any) []string {
	var keys []string
	for key := range a {
		keys = append(keys, key)
	}
	for key := range b {
		if _, found := a[key]; !found {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

// sameItems tells whether two lists of the same length hold the same items, in any order.
func sameItems(a, b []any) bool {
	if len(a) != len(b) {
		return false
	}
	itemsA := make([]string, len(a))
	itemsB := make([]string, len(b))
	for i := range a {
		itemsA[i] = string(encode(a[i]))
		itemsB[i] = string(encode(b[i]))
	}
	sort.Strings(itemsA)
	sort.Strings(itemsB)
	return reflect.DeepEqual(itemsA, itemsB)
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

// encode returns the JSON text of a decoded value. Map keys come out sorted.
func encode(value any) json.RawMessage {
	data, err := json.Marshal(value)
	if err != nil {
		return json.RawMessage(`"<unprintable>"`)
	}
	return data
}

// Canonical returns the JSON text of a body with sorted keys, so equal bodies compare equal.
func Canonical(body []byte) string {
	var value any
	if decode(body, &value) != nil {
		return string(body)
	}
	return string(encode(value))
}

// Format returns a short text of a JSON value for the report: "(absent)" for nil, and at most
// limit characters.
func Format(value json.RawMessage, limit int) string {
	if value == nil {
		return "(absent)"
	}
	text := strings.TrimSpace(string(value))
	runes := []rune(text)
	if len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return text
}
