package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A later contract can add an enum value, an enum field, or a oneOf arm to an item of a list whose ids
// the server owns. ThingTags takes each of them with no new line in its kind files, as every other
// shape does: the run passes, and the e2e test has coverage steps that send each new value and arm.
// A guard that stops the run for this shape would fail the regeneration of ArchiveRetentions.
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

	if err := generateFromInput(input, root, root); err != nil {
		t.Fatalf("a new enum value, enum field, and oneOf arm in an item stop the generator: %v", err)
	}
	e2e := readGenerated(t, root, e2eDir+"/thingtags_generated_test.go")
	for _, want := range []string{"ThingTags (coverage)", "thingTagsCoverageSteps", `"green"`, `"large"`, `"suffix"`} {
		if !strings.Contains(e2e, want) {
			t.Errorf("the e2e test lacks %q", want)
		}
	}
	types := readGenerated(t, root, apiDir+"/thingtags_types.go")
	for _, want := range []string{"Size", "Suffix"} {
		if !strings.Contains(types, want) {
			t.Errorf("the CR type lacks %q", want)
		}
	}
}
