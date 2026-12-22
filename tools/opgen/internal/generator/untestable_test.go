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

// allUntestable is an optional enum field whose every value is untestable.
func allUntestable(name string) *crField {
	f := enumField(name, "Level", "low", "high")
	f.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "LOW", Untestable: "needs a low backend"},
		{Value: "HIGH", Untestable: "needs a high backend"},
	}}
	return f
}

// An optional field with no testable value is in no spec, as with an omit line, and the report
// names its values.
func TestUntestableKnobOmitsAnOptionalField(t *testing.T) {
	t.Parallel()
	report := func(path string) []string {
		return []string{
			"the value LOW of " + path + " (component Level): needs a low backend",
			"the value HIGH of " + path + " (component Level): needs a high backend",
		}
	}
	nested := func() *crType {
		return &crType{Name: "Rule", schema: "Rule", Fields: []*crField{textField("topic"), allUntestable("level")}}
	}
	tests := []struct {
		name   string
		file   *e2eFile
		fields func() []*crField
		never  []string
		report []string
	}{
		{
			name:   "top level",
			fields: func() []*crField { return []*crField{textField("topic"), allUntestable("level")} },
			never:  []string{`"level"`}, report: report("level"),
		},
		{
			name: "a list of enums",
			fields: func() []*crField {
				levels := enumListField("levels", "Level", "low", "high")
				levels.iac = allUntestable("levels").iac
				return []*crField{textField("topic"), levels}
			},
			never: []string{`"levels"`}, report: report("levels"),
		},
		{
			name: "in a list item",
			fields: func() []*crField {
				return []*crField{textField("topic"), listOf(objectField("rules", model.Object, nested()))}
			},
			never: []string{`"level"`}, report: report("rules.level"),
		},
		{
			name: "the only field of a list item leaves an empty item",
			fields: func() []*crField {
				item := &crType{Name: "Rule", schema: "Rule", Fields: []*crField{allUntestable("level")}}
				return []*crField{textField("topic"), listOf(objectField("rules", model.Object, item))}
			},
			never: []string{`"level"`}, report: report("rules.level"),
		},
		{
			name: "a struct that two paths share",
			fields: func() []*crField {
				shared := nested()
				return []*crField{objectField("first", model.Object, shared), objectField("second", model.Object, shared)}
			},
			never: []string{`"level"`}, report: report("first.level"),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			file := test.file
			if file == nil {
				file = &e2eFile{}
			}
			specs, got, err := untestableSpecs(t, file, test.fields()...)
			if err != nil {
				t.Fatal(err)
			}
			all := strings.Join(specs, " ")
			for _, never := range test.never {
				if strings.Contains(all, never) {
					t.Errorf("a spec holds %s: %s", never, all)
				}
			}
			if strings.Join(got, "\n") != strings.Join(test.report, "\n") {
				t.Errorf("report = %q, want %q", got, test.report)
			}
		})
	}
}

// A values line for one path of a shared struct sets that path only: the other path is left out.
func TestUntestableKnobWithAValuesLineForOneSharedPath(t *testing.T) {
	t.Parallel()
	shared := &crType{Name: "Rule", schema: "Rule", Fields: []*crField{textField("topic"), allUntestable("level")}}
	file := &e2eFile{Values: map[string]any{"first.level": "low"}}
	specs, _, err := untestableSpecs(t, file, objectField("first", model.Object, shared), objectField("second", model.Object, shared))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(specs[0], `"level"`); got != 1 {
		t.Errorf("full spec = %s, want one level, got %d", specs[0], got)
	}
}

// A field that another field needs cannot be left out without a word.
func TestUntestableKnobOnAFieldThatAKnobNeeds(t *testing.T) {
	t.Parallel()
	topic := textField("topic")
	topic.iac = &model.IaCHints{Requires: []model.IaCRequires{{Field: "level"}}}
	_, _, err := untestableSpecs(t, &e2eFile{}, topic, allUntestable("level"))
	shape := shapeOf(t, err, codeE2EInvalid)
	if want := "requires knob of topic: level must be set"; !strings.Contains(shape.msg, want) {
		t.Errorf("message %q does not hold %q", shape.msg, want)
	}
}

// A value that skipValues holds back still reaches an offline copy. An untestable value never does.
func TestUntestableKnobWithSkipValuesKeepsTheOfflineCopy(t *testing.T) {
	t.Parallel()
	level := allUntestable("level")
	level.iac.ValueRequires = level.iac.ValueRequires[1:]
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{textField("topic"), level}}}
	file := &e2eFile{
		Update:     &e2eUpdate{Skip: "the test checks the specs only"},
		SkipValues: map[string]e2eSkipValues{"Level": {Values: []string{"LOW"}, Reason: "a test reason"}},
	}
	full, minimal, e2e, err := buildValues(d, nil, file)
	if err != nil {
		t.Fatal(err)
	}
	live := strings.Join(append([]string{specJSON(full), specJSON(minimal)}, copiesJSON(e2e.Steps)...), " ")
	if strings.Contains(live, `"level"`) {
		t.Errorf("a live spec holds level: %s", live)
	}
	var offline []string
	for _, spec := range e2e.CoverageSpecs {
		offline = append(offline, spec.JSON)
	}
	all := strings.Join(offline, " ")
	if !strings.Contains(all, `"level": "low"`) || strings.Contains(all, `"high"`) {
		t.Errorf("coverage specs = %s, want low and never high", all)
	}
	if len(e2e.OfflineMissing) != 0 {
		t.Errorf("offline missing = %q", e2e.OfflineMissing)
	}
}

// A required field, a oneOf arm, or a field that a when entry sets cannot be left out.
func TestUntestableKnobStillRefused(t *testing.T) {
	t.Parallel()
	required := func() []*crField {
		f := allUntestable("level")
		f.Optional = false
		return []*crField{f}
	}
	tests := map[string]struct {
		file   *e2eFile
		fields func() []*crField
	}{
		"required": {file: &e2eFile{}, fields: required},
		"set by a when entry": {
			file:   &e2eFile{When: []e2eWhen{{Match: map[string]any{"mode": "fast"}, Set: map[string]any{"level": "low"}}}},
			fields: func() []*crField { return []*crField{textField("topic"), modeField(), allUntestable("level")} },
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, _, err := untestableSpecs(t, test.file, test.fields()...)
			if shape := shapeOf(t, err, codeE2EInvalid); shape.path != e2eFileName+":values.level" {
				t.Errorf("path = %q", shape.path)
			}
		})
	}
}

// A conflictsWith side that is left out is not asked for by the coverage, and its peer is sent.
func TestUntestableKnobOmitsAConflictSide(t *testing.T) {
	t.Parallel()
	topic := textField("topic")
	topic.iac = &model.IaCHints{ConflictsWith: []string{"level"}}
	specs, _, err := untestableSpecs(t, &e2eFile{}, topic, allUntestable("level"))
	if err != nil {
		t.Fatal(err)
	}
	if all := strings.Join(specs, " "); strings.Contains(all, `"level"`) || !strings.Contains(all, `"topic"`) {
		t.Errorf("specs = %s, want topic and never level", all)
	}
}

// An arm whose only fields have no testable value would be {}, which the oldest Kubernetes version of
// the live tests does not see as set. The run fails and names the arm, unless e2e.yaml sets a field.
func TestUntestableKnobOnEveryFieldOfAnArm(t *testing.T) {
	t.Parallel()
	specs := func(t *testing.T, file *e2eFile, more ...*crField) ([]string, error) {
		t.Helper()
		option := &crType{Name: "Option", Fields: append([]*crField{allUntestable("level")}, more...)}
		plain := &crType{Name: "Plain", Fields: []*crField{textField("note")}}
		choice := &crType{Name: "Choice", Fields: []*crField{objectField("option", model.Object, option), objectField("plain", model.Object, plain)}}
		choice.groups = []model.OneOfGroup{{Arms: []string{"option", "plain"}}}
		out, _, err := untestableSpecs(t, file, objectField("choice", model.OneOf, choice))
		return out, err
	}
	t.Run("refused", func(t *testing.T) {
		t.Parallel()
		_, err := specs(t, &e2eFile{})
		shape := shapeOf(t, err, codeE2EInvalid)
		if shape.path != e2eFileName+":values.choice.option" || !strings.Contains(shape.msg, "level") {
			t.Errorf("error = %s: %s, want one that names choice.option and level", shape.path, shape.msg)
		}
	})
	t.Run("another field fills the arm", func(t *testing.T) {
		t.Parallel()
		out, err := specs(t, &e2eFile{}, textField("text"))
		if err != nil {
			t.Fatal(err)
		}
		if all := strings.Join(out, "\n"); strings.Contains(all, `"option":{}`) || strings.Contains(all, `"level"`) {
			t.Errorf("specs = %s, want no empty arm and no level", all)
		}
	})
	t.Run("a values line fills the arm", func(t *testing.T) {
		t.Parallel()
		out, err := specs(t, &e2eFile{Values: map[string]any{"choice.option.level": "low"}})
		if err != nil {
			t.Fatal(err)
		}
		if all := strings.Join(out, "\n"); strings.Contains(all, `"option":{}`) {
			t.Errorf("specs = %s, want no empty arm", all)
		}
	})
}

// Kubernetes fills in the default of a field that a spec leaves out, so the default must be testable,
// also when another value of the field is.
func TestUntestableKnobOnAFieldWithADefault(t *testing.T) {
	t.Parallel()
	withDefault := func() *crField {
		f := allUntestable("level")
		f.Markers = append(f.Markers, defaultMarker+markerString("low"))
		return f
	}
	t.Run("refused", func(t *testing.T) {
		t.Parallel()
		_, _, err := untestableSpecs(t, &e2eFile{}, textField("note"), withDefault())
		if err == nil || !strings.Contains(err.Error(), "the default low of level") {
			t.Fatalf("err = %v, want one that names the default", err)
		}
	})
	t.Run("refused when another value is testable", func(t *testing.T) {
		t.Parallel()
		level := withDefault()
		level.iac.ValueRequires = level.iac.ValueRequires[:1]
		if _, _, err := untestableSpecs(t, &e2eFile{}, textField("note"), level); err == nil || !strings.Contains(err.Error(), "the default low of level") {
			t.Fatalf("err = %v, want one that names the default", err)
		}
	})
	t.Run("a testable default passes", func(t *testing.T) {
		t.Parallel()
		level := withDefault()
		level.iac.ValueRequires = level.iac.ValueRequires[1:]
		if _, _, err := untestableSpecs(t, &e2eFile{}, textField("note"), level); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("refused inside an object", func(t *testing.T) {
		t.Parallel()
		settings := &crType{Name: "Settings", Fields: []*crField{textField("note"), withDefault()}}
		_, _, err := untestableSpecs(t, &e2eFile{}, objectField("settings", model.Object, settings))
		if err == nil || !strings.Contains(err.Error(), "values.settings.level") {
			t.Fatalf("err = %v, want one that names settings.level", err)
		}
	})
	t.Run("an empty list default sends no value", func(t *testing.T) {
		t.Parallel()
		levels := enumListField("levels", "Level", "low", "high")
		levels.iac = allUntestable("level").iac
		levels.Markers = append(levels.Markers, defaultMarker+"{}")
		if _, _, err := untestableSpecs(t, &e2eFile{}, textField("note"), levels); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("a values line wins", func(t *testing.T) {
		t.Parallel()
		if _, _, err := untestableSpecs(t, &e2eFile{Values: map[string]any{"level": "low"}}, textField("note"), withDefault()); err != nil {
			t.Fatal(err)
		}
	})
}
