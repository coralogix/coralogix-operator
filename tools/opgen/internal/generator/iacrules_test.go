package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/sdkcheck"
)

// textField is an optional string field.
func textField(api string) *crField {
	return &crField{API: api, JSON: api, GoName: goName(api), Optional: true, typ: &model.Type{Kind: model.String}}
}

// withKnobs gives a field the rule knobs of the contract.
func withKnobs(f *crField, h model.IaCHints) *crField {
	f.iac = &h
	return f
}

func needs(field string) model.IaCRequires { return model.IaCRequires{Field: field} }

func needsValue(field string, value any) model.IaCRequires {
	return model.IaCRequires{Field: field, Equals: value, HasEquals: true}
}

func needsAny(field string, values ...any) model.IaCRequires {
	return model.IaCRequires{Field: field, EqualsAny: values}
}

// ruleSpecs builds the specs of a kind with the fields, as the generator does: the pass, the
// minimal lines of e2e.yaml, and the final check. The update step, which needs the SDK, is left out.
func ruleSpecs(t *testing.T, file *e2eFile, fields ...*crField) (full, minimal *omap, steps [][]sweepCopy, err error) {
	t.Helper()
	file.Update = &e2eUpdate{Skip: "the test checks the specs only"}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: fields}}
	full, minimal, e2e, err := buildValues(d, nil, file)
	if err != nil {
		return nil, nil, nil, err
	}
	return full, minimal, e2e.Steps, nil
}

// copiesJSON lists the JSON of every copy of every step.
func copiesJSON(steps [][]sweepCopy) []string {
	var out []string
	for _, step := range steps {
		for _, c := range step {
			out = append(out, specJSON(c.spec))
		}
	}
	return out
}

func TestRequiresKnob(t *testing.T) {
	t.Parallel()
	level := func() *crField { return enumField("level", "Level", "low", "mid", "high") }
	tests := []struct {
		name          string
		file          *e2eFile
		fields        func() []*crField
		full, minimal string
	}{
		{
			name: "equals sets the value",
			fields: func() []*crField {
				return []*crField{withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsValue("mode", "fast")}}), textField("mode")}
			},
			full: `{"note":"sample-note","mode":"fast"}`, minimal: `{}`,
		},
		{
			name: "the minimal spec gets the sibling of a field that it sets",
			fields: func() []*crField {
				return []*crField{withKnobs(textField("note"), model.IaCHints{RequiredByAPI: true, Requires: []model.IaCRequires{needs("mode")}}), textField("mode")}
			},
			full: `{"note":"sample-note","mode":"sample-mode"}`, minimal: `{"note":"sample-note","mode":"sample-mode"}`,
		},
		{
			name: "equalsAny takes the first value that e2e.yaml does not skip",
			file: &e2eFile{SkipValues: map[string]e2eSkipValues{"Level": {Values: []string{"MID"}, Reason: "a test reason"}}},
			fields: func() []*crField {
				return []*crField{withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsAny("level", "MID", "HIGH")}}), level()}
			},
			full: `{"note":"sample-note","level":"high"}`, minimal: `{}`,
		},
		{
			name: "a line of e2e.yaml wins over the value",
			file: &e2eFile{Values: map[string]any{"mode": "slow"}},
			fields: func() []*crField {
				return []*crField{withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsValue("mode", "fast")}}), textField("mode")}
			},
			full: `{"note":"sample-note","mode":"slow"}`, minimal: `{}`,
		},
		{
			name: "a value in the CR form of an integer",
			fields: func() []*crField {
				count := textField("count")
				count.typ = &model.Type{Kind: model.Integer, Format: "int64"}
				return []*crField{withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsValue("count", 2.0)}}), count}
			},
			full: `{"note":"sample-note","count":2}`, minimal: `{}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			file := test.file
			if file == nil {
				file = &e2eFile{}
			}
			full, minimal, _, err := ruleSpecs(t, file, test.fields()...)
			if err != nil {
				t.Fatal(err)
			}
			if got := specJSON(full); got != test.full {
				t.Errorf("full spec = %s, want %s", got, test.full)
			}
			if got := specJSON(minimal); got != test.minimal {
				t.Errorf("minimal spec = %s, want %s", got, test.minimal)
			}
		})
	}
}

// A requires knob that allows only some values of an enum leaves the sweep copies while the enum has
// another value to send, so every value reaches a test.
func TestRequiresKnobLetsTheSweepSendOtherValues(t *testing.T) {
	t.Parallel()
	note := withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsValue("level", "HIGH")}})
	full, _, steps, err := ruleSpecs(t, &e2eFile{}, note, enumField("level", "Level", "low", "high"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(full), `{"note":"sample-note","level":"high"}`; got != want {
		t.Errorf("full spec = %s, want %s", got, want)
	}
	if got, want := strings.Join(copiesJSON(steps), " "), `{"level":"low"}`; got != want {
		t.Errorf("copies = %s, want %s", got, want)
	}
}

func TestConflictsWithKnob(t *testing.T) {
	t.Parallel()
	fields := func() []*crField {
		return []*crField{withKnobs(textField("a"), model.IaCHints{ConflictsWith: []string{"b"}}), textField("b"), textField("c")}
	}
	tests := []struct {
		name   string
		file   *e2eFile
		full   string
		copies string
	}{
		{"the full spec sets the first side, and a copy the other side", nil, `{"a":"sample-a","c":"sample-c"}`, `{"b":"sample-b","c":"sample-c"}`},
		{"a line of e2e.yaml picks the side", &e2eFile{Values: map[string]any{"b": "from-file"}}, `{"b":"from-file","c":"sample-c"}`, ``},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			file := test.file
			if file == nil {
				file = &e2eFile{}
			}
			full, _, steps, err := ruleSpecs(t, file, fields()...)
			if err != nil {
				t.Fatal(err)
			}
			if got := specJSON(full); got != test.full {
				t.Errorf("full spec = %s, want %s", got, test.full)
			}
			if got := strings.Join(copiesJSON(steps), " "); got != test.copies {
				t.Errorf("copies = %s, want %s", got, test.copies)
			}
		})
	}
}

// The coverage counts each side of a conflict: the guard names a side that no spec sends.
func TestConflictsWithKnobCountsBothSides(t *testing.T) {
	t.Parallel()
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{
		withKnobs(textField("a"), model.IaCHints{ConflictsWith: []string{"b"}}), textField("b"),
	}}}
	steps, v, err := specsOf(t, d, &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	for _, side := range []string{"a", "b"} {
		if !v.cov.covered[coverageKey{"conflict", "Thing", side}] {
			t.Errorf("the side %s is not covered", side)
		}
	}
	if len(steps) != 1 {
		t.Errorf("steps = %d, want one copy for the side b", len(steps))
	}
	if missing := v.cov.missing(); len(missing) != 0 {
		t.Errorf("missing = %v", missing)
	}
}

// A field that a requires knob adds wins over a conflict in the full spec. A sweep copy that sets
// the other side leaves out the field whose knob needs the first side.
func TestRequiresKnobWinsOverAConflict(t *testing.T) {
	t.Parallel()
	full, _, steps, err := ruleSpecs(t, &e2eFile{},
		withKnobs(textField("a"), model.IaCHints{Requires: []model.IaCRequires{needs("b")}}),
		withKnobs(textField("c"), model.IaCHints{ConflictsWith: []string{"b"}}),
		textField("b"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(full), `{"a":"sample-a","b":"sample-b"}`; got != want {
		t.Errorf("full spec = %s, want %s", got, want)
	}
	if got, want := strings.Join(copiesJSON(steps), " "), `{"c":"sample-c"}`; got != want {
		t.Errorf("copies = %s, want %s", got, want)
	}
}

func TestValueRequiresKnob(t *testing.T) {
	t.Parallel()
	// kind is a required enum; the value QUEUE needs topic "jobs".
	fields := func(values ...string) []*crField {
		kind := enumField("kind", "Kind", values...)
		kind.Optional = false
		kind.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{{Value: "QUEUE", Requires: []model.IaCRequires{needsValue("topic", "jobs")}}}}
		return []*crField{textField("topic"), kind}
	}
	tests := []struct {
		name                  string
		values                []string
		file                  *e2eFile
		full, minimal, copies string
	}{
		{"the sweep sets the sibling with the value", []string{"http", "queue"}, nil,
			`{"topic":"sample-topic","kind":"http"}`, `{"kind":"http"}`, `{"topic":"jobs","kind":"queue"}`},
		{"the minimal spec gets the sibling", []string{"queue", "http"}, nil,
			`{"topic":"jobs","kind":"queue"}`, `{"topic":"jobs","kind":"queue"}`, `{"topic":"sample-topic","kind":"http"}`},
		{"a line of e2e.yaml wins over the value", []string{"http", "queue"}, &e2eFile{Values: map[string]any{"topic": "from-file"}},
			`{"topic":"from-file","kind":"http"}`, `{"kind":"http"}`, `{"topic":"from-file","kind":"queue"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			file := test.file
			if file == nil {
				file = &e2eFile{}
			}
			full, minimal, steps, err := ruleSpecs(t, file, fields(test.values...)...)
			if err != nil {
				t.Fatal(err)
			}
			if got := specJSON(full); got != test.full {
				t.Errorf("full spec = %s, want %s", got, test.full)
			}
			if got := specJSON(minimal); got != test.minimal {
				t.Errorf("minimal spec = %s, want %s", got, test.minimal)
			}
			if got := strings.Join(copiesJSON(steps), " "); got != test.copies {
				t.Errorf("copies = %s, want %s", got, test.copies)
			}
		})
	}
}

// configField is an optional object config with the fields note and endpoint. With arms, it also
// has a oneOf of the arms http and queue.
func configField(note *crField, arms bool) *crField {
	config := &crType{schema: "Config", Fields: []*crField{note, textField("endpoint")}}
	if arms {
		http := &crType{schema: "Http", Fields: []*crField{textField("url")}}
		queue := &crType{schema: "Queue", Fields: []*crField{textField("topic")}}
		config.Fields = append(config.Fields, objectField("http", model.Object, http), objectField("queue", model.Object, queue))
		config.groups = []model.OneOfGroup{{Arms: []string{"http", "queue"}, AllowNone: true}}
	}
	return objectField("config", model.Object, config)
}

// A value of e2e.yaml wins over the value of a requires knob, also inside a fixed object.
func TestFinalCheckLetsE2EYAMLWin(t *testing.T) {
	t.Parallel()
	note := withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsValue("endpoint", "needed")}})
	file := &e2eFile{Values: map[string]any{"config": map[string]any{"note": "hi", "endpoint": "other"}}}
	full, _, _, err := ruleSpecs(t, file, configField(note, false))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(full), `{"config":{"endpoint":"other","note":"hi"}}`; got != want {
		t.Errorf("full spec = %s, want %s", got, want)
	}
}

// The pass does not make every spec that the knobs allow. The final check refuses a spec that
// breaks a rule, and the message names the spec and the line of e2e.yaml that fixes it.
func TestFinalCheckRefusesABrokenRule(t *testing.T) {
	t.Parallel()
	needsEndpoint := func() *crField {
		return withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsValue("endpoint", "needed")}})
	}
	level := func() *crField { return enumField("level", "Level", "low", "mid", "high") }
	tests := []struct {
		name   string
		file   *e2eFile
		fields func() []*crField
		line   string
		want   []string
	}{
		{
			name: "a requires chain of two steps",
			fields: func() []*crField {
				return []*crField{
					withKnobs(textField("a"), model.IaCHints{RequiredByAPI: true, Requires: []model.IaCRequires{needs("b")}}),
					withKnobs(textField("b"), model.IaCHints{Requires: []model.IaCRequires{needsValue("c", "x")}}),
					textField("c"),
				}
			},
			line: "minimal.c",
			want: []string{"the minimal spec breaks the requires knob of b: c must be set", "add c to e2e.yaml minimal"},
		},
		{
			name:   "a fixed object of e2e.yaml",
			file:   &e2eFile{Values: map[string]any{"config": map[string]any{"note": "hi"}}},
			fields: func() []*crField { return []*crField{configField(needsEndpoint(), false)} },
			line:   "values.config",
			want:   []string{"the full spec breaks the requires knob of config.note: config.endpoint must be set", "add endpoint to the value of config in e2e.yaml values"},
		},
		{
			name:   "a null sibling in a fixed object of e2e.yaml",
			file:   &e2eFile{Values: map[string]any{"config": map[string]any{"note": "hi", "endpoint": nil}}},
			fields: func() []*crField { return []*crField{configField(needsEndpoint(), false)} },
			line:   "values.config",
			want:   []string{"the full spec breaks the requires knob of config.note: config.endpoint must be set", "add endpoint to the value of config in e2e.yaml values"},
		},
		{
			name:   "a minimal line of e2e.yaml",
			file:   &e2eFile{Minimal: map[string]any{"note": "hi"}},
			fields: func() []*crField { return []*crField{needsEndpoint(), textField("endpoint")} },
			line:   "minimal.endpoint",
			want:   []string{"the minimal spec breaks the requires knob of note: endpoint must be set", "add endpoint to e2e.yaml minimal"},
		},
		{
			name: "a fixed object that sets both sides of a conflict",
			file: &e2eFile{Values: map[string]any{"config": map[string]any{"note": "hi", "endpoint": "e"}}},
			fields: func() []*crField {
				return []*crField{configField(withKnobs(textField("note"), model.IaCHints{ConflictsWith: []string{"endpoint"}}), false)}
			},
			line: "values.config",
			want: []string{"the full spec sets config.note and config.endpoint", "conflictsWith knob of config.note"},
		},
		{
			name:   "a fixed object that sets two arms of a oneOf",
			file:   &e2eFile{Values: map[string]any{"config": map[string]any{"http": map[string]any{}, "queue": map[string]any{}}}},
			fields: func() []*crField { return []*crField{configField(textField("note"), true)} },
			line:   "values.config",
			want:   []string{"the full spec sets 2 arms of the oneOf in config (http, queue)"},
		},
		{
			name: "a value that e2e.yaml skips",
			file: &e2eFile{SkipValues: map[string]e2eSkipValues{"Level": {Values: []string{"MID"}, Reason: "a test reason"}}},
			fields: func() []*crField {
				return []*crField{withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsValue("level", "MID")}}), level()}
			},
			line: "values.level",
			want: []string{"the requires knob of note needs level", "MID sends enum MID, which e2e.yaml skips", "set level in e2e.yaml values"},
		},
		{
			name: "an arm that e2e.yaml skips",
			file: &e2eFile{SkipChoices: map[string]e2eSkipChoices{"Config": {Choices: []string{"http", "queue"}, Reason: "a test reason"}}},
			fields: func() []*crField {
				config := configField(withKnobs(textField("note"), model.IaCHints{RequiredByAPI: true, Requires: []model.IaCRequires{needs("http")}}), true)
				config.Optional = false
				return []*crField{config}
			},
			line: "values.config.http",
			want: []string{"a knob of config.note needs the oneOf arm config.http, which e2e.yaml skips"},
		},
		{
			name: "an arm that e2e.yaml skips, for a valueRequires knob",
			file: &e2eFile{SkipChoices: map[string]e2eSkipChoices{"Config": {Choices: []string{"http", "queue"}, Reason: "a test reason"}}},
			fields: func() []*crField {
				config := configField(textField("note"), true)
				kind := enumField("kind", "Kind", "queue", "http")
				kind.Optional = false
				kind.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{{Value: "QUEUE", Requires: []model.IaCRequires{needs("queue")}}}}
				config.object.Fields = append(config.object.Fields, kind)
				return []*crField{config}
			},
			line: "values.config.queue",
			want: []string{"a knob of config.kind needs the oneOf arm config.queue, which e2e.yaml skips"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			file := test.file
			if file == nil {
				file = &e2eFile{}
			}
			_, _, _, err := ruleSpecs(t, file, test.fields()...)
			shape := shapeOf(t, err, codeE2EInvalid)
			if shape.path != e2eFileName+":"+test.line {
				t.Errorf("path = %q, want %q", shape.path, e2eFileName+":"+test.line)
			}
			for _, want := range test.want {
				if !strings.Contains(shape.msg, want) {
					t.Errorf("message %q does not hold %q", shape.msg, want)
				}
			}
		})
	}
}

// A when entry is a line of e2e.yaml only in the copy that applies it. The minimal spec applies none,
// so a when entry that sets the sibling elsewhere does not excuse a minimal spec that breaks the rule.
func TestFinalCheckScopesWhenEntriesToTheirCopy(t *testing.T) {
	t.Parallel()
	note := withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsValue("endpoint", "needed")}})
	endpoint := textField("endpoint")
	endpoint.Optional = false
	file := &e2eFile{
		Minimal: map[string]any{"note": "hi"},
		When: []e2eWhen{
			{Match: map[string]any{"kind": "a"}, Set: map[string]any{"endpoint": "needed"}},
			{Match: map[string]any{"kind": "b"}, Set: map[string]any{"endpoint": "needed"}},
		},
	}
	full, _, _, err := ruleSpecs(t, file, note, endpoint, enumField("kind", "Kind", "a", "b"))
	if full != nil {
		t.Fatalf("want a refusal, got the full spec %s", specJSON(full))
	}
	shape := shapeOf(t, err, codeE2EInvalid)
	if want := e2eFileName + ":values.endpoint"; shape.path != want {
		t.Errorf("path = %q, want %q", shape.path, want)
	}
	for _, want := range []string{`the minimal spec breaks the requires knob of note: endpoint must be "needed"`, "set endpoint in e2e.yaml values"} {
		if !strings.Contains(shape.msg, want) {
			t.Errorf("message %q does not hold %q", shape.msg, want)
		}
	}
}

// An object that a knob gives is no object of e2e.yaml: the final check reads the rules inside it.
func TestFinalCheckReadsTheRulesInAKnobObject(t *testing.T) {
	t.Parallel()
	note := withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsValue("endpoint", "needed")}})
	mode := withKnobs(textField("mode"), model.IaCHints{Requires: []model.IaCRequires{
		needsValue("config", map[string]any{"note": "x", "endpoint": "wrong"}),
	}})
	full, _, _, err := ruleSpecs(t, &e2eFile{}, mode, configField(note, false))
	if full != nil {
		t.Fatalf("want a refusal, got the full spec %s", specJSON(full))
	}
	shape := shapeOf(t, err, codeE2EInvalid)
	if want := e2eFileName + ":values.config.endpoint"; shape.path != want {
		t.Errorf("path = %q, want %q", shape.path, want)
	}
	if want := `the full spec breaks the requires knob of config.note: config.endpoint must be "needed"`; !strings.Contains(shape.msg, want) {
		t.Errorf("message %q does not hold %q", shape.msg, want)
	}
}

// The final check refuses a spec that sends a skipped arm, also when the pass did not add it.
func TestFinalCheckRefusesASkippedArm(t *testing.T) {
	t.Parallel()
	file := &e2eFile{SkipChoices: map[string]e2eSkipChoices{"Config": {Choices: []string{"queue"}, Reason: "a test reason"}}}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{configField(textField("note"), true)}}}
	v := &sampleValues{file: file, used: map[string]bool{}}
	cov, err := newCoverage(d, file)
	if err != nil {
		t.Fatal(err)
	}
	g := &specGate{file: file, cov: cov, name: "the full spec", lines: v.fileLines(false, nil)}
	spec := (&omap{}).set("config", (&omap{}).set("queue", (&omap{}).set("topic", "t")))
	shape := shapeOf(t, g.object(d.Spec, spec, ""), codeE2EInvalid)
	if want := "the full spec sends the oneOf arm config.queue, which e2e.yaml skips"; !strings.Contains(shape.msg, want) {
		t.Errorf("message %q does not hold %q", shape.msg, want)
	}
	// A fixed object of e2e.yaml that sets the arm is the choice of the file.
	fixed := (&omap{}).set("config", map[string]any{"queue": map[string]any{"topic": "t"}})
	if err := g.object(d.Spec, fixed, ""); err != nil {
		t.Errorf("a fixed object: %v", err)
	}
}

// A rule knob that names a field below a list key of e2e.yaml fails before generation.
func TestRuleKnobOnAListKeyIsRefused(t *testing.T) {
	t.Parallel()
	rulesList := func() *crField {
		prio := enumField("prio", "Prio", "low", "high")
		prio.Optional = false
		x := withKnobs(textField("x"), model.IaCHints{Requires: []model.IaCRequires{needsValue("prio", "HIGH")}})
		return listOf(objectField("rules", model.Object, &crType{schema: "Rule", Fields: []*crField{prio, x}}))
	}
	tests := []struct {
		name string
		file *e2eFile
		line string
	}{
		{"distinct", &e2eFile{Distinct: []string{"rules.prio"}}, "distinct[0]"},
		{"sameGroup", &e2eFile{SameGroup: map[string][][]string{"rules.prio": {{"low"}, {"high"}}}}, "sameGroup.rules.prio"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			_, _, _, err := ruleSpecs(t, test.file, rulesList())
			shape := shapeOf(t, err, codeE2EInvalid)
			if shape.path != e2eFileName+":"+test.line {
				t.Errorf("path = %q, want %q", shape.path, e2eFileName+":"+test.line)
			}
			for _, want := range []string{"the requires knob of rules.x names rules.prio", "set the values in e2e.yaml"} {
				if !strings.Contains(shape.msg, want) {
					t.Errorf("message %q does not hold %q", shape.msg, want)
				}
			}
		})
	}
}

// The update step changes one field of the full spec, or adds it. The final check refuses a change
// that breaks the requires knob of a sibling, and a field that conflicts with a field of the spec. It
// lets a value that the knob allows through.
func TestFinalCheckRefusesAnUpdateThatBreaksARule(t *testing.T) {
	t.Parallel()
	build := func(values map[string]any, update *e2eUpdate) (*e2eData, error) {
		mode := textField("mode")
		note := withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsValue("mode", "fast")}})
		// The full spec sets note, the first side of the conflict, and leaves other out.
		other := withKnobs(textField("other"), model.IaCHints{ConflictsWith: []string{"note"}})
		d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{mode, note, other}}}
		ix := &refIndex{
			types: map[string]sdkcheck.Ref{"fields": {Name: "Thing"}},
			fields: map[string]sdkcheck.Ref{
				"Thing.Mode":  {Name: "Mode", Want: "*string"},
				"Thing.Note":  {Name: "Note", Want: "*string"},
				"Thing.Other": {Name: "Other", Want: "*string"},
			},
		}
		_, _, e2e, err := buildValues(d, ix, &e2eFile{Values: values, Update: update})
		return e2e, err
	}
	tests := []struct {
		name   string
		values map[string]any
		update *e2eUpdate
		want   string
	}{
		{"the first field", nil, nil, `the update spec breaks the requires knob of note: mode must be "fast"`},
		{"a value of the update line", nil, &e2eUpdate{Field: "mode", Value: "slow"}, `the update spec breaks the requires knob of note: mode must be "fast"`},
		{"a value of the run", nil, &e2eUpdate{Field: "mode", Value: "fast-@{run}"}, `the update spec breaks the requires knob of note: mode must be "fast"`},
		{"a field that conflicts with the spec", nil, &e2eUpdate{Field: "other", Value: "new-other"}, "the update spec sets other and note, and the conflictsWith knob of other refuses them together"},
		{"a value that e2e.yaml sets", map[string]any{"mode": "fast"}, &e2eUpdate{Field: "mode", Value: "slow"}, `the update spec breaks the requires knob of note: mode must be "fast"`},
		{"an allowed value", nil, &e2eUpdate{Field: "mode", Value: "fast"}, ""},
		{"another field", nil, &e2eUpdate{Field: "note", Value: "other"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e2e, err := build(tt.values, tt.update)
			if tt.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if e2e != nil {
				t.Fatalf("want a refusal, got an update step %+v", e2e.Update)
			}
			shape := shapeOf(t, err, codeE2EInvalid)
			if want := e2eFileName + ":update"; shape.path != want {
				t.Errorf("path = %q, want %q", shape.path, want)
			}
			if !strings.Contains(shape.msg, tt.want) {
				t.Errorf("message %q does not hold %q", shape.msg, tt.want)
			}
		})
	}
}

// The e2e test sets the name field to the name of the CR after it decodes a spec. The final check
// reads that name, so a rule that needs a value of the name fails, also when e2e.yaml sets it.
func TestFinalCheckReadsTheNameThatTheTestSets(t *testing.T) {
	t.Parallel()
	for _, file := range []*e2eFile{{}, {Values: map[string]any{"name": "needed"}}} {
		name := textField("name")
		name.Optional = false
		note := withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needsValue("name", "needed")}})
		full, _, _, err := ruleSpecs(t, file, name, note)
		if full != nil {
			t.Fatalf("want a refusal, got the full spec %s", specJSON(full))
		}
		shape := shapeOf(t, err, codeE2EInvalid)
		for _, want := range []string{`the full spec breaks the requires knob of note: name must be "needed"`, "the test sets name to the name of the CR at run time"} {
			if !strings.Contains(shape.msg, want) {
				t.Errorf("message %q does not hold %q", shape.msg, want)
			}
		}
	}
	// A rule that needs only the name passes: the test always sets it.
	name := textField("name")
	note := withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needs("name")}})
	if _, _, _, err := ruleSpecs(t, &e2eFile{Omit: []string{"name"}}, name, note); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// A groups line can put the sibling of a rule in another object of the CR. The pass reads a sibling
// only in the same object, so it does not apply the rule. The final check finds the sibling in the
// group, refuses a spec that breaks the rule, and names the line of e2e.yaml that holds it.
func TestFinalCheckFindsASiblingInAGroup(t *testing.T) {
	t.Parallel()
	fields := func() []*crField {
		note := withKnobs(textField("note"), model.IaCHints{RequiredByAPI: true, Requires: []model.IaCRequires{needsValue("mode", "fast")}})
		settings := &crType{Name: "ThingSettings", Fields: []*crField{textField("mode")}}
		group := &crField{API: "settings", JSON: "settings", GoName: "Settings", GoType: "ThingSettings", typ: &model.Type{Kind: model.Object}, object: settings, group: true}
		return []*crField{note, group}
	}
	tests := []struct {
		name string
		file *e2eFile
		line string
		want []string
	}{
		{"the full spec", &e2eFile{}, "values.settings.mode",
			[]string{`the full spec breaks the requires knob of note: settings.mode must be "fast"`, "set settings.mode in e2e.yaml values"}},
		{"the minimal spec", &e2eFile{Values: map[string]any{"settings.mode": "fast"}}, "minimal.settings",
			[]string{"the minimal spec breaks the requires knob of note: settings.mode must be set", "set settings in e2e.yaml minimal, with settings.mode"}},
		{"lines that hold the rule", &e2eFile{Values: map[string]any{"settings.mode": "fast"}, Minimal: map[string]any{"settings": map[string]any{"mode": "fast"}}}, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, _, _, err := ruleSpecs(t, tt.file, fields()...)
			if tt.want == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			shape := shapeOf(t, err, codeE2EInvalid)
			if shape.path != e2eFileName+":"+tt.line {
				t.Errorf("path = %q, want %q", shape.path, e2eFileName+":"+tt.line)
			}
			for _, want := range tt.want {
				if !strings.Contains(shape.msg, want) {
					t.Errorf("message %q does not hold %q", shape.msg, want)
				}
			}
		})
	}
}

// A fixed object of e2e.yaml can give a sibling from a Secret. The conversion sends the value, so
// the sibling is set.
func TestFinalCheckCountsASecretSibling(t *testing.T) {
	t.Parallel()
	note := withKnobs(textField("note"), model.IaCHints{Requires: []model.IaCRequires{needs("token")}})
	token := textField("token")
	token.secretRef = "tokenSecretKeyRef"
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{note, token, secretReferenceField(token)}})
	file := &e2eFile{Values: map[string]any{"config": map[string]any{"note": "hi", "tokenSecretKeyRef": map[string]any{"name": "fixture", "key": "token"}}}}
	if _, _, _, err := ruleSpecs(t, file, config); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// A fixed object of e2e.yaml can set a field from a Secret alone. The conversion sends the field, so
// its rules apply.
func TestFinalCheckReadsTheRulesOfASecretField(t *testing.T) {
	t.Parallel()
	token := withKnobs(textField("token"), model.IaCHints{Requires: []model.IaCRequires{needs("endpoint")}})
	token.secretRef = "tokenSecretKeyRef"
	config := objectField("config", model.Object, &crType{schema: "Config", Fields: []*crField{token, secretReferenceField(token), textField("endpoint")}})
	file := &e2eFile{Values: map[string]any{"config": map[string]any{"tokenSecretKeyRef": map[string]any{"name": "fixture", "key": "token"}}}}
	full, _, _, err := ruleSpecs(t, file, config)
	if full != nil {
		t.Fatalf("want a refusal, got the full spec %s", specJSON(full))
	}
	shape := shapeOf(t, err, codeE2EInvalid)
	if want := e2eFileName + ":values.config"; shape.path != want {
		t.Errorf("path = %q, want %q", shape.path, want)
	}
	if want := "the full spec breaks the requires knob of config.token: config.endpoint must be set"; !strings.Contains(shape.msg, want) {
		t.Errorf("message %q does not hold %q", shape.msg, want)
	}
}

// The test replaces the text of each substitution before it decodes a spec. The final check reads
// the spec after the substitutions, so a substitution that turns a value into one with a rule is
// checked against that rule.
func TestFinalCheckReadsTheSpecAfterTheSubstitutions(t *testing.T) {
	t.Parallel()
	mode := enumField("mode", "Mode", "fast", "slow")
	mode.Optional = false
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{{Value: "SLOW", Requires: []model.IaCRequires{needs("endpoint")}}}}
	full, _, _, err := ruleSpecs(t, &e2eFile{Substitutions: map[string]string{"fast": "slow"}}, mode, textField("endpoint"))
	if full != nil {
		t.Fatalf("want a refusal, got the full spec %s", specJSON(full))
	}
	shape := shapeOf(t, err, codeE2EInvalid)
	if want := "breaks the valueRequires knob of mode for the value SLOW: endpoint must be set"; !strings.Contains(shape.msg, want) {
		t.Errorf("message %q does not hold %q", shape.msg, want)
	}
}

// A knob value is a CR value: an object holds the fields that the CRD requires, and a list holds the
// number of items that the CRD allows. equalsAny takes the first value that does; equals fails.
func TestKnobValueKeepsTheLimitsOfTheCR(t *testing.T) {
	t.Parallel()
	endpointObject := func() *crType {
		endpoint := textField("endpoint")
		endpoint.Optional = false
		return &crType{schema: "Target", Fields: []*crField{endpoint, textField("note")}}
	}
	target := func() *crField { return objectField("target", model.Object, endpointObject()) }
	targets := func() *crField {
		f := objectField("targets", model.List, endpointObject())
		one := int64(1)
		f.typ.MinItems = &one
		return f
	}
	mode := func(r model.IaCRequires) *crField {
		return withKnobs(textField("mode"), model.IaCHints{Requires: []model.IaCRequires{r}})
	}
	valid := map[string]any{"endpoint": "valid"}
	tests := []struct {
		name   string
		fields []*crField
		want   string // a part of the full spec, or of the refusal
		refuse bool
	}{
		{"an object without a required field", []*crField{mode(needsAny("target", map[string]any{}, valid)), target()}, `"target":{"endpoint":"valid"}`, false},
		{"a list below its minimum", []*crField{mode(needsAny("targets", []any{}, []any{valid})), targets()}, `"targets":[{"endpoint":"valid"}]`, false},
		{"only an object without a required field", []*crField{mode(needsValue("target", map[string]any{})), target()}, "misses the required field endpoint", true},
		{"only a list below its minimum", []*crField{mode(needsValue("targets", []any{})), targets()}, "has fewer than 1 items", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			full, _, _, err := ruleSpecs(t, &e2eFile{}, tt.fields...)
			if tt.refuse {
				if full != nil {
					t.Fatalf("want a refusal, got the full spec %s", specJSON(full))
				}
				if shape := shapeOf(t, err, codeE2EInvalid); !strings.Contains(shape.msg, tt.want) {
					t.Errorf("message %q does not hold %q", shape.msg, tt.want)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := specJSON(full); !strings.Contains(got, tt.want) {
				t.Errorf("full spec %s does not hold %s", got, tt.want)
			}
		})
	}
}
