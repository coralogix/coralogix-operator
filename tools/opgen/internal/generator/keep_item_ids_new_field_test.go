package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A later contract can add an optional field, an enum field, a new value of an existing enum, or a
// new oneOf arm to a kind with keepItemIDs, at the top level and in the items of the list. ItemThing
// already has an enum and a oneOf at each level, so a new value and a new arm extend what is there.
// It takes each change with no new line in its kind files: the run passes, the CR has the fields,
// and the generated Update still keeps the stored ids. A guard that stops the run for this shape would fail the regeneration of a
// kind that uses the key.
func TestKeepItemIDsKindTakesNewFieldsWithoutOverrides(t *testing.T) {
	t.Parallel()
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

type ItemThingTier string

const (
	ITEMTHINGTIER_ITEM_THING_TIER_UNSPECIFIED ItemThingTier = "ITEM_THING_TIER_UNSPECIFIED"
	ITEMTHINGTIER_ITEM_THING_TIER_FREE        ItemThingTier = "ITEM_THING_TIER_FREE"
	ITEMTHINGTIER_ITEM_THING_TIER_PAID        ItemThingTier = "ITEM_THING_TIER_PAID"
)

type ItemThingSuffix struct {
	Value string `+"`json:\"value\"`"+`
}

type ItemThingCron struct {
	Expression string `+"`json:\"expression\"`"+`
}

type ItemThing struct {`)
	// A new value of the enum of the resource and of the enum of the item.
	patched = replaceOnce(t, patched, "\tITEMTHINGMODE_ITEM_THING_MODE_HIGH        ItemThingMode = \"ITEM_THING_MODE_HIGH\"\n",
		"\tITEMTHINGMODE_ITEM_THING_MODE_HIGH        ItemThingMode = \"ITEM_THING_MODE_HIGH\"\n\tITEMTHINGMODE_ITEM_THING_MODE_MEDIUM      ItemThingMode = \"ITEM_THING_MODE_MEDIUM\"\n")
	patched = replaceOnce(t, patched, "\tITEMTHINGPRIORITY_ITEM_THING_PRIORITY_HIGH        ItemThingPriority = \"ITEM_THING_PRIORITY_HIGH\"\n",
		"\tITEMTHINGPRIORITY_ITEM_THING_PRIORITY_HIGH        ItemThingPriority = \"ITEM_THING_PRIORITY_HIGH\"\n\tITEMTHINGPRIORITY_ITEM_THING_PRIORITY_MEDIUM      ItemThingPriority = \"ITEM_THING_PRIORITY_MEDIUM\"\n")
	// A new oneOf arm of the target of the resource and of the trigger of the item.
	patched = replaceOnce(t, patched, "type ItemThingTarget struct {\n", "type ItemThingTarget struct {\n\tSuffix *ItemThingSuffix `json:\"suffix,omitempty\"`\n")
	patched = replaceOnce(t, patched, "type ItemThingTrigger struct {\n", "type ItemThingTrigger struct {\n\tCron *ItemThingCron `json:\"cron,omitempty\"`\n")
	// A new optional string and a new enum field at the top level.
	for _, top := range []string{"type ItemThing struct {\n", "type CreateItemThingRequest struct {\n", "type UpdateItemThingRequest struct {\n"} {
		patched = replaceOnce(t, patched, top, top+"\tDescription *string `json:\"description,omitempty\"`\n\tTier *ItemThingTier `json:\"tier,omitempty\"`\n")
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
	spec = replaceOnce(t, spec, "    ItemThingLabel:\n", `    ItemThingSize:
      type: string
      enum: [ITEM_THING_SIZE_UNSPECIFIED, ITEM_THING_SIZE_SMALL, ITEM_THING_SIZE_LARGE]
    ItemThingTier:
      type: string
      enum: [ITEM_THING_TIER_UNSPECIFIED, ITEM_THING_TIER_FREE, ITEM_THING_TIER_PAID]
    ItemThingSuffix:
      type: object
      required: [value]
      properties:
        value: {type: string, minLength: 1}
    ItemThingCron:
      type: object
      required: [expression]
      properties:
        expression: {type: string, minLength: 1}
    ItemThingLabel:
`)
	// A new enum field at the top level of Get and of the requests.
	const tier = "tier: {$ref: '#/components/schemas/ItemThingTier'}\n"
	spec = replaceOnce(t, spec, "      properties:\n        "+description, "      properties:\n        "+description+"        "+tier)
	for _, request := range []string{"              title: CreateItemThingRequest\n              type: object\n              properties:\n", "              title: UpdateItemThingRequest\n              type: object\n              properties:\n"} {
		spec = replaceOnce(t, spec, request+"                "+description, request+"                "+description+"                "+tier)
	}
	// A new value of an existing enum, at the top level and in the items.
	spec = replaceOnce(t, spec, "enum: [ITEM_THING_MODE_UNSPECIFIED, ITEM_THING_MODE_LOW, ITEM_THING_MODE_HIGH]", "enum: [ITEM_THING_MODE_UNSPECIFIED, ITEM_THING_MODE_LOW, ITEM_THING_MODE_HIGH, ITEM_THING_MODE_MEDIUM]")
	spec = replaceOnce(t, spec, "enum: [ITEM_THING_PRIORITY_UNSPECIFIED, ITEM_THING_PRIORITY_LOW, ITEM_THING_PRIORITY_HIGH]", "enum: [ITEM_THING_PRIORITY_UNSPECIFIED, ITEM_THING_PRIORITY_LOW, ITEM_THING_PRIORITY_HIGH, ITEM_THING_PRIORITY_MEDIUM]")
	// A new oneOf arm of the target of the resource and of the trigger of the item. The arm goes into
	// the oneOf list and into its branch for none of the arms.
	spec = replaceOnce(t, spec, "        prefix: {$ref: '#/components/schemas/ItemThingPrefix'}\n      oneOf:\n        - required: [some]\n        - required: [prefix]\n        - not:\n            anyOf:\n              - required: [some]\n              - required: [prefix]\n",
		"        prefix: {$ref: '#/components/schemas/ItemThingPrefix'}\n        suffix: {$ref: '#/components/schemas/ItemThingSuffix'}\n      oneOf:\n        - required: [some]\n        - required: [prefix]\n        - required: [suffix]\n        - not:\n            anyOf:\n              - required: [some]\n              - required: [prefix]\n              - required: [suffix]\n")
	spec = replaceOnce(t, spec, "        every: {$ref: '#/components/schemas/ItemThingEvery'}\n      oneOf:\n        - required: [after]\n        - required: [every]\n        - not:\n            anyOf:\n              - required: [after]\n              - required: [every]\n",
		"        every: {$ref: '#/components/schemas/ItemThingEvery'}\n        cron: {$ref: '#/components/schemas/ItemThingCron'}\n      oneOf:\n        - required: [after]\n        - required: [every]\n        - required: [cron]\n        - not:\n            anyOf:\n              - required: [after]\n              - required: [every]\n              - required: [cron]\n")
	input.OpenAPI = []byte(spec)

	if err := generateFromInput(input, root, root); err != nil {
		t.Fatalf("a new field of a kind with keepItemIDs stops the generator: %v", err)
	}
	types := readGenerated(t, root, apiDir+"/itemthing_types.go")
	for _, want := range []string{"Description", "Tier", "Size", "Extra", "Suffix", "Cron"} {
		if !strings.Contains(types, want) {
			t.Errorf("the CR type lacks %q", want)
		}
	}
	// Each new enum value and arm reaches the live tests, which must send every one of them.
	e2e := readGenerated(t, root, e2eDir+"/itemthing_generated_test.go")
	for _, want := range []string{`"medium"`, `"paid"`, `"suffix"`, `"cron"`} {
		if !strings.Contains(e2e, want) {
			t.Errorf("the e2e test lacks %q", want)
		}
	}
	controller := readGenerated(t, root, controllerDir+"/itemthing_controller.go")
	if !strings.Contains(controller, `{List: "items", ID: "id", MatchBy: []string{"label.key", "label.value"}}`) || !strings.Contains(controller, "r.keepItemIDs(ctx, id, body)") {
		t.Error("the controller no longer keeps the stored ids")
	}
}
