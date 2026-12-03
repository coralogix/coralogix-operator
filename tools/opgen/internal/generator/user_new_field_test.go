package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
	"go.yaml.in/yaml/v4"
)

// A new optional API field of the user template reaches every generated User surface without a new
// override, and the batch requests, the result and the delete stay as they are.
func TestUserNewFieldWithoutOverrides(t *testing.T) {
	input, render := userRenderer(t)
	before := render(input.OpenAPI)
	after := render(withUserProbeNote(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines: %s", name, strings.Join(removed, "; "))
		}
	}
	for _, check := range []struct{ file, text string }{
		{"api/coralogix/v1alpha1/user_types.go", "ProbeNote *string `json:\"probeNote,omitempty\"`"},
		{"api/coralogix/v1alpha1/user_types.go", "+kubebuilder:validation:MaxLength=20"},
		{"api/coralogix/v1alpha1/user_convert.go", "out.ProbeNote = in.ProbeNote"},
		{"config/samples/v1alpha1/generated/user.yaml", "probeNote:"},
		{"tests/e2e/user_generated_test.go", `"probeNote":`},
	} {
		if !strings.Contains(normalizeSpace(string(after[check.file])), normalizeSpace(check.text)) {
			t.Errorf("%s has no %q", check.file, check.text)
		}
	}
	if n := strings.Count(string(after["api/coralogix/v1alpha1/user_convert.go"]), "out.ProbeNote = in.ProbeNote"); n != 2 {
		t.Errorf("probeNote appears in %d requests; want Create and Update", n)
	}
}

func withUserProbeNote(t *testing.T, spec []byte) []byte {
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
	field := map[string]any{"type": "string", "maxLength": 20, "description": "A probe field."}
	// Create and Update send the template, and the response holds the same field.
	template := object(doc, "components", "schemas", "UserTemplate", "properties")
	resource := object(doc, "components", "schemas", "rbac.v2.User", "properties")
	template["probeNote"] = field
	resource["probeNote"] = field
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// userRenderer returns the pinned SDK input and a function that renders every generated User file from
// a contract, with the overrides and the e2e file of the kind.
func userRenderer(t *testing.T) (source.Input, func(spec []byte) map[string][]byte) {
	t.Helper()
	input, err := source.Resolve(".")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skipf("the pinned SDK is not in the module cache: %v", err)
	}
	entry := kindEntry{Kind: "User", Resource: "rbac.v2.User"}
	dir := filepath.Join(input.ModuleRoot, entry.dir())
	file, err := readOverrides(filepath.Join(dir, "behavior-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	e2e, err := readE2E(filepath.Join(dir, e2eFileName))
	if err != nil {
		t.Fatal(err)
	}
	return input, func(spec []byte) map[string][]byte {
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
}

// A new optional field inside a nested object of the access type reaches the generated type and both
// requests with no override, as a new top-level field does: the arm is an object of the template.
func TestUserNewNestedFieldWithoutOverrides(t *testing.T) {
	input, render := userRenderer(t)
	before := render(input.OpenAPI)
	after := render(withNestedProbe(t, input.OpenAPI))
	for name, content := range after {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new nested field changed existing lines: %s", name, strings.Join(removed, "; "))
		}
	}
	if !strings.Contains(normalizeSpace(string(after["api/coralogix/v1alpha1/user_types.go"])), normalizeSpace("Reason *string `json:\"reason,omitempty\"`")) {
		t.Error("the type of the temporary access has no reason field")
	}
	// The temporary access is converted once for Create and once for Update.
	if n := strings.Count(string(after["api/coralogix/v1alpha1/user_convert.go"]), "out.Reason = in.Reason"); n != 2 {
		t.Errorf("reason appears in %d conversions; want Create and Update", n)
	}
}

func withNestedProbe(t *testing.T, spec []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	properties := doc["components"].(map[string]any)["schemas"].(map[string]any)["TemporaryAccess"].(map[string]any)["properties"].(map[string]any)
	properties["reason"] = map[string]any{"type": "string", "maxLength": 50, "description": "A probe field."}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// The request template and the resource are different messages with different limits, and the kind
// states releasedLimits once (api.releasedLimits). Two changes of the contract must generate with
// no new line: a new field whose limits only the resource has, and the API aligning the limits of
// the template with the resource, which used to make a field line report itself unused.
func TestUserLimitsDriftWithoutOverrides(t *testing.T) {
	input, render := userRenderer(t)
	before := render(input.OpenAPI)

	// A new field with real limits on the resource and none on the template, as username has.
	limited := render(mutateUserContract(t, input.OpenAPI, func(template, resource map[string]any) {
		template["limitedNote"] = map[string]any{"type": "string", "minLength": 0}
		resource["limitedNote"] = map[string]any{"type": "string", "minLength": 1, "maxLength": 20}
	}))
	types := normalizeSpace(string(limited["api/coralogix/v1alpha1/user_types.go"]))
	if !strings.Contains(types, normalizeSpace("LimitedNote *string `json:\"limitedNote,omitempty\"`")) {
		t.Error("the new field with limits only on the resource has no spec field")
	}
	for name, content := range limited {
		if removed := removedLines(string(before[name]), string(content)); len(removed) != 0 {
			t.Errorf("%s: a new field changed existing lines: %s", name, strings.Join(removed, "; "))
		}
	}

	// The API fixes the template: its limits now match the resource, and the kind still generates.
	aligned := render(mutateUserContract(t, input.OpenAPI, func(template, resource map[string]any) {
		template["username"] = map[string]any{"type": "string", "minLength": 1, "maxLength": 255}
		template["allowedLoginMode"].(map[string]any)["maxItems"] = 2
	}))
	if len(aligned["api/coralogix/v1alpha1/user_types.go"]) == 0 {
		t.Error("the kind does not generate once the template limits match the resource")
	}
}

// mutateUserContract changes the properties of the UserTemplate and of rbac.v2.User in a copy of the
// contract.
func mutateUserContract(t *testing.T, spec []byte, change func(template, resource map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	properties := func(name string) map[string]any {
		return doc["components"].(map[string]any)["schemas"].(map[string]any)[name].(map[string]any)["properties"].(map[string]any)
	}
	change(properties("UserTemplate"), properties("rbac.v2.User"))
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
