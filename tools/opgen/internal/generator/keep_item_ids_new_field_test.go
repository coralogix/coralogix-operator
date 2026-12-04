package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A later contract can add an optional field, an enum field, or a new enum value to a kind with
// keepItemIDs, at the top level and in the items of the list. ItemThing takes each of them with no
// new line in its kind files: the run passes, the CR has the fields, and the generated Update still
// keeps the stored ids. A guard that stops the run for this shape would fail the regeneration of a
// kind that uses the key.
func TestKeepItemIDsKindTakesNewFieldsWithoutOverrides(t *testing.T) {
	root, input := syntheticRoot(t)

	// The stand-in SDK gets the same changes as the contract.
	sdkDir := filepath.Join(t.TempDir(), "sdk")
	if err := copyTree(input.SDKDir, sdkDir); err != nil {
		t.Fatal(err)
	}
	sdkFile := filepath.Join(sdkDir, "go", "openapi", "gen", "item_things_service", "item_things.go")
	sdk, err := os.ReadFile(sdkFile)
	if err != nil {
		t.Fatal(err)
	}
	patched := replaceOnce(t, string(sdk), "type ItemThing struct {", `type ItemThingSize string

const (
	ITEMTHINGSIZE_ITEM_THING_SIZE_UNSPECIFIED ItemThingSize = "ITEM_THING_SIZE_UNSPECIFIED"
	ITEMTHINGSIZE_ITEM_THING_SIZE_SMALL       ItemThingSize = "ITEM_THING_SIZE_SMALL"
	ITEMTHINGSIZE_ITEM_THING_SIZE_LARGE       ItemThingSize = "ITEM_THING_SIZE_LARGE"
)

type ItemThing struct {`)
	for _, top := range []string{"type ItemThing struct {\n", "type CreateItemThingRequest struct {\n", "type UpdateItemThingRequest struct {\n"} {
		patched = replaceOnce(t, patched, top, top+"\tDescription *string `json:\"description,omitempty\"`\n")
	}
	for _, item := range []string{"type ItemThingItem struct {\n", "type CreateItemThingItem struct {\n", "type UpdateItemThingItem struct {\n"} {
		patched = replaceOnce(t, patched, item, item+"\tSize *ItemThingSize `json:\"size,omitempty\"`\n\tExtra *string `json:\"extra,omitempty\"`\n")
	}
	if err := os.WriteFile(sdkFile, []byte(patched), 0o644); err != nil {
		t.Fatal(err)
	}
	goMod := fmt.Sprintf("module %s\n\ngo 1.26.0\n\nrequire %s v0.0.0\n\nreplace %s => %s\n", operatorModule, input.SDKModule, input.SDKModule, sdkDir)
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	input.SDKDir = sdkDir

	// The contract: an optional string at the top level of Get and of the requests, and an enum field
	// and an optional string in each item component.
	spec := string(input.OpenAPI)
	const description = "description: {type: string, x-coralogix-presence: true, description: A note.}\n"
	spec = replaceOnce(t, spec, "    ItemThing:\n      type: object\n      required: [id, name]\n      properties:\n", "    ItemThing:\n      type: object\n      required: [id, name]\n      properties:\n        "+description)
	spec = replaceOnce(t, spec, "              title: CreateItemThingRequest\n              type: object\n              properties:\n", "              title: CreateItemThingRequest\n              type: object\n              properties:\n                "+description)
	spec = replaceOnce(t, spec, "              title: UpdateItemThingRequest\n              type: object\n              properties:\n", "              title: UpdateItemThingRequest\n              type: object\n              properties:\n                "+description)
	for _, item := range []string{"    ItemThingItem:\n      type: object\n      required: [id, label]\n      properties:\n", "    CreateItemThingItem:\n      type: object\n      required: [label]\n      properties:\n", "    UpdateItemThingItem:\n      type: object\n      required: [label]\n      properties:\n"} {
		spec = replaceOnce(t, spec, item, item+"        size: {$ref: '#/components/schemas/ItemThingSize'}\n        extra: {type: string, x-coralogix-presence: true}\n")
	}
	spec = replaceOnce(t, spec, "    ItemThingLabel:\n", "    ItemThingSize:\n      type: string\n      enum: [ITEM_THING_SIZE_UNSPECIFIED, ITEM_THING_SIZE_SMALL, ITEM_THING_SIZE_LARGE]\n    ItemThingLabel:\n")
	input.OpenAPI = []byte(spec)

	if err := generateFromInput(input, root, root); err != nil {
		t.Fatalf("a new field of a kind with keepItemIDs stops the generator: %v", err)
	}
	types := readGenerated(t, root, apiDir+"/itemthing_types.go")
	for _, want := range []string{"Description", "Size", "Extra"} {
		if !strings.Contains(types, want) {
			t.Errorf("the CR type lacks %q", want)
		}
	}
	controller := readGenerated(t, root, controllerDir+"/itemthing_controller.go")
	if !strings.Contains(controller, `{List: "items", ID: "id", MatchBy: []string{"label.key", "label.value"}}`) || !strings.Contains(controller, "r.keepItemIDs(ctx, id, body)") {
		t.Error("the controller no longer keeps the stored ids")
	}
}
