package scenarios

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/coverage"
)

// EnumValue is one value of an enum field of the CRD that a variant must send.
type EnumValue struct {
	Path  string // a path below spec, with [] for a list item, such as "rules[].priority"
	Value any    // the value as the CRD states it
}

// Variants builds specs that send each enum value that no scenario sends. A variant is a copy of
// the first scenario that already sets the object of the field, with the field set to the value.
// The first item of each list is changed. One variant changes several fields when they do not
// collide, so the number of variants stays small. A value whose object no scenario sets is
// returned as left, for a hand-written test spec.
func Variants(base []Scenario, values []EnumValue) (variants []Scenario, left []EnumValue, err error) {
	specs, err := decodeSpecs(base)
	if err != nil {
		return nil, nil, err
	}
	type variant struct {
		base    int
		spec    map[string]any
		touched map[string]bool
	}
	var built []*variant
	for _, v := range values {
		parent, field := split(v.Path)
		baseIndex := find(specs, func(spec map[string]any) bool { return has(spec, parent) })
		if baseIndex < 0 {
			left = append(left, v)
			continue
		}
		var target *variant
		for _, b := range built {
			if b.base == baseIndex && !b.touched[v.Path] {
				target = b
				break
			}
		}
		if target == nil {
			target = &variant{base: baseIndex, spec: deepCopy(specs[baseIndex]), touched: map[string]bool{}}
			built = append(built, target)
		}
		set(target.spec, parent, field, v.Value)
		target.touched[v.Path] = true
	}
	for _, b := range built {
		sc, err := variantOf(base[b.base], b.spec)
		if err != nil {
			return nil, nil, err
		}
		variants = append(variants, sc)
	}
	return variants, left, nil
}

// PresenceVariants builds one spec for each presence item (coverage.Absent, coverage.Zero, or
// coverage.Many) that no scenario covers. A variant is a copy of the first scenario that can carry
// the item: for Absent one that sets the field, which the copy leaves out; for Zero one that sets
// the object of the field; for Many one whose list has an item, which the copy repeats with new
// list keys. Each item gets its own variant, so a variant that the CRD rejects loses only its
// item. An item that no scenario can carry is returned as left.
func PresenceVariants(base []Scenario, items []coverage.Item, specSchema map[string]any) (variants []Scenario, left []coverage.Item, err error) {
	specs, err := decodeSpecs(base)
	if err != nil {
		return nil, nil, err
	}
	for _, item := range items {
		if strings.Contains(item.Path, "*") {
			left = append(left, item) // a map value has no fixed key to set
			continue
		}
		parent, field := split(item.Path)
		// target is the first object at the parent path, through any list item, that can carry
		// the item.
		var target func(spec map[string]any) map[string]any
		var change func(node map[string]any)
		switch item.Value {
		case coverage.Absent:
			target = firstObject(parent, func(node map[string]any) bool { _, found := node[field]; return found })
			change = func(node map[string]any) { delete(node, field) }
		case coverage.Zero:
			// A spec that sets the field gets its zero value. Only when no spec sets it, the field is
			// added: next to a oneOf sibling, a new field breaks an exactly-one rule of the CRD.
			target = firstObject(parent, func(node map[string]any) bool { _, found := node[field]; return found })
			if find(specs, func(spec map[string]any) bool { return target(spec) != nil }) < 0 {
				target = firstObject(parent, func(map[string]any) bool { return true })
			}
			change = func(node map[string]any) { node[field] = item.Enum }
		case coverage.Many:
			listSchema := schemaAt(specSchema, item.Path)
			target = firstObject(parent, func(node map[string]any) bool {
				list, _ := node[field].([]any)
				return len(list) > 0
			})
			change = func(node map[string]any) {
				list := node[field].([]any)
				node[field] = append(list, secondItem(list[0], listSchema))
			}
		default:
			left = append(left, item)
			continue
		}
		baseIndex := find(specs, func(spec map[string]any) bool { return target(spec) != nil })
		if baseIndex < 0 {
			left = append(left, item)
			continue
		}
		spec := deepCopy(specs[baseIndex])
		change(target(spec))
		sc, err := variantOf(base[baseIndex], spec)
		if err != nil {
			return nil, nil, err
		}
		variants = append(variants, sc)
	}
	return variants, left, nil
}

// secondItem returns a new list item made from the first one. A list whose items Kubernetes
// identifies (x-kubernetes-list-type map or set) gets new values in the keys, so the item is not a
// duplicate.
func secondItem(first any, listSchema map[string]any) any {
	items, _ := listSchema["items"].(map[string]any)
	second := deepCopyValue(first)
	switch listSchema["x-kubernetes-list-type"] {
	case "set":
		return otherValue(second, items)
	case "map":
		object, ok := second.(map[string]any)
		if !ok {
			return second
		}
		keys, _ := listSchema["x-kubernetes-list-map-keys"].([]any)
		for _, raw := range keys {
			key := fmt.Sprint(raw)
			if value, found := object[key]; found {
				object[key] = otherValue(value, schemaAt(items, key))
			}
		}
	}
	return second
}

// otherValue returns a value of the schema that differs from the given one.
func otherValue(value any, node map[string]any) any {
	if values, ok := node["enum"].([]any); ok {
		for _, v := range values {
			if fmt.Sprint(v) != fmt.Sprint(value) {
				return v
			}
		}
	}
	switch v := value.(type) {
	case string:
		return v + "-2"
	case float64:
		return v + 1
	case bool:
		return !v
	}
	return value
}

// schemaAt walks a schema along a path such as "a.b[].c".
func schemaAt(node map[string]any, path string) map[string]any {
	for _, segment := range strings.Split(path, ".") {
		name, isList := strings.CutSuffix(segment, "[]")
		properties, _ := node["properties"].(map[string]any)
		node, _ = properties[name].(map[string]any)
		if isList {
			node, _ = node["items"].(map[string]any)
		}
		if node == nil {
			return nil
		}
	}
	return node
}

func decodeSpecs(base []Scenario) ([]map[string]any, error) {
	specs := make([]map[string]any, len(base))
	for i, sc := range base {
		if err := json.Unmarshal([]byte(sc.Spec), &specs[i]); err != nil {
			return nil, fmt.Errorf("decode the spec of %s: %w", sc.Name, err)
		}
	}
	return specs, nil
}

// find returns the index of the first spec that matches, or -1.
func find(specs []map[string]any, match func(map[string]any) bool) int {
	for i, spec := range specs {
		if match(spec) {
			return i
		}
	}
	return -1
}

// variantOf is a variant of a scenario with another spec, in the namespace of the scenario. The
// name is set by the caller of AddVariants.
func variantOf(base Scenario, spec map[string]any) (Scenario, error) {
	data, err := json.Marshal(spec)
	if err != nil {
		return Scenario{}, err
	}
	return Scenario{Namespace: base.Namespace, Spec: string(data)}, nil
}

// split returns the path of the object of a field and the field: "a.b[].c" -> "a.b[]", "c". A
// list of scalars ("a.days[]") has the field "days[]".
func split(path string) (parent, field string) {
	i := strings.LastIndex(path, ".")
	if i < 0 {
		return "", path
	}
	return path[:i], path[i+1:]
}

// firstObject returns a function that finds the first object at the path, through every item of
// each list, that matches.
func firstObject(path string, match func(map[string]any) bool) func(spec map[string]any) map[string]any {
	return func(spec map[string]any) map[string]any {
		for _, node := range objects(spec, path) {
			if match(node) {
				return node
			}
		}
		return nil
	}
}

// objects returns every object at the path, through every item of each list.
func objects(spec map[string]any, path string) []map[string]any {
	nodes := []map[string]any{spec}
	if path == "" {
		return nodes
	}
	for _, segment := range strings.Split(path, ".") {
		name, isList := strings.CutSuffix(segment, "[]")
		var next []map[string]any
		for _, node := range nodes {
			children := []any{node[name]}
			if isList {
				children, _ = node[name].([]any)
			}
			for _, child := range children {
				if object, ok := child.(map[string]any); ok {
					next = append(next, object)
				}
			}
		}
		nodes = next
	}
	return nodes
}

// has tells whether the spec sets the object at the path. A list must have an item.
func has(spec map[string]any, path string) bool {
	return at(spec, path) != nil
}

// at returns the object at the path, through the first item of each list.
func at(spec map[string]any, path string) map[string]any {
	node := spec
	if path == "" {
		return node
	}
	for _, segment := range strings.Split(path, ".") {
		name, isList := strings.CutSuffix(segment, "[]")
		child := node[name]
		if isList {
			list, ok := child.([]any)
			if !ok || len(list) == 0 {
				return nil
			}
			child = list[0]
		}
		next, ok := child.(map[string]any)
		if !ok {
			return nil
		}
		node = next
	}
	return node
}

func set(spec map[string]any, parent, field string, value any) {
	node := at(spec, parent)
	if name, isList := strings.CutSuffix(field, "[]"); isList {
		node[name] = []any{value}
		return
	}
	node[field] = value
}

func deepCopy(spec map[string]any) map[string]any {
	out, _ := deepCopyValue(spec).(map[string]any)
	return out
}

func deepCopyValue(value any) any {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err) // a decoded spec always encodes
	}
	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		panic(err)
	}
	return out
}

// AddVariants adds a variant for each enum value of the spec schema that no scenario sends, and
// for each presence item (absent, zero, two list items) that no scenario covers. It returns the
// items that no scenario can carry, because no scenario sets their object.
func (s *Set) AddVariants(specSchema map[string]any) ([]coverage.Item, error) {
	sent, err := s.coverage(specSchema)
	if err != nil {
		return nil, err
	}
	var values []EnumValue
	var left []coverage.Item
	for _, item := range sent.Missing(coverage.Items(specSchema)) {
		if item.Enum == nil || strings.Contains(item.Path, "*") {
			left = append(left, item)
			continue
		}
		values = append(values, EnumValue{Path: item.Path, Value: item.Enum})
	}
	variants, rest, err := Variants(s.Scenarios, values)
	if err != nil {
		return nil, err
	}
	for _, v := range rest {
		left = append(left, coverage.Item{Path: v.Path, Value: fmt.Sprint(v.Value), Enum: v.Value})
	}
	s.addVariants(variants)

	if sent, err = s.coverage(specSchema); err != nil {
		return nil, err
	}
	presence, rest2, err := PresenceVariants(s.Scenarios, sent.Missing(coverage.PresenceItems(specSchema)), specSchema)
	if err != nil {
		return nil, err
	}
	s.addVariants(presence)
	return append(left, rest2...), nil
}

// coverage records what the scenarios set: their fields, values, and presence items.
func (s *Set) coverage(specSchema map[string]any) (coverage.Set, error) {
	sent := coverage.Set{}
	for _, sc := range s.Scenarios {
		var spec map[string]any
		if err := json.Unmarshal([]byte(sc.Spec), &spec); err != nil {
			return nil, fmt.Errorf("decode the spec of %s: %w", sc.Name, err)
		}
		sent.Add(spec)
		sent.AddPresence(spec, specSchema)
	}
	return sent, nil
}

// addVariants names the variants in order, after the variants that the set has.
func (s *Set) addVariants(variants []Scenario) {
	count := 0
	for _, sc := range s.Scenarios {
		if strings.HasPrefix(sc.Name, "variant-") {
			count++
		}
	}
	for _, v := range variants {
		count++
		v.Name = fmt.Sprintf("variant-%d", count)
		// A spec that sets its name keeps it: a variant can test an empty name.
		if !specHasName(v.Spec) {
			v.SpecName = v.Name
		}
		s.Scenarios = append(s.Scenarios, v)
	}
}

// specHasName tells whether a spec JSON sets its top-level name.
func specHasName(spec string) bool {
	var object map[string]any
	if json.Unmarshal([]byte(spec), &object) != nil {
		return false
	}
	_, found := object["name"]
	return found
}

// Build makes the scenario set of the Alert: the scenarios of the generated e2e test, the offline
// copies of the generated offline coverage test (nil for none), the Alerts of the snapshot files, and
// a variant for each field, enum value, and presence item that none of them covers. It returns the
// items that no scenario can carry.
func Build(e2eSource, offlineSource []byte, snapshots [][]byte, specSchema map[string]any) (*Set, []coverage.Item, error) {
	set, err := Parse(e2eSource)
	if err != nil {
		return nil, nil, err
	}
	if offlineSource != nil {
		if err := set.AddOffline(offlineSource); err != nil {
			return nil, nil, err
		}
	}
	for _, data := range snapshots {
		if err := set.AddSnapshot(data); err != nil {
			return nil, nil, err
		}
	}
	left, err := set.AddVariants(specSchema)
	if err != nil {
		return nil, nil, err
	}
	return set, left, nil
}

// Remove drops the scenarios with the given "namespace/name" keys; "" is the default namespace.
func (s *Set) Remove(keys map[string]bool) {
	kept := s.Scenarios[:0]
	for _, sc := range s.Scenarios {
		namespace := sc.Namespace
		if namespace == "" {
			namespace = "default"
		}
		if !keys[namespace+"/"+sc.Name] {
			kept = append(kept, sc)
		}
	}
	s.Scenarios = kept
}
