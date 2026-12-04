package generator

import (
	"fmt"
	"strings"
)

// checkSpec is the last check of a spec that the generator writes. Every object keeps its knob rules
// and its oneOf arm count, and the items of a list keep the values that distinct keeps apart. Steps
// such as list padding change values after the knob search, so a spec can break a rule that the
// search kept. The check reads the finished spec, not the steps, so a step that breaks a rule fails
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
