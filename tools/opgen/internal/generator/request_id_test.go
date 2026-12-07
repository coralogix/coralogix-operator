package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// The synthetic HookThing Create has an idempotency key (requestId) that Replace and the resource do
// not have, as the alerts API has it. The generated Create sets it from the UID of the CR, after the
// hooks. CreateRequest stays a conversion of the spec, because other code calls it on a CR that has
// no UID. The CR has no field for the key, and the live test checks that a lost status id finds the
// same remote object. Thing has no key and gets none of it.
func TestCreateRequestIDComesFromTheUID(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	controller := readGenerated(t, root, controllerDir+"/hookthing_controller.go")
	create := functionBody(t, controller, ") HandleCreation")
	for _, want := range []string{"requestid.ForObject(cr.UID)", "body.RequestId = ptr.To(requestID)"} {
		if !strings.Contains(create, want) {
			t.Errorf("Create misses %q:\n%s", want, create)
		}
	}
	if hook, key := strings.Index(create, "r.beforeCreate("), strings.Index(create, "requestid.ForObject"); hook < 0 || key < hook {
		t.Errorf("the key is not set after the beforeCreate hook:\n%s", create)
	}
	if conversion := readGenerated(t, root, apiDir+"/hookthing_convert.go"); strings.Contains(conversion, "RequestId") {
		t.Errorf("the conversion of the spec sets the key:\n%s", conversion)
	}
	if types := readGenerated(t, root, apiDir+"/hookthing_types.go"); strings.Contains(strings.ToLower(types), "requestid") {
		t.Errorf("the CR has a field for the key of Create:\n%s", types)
	}
	if e2e := readGenerated(t, root, e2eDir+"/hookthing_generated_test.go"); !strings.Contains(e2e, `It("adopts the remote HookThing when the status id is lost"`) {
		t.Error("the live test of HookThing has no adoption step")
	}
	if thing := readGenerated(t, root, controllerDir+"/thing_controller.go"); strings.Contains(thing, "requestid") {
		t.Error("Thing has no key, and its Create sets one")
	}
	if e2e := readGenerated(t, root, e2eDir+"/thing_generated_test.go"); strings.Contains(e2e, "adopts the remote") {
		t.Error("Thing has no key, and its live test has an adoption step")
	}
}

// A requestValues line cannot set the key beside a request wrapper: the generated Create owns it.
func TestRequestValuesCannotSetTheCreateKey(t *testing.T) {
	t.Parallel()
	contract, err := os.ReadFile(filepath.Join("testdata", "wrapped.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	// Only Create has the requestId: it is the idempotency key.
	spec := replaceOnce(t, string(contract), "                id: {type: string}\n                label: {type: string}\n                requestId: {type: string}\n",
		"                id: {type: string}\n                label: {type: string}\n")
	file := strings.Replace(wrappedFile(""), "      requestId: {source: uuid, value: 'cx-operator-replace-'}\n", "", 1)
	_, err = renderWrapped(t, spec, file)
	if err == nil || !strings.Contains(err.Error(), codeOverrideInvalid) || !strings.Contains(err.Error(), "api.requestValues.create.requestId") {
		t.Fatalf("want %s on api.requestValues.create.requestId, got %v", codeOverrideInvalid, err)
	}
}

// The create item of the synthetic BulkThing has an optional RequestId that the replace item does
// not have. BuildCreate sets it from the UID of the CR and the key of the item, and the live test
// checks that a lost item id finds the same remote object.
func TestCollectionCreateItemGetsAKeyPerItem(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	controller := readGenerated(t, root, "internal/controller/coralogix/v1alpha1/bulkthing_controller.go")
	build := functionBody(t, controller, ") BuildCreate(")
	for _, want := range []string{"requestid.ForItem(cr.UID, key)", "created.RequestId = ptr.To(requestID)"} {
		if !strings.Contains(build, want) {
			t.Errorf("BuildCreate misses %q:\n%s", want, build)
		}
	}
	if e2e := readGenerated(t, root, e2eDir+"/bulkthing_generated_test.go"); !strings.Contains(e2e, `It("adopts the remote thing when the status loses its id"`) {
		t.Error("the live test of BulkThing has no adoption step")
	}
}

// Only an optional string RequestId that the replace item does not have is the key.
func TestCollectionCreateItemKeyRules(t *testing.T) {
	t.Parallel()
	const createItem = "type ThingToCreate struct {\n\tName      string  `json:\"name\"`\n\tKind      string  `json:\"kind\"`\n\tRequestId *string `json:\"requestId,omitempty\"`\n}"
	const replaceItem = "type ThingToReplace struct {\n\tId   *string `json:\"id,omitempty\"`\n"
	t.Run("the replace item has it too", func(t *testing.T) {
		root, input := rootWithBulkSDK(t, replaceItem, replaceItem+"\tRequestId *string `json:\"requestId,omitempty\"`\n")
		if err := generateFromInput(input, root, root); err != nil {
			t.Fatal(err)
		}
		controller := readGenerated(t, root, "internal/controller/coralogix/v1alpha1/bulkthing_controller.go")
		if strings.Contains(controller, "requestid") {
			t.Errorf("a RequestId that the replace item has too is no key:\n%s", functionBody(t, controller, ") BuildCreate("))
		}
	})
	t.Run("a required key", func(t *testing.T) {
		root, input := rootWithBulkSDK(t, createItem, strings.Replace(createItem, "*string `json:\"requestId,omitempty\"`", "string  `json:\"requestId\"`", 1))
		err := generateFromInput(input, root, root)
		if err == nil || !strings.Contains(err.Error(), codeCollectionSDK) || !strings.Contains(err.Error(), "ThingToCreate.RequestId") {
			t.Fatalf("want %s on ThingToCreate.RequestId, got %v", codeCollectionSDK, err)
		}
	})
}

// rootWithBulkSDK returns a synthetic root whose stand-in SDK has the text old of the bulk things
// package replaced with replacement.
func rootWithBulkSDK(t *testing.T, old, replacement string) (string, source.Input) {
	t.Helper()
	root, input := syntheticRoot(t)
	sdkDir := t.TempDir()
	if err := copyTree(filepath.Join("testdata", "sdk"), sdkDir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(sdkDir, "go", "openapi", "gen", "bulk_things_service", "bulk_things.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(replaceOnce(t, string(data), old, replacement)), 0o644); err != nil {
		t.Fatal(err)
	}
	goMod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(strings.Replace(string(goMod), input.SDKDir, sdkDir, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	input.SDKDir = sdkDir
	return root, input
}
