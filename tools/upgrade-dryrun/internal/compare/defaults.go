package compare

import (
	"encoding/json"
	"reflect"
	"strings"
)

// isDefault tells whether the value at the path is what the schema writes for an absent field: its
// default, with the defaults of the fields below it.
func isDefault(specSchema map[string]any, path string, value json.RawMessage) bool {
	node := schemaAt(specSchema, path)
	if node == nil {
		return false
	}
	def, found := node["default"]
	if !found {
		return false
	}
	var got any
	if err := json.Unmarshal(value, &got); err != nil {
		return false
	}
	return reflect.DeepEqual(withDefaults(node, def), got)
}

// schemaAt walks the schema along a path such as "a.b[0].c". A path that the walk cannot follow,
// such as a map key with a dot, returns nil, so the change is kept.
func schemaAt(node map[string]any, path string) map[string]any {
	for _, segment := range strings.Split(path, ".") {
		name, indexes, _ := strings.Cut(segment, "[")
		node = child(node, name)
		if indexes != "" {
			for range strings.Count("["+indexes, "[") {
				items, _ := node["items"].(map[string]any)
				node = items
			}
		}
		if node == nil {
			return nil
		}
	}
	return node
}

func child(node map[string]any, name string) map[string]any {
	if node == nil {
		return nil
	}
	if properties, ok := node["properties"].(map[string]any); ok {
		if next, ok := properties[name].(map[string]any); ok {
			return next
		}
	}
	if next, ok := node["additionalProperties"].(map[string]any); ok {
		return next
	}
	return nil
}

// withDefaults fills the defaults of the fields below an object, as the API server does.
func withDefaults(node map[string]any, value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := map[string]any{}
		for key, item := range v {
			out[key] = item
		}
		properties, _ := node["properties"].(map[string]any)
		for name, raw := range properties {
			property, _ := raw.(map[string]any)
			if _, set := out[name]; !set {
				if def, found := property["default"]; found {
					out[name] = def
				}
			}
			if item, set := out[name]; set {
				out[name] = withDefaults(property, item)
			}
		}
		return normalize(out)
	case []any:
		items, _ := node["items"].(map[string]any)
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = withDefaults(items, item)
		}
		return out
	}
	return normalize(value)
}

// normalize gives a schema value the types of decoded JSON, so that a default of 5 equals the JSON
// number 5.
func normalize(value any) any {
	data, err := json.Marshal(value)
	if err != nil {
		return value
	}
	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		return value
	}
	return out
}
