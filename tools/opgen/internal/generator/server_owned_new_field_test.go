package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A later contract can add an enum value, an enum field, or a oneOf arm to an item of a list whose ids
// the server owns, and an optional scalar or list next to the list. ThingTags takes each of them with no new
// line in its kind files: the run passes, and the e2e test has coverage steps that send each new value
// and arm. A guard that stops the run for this shape would fail the regeneration of ArchiveRetentions.
func TestServerOwnedKindTakesNewFieldsWithoutOverrides(t *testing.T) {
	root, input := syntheticRoot(t)

	// The stand-in SDK gets the same changes as the contract.
	sdkDir := filepath.Join(t.TempDir(), "sdk")
	if err := copyTree(input.SDKDir, sdkDir); err != nil {
		t.Fatal(err)
	}
	sdkFile := filepath.Join(sdkDir, "go", "openapi", "gen", "thing_tags_service", "thing_tags.go")
	sdk, err := os.ReadFile(sdkFile)
	if err != nil {
		t.Fatal(err)
	}
	patched := replaceOnce(t, string(sdk), "\tTHINGTAGCOLOR_THING_TAG_COLOR_BLUE        ThingTagColor = \"THING_TAG_COLOR_BLUE\"\n",
		"\tTHINGTAGCOLOR_THING_TAG_COLOR_BLUE        ThingTagColor = \"THING_TAG_COLOR_BLUE\"\n"+
			"\tTHINGTAGCOLOR_THING_TAG_COLOR_GREEN       ThingTagColor = \"THING_TAG_COLOR_GREEN\"\n")
	patched = replaceOnce(t, patched, "type ThingTagPrefix struct {", `type ThingTagSize string

const (
	THINGTAGSIZE_THING_TAG_SIZE_UNSPECIFIED ThingTagSize = "THING_TAG_SIZE_UNSPECIFIED"
	THINGTAGSIZE_THING_TAG_SIZE_SMALL       ThingTagSize = "THING_TAG_SIZE_SMALL"
	THINGTAGSIZE_THING_TAG_SIZE_LARGE       ThingTagSize = "THING_TAG_SIZE_LARGE"
)

type ThingTagSuffix struct {
	Value string `+"`json:\"value\"`"+`
}

type ThingTagPrefix struct {`)
	for _, top := range []string{"type GetThingTagsResponse struct {\n", "type UpdateThingTagsResponse struct {\n", "type UpdateThingTagsRequest struct {\n"} {
		patched = replaceOnce(t, patched, top, top+"\tDescription *string `json:\"description,omitempty\"`\n\tAliases []string `json:\"aliases,omitempty\"`\n")
	}
	for _, item := range []string{"type ThingTag struct {\n", "type ThingTagUpdate struct {\n"} {
		patched = replaceOnce(t, patched, item, item+
			"\tSize *ThingTagSize `json:\"size,omitempty\"`\n"+
			"\tSuffix *ThingTagSuffix `json:\"suffix,omitempty\"`\n")
	}
	if err := os.WriteFile(sdkFile, []byte(patched), 0o644); err != nil {
		t.Fatal(err)
	}
	goMod := fmt.Sprintf("module %s\n\ngo 1.26.0\n\nrequire %s v0.0.0\n\nreplace %s => %s\n", operatorModule, input.SDKModule, input.SDKModule, sdkDir)
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	input.SDKDir = sdkDir

	// The contract: a new value of the enum of the item, a new enum field, and a new oneOf arm.
	spec := string(input.OpenAPI)
	spec = replaceOnce(t, spec, "enum: [THING_TAG_COLOR_UNSPECIFIED, THING_TAG_COLOR_RED, THING_TAG_COLOR_BLUE]",
		"enum: [THING_TAG_COLOR_UNSPECIFIED, THING_TAG_COLOR_RED, THING_TAG_COLOR_BLUE, THING_TAG_COLOR_GREEN]")
	spec = strings.Replace(spec, "        prefix: {$ref: '#/components/schemas/ThingTagPrefix'}\n      oneOf:\n        - required: [labels]\n        - required: [prefix]\n",
		"        prefix: {$ref: '#/components/schemas/ThingTagPrefix'}\n        suffix: {$ref: '#/components/schemas/ThingTagSuffix'}\n        size: {$ref: '#/components/schemas/ThingTagSize'}\n      oneOf:\n        - required: [labels]\n        - required: [prefix]\n        - required: [suffix]\n", 2)
	// A new optional string at the top level of Get and of the write.
	const note = "description: {type: string, x-coralogix-presence: true, description: A note.}\n"
	// A new optional list next to the server-owned list. The write sends it as the spec holds it.
	const aliases = "aliases: {type: array, items: {type: string, minLength: 1}, description: Other names.}\n"
	const list = "      required: [tags]\n      properties:\n        tags:\n          type: array\n          items: {$ref: '#/components/schemas/ThingTag'}\n"
	if strings.Count(spec, list) != 2 {
		t.Fatalf("want the list in the two responses, got %d", strings.Count(spec, list))
	}
	spec = strings.ReplaceAll(spec, list, list+"        "+note+"        "+aliases)
	const request = "                tagUpdates:\n                  type: array\n                  items: {$ref: '#/components/schemas/ThingTagUpdate'}\n"
	spec = replaceOnce(t, spec, request, request+"                "+note+"                "+aliases)
	spec = replaceOnce(t, spec, "    ThingTagPrefix:\n", `    ThingTagSize:
      type: string
      enum: [THING_TAG_SIZE_UNSPECIFIED, THING_TAG_SIZE_SMALL, THING_TAG_SIZE_LARGE]
    ThingTagSuffix:
      type: object
      required: [value]
      properties:
        value: {type: string, minLength: 1}
    ThingTagPrefix:
`)
	input.OpenAPI = []byte(spec)

	var notes strings.Builder
	previous := notesWriter
	notesWriter = &notes
	t.Cleanup(func() { notesWriter = previous })
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatalf("a new field in an item, or a new optional field of the write, stops the generator: %v", err)
	}
	e2e := readGenerated(t, root, e2eDir+"/thingtags_generated_test.go")
	for _, want := range []string{"ThingTags (coverage)", "thingTagsCoverageSteps", `"green"`, `"large"`, `"suffix"`} {
		if !strings.Contains(e2e, want) {
			t.Errorf("the e2e test lacks %q", want)
		}
	}
	types := readGenerated(t, root, apiDir+"/thingtags_types.go")
	for _, want := range []string{"Size", "Suffix", "Aliases"} {
		if !strings.Contains(types, want) {
			t.Errorf("the CR type lacks %q", want)
		}
	}
	// The shared model of an overwrite resource takes only lists and maps in the write, so the new
	// top-level string does not reach the CR yet. The run says so instead of stopping.
	if strings.Contains(types, "Description") {
		t.Error("the CR has the top-level description, which the shared model cannot take yet")
	}
	// The type documents the left-out field, so a new one changes a generated file: the regeneration
	// PR opens, and its diff, the CRD, and the API docs show the field.
	if !strings.Contains(strings.Join(strings.Fields(strings.ReplaceAll(types, "//", " ")), " "), "The API also has the field description next to the items. The ThingTags does not manage it yet.") {
		t.Errorf("the type does not document the field that the CR leaves out:\n%s", types)
	}
	if golden, err := os.ReadFile(filepath.Join("testdata", "golden", apiDir, "thingtags_types.go")); err != nil {
		t.Fatal(err)
	} else if string(golden) == types {
		t.Error("a new top-level field must change the generated type")
	}
	if !strings.Contains(notes.String(), `ThingTags has no CR field for "description"`) {
		t.Errorf("the run does not say that it left the field out:\n%s", notes.String())
	}
}
