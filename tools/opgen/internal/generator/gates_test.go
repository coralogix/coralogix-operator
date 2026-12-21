package generator

import (
	"encoding/json"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// gatedSpec is coverageSpec with an optional schedule object that holds an enum.
func gatedSpec() *kindData {
	d := coverageSpec()
	schedule := &crType{schema: "Schedule", Fields: []*crField{enumField("unit", "Unit", "u1", "u2", "u3", "u4")}}
	d.Spec.Fields = append(d.Spec.Fields, objectField("schedule", model.Object, schedule))
	return d
}

// gatedSpecs makes the specs of a kind and returns each as JSON objects: the full spec first, then
// the minimal spec, then every sweep copy.
func gatedSpecs(t *testing.T, d *kindData, file *e2eFile) ([]map[string]any, *sampleValues) {
	t.Helper()
	v := &sampleValues{file: file, used: map[string]bool{}}
	full, minimal, steps, err := v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	specs := []*omap{full, minimal}
	for _, step := range steps {
		for _, c := range step {
			specs = append(specs, c.spec)
		}
	}
	var out []map[string]any
	for _, spec := range specs {
		var m map[string]any
		if err := json.Unmarshal([]byte(spec.json()), &m); err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	return out, v
}

// A field that onlyWithChoices allows with one arm is in every spec that takes the arm and in no
// other, the full spec included. The sweep still sends each value below it.
func TestOnlyWithChoicesSetsTheFieldOnlyWithTheArm(t *testing.T) {
	t.Parallel()
	specs, v := gatedSpecs(t, gatedSpec(), &e2eFile{OnlyWithChoices: map[string][]string{"schedule": {"spans"}}})
	if specs[0]["schedule"] != nil {
		t.Errorf("the full spec takes the arm logs, so it must leave schedule out: %v", specs[0])
	}
	sent := 0
	for _, spec := range specs {
		if spec["schedule"] == nil {
			continue
		}
		sent++
		query, _ := spec["query"].(map[string]any)
		if query["spans"] == nil {
			t.Errorf("a spec sends schedule without the arm spans: %v", spec)
		}
	}
	if sent == 0 {
		t.Error("no spec sends schedule")
	}
	for _, unit := range []string{"U1", "U2", "U3", "U4"} {
		if !v.cov.covered[coverageKey{"enum", "Unit", unit}] {
			t.Errorf("the value %s of schedule.unit was not sent", unit)
		}
	}
}

// The arm can sit in the items of a list. The decision reads the finished spec, so a list item that
// the sweep tried and dropped never enables the field.
func TestOnlyWithChoicesReadsTheArmsOfTheItemsThatTheSpecKeeps(t *testing.T) {
	t.Parallel()
	specs, v := gatedSpecs(t, gatedSpec(), &e2eFile{OnlyWithChoices: map[string][]string{"schedule": {"b"}}})
	for _, spec := range specs {
		if spec["schedule"] == nil {
			continue
		}
		takes := false
		rules, _ := spec["rules"].([]any)
		for _, item := range rules {
			if rule, ok := item.(map[string]any); ok && rule["b"] != nil {
				takes = true
			}
		}
		if !takes {
			t.Errorf("a spec sends schedule without a rule of the arm b: %v", spec)
		}
	}
	for _, unit := range []string{"U1", "U2", "U3", "U4"} {
		if !v.cov.covered[coverageKey{"enum", "Unit", unit}] {
			t.Errorf("the value %s of schedule.unit was not sent", unit)
		}
	}
}

// The final check refuses a spec that sets the field without a listed arm.
func TestOnlyWithChoicesCheckRefusesASpecWithoutTheArm(t *testing.T) {
	t.Parallel()
	v := &sampleValues{file: &e2eFile{OnlyWithChoices: map[string][]string{"schedule": {"spans"}}}, used: map[string]bool{}}
	if _, _, _, err := v.specs(gatedSpec()); err != nil {
		t.Fatal(err)
	}
	spec := (&omap{}).set("query", (&omap{}).set("logs", &omap{})).set("schedule", (&omap{}).set("unit", "u1"))
	_ = shapeOf(t, checkGates(v.cov.gates, "the spec", spec), codeE2EInvalid)
	spec.set("query", (&omap{}).set("spans", &omap{}))
	if err := checkGates(v.cov.gates, "the spec", spec); err != nil {
		t.Errorf("a spec with the arm spans may send schedule: %v", err)
	}
}

func TestOnlyWithChoicesRefusesAnInvalidLine(t *testing.T) {
	t.Parallel()
	required := gatedSpec()
	required.Spec.Fields[len(required.Spec.Fields)-1].Optional = false
	cases := map[string]struct {
		d    *kindData
		file *e2eFile
	}{
		"unknown field":    {gatedSpec(), &e2eFile{OnlyWithChoices: map[string][]string{"nope": {"spans"}}}},
		"required field":   {required, &e2eFile{OnlyWithChoices: map[string][]string{"schedule": {"spans"}}}},
		"no arm":           {gatedSpec(), &e2eFile{OnlyWithChoices: map[string][]string{"schedule": {}}}},
		"unknown arm":      {gatedSpec(), &e2eFile{OnlyWithChoices: map[string][]string{"schedule": {"traces"}}}},
		"arm listed twice": {gatedSpec(), &e2eFile{OnlyWithChoices: map[string][]string{"schedule": {"spans", "spans"}}}},
		"two oneOfs":       {gatedSpec(), &e2eFile{OnlyWithChoices: map[string][]string{"schedule": {"spans", "b"}}}},
		"a values line":    {gatedSpec(), &e2eFile{OnlyWithChoices: map[string][]string{"schedule": {"spans"}}, Values: map[string]any{"schedule.unit": "u2"}}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := specsOf(t, tc.d, tc.file)
			_ = shapeOf(t, err, codeE2EInvalid)
		})
	}
}
