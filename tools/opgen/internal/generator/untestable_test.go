package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

const slowReason = "needs a slow backend"

// modeField is a required enum mode with the values fast, slow, and queue. SLOW is untestable, and
// QUEUE needs the sibling topic.
func modeField() *crField {
	mode := enumField("mode", "Mode", "fast", "slow", "queue")
	mode.Optional = false
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "SLOW", Untestable: slowReason},
		{Value: "QUEUE", Requires: []model.IaCRequires{needsValue("topic", "jobs")}},
	}}
	return mode
}

// untestableSpecs builds the specs of a kind with the fields, and returns every spec as JSON with
// the untestable report.
func untestableSpecs(t *testing.T, file *e2eFile, fields ...*crField) (specs []string, report []string, err error) {
	t.Helper()
	file.Update = &e2eUpdate{Skip: "the test checks the specs only"}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: fields}}
	full, minimal, e2e, err := buildValues(d, nil, file)
	if err != nil {
		return nil, nil, err
	}
	specs = append([]string{specJSON(full), specJSON(minimal)}, copiesJSON(e2e.Steps)...)
	return specs, e2e.Untestable, nil
}

func TestUntestableKnob(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		file   *e2eFile
		fields func() []*crField
		// sent is the value of mode that some spec must send; never the value that no spec may send.
		sent, never []string
		report      []string
	}{
		{
			name:   "the value is not asked for and never sent",
			fields: func() []*crField { return []*crField{textField("topic"), modeField()} },
			sent:   []string{`"mode":"fast"`, `"mode":"queue"`}, never: []string{`"slow"`},
			report: []string{"the value SLOW of mode (component Mode): " + slowReason},
		},
		{
			name: "a contract example cannot bring it back",
			fields: func() []*crField {
				mode := modeField()
				mode.iac.Examples = []any{"SLOW"}
				return []*crField{textField("topic"), mode}
			},
			sent: []string{`"mode":"fast"`}, never: []string{`"slow"`},
			report: []string{"the value SLOW of mode (component Mode): " + slowReason},
		},
		{
			name: "an e2e.yaml when entry wins: the value is sent",
			file: &e2eFile{When: []e2eWhen{
				{Match: map[string]any{"mode": "slow"}, Set: map[string]any{"topic": "slow-topic"}},
				{Match: map[string]any{"mode": "fast"}},
				{Match: map[string]any{"mode": "queue"}, Set: map[string]any{"topic": "jobs"}},
			}},
			fields: func() []*crField { return []*crField{textField("topic"), modeField()} },
			sent:   []string{`{"topic":"slow-topic","mode":"slow"}`},
		},
		{
			name: "an e2e.yaml values line wins: the value is sent",
			file: &e2eFile{Values: map[string]any{"mode": "slow"},
				SkipValues: map[string]e2eSkipValues{"Mode": {Values: []string{"FAST", "QUEUE"}, Reason: "a test reason"}}},
			fields: func() []*crField { return []*crField{textField("topic"), modeField()} },
			sent:   []string{`"mode":"slow"`},
		},
		{
			name: "the value is sent by another field of the same enum",
			fields: func() []*crField {
				other := enumField("backup", "Mode", "fast", "slow", "queue")
				return []*crField{textField("topic"), modeField(), other}
			},
			sent: []string{`"backup":"slow"`}, never: []string{`"mode":"slow"`},
		},
		{
			name: "a skipValues line wins: the report leaves the value out",
			file: &e2eFile{SkipValues: map[string]e2eSkipValues{"Mode": {Values: []string{"SLOW"}, Reason: "a test reason"}}},
			fields: func() []*crField {
				return []*crField{textField("topic"), modeField()}
			},
			sent: []string{`"mode":"fast"`}, never: []string{`"slow"`},
		},
		{
			// A value with no entry, or with a requires entry, needs nothing from the knob: the sweep sends it.
			name:   "a value without an untestable entry is unchanged",
			fields: func() []*crField { return []*crField{textField("topic"), modeField()} },
			sent:   []string{`"mode":"fast"`, `{"topic":"jobs","mode":"queue"}`},
			report: []string{"the value SLOW of mode (component Mode): " + slowReason},
		},
		{
			name: "a list of enums never holds the value",
			fields: func() []*crField {
				modes := enumListField("modes", "Mode", "fast", "slow", "queue")
				modes.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{{Value: "SLOW", Untestable: slowReason}}}
				return []*crField{modes}
			},
			sent: []string{`"fast"`, `"queue"`}, never: []string{`"slow"`},
			report: []string{"the value SLOW of modes (component Mode): " + slowReason},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			file := test.file
			if file == nil {
				file = &e2eFile{}
			}
			specs, report, err := untestableSpecs(t, file, test.fields()...)
			if err != nil {
				t.Fatal(err)
			}
			all := strings.Join(specs, " ")
			for _, want := range test.sent {
				if !strings.Contains(all, want) {
					t.Errorf("no spec holds %s: %s", want, all)
				}
			}
			for _, never := range test.never {
				if strings.Contains(all, never) {
					t.Errorf("a spec holds %s: %s", never, all)
				}
			}
			if strings.Join(report, "\n") != strings.Join(test.report, "\n") {
				t.Errorf("report = %q, want %q", report, test.report)
			}
		})
	}
}

// A when entry makes the value testable in every spec: the full spec takes it as the first value.
func TestUntestableKnobWithAWhenEntryIsTheDefault(t *testing.T) {
	t.Parallel()
	mode := enumField("mode", "Mode", "slow", "fast")
	mode.Optional = false
	mode.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{{Value: "SLOW", Untestable: slowReason}}}
	file := &e2eFile{When: []e2eWhen{
		{Match: map[string]any{"mode": "slow"}, Set: map[string]any{"topic": "slow-topic"}},
		{Match: map[string]any{"mode": "fast"}},
	}}
	specs, report, err := untestableSpecs(t, file, textField("topic"), mode)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(specs[0], `"mode":"slow"`) {
		t.Errorf("full spec = %s, want the value slow", specs[0])
	}
	if len(report) != 0 {
		t.Errorf("report = %q, want none", report)
	}
}

// A field whose every value is untestable has no value that a spec can set. The run fails and names
// the fix, unless e2e.yaml sets the field.
func TestUntestableKnobOnEveryValue(t *testing.T) {
	t.Parallel()
	mode := func() *crField {
		f := enumField("mode", "Mode", "fast", "slow")
		f.Optional = false
		f.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{{Value: "FAST", Untestable: "needs a fast backend"}, {Value: "SLOW", Untestable: slowReason}}}
		return f
	}
	t.Run("refused", func(t *testing.T) {
		t.Parallel()
		_, _, err := untestableSpecs(t, &e2eFile{}, mode())
		shape := shapeOf(t, err, codeE2EInvalid)
		if shape.path != e2eFileName+":values.mode" {
			t.Errorf("path = %q", shape.path)
		}
		if want := "every value of mode is untestable"; !strings.Contains(shape.msg, want) {
			t.Errorf("message %q does not hold %q", shape.msg, want)
		}
	})
	t.Run("refused with a skipValues line for the rest", func(t *testing.T) {
		t.Parallel()
		f := mode()
		f.iac.ValueRequires = f.iac.ValueRequires[1:]
		file := &e2eFile{SkipValues: map[string]e2eSkipValues{"Mode": {Values: []string{"FAST"}, Reason: "a test reason"}}}
		_, _, err := untestableSpecs(t, file, f)
		_ = shapeOf(t, err, codeE2EInvalid)
	})
	t.Run("a values line sets the field", func(t *testing.T) {
		t.Parallel()
		specs, _, err := untestableSpecs(t, &e2eFile{Values: map[string]any{"mode": "fast"}}, mode())
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(specs[0], `"mode":"fast"`) {
			t.Errorf("full spec = %s", specs[0])
		}
	})
}

// The final check refuses a spec that sends an untestable value that e2e.yaml does not set.
func TestFinalCheckRefusesAnUntestableValue(t *testing.T) {
	t.Parallel()
	mode := modeField()
	root := &crType{Name: "ThingSpec", Fields: []*crField{textField("topic"), mode}}
	spec := (&omap{}).set("mode", "slow")
	gate := func(lines map[string]bool, file *e2eFile) *specGate {
		return &specGate{file: file, cov: &coverage{}, name: "the full spec", lines: lines, runTime: map[string]bool{}}
	}
	err := gate(map[string]bool{}, &e2eFile{}).object(root, spec, "")
	shape := shapeOf(t, err, codeE2EInvalid)
	for _, want := range []string{"the full spec sends the value slow at mode", slowReason} {
		if !strings.Contains(shape.msg, want) {
			t.Errorf("message %q does not hold %q", shape.msg, want)
		}
	}
	file := &e2eFile{Values: map[string]any{"mode": "slow"}}
	if err := gate(map[string]bool{"mode": true}, file).object(root, spec, ""); err != nil {
		t.Errorf("a line of e2e.yaml must win: %v", err)
	}
}
