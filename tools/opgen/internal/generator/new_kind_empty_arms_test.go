package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// A kind with no overrides file is a new kind too: it gets the map form of each empty arm, and a
// kind with no empty arm keeps its nil file.
func TestKindWithoutAFileShowsAnEmptyArmAsAMap(t *testing.T) {
	t.Parallel()
	entry := kindEntry{Kind: "PatchThing", Resource: "PatchThing"}
	doc, err := (&documents{raw: []byte(emptyPrefixArm(t, syntheticContract(t)))}).forKind(entry, nil)
	if err != nil {
		t.Fatal(err)
	}
	file := deriveEmptyArms(doc, entry, nil)
	if file == nil || file.Mode != overrides.ModeNew {
		t.Fatalf("a kind with no file and an empty arm got %+v, want a new-kind file", file)
	}
	if got := file.Field("PatchThingTarget", "prefix").EmptyObject; got != "map" {
		t.Errorf("the empty arm has emptyObject %q, want map", got)
	}

	plain, err := (&documents{raw: []byte(syntheticContract(t))}).forKind(entry, nil)
	if err != nil {
		t.Fatal(err)
	}
	if file := deriveEmptyArms(plain, entry, nil); file != nil {
		t.Errorf("a kind with no empty arm got %+v, want no file", file)
	}
}

// The key is for an existing kind, which keeps its released struct arms without it.
func TestEmptyArmsKeyIsForAnExistingKind(t *testing.T) {
	t.Parallel()
	if _, err := overrides.Parse([]byte("resource: PatchThing\nmode: new\nemptyArms: map\n")); err == nil || !strings.Contains(err.Error(), "a new kind shows every arm") {
		t.Errorf("emptyArms in a new kind: %v", err)
	}
	if _, err := overrides.Parse([]byte("resource: PatchThing\nmode: existing\nvalidators: {inferred: true}\nemptyArms: map\n")); err != nil {
		t.Errorf("emptyArms in an existing kind: %v", err)
	}
}

// emptyPrefixArm is the synthetic contract where the prefix arm of the target oneOf has no fields.
func emptyPrefixArm(t *testing.T, contract string) string {
	t.Helper()
	return replaceOnce(t, contract,
		"    PatchThingPrefix:\n      type: object\n      required: [value]\n      properties:\n        value: {type: string, minLength: 1}\n",
		"    PatchThingPrefix:\n      type: object\n")
}

// A new kind follows the contract alone, and an arm with no fields is a map with no properties:
// the struct form fails CRD admission on Kubernetes 1.28 and older. The kind needs no key for it,
// and the arm is a struct again as soon as the API gives it a field.
func TestNewKindShowsAnEmptyArmAsAMap(t *testing.T) {
	t.Parallel()
	const newKind = "resource: PatchThing\nmode: new\n"
	files, err := renderKindFixture(t, emptyPrefixArm(t, syntheticContract(t)), newKind)
	if err != nil {
		t.Fatal(err)
	}
	types := string(files["api/coralogix/v1alpha1/patchthing_types.go"])
	if !strings.Contains(types, "Prefix *map[string]string") {
		t.Errorf("the empty arm of a new kind is not a map:\n%s", types)
	}

	grown, err := renderKindFixture(t, syntheticContract(t), newKind)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(grown["api/coralogix/v1alpha1/patchthing_types.go"]); strings.Contains(got, "Prefix *map[string]string") || !strings.Contains(got, "Value string") {
		t.Errorf("an arm with a field is not a struct with the field:\n%s", got)
	}
}

// Every placement of a component that holds an empty arm gets the map form: the component is
// reached through a reference, an allOf, the items of a list, the values of a map, or a nesting of
// them. The test names no kind: it changes the type of the target property of the synthetic contract.
func TestEmptyArmsAreFoundInEveryPlacement(t *testing.T) {
	t.Parallel()
	const ref = "{$ref: '#/components/schemas/PatchThingTarget'}"
	placements := map[string]string{
		"reference":         ref,
		"allOf":             "{allOf: [" + ref + "], description: The target.}",
		"array items":       "{type: array, items: " + ref + "}",
		"map values":        "{type: object, additionalProperties: " + ref + "}",
		"allOf of a map":    "{allOf: [{type: object, additionalProperties: " + ref + "}]}",
		"map of arrays":     "{type: object, additionalProperties: {type: array, items: " + ref + "}}",
		"array of maps":     "{type: array, items: {type: object, additionalProperties: " + ref + "}}",
		"map of allOf maps": "{type: object, additionalProperties: {allOf: [" + ref + "]}}",
	}
	const anchor = "        kind: {$ref: '#/components/schemas/PatchThingKind'}\n        target: " + ref + "\n"
	entry := kindEntry{Kind: "PatchThing", Resource: "PatchThing"}
	for name, placement := range placements {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			contract := replaceOnce(t, emptyPrefixArm(t, syntheticContract(t)), anchor,
				"        kind: {$ref: '#/components/schemas/PatchThingKind'}\n        target: "+placement+"\n")
			doc, err := (&documents{raw: []byte(contract)}).forKind(entry, nil)
			if err != nil {
				t.Fatal(err)
			}
			file := deriveEmptyArms(doc, entry, nil)
			if file == nil || file.Field("PatchThingTarget", "prefix").EmptyObject != "map" {
				t.Errorf("the empty arm below a %s has no map form: %+v", name, file)
			}
		})
	}
}
