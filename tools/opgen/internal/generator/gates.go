package generator

import (
	"fmt"
	"slices"
	"strings"
)

// The onlyWithChoices key of e2e.yaml states that the API takes a field only with some arms of a
// oneOf, such as an evaluation schedule that only two alert types accept:
//
//	onlyWithChoices:
//	  evaluationSchedule: [dataprimeResultCount, dataprimeThreshold]
//
// The list allows arms; it never forbids one. A spec (the full spec, the sample, the minimal spec,
// and every sweep copy) sets the field only when the same spec takes one of the listed arms, and
// leaves it out otherwise. The arms can sit in another object than the field. The decision reads
// the finished spec, so a list item that the sweep tried and dropped never enables the field. An
// arm that the contract adds is not listed, so its specs leave the field out with no new line. A
// listed name that is no longer an arm stops the run.

// choiceGate is one line of onlyWithChoices.
type choiceGate struct {
	path   string        // the CR path of the field, without an index
	field  *crField      // the field
	holder string        // the CR path of the field that holds the oneOf; "" for the spec itself
	arms   []string      // the CR names of the listed arms
	keys   []coverageKey // the coverage keys of the listed arms
}

// armSite is one oneOf arm of the CR, at a CR path.
type armSite struct {
	holder string
	name   string
	key    coverageKey
}

// newChoiceGates reads the onlyWithChoices lines of e2e.yaml.
func newChoiceGates(root *crType, file *e2eFile, c *coverage) ([]*choiceGate, error) {
	if len(file.OnlyWithChoices) == 0 {
		return nil, nil
	}
	sites := armSites(root, "", c, map[*crType]bool{})
	var gates []*choiceGate
	for _, path := range sortedKeys(file.OnlyWithChoices) {
		where := e2eFileName + ":onlyWithChoices." + path
		invalid := func(format string, args ...any) error {
			return &shapeError{code: codeE2EInvalid, path: where, msg: fmt.Sprintf(format, args...)}
		}
		field, _, ok := resolvePath(root, path)
		if !ok {
			return nil, invalid("the spec has no field %s", path)
		}
		if !field.Optional {
			return nil, invalid("%s is required: a spec cannot leave it out", path)
		}
		for _, line := range append(sortedKeys(file.Values), sortedKeys(file.Minimal)...) {
			if line == path || strings.HasPrefix(line, path+".") {
				return nil, invalid("a values or minimal line sets %s, so every spec would send it", line)
			}
		}
		names := file.OnlyWithChoices[path]
		if len(names) == 0 {
			return nil, invalid("list at least one oneOf arm")
		}
		gate := &choiceGate{path: path, field: field}
		holders := map[string]int{}
		for _, name := range names {
			if slices.Contains(gate.arms, name) {
				return nil, invalid("the arm %s is listed twice", name)
			}
			gate.arms = append(gate.arms, name)
			found := false
			for _, site := range sites {
				if site.name == name {
					holders[site.holder]++
					found = true
				}
			}
			if !found {
				return nil, invalid("%s is not a oneOf arm of the CR: the contract renamed or removed it, so update the line", name)
			}
		}
		// Every listed name must be an arm of one oneOf.
		var common []string
		for holder, n := range holders {
			if n == len(names) {
				common = append(common, holder)
			}
		}
		if len(common) != 1 {
			return nil, invalid("the arms %v must be arms of exactly one oneOf of the CR; they are arms of %d", names, len(common))
		}
		gate.holder = common[0]
		for _, site := range sites {
			if site.holder == gate.holder && slices.Contains(names, site.name) {
				gate.keys = append(gate.keys, site.key)
			}
		}
		gates = append(gates, gate)
	}
	return gates, nil
}

// armSites lists every oneOf arm of the CR with the CR path of the field that holds it.
func armSites(t *crType, holder string, c *coverage, seen map[*crType]bool) []armSite {
	if t == nil || seen[t] {
		return nil
	}
	seen[t] = true
	defer delete(seen, t)
	var out []armSite
	for _, g := range t.groups {
		for _, arm := range g.Arms {
			out = append(out, armSite{holder: holder, name: armJSON(t, arm), key: coverageKey{"arm", c.owner[t], arm}})
		}
	}
	for _, f := range t.Fields {
		if f.object != nil {
			out = append(out, armSites(f.object, joinPath(holder, f.JSON), c, seen)...)
		}
	}
	return out
}

func joinPath(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

// takes reports whether a spec sets one of the listed arms, in any item of a list on the way.
func (g *choiceGate) takes(spec any) bool {
	for _, holder := range valuesAt(spec, g.holder) {
		fields, ok := specFields(holder)
		if !ok {
			continue
		}
		for _, arm := range g.arms {
			if value, ok := present(fields, arm); ok && value != nil {
				return true
			}
		}
	}
	return false
}

// sets reports whether a spec sets the field, in any item of a list on the way.
func (g *choiceGate) sets(spec any) bool {
	for _, value := range valuesAt(spec, g.path) {
		if value != nil {
			return true
		}
	}
	return false
}

// valuesAt returns the values at a CR path of a spec. A list on the way gives the values of each item.
func valuesAt(value any, path string) []any {
	values := []any{value}
	if path == "" {
		return values
	}
	for _, segment := range strings.Split(path, ".") {
		var next []any
		for _, v := range values {
			for _, item := range listItems(v) {
				fields, ok := specFields(item)
				if !ok {
					continue
				}
				if child, ok := present(fields, segment); ok {
					next = append(next, child)
				}
			}
		}
		values = next
	}
	var out []any
	for _, v := range values {
		out = append(out, listItems(v)...)
	}
	return out
}

func listItems(value any) []any {
	if items, ok := value.([]any); ok {
		return items
	}
	return []any{value}
}

// closedGates returns the fields that a spec sets while it takes none of their listed arms.
func closedGates(gates []*choiceGate, spec any) map[string]bool {
	closed := map[string]bool{}
	for _, g := range gates {
		if g.sets(spec) && !g.takes(spec) {
			closed[g.path] = true
		}
	}
	return closed
}

// gateOpen counts the open values below each field that the arm of the key enables. A sweep prefers
// such an arm while the field has open values: no other spec sends them.
func (c *coverage) gateOpen(key coverageKey) int {
	n := 0
	for _, g := range c.gates {
		if slices.Contains(g.keys, key) {
			n += c.openBelow(g.field, map[*crType]bool{})
		}
	}
	return n
}

// checkGates fails when a spec sets a field without one of its listed arms. The pass never makes
// such a spec; the check proves it.
func checkGates(gates []*choiceGate, name string, spec any) error {
	for _, g := range gates {
		if g.sets(spec) && !g.takes(spec) {
			return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":onlyWithChoices." + g.path,
				msg: fmt.Sprintf("%s sets %s but none of the arms %v", name, g.path, g.arms)}
		}
	}
	return nil
}
