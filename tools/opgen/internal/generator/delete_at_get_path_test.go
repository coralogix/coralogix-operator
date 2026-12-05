package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// The synthetic DisableThing is a singleton: Get, Create, and Update are on /disable-things/v1 and
// take no id, and Delete is a POST with no body on /disable-things/v1/off.
const disableThingOverrides = `resource: DisableThing
mode: existing
validators:
  inferred: true
singletonID: {fixed: disableThing}
api:
  operations:
    create: DisableThingsService_ConfigureDisableThing
    get: DisableThingsService_GetDisableThing
    update: DisableThingsService_UpdateDisableThing
    delete: DisableThingsService_SwitchOffDisableThing
types:
  DisableThing:
    fields:
      days: {skip: true}
`

const disableThingContract = "deleteatgetpath.yaml"

// withDeleteAtGetPath adds api.deleteAtGetPath to an overrides file that has an api section.
func withDeleteAtGetPath(file string) string {
	return strings.Replace(file, "api:\n", "api:\n  deleteAtGetPath: true\n", 1)
}

func checkDisableThing(t *testing.T, file string) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "behavior-overrides.yaml")
	if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	e2e := filepath.Join(t.TempDir(), "e2e.yaml")
	if err := os.WriteFile(e2e, []byte("update:\n  skip: the thing has one bucket\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return Check(CheckOptions{Resource: "DisableThing", OpenAPIPath: filepath.Join("testdata", disableThingContract), OverridesPath: path, E2EPath: e2e})
}

// Without the key, the shared module does not accept a POST as Delete. With it, opgen gives the
// module a contract where Delete is a DELETE on the path of Get.
func TestDeleteAtGetPathAddsADeleteOnThePathOfGet(t *testing.T) {
	t.Parallel()
	// The fixed id needs the key, so the file without it fails in the parser; the contract check
	// below states the shape with singletonID.none to reach the shared module.
	withoutKey := strings.Replace(disableThingOverrides, "singletonID: {fixed: disableThing}", "singletonID: {none: true}", 1)
	err := checkDisableThing(t, withoutKey)
	if err == nil || !strings.Contains(err.Error(), "OPERATION_METHOD_INCOMPATIBLE") {
		t.Fatalf("without the key, want OPERATION_METHOD_INCOMPATIBLE, got %v", err)
	}
	withKey := withDeleteAtGetPath(disableThingOverrides)
	if err := checkDisableThing(t, withKey); err != nil {
		t.Fatalf("with the key: %v", err)
	}

	file, err := overrides.Parse([]byte(withKey))
	if err != nil {
		t.Fatal(err)
	}
	contract, err := os.ReadFile(filepath.Join("testdata", disableThingContract))
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := reshape(contract, "DisableThing", file)
	if err != nil {
		t.Fatal(err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	added := mapValue(mappingPath(&doc, "paths", "/disable-things/v1"), "delete")
	if added == nil {
		t.Fatalf("the path of Get has no DELETE:\n%s", out)
	}
	if got := mapValue(added, "operationId").Value; got != "DisableThingsService_SwitchOffDisableThing"+overrides.DeleteAtGetPathSuffix {
		t.Errorf("the added DELETE has operationId %q", got)
	}
	if mapValue(mappingPath(&doc, "paths", "/disable-things/v1/off"), "post") == nil {
		t.Error("the real POST must stay")
	}
}

// The new DELETE must have a shape that the shared module reads, so opgen refuses a call that it
// cannot copy to the path of Get.
func TestDeleteAtGetPathRejectsAShapeThatItCannotCopy(t *testing.T) {
	t.Parallel()
	file, err := overrides.Parse([]byte(withDeleteAtGetPath(disableThingOverrides)))
	if err != nil {
		t.Fatal(err)
	}
	contract, err := os.ReadFile(filepath.Join("testdata", disableThingContract))
	if err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct{ from, to, want string }{
		"a delete with a body":            {"      operationId: DisableThingsService_SwitchOffDisableThing\n", "      operationId: DisableThingsService_SwitchOffDisableThing\n      requestBody: {content: {application/json: {schema: {type: object}}}}\n", "takes none"},
		"a delete that is a PUT":          {"  /disable-things/v1/off:\n    post:", "  /disable-things/v1/off:\n    put:", "is a POST with no path parameters"},
		"a delete with an id in its path": {"/disable-things/v1/off:", "/disable-things/v1/off/{id}:", "is a POST with no path parameters"},
		"a delete on the path of Get":     {"/disable-things/v1/off:", "/disable-things/v1:", ""},
	} {
		t.Run(name, func(t *testing.T) {
			changed := strings.Replace(string(contract), test.from, test.to, 1)
			if changed == string(contract) {
				t.Fatal("the fixture does not have the text to change")
			}
			_, _, err := reshape([]byte(changed), "DisableThing", file)
			if err == nil {
				t.Fatal("want an error")
			}
			if test.want != "" && !strings.Contains(err.Error(), test.want) {
				t.Fatalf("want %q, got %v", test.want, err)
			}
		})
	}
}

// A path of Get that already has a DELETE needs no key.
func TestDeleteAtGetPathRejectsAGetPathWithADelete(t *testing.T) {
	t.Parallel()
	file, err := overrides.Parse([]byte(withDeleteAtGetPath(disableThingOverrides)))
	if err != nil {
		t.Fatal(err)
	}
	contract, err := os.ReadFile(filepath.Join("testdata", disableThingContract))
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(contract), "    put:\n      tags:\n      - Disable Things Service", "    delete: {operationId: Other, responses: {'200': {description: ok}}}\n    put:\n      tags:\n      - Disable Things Service", 1)
	if _, _, err := reshape([]byte(changed), "DisableThing", file); err == nil || !strings.Contains(err.Error(), "already has a DELETE") {
		t.Fatalf("want an error about the DELETE, got %v", err)
	}
}

func TestDeleteAtGetPathAndFixedSingletonAreRejectedWhereTheyDoNotApply(t *testing.T) {
	t.Parallel()
	const head = "resource: T\nmode: existing\nvalidators:\n  inferred: true\n"
	for name, test := range map[string]struct{ file, want string }{
		"no operations":         {head + "api:\n  deleteAtGetPath: true\n", "needs api.operations"},
		"delete is none":        {head + "singletonID: {fixed: t}\napi:\n  operations: {create: C, get: G, update: C, delete: none}\n  deleteAtGetPath: true\n", "needs api.operations"},
		"own path get":          {head + "singletonID: {fixed: t}\napi:\n  operations: {create: C, get: G, update: U, delete: D}\n  deleteAtGetPath: true\n  getAtOwnPath: true\n", "cannot go with"},
		"id in the body":        {head + "singletonID: {fixed: t}\napi:\n  operations: {create: C, get: G, update: U, delete: D}\n  deleteAtGetPath: true\n  updateIDInBody: true\n", "cannot go with"},
		"a new kind":            {"resource: T\nmode: new\napi:\n  deleteAtGetPath: true\n", "mode new sets no api key"},
		"fixed and none":        {head + "singletonID: {fixed: t, none: true}\napi:\n  operations: {create: C, get: G, update: U, delete: D}\n  deleteAtGetPath: true\n", "not both"},
		"fixed in a new kind":   {"resource: T\nmode: new\nsingletonID: {fixed: t}\n", "needs an existing kind"},
		"a key that is not set": {head + "api:\n  operations: {create: C, get: G, update: U, delete: D}\n  deleteAtGetPath: false\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := overrides.Parse([]byte(test.file))
			switch {
			case test.want == "" && err != nil:
				t.Fatalf("a written false must parse, got %v", err)
			case test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)):
				t.Fatalf("want an error with %q, got %v", test.want, err)
			}
		})
	}
}

// unsupportedArms of the resource also remove the arm from a Create or Update body that the
// contract writes inline, so the three oneOf groups agree.
func TestUnsupportedArmsAlsoReachInlineRequestBodies(t *testing.T) {
	t.Parallel()
	arms := strings.Replace(disableThingOverrides, "      days: {skip: true}\n", "      days: {skip: true}\n    unsupportedArms:\n      - {arm: endpoint, reason: the released CR never had one}\n", 1)
	file, err := overrides.Parse([]byte(withDeleteAtGetPath(arms)))
	if err != nil {
		t.Fatal(err)
	}
	contract, err := os.ReadFile(filepath.Join("testdata", disableThingContract))
	if err != nil {
		t.Fatal(err)
	}
	out, err := withoutUnsupportedArms(contract, file)
	if err != nil {
		t.Fatal(err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	schemas := mappingPath(&doc, "components", "schemas")
	for _, op := range []string{"post", "put"} {
		body := bodySchema(schemas, mapValue(mappingPath(&doc, "paths", "/disable-things/v1"), op))
		if mapValue(mapValue(body, "properties"), "endpoint") != nil {
			t.Errorf("the %s body still has the endpoint arm:\n%s", op, out)
		}
		if countArms(mapValue(body, "oneOf")) != 1 {
			t.Errorf("the %s body has %d arms, want 1", op, countArms(mapValue(body, "oneOf")))
		}
	}
	if mapValue(mapValue(mapValue(schemas, "DisableThing"), "properties"), "endpoint") != nil {
		t.Error("the resource still has the endpoint arm")
	}
}

// The generated DisableThing calls the real SDK operation for Delete, never the one that reshape
// added, and it never names the path of that operation.
func TestDeleteAtGetPathGeneratesCallsByName(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	controller := readGenerated(t, root, controllerDir+"/disablething_controller.go")
	for _, want := range []string{
		"r.Client.DisableThingsServiceConfigureDisableThing(ctx)",
		"r.Client.DisableThingsServiceUpdateDisableThing(ctx)",
		"r.Client.DisableThingsServiceSwitchOffDisableThing(ctx).Execute()",
		`id := "disableThing"`,
		"func (r *DisableThingReconciler) DeletesWithoutStatusID() bool",
	} {
		if !strings.Contains(controller, want) {
			t.Errorf("the controller lacks %q:\n%s", want, controller)
		}
	}
	if strings.Contains(controller, "GetDisableThing") {
		t.Error("the controller must not call Get")
	}
	for _, name := range []string{controllerDir + "/disablething_controller.go", "api/coralogix/v1alpha1/disablething_convert.go", e2eDir + "/disablething_generated_test.go"} {
		text := readGenerated(t, root, name)
		if strings.Contains(text, overrides.DeleteAtGetPathSuffix) || strings.Contains(text, "/off") {
			t.Errorf("%s names the added operation or the path of Delete", name)
		}
	}
	e2e := readGenerated(t, root, e2eDir+"/disablething_generated_test.go")
	if strings.Contains(e2e, `It("updates the DisableThing"`) || !strings.Contains(e2e, "// No update step: ") {
		t.Errorf("the e2e test must skip the update step:\n%s", e2e)
	}
	// The cleanup of a failed test calls the real Delete operation when the operator does not
	// remove the CR, and reads a 404 as success.
	for _, want := range []string{
		"func removeDisableThingGenerated(ctx context.Context, crClient client.Client, apiClient *",
		"apiClient.DisableThingsServiceSwitchOffDisableThing(ctx).Execute()",
		"!cxsdk.IsNotFound(apiErr)",
	} {
		if !strings.Contains(e2e, want) {
			t.Errorf("the e2e cleanup lacks %q:\n%s", want, e2e)
		}
	}
	// The hooks of a kind whose Create and Update answer an empty object get a plain map.
	if !strings.Contains(controller, "r.afterCreate(ctx, log, cr, resp)") {
		t.Error("the controller does not call afterCreate")
	}
}

// A fixed singleton whose Delete is a DELETE on the path of Get needs no key: the shared module
// accepts it as it is. The generated Delete calls the operation the same way.
func TestFixedSingletonWithADeleteOnThePathOfGet(t *testing.T) {
	t.Parallel()
	root, input := editedRoot(t, func(api string) string {
		const off = "  /disable-things/v1/off:\n    post:\n"
		if !strings.Contains(api, off) {
			t.Fatal("the contract has no POST /disable-things/v1/off")
		}
		return strings.Replace(api, off, "    delete:\n", 1)
	}, "", nil)
	file := filepath.Join(root, kindsDir, "disablething", "behavior-overrides.yaml")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "  deleteAtGetPath: true\n") {
		t.Fatal("the fixture no longer sets api.deleteAtGetPath")
	}
	if err := os.WriteFile(file, []byte(strings.Replace(string(raw), "  deleteAtGetPath: true\n", "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	controller := readGenerated(t, root, controllerDir+"/disablething_controller.go")
	for _, want := range []string{
		"r.Client.DisableThingsServiceSwitchOffDisableThing(ctx).Execute()",
		"func (r *DisableThingReconciler) DeletesWithoutStatusID() bool",
	} {
		if !strings.Contains(controller, want) {
			t.Errorf("the controller lacks %q:\n%s", want, controller)
		}
	}
}
