package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// manifest.skip holds the manifest of a kind back. The generator writes no manifest for the kind,
// removes one that exists, and changes nothing else.
func TestManifestSkipHoldsTheManifestBack(t *testing.T) {
	t.Parallel()
	root, input := skipRoot(t, nil, nil)
	writeThingOverrides(t, root, "")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, manifestPath("Thing"))
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("a kind without the line has a manifest: %v", err)
	}
	typesBefore := readGenerated(t, root, "api/coralogix/v1alpha1/thing_types.go")
	convertBefore := readGenerated(t, root, "api/coralogix/v1alpha1/thing_convert.go")

	writeThingOverrides(t, root, "manifest:\n  skip: the manifest would state a shape wrongly\n")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the manifest of a held back kind is removed, stat: %v", err)
	}
	if readGenerated(t, root, "api/coralogix/v1alpha1/thing_types.go") != typesBefore ||
		readGenerated(t, root, "api/coralogix/v1alpha1/thing_convert.go") != convertBefore {
		t.Error("the line changed the CR types or the conversions")
	}

	// The reason is printed by the run, and the manifest comes back with the line removed.
	writeThingOverrides(t, root, "")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("the manifest comes back when the line goes: %v", err)
	}
}

func TestManifestSkipLineRules(t *testing.T) {
	t.Parallel()
	const head = "mode: existing\nresource: ThingPolicies\nvalidators: {inferred: true}\n"
	for name, c := range map[string]struct{ line, want string }{
		"a reason":       {"manifest: {skip: the manifest would state a shape wrongly}\n", ""},
		"no reason":      {"manifest: {skip: ''}\n", "state the reason"},
		"a blank reason": {"manifest: {skip: '  '}\n", "state the reason"},
		"no key":         {"manifest: {}\n", "state the reason"},
		"an unknown key": {"manifest: {skip: a reason, other: true}\n", "other"},
		"a new kind too": {"manifest: {skip: a reason}\n", ""},
	} {
		data := head + c.line
		if name == "a new kind too" {
			data = strings.Replace(data, "mode: existing", "mode: new", 1)
		}
		_, err := overrides.Parse([]byte(data))
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: want %q, got %v", name, c.want, err)
		}
	}
}

// manifest.computed turns the entry of a skipped field into one that the server owns. The CR, the
// requests, and the other generated files do not change.
func TestManifestComputedStatesAServerOwnedSkippedField(t *testing.T) {
	t.Parallel()
	root, input := skipRoot(t, nil, nil)
	const skipped = "types:\n  ThingItem:\n    fields:\n      weight: {skip: true}\n"
	writeThingOverrides(t, root, skipped)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, manifestPath("Thing"))
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(before), `"omit":"skipped"`) {
		t.Fatalf("the skipped field has no skipped entry:\n%s", before)
	}
	typesBefore := readGenerated(t, root, apiDir+"/thing_types.go")
	convertBefore := readGenerated(t, root, apiDir+"/thing_convert.go")

	writeThingOverrides(t, root, "manifest:\n  computed:\n    - {path: \"items[].weight\", reason: the server sets it}\n"+skipped)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(string(before), `{"path":"items[].weight","omit":"skipped"}`, `{"path":"items[].weight","omit":"computed"}`, 1); string(after) != want {
		t.Errorf("only the omit of the field changes:\n%s", after)
	}
	if readGenerated(t, root, apiDir+"/thing_types.go") != typesBefore || readGenerated(t, root, apiDir+"/thing_convert.go") != convertBefore {
		t.Error("the line changed the CR types or the conversions")
	}

	// A path that is no skipped field states nothing.
	for _, p := range []string{"items[].nope", "items[].name", "items"} {
		writeThingOverrides(t, root, "manifest:\n  computed:\n    - {path: \""+p+"\", reason: r}\n"+skipped)
		wantCode(t, generateFromInput(input, root, root), codeOverrideUnused)
	}
}

func TestManifestComputedLineRules(t *testing.T) {
	t.Parallel()
	const head = "mode: existing\nresource: ThingPolicies\nvalidators: {inferred: true}\n"
	for name, c := range map[string]struct{ line, want string }{
		"an entry":       {"manifest:\n  computed:\n    - {path: \"a[].b\", reason: r}\n", ""},
		"no reason":      {"manifest:\n  computed:\n    - {path: \"a[].b\"}\n", "say what the server"},
		"no path":        {"manifest:\n  computed:\n    - {reason: r}\n", "name the path"},
		"twice":          {"manifest:\n  computed:\n    - {path: \"a[].b\", reason: r}\n    - {path: \"a[].b\", reason: s}\n", "listed twice"},
		"with skip":      {"manifest:\n  skip: r\n  computed:\n    - {path: \"a[].b\", reason: r}\n", "held back"},
		"an unknown key": {"manifest:\n  computed:\n    - {path: \"a[].b\", reason: r, other: true}\n", "other"},
	} {
		_, err := overrides.Parse([]byte(head + c.line))
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: want %q, got %v", name, c.want, err)
		}
	}
	_, err := overrides.Parse([]byte(strings.Replace(head, "existing", "new", 1) + "manifest:\n  computed:\n    - {path: \"a[].b\", reason: r}\n"))
	if err == nil || !strings.Contains(err.Error(), "new kind") {
		t.Errorf("a new kind states it in the contract: %v", err)
	}
}
