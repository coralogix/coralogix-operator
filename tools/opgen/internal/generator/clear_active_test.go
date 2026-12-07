package generator

import (
	"strings"
	"testing"
)

const thingE2EBase = "values:\n  destinations: [https://example.com]\nsubstitutions:\n  sample-tags: '@{uuid}'\n"

// The API keeps one resource per team and an earlier run may have left it, so each Describe finds
// the active resource before it starts. It deletes the resource only when its name has the prefix
// of the names of the tests and the team is declared disposable, and stops the test with a message
// that names any other resource. The kind runs one spec at a time, and a team that holds none (404)
// is a success.
func TestClearActiveStartsBothDescribesFromATeamWithNone(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	writeThingE2E(t, root, thingE2EBase+"clearActive:\n  operation: ThingsServiceGetActiveThing\n  id: Thing.Id\n  name: Thing.Name\n  ownedPrefix: e2e-thing\n")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	e2e := readGenerated(t, root, "tests/e2e/thing_generated_test.go")
	if got := strings.Count(e2e, "clearThingGenerated(ctx, apiClient)\n"); got != 2 {
		t.Errorf("both Describes must start from a clean team, got %d:\n%s", got, e2e)
	}
	if got := strings.Count(e2e, ", Serial"); got != 2 {
		t.Errorf("both Describes must be serial, got %d", got)
	}
	helper := e2e[strings.Index(e2e, "func clearThingGenerated"):]
	helper = helper[:strings.Index(helper, "\n}\n")]
	for _, want := range []string{
		"apiClient.ThingsServiceGetActiveThing(ctx).Execute()",
		"cxsdk.IsNotFound(apiErr)",
		"id := active.Thing.Id",
		"reflect.Indirect(reflect.ValueOf(active.Thing.Name))",
		// A Thing that the tests did not create stops the test, and is never deleted.
		`if !strings.HasPrefix(name, "e2e-thing") {`,
		"The test never deletes it: delete it by hand",
		// The tests delete a Thing of their own only in a team that exists for the tests.
		`if os.Getenv("E2E_DISPOSABLE_TEAM") == "" {`,
		"set E2E_DISPOSABLE_TEAM=true",
		"ThingsServiceDeleteThing(ctx, id).Execute()",
	} {
		if !strings.Contains(helper, want) {
			t.Errorf("the clean start lacks %q:\n%s", want, helper)
		}
	}
}

// Without an ownedPrefix the prefix is the one of the names that the tests give their custom
// resources, so the two cannot drift apart.
func TestClearActiveOwnsTheNamesOfTheTestsByDefault(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	writeThingE2E(t, root, thingE2EBase+"clearActive:\n  operation: ThingsServiceGetActiveThing\n  id: Thing.Id\n  name: Thing.Name\n")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	e2e := readGenerated(t, root, "tests/e2e/thing_generated_test.go")
	if !strings.Contains(e2e, `if !strings.HasPrefix(name, "e2e-thing") {`) || !strings.Contains(e2e, `uniqueName("e2e-thing")`) {
		t.Errorf("the default prefix is not the prefix of the test names:\n%s", e2e)
	}
}

// A kind without the key is unchanged: no helper and no call.
func TestWithoutClearActiveThereIsNoCleanStart(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	writeThingE2E(t, root, thingE2EBase)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	if e2e := readGenerated(t, root, "tests/e2e/thing_generated_test.go"); strings.Contains(e2e, "clearThingGenerated") {
		t.Errorf("a kind without clearActive has a clean start:\n%s", e2e)
	}
}

func TestClearActiveChecksItsNames(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ file, want string }{
		"an operation that is no name": {"clearActive:\n  operation: 'Get Active'\n  id: Thing.Id\n", "is not the name of an SDK method"},
		"no id":                        {"clearActive:\n  operation: GetActiveThing\n  name: Thing.Name\n  ownedPrefix: e2e-thing\n", "names no field of the response"},
		"an id that is no field path":  {"clearActive:\n  operation: GetActiveThing\n  id: Thing..Id\n  name: Thing.Name\n  ownedPrefix: e2e-thing\n", "is not a Go field path"},
		"no name":                      {"clearActive:\n  operation: GetActiveThing\n  id: Thing.Id\n  ownedPrefix: e2e-thing\n", "names no field of the response"},
		"a prefix with blanks":         {"clearActive:\n  operation: GetActiveThing\n  id: Thing.Id\n  name: Thing.Name\n  ownedPrefix: ' e2e-thing'\n", "ownedPrefix has blanks"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root, input := syntheticRoot(t)
			writeThingE2E(t, root, thingE2EBase+test.file)
			if err := generateFromInput(input, root, root); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("want an error with %q, got %v", test.want, err)
			}
		})
	}
}

// A kind whose Delete has no id in its path has nothing to delete by the active id.
func TestClearActiveNeedsAStringIDInThePathOfDelete(t *testing.T) {
	t.Parallel()
	err := clearActiveStart(&kindData{IDQuerySetter: "Id"}, &e2eFile{ClearActive: &clearActive{Operation: "GetActiveThing", ID: "Thing.Id", Name: "Thing.Name", OwnedPrefix: "e2e-thing"}})
	if err == nil || !strings.Contains(err.Error(), "needs a string id in the path of Delete") {
		t.Fatalf("want an error about the id of Delete, got %v", err)
	}
}
