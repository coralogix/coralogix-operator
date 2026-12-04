package generator

import (
	"fmt"
	"slices"
	"strings"
)

// checkSpec is the last check of a spec that the generator writes. Every object keeps its knob rules
// and its oneOf arm count, the items of a list keep the values that distinct keeps apart, and no
// value or arm that e2e.yaml skips is sent. Steps such as list padding change values after the knob
// search, and a knob example can hold a skipped value, so a spec can break what the search kept. The check reads the finished spec, not the steps, so a step that breaks a rule fails
// generation with E2E_INVALID instead of writing a fixture that the API refuses.
func (v *sampleValues) checkSpec(t *crType, prefix string, spec *omap) error {
	for _, f := range t.Fields {
		value := spec.get(f.JSON)
		if value == nil {
			continue
		}
		if err := v.checkDistinctItems(prefix+f.JSON, value); err != nil {
			return err
		}
		if err := v.checkGroupItems(prefix+f.JSON, value); err != nil {
			return err
		}
		if err := v.checkSkipped(t, f, prefix+f.JSON, value); err != nil {
			return err
		}
		for _, object := range entryObjects(f, value) {
			if err := v.checkSpec(f.object, prefix+f.JSON+".", object); err != nil {
				return err
			}
		}
	}
	for _, g := range t.groups {
		set := 0
		for _, arm := range g.Arms {
			if spec.get(armJSON(t, arm)) != nil {
				set++
			}
		}
		if set > 1 || (set == 0 && !g.AllowNone) {
			return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + strings.TrimSuffix(prefix, "."),
				msg: fmt.Sprintf("the spec sets %d arms of the oneOf %v after a later step changed it: set the values in %s", set, g.Arms, e2eFileName)}
		}
	}
	s := newKnobSearch(v, t, prefix, spec, true)
	fields := s.involved()
	if f := s.broken(fields, s.rules); f != nil {
		return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + prefix + f.JSON,
			msg: fmt.Sprintf("a later step, such as list padding, changed the spec after the x-coralogix-iac knob search, and the spec now breaks a knob rule of the field: set the values in %s", e2eFileName)}
	}
	return nil
}

// checkDistinctItems fails when two items of the list at path hold the same value of a field that
// distinct keeps apart.
func (v *sampleValues) checkDistinctItems(path string, value any) error {
	if v.distinct == nil || len(v.distinct.lists[path]) == 0 {
		return nil
	}
	items, _ := value.([]any)
	for _, fieldPath := range v.distinct.lists[path] {
		segments := strings.Split(strings.TrimPrefix(fieldPath, path+"."), ".")
		seen := map[string]bool{}
		for _, item := range items {
			holder := distinctHolder(item, segments)
			if holder == nil {
				continue
			}
			name, _ := holder.get(segments[len(segments)-1]).(string)
			if seen[name] {
				return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":distinct",
					msg: fmt.Sprintf("two items of %s hold the value %s of %s, which distinct keeps apart: set the values in %s", path, name, fieldPath, e2eFileName)}
			}
			seen[name] = true
		}
	}
	return nil
}

// checkSkipped fails when the field sends an enum value or is an arm that e2e.yaml skips. A value that
// e2e.yaml states itself (values, minimal, or a when entry) is sent on purpose, and so is a skipped
// value of a field whose every value is skipped: the generator has no other to send.
func (v *sampleValues) checkSkipped(t *crType, f *crField, path string, value any) error {
	if v.cov == nil || v.fileStates(path) {
		return nil
	}
	fail := func(what string) error {
		return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + path,
			msg: fmt.Sprintf("the spec sends %s, which %s skips, from an x-coralogix-iac example or another value of the generator: set the value in %s", what, e2eFileName, e2eFileName)}
	}
	if f.enum != nil && slices.ContainsFunc(f.enum.Values, func(e enumValue) bool { return !v.cov.skipped[coverageKey{"enum", f.enum.schema, e.sent()}] }) {
		for _, name := range literalStrings(value) {
			if e := enumValueNamed(f.enum, name); e != nil && v.cov.skipped[coverageKey{"enum", f.enum.schema, e.sent()}] {
				return fail("the value " + e.API)
			}
		}
	}
	for _, g := range t.groups {
		if !slices.Contains(g.Arms, f.API) {
			continue
		}
		skipped := func(arm string) bool { return v.cov.skipped[coverageKey{"arm", v.cov.owner[t], arm}] }
		if skipped(f.API) && !slices.ContainsFunc(g.Arms, func(arm string) bool { return !skipped(arm) }) {
			return nil // every arm is skipped, and the oneOf needs one
		}
		if skipped(f.API) {
			return fail("the oneOf arm " + f.API)
		}
	}
	return nil
}

// fileStates says that e2e.yaml states the value at path, or a value that holds it: in values, in
// minimal, or in the set or match of a when entry.
func (v *sampleValues) fileStates(path string) bool {
	covers := func(p string) bool { return p == path || strings.HasPrefix(path, p+".") }
	for p := range v.file.Values {
		if covers(p) {
			return true
		}
	}
	for p := range v.file.Minimal {
		if covers(p) {
			return true
		}
	}
	for _, w := range v.file.When {
		for p := range w.Set {
			if covers(p) {
				return true
			}
		}
		for p := range w.Match {
			if covers(p) {
				return true
			}
		}
	}
	return false
}

// sendsSkipped says that the value holds an enum value or an arm that e2e.yaml skips, at any depth:
// an object or a list that a knob states (an example, or a value that a rule names) can hold one.
func (v *sampleValues) sendsSkipped(f *crField, value any) bool {
	if v.cov == nil {
		return false
	}
	return slices.ContainsFunc(v.cov.literalKeys(f, plainJSON(value)), func(key coverageKey) bool {
		return (key.kind == "enum" || key.kind == "arm") && v.cov.skipped[key]
	})
}

// checkGroupItems fails when the items of the list at path hold values, or arms, of more than one
// group of a sameGroup field: the API refuses a list that mixes them.
func (v *sampleValues) checkGroupItems(path string, value any) error {
	if v.distinct == nil || len(v.distinct.groupLists[path]) == 0 {
		return nil
	}
	items, _ := value.([]any)
	for _, fieldPath := range v.distinct.groupLists[path] {
		def := v.distinct.sameGroup[fieldPath]
		segments := strings.Split(strings.TrimPrefix(fieldPath, path+"."), ".")
		groupOf := func(names [][]string, name string) int {
			return slices.IndexFunc(names, func(group []string) bool { return slices.Contains(group, name) })
		}
		chosen := -1
		for _, item := range items {
			holder := distinctParent(item, segments)
			if holder == nil {
				continue
			}
			var groups []int
			if name, ok := holder.get(segments[len(segments)-1]).(string); ok {
				groups = append(groups, groupOf(def.values, name))
			}
			for _, key := range holder.keys {
				if g := groupOf(def.arms, key); g >= 0 && holder.get(key) != nil {
					groups = append(groups, g)
				}
			}
			for _, g := range groups {
				if g < 0 {
					continue
				}
				if chosen >= 0 && g != chosen {
					return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":sameGroup." + fieldPath,
						msg: fmt.Sprintf("the items of %s mix two groups of %s: set the values in %s", path, fieldPath, e2eFileName)}
				}
				chosen = g
			}
		}
	}
	return nil
}

// distinctParent returns the object of an item that holds the last segment of the path, or nil.
func distinctParent(item any, segments []string) *omap {
	current, ok := item.(*omap)
	for _, segment := range segments[:len(segments)-1] {
		if !ok || current == nil {
			return nil
		}
		current, ok = current.get(segment).(*omap)
	}
	if !ok {
		return nil
	}
	return current
}
