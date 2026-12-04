package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// The golden ThingTags is a new overwrite resource whose items the server owns: the id of a tag is
// the server's. The CR has no id, Update reads the list with Get and sends each tag with the id at
// its position, and Delete makes no call, because the API cannot remove a tag.
func TestServerOwnedFieldComesFromGet(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	types := readGenerated(t, root, apiDir+"/thingtags_types.go")
	if strings.Contains(types, "Id ") || strings.Contains(types, `json:"id"`) {
		t.Errorf("the CR must have no id:\n%s", types)
	}
	convert := readGenerated(t, root, apiDir+"/thingtags_convert.go")
	if strings.Contains(convert, "out.Id") {
		t.Error("the conversion must leave the server-owned field to the controller")
	}
	controller := readGenerated(t, root, controllerDir+"/thingtags_controller.go")
	for _, want := range []string{
		"r.Client.ThingTagsServiceGetThingTags(ctx).Execute()",
		"len(body.TagUpdates) > len(current.Tags)",
		"body.TagUpdates[i].Id = current.Tags[i].Id",
		"UpdateThingTagsRequest(*body).Execute()",
	} {
		if !strings.Contains(controller, want) {
			t.Errorf("the controller lacks %q", want)
		}
	}
	// Get comes before the write, and Delete makes no call.
	if strings.Index(controller, "ThingTagsServiceGetThingTags") > strings.Index(controller, "ThingTagsServiceUpdateThingTags") {
		t.Error("Update must read the list before it writes")
	}
	deletion := controller[strings.Index(controller, "HandleDeletion"):strings.Index(controller, "SetupWithManager")]
	if strings.Contains(deletion, "r.Client.") {
		t.Errorf("Delete must make no call:\n%s", deletion)
	}
	e2e := readGenerated(t, root, e2eDir+"/thingtags_generated_test.go")
	for _, want := range []string{
		"restoreThingTagsGenerated(ctx, apiClient, items)", // the test writes the first names back
		"out.AdditionalProperties = nil",
		"deletes the ThingTags and leaves the items",
	} {
		if !strings.Contains(e2e, want) {
			t.Errorf("the e2e test lacks %q", want)
		}
	}
	if strings.Contains(e2e, "removeThingTagsGenerated") {
		t.Error("the e2e test must not write the list empty: the API cannot remove a tag")
	}
}

// serverOwned needs an overwrite resource, a field of an item, and no other key. A new kind may
// state the operations and the write name of an overwrite resource, and nothing else of api.
func TestServerOwnedKeyRules(t *testing.T) {
	t.Parallel()
	const head = "resource: GetThingTagsResponse\nmode: new\n"
	const api = "api:\n  overwrite: {writeReturnsResource: true}\n  operations:\n    create: ThingTagsService_UpdateThingTags\n    get: ThingTagsService_GetThingTags\n    update: ThingTagsService_UpdateThingTags\n    delete: ThingTagsService_UpdateThingTags\n"
	for name, tc := range map[string]struct {
		file string
		want string // "" means the file is valid
	}{
		"valid":                        {head + api + "types:\n  GetThingTagsResponse:\n    fields:\n      tags: {requestAs: tagUpdates}\n  ThingTag:\n    fields:\n      id: {serverOwned: true}\n", ""},
		"no overwrite":                 {head + "types:\n  ThingTag:\n    fields:\n      id: {serverOwned: true}\n", "api.overwrite"},
		"a field of the resource":      {head + api + "types:\n  GetThingTagsResponse:\n    fields:\n      tags: {serverOwned: true}\n", "not to a field of the resource"},
		"another key":                  {head + api + "types:\n  ThingTag:\n    fields:\n      id: {serverOwned: true, description: x}\n", "cannot set another key"},
		"operations without overwrite": {head + "api:\n  operations:\n    create: A\n    get: B\n    update: A\n    delete: A\n", "a new kind follows the contract"},
		"another api key":              {head + api + "  serverSetID: true\n", "a new kind follows the contract"},
		"requestAs without overwrite":  {head + "types:\n  GetThingTagsResponse:\n    fields:\n      tags: {requestAs: tagUpdates}\n", "a new kind follows the contract"},
		"requestAs with a path":        {head + api + "types:\n  GetThingTagsResponse:\n    fields:\n      tags: {requestAs: a.b}\n", "a new kind follows the contract"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := overrides.Parse([]byte(tc.file))
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("want a valid file, got %v", err)
			case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
				t.Fatalf("want an error with %q, got %v", tc.want, err)
			}
		})
	}
}

// Get marks the id of a tag readOnly and the write requires it: the server owns it. A kind file
// without the serverOwned line would build a CR that asks for the id, and a Delete that sends an
// empty list, so the run stops and names the line to add.
func TestUndeclaredServerOwnedFieldStopsTheRun(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	file := filepath.Join(root, "tools", "opgen", "kinds", "thingtags", "behavior-overrides.yaml")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	without := replaceOnce(t, string(raw), "  ThingTag:\n    fields:\n      id: {serverOwned: true}\n", "")
	// The synthetic kind has a top-level string next to the list. Without the serverOwned line,
	// opgen does not state that Delete makes no call, so the file states it to reach the check.
	without = replaceOnce(t, without, "overwrite: {writeReturnsResource: true}", "overwrite: {writeReturnsResource: true, deleteMakesNoCall: true}")
	if err := os.WriteFile(file, []byte(without), 0o644); err != nil {
		t.Fatal(err)
	}
	err = generateFromInput(input, root, root)
	wantCode(t, err, "SERVER_OWNED_FIELD_UNDECLARED")
	if !strings.Contains(err.Error(), "types.ThingTag.fields.id: {serverOwned: true}") {
		t.Errorf("the error does not name the line to add:\n%v", err)
	}
}
