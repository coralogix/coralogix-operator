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

// The knob rules make the e2e specs of random kinds. A kind has string, number, integer, bool, enum,
// and enum-list fields (an enum maybe with its accepted zero value, or with only that), maybe a nested
// object with an example, and maybe a oneOf whose arms are a string, an enum list, or an object. Its
// knobs are random requires (an arm can be the target), value_requires, conflicts_with,
// required_by_api, and minItems. e2e.yaml may fix a value, and skip an enum value or an arm. Generation may refuse a kind, but every spec that it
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
			for _, problem := range append(knobRuleProblems(d.Spec, c.spec, ""), skipProblems(d.Spec, file, c.spec)...) {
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
			oe := randomEnum(r, "oe") // an example of the object holds a value of it, which e2e.yaml can skip
			oe.Optional = r.IntN(2) == 0
			oe.iac = &model.IaCHints{}
			inner.Fields = append(inner.Fields, oe)
		}
		if r.IntN(2) == 0 {
			for i := range 2 {
				inner.Fields = append(inner.Fields, plainField(fmt.Sprintf("oarm%d", i)))
			}
			inner.groups = []model.OneOfGroup{{Arms: []string{"oarm0", "oarm1"}, AllowNone: r.IntN(2) == 0}}
		}
		if r.IntN(2) == 0 {
			slices.Reverse(inner.Fields) // the contract order is not the sorted order of a map
		}
		obj := objectField("obj", model.Object, inner)
		shape := r.IntN(3) // an object, a list of objects, or a map of objects
		switch shape {
		case 1:
			obj.typ = &model.Type{Kind: model.List, Elem: obj.typ}
			if r.IntN(2) == 0 {
				least := int64(2) // padding copies an item and changes its distinct values
				obj.typ.MinItems = &least
			}
		case 2:
			obj.typ = &model.Type{Kind: model.Map, Elem: obj.typ}
		}
		if r.IntN(2) == 0 {
			example := randomObjectLiteral(r, inner)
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
			switch r.IntN(4) {
			case 0:
				f = plainField(name)
			case 3:
				f = randomEnum(r, name) // a scalar enum arm
				f.iac = &model.IaCHints{}
				addValueRequires(r, f, spec)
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
		spec.groups = []model.OneOfGroup{{Arms: arms, AllowNone: r.IntN(3) == 0}}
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

// randomObjectLiteral is an API object of the struct, as a knob states it. It can break the rules of
// the struct: an arm count, a required field, a rule.
func randomObjectLiteral(r *rand.Rand, t *crType) map[string]any {
	literal := map[string]any{}
	for _, f := range t.Fields {
		switch {
		case f.enum != nil && f.typ.Kind == model.Enum:
			literal[f.JSON] = randomEnumValue(r, f)
		case f.typ.Kind == model.Number:
			literal[f.JSON] = []float64{0.5, 2}[r.IntN(2)]
		case f.typ.Kind == model.Integer:
			literal[f.JSON] = []float64{2, 5}[r.IntN(2)]
		case f.typ.Kind == model.Bool:
			literal[f.JSON] = r.IntN(2) == 0
		case isArm(t, f):
			if r.IntN(3) != 0 { // a literal sets no arm, one, or both
				literal[f.JSON] = "x"
			}
		case f.typ.Kind == model.String:
			literal[f.JSON] = []string{"x", "y"}[r.IntN(2)]
		}
	}
	return literal
}

// randomType makes a struct of plain, enum, and enum-list fields with random knobs. The first two
// fields are plain, so every requires knob has a target.
func randomType(r *rand.Rand, prefix string, n int) *crType {
	t := &crType{Name: "T" + prefix, schema: "T" + prefix}
	for i := range n {
		name := fmt.Sprintf("%sf%d", prefix, i)
		var f *crField
		switch kind := r.IntN(6); {
		case i < 2 || kind <= 1:
			f = plainField(name)
		case kind == 4:
			f = plainField(name)
			f.typ = &model.Type{Kind: model.Bool}
		case kind == 5:
			f = plainField(name)
			least, most := 1.0, 3.0
			f.typ = &model.Type{Kind: model.Integer, Format: "int64", Minimum: &least, Maximum: &most}
			if r.IntN(2) == 0 {
				f.iac = &model.IaCHints{Examples: []any{[]int64{0, 2}[r.IntN(2)]}}
			}
		case kind == 2 && r.IntN(3) == 0:
			f = plainField(name)
			f.typ = &model.Type{Kind: model.Number, Format: "double"}
			if r.IntN(2) == 0 {
				f.iac = &model.IaCHints{Examples: []any{[]float64{0.5, 2}[r.IntN(2)]}}
			}
		case kind == 2:
			f = randomEnum(r, name)
		default:
			f = randomEnum(r, name)
			f.typ = &model.Type{Kind: model.List, Elem: f.typ}
			if r.IntN(2) == 0 {
				least := int64(1 + r.IntN(2))
				f.typ.MinItems = &least
			}
			if r.IntN(2) == 0 {
				f.typ.Kind = model.Set
			}
		}
		f.Optional = r.IntN(5) != 0
		if f.iac == nil {
			f.iac = &model.IaCHints{}
		}
		if f.typ.Kind == model.String && i >= 2 && r.IntN(4) == 0 {
			longest := int64(3)
			f.typ.MaxLength = &longest
			f.iac.Examples = []any{[]string{"ok", "too-long"}[r.IntN(2)]}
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

// randomEnum is an enum of three values, maybe with its zero value too, or with only its zero value.
// A value of the CRD enum is accepted, the zero value included.
func randomEnum(r *rand.Rand, name string) *crField {
	f := enumField(name, strings.ToUpper(name), name+"a", name+"b", name+"c")
	switch r.IntN(6) {
	case 0:
		f.enum.Values = []enumValue{{API: "ZERO", Name: name + "zero"}}
	case 1, 2:
		f.enum.Values = append([]enumValue{{API: "ZERO", Name: name + "zero"}}, f.enum.Values...)
	}
	return f
}

// randomEnumValue is an API value of the enum.
func randomEnumValue(r *rand.Rand, f *crField) string {
	return f.enum.Values[r.IntN(len(f.enum.Values))].API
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

// randomRequire names a sibling of the struct, a oneOf arm included, with any value, one value, or a
// set. An arm can name the other arm of its oneOf, which can never hold.
func randomRequire(r *rand.Rand, self *crField, t *crType) model.IaCRequires {
	var targets []*crField
	for _, f := range t.Fields {
		object := f.object != nil && f.typ.Kind == model.Object
		if f != self && (f.typ.Kind != model.Map || object) && (f.object == nil || object) {
			targets = append(targets, f)
		}
	}
	target := targets[r.IntN(len(targets))]
	req := model.IaCRequires{Field: target.API}
	switch {
	case r.IntN(3) == 0:
	case target.object != nil:
		req.Equals, req.HasEquals = randomObjectLiteral(r, target.object), true
	case target.enum != nil && target.typ.Kind != model.Enum:
		// A list of items, maybe repeated: a set refuses a repeated item.
		var items []any
		for range 1 + r.IntN(2) {
			items = append(items, randomEnumValue(r, target))
		}
		req.Equals, req.HasEquals = items, true
	case target.enum != nil && r.IntN(2) == 0:
		req.EqualsAny = []any{randomEnumValue(r, target), randomEnumValue(r, target)}
	case target.enum != nil:
		req.Equals, req.HasEquals = randomEnumValue(r, target), true
	case target.typ.Kind == model.Number:
		req.Equals, req.HasEquals = []float64{0.5, 2}[r.IntN(2)], true
	case target.typ.Kind == model.Integer:
		req.Equals, req.HasEquals = []float64{2, 5}[r.IntN(2)], true // 5 is above the maximum
	case target.typ.Kind == model.Bool:
		req.Equals, req.HasEquals = r.IntN(2) == 0, true
	default:
		req.Equals, req.HasEquals = []string{"x", "y"}[r.IntN(2)], true
	}
	return req
}

// randomFile fixes a plain or an enum value of the spec in e2e.yaml, and skips an enum value or an
// arm, sometimes.
func randomFile(r *rand.Rand, t *crType) *e2eFile {
	file := &e2eFile{Values: map[string]any{}}
	if r.IntN(4) == 0 {
		f := t.Fields[r.IntN(2)]
		file.Values[f.JSON] = []string{"x", "y"}[r.IntN(2)]
	}
	var enums []*crField
	for _, f := range t.Fields {
		if f.enum != nil && !isArm(t, f) {
			enums = append(enums, f)
		}
		if f.object == nil || f.typ.Kind == model.Map {
			continue
		}
		for _, inner := range f.object.Fields {
			if inner.enum == nil || isArm(f.object, inner) {
				continue
			}
			enums = append(enums, inner) // a skip below an object or a list item
			if f.typ.Kind == model.List && inner.typ.Kind == model.Enum && file.Distinct == nil && r.IntN(2) == 0 {
				file.Distinct = []string{f.JSON + "." + inner.JSON}
			}
		}
	}
	if len(enums) != 0 && r.IntN(5) == 0 {
		if f := enums[r.IntN(len(enums))]; f.typ.Kind == model.Enum && slices.Contains(t.Fields, f) {
			file.Values[f.JSON] = f.enum.Values[r.IntN(len(f.enum.Values))].Name
		}
	}
	for _, f := range t.Fields {
		if example, ok := knobExample(f); ok && f.JSON == "obj" && f.typ.Kind == model.Object && r.IntN(4) == 0 &&
			!badExample(&crType{Fields: []*crField{f}}) {
			file.Values[f.JSON] = example // e2e.yaml fixes the object, as a map: the author sets a valid one
		}
		if f.JSON != "obj" || f.typ.Kind != model.List || file.Distinct != nil || r.IntN(2) == 0 {
			continue
		}
		for _, inner := range f.object.Fields {
			if inner.typ.Kind == model.Enum && !isArm(f.object, inner) && len(inner.enum.Values) >= 3 {
				var first, rest []string
				for i, value := range inner.enum.Values {
					if value.API == enumZero(inner) {
						continue
					}
					if i == 0 || (len(first) == 0 && i == 1) {
						first = append(first, value.Name)
					} else {
						rest = append(rest, value.Name)
					}
				}
				file.SameGroup = map[string][][]string{f.JSON + "." + inner.JSON: {first, rest}}
				break
			}
		}
	}
	if len(enums) != 0 && r.IntN(3) == 0 {
		f := enums[r.IntN(len(enums))]
		if value := f.enum.Values[r.IntN(len(f.enum.Values))]; value.API != enumZero(f) {
			file.SkipValues = map[string]e2eSkipValues{f.enum.schema: {Values: []string{value.API}, Reason: "random"}}
		}
	}
	if len(t.groups) != 0 && r.IntN(4) == 0 {
		arms := t.groups[0].Arms
		file.SkipChoices = map[string]e2eSkipChoices{t.schema: {Choices: []string{arms[r.IntN(len(arms))]}, Reason: "random"}}
	}
	return file
}

// skipped says that e2e.yaml skips the enum value or the arm of the struct.
func skipped(file *e2eFile, t *crType, f *crField, value *enumValue) bool {
	if value != nil {
		return f.enum != nil && slices.Contains(file.SkipValues[f.enum.schema].Values, value.API)
	}
	return slices.Contains(file.SkipChoices[t.schema].Choices, f.API)
}

func isArm(t *crType, f *crField) bool {
	return slices.ContainsFunc(t.groups, func(g model.OneOfGroup) bool { return slices.Contains(g.Arms, f.API) })
}

// knobRuleProblems lists the rules that the object breaks, whatever sets the values.
func knobRuleProblems(t *crType, spec *omap, prefix string) []string {
	var problems []string
	byAPI := map[string]*crField{}
	for _, f := range t.Fields {
		byAPI[f.API] = f
	}
	meets := func(r model.IaCRequires) bool {
		sibling := byAPI[r.Field]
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
			if sibling.enum != nil && sibling.typ.Kind == model.Enum {
				if value := enumValueNamed(sibling.enum, fmt.Sprint(got)); value != nil && value.API == want {
					return true
				}
			} else if valueText(got) == valueText(want) || ((sibling.typ.Kind == model.Number || sibling.typ.Kind == model.Integer) && sameNumber(got, want)) {
				return true
			} else if value, ok := crValue(sibling, sibling.typ, want); ok && valueText(value) == valueText(got) {
				return true // a list or an object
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
		problems = append(problems, valueProblems(f, value, prefix)...)
		for _, object := range objectsOf(f, value) {
			problems = append(problems, knobRuleProblems(f.object, object, prefix+f.JSON+".")...)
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

// valueProblems lists the limits of its type that a value breaks.
func valueProblems(f *crField, value any, prefix string) []string {
	var problems []string
	if s, ok := value.(string); ok && f.typ.MaxLength != nil && int64(len(s)) > *f.typ.MaxLength {
		problems = append(problems, fmt.Sprintf("%s%s is %q, longer than %d", prefix, f.JSON, s, *f.typ.MaxLength))
	}
	if list, ok := value.([]any); ok && f.typ.Kind == model.Set {
		seen := map[string]bool{}
		for _, item := range list {
			if seen[fmt.Sprint(item)] {
				problems = append(problems, fmt.Sprintf("%s%s repeats %v in a set", prefix, f.JSON, item))
			}
			seen[fmt.Sprint(item)] = true
		}
	}
	if n, err := strconv.ParseFloat(fmt.Sprint(value), 64); f.typ.Kind == model.Integer && (err != nil || n != math.Trunc(n) ||
		(f.typ.Minimum != nil && n < *f.typ.Minimum) || (f.typ.Maximum != nil && n > *f.typ.Maximum)) {
		problems = append(problems, fmt.Sprintf("%s%s is %#v, not an integer within its limits", prefix, f.JSON, value))
	}
	if f.typ.Kind == model.Bool {
		if _, ok := value.(bool); !ok {
			problems = append(problems, fmt.Sprintf("%s%s is %#v, not a bool", prefix, f.JSON, value))
		}
	}
	if f.typ.Kind == model.Number && !admissibleQuantity(value) {
		problems = append(problems, fmt.Sprintf("%s%s is %#v, which a resource.Quantity does not admit", prefix, f.JSON, value))
	}
	if list, ok := value.([]any); ok && f.typ.MinItems != nil && int64(len(list)) < *f.typ.MinItems {
		problems = append(problems, fmt.Sprintf("%s%s has %d items, below minItems %d", prefix, f.JSON, len(list), *f.typ.MinItems))
	}
	return problems
}

// skipProblems lists the enum values and arms that the spec sends although e2e.yaml skips them. The
// generator sends a skipped value only when e2e.yaml sets it, or when every value or arm is skipped.
func skipProblems(t *crType, file *e2eFile, spec *omap) []string {
	var problems []string
	for _, f := range t.Fields {
		value := spec.get(f.JSON)
		if _, fixed := file.Values[f.JSON]; value == nil || fixed {
			continue
		}
		if f.enum != nil && len(usableValues(file, t, f)) != len(f.enum.Values) {
			for _, name := range literalStrings(value) {
				if v := enumValueNamed(f.enum, name); v != nil && skipped(file, t, f, v) {
					problems = append(problems, f.JSON+" sends the skipped value "+name)
				}
			}
		}
		if isArm(t, f) && skipped(file, t, f, nil) {
			problems = append(problems, "the skipped arm "+f.JSON+" is set")
		}
		seen := map[string]bool{}
		groups := map[int]bool{}
		for _, object := range objectsOf(f, value) {
			for path, defined := range file.SameGroup {
				if name, ok := strings.CutPrefix(path, f.JSON+"."); ok && object.get(name) != nil {
					groups[slices.IndexFunc(defined, func(g []string) bool { return slices.Contains(g, fmt.Sprint(object.get(name))) })] = true
				}
			}
			if len(groups) > 1 {
				problems = append(problems, f.JSON+" mixes the groups of sameGroup")
			}
			problems = append(problems, skipProblems(f.object, file, object)...)
			for _, path := range file.Distinct {
				if name, ok := strings.CutPrefix(path, f.JSON+"."); ok {
					if got := fmt.Sprint(object.get(name)); object.get(name) != nil && seen[got] {
						problems = append(problems, f.JSON+" repeats "+got+", which distinct keeps apart")
					} else {
						seen[got] = true
					}
				}
			}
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

// A kind whose knobs can all hold in one spec never fails with the knob
// error: the search finds that spec. A brute force over the values decides if one exists.
func TestKnobRulesThatCanHoldAreNeverRefused(t *testing.T) {
	t.Parallel()
	const kinds = 4000
	checked := 0
	for seed := range uint64(kinds) {
		r := rand.New(rand.NewPCG(seed, 7))
		d := randomKind(r)
		file := randomFile(r, d.Spec)
		spec, ok := everyValueHolds(d.Spec, file)
		if !ok || badExample(d.Spec) {
			continue // generation must refuse a kind whose knob example is invalid
		}
		checked++
		v := &sampleValues{file: file, used: map[string]bool{}}
		if _, _, _, err := v.specs(d); err != nil {
			t.Errorf("seed %d: %v, but every value has a spec that keeps every rule, such as %s\nvalues: %v\n%s", seed, err, specJSON(spec), file.Values, describeType(d.Spec, ""))
		}
	}
	if checked < kinds/10 {
		t.Errorf("the brute force covers only %d of %d random kinds: the test checks too little", checked, kinds)
	}
}

// everyValueHolds says that each enum value, each oneOf arm, and each side of a conflict of the kind,
// a nested object included, is in some spec that keeps every rule, as bruteForce builds them. Then
// generation has to succeed. It returns one such spec.
func everyValueHolds(t *crType, file *e2eFile) (*omap, bool) {
	specs, all := bruteForce(t, file)
	if !all {
		return nil, false
	}
	return specs[0], true
}

// badExample says that a knob example of the kind breaks a limit or a rule of its field.
func badExample(t *crType) bool {
	for _, f := range t.Fields {
		if f.object != nil && badExample(f.object) {
			return true
		}
		example, ok := knobExample(f)
		if !ok {
			continue
		}
		if len(valueProblems(f, example, "")) != 0 {
			return true
		}
		for _, object := range objectsOf(f, example) {
			if len(knobRuleProblems(f.object, object, "")) != 0 {
				return true
			}
		}
	}
	return false
}

// targets lists what a spec must send for the sweep: each enum value, each arm, each conflict side,
// and the same of a nested object.
func targets(t *crType, file *e2eFile, prefix string) []string {
	var out []string
	for _, f := range t.Fields {
		if f.enum != nil { // a value that e2e.yaml fixes still needs a when entry or a skip
			for _, value := range f.enum.Values {
				if value.API != enumZero(f) && !skipped(file, t, f, &value) { // the zero value has no coverage key
					out = append(out, prefix+f.JSON+"="+value.Name)
				}
			}
		}
		if f.object != nil && f.typ.Kind == model.Object { // a fixed object hides nothing below it either
			out = append(out, targets(f.object, file, prefix+f.JSON+".")...)
		}
		if _, fixed := file.Values[prefix+f.JSON]; fixed {
			continue
		}
		if (isArm(t, f) && !skipped(file, t, f, nil)) || slices.ContainsFunc(t.Fields, func(other *crField) bool { return fieldsConflict(t, f, other) }) {
			out = append(out, prefix+f.JSON)
		}
	}
	return out
}

// sends lists the targets that a spec sends.
func sends(t *crType, spec *omap, prefix string) []string {
	var out []string
	for _, f := range t.Fields {
		value := spec.get(f.JSON)
		if value == nil {
			continue
		}
		out = append(out, prefix+f.JSON)
		if f.enum != nil {
			for _, name := range literalStrings(value) {
				out = append(out, prefix+f.JSON+"="+name)
			}
		}
		if object, ok := value.(*omap); ok && f.object != nil {
			out = append(out, sends(f.object, object, prefix+f.JSON+".")...)
		}
	}
	return out
}

// bruteForce tries every spec of the kind. Each field is absent (when it can be), its e2e.yaml value,
// a value that a rule names, or one of a few made-up values: strings, numbers, enum values, and enum
// lists of the least size and one more. An object takes its example, a value that a rule names, or one
// valid object for each value below it. It returns the specs that keep every rule and send a target
// that no spec before them sent. It says false when a target has no such spec, and for a kind that it
// cannot cover: a field of another shape, a required object with no value, or too many specs to try.
func bruteForce(t *crType, file *e2eFile) ([]*omap, bool) {
	var options [][]any
	total := 1
	for _, f := range t.Fields {
		var values []any
		if value, fixed := file.Values[f.JSON]; fixed {
			options = append(options, []any{value}) // e2e.yaml sets it
			continue
		}
		if f.Optional && !knobRequiredByAPI(f) || isArm(t, f) {
			values = append(values, nil)
		}
		if isArm(t, f) && skipped(file, t, f, nil) {
			options = append(options, values) // only one arm is skipped: the generator never sets it
			continue
		}
		switch f.typ.Kind {
		case model.String:
			values = append(values, "x", "y", "z")
		case model.Enum:
			values = append(values, usableValues(file, t, f)...)
		case model.Number:
			values = append(values, int64(1), int64(2), "0.5")
		case model.Integer:
			values = append(values, int64(1), int64(2), int64(3))
		case model.Bool:
			values = append(values, true, false)
		case model.List, model.Set:
			if f.enum == nil {
				return nil, false
			}
			least := 1
			if f.typ.MinItems != nil {
				least = max(least, int(*f.typ.MinItems))
			}
			names := usableValues(file, t, f)
			if f.typ.Kind == model.Set && least > len(names) {
				return nil, false // the contract has no valid set: generation refuses the kind
			}
			for n := least; n <= least+1; n++ {
				values = append(values, sequences(names, n, f.typ.Kind == model.List)...)
			}
		case model.Object:
			if example, ok := knobExample(f); ok {
				values = append(values, example)
			}
			objects, _ := bruteForce(f.object, &e2eFile{SkipValues: file.SkipValues, SkipChoices: file.SkipChoices}) // an object for each value below it
			for _, object := range objects {
				values = append(values, object)
			}
		case model.OneOf, model.Map:
			return nil, false
		}
		for _, other := range t.Fields {
			rules := slices.Clone(other.iac.Requires)
			for _, e := range other.iac.ValueRequires {
				rules = append(rules, e.Requires...)
			}
			for _, r := range rules {
				if r.Field != f.API {
					continue
				}
				for _, want := range allowedValues(r) {
					value, ok := crValue(f, f.typ, want)
					if ok && f.enum != nil && slices.ContainsFunc(literalStrings(value), func(name string) bool {
						v := enumValueNamed(f.enum, name)
						return v != nil && skipped(file, t, f, v) && len(usableValues(file, t, f)) != len(f.enum.Values)
					}) {
						continue // the generator does not send a skipped value
					}
					if ok && !slices.ContainsFunc(values, func(v any) bool { return valueText(v) == valueText(value) }) {
						values = append(values, value)
					}
				}
			}
		}
		if len(values) == 0 {
			return nil, false
		}
		if total *= len(values); total > 50_000 {
			return nil, false
		}
		options = append(options, values)
	}
	open := map[string]bool{}
	for _, target := range targets(t, file, "") {
		open[target] = true
	}
	var found []*omap
	index := make([]int, len(options))
	for {
		spec := &omap{}
		for i, f := range t.Fields {
			if value := options[i][index[i]]; value != nil {
				spec.set(f.JSON, value)
			}
		}
		if len(knobRuleProblems(t, spec, "")) == 0 {
			added := len(found) == 0
			for _, target := range sends(t, spec, "") {
				if open[target] {
					delete(open, target)
					added = true
				}
			}
			if added {
				found = append(found, spec)
			}
			if len(open) == 0 {
				return found, true
			}
		}
		i := 0
		for ; i < len(index); i++ {
			if index[i]++; index[i] < len(options[i]) {
				break
			}
			index[i] = 0
		}
		if i == len(index) {
			return found, false // some target has no spec
		}
	}
}

// usableValues lists the CR names of the enum values that e2e.yaml does not skip. The generator
// sends a skipped value only when every value is skipped.
func usableValues(file *e2eFile, t *crType, f *crField) []any {
	var names, all []any
	for _, value := range f.enum.Values {
		all = append(all, value.Name)
		if !skipped(file, t, f, &value) {
			names = append(names, value.Name)
		}
	}
	if len(names) == 0 {
		return all
	}
	return names
}

// sequences lists the lists of n values: with repeat, a value can come more than once (a list);
// without, the values are distinct and in order (a set).
func sequences(values []any, n int, repeat bool) []any {
	var out []any
	var walk func(start int, chosen []any)
	walk = func(start int, chosen []any) {
		if len(chosen) == n {
			out = append(out, slices.Clone(chosen))
			return
		}
		for i := start; i < len(values); i++ {
			next := i + 1
			if repeat {
				next = 0
			}
			walk(next, append(chosen, values[i]))
		}
	}
	walk(0, nil)
	return out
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
