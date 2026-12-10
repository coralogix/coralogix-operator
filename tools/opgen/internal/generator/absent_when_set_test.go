package generator

import (
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// An absentWhenSet line states that the service fills a field when a sibling holds a value. The
// manifest names the siblings by their API paths, and a renderer then reads the field as missing.
// The format needs version 2 for it.
func TestAbsentWhenSetLineReachesTheManifest(t *testing.T) {
	t.Parallel()
	root, input := skipRoot(t, nil, nil)
	writeThingOverrides(t, root, "types:\n  ThingItem:\n    fields:\n      weight: {absentWhenSet: [name]}\n")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	m := readManifest(t, root, "Thing")
	got := entryOf(t, m, "items[].weight")
	if !slices.Equal(got.AbsentWhenSet, []string{"items[].name"}) || got.Target != "items[].weight" {
		t.Errorf("want one sibling on the entry, got %+v", got)
	}
	if m.FormatVersion != 2 {
		t.Errorf("a manifest with the fact has format version 2, got %d", m.FormatVersion)
	}
	if got := entryOf(t, m, "items[].name"); got.AbsentWhenSet != nil {
		t.Errorf("the sibling has no fact: %+v", got)
	}
}

// A line changes only the manifest: the CR and the sample are the ones of the kind without it.
func TestAbsentWhenSetLineChangesOnlyTheManifest(t *testing.T) {
	t.Parallel()
	plain, input := skipRoot(t, nil, nil)
	writeThingOverrides(t, plain, "")
	if err := generateFromInput(input, plain, plain); err != nil {
		t.Fatal(err)
	}
	with, input := skipRoot(t, nil, nil)
	writeThingOverrides(t, with, "types:\n  ThingItem:\n    fields:\n      weight: {absentWhenSet: [name]}\n")
	if err := generateFromInput(input, with, with); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"api/coralogix/v1alpha1/thing_types.go", "api/coralogix/v1alpha1/thing_convert.go"} {
		if readGenerated(t, plain, path) != readGenerated(t, with, path) {
			t.Errorf("%s changed with the line", path)
		}
	}
}

// A sibling that the CR does not show, or a field that the CR does not show, is refused: a
// renderer could not read the rule.
func TestAbsentWhenSetRefusesWhatTheCRDoesNotShow(t *testing.T) {
	t.Parallel()
	editAPI, editSDK := filterContract(t)
	for name, c := range map[string]struct{ line, want string }{
		"a sibling that is not a field":    {"weight: {absentWhenSet: [nope]}", "is not a field of the same object that the CR shows"},
		"a sibling that the CR leaves out": {"weight: {absentWhenSet: [managed]}", "is not a field of the same object that the CR shows"},
		"a field that the CR leaves out":   {"managed: {absentWhenSet: [name]}", "absentWhenSet"},
	} {
		root, input := skipRoot(t, editAPI, editSDK)
		writeThingOverrides(t, root, "types:\n  ThingItem:\n    fields:\n      "+c.line+"\n")
		err := generateFromInput(input, root, root)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want %q, got %v", name, c.want, err)
		}
	}
}

func TestAbsentWhenSetLineRules(t *testing.T) {
	t.Parallel()
	const head = "resource: ThingPolicies\nvalidators: {inferred: true}\ntypes:\n  ThingPolicy:\n    fields:\n      level: "
	for name, c := range map[string]struct {
		mode, line, want string
	}{
		"released kind":       {"mode: existing\n", "{absentWhenSet: [tags]}", ""},
		"new kind":            {"mode: new\n", "{absentWhenSet: [tags]}", "a new kind follows the contract"},
		"another key":         {"mode: existing\n", "{absentWhenSet: [tags], required: true}", "the line cannot set another key"},
		"the field itself":    {"mode: existing\n", "{absentWhenSet: [level]}", "cannot name itself"},
		"a path":              {"mode: existing\n", "{absentWhenSet: [rules.pattern]}", "API property of a sibling"},
		"an empty name":       {"mode: existing\n", "{absentWhenSet: ['']}", "API property of a sibling"},
		"a name listed twice": {"mode: existing\n", "{absentWhenSet: [tags, tags]}", "listed twice"},
	} {
		_, err := overrides.Parse([]byte(c.mode + head + c.line + "\n"))
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: want %q, got %v", name, c.want, err)
		}
	}
}
