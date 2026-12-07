package generator

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writableUpdateID is the contract of ItemThing where Update may send the id of an item: an optional
// string, not a read-only one. The response still marks the id read-only. This is the shape of an API
// that lets a client echo the id to keep an item.
func writableUpdateID(t *testing.T) (func(override string) error, func(kind string) (string, error)) {
	t.Helper()
	root, input := syntheticRoot(t)
	spec := string(input.OpenAPI)
	start := strings.Index(spec, "    UpdateItemThingItem:\n")
	if start < 0 {
		t.Fatal("the contract has no UpdateItemThingItem")
	}
	end := start + strings.Index(spec[start:], "    ItemThingMode:")
	if end < start {
		t.Fatal("the contract has no component after UpdateItemThingItem")
	}
	component := spec[start:end]
	edited := replaceOnce(t, component, "        id: {type: string, readOnly: true}\n", "        id: {type: string}\n")
	input.OpenAPI = []byte(spec[:start] + edited + spec[end:])

	generate := func(override string) error {
		if err := os.WriteFile(filepath.Join(root, "tools", "opgen", "kinds", "itemthing", "behavior-overrides.yaml"), []byte(override), 0o644); err != nil {
			t.Fatal(err)
		}
		return generateFromInput(input, root, root)
	}
	read := func(kind string) (string, error) {
		data, err := os.ReadFile(filepath.Join(root, manifestPath(kind)))
		return string(data), err
	}
	return generate, read
}

// The id of an item of a keepItemIDs list is held by the server and echoed by the operator, so the
// manifest says that the CR has no field for it (computed), also when the contract lets Update send
// it. The rest of the manifest is the one of the kind whose Update id is read-only.
func TestKeepItemIDsOmitsTheItemIDInTheManifest(t *testing.T) {
	t.Parallel()
	generate, read := writableUpdateID(t)
	if err := generate(itemThingFile); err != nil {
		t.Fatalf("a writable Update id stops the generator: %v", err)
	}
	got, err := read("ItemThing")
	if err != nil {
		t.Fatalf("the kind has no manifest: %v", err)
	}
	if want := `{"path":"items[].id","omit":"computed"}`; !strings.Contains(got, want) {
		t.Errorf("the manifest lacks %s", want)
	}
	golden, err := os.ReadFile(filepath.Join("testdata", "golden", "manifests", "ItemThing.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got != string(golden) {
		t.Errorf("the manifest differs from the one of the read-only id:\n%s", got)
	}
}

// Without the key the id is a field that the CR could hold but does not, and the format has no word
// for it: the run succeeds, and the kind has no manifest.
func TestItemIDOfAnUnkeptListHasNoManifest(t *testing.T) {
	t.Parallel()
	generate, read := writableUpdateID(t)
	if err := generate("resource: ItemThing\nmode: existing\nvalidators: {inferred: true}\n"); err != nil {
		t.Fatalf("a writable Update id stops the generator: %v", err)
	}
	if got, err := read("ItemThing"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a list without keepItemIDs has a manifest (%v):\n%s", err, got)
	}
}
