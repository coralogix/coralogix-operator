package generator

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
	"github.com/coralogix/coralogix-management-sdk/iac/source"
	"go.yaml.in/yaml/v4"
)

// A field that a later contract adds to a released kind flows from the contract into the CRD
// type, the conversions, the sample, and the e2e test without a behavior-overrides line or
// handwritten code. The test adds an optional field to the pinned contract of ViewFolder and
// renders it with the committed behavior-overrides file: the rendering keeps every line of the
// rendering of the pinned contract, and adds the field.
func TestReleasedKindTakesANewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "ViewFolder", Resource: "ViewFolder"}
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
		doc, err := loadDocument(spec)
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
	after := render(withNewField(t, input.OpenAPI))

	for name, text := range after {
		if removed := removedLines(string(before[name]), string(text)); len(removed) != 0 {
			t.Errorf("%s: a new field changed lines that were there before:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/viewfolder_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/viewfolder_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"api/coralogix/v1alpha1/viewfolder_types.go", "+kubebuilder:default=`memo`"},
		{"api/coralogix/v1alpha1/viewfolder_convert.go", "out.ProbeNote = in.ProbeNote"},
		{"config/samples/v1alpha1/generated/viewfolder.yaml", "probeNote:"},
		{"tests/e2e/viewfolder_generated_test.go", `"probeNote":`},
	} {
		got := normalizeSpace(string(after[want.file]))
		if !strings.Contains(got, normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/viewfolder_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("want probeNote in the Create and the Replace request, got %d conversions", n)
	}
	// The manifest has the field, with the default that the CRD gives it, and no line of the
	// manifest before the new field changed.
	m, err := manifest.Read(after[manifestPath("ViewFolder")])
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(m.Fields, func(f manifest.Field) bool { return f.Path == "probeNote" })
	if i < 0 {
		t.Fatal("the manifest has no entry for probeNote")
	}
	if got := m.Fields[i]; got.Target != "probeNote" || string(got.Default) != `"memo"` {
		t.Errorf("probeNote in the manifest: %+v", got)
	}
}

// A new GlobalRouter field enters the current generated test. The chart 2.0 create spec stays
// fixed, because that chart cannot accept fields added after its release.
func TestGlobalRouterNewFieldKeepsReleasedUpgradeSpec(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "GlobalRouter", Resource: "GlobalRouter"}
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
		doc, err := loadDocument(spec)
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
	after := render(withNewGlobalRouterField(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/globalrouter_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/globalrouter_convert.go", "out.ProbeNote = in.ProbeNote"},
		{"config/samples/v1alpha1/generated/globalrouter.yaml", "probeNote:"},
		{"tests/e2e/globalrouter_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if string(after["scripts/upgrade-check-globalrouter.sh"]) != string(before["scripts/upgrade-check-globalrouter.sh"]) {
		t.Error("a new field changed the released chart upgrade check")
	}
}

func withNewGlobalRouterField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	router := schemas["GlobalRouter"].(map[string]any)
	properties := router["properties"].(map[string]any)
	properties["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A test note."}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// withNewField adds the optional field probeNote to the Create body, the Replace body, and the
// resource of ViewFolder.
func withNewField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	added := 0
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if title := v["title"]; title == "ViewFolder" || title == "CreateViewFolderRequest" {
				if props, ok := v["properties"].(map[string]any); ok {
					props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20, "default": "memo"}
					added++
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(doc)
	if added < 3 {
		t.Fatalf("want probeNote in the Create body, the Replace body, and the resource, added it %d times", added)
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// removedLines returns the lines of before that after does not have. Space is normalized, because
// gofmt aligns the lines next to a new field again, and so is a trailing comma, because a JSON
// value before a new one gets a comma.
func removedLines(before, after string) []string {
	key := func(line string) string { return strings.TrimSuffix(normalizeSpace(line), ",") }
	count := map[string]int{}
	for _, line := range strings.Split(before, "\n") {
		count[key(line)]++
	}
	for _, line := range strings.Split(after, "\n") {
		count[key(line)]--
	}
	var removed []string
	for line, n := range count {
		for range n {
			removed = append(removed, line)
		}
	}
	slices.Sort(removed)
	return removed
}

func normalizeSpace(s string) string { return strings.Join(strings.Fields(s), " ") }

// A new View field flows into the type, both requests, the sample, and the current generated
// test with no behavior-overrides line. The chart 0.5 create spec stays fixed.
func TestViewNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "View", Resource: "View"}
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
		doc, err := loadDocument(spec)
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
	after := render(withNewViewField(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/view_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/view_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"config/samples/v1alpha1/generated/view.yaml", "probeNote:"},
		{"tests/e2e/view_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/view_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("want probeNote in the Create and the Replace request, got %d conversions", n)
	}
	if string(after["scripts/upgrade-check-view.sh"]) != string(before["scripts/upgrade-check-view.sh"]) {
		t.Error("a new field changed the released chart upgrade check")
	}
}

// withNewViewField adds the optional field probeNote to every schema with the View properties:
// the Create body, the Replace body, and the resource. The bodies are inline in the contract.
func withNewViewField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	added := 0
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if props, ok := v["properties"].(map[string]any); ok {
				_, hasTime := props["timeSelection"]
				_, hasFilters := props["filters"]
				_, hasFolder := props["folderId"]
				if hasTime && hasFilters && hasFolder {
					props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20}
					added++
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(doc)
	if added < 3 {
		t.Fatalf("want probeNote in the Create body, the Replace body, and the resource, added it %d times", added)
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A field that a later contract adds to Events2Metric reaches the CRD type, both conversions, the
// sample, and the e2e test with no new behavior-overrides line. The released chart upgrade check
// stays as it is. The createAs, sendNullAsEmpty, and nested skip lines of the kind do not stop it.
func TestEvents2MetricNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "Events2Metric", Resource: "E2M"}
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
		doc, err := loadDocument(spec)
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
	after := render(withNewE2MField(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/events2metric_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/events2metric_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"config/samples/v1alpha1/generated/events2metric.yaml", "probeNote:"},
		{"tests/e2e/events2metric_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/events2metric_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("want probeNote in the Create and the Replace request, got %d conversions", n)
	}
	if string(after["scripts/upgrade-check-events2metric.sh"]) != string(before["scripts/upgrade-check-events2metric.sh"]) {
		t.Error("a new field changed the released chart upgrade check")
	}
}

// withNewE2MField adds the optional field probeNote to every schema with the E2M properties: the
// Create body, the Replace body, and the resource. The bodies are inline in the contract.
func withNewE2MField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	added := 0
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if props, ok := v["properties"].(map[string]any); ok {
				_, hasLabels := props["metricLabels"]
				_, hasFields := props["metricFields"]
				_, hasLogs := props["logsQuery"]
				if hasLabels && hasFields && hasLogs {
					props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20}
					added++
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(doc)
	if added < 3 {
		t.Fatalf("want probeNote in the Create body, the Replace body, and the resource, added it %d times", added)
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A field that a later contract adds to a TCO policy reaches the CRD type, the request, the sample,
// and the e2e test of each TCO policies kind with no new behavior-overrides line. The request holds
// the field in the policy wrapper. The released chart upgrade check stays as it is.
func TestTCOPoliciesNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	spec := withNewPolicyField(t, input.OpenAPI)
	for _, kind := range []string{"TCOLogsPolicies", "TCOTracesPolicies", "TCORumPolicies"} {
		t.Run(kind, func(t *testing.T) {
			entry := kindEntry{Kind: kind, Resource: "GetCompanyPoliciesResponse"}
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
				doc, err := loadDocument(spec)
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
			before, after := render(input.OpenAPI), render(spec)
			lower := strings.ToLower(kind)
			for name, content := range after {
				if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
					t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
				}
			}
			for _, want := range []struct{ file, text string }{
				{"api/coralogix/v1alpha1/" + lower + "_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
				{"api/coralogix/v1alpha1/" + lower + "_types.go", "+kubebuilder:validation:MaxLength=20"},
				{"api/coralogix/v1alpha1/" + lower + "_convert.go", ".ProbeNote = in.ProbeNote"},
				{"config/samples/v1alpha1/generated/" + lower + ".yaml", "probeNote:"},
				{"tests/e2e/" + lower + "_generated_test.go", `"probeNote":`},
			} {
				if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
					t.Errorf("%s has no %q", want.file, want.text)
				}
			}
			script := "scripts/upgrade-check-" + lower + ".sh"
			if string(after[script]) != string(before[script]) {
				t.Error("a new field changed the released chart upgrade check")
			}
		})
	}
}

// withNewPolicyField adds the optional field probeNote to the policy that a request writes and to
// the policy that Get returns.
func withNewPolicyField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	for _, name := range []string{"CreateGenericPolicyRequest", "Policy"} {
		props := schemas[name].(map[string]any)["properties"].(map[string]any)
		props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20}
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A field that a later contract adds to the SLO reaches the CRD type, the conversion, the sample,
// and the e2e test with no new behavior-overrides line. Create and Replace share the body, so one
// conversion sends it in both. The groups, ignored, optional, and enum lines of the kind do not stop
// it, and the released chart upgrade check stays as it is.
func TestSLONewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "SLO", Resource: "Slo"}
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
		// The same loader as generation: it gives an exclusive bound its inclusive form.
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
	after := render(withNewSLOField(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/slo_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/slo_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"config/samples/v1alpha1/generated/slo.yaml", "probeNote:"},
		{"tests/e2e/slo_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/slo_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 1 {
		t.Errorf("want probeNote in the shared request body, got %d conversions", n)
	}
	if string(after["scripts/upgrade-check-slo.sh"]) != string(before["scripts/upgrade-check-slo.sh"]) {
		t.Error("a new field changed the released chart upgrade check")
	}
}

// withNewSLOField adds the optional field probeNote to every schema with the SLO properties: the
// Create body, the Replace body, and the resource. The bodies are inline in the contract.
func withNewSLOField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	added := 0
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if props, ok := v["properties"].(map[string]any); ok {
				_, hasTimeFrame := props["sloTimeFrame"]
				_, hasTarget := props["targetThresholdPercentage"]
				_, hasRequest := props["requestBasedMetricSli"]
				if hasTimeFrame && hasTarget && hasRequest {
					props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20}
					added++
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(doc)
	if added < 3 {
		t.Fatalf("want probeNote in the Create body, the Replace body, and the resource, added it %d times", added)
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A new field of the S3 target, and a new field that Get nests in archiveSpec and the POST sends at
// the top level, flow into the type, the request, the sample, and the generated test with no
// behavior-overrides line. The chart 0.5 upgrade spec stays fixed.
func TestArchiveLogsTargetNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "ArchiveLogsTarget", Resource: "v2.Target"}
	dir := filepath.Join(input.ModuleRoot, entry.dir())
	render := func(spec []byte) map[string][]byte {
		t.Helper()
		// Each render reads the file again: reshape records its result in the file.
		file, err := readOverrides(filepath.Join(dir, "behavior-overrides.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		e2e, err := readE2E(filepath.Join(dir, e2eFileName))
		if err != nil {
			t.Fatal(err)
		}
		// The same loader as generation: it reshapes the contract of the singleton.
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
	after := render(withNewArchiveFields(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/archivelogstarget_types.go", "StorageClass *string `json:\"storageClass,omitempty\"`"},
		{"api/coralogix/v1alpha1/archivelogstarget_types.go", "CompressionLevel *int32 `json:\"compressionLevel,omitempty\"`"},
		{"api/coralogix/v1alpha1/archivelogstarget_convert.go", "out.StorageClass = in.StorageClass"},
		{"api/coralogix/v1alpha1/archivelogstarget_convert.go", "out.CompressionLevel = in.CompressionLevel"},
		{"config/samples/v1alpha1/generated/archivelogstarget.yaml", "storageClass:"},
		{"config/samples/v1alpha1/generated/archivelogstarget.yaml", "compressionLevel:"},
		{"tests/e2e/archivelogstarget_generated_test.go", `"storageClass":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if string(after["scripts/upgrade-check-archivelogstarget.sh"]) != string(before["scripts/upgrade-check-archivelogstarget.sh"]) {
		t.Error("a new field changed the released chart upgrade check")
	}
}

// withNewArchiveFields adds storageClass to the S3 target, which Get and the POST share, and
// compressionLevel to the archiveSpec of Get and to the top level of the POST body.
func withNewArchiveFields(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	props := func(name string) map[string]any {
		return schemas[name].(map[string]any)["properties"].(map[string]any)
	}
	props("S3TargetSpec")["storageClass"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "Storage class."}
	level := map[string]any{"type": "integer", "format": "int32", "x-coralogix-presence": true, "description": "Compression level."}
	props("ArchiveSpec")["compressionLevel"] = level
	set := doc["paths"].(map[string]any)["/logs/data-setup/v2"].(map[string]any)["post"].(map[string]any)
	body := set["requestBody"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)
	body["properties"].(map[string]any)["compressionLevel"] = level
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A field that a later contract adds to the AI evaluation reaches the CRD type, both request
// conversions, the sample, and the e2e test with no new behavior-overrides line. The unsupported
// arms, the immutable fields, and updateMask: omit of the kind do not stop it.
func TestAIEvaluationNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "AIEvaluation", Resource: "AiEvaluation"}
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
	after := render(withNewAIEvaluationField(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/aievaluation_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/aievaluation_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"config/samples/v1alpha1/generated/aievaluation.yaml", "probeNote:"},
		{"tests/e2e/aievaluation_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/aievaluation_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("want probeNote in the Create and the Update body, got %d conversions", n)
	}
}

// withNewAIEvaluationField adds the optional field probeNote to every schema with the evaluation
// properties: the Create body, the Update body, and the resource. The bodies are inline in the
// contract.
func withNewAIEvaluationField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	added := 0
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if props, ok := v["properties"].(map[string]any); ok {
				_, hasApplication := props["application"]
				_, hasThreshold := props["threshold"]
				_, hasConfig := props["config"]
				if hasApplication && hasThreshold && hasConfig {
					props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20}
					added++
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(doc)
	if added < 3 {
		t.Fatalf("want probeNote in the Create body, the Update body, and the resource, added it %d times", added)
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A new optional field of the family reaches the type, both family conversions, the nested update
// mask, the sample, and the e2e test with no new override line. The mask names it as family.probeNote.
func TestConfigurationGroupNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "ConfigurationGroup", Resource: "ConfigurationGroup"}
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
	after := render(withNewFamilyField(t, input.OpenAPI))
	for name, content := range after {
		for _, line := range removedLines(string(before[name]), string(content)) {
			// The mask paths are one line, so a new path changes it.
			if !strings.HasPrefix(strings.TrimSpace(line), "paths := []string{") {
				t.Errorf("%s: a new field changed an existing line: %s", name, line)
			}
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/configurationgroup_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/configurationgroup_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"api/coralogix/v1alpha1/configurationgroup_convert.go", `"family.probeNote"`},
		{"config/samples/v1alpha1/generated/configurationgroup.yaml", "probeNote:"},
		{"tests/e2e/configurationgroup_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/configurationgroup_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("want probeNote in the Create and the Update family, got %d conversions", n)
	}
	if string(after["scripts/upgrade-check-configurationgroup.sh"]) != string(before["scripts/upgrade-check-configurationgroup.sh"]) {
		t.Error("a new field changed the released chart upgrade check")
	}
}

// withNewFamilyField adds probeNote to the family of the configuration group: the Create, Update,
// and resource components.
func withNewFamilyField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	for _, name := range []string{"ConfigurationFamilyCreate", "ConfigurationFamilyUpdate", "ConfigurationFamily"} {
		props := schemas[name].(map[string]any)["properties"].(map[string]any)
		props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20}
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A new rule field reaches the generated CR, both requests, the sample, and the live test.
// The handwritten hooks only change the rules that the generated conversion built.
func TestQuotaAllocationRuleSetNewRuleFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		t.Fatal(err)
	}
	entry := kindEntry{Kind: "QuotaAllocationRuleSet", Resource: "QuotaAllocationEntityTypeRuleSet"}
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
	var doc map[string]any
	if err := yaml.Unmarshal(input.OpenAPI, &doc); err != nil {
		t.Fatal(err)
	}
	props := doc["components"].(map[string]any)["schemas"].(map[string]any)["QuotaAllocationEntityTypeRule"].(map[string]any)["properties"].(map[string]any)
	props["probeNote"] = map[string]any{"type": "string", "description": "A test note.", "maxLength": 20}
	changed, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	after := render(changed)
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed old lines: %s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/quotaallocationruleset_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/quotaallocationruleset_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"api/coralogix/v1alpha1/quotaallocationruleset_convert.go", "out.ProbeNote = in.ProbeNote"},
		{"config/samples/v1alpha1/generated/quotaallocationruleset.yaml", "probeNote:"},
		{"tests/e2e/quotaallocationruleset_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/quotaallocationruleset_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("want probeNote in Create and Update, got %d conversions", n)
	}
}

// A new field of Integration reaches the type, both conversions, the sample, and the e2e test with
// no new override line. The fields that the hooks set stay out of the conversions.
func TestIntegrationNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "Integration", Resource: "DeployedIntegrationInformation"}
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
		doc, err := loadDocument(spec)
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
	after := render(withComponentField(t, input.OpenAPI, "DeployedIntegrationInformation", "IntegrationMetadata"))
	for name, text := range after {
		if removed := removedLines(string(before[name]), string(text)); len(removed) != 0 {
			t.Errorf("%s: a new field changed lines that were there before:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/integration_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"config/samples/v1alpha1/generated/integration.yaml", "probeNote:"},
		{"tests/e2e/integration_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	convert := string(after["api/coralogix/v1alpha1/integration_convert.go"])
	if n := strings.Count(convert, "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("want probeNote in the Create and the Update request, got %d conversions", n)
	}
	if strings.Contains(convert, ".Parameters =") {
		t.Error("the hooks set the parameters: the conversions must leave them out")
	}
	if strings.Count(convert, "out.IntegrationParameters = ") != 2 {
		t.Error("Create and Update must build the object that holds the parameters")
	}
}

// withComponentField adds an optional string probeNote to the named components of the contract.
func withComponentField(t *testing.T, spec []byte, components ...string) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	for _, name := range components {
		props, ok := schemas[name].(map[string]any)["properties"].(map[string]any)
		if !ok {
			t.Fatalf("the contract has no component %s with properties", name)
		}
		props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note."}
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A field that a later contract adds to Scope reaches the CRD type, both conversions, the sample,
// and the e2e test with no new behavior-overrides line. The released chart upgrade check stays as
// it is. The getByIDs, name, required, and description lines of the kind do not stop it.
func TestScopeNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "Scope", Resource: "v1.Scope"}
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
	after := render(withNewScopeField(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/scope_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/scope_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"config/samples/v1alpha1/generated/scope.yaml", "probeNote:"},
		{"tests/e2e/scope_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/scope_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("want probeNote in the Create and the Update request, got %d conversions", n)
	}
	if string(after["scripts/upgrade-check-scope.sh"]) != string(before["scripts/upgrade-check-scope.sh"]) {
		t.Error("a new field changed the released chart upgrade check")
	}
}

// withNewScopeField adds the optional field probeNote to every schema with the Scope properties:
// the Create body, the Update body, and the resource.
func withNewScopeField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	added := 0
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if props, ok := v["properties"].(map[string]any); ok {
				_, hasDefault := props["defaultExpression"]
				_, hasFilters := props["filters"]
				if hasDefault && hasFilters {
					props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20}
					added++
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(doc)
	if added != 3 {
		t.Fatalf("want probeNote in the Create body, the Update body, and the resource, added it %d times", added)
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A field that a later contract adds to ApiKey reaches the CRD type, both conversions, the sample,
// and the e2e test with no new behavior-overrides line. The released chart upgrade check stays as
// it is. The inline, requestAs, updateAs, updateDefault, itemName, and hook lines of the kind do not
// stop it.
func TestApiKeyNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "ApiKey", Resource: "KeyInfo"}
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
	after := render(withNewAPIKeyField(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/apikey_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/apikey_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"config/samples/v1alpha1/generated/apikey.yaml", "probeNote:"},
		{"tests/e2e/apikey_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/apikey_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("want probeNote in the Create and the Update request, got %d conversions", n)
	}
	if string(after["scripts/upgrade-check-apikey.sh"]) != string(before["scripts/upgrade-check-apikey.sh"]) {
		t.Error("a new field changed the released chart upgrade check")
	}
}

// withNewAPIKeyField adds the optional field probeNote to the Create body, the Update body, and the
// resource KeyInfo.
func withNewAPIKeyField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	added := 0
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if props, ok := v["properties"].(map[string]any); ok {
				_, hasPermissions := props["keyPermissions"]
				_, hasOwner := props["owner"]
				_, hasHashed := props["hashed"]
				_, hasNewName := props["newName"]
				_, hasIsActive := props["isActive"]
				if (hasPermissions && (hasOwner || hasHashed)) || (hasNewName && hasIsActive) {
					props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20}
					added++
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(doc)
	if added != 3 {
		t.Fatalf("want probeNote in the Create body, the Update body, and the resource, added it %d times", added)
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A field that a later contract adds to the custom evaluation config reaches the CRD type, both
// request conversions, the sample, and the e2e test with no new behavior-overrides line. The
// response nests it in config, which the kind inlines, and the hooks and getFromList do not stop it.
func TestAICustomEvaluationNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "AICustomEvaluation", Resource: "CustomEvaluation"}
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
	after := render(withNewAICustomEvaluationField(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/aicustomevaluation_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/aicustomevaluation_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"config/samples/v1alpha1/generated/aicustomevaluation.yaml", "probeNote:"},
		{"tests/e2e/aicustomevaluation_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/aicustomevaluation_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("want probeNote in the Create and the Update body, got %d conversions", n)
	}
}

// withNewAICustomEvaluationField adds the optional field probeNote to every schema with the config
// properties: the Create body, the Update body, and the config of the response. The bodies are
// inline in the contract.
func withNewAICustomEvaluationField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	added := 0
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if props, ok := v["properties"].(map[string]any); ok {
				_, hasInstructions := props["instructions"]
				_, hasSafe := props["safe"]
				_, hasViolates := props["violates"]
				if hasInstructions && hasSafe && hasViolates {
					props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20}
					added++
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(doc)
	if added != 3 {
		t.Fatalf("want probeNote in the Create body, the Update body, and the config, added it %d times", added)
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A field that a later contract adds to RuleGroup reaches the CRD type, both conversions, the sample,
// and the e2e test with no new behavior-overrides line. The released chart upgrade check stays as
// it is. The hook fields, the spec fields of the hooks, and the other lines of the kind do not stop it.
func TestRuleGroupNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "RuleGroup", Resource: "RuleGroup"}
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
	after := render(withNewRuleGroupField(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	for _, want := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/rulegroup_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/rulegroup_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"config/samples/v1alpha1/generated/rulegroup.yaml", "probeNote:"},
		{"tests/e2e/rulegroup_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[want.file])), normalizeSpace(want.text)) {
			t.Errorf("%s has no %q", want.file, want.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/rulegroup_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 1 {
		t.Errorf("want probeNote in the one conversion that serves the Create and the Update request, got %d conversions", n)
	}
	if string(after["scripts/upgrade-check-rulegroup.sh"]) != string(before["scripts/upgrade-check-rulegroup.sh"]) {
		t.Error("a new field changed the released chart upgrade check")
	}
}

// withNewRuleGroupField adds the optional field probeNote to every schema with the RuleGroup properties:
// the Create body, the Update body, the model mapping request, which has the same properties, and the
// resource.
func withNewRuleGroupField(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	added := 0
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case map[string]any:
			if props, ok := v["properties"].(map[string]any); ok {
				_, hasSubgroups := props["ruleSubgroups"]
				_, hasName := props["name"]
				if hasSubgroups && hasName {
					props["probeNote"] = map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20}
					added++
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(doc)
	if added != 4 {
		t.Fatalf("want probeNote in the Create body, the Update body, the model mapping request, and the resource, added it %d times", added)
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A field or an arm that a later contract adds below the rules of a RuleGroup reaches the CRD types and
// the conversions with no new behavior-overrides line: the subgroups and the rules are generated, and
// the hooks set only the matchers, the orders, and the values that the API shows in another form.
func TestRuleGroupNewRuleFieldsWithoutOverrides(t *testing.T) {
	t.Parallel()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "RuleGroup", Resource: "RuleGroup"}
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
	// The shape of the released CR: the nine arms are fields of the rule, the source field is in each
	// arm that sends one, and the rule has no order, no parameters object, and no source field.
	rule := between(t, string(before["api/coralogix/v1alpha1/rulegroup_types.go"]), "type RuleGroupRulesV1Rule struct {", "\n}\n")
	for _, absent := range []string{"\n\tOrder ", "\n\tSourceField ", "\n\tParameters "} {
		if strings.Contains(rule, absent) {
			t.Errorf("the rule has %q:\n%s", absent, rule)
		}
	}
	for _, arm := range []string{"Parse *RuleGroupParseParameters", "Block *RuleGroupBlockParameters", "ParseJsonField *RuleGroupJsonParseParameters"} {
		if !strings.Contains(rule, arm) {
			t.Errorf("the rule has no arm %q:\n%s", arm, rule)
		}
	}
	// An ignored bool with a default is a pointer: a typed write of the CR must keep false.
	if !strings.Contains(string(before["api/coralogix/v1alpha1/rulegroup_types.go"]), "BlockingAllMatchingBlocks *bool `json:\"blockingAllMatchingBlocks,omitempty\"`") {
		t.Error("blockingAllMatchingBlocks is not a *bool")
	}
	if strings.Contains(string(before["api/coralogix/v1alpha1/rulegroup_types.go"]), "AllowParameters") {
		t.Error("the CR has no allow arm: blockingAllMatchingBlocks picks block or allow")
	}
	// A new arm needs a live test, or a skip with a reason: the coverage check stops the run.
	e2e.SkipChoices = map[string]e2eSkipChoices{"rules.v1.Rule": {Choices: []string{"probeParameters"}, Reason: "the probe arm exists only in this test contract"}}
	changed := withRuleSchemas(t, input.OpenAPI, func(schemas map[string]any) {
		note := func() map[string]any {
			return map[string]any{"type": "string", "x-coralogix-presence": true, "description": "A note.", "maxLength": 20}
		}
		for _, name := range []string{"rules.v1.Rule", "CreateRuleGroupRequest.CreateRuleSubgroup.CreateRule", "GetRuleGroupModelMappingRequest.CreateRuleSubgroup.CreateRule", "ParseParameters"} {
			schemas[name].(map[string]any)["properties"].(map[string]any)["probeNote"] = note()
		}
		// A new arm: an object with one required field.
		schemas["ProbeParameters"] = map[string]any{
			"type": "object", "required": []any{"rule"}, "description": "Probe parameters.",
			"properties": map[string]any{"rule": map[string]any{"type": "string", "minLength": 1, "x-coralogix-presence": true, "description": "The probe rule."}},
		}
		parameters := schemas["RuleParameters"].(map[string]any)
		parameters["properties"].(map[string]any)["probeParameters"] = map[string]any{"$ref": "#/components/schemas/ProbeParameters"}
		parameters["oneOf"] = append(parameters["oneOf"].([]any), map[string]any{"required": []any{"probeParameters"}, "type": "object"})
	})
	after := render(changed)
	// The conversion numbers its temporaries, so only the types and the sample keep every old line.
	for _, name := range []string{"api/coralogix/v1alpha1/rulegroup_types.go", "config/samples/v1alpha1/generated/rulegroup.yaml"} {
		removed := removedLines(string(before[name]), string(after[name]))
		// A new arm adds a term to the exactly-one rule of the rule.
		removed = slices.DeleteFunc(removed, func(line string) bool { return strings.Contains(line, "Exactly one of block, extract") })
		if len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines:\n%s", name, strings.Join(removed, "\n"))
		}
	}
	types, convert := normalizeSpace(string(after["api/coralogix/v1alpha1/rulegroup_types.go"])), string(after["api/coralogix/v1alpha1/rulegroup_convert.go"])
	for _, want := range []string{
		"type RuleGroupRulesV1Rule struct",
		"ProbeNote *string `json:\"probeNote,omitempty\"`",
		"ProbeParameters *RuleGroupProbeParameters `json:\"probeParameters,omitempty\"`",
		"(has(self.probeParameters) ? 1 : 0)",
	} {
		if !strings.Contains(types, normalizeSpace(want)) {
			t.Errorf("the generated types have no %q", want)
		}
	}
	// The note reaches the rule and the parse arm, and the new arm has a conversion of its own.
	if n := strings.Count(convert, "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("want probeNote in the conversion of the rule and of the parse arm, got %d", n)
	}
	if !strings.Contains(convert, "func (in *RuleGroupProbeParameters) toProbeParameters(") || !strings.Contains(convert, ".ProbeParameters = ") {
		t.Error("the conversion does not build the new arm")
	}
}

// withRuleSchemas edits the schemas of the contract and returns it as YAML.
func withRuleSchemas(t *testing.T, spec []byte, edit func(schemas map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	components, _ := doc["components"].(map[string]any)
	schemas, _ := components["schemas"].(map[string]any)
	if schemas == nil {
		t.Fatal("the contract has no component schemas")
	}
	edit(schemas)
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// between returns the text from start to the first end after it.
func between(t *testing.T, text, start, end string) string {
	t.Helper()
	i := strings.Index(text, start)
	if i < 0 {
		t.Fatalf("no %q", start)
	}
	rest := text[i:]
	j := strings.Index(rest, end)
	if j < 0 {
		t.Fatalf("no %q after %q", end, start)
	}
	return rest[:j]
}

// A new alert type of the contract reaches the Alert with no line in its files: it joins the group of
// the alert types, the exactly-one rule counts it, a when entry that names other alert types does not
// stop the run, and its specs leave out evaluationSchedule, which onlyWithChoices allows only with
// the DataPrime types.
func TestAlertTakesANewAlertTypeWithoutALine(t *testing.T) {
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
	docs := &documents{raw: withNewAlertType(t, input.OpenAPI)}
	doc, err := docs.forKind(entry, file)
	if err != nil {
		t.Fatal(err)
	}
	v, err := validate(doc, entry, input.SDKModule, input.Module, e2e, file)
	if err != nil {
		t.Fatalf("a new alert type must generate with no new line: %v", err)
	}
	out, err := renderAll([]*validated{v}, input.SDKModule, input.Module)
	if err != nil {
		t.Fatal(err)
	}
	types := string(out.files["api/coralogix/v1beta1/alert_types.go"])
	if !strings.Contains(types, "ProbeType *") || !strings.Contains(types, "dataprimeThreshold, probeType must be set") {
		t.Error("the alert type group or its exactly-one rule does not hold probeType")
	}
	sent := false
	for _, name := range []string{"tests/e2e/alert_generated_test.go", "internal/controller/coralogix/v1beta1/alert_coverage_test.go"} {
		for _, spec := range generatedSpecs(t, string(out.files[name])) {
			alertType, _ := spec["alertType"].(map[string]any)
			if alertType["probeType"] == nil {
				continue
			}
			sent = true
			if spec["evaluationSchedule"] != nil {
				t.Errorf("%s: a spec sends evaluationSchedule with probeType", name)
			}
		}
	}
	if !sent {
		t.Error("no generated spec sends probeType")
	}
	// An entry whose copy adds nothing, such as an alert type whose open values only the sameGroup
	// plan holds back, must not stop the offline sweep before the operators of the analytics types.
	if coverage := string(out.files["internal/controller/coralogix/v1beta1/alert_coverage_test.go"]); strings.Contains(coverage, "the value ANALYTICS_THRESHOLD_OPERATOR") {
		t.Error("the offline sweep stopped before it sent every analytics operator")
	}
}

// withNewAlertType adds the alert type probeType to the alert properties of the contract.
func withNewAlertType(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	schemas["ProbeAlertType"] = map[string]any{"type": "object", "required": []any{"note"},
		"properties": map[string]any{"note": map[string]any{"type": "string", "minLength": 1, "description": "A note."}}}
	props := schemas["AlertDefProperties"].(map[string]any)
	props["properties"].(map[string]any)["probeType"] = map[string]any{
		"allOf": []any{map[string]any{"$ref": "#/components/schemas/ProbeAlertType"}}, "description": "Configuration for probe alerts"}
	arm := map[string]any{"type": "object", "required": []any{"probeType"}}
	oneOf := props["oneOf"].([]any)
	none := oneOf[len(oneOf)-1].(map[string]any)
	anyOf := none["not"].(map[string]any)["anyOf"].([]any)
	none["not"].(map[string]any)["anyOf"] = append(anyOf, arm)
	props["oneOf"] = append(append(oneOf[:len(oneOf)-1:len(oneOf)-1], arm), none)
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
