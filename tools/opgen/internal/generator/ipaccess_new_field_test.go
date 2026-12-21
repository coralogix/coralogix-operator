package generator

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
	"go.yaml.in/yaml/v4"
)

// A new optional API field reaches every generated IPAccess surface without a new override.
func TestIPAccessNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "IPAccess", Resource: "CompanyIpAccessSettings"}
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
	after := render(withIPAccessProbeNote(t, input.OpenAPI))
	for name, content := range after {
		removed := slices.DeleteFunc(removedLines(string(before[name]), string(content)), func(line string) bool {
			// The mask lists every field, so a new field changes the one line of the constant.
			return strings.HasPrefix(line, "const IPAccessUpdateMask = ")
		})
		if len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines: %s", name, strings.Join(removed, "; "))
		}
	}
	for _, check := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/ipaccess_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/ipaccess_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"api/coralogix/v1alpha1/ipaccess_convert.go", "out.ProbeNote = in.ProbeNote"},
		{"api/coralogix/v1alpha1/ipaccess_convert.go", "const IPAccessUpdateMask = \"enableCoralogixCustomerSupportAccess,ipAccess,probeNote\""},
		{"config/samples/v1alpha1/generated/ipaccess.yaml", "probeNote:"},
		{"tests/e2e/ipaccess_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[check.file])), normalizeSpace(check.text)) {
			t.Errorf("%s has no %q", check.file, check.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/ipaccess_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("probeNote appears in %d requests; want Create and Update", n)
	}
	if string(after["scripts/upgrade-check-ipaccess.sh"]) != string(before["scripts/upgrade-check-ipaccess.sh"]) {
		t.Error("a new API field changed the released chart upgrade check")
	}
}

func withIPAccessProbeNote(t *testing.T, spec []byte) []byte {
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
	field := map[string]any{"type": "string", "maxLength": 20}
	create := object(doc, "paths", "/aaa/team-sec-ip-access/v1", "post", "requestBody", "content", "application/json", "schema", "properties")
	update := object(doc, "paths", "/aaa/team-sec-ip-access/v1", "patch", "requestBody", "content", "application/json", "schema", "properties")
	resource := object(doc, "components", "schemas", "CompanyIpAccessSettings", "properties")
	create["probeNote"] = field
	update["probeNote"] = field
	resource["probeNote"] = field
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
