package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// TestCRValueSpellsAnAPIValueAsTheCR turns knob values, which the API writes, into the CR spelling.
func TestCRValueSpellsAnAPIValueAsTheCR(t *testing.T) {
	t.Parallel()
	kind := &crField{API: "kind", JSON: "kind", typ: &model.Type{Kind: model.Enum},
		enum: &enumMap{Values: []enumValue{{API: "KIND_FAST", Name: "fast"}}}}
	retries := &crField{API: "retries", JSON: "retries", typ: &model.Type{Kind: model.Integer},
		intNames: &enumMap{Values: []enumValue{{API: "0", Name: "Never"}, {API: "1", Name: "Once"}}}}
	url := &crField{API: "urlValue", JSON: "url", typ: &model.Type{Kind: model.String}}
	config := &crField{API: "config", JSON: "config", typ: &model.Type{Kind: model.Object},
		object: &crType{Fields: []*crField{kind, url}}}

	tests := []struct {
		name  string
		field *crField
		api   any
		want  string // the JSON of the CR value; "" when the value does not fit
	}{
		{"enum value", kind, "KIND_FAST", `"fast"`},
		{"enum value that the CR does not have", kind, "KIND_SLOW", ""},
		{"named integer", retries, 1, `"Once"`},
		{"integer without a name", retries, 3, ""},
		{"object keys take the CR names", config, map[string]any{"kind": "KIND_FAST", "urlValue": "https://x"}, `{"kind":"fast","url":"https://x"}`},
		{"object key that is not a field", config, map[string]any{"nope": "x"}, ""},
		{"list of objects", &crField{API: "configs", JSON: "configs", typ: &model.Type{Kind: model.List, Elem: &model.Type{Kind: model.Object}}, object: config.object},
			[]any{map[string]any{"kind": "KIND_FAST"}}, `[{"kind":"fast"}]`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := crValue(test.field, test.field.typ, test.api)
			switch {
			case test.want == "" && ok:
				t.Errorf("crValue() = %s, want no value", specJSON(got))
			case test.want != "" && (!ok || specJSON(got) != test.want):
				t.Errorf("crValue() = %s, %v, want %s", specJSON(got), ok, test.want)
			}
		})
	}
}

// A knob example yields to a value of e2e.yaml below the field: the file wins over a knob.
func TestKnobExampleYieldsToAFileValueBelow(t *testing.T) {
	t.Parallel()
	endpoint := &crField{API: "endpoint", JSON: "endpoint", GoName: "Endpoint", Optional: true, typ: &model.Type{Kind: model.String}}
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{endpoint}})
	config.iac = &model.IaCHints{Examples: []any{map[string]any{"endpoint": "https://example"}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{config}}}

	v := &sampleValues{file: &e2eFile{Values: map[string]any{"config.endpoint": "https://file"}}, used: map[string]bool{}}
	full, _, _, err := v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(full), `{"config":{"endpoint":"https://file"}}`; got != want {
		t.Errorf("full spec = %s, want %s", got, want)
	}
	if !v.used["config.endpoint"] {
		t.Error("the value of e2e.yaml is not used")
	}
}

// A value_requires entry that replaces a sibling enum takes back the coverage of the value it
// replaced: every enum value that a copy counts is in its spec, and the sweep still sends each value.
func TestValueRequiresTakesBackTheReplacedValue(t *testing.T) {
	t.Parallel()
	mode := enumField("mode", "Mode", "a", "b")
	level := enumField("level", "Level", "l1", "l2", "l3")
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "A"},
		{Value: "B", Requires: []model.IaCRequires{{Field: "level", Equals: "L1", HasEquals: true}}},
	}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{mode, level}}}

	steps, _, err := specsOf(t, d, &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	sent := map[string]bool{}
	for _, step := range steps {
		for _, c := range step {
			got, _ := c.spec.get("level").(string)
			for _, key := range c.keys {
				if key.component == "Level" && !strings.EqualFold(key.name, got) {
					t.Errorf("a copy counts level %s, but its spec is %s", key.name, specJSON(c.spec))
				}
			}
			sent[got] = true
		}
	}
	if !sent["l2"] || !sent["l3"] {
		t.Errorf("the sweep sent levels %v, want l2 and l3", sent)
	}
}

// A value_requires entry that needs an absent enum, with any value, does not count a value that its
// probe looks at: every enum value that a copy counts is in its spec, and the sweep sends each one.
func TestValueFitProbeCountsNoValue(t *testing.T) {
	t.Parallel()
	mode := enumField("mode", "Mode", "a", "b")
	level := enumField("level", "Level", "l1", "l2")
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "A", Requires: []model.IaCRequires{{Field: "level"}}},
		{Value: "B", Requires: []model.IaCRequires{{Field: "level"}}},
	}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{mode, level}}}

	v := &sampleValues{file: &e2eFile{Omit: []string{"level"}}, used: map[string]bool{}}
	full, _, steps, err := v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	sent := map[string]bool{}
	if got, ok := full.get("level").(string); ok {
		sent[got] = true
	}
	for _, step := range steps {
		for _, c := range step {
			got, _ := c.spec.get("level").(string)
			for _, key := range c.keys {
				if key.component == "Level" && !strings.EqualFold(key.name, got) {
					t.Errorf("a copy counts level %s, but its spec is %s", key.name, specJSON(c.spec))
				}
			}
			sent[got] = true
		}
	}
	if !sent["l1"] || !sent["l2"] {
		t.Errorf("the specs sent levels %v, want l1 and l2", sent)
	}
}

// An object example with an enum below counts the enum value as sent.
func TestObjectExampleCountsItsEnumValues(t *testing.T) {
	t.Parallel()
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{enumField("kind", "Kind", "a")}})
	config.iac = &model.IaCHints{Examples: []any{map[string]any{"kind": "A"}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{config}}}
	if _, _, err := specsOf(t, d, &e2eFile{}); err != nil {
		t.Fatalf("the example sends kind a, but generation failed: %v", err)
	}
}

// A required field with a requires knob sets its sibling in the full and the minimal spec.
func TestRequiresOfARequiredFieldSetsTheSibling(t *testing.T) {
	t.Parallel()
	mode := enumField("mode", "Mode", "a")
	mode.Optional = false
	mode.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "endpoint", Equals: "https://needed", HasEquals: true}}}
	endpoint := &crField{API: "endpoint", JSON: "endpoint", GoName: "Endpoint", Optional: true, typ: &model.Type{Kind: model.String}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{mode, endpoint}}}

	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	full, minimal, _, err := v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	for name, spec := range map[string]*omap{"full": full, "minimal": minimal} {
		if got := spec.get("endpoint"); got != "https://needed" {
			t.Errorf("%s spec = %s, want endpoint https://needed", name, specJSON(spec))
		}
	}
}

// A list of enums meets the value_requires entry of each item. An item whose needs clash with an
// earlier item's goes to another copy.
func TestValueRequiresOfEnumListItems(t *testing.T) {
	t.Parallel()
	levels := enumListField("levels", "Level", "l1", "l2", "l3")
	levels.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "L1"},
		{Value: "L2", Requires: []model.IaCRequires{{Field: "region", Equals: "eu", HasEquals: true}}},
		{Value: "L3", Requires: []model.IaCRequires{{Field: "region", Equals: "us", HasEquals: true}}},
	}}
	region := &crField{API: "region", JSON: "region", GoName: "Region", Optional: true, typ: &model.Type{Kind: model.String}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{levels, region}}}

	steps, _, err := specsOf(t, d, &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	need := map[string]string{"l2": "eu", "l3": "us"}
	sent := map[string]bool{}
	for _, step := range steps {
		for _, c := range step {
			items, _ := c.spec.get("levels").([]any)
			for _, item := range items {
				name, _ := item.(string)
				sent[name] = true
				if want, ok := need[name]; ok && c.spec.get("region") != want {
					t.Errorf("a copy sends level %s without region %s: %s", name, want, specJSON(c.spec))
				}
			}
		}
	}
	if !sent["l2"] || !sent["l3"] {
		t.Errorf("the sweep sent levels %v, want l2 and l3", sent)
	}
}

// In the sweep, an object example lets the enum values below it vary, and keeps its plain parts.
func TestSweepVariesTheEnumOfAnObjectExample(t *testing.T) {
	t.Parallel()
	endpoint := &crField{API: "endpoint", JSON: "endpoint", GoName: "Endpoint", Optional: true, typ: &model.Type{Kind: model.String}}
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{enumField("kind", "Kind", "a", "b"), endpoint}})
	config.iac = &model.IaCHints{Examples: []any{map[string]any{"kind": "A", "endpoint": "https://example"}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{config}}}

	steps, _, err := specsOf(t, d, &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := stepsJSON(t, steps), `[[{"config":{"kind":"b","endpoint":"https://example"}}]]`; got != want {
		t.Errorf("steps = %s, want %s", got, want)
	}
}

// A sibling that a requires entry adds meets its own requires entries, even when it comes first.
func TestRequiresAreMetThroughAddedSiblings(t *testing.T) {
	t.Parallel()
	str := func(name string) *crField {
		return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}}
	}
	b, a, c := str("b"), str("a"), str("c")
	a.iac = &model.IaCHints{RequiredByAPI: true, Requires: []model.IaCRequires{{Field: "b"}}}
	b.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "c"}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{b, a, c}}}

	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	_, minimal, _, err := v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b", "c"} {
		if minimal.get(name) == nil {
			t.Errorf("minimal spec %s lacks %s", specJSON(minimal), name)
		}
	}
}

// A requires entry never adds back a field that a conflicts_with entry took out.
func TestRequiresDoNotRestoreAConflict(t *testing.T) {
	t.Parallel()
	str := func(name string) *crField {
		return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}}
	}
	a, b, c := str("a"), str("b"), str("c")
	a.iac = &model.IaCHints{ConflictsWith: []string{"b"}}
	c.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "b"}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{a, b, c}}}

	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	full, _, steps, err := v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	specs := []*omap{full}
	for _, step := range steps {
		for _, copy := range step {
			specs = append(specs, copy.spec)
		}
	}
	for _, spec := range specs {
		if spec.get("a") != nil && spec.get("b") != nil {
			t.Errorf("spec %s sends a with b", specJSON(spec))
		}
		if spec.get("c") != nil && spec.get("b") == nil {
			t.Errorf("spec %s sends c without b", specJSON(spec))
		}
	}
}

// allSpecs lists the full spec and every copy of the sweep.
func allSpecs(t *testing.T, d *kindData) []*omap {
	t.Helper()
	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	full, _, steps, err := v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	specs := []*omap{full}
	for _, step := range steps {
		for _, c := range step {
			specs = append(specs, c.spec)
		}
	}
	return specs
}

// A value that value_requires sets on an earlier enum meets its own value_requires entry.
func TestValueRequiresOfAValueThatAnotherRuleSets(t *testing.T) {
	t.Parallel()
	transport := enumField("transport", "Transport", "a", "b")
	transport.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "A"},
		{Value: "B", Requires: []model.IaCRequires{{Field: "endpoint", Equals: "https://b", HasEquals: true}}},
	}}
	mode := enumField("mode", "Mode", "x", "y")
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "X", Requires: []model.IaCRequires{{Field: "transport", Equals: "B", HasEquals: true}}},
		{Value: "Y"},
	}}
	endpoint := &crField{API: "endpoint", JSON: "endpoint", GoName: "Endpoint", Optional: true, typ: &model.Type{Kind: model.String}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{transport, mode, endpoint}}}

	for _, spec := range allSpecs(t, d) {
		if spec.get("transport") == "b" && spec.get("endpoint") != "https://b" {
			t.Errorf("spec %s sends transport b without endpoint https://b", specJSON(spec))
		}
	}
}

// Two optional enums that conflict are never sent together, and the sweep sends each value.
func TestConflictingEnumsLeaveEachOther(t *testing.T) {
	t.Parallel()
	left, right := enumField("left", "Left", "a", "b"), enumField("right", "Right", "c", "d")
	left.iac = &model.IaCHints{ConflictsWith: []string{"right"}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{left, right}}}

	sent := map[any]bool{}
	for _, spec := range allSpecs(t, d) {
		if spec.get("left") != nil && spec.get("right") != nil {
			t.Errorf("spec %s sends left with right", specJSON(spec))
		}
		sent[spec.get("left")], sent[spec.get("right")] = true, true
	}
	for _, value := range []string{"a", "b", "c", "d"} {
		if !sent[value] {
			t.Errorf("no spec sends %s", value)
		}
	}
}

// A field that the API requires stays in every spec, and the field that conflicts with it leaves.
func TestARequiredByAPIFieldWinsItsConflict(t *testing.T) {
	t.Parallel()
	str := func(name string) *crField {
		return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}}
	}
	a, b := str("a"), str("b")
	a.iac = &model.IaCHints{ConflictsWith: []string{"b"}}
	b.iac = &model.IaCHints{RequiredByAPI: true}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{a, b}}}

	for _, spec := range allSpecs(t, d) {
		if spec.get("b") == nil || spec.get("a") != nil {
			t.Errorf("spec %s, want b without a", specJSON(spec))
		}
	}
}

// Two enums whose values need different values of one sibling are not sent with both values: the
// later enum takes another value, and the sweep sends each value in a copy that fits.
func TestCompetingValueRequiresOfTwoEnums(t *testing.T) {
	t.Parallel()
	a, b := enumField("a", "A", "a1", "a2"), enumField("b", "B", "b1", "b2")
	a.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "A1", Requires: []model.IaCRequires{{Field: "region", Equals: "eu", HasEquals: true}}},
		{Value: "A2"},
	}}
	b.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "B1", Requires: []model.IaCRequires{{Field: "region", Equals: "us", HasEquals: true}}},
		{Value: "B2"},
	}}
	region := &crField{API: "region", JSON: "region", GoName: "Region", Optional: true, typ: &model.Type{Kind: model.String}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{a, b, region}}}

	sent := map[any]bool{}
	for _, spec := range allSpecs(t, d) {
		if spec.get("a") == "a1" && spec.get("region") != "eu" || spec.get("b") == "b1" && spec.get("region") != "us" {
			t.Errorf("spec %s breaks a value_requires entry", specJSON(spec))
		}
		sent[spec.get("a")], sent[spec.get("b")] = true, true
	}
	for _, value := range []string{"a1", "a2", "b1", "b2"} {
		if !sent[value] {
			t.Errorf("no spec sends %s", value)
		}
	}
}

// Two fields whose requires entries need different values of one sibling are not sent together:
// the field after the first one that pins the value leaves, and the sweep sends it in another copy.
func TestCompetingRequiresOfTwoFields(t *testing.T) {
	t.Parallel()
	str := func(name string) *crField {
		return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}}
	}
	a, b, region := str("a"), str("b"), str("region")
	a.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "region", Equals: "eu", HasEquals: true}}}
	b.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "region", Equals: "us", HasEquals: true}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{a, b, region}}}

	sentA, sentB := false, false
	for _, spec := range allSpecs(t, d) {
		if spec.get("a") != nil && spec.get("region") != "eu" || spec.get("b") != nil && spec.get("region") != "us" {
			t.Errorf("spec %s breaks a requires entry", specJSON(spec))
		}
		sentA, sentB = sentA || spec.get("a") != nil, sentB || spec.get("b") != nil
	}
	if !sentA || !sentB {
		t.Errorf("a sent: %v, b sent: %v, want both", sentA, sentB)
	}
}

// An enum value that e2e.yaml sets keeps its needs when another enum's value needs another value of
// the same sibling: the other enum takes another value. The file wins over a knob.
func TestFileValueWinsAValueRequiresClash(t *testing.T) {
	t.Parallel()
	a, b := enumField("a", "A", "a1", "a2"), enumField("b", "B", "b1", "b2")
	a.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "A1", Requires: []model.IaCRequires{{Field: "region", Equals: "eu", HasEquals: true}}},
		{Value: "A2"},
	}}
	b.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "B1", Requires: []model.IaCRequires{{Field: "region", Equals: "us", HasEquals: true}}},
		{Value: "B2"},
	}}
	region := &crField{API: "region", JSON: "region", GoName: "Region", Optional: true, typ: &model.Type{Kind: model.String}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{a, b, region}}}

	v := &sampleValues{file: &e2eFile{Values: map[string]any{"b": "b1"}}, used: map[string]bool{}}
	out := &omap{}
	out.set("a", "a1")
	out.set("b", "b1")
	if err := v.applyKnobRules(d.Spec, "", out, true); err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(out), `{"a":"a2","b":"b1","region":"us"}`; got != want {
		t.Errorf("spec = %s, want %s", got, want)
	}
}

// An enum value whose need has needs of its own that clash with what another rule needs is not
// picked: mode m1 needs transport b, and b needs another region than policy p1. No spec breaks a
// rule, and the sweep still sends every value.
func TestValueRequiresFollowsTheNeedsOfANeededValue(t *testing.T) {
	t.Parallel()
	policy, mode, transport := enumField("policy", "Policy", "p1", "p2"), enumField("mode", "Mode", "m1", "m2"), enumField("transport", "Transport", "a", "b")
	policy.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "P1", Requires: []model.IaCRequires{{Field: "region", Equals: "eu", HasEquals: true}}},
		{Value: "P2"},
	}}
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "M1", Requires: []model.IaCRequires{{Field: "transport", Equals: "B", HasEquals: true}}},
		{Value: "M2"},
	}}
	transport.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "A"},
		{Value: "B", Requires: []model.IaCRequires{{Field: "region", Equals: "us", HasEquals: true}}},
	}}
	region := &crField{API: "region", JSON: "region", GoName: "Region", Optional: true, typ: &model.Type{Kind: model.String}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{policy, mode, transport, region}}}

	sent := map[any]bool{}
	for _, spec := range allSpecs(t, d) {
		if spec.get("policy") == "p1" && spec.get("region") != "eu" ||
			spec.get("mode") == "m1" && spec.get("transport") != "b" ||
			spec.get("transport") == "b" && spec.get("region") != "us" {
			t.Errorf("spec %s breaks a value_requires entry", specJSON(spec))
		}
		sent[spec.get("policy")], sent[spec.get("mode")], sent[spec.get("transport")] = true, true, true
	}
	for _, value := range []string{"p1", "p2", "m1", "m2", "a", "b"} {
		if !sent[value] {
			t.Errorf("no spec sends %s", value)
		}
	}
}

// The oneOf arm that an object selects follows its requires entries: the full and the minimal
// spec set the sibling that the arm needs, and the arm stays.
func TestSelectedArmFollowsItsRequires(t *testing.T) {
	t.Parallel()
	str := func(name string) *crField {
		return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}}
	}
	http, queue, endpoint := str("http"), str("queue"), str("endpoint")
	http.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "endpoint", Equals: "https://api.example", HasEquals: true}}}
	spec := &crType{Name: "ThingSpec", Fields: []*crField{http, queue, endpoint}, groups: []model.OneOfGroup{{Arms: []string{"http", "queue"}}}}

	for _, full := range []bool{true, false} {
		v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
		out := &omap{}
		out.set("http", "sample-http")
		if full {
			out.set("endpoint", "sample-endpoint")
		}
		if err := v.applyKnobRules(spec, "", out, full); err != nil {
			t.Fatal(err)
		}
		if got, want := specJSON(out), `{"http":"sample-http","endpoint":"https://api.example"}`; got != want {
			t.Errorf("full %v: spec = %s, want %s", full, got, want)
		}
	}
}

// A field that conflicts with the selected oneOf arm leaves, even when it comes first: the object
// keeps its arm.
func TestConflictKeepsTheSelectedArm(t *testing.T) {
	t.Parallel()
	str := func(name string) *crField {
		return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}}
	}
	note, http, queue := str("note"), str("http"), str("queue")
	note.iac = &model.IaCHints{ConflictsWith: []string{"http"}}
	spec := &crType{Name: "ThingSpec", Fields: []*crField{note, http, queue}, groups: []model.OneOfGroup{{Arms: []string{"http", "queue"}}}}

	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	out := &omap{}
	out.set("note", "sample-note")
	out.set("http", "sample-http")
	if err := v.applyKnobRules(spec, "", out, true); err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(out), `{"http":"sample-http"}`; got != want {
		t.Errorf("spec = %s, want %s", got, want)
	}
}

// A field that an enum value needs follows its own requires entries when the value is picked: mode
// m1 needs endpoint, endpoint needs region eu, and policy p1 needs region us. No spec breaks a rule,
// and the sweep still sends every value.
func TestValueRequiresFollowsTheRequiresOfANeededField(t *testing.T) {
	t.Parallel()
	mode, policy := enumField("mode", "Mode", "m1", "m2"), enumField("policy", "Policy", "p1", "p2")
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "M1", Requires: []model.IaCRequires{{Field: "endpoint"}}},
		{Value: "M2"},
	}}
	policy.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "P1", Requires: []model.IaCRequires{{Field: "region", Equals: "us", HasEquals: true}}},
		{Value: "P2"},
	}}
	str := func(name string) *crField {
		return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}}
	}
	endpoint, region := str("endpoint"), str("region")
	endpoint.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "region", Equals: "eu", HasEquals: true}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{mode, policy, endpoint, region}}}

	sent := map[any]bool{}
	for _, spec := range allSpecs(t, d) {
		if spec.get("mode") == "m1" && spec.get("endpoint") == nil ||
			spec.get("endpoint") != nil && spec.get("region") != "eu" ||
			spec.get("policy") == "p1" && spec.get("region") != "us" {
			t.Errorf("spec %s breaks a knob rule", specJSON(spec))
		}
		sent[spec.get("mode")], sent[spec.get("policy")] = true, true
	}
	for _, value := range []string{"m1", "m2", "p1", "p2"} {
		if !sent[value] {
			t.Errorf("no spec sends %s", value)
		}
	}
}

// Two enum values that need the two sides of a conflict are not picked together: mode m1 needs
// endpoint, policy p1 needs token, and the API refuses endpoint next to token. No spec breaks a
// rule, and the sweep still sends every value.
func TestValueRequiresOfTwoSidesOfAConflict(t *testing.T) {
	t.Parallel()
	mode, policy := enumField("mode", "Mode", "m1", "m2"), enumField("policy", "Policy", "p1", "p2")
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "M1", Requires: []model.IaCRequires{{Field: "endpoint"}}},
		{Value: "M2"},
	}}
	policy.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "P1", Requires: []model.IaCRequires{{Field: "token"}}},
		{Value: "P2"},
	}}
	str := func(name string) *crField {
		return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}}
	}
	endpoint, token := str("endpoint"), str("token")
	endpoint.iac = &model.IaCHints{ConflictsWith: []string{"token"}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{mode, policy, endpoint, token}}}

	sent := map[any]bool{}
	for _, spec := range allSpecs(t, d) {
		if spec.get("mode") == "m1" && spec.get("endpoint") == nil ||
			spec.get("policy") == "p1" && spec.get("token") == nil ||
			spec.get("endpoint") != nil && spec.get("token") != nil {
			t.Errorf("spec %s breaks a knob rule", specJSON(spec))
		}
		sent[spec.get("mode")], sent[spec.get("policy")] = true, true
	}
	for _, value := range []string{"m1", "m2", "p1", "p2"} {
		if !sent[value] {
			t.Errorf("no spec sends %s", value)
		}
	}
}

// Two equalsAny entries of one sibling take a value that both allow.
func TestEqualsAnyTakesAValueThatEveryRuleAllows(t *testing.T) {
	t.Parallel()
	a, b := enumField("a", "A", "a1", "a2"), enumField("b", "B", "b1", "b2")
	a.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "A1", Requires: []model.IaCRequires{{Field: "region", EqualsAny: []any{"eu", "us"}}}},
		{Value: "A2"},
	}}
	b.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "B1", Requires: []model.IaCRequires{{Field: "region", EqualsAny: []any{"ap", "us"}}}},
		{Value: "B2"},
	}}
	region := &crField{API: "region", JSON: "region", GoName: "Region", Optional: true, typ: &model.Type{Kind: model.String}}
	spec := &crType{Name: "ThingSpec", Fields: []*crField{a, b, region}}

	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	out := &omap{}
	out.set("a", "a1")
	out.set("b", "b1")
	if err := v.applyKnobRules(spec, "", out, true); err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(out), `{"a":"a1","b":"b1","region":"us"}`; got != want {
		t.Errorf("spec = %s, want %s", got, want)
	}
}

// A plain part of an object example is not a value of e2e.yaml: a value_requires entry of an enum
// that the sweep varies can replace it. Mode b needs endpoint us, and the example sends eu.
func TestExamplePartYieldsToValueRequires(t *testing.T) {
	t.Parallel()
	mode := enumField("mode", "Mode", "a", "b")
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "A"},
		{Value: "B", Requires: []model.IaCRequires{{Field: "endpoint", Equals: "us", HasEquals: true}}},
	}}
	endpoint := &crField{API: "endpoint", JSON: "endpoint", GoName: "Endpoint", Optional: true, typ: &model.Type{Kind: model.String}}
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{mode, endpoint}})
	config.iac = &model.IaCHints{Examples: []any{map[string]any{"mode": "A", "endpoint": "eu"}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{config}}}

	sentB := false
	for _, spec := range allSpecs(t, d) {
		object, _ := spec.get("config").(*omap)
		if object == nil || object.get("mode") != "b" {
			continue
		}
		sentB = true
		if object.get("endpoint") != "us" {
			t.Errorf("spec %s sends mode b without endpoint us", specJSON(spec))
		}
	}
	if !sentB {
		t.Error("no spec sends mode b")
	}
}

// A list of enums that loses a clashing item keeps the size that the contract requires: it takes
// another value that fits. Policy p1 needs region us, and level l1 needs region eu.
func TestEnumListKeepsItsMinItems(t *testing.T) {
	t.Parallel()
	policy := enumField("policy", "Policy", "p1", "p2")
	policy.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "P1", Requires: []model.IaCRequires{{Field: "region", Equals: "us", HasEquals: true}}},
		{Value: "P2"},
	}}
	levels := enumListField("levels", "Level", "l1", "l2", "l3")
	levels.Optional = false
	two := int64(2)
	levels.typ.MinItems = &two
	levels.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "L1", Requires: []model.IaCRequires{{Field: "region", Equals: "eu", HasEquals: true}}},
		{Value: "L2"},
		{Value: "L3"},
	}}
	region := &crField{API: "region", JSON: "region", GoName: "Region", Optional: true, typ: &model.Type{Kind: model.String}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{policy, levels, region}}}

	sent := map[string]bool{}
	for _, spec := range allSpecs(t, d) {
		items, _ := spec.get("levels").([]any)
		if len(items) < 2 {
			t.Errorf("spec %s sends fewer than 2 levels", specJSON(spec))
		}
		for _, item := range items {
			name, _ := item.(string)
			sent[name] = true
			if name == "l1" && spec.get("region") != "eu" {
				t.Errorf("spec %s sends l1 without region eu", specJSON(spec))
			}
		}
		if spec.get("policy") == "p1" && spec.get("region") != "us" {
			t.Errorf("spec %s sends p1 without region us", specJSON(spec))
		}
	}
	for _, value := range []string{"l1", "l2", "l3"} {
		if !sent[value] {
			t.Errorf("no spec sends %s", value)
		}
	}
}

// A list of enums that loses every item is sent as an empty list when the CR requires it, and
// leaves the object when it is optional. It is never null.
func TestEnumListThatLosesEveryItem(t *testing.T) {
	t.Parallel()
	for _, optional := range []bool{false, true} {
		policy := enumField("policy", "Policy", "p1", "p2")
		policy.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
			{Value: "P1", Requires: []model.IaCRequires{{Field: "region", Equals: "us", HasEquals: true}}},
			{Value: "P2"},
		}}
		levels := enumListField("levels", "Level", "l1")
		levels.Optional = optional
		levels.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
			{Value: "L1", Requires: []model.IaCRequires{{Field: "region", Equals: "eu", HasEquals: true}}},
		}}
		region := &crField{API: "region", JSON: "region", GoName: "Region", Optional: true, typ: &model.Type{Kind: model.String}}
		spec := &crType{Name: "ThingSpec", Fields: []*crField{policy, levels, region}}

		v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
		out := &omap{}
		out.set("policy", "p1")
		out.set("levels", []any{"l1"})
		if err := v.applyKnobRules(spec, "", out, true); err != nil {
			t.Fatal(err)
		}
		want := `{"policy":"p1","levels":[],"region":"us"}`
		if optional {
			want = `{"policy":"p1","region":"us"}`
		}
		if got := specJSON(out); got != want {
			t.Errorf("optional %v: spec = %s, want %s", optional, got, want)
		}
	}
}

// The selected arm, an enum list, pins what its items need before another enum picks a value: the
// arm stays with its item, and policy takes p2.
func TestEnumListArmPinsItsItemsFirst(t *testing.T) {
	t.Parallel()
	policy := enumField("policy", "Policy", "p1", "p2")
	policy.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "P1", Requires: []model.IaCRequires{{Field: "region", Equals: "us", HasEquals: true}}},
		{Value: "P2"},
	}}
	levels := enumListField("levels", "Level", "l1")
	levels.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "L1", Requires: []model.IaCRequires{{Field: "region", Equals: "eu", HasEquals: true}}},
	}}
	other := &crField{API: "other", JSON: "other", GoName: "Other", Optional: true, typ: &model.Type{Kind: model.String}}
	region := &crField{API: "region", JSON: "region", GoName: "Region", Optional: true, typ: &model.Type{Kind: model.String}}
	spec := &crType{Name: "ThingSpec", Fields: []*crField{policy, levels, other, region}, groups: []model.OneOfGroup{{Arms: []string{"levels", "other"}}}}

	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	out := &omap{}
	out.set("policy", "p1")
	out.set("levels", []any{"l1"})
	if err := v.applyKnobRules(spec, "", out, true); err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(out), `{"policy":"p2","levels":["l1"],"region":"eu"}`; got != want {
		t.Errorf("spec = %s, want %s", got, want)
	}
}

// The minimal spec gives an empty object arm a child, and the rules of the arm add what the child
// needs.
func TestNonEmptyArmFollowsTheRulesOfItsChild(t *testing.T) {
	t.Parallel()
	str := func(name string) *crField {
		return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}, iac: &model.IaCHints{}}
	}
	endpoint, region := str("endpoint"), str("region")
	endpoint.iac.Requires = []model.IaCRequires{{Field: "region", Equals: "eu", HasEquals: true}}
	http := objectField("http", model.Object, &crType{schema: "Http", Fields: []*crField{endpoint, region}})
	queue := str("queue")
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{http, queue}, groups: []model.OneOfGroup{{Arms: []string{"http", "queue"}}}}}

	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	_, minimal, _, err := v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(minimal), `{"http":{"endpoint":"sample-endpoint","region":"eu"}}`; got != want {
		t.Errorf("minimal spec = %s, want %s", got, want)
	}
}

// A field that the API requires pins what its needs need before an enum picks a value: mode needs
// endpoint, endpoint needs region eu, and policy p1 needs region us. Policy takes p2.
func TestRequiredFieldPinsItsNeedsFirst(t *testing.T) {
	t.Parallel()
	str := func(name string) *crField {
		return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}}
	}
	endpoint, mode, region := str("endpoint"), str("mode"), str("region")
	endpoint.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "region", Equals: "eu", HasEquals: true}}}
	mode.iac = &model.IaCHints{RequiredByAPI: true, Requires: []model.IaCRequires{{Field: "endpoint"}}}
	policy := enumField("policy", "Policy", "p1", "p2")
	policy.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "P1", Requires: []model.IaCRequires{{Field: "region", Equals: "us", HasEquals: true}}},
		{Value: "P2"},
	}}
	spec := &crType{Name: "ThingSpec", Fields: []*crField{endpoint, mode, policy, region}}

	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	out := &omap{}
	out.set("endpoint", "sample-endpoint")
	out.set("mode", "sample-mode")
	out.set("policy", "p1")
	if err := v.applyKnobRules(spec, "", out, true); err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(out), `{"endpoint":"sample-endpoint","mode":"sample-mode","policy":"p2","region":"eu"}`; got != want {
		t.Errorf("spec = %s, want %s", got, want)
	}
}

// An object example that holds a side of a conflict counts it, and the sweep sends the other side.
func TestObjectExampleWithAConflictSide(t *testing.T) {
	t.Parallel()
	str := func(name string) *crField {
		return &crField{API: name, JSON: name, GoName: goName(name), Optional: true, typ: &model.Type{Kind: model.String}}
	}
	a, b := str("a"), str("b")
	a.iac = &model.IaCHints{ConflictsWith: []string{"b"}}
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{a, b}})
	config.iac = &model.IaCHints{Examples: []any{map[string]any{"a": "x"}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{config}}}

	sentB := false
	for _, spec := range allSpecs(t, d) {
		object, _ := spec.get("config").(*omap)
		if object == nil {
			continue
		}
		if object.get("a") != nil && object.get("b") != nil {
			t.Errorf("spec %s sends a with b", specJSON(spec))
		}
		sentB = sentB || object.get("b") != nil
	}
	if !sentB {
		t.Error("no spec sends b")
	}
}

// A knob example of a map or a list of objects is checked entry by entry: the keys of a map are not
// fields of the object.
func TestExampleOfAMapOrAListOfObjects(t *testing.T) {
	t.Parallel()
	for _, kind := range []model.Kind{model.Map, model.List} {
		endpoint := plainField("endpoint")
		endpoint.Optional = false
		targets := objectField("targets", model.Object, &crType{schema: "Target", Fields: []*crField{endpoint}})
		targets.typ = &model.Type{Kind: kind, Elem: targets.typ}
		entry := map[string]any{"endpoint": "https://example.com"}
		var example any = []any{entry}
		if kind == model.Map {
			example = map[string]any{"primary": entry}
		}
		targets.iac = &model.IaCHints{Examples: []any{example}}
		d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{targets}}}
		v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
		full, _, _, err := v.specs(d)
		if err != nil {
			t.Fatalf("%s: the example keeps every rule, but generation failed: %v", kind, err)
		}
		if got := specJSON(full.get("targets")); !strings.Contains(got, "https://example.com") {
			t.Errorf("%s: the full spec sends targets %s, want the example", kind, got)
		}
	}
}

// A number that a knob states takes the spelling that the CRD of a resource.Quantity admits: a
// fraction is a decimal string. This holds for an example, a number inside an object example, and the
// value that a requires knob names.
func TestNumberKnobValuesUseTheQuantitySpelling(t *testing.T) {
	t.Parallel()
	number := func(name string) *crField {
		f := plainField(name)
		f.typ = &model.Type{Kind: model.Number, Format: "double"}
		return f
	}
	ratio := number("ratio")
	ratio.iac = &model.IaCHints{Examples: []any{0.5}}
	scale := number("scale")
	mode := plainField("mode")
	mode.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "scale", Equals: 1.5, HasEquals: true}}}
	limits := objectField("limits", model.Object, &crType{schema: "Limits", Fields: []*crField{number("max")}})
	limits.iac = &model.IaCHints{Examples: []any{map[string]any{"max": 2.5}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{ratio, scale, mode, limits}}}
	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	full, _, _, err := v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(full), `{"ratio":"0.5","scale":"1.5","mode":"sample-mode","limits":{"max":"2.5"}}`; got != want {
		t.Errorf("the full spec is %s, want %s", got, want)
	}
}

// A knob example of an object sets the arms of each oneOf as the CRD admits: exactly one, or at most
// one when the group allows none.
func TestExampleSetsTheArmsThatTheOneOfAdmits(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		example   map[string]any
		allowNone bool
		ok        bool
	}{
		"one arm":                  {map[string]any{"a": "x"}, false, true},
		"two arms":                 {map[string]any{"a": "x", "b": "y"}, true, false},
		"no arm of exactly one":    {map[string]any{"note": "x"}, false, false},
		"no arm when none is fine": {map[string]any{"note": "x"}, true, true},
	} {
		config := &crType{schema: "Config", Fields: []*crField{plainField("a"), plainField("b"), plainField("note")},
			groups: []model.OneOfGroup{{Arms: []string{"a", "b"}, AllowNone: tc.allowNone}}}
		f := objectField("config", model.Object, config)
		f.iac = &model.IaCHints{Examples: []any{tc.example}}
		d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{f}}}
		v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
		_, _, _, err := v.specs(d)
		if tc.ok && err != nil {
			t.Errorf("%s: the example fits the oneOf, but generation failed: %v", name, err)
		}
		if !tc.ok && (err == nil || !strings.Contains(err.Error(), "arms of the oneOf")) {
			t.Errorf("%s: the example breaks the oneOf, but generation gave %v", name, err)
		}
	}
}

// A requires knob that names an object value gives the object that value: the search tries the
// values that the rules name for an object or a list too.
func TestRequiresTakesTheObjectThatItNames(t *testing.T) {
	t.Parallel()
	endpoint := plainField("endpoint")
	endpoint.Optional = false
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{endpoint}})
	mode := plainField("mode")
	mode.Optional = false
	mode.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "config", Equals: map[string]any{"endpoint": "https://needed"}, HasEquals: true}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{mode, config}}}
	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	full, minimal, _, err := v.specs(d)
	if err != nil {
		t.Fatalf("the knob names a config that every rule keeps, but generation failed: %v", err)
	}
	for _, spec := range []*omap{full, minimal} {
		if got := specJSON(spec.get("config")); got != `{"endpoint":"https://needed"}` {
			t.Errorf("the spec %s has config %s, want the value that mode requires", specJSON(spec), got)
		}
	}
}

// A requires knob can name a oneOf arm. No spec keeps the field that needs the arm next to the
// other arm: the search drops the field, or picks the arm that it needs.
func TestRequiresOnAnArmHolds(t *testing.T) {
	t.Parallel()
	note := plainField("note")
	note.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "http"}}}
	spec := &crType{Name: "ThingSpec", schema: "ThingSpec", Fields: []*crField{note, plainField("http"), plainField("queue")},
		groups: []model.OneOfGroup{{Arms: []string{"http", "queue"}}}}
	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	full, minimal, steps, err := v.specs(&kindData{Kind: "Thing", Spec: spec})
	if err != nil {
		t.Fatalf("every arm has a spec that keeps the rule, but generation failed: %v", err)
	}
	queue := false
	for _, s := range append([]*omap{full, minimal}, sweepSpecs(steps)...) {
		if s.get("note") != nil && s.get("http") == nil {
			t.Errorf("the spec %s keeps note without the http arm that it requires", specJSON(s))
		}
		queue = queue || s.get("queue") != nil
	}
	if !queue {
		t.Error("no spec sends the queue arm")
	}
}

// An enum whose only usable value is its accepted zero value sends it when a rule needs the field.
func TestRequiresTakesTheAcceptedZeroValue(t *testing.T) {
	t.Parallel()
	mode := plainField("mode")
	mode.Optional = false
	mode.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "level"}}}
	level := enumField("level", "Level")
	level.enum.Values = []enumValue{{API: "ZERO", Name: "unspecified"}}
	spec := &crType{Name: "ThingSpec", Fields: []*crField{mode, level}}
	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	full, minimal, _, err := v.specs(&kindData{Kind: "Thing", Spec: spec})
	if err != nil {
		t.Fatalf("the zero value keeps the rule, but generation failed: %v", err)
	}
	for _, s := range []*omap{full, minimal} {
		if got := s.get("level"); got != "unspecified" {
			t.Errorf("the spec %s has level %v, want the zero value that mode needs", specJSON(s), got)
		}
	}
}

// A value that e2e.yaml skips is never sent, also inside an object that a rule names.
func TestRuleObjectNeverSendsASkippedValue(t *testing.T) {
	t.Parallel()
	kind := enumField("kind", "Kind", "k1", "k2")
	kind.Optional = false
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{kind}})
	mode := enumField("mode", "Mode", "a", "b")
	mode.Optional = false
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "A", Requires: []model.IaCRequires{{Field: "config", Equals: map[string]any{"kind": "K1"}, HasEquals: true}}},
	}}
	file := &e2eFile{SkipValues: map[string]e2eSkipValues{"Kind": {Values: []string{"K1"}, Reason: "the test account cannot send it"}}}
	v := &sampleValues{file: file, used: map[string]bool{}}
	full, minimal, steps, err := v.specs(&kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{mode, config}}})
	if err != nil {
		if !strings.Contains(err.Error(), "the value A of mode") {
			t.Fatalf("generation failed, but not for mode a, which cannot be sent without k1: %v", err)
		}
		return // mode a needs the skipped k1: the run names it
	}
	for _, s := range append([]*omap{full, minimal}, sweepSpecs(steps)...) {
		if strings.Contains(specJSON(s), `"k1"`) {
			t.Errorf("the spec %s sends the skipped value k1", specJSON(s))
		}
	}
}

// A knob example that holds a value that e2e.yaml skips is not used: the generator builds the value.
func TestExampleNeverSendsASkippedValue(t *testing.T) {
	t.Parallel()
	kind := enumField("kind", "Kind", "k1", "k2")
	kind.Optional = false
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{kind}})
	config.Optional = false
	config.iac = &model.IaCHints{Examples: []any{map[string]any{"kind": "K1"}}}
	file := &e2eFile{SkipValues: map[string]e2eSkipValues{"Kind": {Values: []string{"K1"}, Reason: "the test account cannot send it"}}}
	v := &sampleValues{file: file, used: map[string]bool{}}
	full, minimal, steps, err := v.specs(&kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{config}}})
	if err != nil {
		t.Fatalf("k2 keeps every rule, but generation failed: %v", err)
	}
	for _, s := range append([]*omap{full, minimal}, sweepSpecs(steps)...) {
		if strings.Contains(specJSON(s), `"k1"`) {
			t.Errorf("the spec %s sends the skipped value k1", specJSON(s))
		}
	}
}

// A requires value is the same object as a value of e2e.yaml whatever the order of its keys: the
// contract order of the fields is not the sorted order of a map.
func TestRequiresObjectMatchesInAnyKeyOrder(t *testing.T) {
	t.Parallel()
	z, a := plainField("z"), plainField("a")
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{z, a}})
	mode := plainField("mode")
	mode.Optional = false
	mode.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "config", Equals: map[string]any{"a": "x", "z": "y"}, HasEquals: true}}}
	file := &e2eFile{Values: map[string]any{"config": map[string]any{"a": "x", "z": "y"}}}
	v := &sampleValues{file: file, used: map[string]bool{}}
	if _, _, _, err := v.specs(&kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{mode, config}}}); err != nil {
		t.Fatalf("e2e.yaml sets the config that mode requires, but generation failed: %v", err)
	}
}

// A required field that requires an arm of a oneOf that allows none gets the arm in the minimal spec,
// which starts with no arm.
func TestRequiresAddsAnArmToAnEmptyOneOf(t *testing.T) {
	t.Parallel()
	mode := plainField("mode")
	mode.Optional = false
	mode.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "http"}}}
	spec := &crType{Name: "ThingSpec", schema: "ThingSpec", Fields: []*crField{mode, plainField("http"), plainField("queue")},
		groups: []model.OneOfGroup{{Arms: []string{"http", "queue"}, AllowNone: true}}}
	// mode is in every spec, so no spec can send queue.
	file := &e2eFile{SkipChoices: map[string]e2eSkipChoices{"ThingSpec": {Choices: []string{"queue"}, Reason: "mode needs http"}}}
	v := &sampleValues{file: file, used: map[string]bool{}}
	_, minimal, _, err := v.specs(&kindData{Kind: "Thing", Spec: spec})
	if err != nil {
		t.Fatalf("the http arm keeps the rule, but generation failed: %v", err)
	}
	if minimal.get("http") == nil {
		t.Errorf("the minimal spec %s has no http arm, which mode requires", specJSON(minimal))
	}
}

// A whole number above 2^53 keeps every digit: it never goes through a float64.
func TestIntegerKnobValueStaysExact(t *testing.T) {
	t.Parallel()
	const big = int64(9007199254740993)
	id := plainField("id")
	id.Optional = false
	id.typ = &model.Type{Kind: model.Integer, Format: "int64"}
	id.iac = &model.IaCHints{Examples: []any{big}}
	limit := plainField("limit")
	limit.typ = &model.Type{Kind: model.Integer, Format: "int64"}
	mode := plainField("mode")
	mode.Optional = false
	mode.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "limit", Equals: "9007199254740993", HasEquals: true}}}
	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	full, minimal, _, err := v.specs(&kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{id, limit, mode}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []*omap{full, minimal} {
		if got := s.get("id"); got != big {
			t.Errorf("the spec %s has id %v, want the example %d", specJSON(s), got, big)
		}
		if got := s.get("limit"); got != big {
			t.Errorf("the spec %s has limit %v, want the value %d that mode requires", specJSON(s), got, big)
		}
	}
}

// A scalar enum that is a oneOf arm takes any of its values, as another enum does: the search finds
// the pair of arm values that keeps the rules.
func TestScalarEnumArmTakesEveryValue(t *testing.T) {
	t.Parallel()
	region := enumField("region", "Region", "eu", "us")
	region.Optional = false
	mode := enumField("mode", "Mode", "a", "b")
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "A", Requires: []model.IaCRequires{{Field: "region", Equals: "EU", HasEquals: true}}},
		{Value: "B", Requires: []model.IaCRequires{{Field: "region", Equals: "US", HasEquals: true}}},
	}}
	policy := enumField("policy", "Policy", "x", "y")
	policy.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "X", Requires: []model.IaCRequires{{Field: "region", Equals: "US", HasEquals: true}}},
		{Value: "Y", Requires: []model.IaCRequires{{Field: "region", Equals: "EU", HasEquals: true}}},
	}}
	spec := &crType{Name: "ThingSpec", schema: "ThingSpec", Fields: []*crField{region, mode, policy},
		groups: []model.OneOfGroup{{Arms: []string{"mode"}}, {Arms: []string{"policy"}}}}
	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	if _, _, _, err := v.specs(&kindData{Kind: "Thing", Spec: spec}); err != nil {
		t.Fatalf("a+y and b+x keep every rule, but generation failed: %v", err)
	}
}

// A whole number above 2^53 in an object example keeps every digit in every spec, also in a sweep
// copy that keeps only the plain parts of the example.
func TestObjectExampleKeepsAnExactInteger(t *testing.T) {
	t.Parallel()
	const big = int64(9007199254740993)
	number := plainField("number")
	number.typ = &model.Type{Kind: model.Integer, Format: "int64"}
	mode := enumField("mode", "Mode", "a", "b")
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{number, mode}})
	config.Optional = false
	config.iac = &model.IaCHints{Examples: []any{map[string]any{"number": big, "mode": "A"}}}
	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	full, minimal, steps, err := v.specs(&kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{config}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range append([]*omap{full, minimal}, sweepSpecs(steps)...) {
		if got := s.get("config").(*omap).get("number"); got != big {
			t.Errorf("the spec %s has number %v, want the example %d", specJSON(s), got, big)
		}
	}
}

// A plain list of enums can repeat an item to keep its minItems when the other items clash. A set
// cannot, so the same rules cannot hold for a set.
func TestPlainListRepeatsAnItemThatKeepsTheRules(t *testing.T) {
	t.Parallel()
	for _, kind := range []model.Kind{model.List, model.Set} {
		region := enumField("region", "Region", "eu", "us")
		region.Optional = false
		levels := enumListField("levels", "Level", "l1", "l2")
		levels.typ.Kind = kind
		levels.Optional = false
		least := int64(2)
		levels.typ.MinItems = &least
		levels.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
			{Value: "L1", Requires: []model.IaCRequires{{Field: "region", Equals: "EU", HasEquals: true}}},
			{Value: "L2", Requires: []model.IaCRequires{{Field: "region", Equals: "US", HasEquals: true}}},
		}}
		d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{region, levels}}}
		v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
		full, _, steps, err := v.specs(d)
		if kind == model.Set {
			if err == nil || !strings.Contains(err.Error(), "knobs of the object cannot all hold") {
				t.Errorf("a set cannot repeat an item, but generation gave %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("[L1, L1] and [L2, L2] keep every rule, but generation failed: %v", err)
		}
		sent := map[string]bool{}
		for _, spec := range append([]*omap{full}, sweepSpecs(steps)...) {
			items := literalStrings(spec.get("levels"))
			if len(items) < 2 {
				t.Errorf("the spec %s has fewer than 2 levels", specJSON(spec))
			}
			for _, item := range items {
				sent[item] = true
			}
		}
		if !sent["l1"] || !sent["l2"] {
			t.Errorf("the specs sent levels %v, want l1 and l2", sent)
		}
	}
}

func sweepSpecs(steps [][]sweepCopy) []*omap {
	var specs []*omap
	for _, step := range steps {
		for _, c := range step {
			specs = append(specs, c.spec)
		}
	}
	return specs
}

// A knob value that breaks a limit of its contract type fails generation: the CRD or the API refuses
// it, and the spec sends it as it is.
func TestKnobValueKeepsTheLimitsOfItsType(t *testing.T) {
	t.Parallel()
	n := func(v int64) *int64 { return &v }
	x := func(v float64) *float64 { return &v }
	for name, tc := range map[string]struct {
		typ     *model.Type
		markers []string
		example any
		ok      bool
	}{
		"short enough":         {&model.Type{Kind: model.String, MaxLength: n(3)}, nil, "abc", true},
		"too long":             {&model.Type{Kind: model.String, MaxLength: n(3)}, nil, "abcd", false},
		"too short":            {&model.Type{Kind: model.String, MinLength: n(2)}, nil, "a", false},
		"pattern":              {&model.Type{Kind: model.String, Pattern: "^[a-z]+$"}, nil, "A1", false},
		"date-time":            {&model.Type{Kind: model.String, Format: "date-time"}, nil, "yesterday", false},
		"below the minimum":    {&model.Type{Kind: model.Integer, Format: "int32", Minimum: x(1)}, nil, float64(0), false},
		"above the maximum":    {&model.Type{Kind: model.Number, Format: "double", Maximum: x(1)}, nil, 1.5, false},
		"too many items":       {&model.Type{Kind: model.List, MaxItems: n(1), Elem: &model.Type{Kind: model.String}}, nil, []any{"a", "b"}, false},
		"an item too long":     {&model.Type{Kind: model.List, Elem: &model.Type{Kind: model.String, MaxLength: n(1)}}, nil, []any{"ab"}, false},
		"a repeated set item":  {&model.Type{Kind: model.Set, Elem: &model.Type{Kind: model.String}}, nil, []any{"a", "a"}, false},
		"a repeated list item": {&model.Type{Kind: model.List, Elem: &model.Type{Kind: model.String}}, nil, []any{"a", "a"}, true},
		"listType=set":         {&model.Type{Kind: model.List, Elem: &model.Type{Kind: model.String}}, []string{"+listType=set"}, []any{"a", "a"}, false},
		"too few map entries":  {&model.Type{Kind: model.Map, MinItems: n(2), Elem: &model.Type{Kind: model.String}}, nil, map[string]any{"a": "b"}, false},
	} {
		f := plainField("value")
		f.typ, f.Markers = tc.typ, tc.markers
		f.iac = &model.IaCHints{Examples: []any{tc.example}}
		d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{f}}}
		v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
		_, _, _, err := v.specs(d)
		if tc.ok && err != nil {
			t.Errorf("%s: the value keeps every limit, but generation failed: %v", name, err)
		}
		if !tc.ok && (err == nil || !strings.Contains(err.Error(), "the x-coralogix-iac value of the field")) {
			t.Errorf("%s: the value breaks a limit, but generation gave %v", name, err)
		}
	}
}

// A list-map refuses two items with one key.
func TestKnobValueKeepsTheKeysOfAListMap(t *testing.T) {
	t.Parallel()
	name := plainField("name")
	name.Optional = false
	rules := objectField("rules", model.Object, &crType{schema: "Rule", Fields: []*crField{name}})
	rules.typ = &model.Type{Kind: model.List, Elem: rules.typ}
	rules.Markers = []string{"+listType=map", "+listMapKey=name"}
	rules.iac = &model.IaCHints{Examples: []any{[]any{map[string]any{"name": "a"}, map[string]any{"name": "a"}}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{rules}}}
	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	if _, _, _, err := v.specs(d); err == nil || !strings.Contains(err.Error(), "repeats the list-map key") {
		t.Errorf("the example repeats the key a, but generation gave %v", err)
	}
}
