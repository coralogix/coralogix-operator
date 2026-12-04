package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
	"go.yaml.in/yaml/v4"
)

// A new optional API field of the alert properties reaches every generated Alert surface without a
// new override line: the type, the conversions of Create and Update, the sample, and the e2e test.
// The alert properties are inlined in the CR and flattened in the requests, so this checks that no
// requestAs line is needed for a field of the object.
func TestAlertNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "Alert", Resource: "AlertDef", Version: "v1beta1"}
	dir := filepath.Join(input.ModuleRoot, entry.dir())
	file, err := readOverrides(filepath.Join(dir, "behavior-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	e2e, err := readE2E(filepath.Join(dir, e2eFileName))
	if err != nil {
		t.Fatal(err)
	}
	render := func(spec []byte) map[string][]byte {
		t.Helper()
		doc, err := (&documents{raw: spec}).forKind(entry, file)
		if err != nil {
			t.Fatal(err)
		}
		v, err := validate(doc, entry, input.SDKModule, input.Module, e2e, file)
		if err != nil {
			t.Fatal(err)
		}
		out, err := renderAll([]*validated{v}, input.SDKModule, input.Module)
		if err != nil {
			t.Fatal(err)
		}
		return out.files
	}
	before := render(input.OpenAPI)
	after := render(withAlertProbeNote(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines: %s", name, strings.Join(removed, "; "))
		}
	}
	for _, check := range []struct{ file, text string }{
		{"api/coralogix/v1beta1/alert_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1beta1/alert_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"api/coralogix/v1beta1/alert_convert.go", "ProbeNote = in.ProbeNote"},
		{"config/samples/v1beta1/generated/alert.yaml", "probeNote:"},
		{"tests/e2e/alert_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[check.file])), normalizeSpace(check.text)) {
			t.Errorf("%s has no %q", check.file, check.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1beta1/alert_convert.go"]), "ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("probeNote appears in %d request conversions; want Create and Update", n)
	}
	if string(after["scripts/upgrade-check-alert.sh"]) != string(before["scripts/upgrade-check-alert.sh"]) {
		t.Error("a new API field changed the released chart upgrade check")
	}
}

func withAlertProbeNote(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	object := func(value any, keys ...string) map[string]any {
		t.Helper()
		current := value.(map[string]any)
		for _, key := range keys {
			current = current[key].(map[string]any)
		}
		return current
	}
	// The alert properties are one component that the resource and both requests refer to.
	properties := object(doc, "components", "schemas", "AlertDefProperties", "properties")
	properties["probeNote"] = map[string]any{"type": "string", "maxLength": 20}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
