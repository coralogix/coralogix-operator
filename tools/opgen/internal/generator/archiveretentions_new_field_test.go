package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
	"go.yaml.in/yaml/v4"
)

// A new optional field of a retention reaches the CRD type and the conversion without a new
// override: the serverOwned line names only the id.
func TestArchiveRetentionsNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "ArchiveRetentions", Resource: "GetRetentionsResponse"}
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
	after := render(withRetentionProbeNote(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines: %s", name, strings.Join(removed, "; "))
		}
	}
	types := normalizeSpace(string(after["api/coralogix/v1alpha1/archiveretentions_types.go"]))
	if !strings.Contains(types, normalizeSpace("ProbeNote *string `json:\"probeNote,omitempty\"`")) {
		t.Errorf("the CR type has no probeNote:\n%s", types)
	}
	if strings.Contains(types, `json:"id"`) {
		t.Error("the server owns the id, so the CR has no id")
	}
	if !strings.Contains(string(after["api/coralogix/v1alpha1/archiveretentions_convert.go"]), "out.ProbeNote = in.ProbeNote") {
		t.Error("the conversion does not send probeNote")
	}
}

func withRetentionProbeNote(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	properties := func(component string) map[string]any {
		t.Helper()
		schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
		return schemas[component].(map[string]any)["properties"].(map[string]any)
	}
	field := map[string]any{"type": "string", "maxLength": 20, "x-coralogix-presence": true}
	properties("archive.v1.Retention")["probeNote"] = field
	properties("RetentionUpdateElement")["probeNote"] = field
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
