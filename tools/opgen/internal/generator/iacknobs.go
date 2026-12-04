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
	// pinned holds the siblings that a rule of the round needs, and the values that it allows.
	for round := 0; round <= len(t.Fields); round++ {
		before := specJSON(out)
		pinned := pins{}
		if err := v.pinKeptFields(t, prefix, out, byAPI, arm, pinned); err != nil {
			return err
		}
		if err := v.setValueRequires(t, prefix, out, full, byAPI, arm, pinned); err != nil {
			return err
		}
		if err := v.dropConflicts(t, prefix, out, arm, pinned); err != nil {
			return err
		}
		if err := v.meetRequires(t, prefix, out, full, byAPI, arm, pinned); err != nil {
			return err
		}
		if specJSON(out) == before {
			break
		}
	}
	if err := v.checkKnobRules(t, prefix, out, byAPI, arm); err != nil {
		return err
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

// pinKeptFields pins what the requires entries of a field need, and what those needs need in turn,
// when the object keeps the field: the API requires it, e2e.yaml sets it, or it is the arm that the
// object selects. An enum value then never takes a value of a sibling that such a field needs. The
// selected arm pins what its enum values need too, so the arm keeps them.
func (v *sampleValues) pinKeptFields(t *crType, prefix string, out *omap, byAPI map[string]*crField, arm map[string]bool, pinned pins) error {
	for _, f := range v.fileFieldsFirst(t, prefix) {
		if f.iac == nil || out.get(f.JSON) == nil || (!arm[f.API] && v.canLeave(f, prefix)) {
			continue
		}
		needs := slices.Clone(f.iac.Requires)
		if arm[f.API] && f.enum != nil {
			for _, name := range literalStrings(out.get(f.JSON)) {
				if entry := valueRequiresNamed(f, name); entry != nil {
					needs = append(needs, entry.Requires...)
				}
			}
		}
		if len(needs) == 0 {
			continue
		}
		trial := maps.Clone(pinned)
		if !v.valueFits(t, needs, prefix, out, byAPI, arm, trial, map[string]bool{}) {
			return clashError(prefix, f)
		}
		maps.Copy(pinned, trial)
	}
	return nil
}

// checkKnobRules fails when the rules end with an object that breaks one: a field without a sibling
// that it needs, an enum value without what it needs, or both sides of a conflict. A rule whose
// sibling e2e.yaml or an arm sets is the file's to meet, so it is not checked.
func (v *sampleValues) checkKnobRules(t *crType, prefix string, out *omap, byAPI map[string]*crField, arm map[string]bool) error {
	broken := func(reqs []model.IaCRequires) bool {
		return slices.ContainsFunc(reqs, func(r model.IaCRequires) bool {
			sibling := byAPI[r.Field]
			return v.canSet(sibling, prefix, arm) && !v.requireMet(sibling, out, r)
		})
	}
	for i, f := range t.Fields {
		if f.iac == nil || out.get(f.JSON) == nil {
			continue
		}
		bad := broken(f.iac.Requires)
		if f.enum != nil && (v.cov == nil || !v.cov.coupled[prefix+f.JSON]) {
			for _, name := range literalStrings(out.get(f.JSON)) {
				if entry := valueRequiresNamed(f, name); entry != nil && broken(entry.Requires) {
					bad = true
				}
			}
		}
		for _, other := range t.Fields[i+1:] {
			if out.get(other.JSON) != nil && fieldsConflict(t, f, other) {
				bad = true
			}
		}
		if bad {
			return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + prefix + f.JSON,
				msg: "the x-coralogix-iac knobs of the object cannot all hold in one spec: set the values in " + e2eFileName}
		}
	}
	return nil
}

// checkExample fails when a knob example of an object breaks a knob rule of the object, or leaves out
// a field that the object needs. The full spec sends the example as it is, so no rule fixes it.
func (v *sampleValues) checkExample(f *crField, path string, value any) error {
	object, ok := value.(*omap)
	if !ok || f.object == nil {
		return nil
	}
	byAPI, arm := map[string]*crField{}, map[string]bool{}
	for _, child := range f.object.Fields {
		byAPI[child.API] = child
	}
	for _, g := range f.object.groups {
		for _, a := range g.Arms {
			arm[a] = true
		}
	}
	for _, child := range f.object.Fields {
		if object.get(child.JSON) == nil && !arm[child.API] && (!child.Optional || knobRequiredByAPI(child)) {
			return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + path,
				msg: "the x-coralogix-iac example of the field leaves out " + child.JSON + ", which the object needs: fix the example, or set the value in " + e2eFileName}
		}
		if err := v.checkExample(child, path+"."+child.JSON, object.get(child.JSON)); err != nil {
			return err
		}
	}
	if err := v.checkKnobRules(f.object, path+".", object, byAPI, arm); err != nil {
		return &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + path,
			msg: "the x-coralogix-iac example of the field breaks a knob rule of the object: fix the example, or set the value in " + e2eFileName}
	}
	return nil
}

// setValueRequires returns the API names of the siblings that an enum value of the object needs,
// which a conflict keeps. A sibling that one value needs holds for the whole object: a later value
// that needs another value of it clashes. A clashing item of a list of enums leaves the list, and
// a clashing scalar enum takes another value (clashingValue). The sweep sends what left in another
// copy. An enum that e2e.yaml sets goes first, so its needs win: e2e.yaml wins over a knob.
func (v *sampleValues) setValueRequires(t *crType, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, pinned pins) error {
	for _, f := range v.fileFieldsFirst(t, prefix) {
		if f.iac == nil || f.enum == nil || len(f.iac.ValueRequires) == 0 || (v.cov != nil && v.cov.coupled[prefix+f.JSON]) {
			continue // no knob, or a when entry of e2e.yaml states what each value needs
		}
		if list, ok := out.get(f.JSON).([]any); ok {
			if err := v.listValueRequires(t, f, list, prefix, out, full, byAPI, arm, pinned); err != nil {
				return err
			}
			continue
		}
		name, ok := out.get(f.JSON).(string)
		if !ok {
			continue
		}
		met, err := v.meetValueRequires(t, valueRequiresNamed(f, name), prefix, out, full, byAPI, arm, pinned)
		if err != nil {
			return err
		}
		if !met {
			if err := v.clashingValue(t, f, name, prefix, out, full, byAPI, arm, pinned); err != nil {
				return err
			}
		}
	}
	return nil
}

// listValueRequires meets the value_requires entry of each item of a list of enums. An item whose
// needs clash with what an earlier value needs leaves the list, and gives back its coverage.
func (v *sampleValues) listValueRequires(t *crType, f *crField, list []any, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, pinned pins) error {
	kept := []any{} // never nil: a required list that loses every item is sent as [], not null
	for _, name := range literalStrings(list) {
		met, err := v.meetValueRequires(t, valueRequiresNamed(f, name), prefix, out, full, byAPI, arm, pinned)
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
		var err error
		if kept, err = v.refillList(t, f, kept, prefix, out, full, byAPI, arm, pinned); err != nil {
			return err
		}
		if len(kept) == 0 && v.removable(f, prefix, arm, pinned) {
			v.leave(f, out) // an optional list without items leaves the object
			return nil
		}
		out.set(f.JSON, kept)
	}
	return nil
}

// refillList adds enum values that fit to a list that lost items below its contract minimum, so the
// list keeps the size that the CRD requires. When no value fits, e2e.yaml has to set the list.
func (v *sampleValues) refillList(t *crType, f *crField, kept []any, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, pinned pins) ([]any, error) {
	least := int64(0)
	if f.typ != nil && f.typ.MinItems != nil {
		least = *f.typ.MinItems
	}
	if arm[f.API] {
		least = max(least, 1) // the selected arm stays in the object, with an item
	}
	for _, value := range f.enum.Values {
		if int64(len(kept)) >= least {
			break
		}
		if slices.Contains(kept, any(value.Name)) || value.API == enumZero(f) || (v.cov != nil && v.cov.skipped[coverageKey{"enum", f.enum.schema, value.sent()}]) {
			continue
		}
		met, err := v.meetValueRequires(t, valueRequiresNamed(f, value.Name), prefix, out, full, byAPI, arm, pinned)
		if err != nil {
			return nil, err
		}
		if !met {
			continue
		}
		kept = append(kept, value.Name)
		if v.record {
			for _, key := range v.cov.literalKeys(f, value.Name) {
				v.cov.mark(key)
			}
		}
	}
	if int64(len(kept)) < least {
		return nil, clashError(prefix, f)
	}
	return kept, nil
}

// clashingValue replaces the value of an enum whose needs clash with what an earlier value of the
// object needs. The enum takes its first other value that fits, or leaves the object when it can.
// When neither works, the contract alone cannot make the object, and e2e.yaml has to.
func (v *sampleValues) clashingValue(t *crType, f *crField, name, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, pinned pins) error {
	if v.fileTouches(prefix + f.JSON) {
		return clashError(prefix, f) // e2e.yaml sets the value, and only e2e.yaml can change it
	}
	for _, value := range f.enum.Values {
		if value.Name == name || value.API == enumZero(f) || (v.cov != nil && v.cov.skipped[coverageKey{"enum", f.enum.schema, value.sent()}]) ||
			!pinned.allows(f.API, value.API) {
			continue // the value is the one that clashes, the zero value, skipped, or another rule needs another value
		}
		met, err := v.meetValueRequires(t, valueRequiresNamed(f, value.Name), prefix, out, full, byAPI, arm, pinned)
		if err != nil {
			return err
		}
		if met {
			v.setSibling(f, out, value.Name)
			return nil
		}
	}
	if v.removable(f, prefix, arm, pinned) {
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

// pins holds the siblings that the rules of an object need, by API name. A nil entry means that a
// rule needs the sibling with any value; otherwise the entry lists the values that every rule allows.
type pins map[string][]any

// add records what a requires entry needs of its sibling.
func (p pins) add(r model.IaCRequires) {
	cur, ok := p[r.Field]
	switch {
	case !statesValue(r):
		if !ok {
			p[r.Field] = nil
		}
	case cur == nil:
		p[r.Field] = slices.Clone(allowedValues(r))
	default:
		both := make([]any, 0, len(cur))
		for _, value := range cur {
			if containsValue(allowedValues(r), value) {
				both = append(both, value)
			}
		}
		p[r.Field] = both
	}
}

// clashes says that the entry needs a value of its sibling that no rule before allows.
func (p pins) clashes(r model.IaCRequires) bool {
	return statesValue(r) && p[r.Field] != nil && !slices.ContainsFunc(allowedValues(r), func(want any) bool { return containsValue(p[r.Field], want) })
}

// allows says that every rule allows the value of the sibling.
func (p pins) allows(field string, value any) bool {
	return p[field] == nil || containsValue(p[field], value)
}

// needsARival says that a rule needs a field that the API refuses next to the sibling.
func (p pins) needsARival(t *crType, sibling *crField, byAPI map[string]*crField) bool {
	for name := range p {
		if other := byAPI[name]; other != nil && other != sibling && fieldsConflict(t, sibling, other) {
			return true
		}
	}
	return false
}

// narrow keeps the values of an equalsAny entry that every rule allows, so the value that the entry
// sets meets the other rules too.
func (p pins) narrow(r model.IaCRequires) model.IaCRequires {
	if r.HasEquals || len(r.EqualsAny) == 0 || p[r.Field] == nil {
		return r
	}
	var both []any
	for _, value := range r.EqualsAny {
		if containsValue(p[r.Field], value) {
			both = append(both, value)
		}
	}
	if len(both) != 0 {
		r.EqualsAny = both
	}
	return r
}

// needs says that a rule needs the sibling.
func (p pins) needs(field string) bool {
	_, ok := p[field]
	return ok
}

func containsValue(values []any, value any) bool {
	return slices.ContainsFunc(values, func(v any) bool { return reflect.DeepEqual(v, value) })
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
func (v *sampleValues) meetValueRequires(t *crType, entry *model.IaCValueRequires, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, pinned pins) (bool, error) {
	if entry == nil {
		return true, nil
	}
	trial := maps.Clone(pinned)
	if !v.valueFits(t, entry.Requires, prefix, out, byAPI, arm, trial, map[string]bool{}) {
		return false, nil // the value, or a value or field that it needs, needs another value of a pinned sibling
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
		value, err := v.requiredValue(sibling, prefix+sibling.JSON, trial.narrow(r), full)
		if err != nil {
			return false, err
		}
		v.setSibling(sibling, out, value)
	}
	maps.Copy(pinned, trial) // what the value needs, also through the values and fields that it needs
	return true, nil
}

// valueFits says that the object can meet the requires entries without a value of a sibling that
// a rule before does not allow, and adds what they need to pinned. A sibling that an entry keeps or
// sets has needs of its own: the value_requires entry of its enum value, and its requires entries.
// It follows them too, so a rule never picks a value whose needs clash with what another rule needs.
// seen stops a loop of entries.
func (v *sampleValues) valueFits(t *crType, entries []model.IaCRequires, prefix string, out *omap, byAPI map[string]*crField, arm map[string]bool, pinned pins, seen map[string]bool) bool {
	for _, r := range entries {
		sibling := byAPI[r.Field]
		if !v.canSet(sibling, prefix, arm) {
			continue
		}
		if pinned.clashes(r) || pinned.needsARival(t, sibling, byAPI) {
			return false
		}
		pinned.add(r)
		if seen[sibling.API] {
			continue
		}
		seen[sibling.API] = true
		if sibling.iac != nil && !v.valueFits(t, sibling.iac.Requires, prefix, out, byAPI, arm, pinned, seen) {
			return false
		}
		if sibling.enum == nil {
			continue
		}
		name, ok := out.get(sibling.JSON).(string)
		if !v.requireMet(sibling, out, r) {
			if !statesValue(r) {
				continue // the rule that sets the sibling picks the value, and the enum's own rule replaces one that clashes
			}
			// The probe reads the value from the entry, never from field(): field() records coverage.
			value, _ := crValue(sibling, sibling.typ, allowedValues(r)[0])
			name, ok = value.(string)
		}
		if entry := valueRequiresNamed(sibling, name); ok && entry != nil && !v.valueFits(t, entry.Requires, prefix, out, byAPI, arm, pinned, seen) {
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

func (v *sampleValues) dropConflicts(t *crType, prefix string, out *omap, arm map[string]bool, pinned pins) error {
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
			if pinned.needs(second.API) && !pinned.needs(first.API) {
				first, second = second, first // an enum value of the object needs this field
			}
			// The object keeps the arm that it selects, and a field that a rule needs: the other side
			// leaves. value_requires never picks two values that need both sides, so only e2e.yaml can.
			switch {
			case v.removable(second, prefix, arm, pinned):
				v.leave(second, out)
			case v.removable(first, prefix, arm, pinned):
				v.leave(first, out)
			default:
				// Neither side can leave: the API requires both, e2e.yaml sets both, or rules need both.
				return clashError(prefix, second)
			}
			if v.fileTouches(prefix+first.JSON) || v.fileTouches(prefix+second.JSON) {
				// e2e.yaml sets one of the two, so no spec sends the other.
				v.cov.skipped[conflictKey(v.cov.owner[t], first)] = true
				v.cov.skipped[conflictKey(v.cov.owner[t], second)] = true
			}
		}
	}
	return nil
}

// meetRequires makes every field that the object sets meet its requires entries. A sibling that it
// adds can have entries of its own, so it goes over the fields again until nothing changes. A loop
// of entries that never settles stops after as many rounds as the object has fields.
func (v *sampleValues) meetRequires(t *crType, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, base pins) error {
	for round := 0; round <= len(t.Fields); round++ {
		changed := false
		pinned := maps.Clone(base) // what value_requires pins, and what the fields before need
		for _, f := range v.fileFieldsFirst(t, prefix) {
			if f.iac == nil || len(f.iac.Requires) == 0 || out.get(f.JSON) == nil {
				continue // an arm that the object sets follows its entries too; it never leaves
			}
			for _, r := range f.iac.Requires {
				settable := v.canSet(byAPI[r.Field], prefix, arm)
				if settable && pinned.clashes(r) {
					// A rule before needs another value of the sibling: this field leaves, unless the
					// object selects it as an arm or a rule needs it.
					if !v.removable(f, prefix, arm, pinned) {
						return clashError(prefix, f)
					}
					v.leave(f, out)
					changed = true
					break
				}
				if v.requireMet(byAPI[r.Field], out, r) {
					if settable {
						pinned.add(r)
					}
					continue
				}
				result, err := v.meetRequire(t, f, r, prefix, out, full, byAPI, arm, pinned)
				if err != nil {
					return err
				}
				changed = changed || result != requireLeft
				if result == fieldLeft {
					break
				}
				if settable && result == siblingSet {
					pinned.add(r)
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
func (v *sampleValues) meetRequire(t *crType, f *crField, r model.IaCRequires, prefix string, out *omap, full bool, byAPI map[string]*crField, arm map[string]bool, pinned pins) (requireResult, error) {
	sibling := byAPI[r.Field]
	plain := sibling != nil && sibling.enum == nil && sibling.object == nil
	// droppable: a plain field that can leave. It leaves rather than change an enum or an object,
	// and leaving costs no coverage.
	droppable := func(f *crField) bool { return v.removable(f, prefix, arm, pinned) && f.enum == nil && f.object == nil }
	canLeave := droppable(f)
	if v.canSet(sibling, prefix, arm) && (plain || !canLeave) {
		rivals := conflictsIn(t, sibling, out)
		if len(rivals) == 0 || (!canLeave && !slices.ContainsFunc(rivals, func(r *crField) bool { return !droppable(r) })) {
			for _, rival := range rivals {
				v.leave(rival, out)
			}
			value, err := v.requiredValue(sibling, prefix+sibling.JSON, pinned.narrow(r), full)
			if err != nil {
				return requireLeft, err
			}
			v.setSibling(sibling, out, value)
			return siblingSet, nil
		}
	}
	if canLeave {
		v.leave(f, out)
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

// removable says that a knob rule may take the field out of the object. Every rule that takes a
// field out asks this one question: the field can leave (canLeave), it is not the arm that the
// object selects, and no rule of the object needs it.
func (v *sampleValues) removable(f *crField, prefix string, arm map[string]bool, pinned pins) bool {
	return !arm[f.API] && !pinned.needs(f.API) && v.canLeave(f, prefix)
}

// canLeave says that the field can leave the object: it is optional, the API does not require it,
// and e2e.yaml does not set it.
func (v *sampleValues) canLeave(f *crField, prefix string) bool {
	return f.Optional && !knobRequiredByAPI(f) && !v.fileTouches(prefix+f.JSON)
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
// A part of a knob example is not a value of the file: a knob rule can change it.
func (v *sampleValues) fileTouches(path string) bool {
	if (v.hasValue(path) && !v.exampleParts[path]) || v.armForcedBelow(path) {
		return true
	}
	below := func(p string) bool { return strings.HasPrefix(p, path+".") }
	for p := range v.file.Values {
		if below(p) {
			return true
		}
	}
	for p := range v.virtual {
		if below(p) && !v.exampleParts[p] {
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
