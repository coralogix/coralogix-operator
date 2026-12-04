// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package itemids keeps the server ids of list items across an Update.
//
// Some APIs make an id for each item of a list, and make a new one for each item that an Update
// sends without it. The custom resource holds no ids, so an Update on every reconcile interval would
// replace every id, and whatever refers to an item would lose it. Keep reads the stored resource
// and writes the stored id into each item that has none. It matches an item to a stored item by
// the values of fields that identify it, such as a label. An item that the API does not know yet
// keeps no id, so the API makes one. Running Keep again on the same input gives the same body.
//
// Keep works on the JSON form of the request and of the stored resource, with API property names,
// so the generated code does not need the Go names of every list on the way.
package itemids

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Rule describes one list.
type Rule struct {
	// List is the dotted path of the list in the stored resource, as API properties:
	// caseLifecycle.codes.
	List string
	// Request is the dotted path of the list in the request, when the Update body names it
	// differently than the resource does. Empty means List.
	Request string
	// ID is the property of an item that holds its id.
	ID string
	// MatchBy are the dotted paths, inside an item, of the values that identify it: label.key.
	MatchBy []string
}

// requestList is the path of the list of the rule in the request.
func (r Rule) requestList() string {
	if r.Request != "" {
		return r.Request
	}
	return r.List
}

// requestResource returns the object of the request that holds the resource: the request itself, or
// the object at requestAt when the API wraps the resource in the request. It is nil when the request
// has no such object.
func requestResource(request map[string]any, requestAt string) map[string]any {
	if requestAt == "" {
		return request
	}
	inner, _ := lookup(request, requestAt).(map[string]any)
	return inner
}

// Needed reports whether a list of the rules has an item in body. A body without an item has no id
// to keep, so the stored resource is not worth reading. requestAt is the dotted path of the resource
// inside body, empty when body is the resource.
func Needed(body any, requestAt string, rules []Rule) (bool, error) {
	request, err := toMap(body)
	if err != nil {
		return false, fmt.Errorf("reading the request: %w", err)
	}
	resource := requestResource(request, requestAt)
	for _, rule := range rules {
		if items, ok := lookup(resource, rule.requestList()).([]any); ok && len(items) > 0 {
			return true, nil
		}
	}
	return false, nil
}

// Keep writes the stored ids into the items of body that have no id, for each rule. requestAt is the
// dotted path of the resource inside body, empty when body is the resource. storedAt is the dotted
// path of the resource inside stored, empty when stored is the resource. A list that the body or the
// stored resource does not have is left as it is.
func Keep[T any](body *T, requestAt string, stored any, storedAt string, rules []Rule) error {
	request, err := toMap(body)
	if err != nil {
		return fmt.Errorf("reading the request: %w", err)
	}
	resource := requestResource(request, requestAt)
	if resource == nil {
		return nil
	}
	current, err := toMap(stored)
	if err != nil {
		return fmt.Errorf("reading the stored resource: %w", err)
	}
	if storedAt != "" {
		inner, ok := lookup(current, storedAt).(map[string]any)
		if !ok {
			return fmt.Errorf("the stored resource has no %s", storedAt)
		}
		current = inner
	}
	changed := false
	for _, rule := range rules {
		if keepList(resource, current, rule) {
			changed = true
		}
	}
	if !changed {
		return nil
	}
	data, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("writing the request: %w", err)
	}
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		return fmt.Errorf("writing the request: %w", err)
	}
	*body = out
	return nil
}

// keepList fills the ids of one list and reports whether it set one.
func keepList(request, current map[string]any, rule Rule) bool {
	items, ok := lookup(request, rule.requestList()).([]any)
	if !ok || len(items) == 0 {
		return false
	}
	storedItems, ok := lookup(current, rule.List).([]any)
	if !ok {
		return false
	}
	pool := map[string][]string{}
	for _, item := range storedItems {
		object, ok := item.(map[string]any)
		if !ok {
			continue
		}
		id, _ := object[rule.ID].(string)
		if id == "" {
			continue
		}
		key := matchKey(object, rule.MatchBy)
		pool[key] = append(pool[key], id)
	}
	// An item that names its id takes that id out of the pools first, so no other item gets it.
	for _, item := range items {
		if object, ok := item.(map[string]any); ok {
			if id, _ := object[rule.ID].(string); id != "" {
				for key, ids := range pool {
					pool[key] = slices.DeleteFunc(ids, func(s string) bool { return s == id })
				}
			}
		}
	}
	changed := false
	for _, item := range items {
		object, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if id, _ := object[rule.ID].(string); id != "" {
			continue
		}
		key := matchKey(object, rule.MatchBy)
		if ids := pool[key]; len(ids) > 0 {
			object[rule.ID] = ids[0]
			pool[key] = ids[1:]
			changed = true
		}
	}
	return changed
}

// matchKey is the JSON text of the values at the paths, which compares them exactly.
func matchKey(item map[string]any, paths []string) string {
	values := make([]any, len(paths))
	for i, path := range paths {
		values[i] = lookup(item, path)
	}
	key, err := json.Marshal(values)
	if err != nil {
		// The values come from a decoded JSON document, so this does not happen.
		return fmt.Sprintf("%v", values)
	}
	return string(key)
}

// lookup follows a dotted path through objects. It returns nil when a step is missing.
func lookup(value any, path string) any {
	for _, name := range strings.Split(path, ".") {
		object, ok := value.(map[string]any)
		if !ok {
			return nil
		}
		value = object[name]
	}
	return value
}

// toMap returns the JSON form of a value as a map. Numbers stay exact.
func toMap(value any) (map[string]any, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var out map[string]any
	if err := decoder.Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}
