package generator

import (
	"os"
	"path/filepath"
	"testing"
)

// A new kind needs only its kinds.yaml line: it has no kinds/<kind> directory, so no overrides
// file. Its CR can still leave out a field of the API, such as the id of a list item that only
// the stored resource holds. The manifest then says why it cannot show the field, and the check
// does not stop on a missing overrides file.
func TestKindWithoutOverridesFileLeavesOutAField(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	openAPIPath := filepath.Join(dir, "openapi.yaml")
	// As in the case settings API: Update sends the id of an item to keep it, and Create has no id.
	contract := replaceOnce(t, syntheticContract(t),
		"      required: [label]\n      properties:\n        id: {type: string, readOnly: true}\n",
		"      required: [label]\n      properties:\n        id: {type: string, x-coralogix-presence: true}\n")
	if err := os.WriteFile(openAPIPath, []byte(contract), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Check(CheckOptions{Resource: "ItemThing", OpenAPIPath: openAPIPath}); err != nil {
		t.Fatal(err)
	}
}
