package generator

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

const (
	groupPath    = "rules.condition.specific"
	kindPath     = "rules.condition.kind"
	priorityPath = "rules.override.priority"
)

// groupSpec is a spec with a list of rules. A condition holds a window that is a oneOf of a specific
// value and a dynamic one, and a kind. An override holds a priority.
func groupSpec() *kindData {
	condition := &crType{schema: "Condition", Fields: []*crField{
		enumField("specific", "Specific", "s1", "s2", "s3", "s4", "s5", "s6"),
		enumField("dynamic", "Dynamic", "d1"),
		enumField("kind", "Kind", "k1", "k2", "k3", "k4"),
	}}
	condition.groups = []model.OneOfGroup{{Arms: []string{"specific", "dynamic"}}}
	override := &crType{schema: "Override", Fields: []*crField{enumField("priority", "Priority", "p1", "p2", "p3", "p4")}}
	rule := &crType{schema: "Rule", Fields: []*crField{
		objectField("condition", model.Object, condition),
		objectField("override", model.Object, override),
	}}
	spec := &crType{Name: "ThingSpec", Fields: []*crField{listOf(objectField("rules", model.Object, rule))}}
	return &kindData{Kind: "Thing", Spec: spec}
}

type groupedRule struct {
	Condition struct {
		Specific string `json:"specific"`
		Dynamic  string `json:"dynamic"`
		Kind     string `json:"kind"`
	} `json:"condition"`
	Override struct {
		Priority string `json:"priority"`
	} `json:"override"`
}

// copiesOf returns the rules of each copy of the steps.
func groupCopies(t *testing.T, steps [][]sweepCopy) [][]groupedRule {
	t.Helper()
	var copies [][]groupedRule
	for _, step := range steps {
		for _, c := range step {
			var spec struct {
				Rules []groupedRule `json:"rules"`
			}
			data, err := json.Marshal(c.spec)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(data, &spec); err != nil {
				t.Fatal(err)
			}
			copies = append(copies, spec.Rules)
		}
	}
	return copies
}

func groupOf(groups [][]string, value string) int {
	for i, group := range groups {
		if slices.Contains(group, value) {
			return i
		}
	}
	return -1
}

var (
	specificGroups = [][]string{{"s1", "s2"}, {"s3", "s4"}, {"s5", "s6", "arm:dynamic"}}
	kindGroups     = [][]string{{"k1"}, {"k2", "k3"}, {"k4"}}
)

func TestSameGroupKeepsOneGroupInACopy(t *testing.T) {
	t.Parallel()
	file := &e2eFile{SameGroup: map[string][][]string{groupPath: specificGroups, kindPath: kindGroups}}
	steps, v, err := specsOf(t, groupSpec(), file)
	if err != nil {
		t.Fatal(err)
	}
	if missing := v.cov.missing(); len(missing) != 0 {
		t.Fatalf("the sweep left %v", missing)
	}
	longest := 0
	for _, rules := range groupCopies(t, steps) {
		specific, kind := map[int]bool{}, map[int]bool{}
		for _, rule := range rules {
			if rule.Condition.Specific != "" {
				specific[groupOf(specificGroups, rule.Condition.Specific)] = true
			}
			if rule.Condition.Kind != "" {
				kind[groupOf(kindGroups, rule.Condition.Kind)] = true
			}
		}
		if len(specific) > 1 || len(kind) > 1 {
			t.Errorf("a copy mixes groups: %+v", rules)
		}
		longest = max(longest, len(rules))
	}
	if longest < 2 {
		t.Errorf("the sweep never made a list of more than one rule")
	}
}

func TestSameGroupSendsAnArmOnlyWithItsGroup(t *testing.T) {
	t.Parallel()
	file := &e2eFile{SameGroup: map[string][][]string{groupPath: specificGroups, kindPath: kindGroups}}
	steps, _, err := specsOf(t, groupSpec(), file)
	if err != nil {
		t.Fatal(err)
	}
	sent := false
	for _, rules := range groupCopies(t, steps) {
		for _, rule := range rules {
			if rule.Condition.Dynamic != "" {
				sent = true
			}
		}
		if !sent {
			continue
		}
		for _, rule := range rules {
			if rule.Condition.Dynamic != "" {
				for _, other := range rules {
					if other.Condition.Specific != "" && groupOf(specificGroups, other.Condition.Specific) != 2 {
						t.Errorf("the dynamic arm goes with group 3, but its copy has %+v", rules)
					}
				}
			}
		}
	}
	if !sent {
		t.Error("no copy sends the dynamic arm")
	}
}

func TestSameGroupWorksWithDistinctOnTheSameList(t *testing.T) {
	t.Parallel()
	file := &e2eFile{
		Distinct:  []string{priorityPath},
		SameGroup: map[string][][]string{groupPath: specificGroups, kindPath: kindGroups},
	}
	steps, v, err := specsOf(t, groupSpec(), file)
	if err != nil {
		t.Fatal(err)
	}
	if missing := v.cov.missing(); len(missing) != 0 {
		t.Fatalf("the sweep left %v", missing)
	}
	for _, rules := range groupCopies(t, steps) {
		if len(rules) > 4 {
			t.Errorf("a copy holds %d rules, and the priority has four values", len(rules))
		}
		seen := map[string]bool{}
		groups := map[int]bool{}
		for _, rule := range rules {
			if seen[rule.Override.Priority] {
				t.Errorf("two rules share the priority %s: %+v", rule.Override.Priority, rules)
			}
			seen[rule.Override.Priority] = true
			if rule.Condition.Specific != "" {
				groups[groupOf(specificGroups, rule.Condition.Specific)] = true
			}
		}
		if len(groups) > 1 {
			t.Errorf("a copy mixes groups: %+v", rules)
		}
	}
}

func TestSameGroupKeepsTheDefaultOfASingleItem(t *testing.T) {
	t.Parallel()
	// The full spec has one item. It keeps the value it had without the key.
	plain := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	want, _, _, err := plain.specs(groupSpec())
	if err != nil {
		t.Fatal(err)
	}
	grouped := &sampleValues{file: &e2eFile{SameGroup: map[string][][]string{groupPath: specificGroups, kindPath: kindGroups}}, used: map[string]bool{}}
	got, _, _, err := grouped.specs(groupSpec())
	if err != nil {
		t.Fatal(err)
	}
	if want.json() != got.json() {
		t.Errorf("the key changed the full spec:\n%s\n%s", want.json(), got.json())
	}
}

func sameGroupErr(t *testing.T, groups map[string][][]string, code string) *shapeError {
	t.Helper()
	_, _, err := specsOf(t, groupSpec(), &e2eFile{SameGroup: groups})
	return shapeOf(t, err, code)
}

func TestSameGroupRejectsWhatItCannotHandle(t *testing.T) {
	t.Parallel()
	full := [][]string{{"s1", "s2", "s3"}, {"s4", "s5", "s6"}}
	_ = sameGroupErr(t, map[string][][]string{"rules.condition.nope": full}, codeE2ESameGroupUnused)
	_ = sameGroupErr(t, map[string][][]string{"rules": full}, codeE2ESameGroupUnused)
	_ = sameGroupErr(t, map[string][][]string{"rules.condition": full}, codeE2ESameGroupInvalid)
	_ = sameGroupErr(t, map[string][][]string{groupPath: nil}, codeE2ESameGroupInvalid)
	_ = sameGroupErr(t, map[string][][]string{groupPath: {{"s1", "s2", "s3", "s4", "s5", "s6"}, {}}}, codeE2ESameGroupInvalid)
	if shape := sameGroupErr(t, map[string][][]string{groupPath: {{"s1", "s2", "s3", "s4", "s5", "s6", "nope"}}}, codeE2ESameGroupInvalid); !strings.Contains(shape.msg, "nope") {
		t.Errorf("the message must name the value: %s", shape.msg)
	}
	if shape := sameGroupErr(t, map[string][][]string{groupPath: {{"s1", "s2", "s3"}, {"s3", "s4", "s5", "s6"}}}, codeE2ESameGroupInvalid); !strings.Contains(shape.msg, "s3") {
		t.Errorf("the message must name the value in two groups: %s", shape.msg)
	}
}

func TestSameGroupRejectsAnAcceptedValueInNoGroup(t *testing.T) {
	t.Parallel()
	shape := sameGroupErr(t, map[string][][]string{groupPath: {{"s1", "s2"}, {"s3", "s4"}}}, codeE2ESameGroupMissing)
	if !strings.Contains(shape.msg, "s5, s6") {
		t.Errorf("the message must name the values: %s", shape.msg)
	}
}

func TestSameGroupSkippedValueNeedsNoGroup(t *testing.T) {
	t.Parallel()
	file := &e2eFile{
		SameGroup:  map[string][][]string{groupPath: {{"s1", "s2"}, {"s3", "s4"}, {"s5"}}},
		SkipValues: map[string]e2eSkipValues{"Specific": {Values: []string{"S6"}, Reason: "the API rejects it"}},
	}
	if _, _, err := specsOf(t, groupSpec(), file); err != nil {
		t.Fatal(err)
	}
}

func TestSameGroupArmMustBeAnotherArmNextToTheField(t *testing.T) {
	t.Parallel()
	rest := [][]string{{"s1", "s2", "s3"}, {"s4", "s5", "s6"}}
	with := func(member string) map[string][][]string {
		groups := [][]string{append(slices.Clone(rest[0]), member), rest[1]}
		return map[string][][]string{groupPath: groups}
	}
	_ = sameGroupErr(t, with("arm:specific"), codeE2ESameGroupInvalid) // the field itself
	_ = sameGroupErr(t, with("arm:kind"), codeE2ESameGroupInvalid)     // a field that is no arm
	_ = sameGroupErr(t, with("arm:nope"), codeE2ESameGroupInvalid)
	// An arm belongs to one group.
	both := map[string][][]string{groupPath: {append(slices.Clone(rest[0]), "arm:dynamic"), append(slices.Clone(rest[1]), "arm:dynamic")}}
	_ = sameGroupErr(t, both, codeE2ESameGroupInvalid)
}

func TestSameGroupRejectsAFixedOrSetPath(t *testing.T) {
	t.Parallel()
	groups := map[string][][]string{groupPath: {{"s1", "s2", "s3", "s4", "s5", "s6"}}}
	for _, fixed := range []string{groupPath, "rules.condition", "rules"} {
		file := &e2eFile{SameGroup: groups, Values: map[string]any{fixed: map[string]any{}}}
		_, _, err := specsOf(t, groupSpec(), file)
		wantShapeCode(t, err, codeE2ESameGroupInvalid)
	}
}

func TestWithoutSameGroupACopyMixesGroups(t *testing.T) {
	t.Parallel()
	steps, _, err := specsOf(t, groupSpec(), &e2eFile{})
	if err != nil {
		t.Fatal(err)
	}
	for _, rules := range groupCopies(t, steps) {
		groups := map[int]bool{}
		for _, rule := range rules {
			if rule.Condition.Specific != "" {
				groups[groupOf(specificGroups, rule.Condition.Specific)] = true
			}
		}
		if len(groups) > 1 {
			return
		}
	}
	t.Error("no copy mixes the groups without the key: the other tests prove nothing")
}

// A knob rule on a sameGroup field never makes a copy mix the groups: the search tries only values of
// the group that the list took, and generation fails rather than writes a mixed list.
func TestSameGroupHoldsUnderAKnobRule(t *testing.T) {
	t.Parallel()
	d := groupSpec()
	condition := d.Spec.Fields[0].object.Fields[0].object
	specific := condition.Fields[0]
	specific.iac = &model.IaCHints{ValueRequires: []model.IaCValueRequires{
		{Value: "S1", Requires: []model.IaCRequires{{Field: "kind", Equals: "K2", HasEquals: true}}},
	}}
	file := &e2eFile{SameGroup: map[string][][]string{groupPath: specificGroups, kindPath: kindGroups}}
	v := &sampleValues{file: file, used: map[string]bool{}}
	_, _, steps, err := v.specs(d)
	if err != nil {
		if !strings.Contains(err.Error(), "group") && !strings.Contains(err.Error(), "knob") {
			t.Fatalf("generation failed for another reason: %v", err)
		}
		return
	}
	for _, rules := range groupCopies(t, steps) {
		kind := map[int]bool{}
		for _, rule := range rules {
			if rule.Condition.Kind != "" {
				kind[groupOf(kindGroups, rule.Condition.Kind)] = true
			}
		}
		if len(kind) > 1 {
			t.Errorf("a copy mixes the kind groups: %+v", rules)
		}
	}
}
