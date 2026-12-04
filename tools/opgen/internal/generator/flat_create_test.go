package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/source"
	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

const flatCreateOverrides = `resource: FlatCreateThing
mode: existing
validators:
  inferred: true
api:
  operations:
    create: WrappedThingsService_CreateFlatCreateThing
    get: WrappedThingsService_GetFlatCreateThing
    update: WrappedThingsService_ReplaceFlatCreateThing
    delete: WrappedThingsService_DeleteFlatCreateThing
  requestWrapper: item
  updateIDInBody: true
  serverSetID: true
types:
  FlatCreateThing:
    fields:
      id: {readOnly: true}
      name: {required: true}
`

// Create sends the fields of the resource itself, and only Replace wraps them: the check passes, the
// field that only Replace has is in the CR with the default of the contract, Create is the
// conversion of the spec, and Replace puts the converted resource and the status id in the wrapper.
func TestFlatCreateAndWrappedUpdate(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "behavior-overrides.yaml")
	if err := os.WriteFile(path, []byte(flatCreateOverrides), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Check(CheckOptions{Resource: "FlatCreateThing", OpenAPIPath: filepath.Join("testdata", "flatcreate.yaml"), OverridesPath: path}); err != nil {
		t.Fatal(err)
	}
	contract, err := os.ReadFile(filepath.Join("testdata", "flatcreate.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := model.Load(contract)
	if err != nil {
		t.Fatal(err)
	}
	override, err := overrides.Parse([]byte(flatCreateOverrides))
	if err != nil {
		t.Fatal(err)
	}
	v, err := validate(doc, kindEntry{Kind: "FlatCreateThing", Resource: "FlatCreateThing"}, source.SDKModule, operatorModule, &e2eFile{}, override)
	if err != nil {
		t.Fatal(err)
	}
	files, _, err := renderOne(v, operatorModule)
	if err != nil {
		t.Fatal(err)
	}
	conversion := string(files["api/coralogix/v1alpha1/flatcreatething_convert.go"])
	types := string(files["api/coralogix/v1alpha1/flatcreatething_types.go"])
	for _, want := range []string{"Hidden *bool", "+kubebuilder:default=false"} {
		if !strings.Contains(types, want) {
			t.Errorf("types miss %q:\n%s", want, types)
		}
	}
	for _, want := range []string{
		"return in.Spec.toCreateFlatCreateThingRequest(ctx, in.Namespace)", "out.Item = resource", "out.Item.Id = ptr.To(ptr.Deref(in.Status.ID, \"\"))",
		"func (in *FlatCreateThingSpec) toFlatCreateThingUpdate(", "out.Hidden = in.Hidden",
	} {
		if !strings.Contains(conversion, want) {
			t.Errorf("conversion misses %q:\n%s", want, conversion)
		}
	}
	create := conversion[strings.Index(conversion, "toCreateFlatCreateThingRequest converts"):strings.Index(conversion, "toFlatCreateThingUpdate converts")]
	if strings.Contains(create, "Hidden") {
		t.Errorf("Create does not take the flag:\n%s", create)
	}
	if strings.Contains(conversion, "out.Item = resource\n\tout.Id") {
		t.Errorf("the id must go inside the wrapper:\n%s", conversion)
	}
}
