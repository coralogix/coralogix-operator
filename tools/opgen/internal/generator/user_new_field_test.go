package generator

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
	"go.yaml.in/yaml/v4"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// A new optional API field of the user template reaches every generated User surface without a new
// override, and the batch requests, the result and the delete stay as they are.
func TestUserNewFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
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
	input, file, e2e := userInputs(t)
	return input, func(spec []byte) map[string][]byte {
		t.Helper()
		files, err := renderUser(input, file, e2e, spec)
		if err != nil {
			t.Fatal(err)
		}
		return files
	}
}

// userInputs returns the pinned SDK input and the behavior overrides and the e2e file of the User kind.
func userInputs(t *testing.T) (source.Input, *overrides.File, *e2eFile) {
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
	return input, file, e2e
}

// renderUser renders every generated User file from a contract with the given overrides.
func renderUser(input source.Input, file *overrides.File, e2e *e2eFile, spec []byte) (map[string][]byte, error) {
	entry := kindEntry{Kind: "User", Resource: "rbac.v2.User"}
	doc, err := (&documents{raw: spec}).forKind(entry, file)
	if err != nil {
		return nil, err
	}
	v, err := validate(doc, entry, input.SDKModule, input.Module, e2e, file)
	if err != nil {
		return nil, err
	}
	out, err := renderAll([]*validated{v}, input.SDKModule, input.Module)
	if err != nil {
		return nil, err
	}
	return out.files, nil
}

// A new optional field inside a nested object of the access type reaches the generated type and both
// requests with no override, as a new top-level field does: the arm is an object of the template.
func TestUserNewNestedFieldWithoutOverrides(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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

// The value that an arm of the access type states for the discriminator comes from the contract: a
// requires knob on the arm field says which value the API needs when the arm is set. The User kind
// states no requestValueBy, requireOne, or requiredMayBeEmpty line, and a new arm needs only its own
// knob in the API.
func TestUserArmValuesFromKnobs(t *testing.T) {
	t.Parallel()
	input, file, e2e := userInputs(t)
	derived, err := renderUser(input, file, e2e, input.OpenAPI)
	if err != nil {
		t.Fatalf("the contract has the knobs and the kind has no line: %v", err)
	}
	// The lines that the knobs replace, written by hand, generate the same files.
	explicit, err := renderUser(input, withArmLines(file), e2e, input.OpenAPI)
	if err != nil {
		t.Fatalf("with the lines: %v", err)
	}
	for name, content := range derived {
		if string(explicit[name]) != string(content) {
			t.Errorf("%s differs from the one that the lines generate", name)
		}
	}
	// The kind stops without the knobs: no arm can say its value.
	noKnobs := func(spec map[string]any) {
		delete(arm(spec, "permanentAccess"), "x-coralogix-iac")
		delete(arm(spec, "temporaryAccess"), "x-coralogix-iac")
	}
	if _, err := renderUser(input, file, e2e, mutateAccessType(t, input.OpenAPI, noKnobs)); err == nil || !strings.Contains(err.Error(), "accessType") {
		t.Errorf("without the knobs: %v, want a stop that names the access type", err)
	}

	// A new arm with its knob generates, and the discriminator takes its value.
	files, err := renderUser(input, file, e2e, mutateAccessType(t, input.OpenAPI, func(spec map[string]any) { addScheduledArm(spec, true) }))
	if err != nil {
		t.Fatalf("a new arm with its knob: %v", err)
	}
	if !strings.Contains(string(files["api/coralogix/v1alpha1/user_convert.go"]), `:= "scheduled"`) {
		t.Error("the new arm does not send its discriminator value")
	}
	if !strings.Contains(string(files["api/coralogix/v1alpha1/user_types.go"]), "ScheduledAccess") {
		t.Error("the new arm is not in the type")
	}

	// A new arm without a knob stops the run: the API owner adds the knob with the arm.
	if _, err := renderUser(input, file, e2e, mutateAccessType(t, input.OpenAPI, func(spec map[string]any) { addScheduledArm(spec, false) })); err == nil || !strings.Contains(err.Error(), "requestValueBy") {
		t.Errorf("a new arm with no knob: %v, want a stop that names requestValueBy", err)
	}

	// A line that contradicts a knob is an error, and a line that agrees is fine.
	wrong := func(spec map[string]any) { arm(spec, "permanentAccess")["x-coralogix-iac"] = knob("forever") }
	if _, err := renderUser(input, withArmLines(file), e2e, mutateAccessType(t, input.OpenAPI, wrong)); err == nil || !strings.Contains(err.Error(), "forever") {
		t.Errorf("a line that contradicts the knob: %v, want an error that names the value", err)
	}
}

// withArmLines returns a copy of the overrides with the lines that the knobs replace, written by hand.
func withArmLines(file *overrides.File) *overrides.File {
	out := *file
	out.Types = map[string]overrides.Type{}
	for name, typ := range file.Types {
		typ.Fields = maps.Clone(typ.Fields)
		out.Types[name] = typ
	}
	typ := out.Types["AccessType"]
	if typ.Fields == nil {
		typ.Fields = map[string]overrides.Field{}
	}
	typ.Fields["accessType"] = overrides.Field{RequestValueBy: map[string]string{"permanentAccess": "permanent", "temporaryAccess": "temporary"}}
	permanent := typ.Fields["permanentAccess"]
	permanent.RequireOne = true
	typ.Fields["permanentAccess"] = permanent
	out.Types["AccessType"] = typ
	out.RequiredMayBeEmpty = []overrides.EmptyAccepted{{Path: "create.accessType", Reason: "the discriminator of the access type"}}
	return &out
}

// knob is the knob of an arm: the API needs the accessType to be value when the arm is set.
func knob(value string) map[string]any {
	return map[string]any{"requires": []any{map[string]any{"field": "accessType", "equals": value}}}
}

// arm returns the schema of an arm property of the access type.
func arm(spec map[string]any, name string) map[string]any {
	return spec["properties"].(map[string]any)[name].(map[string]any)
}

// addScheduledArm adds an arm to the access type, with a knob when knobbed is true.
func addScheduledArm(spec map[string]any, knobbed bool) {
	spec["properties"].(map[string]any)["scheduledAccess"] = map[string]any{
		"allOf": []any{map[string]any{"$ref": "#/components/schemas/ScheduledAccess"}},
	}
	if knobbed {
		arm(spec, "scheduledAccess")["x-coralogix-iac"] = knob("scheduled")
	}
	oneOf := spec["oneOf"].([]any)
	// The arms come first, and the last entry says that none is set.
	last := oneOf[len(oneOf)-1].(map[string]any)
	last["not"].(map[string]any)["anyOf"] = append(last["not"].(map[string]any)["anyOf"].([]any),
		map[string]any{"required": []any{"scheduledAccess"}, "type": "object"})
	spec["oneOf"] = append(append([]any{}, oneOf[:len(oneOf)-1]...), map[string]any{"required": []any{"scheduledAccess"}, "type": "object"}, last)
}

// mutateAccessType changes the AccessType component of a copy of the contract. A new arm needs its
// own component, which the function adds when the change names ScheduledAccess.
func mutateAccessType(t *testing.T, spec []byte, change func(accessType map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	change(schemas["AccessType"].(map[string]any))
	if _, ok := schemas["AccessType"].(map[string]any)["properties"].(map[string]any)["scheduledAccess"]; ok {
		schemas["ScheduledAccess"] = map[string]any{
			"title": "ScheduledAccess", "type": "object",
			"properties": map[string]any{"startAt": map[string]any{"type": "string", "format": "date-time", "minLength": 0, "x-coralogix-presence": true}},
		}
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// An arm with no fields is a map with no properties (kind-level emptyArms: map), and it is a struct
// again as soon as the API gives it a field, with no line to change. The kind states no line for it.
func TestUserEmptyArmGainsAField(t *testing.T) {
	t.Parallel()
	input, file, e2e := userInputs(t)
	derived, err := renderUser(input, file, e2e, input.OpenAPI)
	if err != nil {
		t.Fatal(err)
	}
	types := string(derived["api/coralogix/v1alpha1/user_types.go"])
	if !strings.Contains(types, "PermanentAccess *map[string]string") {
		t.Error("the empty arm is not a map")
	}
	// The field line that the key replaces generates the same files.
	explicit := *file
	explicit.EmptyArms = ""
	explicit.Types = map[string]overrides.Type{}
	for name, typ := range file.Types {
		explicit.Types[name] = typ
	}
	explicit.Types["AccessType"] = overrides.Type{Fields: map[string]overrides.Field{"permanentAccess": {EmptyObject: "map"}}}
	lines, err := renderUser(input, &explicit, e2e, input.OpenAPI)
	if err != nil {
		t.Fatalf("with the line: %v", err)
	}
	for name, content := range derived {
		if string(lines[name]) != string(content) {
			t.Errorf("%s differs from the one that the line generates", name)
		}
	}

	// The API gives the arm a field: it becomes a struct, and the kind still generates.
	files, err := renderUser(input, file, e2e, mutateSchemas(t, input.OpenAPI, func(schemas map[string]any) {
		schemas["PermanentAccess"].(map[string]any)["properties"] = map[string]any{
			"note": map[string]any{"type": "string", "minLength": 0, "maxLength": 20, "description": "A probe field."},
		}
	}))
	if err != nil {
		t.Fatalf("an arm with a field: %v", err)
	}
	grown := normalizeSpace(string(files["api/coralogix/v1alpha1/user_types.go"]))
	if !strings.Contains(grown, normalizeSpace("PermanentAccess *UserPermanentAccess")) || !strings.Contains(grown, normalizeSpace("Note *string")) {
		t.Error("the arm with a field is not a struct with the field")
	}
}

// mutateSchemas changes the components of a copy of the contract.
func mutateSchemas(t *testing.T, spec []byte, change func(schemas map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		t.Fatal(err)
	}
	change(doc["components"].(map[string]any)["schemas"].(map[string]any))
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
