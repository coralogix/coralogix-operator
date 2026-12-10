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
