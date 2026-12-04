package generator

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// The test knobs of the API contract (x-coralogix-iac) are facts that the API author states for the
// generated tests: a value that the API accepts, a field that a create needs, fields that the API
// refuses together, and what a value of an enum needs. The Terraform generator reads the same knobs.
// A line of e2e.yaml states the same kind of fact and wins: a knob fills only what the file leaves
// open, so a released test keeps its values.

// knobExample returns the create example of a field (examples[0]) in the CR spelling. It skips an
// enum, whose values the sweep sets, and a field whose CR form differs from the API form.
func knobExample(f *crField) (any, bool) {
	if f.iac == nil || len(f.iac.Examples) == 0 || f.enum != nil || !plainForm(f) {
		return nil, false
	}
	return crValue(f, f.typ, f.iac.Examples[0])
}

// plainForm says that the CR holds the field as the API does: not a reference, a joined string, a
// digit string, a fold, or a Secret.
func plainForm(f *crField) bool {
	return f.ref == "" && f.joinedBy == "" && !f.numericString && f.fold == nil && f.secret == nil && f.secretOf == nil && !f.synthetic
}

// crValue turns a value as the API writes it into the CR spelling: an enum value becomes its CR name,
// and an object key the CR name of its field. It returns false for a value that does not fit the
// field, so the caller can report the knob.
func crValue(f *crField, t *model.Type, api any) (any, bool) {
	if t == nil {
		return nil, false
	}
	switch t.Kind {
	case model.Enum:
		s, ok := api.(string)
		if !ok || f.enum == nil {
			return nil, false
		}
		i := slices.IndexFunc(f.enum.Values, func(v enumValue) bool { return v.API == s })
		if i < 0 {
			return nil, false
		}
		return f.enum.Values[i].Name, true
	case model.List, model.Set:
		items, ok := api.([]any)
		if !ok {
			return nil, false
		}
		out := make([]any, 0, len(items))
		for _, item := range items {
			v, ok := crValue(f, t.Elem, item)
			if !ok {
				return nil, false
			}
			out = append(out, v)
		}
		return out, true
	case model.Map:
		entries, ok := api.(map[string]any)
		if !ok {
			return nil, false
		}
		out := &omap{}
		for _, key := range sortedKeys(entries) {
			v, ok := crValue(f, t.Elem, entries[key])
			if !ok {
				return nil, false
			}
			out.set(key, v)
		}
		return out, true
	case model.Object, model.OneOf:
		return crObject(f.object, api)
	case model.Integer:
		if f.intNames != nil {
			// The CR names each integer: find the name of the number.
			i := slices.IndexFunc(f.intNames.Values, func(v enumValue) bool { return v.API == fmt.Sprint(api) })
			if i < 0 {
				return nil, false
			}
			return f.intNames.Values[i].Name, true
		}
	case model.String, model.Bool, model.Number:
	}
	switch api.(type) {
	case string, bool, int, int64, uint64, float64:
		return api, true
	}
	return nil, false
}

// crObject turns an API object into the CR object of the struct t.
func crObject(t *crType, api any) (any, bool) {
	fields, ok := api.(map[string]any)
	if !ok || t == nil {
		return nil, false
	}
	out := &omap{}
	for _, f := range t.Fields {
		value, set := fields[f.API]
		if !set {
			continue
		}
		if !plainForm(f) {
			return nil, false
		}
		v, ok := crValue(f, f.typ, value)
		if !ok {
			return nil, false
		}
		out.set(f.JSON, v)
	}
	if len(out.keys) != len(fields) {
		return nil, false // a key that names no field of the struct
	}
	return out, true
}

// conflictKey is the coverage key that a spec sends the field of a conflicts_with knob.
func conflictKey(component string, f *crField) coverageKey {
	return coverageKey{"conflict", component, f.API}
}

// addConflictKeys adds a coverage key for each side of a conflict of the struct (fieldsConflict), so the
// sweep sends each side once. A pair where a side cannot leave the spec (the CR or the API requires
// it) has no keys: the spec always keeps that side, and the other side cannot be sent.
func (c *coverage) addConflictKeys(t *crType, component, path string) {
	shape := func(f *crField) bool { return f.Optional && !knobRequiredByAPI(f) }
	for i, f := range t.Fields {
		for _, other := range t.Fields[i+1:] {
			if !fieldsConflict(t, f, other) || !shape(f) || !shape(other) {
				continue
			}
			for _, side := range []*crField{f, other} {
				c.add(conflictKey(component, side), fmt.Sprintf("the field %s%s, which the API refuses next to %s (component %s)", path, side.JSON, map[bool]string{true: other.JSON, false: f.JSON}[side == f], component))
			}
		}
	}
}

// fieldsConflict says that the API refuses the two fields together: a conflicts_with knob names one
// of them on the other, or their requires knobs need different values of one sibling. Two arms of
// one oneOf never meet, so their requires entries do not make a conflict.
func fieldsConflict(t *crType, f, other *crField) bool {
	if f.iac != nil && slices.Contains(f.iac.ConflictsWith, other.API) || other.iac != nil && slices.Contains(other.iac.ConflictsWith, f.API) {
		return true
	}
	if f.iac == nil || other.iac == nil || sameOneOf(t, f, other) {
		return false
	}
	for _, r := range f.iac.Requires {
		for _, o := range other.iac.Requires {
			if r.Field == o.Field && statesValue(r) && statesValue(o) && !slices.ContainsFunc(allowedValues(r), func(want any) bool {
				return slices.ContainsFunc(allowedValues(o), func(got any) bool { return reflect.DeepEqual(want, got) })
			}) {
				return true
			}
		}
	}
	return false
}

// sameOneOf says that the two fields are arms of one oneOf group of the struct.
func sameOneOf(t *crType, f, other *crField) bool {
	return slices.ContainsFunc(t.groups, func(g model.OneOfGroup) bool {
		return slices.Contains(g.Arms, f.API) && slices.Contains(g.Arms, other.API)
	})
}

// allowedValues lists the values of the sibling that a requires entry allows, or nil for any value.
func allowedValues(r model.IaCRequires) []any {
	if r.HasEquals {
		return []any{r.Equals}
	}
	return r.EqualsAny
}

// knobRequiredByAPI says that the API refuses a create without the field, so the minimal spec sets it.
func knobRequiredByAPI(f *crField) bool { return f.iac != nil && f.iac.RequiredByAPI }

// knobUntestable lists the enum values that a value_requires knob marks untestable, as coverage keys.
func knobUntestable(f *crField) []coverageKey {
	if f.iac == nil || f.enum == nil {
		return nil
	}
	var keys []coverageKey
	for _, e := range f.iac.ValueRequires {
		if e.Untestable != "" {
			keys = append(keys, coverageKey{"enum", f.enum.schema, e.Value})
		}
	}
	return keys
}

// skipUntestable marks the enum values that a knob marks untestable as skipped, unless a when entry
// of e2e.yaml gives the value a config: the file wins over the knob.
func (c *coverage) skipUntestable(root *crType) {
	named := c.whenNamed()
	var walk func(t *crType, seen map[*crType]bool)
	walk = func(t *crType, seen map[*crType]bool) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		for _, f := range t.Fields {
			for _, key := range knobUntestable(f) {
				if !named[key] {
					c.skipped[key] = true
				}
			}
			walk(f.object, seen)
		}
	}
	walk(root, map[*crType]bool{})
}

// whenNamed returns the enum values and arms that a when entry gives a config.
func (c *coverage) whenNamed() map[coverageKey]bool {
	named := map[coverageKey]bool{}
	for _, entry := range c.whens {
		for _, choice := range entry.choices {
			for _, option := range choice.options {
				named[option.key] = true
			}
		}
	}
	return named
}

// applyKnobRules changes the object that object() made so that it keeps the rules of the knobs:
//   - value_requires: the value of an enum, or each item of a list of enums, sets the siblings that
//     the value needs. An item whose needs clash with an earlier item leaves the list;
//   - conflicts_with: of two fields that the API refuses together, one stays. The full spec keeps the
//     first in field order, and the sweep makes a copy for the other (a conflict coverage key);
//   - requires: a field needs its sibling, with the value that the knob names. A sibling that is not
//     an enum or an object takes that value. A field whose enum or object sibling has another value
//     goes when it can: the sweep sets the other values of the sibling, and the copy with the named
//     value keeps the field. A field that cannot go (it is required, or sends coverage) changes the
//     sibling instead.
//
// A field that e2e.yaml or a when entry sets is never changed. A field is left out only when it
// sends no enum value or arm, because the coverage of the spec already counts what it sends.
func (v *sampleValues) applyKnobRules(t *crType, prefix string, out *omap, full bool) error {
	byAPI := map[string]*crField{}
	arm := map[string]bool{}
	for _, f := range t.Fields {
		byAPI[f.API] = f
	}
	for _, g := range t.groups {
		for _, a := range g.Arms {
			arm[a] = true
		}
	}
	// A rule can change what another rule reads: a value that value_requires sets has needs of its
	// own, and requires can set an enum. The rules run again until the object stays the same. A loop
	// of rules that never settles stops after as many rounds as the object has fields.
	// pinned holds the siblings that a rule of the round needs. A true entry means that the rule
	// needs the value the sibling has, so another rule that needs another value of it clashes.
	for round := 0; round <= len(t.Fields); round++ {
		before := specJSON(out)
		pinned := map[string]bool{}
		if err := v.setValueRequires(t, prefix, out, full, byAPI, arm, pinned); err != nil {
			return err
		}
		v.dropConflicts(t, prefix, out, pinned)
		if err := v.meetRequires(t, prefix, out, full, byAPI, arm, pinned); err != nil {
			return err
		}
		if specJSON(out) == before {
			break
		}
	}
	if v.record {
		for _, f := range t.Fields {
			if key := conflictKey(v.cov.owner[t], f); v.cov.label[key] != "" && out.get(f.JSON) != nil {
				v.cov.mark(key)
			}
		}
	}
	return nil
}

// setValueRequires returns the API names of the siblings that an enum value of the object needs,
// which a conflict keeps. A sibling that one value needs holds for the whole object: a later value
// that needs another value of it clashes. A clashing item of a list of enums leaves the list, and
// a clashing scalar enum takes another value (clashingValue). The sweep sends what left in another
// copy. An enum that e2e.yaml sets goes first, so its needs win: e2e.yaml wins over a knob.
func (v *sampleValues) setValueRequires(t *crType, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, pinned map[string]bool) error {
	for _, f := range v.fileFieldsFirst(t, prefix) {
		if f.iac == nil || f.enum == nil || len(f.iac.ValueRequires) == 0 || (v.cov != nil && v.cov.coupled[prefix+f.JSON]) {
			continue // no knob, or a when entry of e2e.yaml states what each value needs
		}
		if list, ok := out.get(f.JSON).([]any); ok {
			if err := v.listValueRequires(f, list, prefix, out, full, byAPI, arm, pinned); err != nil {
				return err
			}
			continue
		}
		name, ok := out.get(f.JSON).(string)
		if !ok {
			continue
		}
		met, err := v.meetValueRequires(valueRequiresNamed(f, name), prefix, out, full, byAPI, arm, pinned)
		if err != nil {
			return err
		}
		if !met {
			if err := v.clashingValue(f, name, prefix, out, full, byAPI, arm, pinned); err != nil {
				return err
			}
		}
	}
	return nil
}

// listValueRequires meets the value_requires entry of each item of a list of enums. An item whose
// needs clash with what an earlier value needs leaves the list, and gives back its coverage.
func (v *sampleValues) listValueRequires(f *crField, list []any, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, pinned map[string]bool) error {
	var kept []any
	for _, name := range literalStrings(list) {
		met, err := v.meetValueRequires(valueRequiresNamed(f, name), prefix, out, full, byAPI, arm, pinned)
		if err != nil {
			return err
		}
		if !met && v.fileTouches(prefix+f.JSON) {
			return clashError(prefix, f)
		}
		if met {
			kept = append(kept, name)
		} else if v.record {
			for _, key := range v.cov.literalKeys(f, name) {
				v.cov.unsend(key)
			}
		}
	}
	if len(kept) < len(list) {
		out.set(f.JSON, kept)
	}
	return nil
}

// clashingValue replaces the value of an enum whose needs clash with what an earlier value of the
// object needs. The enum takes its first other value that fits, or leaves the object when it can.
// When neither works, the contract alone cannot make the object, and e2e.yaml has to.
func (v *sampleValues) clashingValue(f *crField, name, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, pinned map[string]bool) error {
	if v.fileTouches(prefix + f.JSON) {
		return clashError(prefix, f) // e2e.yaml sets the value, and only e2e.yaml can change it
	}
	valuePinned, needed := pinned[f.API]
	if valuePinned {
		return clashError(prefix, f) // an earlier rule needs this value of the field
	}
	for _, value := range f.enum.Values {
		if value.Name == name || value.API == enumZero(f) || (v.cov != nil && v.cov.skipped[coverageKey{"enum", f.enum.schema, value.sent()}]) {
			continue
		}
		met, err := v.meetValueRequires(valueRequiresNamed(f, value.Name), prefix, out, full, byAPI, arm, pinned)
		if err != nil {
			return err
		}
		if met {
			v.setSibling(f, out, value.Name)
			return nil
		}
	}
	if v.canLeave(f, prefix) && !needed {
		v.leave(f, out)
		return nil
	}
	return clashError(prefix, f)
}

// fileFieldsFirst returns the fields of the object, the ones that e2e.yaml sets first. A rule of a
// field that the file sets then pins its siblings first, so it wins a clash: e2e.yaml wins over a knob.
func (v *sampleValues) fileFieldsFirst(t *crType, prefix string) []*crField {
	var fixed, rest []*crField
	for _, f := range t.Fields {
		if v.fileTouches(prefix + f.JSON) {
			fixed = append(fixed, f)
		} else {
			rest = append(rest, f)
		}
	}
	return append(fixed, rest...)
}

// pin records that a rule needs the sibling, and its value when the entry states one.
func pin(pinned map[string]bool, r model.IaCRequires) {
	pinned[r.Field] = pinned[r.Field] || statesValue(r)
}

// clashError reports a field whose knobs need a value of a sibling that another rule of the object
// needs with another value, when the field cannot change or leave.
func clashError(prefix string, f *crField) error {
	return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + prefix + f.JSON,
		msg: "the knobs of the object need different values of one sibling, and this field can neither change nor leave: set the values in " + e2eFileName}
}

// statesValue says that a requires entry needs a value of the sibling, not only the sibling.
func statesValue(r model.IaCRequires) bool { return r.HasEquals || len(r.EqualsAny) != 0 }

// valueRequiresNamed returns the value_requires entry of the enum value with the CR name, or nil.
func valueRequiresNamed(f *crField, name string) *model.IaCValueRequires {
	if f.iac == nil || f.enum == nil {
		return nil
	}
	value := enumValueNamed(f.enum, name)
	if value == nil {
		return nil
	}
	for i, e := range f.iac.ValueRequires {
		if e.Value == value.API {
			return &f.iac.ValueRequires[i]
		}
	}
	return nil
}

// meetValueRequires sets the siblings that an enum value needs, and adds them to pinned. It returns
// false, and changes nothing, when a sibling that an earlier value pinned does not have the value
// that this one needs.
func (v *sampleValues) meetValueRequires(entry *model.IaCValueRequires, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, pinned map[string]bool) (bool, error) {
	if entry == nil {
		return true, nil
	}
	if !v.valueFits(entry, prefix, out, full, byAPI, arm, maps.Clone(pinned), map[string]bool{}) {
		return false, nil // the value, or a value that it needs, needs another value of a pinned sibling
	}
	var needed []model.IaCRequires
	for _, r := range entry.Requires {
		sibling := byAPI[r.Field]
		if !v.canSet(sibling, prefix, arm) || v.requireMet(sibling, out, r) {
			continue // the resource skips it, the file or an arm sets it, or it has the value already
		}
		needed = append(needed, r)
	}
	for _, r := range needed {
		sibling := byAPI[r.Field]
		value, err := v.requiredValue(sibling, prefix+sibling.JSON, r, full)
		if err != nil {
			return false, err
		}
		v.setSibling(sibling, out, value)
	}
	for _, r := range entry.Requires {
		if v.canSet(byAPI[r.Field], prefix, arm) {
			pin(pinned, r)
		}
	}
	return true, nil
}

// valueFits says that the object can meet the entry without a change to the value of a pinned
// sibling. An enum sibling that the entry keeps or sets has value_requires entries of its own, so it
// follows them too: a rule then never picks an enum value whose needs clash with what another rule
// needs. seen stops a loop of entries.
func (v *sampleValues) valueFits(entry *model.IaCValueRequires, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, pinned, seen map[string]bool) bool {
	if entry == nil {
		return true
	}
	for _, r := range entry.Requires {
		sibling := byAPI[r.Field]
		if !v.canSet(sibling, prefix, arm) {
			continue
		}
		met := v.requireMet(sibling, out, r)
		if !met && pinned[r.Field] && statesValue(r) {
			return false
		}
		pin(pinned, r)
		if sibling.enum == nil || seen[sibling.API] {
			continue
		}
		name, ok := out.get(sibling.JSON).(string)
		if !met {
			value, err := v.requiredValue(sibling, prefix+sibling.JSON, r, full)
			if err != nil {
				continue // the rule that sets the sibling reports the error
			}
			name, ok = value.(string)
		}
		seen[sibling.API] = true
		if ok && !v.valueFits(valueRequiresNamed(sibling, name), prefix, out, full, byAPI, arm, pinned, seen) {
			return false
		}
	}
	return true
}

// canSet says that a knob rule can set the sibling: the resource has it, no arm states its value,
// and neither e2e.yaml nor a when entry sets it.
func (v *sampleValues) canSet(sibling *crField, prefix string, arm map[string]bool) bool {
	return sibling != nil && !arm[sibling.API] && !v.fileTouches(prefix+sibling.JSON) &&
		(v.cov == nil || !v.cov.coupled[prefix+sibling.JSON])
}

// setSibling gives the sibling the value that a knob rule needs. The sibling has sent its own value
// already, so its coverage is taken back before the new value counts.
func (v *sampleValues) setSibling(sibling *crField, out *omap, value any) {
	if v.record {
		for _, key := range v.cov.literalKeys(sibling, plainJSON(out.get(sibling.JSON))) {
			v.cov.unsend(key)
		}
		v.cov.literal(sibling, value)
	}
	out.set(sibling.JSON, value)
}

// requiredValue makes the value of a sibling that a requires entry names: the value that it states,
// or a made-up one.
func (v *sampleValues) requiredValue(f *crField, path string, r model.IaCRequires, full bool) (any, error) {
	want := r.Equals
	switch {
	case r.HasEquals:
	case len(r.EqualsAny) != 0:
		want = r.EqualsAny[0]
	default:
		return v.field(f, path, full)
	}
	if value, ok := crValue(f, f.typ, want); ok && plainForm(f) {
		return value, nil
	}
	return nil, &shapeError{code: codeE2EInvalid, path: path,
		msg: fmt.Sprintf("the x-coralogix-iac knob needs %v here, which the CR cannot hold: set the value in %s", want, e2eFileName)}
}

func (v *sampleValues) dropConflicts(t *crType, prefix string, out *omap, pinned map[string]bool) {
	for i, f := range t.Fields {
		if out.get(f.JSON) == nil {
			continue
		}
		for _, other := range t.Fields[i+1:] {
			if out.get(other.JSON) == nil || !fieldsConflict(t, f, other) {
				continue
			}
			first, second := f, other
			if slices.Index(t.Fields, other) < slices.Index(t.Fields, f) {
				first, second = other, f
			}
			if v.sweeping && v.record && v.sendsNew(t, second, out) && !v.sendsNew(t, first, out) {
				first, second = second, first // the sweep keeps the field that sends what no spec has sent
			}
			_, needsFirst := pinned[first.API]
			if _, needsSecond := pinned[second.API]; needsSecond && !needsFirst {
				first, second = second, first // an enum value of the object needs this field
			}
			switch {
			case v.canLeave(second, prefix):
				v.leave(second, out)
			case v.canLeave(first, prefix):
				v.leave(first, out)
			}
			if v.fileTouches(prefix+first.JSON) || v.fileTouches(prefix+second.JSON) {
				// e2e.yaml sets one of the two, so no spec sends the other.
				v.cov.skipped[conflictKey(v.cov.owner[t], first)] = true
				v.cov.skipped[conflictKey(v.cov.owner[t], second)] = true
			}
		}
	}
}

// meetRequires makes every field that the object sets meet its requires entries. A sibling that it
// adds can have entries of its own, so it goes over the fields again until nothing changes. A loop
// of entries that never settles stops after as many rounds as the object has fields.
func (v *sampleValues) meetRequires(t *crType, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, base map[string]bool) error {
	for round := 0; round <= len(t.Fields); round++ {
		changed := false
		pinned := maps.Clone(base) // what value_requires pins, and what the fields before need
		for _, f := range v.fileFieldsFirst(t, prefix) {
			if f.iac == nil || len(f.iac.Requires) == 0 || out.get(f.JSON) == nil {
				continue // an arm that the object sets follows its entries too; it never leaves
			}
			for _, r := range f.iac.Requires {
				settable := v.canSet(byAPI[r.Field], prefix, arm)
				if v.requireMet(byAPI[r.Field], out, r) {
					if settable {
						pin(pinned, r)
					}
					continue
				}
				if settable && statesValue(r) && pinned[r.Field] {
					// A field before needs another value of the sibling: this field leaves.
					if arm[f.API] || !v.canLeave(f, prefix) {
						return clashError(prefix, f)
					}
					v.leave(f, out)
					changed = true
					break
				}
				result, err := v.meetRequire(t, f, r, prefix, out, full, byAPI, arm)
				if err != nil {
					return err
				}
				changed = changed || result != requireLeft
				if result == fieldLeft {
					break
				}
				if settable && result == siblingSet {
					pin(pinned, r)
				}
			}
		}
		if !changed {
			return nil
		}
	}
	return nil
}

// meetRequire meets one requires entry that the object does not meet yet. It sets the sibling, or
// takes the field out when it can leave: a field that can leave does, rather than change an enum or
// an object (the sweep keeps sending the other values of the sibling), or add a field that the API
// refuses next to one that the object sets. When neither works, e2e.yaml or an arm sets the sibling,
// and a line of e2e.yaml wins over a knob.
func (v *sampleValues) meetRequire(t *crType, f *crField, r model.IaCRequires, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool) (requireResult, error) {
	sibling := byAPI[r.Field]
	plain := sibling != nil && sibling.enum == nil && sibling.object == nil
	canLeave := !arm[f.API] && v.droppable(f, prefix) // the object keeps the arm that it selects
	if v.canSet(sibling, prefix, arm) && (plain || !canLeave) {
		rivals := conflictsIn(t, sibling, out)
		if len(rivals) == 0 || (!canLeave && v.allDroppable(rivals, prefix)) {
			for _, rival := range rivals {
				out.delete(rival.JSON)
			}
			value, err := v.requiredValue(sibling, prefix+sibling.JSON, r, full)
			if err != nil {
				return requireLeft, err
			}
			v.setSibling(sibling, out, value)
			return siblingSet, nil
		}
	}
	if canLeave {
		out.delete(f.JSON)
		return fieldLeft, nil
	}
	return requireLeft, nil
}

// requireResult is what meetRequire did.
type requireResult int

const (
	requireLeft requireResult = iota // nothing: e2e.yaml or an arm decides the sibling
	siblingSet                       // the sibling has the value that the entry needs
	fieldLeft                        // the field left the object
)

// conflictsIn lists the fields that the object sets and that a conflicts_with entry pairs with the
// field, in either direction.
func conflictsIn(t *crType, f *crField, out *omap) []*crField {
	var rivals []*crField
	for _, other := range t.Fields {
		if other == f || out.get(other.JSON) == nil {
			continue
		}
		if fieldsConflict(t, f, other) {
			rivals = append(rivals, other)
		}
	}
	return rivals
}

func (v *sampleValues) allDroppable(fields []*crField, prefix string) bool {
	for _, f := range fields {
		if !v.droppable(f, prefix) {
			return false
		}
	}
	return true
}

// requireMet says that the object sets the sibling, with a value that the entry allows.
func (v *sampleValues) requireMet(sibling *crField, out *omap, r model.IaCRequires) bool {
	if sibling == nil {
		return false
	}
	got := out.get(sibling.JSON)
	if got == nil {
		return false
	}
	allowed := allowedValues(r)
	if len(allowed) == 0 {
		return true
	}
	for _, want := range allowed {
		if value, ok := crValue(sibling, sibling.typ, want); ok && reflect.DeepEqual(specJSON(value), specJSON(got)) {
			return true
		}
	}
	return false
}

// inConflict says that a conflicts_with knob of the struct names the field, on either side.
func inConflict(t *crType, f *crField) bool {
	return slices.ContainsFunc(t.Fields, func(other *crField) bool { return other != f && fieldsConflict(t, f, other) })
}

// openConflicts says that a struct at or below t has a conflict key that no spec has sent yet.
func (c *coverage) openConflicts(t *crType, seen map[*crType]bool) bool {
	if t == nil || seen[t] {
		return false
	}
	seen[t] = true
	for _, f := range t.Fields {
		if c.open(conflictKey(c.owner[t], f)) || c.openConflicts(f.object, seen) {
			return true
		}
	}
	return false
}

// canLeave says that the field can leave the object: it is optional, the API does not require it,
// and e2e.yaml does not set it.
func (v *sampleValues) canLeave(f *crField, prefix string) bool {
	return f.Optional && !knobRequiredByAPI(f) && !v.fileTouches(prefix+f.JSON)
}

// droppable says that the field can leave the object and sends no enum value or arm, so leaving
// costs no coverage. requires drops only such a field; a conflict can drop any field that can leave.
func (v *sampleValues) droppable(f *crField, prefix string) bool {
	return v.canLeave(f, prefix) && f.enum == nil && f.object == nil
}

// leave takes the field out of the object, and takes back the coverage of its value: the sweep
// sends that value in another copy.
func (v *sampleValues) leave(f *crField, out *omap) {
	if v.record {
		for _, key := range v.cov.literalKeys(f, plainJSON(out.get(f.JSON))) {
			v.cov.unsend(key)
		}
	}
	out.delete(f.JSON)
}

// sendsNew says that the field, as the object holds it, sends a key that no spec before this one
// has sent: its conflict key, or an enum value or arm of its value.
func (v *sampleValues) sendsNew(t *crType, f *crField, out *omap) bool {
	if v.cov.open(conflictKey(v.cov.owner[t], f)) {
		return true
	}
	for _, key := range v.cov.literalKeys(f, plainJSON(out.get(f.JSON))) {
		if !v.cov.before[key] && !v.cov.skipped[key] {
			return true
		}
	}
	return false
}

// fileTouches says that e2e.yaml, or a when entry in force, sets the path or a path below it.
func (v *sampleValues) fileTouches(path string) bool {
	if v.hasValue(path) || v.armForcedBelow(path) {
		return true
	}
	below := func(p string) bool { return strings.HasPrefix(p, path+".") }
	for p := range v.file.Values {
		if below(p) {
			return true
		}
	}
	for p := range v.virtual {
		if below(p) {
			return true
		}
	}
	for _, layer := range v.layers {
		for p := range layer.values {
			if below(p) {
				return true
			}
		}
	}
	return false
}

// plainJSON turns a spec value, which can hold ordered objects, into plain maps and lists, the form
// that literalKeys reads.
func plainJSON(value any) any {
	var out any
	if err := json.Unmarshal([]byte(specJSON(value)), &out); err != nil {
		return value
	}
	return out
}

// specJSON is the JSON text of a spec value, to compare two values.
func specJSON(value any) string {
	b, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(b)
}

func enumValueNamed(m *enumMap, name string) *enumValue {
	for i := range m.Values {
		if m.Values[i].Name == name {
			return &m.Values[i]
		}
	}
	return nil
}
