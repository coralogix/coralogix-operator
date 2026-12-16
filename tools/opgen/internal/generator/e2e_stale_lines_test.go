package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// A range whose first end has a contract example and whose second end has none must not be reversed:
// the API rejects a range that ends before it starts. The made-up end is the hour after the example.
func TestMadeUpDateTimeFollowsAnEarlierExample(t *testing.T) {
	t.Parallel()
	typ := &model.Type{Kind: model.String, Format: "date-time"}
	from := knobField(t, "fromTime", typ, "['2030-05-05T10:30:00.500Z']")
	to := &crField{API: "toTime", JSON: "toTime", GoName: "ToTime", Optional: true, typ: typ}
	full, _, err := knobSpecs(t, &e2eFile{}, from, to)
	if err != nil {
		t.Fatal(err)
	}
	if got := full.get("toTime"); got != "2030-05-05T11:30:00Z" {
		t.Errorf("toTime is %v, want the hour after the example of fromTime", got)
	}

	// With no example, the made-up ends keep their order, one hour apart.
	plain := &crField{API: "fromTime", JSON: "fromTime", GoName: "FromTime", Optional: true, typ: typ}
	full, _, err = knobSpecs(t, &e2eFile{}, plain, to)
	if err != nil {
		t.Fatal(err)
	}
	if full.get("fromTime") != "2024-01-01T00:00:00Z" || full.get("toTime") != "2024-01-01T01:00:00Z" {
		t.Errorf("made-up range is %v .. %v", full.get("fromTime"), full.get("toTime"))
	}
}

// A substitution key that no spec of a generated test holds changes nothing. It is a line that was
// written against a value that the contract no longer generates, so the run stops and names the line.
func TestUnusedSubstitutionStopsTheRun(t *testing.T) {
	t.Parallel()
	texts := []string{`{"name":"sample-name","other":"first"}`}
	if err := unusedSubstitutions(map[string]string{"sample-name": "@{run}", "first": "x-@{run}"}, texts); err != nil {
		t.Errorf("keys that the spec holds: %v", err)
	}
	// The test applies the keys in order, so a key may match text that an earlier key wrote.
	if err := unusedSubstitutions(map[string]string{"a-first": "b-second", "b-second": "c"}, []string{`{"v":"a-first"}`}); err != nil {
		t.Errorf("a chained key: %v", err)
	}
	err := unusedSubstitutions(map[string]string{"sample-name": "@{run}", "gone-text": "@{run}"}, texts)
	shape := shapeOf(t, err, codeE2EUnused)
	if shape.path != e2eFileName+":substitutions.gone-text" || !strings.Contains(shape.msg, "gone-text") || strings.Contains(shape.msg, `"sample-name"`) {
		t.Errorf("the error does not name only the stale line: %+v", shape)
	}
}

// The check runs in a real generation: a line whose text the generated specs no longer hold fails.
func TestGenerationRefusesAStaleSubstitution(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	writeThingE2E(t, root, "values:\n  destinations: [https://example.com]\nsubstitutions:\n  text-that-no-spec-holds: '@{run}'\n")
	err := generateFromInput(input, root, root)
	if err == nil || !strings.Contains(err.Error(), "E2E_VALUE_UNUSED") || !strings.Contains(err.Error(), "substitutions.text-that-no-spec-holds") {
		t.Fatalf("a stale substitution: %v", err)
	}
}
