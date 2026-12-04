package generator

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// distinctSpec is a spec with a list of rules. Each rule holds a window, which makes the sweep add
// items, and an override with a priority that the API wants to differ between the rules.
func distinctSpec() *kindData {
	override := &crType{schema: "Override", Fields: []*crField{enumField("priority", "Priority", "p1", "p2", "p3")}}
	rule := &crType{schema: "Rule", Fields: []*crField{
		enumField("window", "Window", "w1", "w2", "w3", "w4", "w5", "w6"),
		objectField("override", model.Object, override),
	}}
	spec := &crType{Name: "ThingSpec", Fields: []*crField{listOf(objectField("rules", model.Object, rule))}}
	return &kindData{Kind: "Thing", Spec: spec}
}

// priorities lists, for each list of rules in the steps, the priorities of its items.
func priorities(t *testing.T, steps [][]sweepCopy) [][]string {
	t.Helper()
	var lists [][]string
	for _, step := range steps {
		for _, c := range step {
			var spec struct {
				Rules []struct {
					Override struct {
						Priority string `json:"priority"`
					} `json:"override"`
				} `json:"rules"`
			}
			data, err := json.Marshal(c.spec)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(data, &spec); err != nil {
				t.Fatal(err)
			}
			var list []string
			for _, rule := range spec.Rules {
				list = append(list, rule.Override.Priority)
			}
			lists = append(lists, list)
		}
	}
	return lists
}

func TestDistinctGivesEachItemAnotherValue(t *testing.T) {
	t.Parallel()
	steps, v, err := specsOf(t, distinctSpec(), &e2eFile{Distinct: []string{"rules.override.priority"}})
	if err != nil {
		t.Fatal(err)
	}
	if missing := v.cov.missing(); len(missing) != 0 {
		t.Fatalf("the sweep left %v", missing)
	}
	longest := 0
	for _, list := range priorities(t, steps) {
		seen := map[string]bool{}
		for _, priority := range list {
			if seen[priority] {
				t.Errorf("two rules of %v share the priority %s", list, priority)
			}
			seen[priority] = true
		}
		longest = max(longest, len(list))
	}
	// Every window is sent, with at most three rules in a copy: the sweep needs more than one copy.
	if longest < 2 {
		t.Errorf("the sweep never made a list of more than one rule: %v", priorities(t, steps))
	}
	if longest > 3 {
		t.Errorf("a list holds %d rules, and the priority has three values", longest)
	}
}

func TestWithoutDistinctItemsMayShareAValue(t *testing.T) {
	t.Parallel()
	steps, _, err := specsOf(t, distinctSpec(), &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	shared := false
	for _, list := range priorities(t, steps) {
		seen := map[string]bool{}
		for _, priority := range list {
			shared = shared || seen[priority]
			seen[priority] = true
		}
	}
	if !shared {
		t.Skip("the sweep happened to give every item another priority: the key has nothing to change here")
	}
}

func TestDistinctSkippedValueIsNotTaken(t *testing.T) {
	t.Parallel()
	file := &e2eFile{
		Distinct:   []string{"rules.override.priority"},
		SkipValues: map[string]e2eSkipValues{"Priority": {Values: []string{"P2"}, Reason: "the API rejects it"}},
	}
	steps, _, err := specsOf(t, distinctSpec(), file)
	if err != nil {
		t.Fatal(err)
	}
	for _, list := range priorities(t, steps) {
		if len(list) > 2 {
			t.Errorf("a list holds %d rules, and only two priorities are usable: %v", len(list), list)
		}
		if slicesContains(list, "p2") {
			t.Errorf("a skipped value is sent: %v", list)
		}
	}
}

func slicesContains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func TestDistinctListWithMoreMinimumItemsThanValuesIsRejected(t *testing.T) {
	t.Parallel()
	d := distinctSpec()
	minItems := int64(4)
	d.Spec.Fields[0].typ.MinItems = &minItems
	_, _, err := specsOf(t, d, &e2eFile{Distinct: []string{"rules.override.priority"}})
	shape := shapeOf(t, err, codeE2EDistinctTooFew)
	if !strings.Contains(shape.msg, "needs at least 4 items") {
		t.Errorf("message: %s", shape.msg)
	}
}

func TestDistinctPadsAListToItsMinimumWithOtherValues(t *testing.T) {
	t.Parallel()
	d := distinctSpec()
	minItems := int64(3)
	d.Spec.Fields[0].typ.MinItems = &minItems
	d.Spec.Fields[0].Optional = false
	v := &sampleValues{file: &e2eFile{Distinct: []string{"rules.override.priority"}}, used: map[string]bool{}}
	full, minimal, _, err := v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	for name, spec := range map[string]*omap{"full": full, "minimal": minimal} {
		var got struct {
			Rules []struct {
				Override struct {
					Priority string `json:"priority"`
				} `json:"override"`
			} `json:"rules"`
		}
		data, err := json.Marshal(spec)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Rules) != 3 {
			t.Fatalf("%s spec: want 3 rules, got %s", name, data)
		}
		if name == "minimal" {
			continue // the minimal spec leaves the optional override out: there is no priority to differ
		}
		for i, rule := range got.Rules {
			if want := []string{"p1", "p2", "p3"}[i]; rule.Override.Priority != want {
				t.Errorf("%s spec: rule %d has the priority %s, want %s", name, i, rule.Override.Priority, want)
			}
		}
	}
}

func TestDistinctPathThatNamesNothingIsUnused(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"rules.override.nope", "nope", "rules.window.priority"} {
		_, _, err := specsOf(t, distinctSpec(), &e2eFile{Distinct: []string{path}})
		wantShapeCode(t, err, codeE2EDistinctUnused)
	}
}

func TestDistinctPathAboveNoListIsUnused(t *testing.T) {
	t.Parallel()
	d := coverageSpec()
	_, _, err := specsOf(t, d, &e2eFile{Distinct: []string{"mode"}})
	wantShapeCode(t, err, codeE2EDistinctUnused)
}

func TestDistinctPathThatIsNotAnEnumIsInvalid(t *testing.T) {
	t.Parallel()
	_, _, err := specsOf(t, distinctSpec(), &e2eFile{Distinct: []string{"rules.override"}})
	wantShapeCode(t, err, codeE2EDistinctInvalid)
}

func TestDistinctPathOfTheListItselfIsUnused(t *testing.T) {
	t.Parallel()
	_, _, err := specsOf(t, distinctSpec(), &e2eFile{Distinct: []string{"rules"}})
	wantShapeCode(t, err, codeE2EDistinctUnused)
}

func TestDistinctConflictsWithAFixedValueAndWithWhen(t *testing.T) {
	t.Parallel()
	path := "rules.override.priority"
	_, _, err := specsOf(t, distinctSpec(), &e2eFile{Distinct: []string{path}, Values: map[string]any{path: "p1"}})
	wantShapeCode(t, err, codeE2EDistinctInvalid)
	file := &e2eFile{Distinct: []string{path}, When: []e2eWhen{{Match: map[string]any{"rules.window": []any{"w1", "w2", "w3", "w4", "w5", "w6"}}, Set: map[string]any{path: "p2"}}}}
	_, _, err = specsOf(t, distinctSpec(), file)
	wantShapeCode(t, err, codeE2EDistinctInvalid)
	file = &e2eFile{Distinct: []string{path}, When: []e2eWhen{{Match: map[string]any{path: []any{"p1", "p2", "p3"}}, Set: map[string]any{"rules.window": "w1"}}}}
	_, _, err = specsOf(t, distinctSpec(), file)
	wantShapeCode(t, err, codeE2EDistinctInvalid)
}

func TestDistinctPathListedTwiceIsInvalid(t *testing.T) {
	t.Parallel()
	path := "rules.override.priority"
	_, _, err := specsOf(t, distinctSpec(), &e2eFile{Distinct: []string{path, path}})
	wantShapeCode(t, err, codeE2EDistinctInvalid)
}

func TestDistinctRejectsAFixedOrSetAncestor(t *testing.T) {
	t.Parallel()
	path := "rules.override.priority"
	for _, fixed := range []string{"rules.override", "rules"} {
		file := &e2eFile{Distinct: []string{path}, Values: map[string]any{fixed: map[string]any{}}}
		_, _, err := specsOf(t, distinctSpec(), file)
		shape := shapeOf(t, err, codeE2EDistinctInvalid)
		if !strings.Contains(shape.msg, fixed) {
			t.Errorf("the message must name %s: %s", fixed, shape.msg)
		}
	}
	// A when entry that sets the object that holds the field puts the field in the items without the key.
	file := &e2eFile{Distinct: []string{path}, When: []e2eWhen{{
		Match: map[string]any{"rules.window": []any{"w1", "w2", "w3", "w4", "w5", "w6"}},
		Set:   map[string]any{"rules.override": map[string]any{"priority": "p1"}},
	}}}
	_, _, err := specsOf(t, distinctSpec(), file)
	wantShapeCode(t, err, codeE2EDistinctInvalid)
}

// distinctTokenSpec is distinctSpec with a token next to the priority. P2 needs the token "needed",
// and the list may need two items.
func distinctTokenSpec(least int64) *kindData {
	d := distinctSpec()
	override := d.Spec.Fields[0].object.Fields[1].object
	priority := override.Fields[0]
	priority.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "P2", Requires: []model.IaCRequires{{Field: "token", Equals: "needed", HasEquals: true}}},
	}}
	override.Fields = append(override.Fields, plainField("token"))
	if least > 0 {
		d.Spec.Fields[0].typ.MinItems = &least
	}
	return d
}

// A knob rule on a field that distinct keeps apart, or on an item that padding changes, never
// yields a spec that breaks the rule or repeats a value: generation either keeps both or fails.
func TestDistinctAndKnobRulesNeverWriteABadSpec(t *testing.T) {
	t.Parallel()
	for _, least := range []int64{0, 2} {
		d := distinctTokenSpec(least)
		v := &sampleValues{file: &e2eFile{Distinct: []string{"rules.override.priority"}}, used: map[string]bool{}}
		full, minimal, steps, err := v.specs(d)
		if err != nil {
			if !strings.Contains(err.Error(), "distinct") && !strings.Contains(err.Error(), "knob") {
				t.Errorf("minItems %d: generation failed for another reason: %v", least, err)
			}
			continue
		}
		for _, spec := range append([]*omap{full, minimal}, sweepSpecs(steps)...) {
			seen := map[string]bool{}
			for _, item := range spec.get("rules").([]any) {
				override, _ := item.(*omap).get("override").(*omap)
				if override == nil {
					continue
				}
				priority, _ := override.get("priority").(string)
				if seen[priority] {
					t.Errorf("minItems %d: the spec %s repeats the priority %s", least, specJSON(spec), priority)
				}
				seen[priority] = true
				if priority == "p2" && override.get("token") != "needed" {
					t.Errorf("minItems %d: the spec %s has p2 without the token that it needs", least, specJSON(spec))
				}
			}
		}
	}
}
