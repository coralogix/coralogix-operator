package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// renamedItemThing is ItemThing with a full-replace Update that holds the list under another name
// than Get and Create do (updateAs). It returns the root and the input that generate the kind with the
// given override file.
func renamedItemThing(t *testing.T, override string) (string, func() error) {
	t.Helper()
	root, input := syntheticRoot(t)

	sdkDir := filepath.Join(t.TempDir(), "sdk")
	if err := copyTree(input.SDKDir, sdkDir); err != nil {
		t.Fatal(err)
	}
	sdkFile := filepath.Join(sdkDir, "go", "openapi", "gen", "item_things_service", "item_things.go")
	sdk, err := os.ReadFile(sdkFile)
	if err != nil {
		t.Fatal(err)
	}
	field := regexp.MustCompile("(type UpdateItemThingRequest struct \\{[^}]*?)Items(\\s+)\\[\\]UpdateItemThingItem(\\s+)`json:\"items,omitempty\"`")
	if !field.Match(sdk) {
		t.Fatal("the stand-in SDK has no list in UpdateItemThingRequest")
	}
	patched := field.ReplaceAllString(string(sdk), "${1}Replacements${2}[]UpdateItemThingItem${3}`json:\"replacements,omitempty\"`")
	if err := os.WriteFile(sdkFile, []byte(patched), 0o644); err != nil {
		t.Fatal(err)
	}
	goMod := fmt.Sprintf("module %s\n\ngo 1.26.0\n\nrequire %s v0.0.0\n\nreplace %s => %s\n", operatorModule, input.SDKModule, input.SDKModule, sdkDir)
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	input.SDKDir = sdkDir

	// The contract: a PUT with no mask, and the list named replacements in its body.
	spec := string(input.OpenAPI)
	spec = replaceOnce(t, spec, "    patch:\n      tags: [Item Things Service]\n      operationId: ItemThingsService_UpdateItemThing\n", "    put:\n      tags: [Item Things Service]\n      operationId: ItemThingsService_UpdateItemThing\n")
	mask := regexp.MustCompile(`      parameters:\n        - \{in: query, name: updateMask[^\n]*\n(      requestBody:\n        required: true\n        content:\n          application/json:\n            schema:\n              title: UpdateItemThingRequest)`)
	if !mask.MatchString(spec) {
		t.Fatal("the contract has no mask parameter on the Update of ItemThing")
	}
	spec = mask.ReplaceAllString(spec, "$1")
	spec = replaceOnce(t, spec, "                items:\n                  type: array\n                  maxItems: 10\n                  items: {$ref: '#/components/schemas/UpdateItemThingItem'}\n",
		"                replacements:\n                  type: array\n                  maxItems: 10\n                  items: {$ref: '#/components/schemas/UpdateItemThingItem'}\n")
	input.OpenAPI = []byte(spec)

	if err := os.WriteFile(filepath.Join(root, "tools", "opgen", "kinds", "itemthing", "behavior-overrides.yaml"), []byte(override), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, func() error { return generateFromInput(input, root, root) }
}

// The Update body can hold the list under another name than the resource does (updateAs). The rule
// then names both paths: the stored resource is read at the first, and the request at the second.
// A rule with one path would find no list in the request, and every Update would send its items
// without the stored ids.
func TestKeepItemIDsStatesTheRequestPathOfARenamedList(t *testing.T) {
	t.Parallel()
	root, generate := renamedItemThing(t, itemThingFile+"types:\n  ItemThing:\n    fields:\n      items: {updateAs: replacements}\n")
	if err := generate(); err != nil {
		t.Fatalf("a renamed list stops the generator: %v", err)
	}
	controller := readGenerated(t, root, controllerDir+"/itemthing_controller.go")
	if want := `{List: "items", Request: "replacements", ID: "id", MatchBy: []string{"label.key", "label.value"}}`; !strings.Contains(controller, want) {
		t.Errorf("the controller lacks %q", want)
	}
}

// A rename or a fold below the top level changes the request in a way that the rule cannot state, so
// the run stops instead of generating a rule that does nothing. The generator refuses most of these
// lines earlier, so the check is tested on the model directly.
func TestKeepItemIDsRefusesARenameBelowTheTopLevel(t *testing.T) {
	t.Parallel()
	object := func(schema string, fields ...*model.Field) *model.Type {
		return &model.Type{Kind: model.Object, Schema: schema, Fields: fields}
	}
	list := &model.Type{Kind: model.List, Elem: object("Item", &model.Field{Name: "id", Type: &model.Type{Kind: model.String}})}
	group := object("Group", &model.Field{Name: "items", Type: list})
	top := &model.ResourceField{Name: "group", Type: group}
	resource := &model.Resource{Name: "Thing"}
	lines := func(component, name string, line overrides.Field) overrides.File {
		return overrides.File{Types: map[string]overrides.Type{component: {Fields: map[string]overrides.Field{name: line}}}}
	}

	for name, c := range map[string]struct {
		file overrides.File
		want string
	}{
		"no lines":           {overrides.File{}, ""},
		"a renamed sibling":  {lines("Group", "other", overrides.Field{RequestAs: "x"}), ""},
		"a renamed list":     {lines("Group", "items", overrides.Field{RequestAs: "x"}), "renamed or folded"},
		"an updateAs list":   {lines("Group", "items", overrides.Field{UpdateAs: "x"}), "renamed or folded"},
		"a folded list":      {lines("Group", "items", overrides.Field{Inline: true}), "renamed or folded"},
		"a wrapped group":    {overrides.File{Types: map[string]overrides.Type{"Group": {RequestWrapper: "w"}}}, "which the request wraps"},
		"a folded top field": {lines("Thing", "group", overrides.Field{Inline: true}), "folds into the resource"},
	} {
		t.Run(name, func(t *testing.T) {
			b := &builder{file: &c.file}
			got := b.keepIDsRenamed(resource, top, []string{"group", "items"})
			if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
				t.Fatalf("reason = %q, want %q", got, c.want)
			}
		})
	}
}
