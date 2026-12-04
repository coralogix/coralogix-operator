// Package coverage checks that test specs set every field and every enum value of a CRD.
//
// The dry run is only as good as its inputs: a field that no test spec sets is never compared. The
// check reads the CRD, so a new field or enum value fails it until a test spec sets it.
package coverage

import (
	"fmt"
	"sort"
	"strings"

	"sigs.k8s.io/yaml"
)

// Item is one thing that a test spec must set: a field (Value is empty) or one enum value of it.
type Item struct {
	Path  string // a path below spec, with [] for a list item and * for a map value
	Value string
	// Enum is the enum value as the CRD states it, such as a string or a number. Items returns it;
	// a Set does not use it.
	Enum any
}

func (i Item) String() string {
	if i.Value == "" {
		return i.Path
	}
	return fmt.Sprintf("%s = %s", i.Path, i.Value)
}

// Items lists every field and every enum value below the spec schema.
func Items(specSchema map[string]any) []Item {
	var out []Item
	walkSchema("", specSchema, &out)
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out
}

func walkSchema(path string, node map[string]any, out *[]Item) {
	if path != "" {
		*out = append(*out, Item{Path: path})
	}
	if values, ok := node["enum"].([]any); ok {
		for _, v := range values {
			*out = append(*out, Item{Path: path, Value: fmt.Sprint(v), Enum: v})
		}
	}
	if properties, ok := node["properties"].(map[string]any); ok {
		for name, child := range properties {
			if c, ok := child.(map[string]any); ok {
				walkSchema(join(path, name), c, out)
			}
		}
	}
	if items, ok := node["items"].(map[string]any); ok {
		walkSchemaInside(path+"[]", items, out)
	}
	if values, ok := node["additionalProperties"].(map[string]any); ok {
		walkSchemaInside(join(path, "*"), values, out)
	}
}

// walkSchemaInside walks a list item or a map value: its fields count, not the item itself.
func walkSchemaInside(path string, node map[string]any, out *[]Item) {
	if values, ok := node["enum"].([]any); ok {
		for _, v := range values {
			*out = append(*out, Item{Path: path, Value: fmt.Sprint(v), Enum: v})
		}
	}
	if properties, ok := node["properties"].(map[string]any); ok {
		for name, child := range properties {
			if c, ok := child.(map[string]any); ok {
				walkSchema(join(path, name), c, out)
			}
		}
	}
	if items, ok := node["items"].(map[string]any); ok {
		walkSchemaInside(path+"[]", items, out)
	}
}

// Set records the fields and the values of specs.
type Set map[Item]bool

// Add records every field and every scalar value of a spec.
func (s Set) Add(spec map[string]any) {
	s.walk("", spec)
}

func (s Set) walk(path string, value any) {
	switch v := value.(type) {
	case map[string]any:
		if path != "" {
			s[Item{Path: path}] = true
		}
		for key, child := range v {
			s.walk(join(path, key), child)
			// A map of the CRD has any key: record its value under *.
			s.walk(join(path, "*"), child)
		}
	case []any:
		s[Item{Path: path}] = true
		for _, child := range v {
			s.walk(path+"[]", child)
		}
	default:
		s[Item{Path: path}] = true
		s[Item{Path: path, Value: fmt.Sprint(v)}] = true
	}
}

// Missing returns the items that the set does not have.
func (s Set) Missing(items []Item) []Item {
	var out []Item
	for _, item := range items {
		if !s[Item{Path: item.Path, Value: item.Value}] {
			out = append(out, item)
		}
	}
	return out
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + strings.ReplaceAll(name, ".", `\.`)
}

// SpecSchema returns the schema of the spec of one version of a CRD file.
func SpecSchema(crdYAML []byte, version string) (map[string]any, error) {
	var crd map[string]any
	if err := yaml.Unmarshal(crdYAML, &crd); err != nil {
		return nil, fmt.Errorf("decode the CRD: %w", err)
	}
	spec, _ := crd["spec"].(map[string]any)
	versions, _ := spec["versions"].([]any)
	for _, raw := range versions {
		v, _ := raw.(map[string]any)
		if v["name"] != version {
			continue
		}
		node := v
		for _, key := range []string{"schema", "openAPIV3Schema", "properties", "spec"} {
			node, _ = node[key].(map[string]any)
		}
		if node == nil {
			return nil, fmt.Errorf("the CRD version %s has no spec schema", version)
		}
		return node, nil
	}
	return nil, fmt.Errorf("the CRD has no version %s", version)
}
