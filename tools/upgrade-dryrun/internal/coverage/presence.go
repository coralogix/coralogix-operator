package coverage

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// The presence values of an Item. An upgrade can change what the operator does with an absent
// field, a zero value, or a second list item, while every set value stays the same: v2.0.3 lost
// `enabled: false` because its Go type dropped the zero value. So a test spec must also leave out
// each optional field, set each scalar to its zero value, and give each list two items, where the
// CRD allows it.
const (
	Absent = "(absent)"
	Zero   = "(zero)"
	Many   = "(2+ items)"
)

// PresenceItems lists, below the spec schema, each optional field that a spec can leave out, each
// scalar whose zero value the schema allows, and each list that can hold two items.
func PresenceItems(specSchema map[string]any) []Item {
	var out []Item
	walkPresence("", specSchema, &out)
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out
}

func walkPresence(path string, node map[string]any, out *[]Item) {
	properties, _ := node["properties"].(map[string]any)
	required := map[string]bool{}
	if list, ok := node["required"].([]any); ok {
		for _, name := range list {
			required[fmt.Sprint(name)] = true
		}
	}
	for name, raw := range properties {
		child, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		childPath := join(path, name)
		if !required[name] {
			*out = append(*out, Item{Path: childPath, Value: Absent})
		}
		if zero, ok := ZeroValue(child); ok && !isReference(path) {
			*out = append(*out, Item{Path: childPath, Value: Zero, Enum: zero})
		}
		if child["type"] == "array" {
			if maxItems, found := number(child["maxItems"]); !found || maxItems >= 2 {
				*out = append(*out, Item{Path: childPath, Value: Many})
			}
		}
		walkPresenceInside(childPath, child, out)
	}
}

// referenceObjects are the objects that name another object, by its custom resource or by its id
// or name in the API. An empty name or id in them names no object: the operator fails the Alert,
// as it must, so a variant with it tests only a user error, and the CRD of some versions rejects it.
var referenceObjects = map[string]bool{"resourceRef": true, "backendRef": true}

// isReference tells whether the object at path is a reference.
func isReference(path string) bool {
	return referenceObjects[path[strings.LastIndex(path, ".")+1:]]
}

// walkPresenceInside walks the object, the list items, or the map values of a field.
func walkPresenceInside(path string, node map[string]any, out *[]Item) {
	if _, ok := node["properties"].(map[string]any); ok {
		walkPresence(path, node, out)
	}
	if items, ok := node["items"].(map[string]any); ok {
		walkPresenceInside(path+"[]", items, out)
	}
	if values, ok := node["additionalProperties"].(map[string]any); ok {
		walkPresenceInside(join(path, "*"), values, out)
	}
}

// ZeroValue returns the zero value of a scalar schema, when the schema allows it: false, 0, or "".
// An enum counts its values already, so it has no zero item.
func ZeroValue(node map[string]any) (any, bool) {
	if _, isEnum := node["enum"]; isEnum {
		return nil, false
	}
	if isTrue(node["x-kubernetes-int-or-string"]) {
		return nil, false // a Quantity: "0" and 0 are one value, which the field items cover
	}
	switch node["type"] {
	case "boolean":
		return false, true
	case "integer", "number":
		if minimum, found := number(node["minimum"]); found && minimum > 0 {
			return nil, false
		}
		if maximum, found := number(node["maximum"]); found && maximum < 0 {
			return nil, false
		}
		if isTrue(node["exclusiveMinimum"]) || isTrue(node["exclusiveMaximum"]) {
			return nil, false
		}
		return 0, true
	case "string":
		if minLength, found := number(node["minLength"]); found && minLength > 0 {
			return nil, false
		}
		if _, found := node["format"]; found {
			return nil, false
		}
		if pattern, ok := node["pattern"].(string); ok {
			re, err := regexp.Compile(pattern)
			if err != nil || !re.MatchString("") {
				return nil, false
			}
		}
		return "", true
	}
	return nil, false
}

func number(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case int64:
		return float64(v), true
	case int:
		return float64(v), true
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	}
	return 0, false
}

// AddPresence records the presence values of a spec: the fields of the schema that each object of
// the spec leaves out, the scalars that hold their zero value, and the lists with two or more
// items.
func (s Set) AddPresence(spec map[string]any, specSchema map[string]any) {
	s.presence("", spec, specSchema)
}

func (s Set) presence(path string, value any, node map[string]any) {
	switch v := value.(type) {
	case map[string]any:
		if properties, ok := node["properties"].(map[string]any); ok {
			for name, raw := range properties {
				child, _ := raw.(map[string]any)
				item, set := v[name]
				if !set {
					s[Item{Path: join(path, name), Value: Absent}] = true
					continue
				}
				s.presence(join(path, name), item, child)
			}
		}
		if values, ok := node["additionalProperties"].(map[string]any); ok {
			for _, item := range v {
				s.presence(join(path, "*"), item, values)
			}
		}
	case []any:
		if len(v) >= 2 {
			s[Item{Path: path, Value: Many}] = true
		}
		items, _ := node["items"].(map[string]any)
		for _, item := range v {
			s.presence(path+"[]", item, items)
		}
	default:
		if zero, ok := ZeroValue(node); ok && fmt.Sprint(zero) == fmt.Sprint(v) {
			s[Item{Path: path, Value: Zero}] = true
		}
	}
}

// MissingIn returns the fields, enum values, and presence items of the spec schema that no Alert
// spec sets.
func MissingIn(specs []map[string]any, specSchema map[string]any) []Item {
	set := Set{}
	for _, spec := range specs {
		set.Add(spec)
		set.AddPresence(spec, specSchema)
	}
	return set.Missing(append(Items(specSchema), PresenceItems(specSchema)...))
}

// isTrue reports whether a schema keyword is the boolean true.
func isTrue(v any) bool {
	b, ok := v.(bool)
	return ok && b
}
