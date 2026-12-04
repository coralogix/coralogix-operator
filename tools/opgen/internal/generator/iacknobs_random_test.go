package generator

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// The knob rules make the e2e specs of random kinds. A kind has plain, enum, and enum-list fields,
// maybe a nested object with an example, and maybe a oneOf whose arms are a string, an enum list, or
// an object. Its knobs are random requires, value_requires, conflicts_with, required_by_api, and
// minItems, and e2e.yaml may fix one value. Generation may refuse a kind, but every spec that it
// writes must keep every knob rule, every selected arm, and every list size, and must hold every
// enum value, arm, and conflict side that it counts as sent. The check is written apart from the
// generator, so a path that the rules forget to protect fails here, not in review.
func TestKnobRulesOfRandomKinds(t *testing.T) {
	t.Parallel()
	const kinds = 4000
	made, failed := 0, 0
	report := func(seed uint64, d *kindData, file *e2eFile, msg string) {
		if failed++; failed <= 8 {
			t.Errorf("seed %d: %s\nvalues: %v\n%s", seed, msg, file.Values, describeType(d.Spec, ""))
		}
	}
	for seed := range uint64(kinds) {
		r := rand.New(rand.NewPCG(seed, 7))
		d := randomKind(r)
		file := randomFile(r, d.Spec)
		v := &sampleValues{file: file, used: map[string]bool{}}
		full, minimal, steps, err := v.specs(d)
		if err != nil {
			if !errors.As(err, new(*shapeError)) {
				report(seed, d, file, err.Error())
			}
			continue
		}
		made++
		copies := []sweepCopy{{spec: full, keys: v.fullKeys}, {spec: minimal}}
		for _, step := range steps {
			copies = append(copies, step...)
		}
		for _, c := range copies {
			for _, problem := range knobRuleProblems(d.Spec, c.spec, file, "") {
				report(seed, d, file, "spec "+specJSON(c.spec)+": "+problem)
			}
			for _, key := range c.keys {
				if !specSends(d.Spec, c.spec, key) {
					report(seed, d, file, fmt.Sprintf("spec %s counts %v, which it does not send", specJSON(c.spec), key))
				}
			}
		}
	}
	t.Logf("%d of %d random kinds made specs", made, kinds)
	if made < kinds/4 {
		t.Errorf("only %d of %d random kinds made specs: the test checks too little", made, kinds)
	}
}

func randomKind(r *rand.Rand) *kindData {
	spec := randomType(r, "", 3+r.IntN(4))
	if r.IntN(3) == 0 {
		inner := randomType(r, "o", 2+r.IntN(2))
		if r.IntN(2) == 0 {
			for i := range 2 {
				inner.Fields = append(inner.Fields, plainField(fmt.Sprintf("oarm%d", i)))
			}
			inner.groups = []model.OneOfGroup{{Arms: []string{"oarm0", "oarm1"}, AllowNone: r.IntN(2) == 0}}
		}
		obj := objectField("obj", model.Object, inner)
		shape := r.IntN(3) // an object, a list of objects, or a map of objects
		switch shape {
		case 1:
			obj.typ = &model.Type{Kind: model.List, Elem: obj.typ}
		case 2:
			obj.typ = &model.Type{Kind: model.Map, Elem: obj.typ}
		}
		if r.IntN(2) == 0 {
			example := map[string]any{}
			for _, f := range inner.Fields {
				switch {
				case f.enum != nil && f.typ.Kind == model.Enum:
					example[f.JSON] = f.enum.Values[r.IntN(3)].API
				case f.typ.Kind == model.Number:
					example[f.JSON] = []float64{0.5, 2}[r.IntN(2)]
				case isArm(inner, f):
					if r.IntN(3) != 0 { // an example sets no arm, one, or both
						example[f.JSON] = "x"
					}
				case f.typ.Kind == model.String:
					example[f.JSON] = []string{"x", "y"}[r.IntN(2)]
				}
			}
			var value any = example
			switch shape {
			case 1:
				value = []any{example}
			case 2:
				value = map[string]any{"primary": example}
			}
			obj.iac = &model.IaCHints{Examples: []any{value}}
		}
		spec.Fields = append(spec.Fields, obj)
	}
	if r.IntN(2) == 0 {
		var arms []string
		for i := range 2 {
			name := fmt.Sprintf("arm%d", i)
			var f *crField
			switch r.IntN(3) {
			case 0:
				f = plainField(name)
			case 1:
				f = enumListField(name, strings.ToUpper(name), name+"a", name+"b")
				addValueRequires(r, f, spec)
			default:
				inner := randomType(r, name+"o", 2)
				for _, child := range inner.Fields {
					child.Optional = true
					child.iac.RequiredByAPI = false
				}
				f = objectField(name, model.Object, inner)
			}
			spec.Fields = append(spec.Fields, f)
			arms = append(arms, name)
		}
		spec.groups = []model.OneOfGroup{{Arms: arms}}
	}
	for _, f := range spec.Fields {
		if f.iac == nil {
			f.iac = &model.IaCHints{}
		}
		if f.object == nil && !isArm(spec, f) && r.IntN(4) == 0 {
			f.iac.Requires = append(f.iac.Requires, randomRequire(r, f, spec))
		}
		if isArm(spec, f) && r.IntN(3) == 0 {
			f.iac.Requires = append(f.iac.Requires, randomRequire(r, f, spec))
		}
		if r.IntN(7) == 0 {
			if other := spec.Fields[r.IntN(len(spec.Fields))]; other != f && (!isArm(spec, f) || !isArm(spec, other)) {
				f.iac.ConflictsWith = []string{other.API}
			}
		}
	}
	return &kindData{Kind: "Thing", Spec: spec}
}

// randomType makes a struct of plain, enum, and enum-list fields with random knobs. The first two
// fields are plain, so every requires knob has a target.
func randomType(r *rand.Rand, prefix string, n int) *crType {
	t := &crType{Name: "T" + prefix, schema: "T" + prefix}
	for i := range n {
		name := fmt.Sprintf("%sf%d", prefix, i)
		var f *crField
		switch kind := r.IntN(4); {
		case i < 2 || kind <= 1:
			f = plainField(name)
		case kind == 2 && r.IntN(3) == 0:
			f = plainField(name)
			f.typ = &model.Type{Kind: model.Number, Format: "double"}
			if r.IntN(2) == 0 {
				f.iac = &model.IaCHints{Examples: []any{[]float64{0.5, 2}[r.IntN(2)]}}
			}
		case kind == 2:
			f = enumField(name, strings.ToUpper(name), name+"a", name+"b", name+"c")
		default:
			f = enumListField(name, strings.ToUpper(name), name+"a", name+"b", name+"c")
			if r.IntN(2) == 0 {
				least := int64(1 + r.IntN(2))
				f.typ.MinItems = &least
			}
		}
		f.Optional = r.IntN(5) != 0
		if f.iac == nil {
			f.iac = &model.IaCHints{}
		}
		f.iac.RequiredByAPI = f.Optional && r.IntN(8) == 0
		t.Fields = append(t.Fields, f)
	}
	for _, f := range t.Fields {
		if r.IntN(3) == 0 {
			f.iac.Requires = append(f.iac.Requires, randomRequire(r, f, t))
		}
		if f.enum != nil {
			addValueRequires(r, f, t)
		}
	}
	return t
}

func plainField(name string) *crField {
	return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}, iac: &model.IaCHints{}}
}

func addValueRequires(r *rand.Rand, f *crField, t *crType) {
	if f.iac == nil {
		f.iac = &model.IaCHints{}
	}
	if r.IntN(2) == 0 {
		return
	}
	for _, value := range f.enum.Values {
		entry := model.IaCValueRequires{Value: value.API}
		if r.IntN(2) == 0 {
			entry.Requires = []model.IaCRequires{randomRequire(r, f, t)}
		}
		f.iac.ValueRequires = append(f.iac.ValueRequires, entry)
	}
}

// randomRequire names a plain or enum sibling of the struct, with any value, one value, or a set.
func randomRequire(r *rand.Rand, self *crField, t *crType) model.IaCRequires {
	var targets []*crField
	for _, f := range t.Fields {
		// An arm is never a target: the other arm of a oneOf cannot come with it.
		armName := len(f.API) == 4 && strings.HasPrefix(f.API, "arm")
		if f != self && !isArm(t, f) && !armName && (f.typ.Kind == model.String || f.typ.Kind == model.Enum || f.typ.Kind == model.Number) {
			targets = append(targets, f)
		}
	}
	target := targets[r.IntN(len(targets))]
	req := model.IaCRequires{Field: target.API}
	switch {
	case r.IntN(3) == 0:
	case target.enum != nil && r.IntN(2) == 0:
		req.EqualsAny = []any{target.enum.Values[r.IntN(3)].API, target.enum.Values[r.IntN(3)].API}
	case target.enum != nil:
		req.Equals, req.HasEquals = target.enum.Values[r.IntN(3)].API, true
	case target.typ.Kind == model.Number:
		req.Equals, req.HasEquals = []float64{0.5, 2}[r.IntN(2)], true
	default:
		req.Equals, req.HasEquals = []string{"x", "y"}[r.IntN(2)], true
	}
	return req
}

// randomFile fixes one plain value of the spec in e2e.yaml, sometimes.
func randomFile(r *rand.Rand, t *crType) *e2eFile {
	file := &e2eFile{}
	if r.IntN(4) == 0 {
		f := t.Fields[r.IntN(2)]
		file.Values = map[string]any{f.JSON: []string{"x", "y"}[r.IntN(2)]}
	}
	return file
}

func isArm(t *crType, f *crField) bool {
	return slices.ContainsFunc(t.groups, func(g model.OneOfGroup) bool { return slices.Contains(g.Arms, f.API) })
}

// knobRuleProblems lists the rules that the object breaks. A rule whose sibling e2e.yaml sets is the
// file's to meet, as the generator documents.
func knobRuleProblems(t *crType, spec *omap, file *e2eFile, prefix string) []string {
	var problems []string
	byAPI := map[string]*crField{}
	for _, f := range t.Fields {
		byAPI[f.API] = f
	}
	meets := func(r model.IaCRequires) bool {
		sibling := byAPI[r.Field]
		if _, fixed := file.Values[prefix+sibling.JSON]; fixed {
			return true
		}
		got := spec.get(sibling.JSON)
		if got == nil {
			return false
		}
		allowed := r.EqualsAny
		if r.HasEquals {
			allowed = []any{r.Equals}
		}
		if len(allowed) == 0 {
			return true
		}
		for _, want := range allowed {
			if sibling.enum != nil {
				if value := enumValueNamed(sibling.enum, fmt.Sprint(got)); value != nil && value.API == want {
					return true
				}
			} else if got == want || (sibling.typ.Kind == model.Number && sameNumber(got, want)) {
				return true
			}
		}
		return false
	}
	for i, f := range t.Fields {
		value := spec.get(f.JSON)
		if value == nil {
			if !isArm(t, f) && (!f.Optional || f.iac.RequiredByAPI) {
				problems = append(problems, prefix+f.JSON+" is required and missing")
			}
			if slices.Contains(spec.keys, f.JSON) {
				problems = append(problems, prefix+f.JSON+" is null")
			}
			continue
		}
		if f.typ.Kind == model.Number && !admissibleQuantity(value) {
			problems = append(problems, fmt.Sprintf("%s%s is %#v, which a resource.Quantity does not admit", prefix, f.JSON, value))
		}
		if list, ok := value.([]any); ok && f.typ.MinItems != nil && int64(len(list)) < *f.typ.MinItems {
			problems = append(problems, fmt.Sprintf("%s%s has %d items, below minItems %d", prefix, f.JSON, len(list), *f.typ.MinItems))
		}
		for _, object := range objectsOf(f, value) {
			problems = append(problems, knobRuleProblems(f.object, object, file, prefix+f.JSON+".")...)
		}
		for _, r := range f.iac.Requires {
			if !meets(r) {
				problems = append(problems, fmt.Sprintf("%s%s requires %+v", prefix, f.JSON, r))
			}
		}
		if f.enum != nil {
			for _, name := range literalStrings(value) {
				if entry := valueRequiresNamed(f, name); entry != nil {
					for _, r := range entry.Requires {
						if !meets(r) {
							problems = append(problems, fmt.Sprintf("%s%s=%s requires %+v", prefix, f.JSON, name, r))
						}
					}
				}
			}
		}
		for _, other := range t.Fields[i+1:] {
			if spec.get(other.JSON) != nil && (slices.Contains(f.iac.ConflictsWith, other.API) || slices.Contains(other.iac.ConflictsWith, f.API)) {
				problems = append(problems, prefix+f.JSON+" conflicts with "+other.JSON)
			}
		}
	}
	for _, g := range t.groups {
		set := 0
		for _, a := range g.Arms {
			if spec.get(byAPI[a].JSON) != nil {
				set++
			}
		}
		if set > 1 || (set == 0 && !g.AllowNone) {
			problems = append(problems, fmt.Sprintf("%d arms of %v are set", set, g.Arms))
		}
	}
	return problems
}

// specSends says that the spec holds what a coverage key counts: the enum value, or the field of an
// arm or of a conflict side. Field and enum names are unique in a random kind.
func specSends(t *crType, spec *omap, key coverageKey) bool {
	for _, f := range t.Fields {
		value := spec.get(f.JSON)
		if value == nil {
			continue
		}
		switch {
		case key.kind != "enum" && f.API == key.name:
			return true
		case key.kind == "enum" && f.enum != nil && f.enum.schema == key.component:
			for _, name := range literalStrings(value) {
				if v := enumValueNamed(f.enum, name); v != nil && v.sent() == key.name {
					return true
				}
			}
		}
		for _, object := range objectsOf(f, value) {
			if specSends(f.object, object, key) {
				return true
			}
		}
	}
	return false
}

func describeType(t *crType, indent string) string {
	var b strings.Builder
	for _, f := range t.Fields {
		fmt.Fprintf(&b, "%s  %s kind=%s optional=%v arm=%v", indent, f.API, f.typ.Kind, f.Optional, isArm(t, f))
		if f.typ.MinItems != nil {
			fmt.Fprintf(&b, " minItems=%d", *f.typ.MinItems)
		}
		if f.iac != nil {
			fmt.Fprintf(&b, " byAPI=%v requires=%+v conflicts=%v examples=%v", f.iac.RequiredByAPI, f.iac.Requires, f.iac.ConflictsWith, f.iac.Examples)
			for _, e := range f.iac.ValueRequires {
				if len(e.Requires) != 0 {
					fmt.Fprintf(&b, " %s->%+v", e.Value, e.Requires)
				}
			}
		}
		b.WriteString("\n")
		if f.object != nil {
			b.WriteString(describeType(f.object, indent+"  "))
		}
	}
	return b.String()
}

// A kind of plain, number and enum scalars whose knobs can all hold in one spec never fails with the knob
// error: the search finds that spec. A brute force over the values decides if one exists.
func TestKnobRulesThatCanHoldAreNeverRefused(t *testing.T) {
	t.Parallel()
	const kinds = 4000
	checked := 0
	for seed := range uint64(kinds) {
		r := rand.New(rand.NewPCG(seed, 7))
		d := randomKind(r)
		file := randomFile(r, d.Spec)
		spec, ok := keptSpec(d.Spec)
		if !ok || len(file.Values) > 0 {
			continue
		}
		checked++
		v := &sampleValues{file: file, used: map[string]bool{}}
		if _, _, _, err := v.specs(d); err != nil && strings.Contains(err.Error(), "knobs of the object cannot all hold") {
			t.Errorf("seed %d: %v, but %s keeps every rule\n%s", seed, err, specJSON(spec), describeType(d.Spec, ""))
		}
	}
	if checked < kinds/10 {
		t.Errorf("only %d of %d random kinds are scalar: the test checks too little", checked, kinds)
	}
}

// keptSpec looks for a spec that keeps every rule: each field absent (when it can be) or one of the
// values that the rules name. ok is false for a kind that has a field other than a plain, number or enum scalar,
// or when no spec keeps the rules.
func keptSpec(t *crType) (*omap, bool) {
	var options [][]any
	for _, f := range t.Fields {
		var values []any
		if f.Optional && !knobRequiredByAPI(f) || isArm(t, f) {
			values = append(values, nil)
		}
		switch f.typ.Kind {
		case model.String:
			values = append(values, "x", "y", "z")
		case model.Enum:
			for _, value := range f.enum.Values {
				values = append(values, value.Name)
			}
		case model.Number:
			values = append(values, int64(1), int64(2), "0.5")
		case model.Bool, model.Integer, model.Object, model.OneOf, model.List, model.Set, model.Map:
			return nil, false
		}
		options = append(options, values)
	}
	index := make([]int, len(options))
	for {
		spec := &omap{}
		for i, f := range t.Fields {
			if value := options[i][index[i]]; value != nil {
				spec.set(f.JSON, value)
			}
		}
		if len(knobRuleProblems(t, spec, &e2eFile{}, "")) == 0 {
			return spec, true
		}
		i := 0
		for ; i < len(index); i++ {
			if index[i]++; index[i] < len(options[i]) {
				break
			}
			index[i] = 0
		}
		if i == len(index) {
			return nil, false
		}
	}
}

// objectsOf lists the objects of an object field: the value itself, each list item, or each map entry.
func objectsOf(f *crField, value any) []*omap {
	if f.object == nil {
		return nil
	}
	var objects []*omap
	switch f.typ.Kind {
	case model.Object, model.OneOf:
		if object, ok := value.(*omap); ok {
			objects = append(objects, object)
		}
	case model.List, model.Set:
		items, _ := value.([]any)
		for _, item := range items {
			if object, ok := item.(*omap); ok {
				objects = append(objects, object)
			}
		}
	case model.Map:
		if entries, ok := value.(*omap); ok {
			for _, key := range entries.keys {
				if object, ok := entries.get(key).(*omap); ok {
					objects = append(objects, object)
				}
			}
		}
	case model.String, model.Bool, model.Number, model.Integer, model.Enum:
	}
	return objects
}

// admissibleQuantity says that the CRD admits the value of a resource.Quantity: an integer, or a
// string that holds a number. A fractional JSON number is refused.
func admissibleQuantity(value any) bool {
	switch x := value.(type) {
	case int, int64:
		return true
	case float64:
		return x == math.Trunc(x)
	case string:
		_, err := strconv.ParseFloat(x, 64)
		return err == nil
	}
	return false
}

// sameNumber compares two numbers that can be written as JSON numbers or as decimal strings.
func sameNumber(a, b any) bool {
	parse := func(v any) (float64, bool) {
		n, err := strconv.ParseFloat(fmt.Sprint(v), 64)
		return n, err == nil
	}
	x, ok := parse(a)
	y, ok2 := parse(b)
	return ok && ok2 && x == y
}
