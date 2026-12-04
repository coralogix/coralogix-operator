package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

const itemThingFile = "resource: ItemThing\nmode: existing\nvalidators: {inferred: true}\nkeepItemIDs:\n  lists:\n    - {list: items, id: id, matchBy: [label.key, label.value]}\n"

// validateKindFixture is renderNamedKindFixture up to the check, and it returns the error of the
// generator instead of failing the test.
func validateKindFixture(t *testing.T, resource, contract, override string) error {
	t.Helper()
	file, err := overrides.Parse([]byte(override))
	if err != nil {
		return err
	}
	entry := kindEntry{Kind: resource, Resource: resource}
	doc, err := (&documents{raw: []byte(contract)}).forKind(entry, file)
	if err != nil {
		t.Fatal(err)
	}
	_, err = validate(doc, entry, source.SDKModule, operatorModule, &e2eFile{}, file)
	return err
}

// keepItemIDs makes Update read the stored resource and write the stored ids into the items that
// have none. The CR has no field for the id, and Create never sends it.
func TestKeepItemIDsReadsTheStoredIDsInUpdate(t *testing.T) {
	t.Parallel()
	files, err := renderNamedKindFixture(t, "ItemThing", syntheticContract(t), itemThingFile)
	if err != nil {
		t.Fatal(err)
	}
	controller := string(files["internal/controller/coralogix/v1alpha1/itemthing_controller.go"])
	for _, want := range []string{
		"\"github.com/coralogix/coralogix-operator/v2/internal/itemids\"",
		"if err := r.keepItemIDs(ctx, id, body); err != nil {",
		"r.Client.ItemThingsServiceGetItemThing(ctx, id).Execute()",
		"{List: \"items\", ID: \"id\", MatchBy: []string{\"label.key\", \"label.value\"}},",
		"itemids.Needed(body, \"\", rules)",
		"itemids.Keep(body, \"\", stored, \"\", rules)",
		"coralogixreconciler.ErrRemoteResourceGone",
	} {
		if !strings.Contains(controller, want) {
			t.Errorf("the controller lacks %q", want)
		}
	}
	// The call comes after the body is built and before the API Update.
	build, keep, update := strings.Index(controller, "cr.UpdateRequest("), strings.Index(controller, "r.keepItemIDs(ctx, id, body)"), strings.Index(controller, "ItemThingsServiceUpdateItemThing(")
	if build < 0 || keep < build || update < keep {
		t.Errorf("order: build %d, keep %d, update %d", build, keep, update)
	}
	types := string(files["api/coralogix/v1alpha1/itemthing_types.go"])
	if strings.Contains(types, "Id ") && strings.Contains(types, "`json:\"id") && strings.Contains(types[strings.Index(types, "type ItemThingItem struct"):], "json:\"id") {
		t.Error("the item of the CR has an id field")
	}
	// A kind without the key makes no extra call.
	plain, err := renderNamedKindFixture(t, "ItemThing", syntheticContract(t), "resource: ItemThing\nmode: existing\nvalidators: {inferred: true}\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := string(plain["internal/controller/coralogix/v1alpha1/itemthing_controller.go"]); strings.Contains(got, "keepItemIDs") || strings.Contains(got, "itemids") {
		t.Error("a kind without the key calls keepItemIDs")
	}
}

// A path that the contract does not have would do nothing at run time, so the run stops.
func TestKeepItemIDsChecksThePathsAgainstTheContract(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		line string
		want string
	}{
		"a list that is not a field":     {"{list: nothing, id: id, matchBy: [label.key]}", "not a field that the Update body sends"},
		"a property that is not a list":  {"{list: name, id: id, matchBy: [label.key]}", "is not a list of objects"},
		"an id that is not a property":   {"{list: items, id: ident, matchBy: [label.key]}", "is not a string property"},
		"a match path that is an object": {"{list: items, id: id, matchBy: [label]}", "is not a scalar property"},
		"a match path that is missing":   {"{list: items, id: id, matchBy: [label.nothing]}", "is not a scalar property"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			override := "resource: ItemThing\nmode: existing\nvalidators: {inferred: true}\nkeepItemIDs:\n  lists:\n    - " + c.line + "\n"
			err := validateKindFixture(t, "ItemThing", syntheticContract(t), override)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
		})
	}
}

// The key needs a kind with an id in its status: a singleton has none to read the resource by.
func TestKeepItemIDsNeedsAnIDKind(t *testing.T) {
	t.Parallel()
	base, err := os.ReadFile(filepath.Join("testdata", "root", "tools", "opgen", "kinds", "settingthing", "behavior-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	override := string(base) + "keepItemIDs:\n  lists:\n    - {list: items, id: id, matchBy: [name]}\n"
	err = validateKindFixture(t, "SettingThing", syntheticContract(t), override)
	if err == nil || !strings.Contains(err.Error(), "needs it") {
		t.Fatalf("err = %v, want the key to be refused for a singleton", err)
	}
}

func TestKeepItemIDsKeyIsChecked(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ body, want string }{
		"no lists":          {"keepItemIDs: {storedAt: thing}\n", "name a list"},
		"a bad list path":   {"keepItemIDs:\n  lists:\n    - {list: 'a..b', id: id, matchBy: [x]}\n", "not a property path"},
		"no matchBy":        {"keepItemIDs:\n  lists:\n    - {list: items, id: id}\n", "matchBy"},
		"a list twice":      {"keepItemIDs:\n  lists:\n    - {list: items, id: id, matchBy: [x]}\n    - {list: items, id: id, matchBy: [y]}\n", "listed twice"},
		"a bad id":          {"keepItemIDs:\n  lists:\n    - {list: items, id: 'a.b', matchBy: [x]}\n", "not a property name"},
		"a bad storedAt":    {"keepItemIDs:\n  storedAt: 'a b'\n  lists:\n    - {list: items, id: id, matchBy: [x]}\n", "storedAt"},
		"an unknown option": {"keepItemIDs:\n  lists:\n    - {list: items, id: id, matchBy: [x], other: 1}\n", "other"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := overrides.Parse([]byte("resource: ItemThing\nmode: existing\nvalidators: {inferred: true}\n" + c.body))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
		})
	}
}

// With api.requestWrapper the Update body is the wrapper, and the list paths of the key are relative
// to the resource inside it. The generated code names the wrapper property, so Needed and Keep look
// for the lists inside the resource of the request and not in the outer request.
func TestKeepItemIDsLooksInsideTheRequestWrapper(t *testing.T) {
	t.Parallel()
	base, err := os.ReadFile(filepath.Join("testdata", "root", "tools", "opgen", "kinds", "secretthing", "behavior-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	override := string(base) + "keepItemIDs:\n  lists:\n    - {list: settings.fields, id: fieldName, matchBy: [value]}\n"
	files, err := renderNamedKindFixture(t, "SecretThing", syntheticContract(t), override)
	if err != nil {
		t.Fatal(err)
	}
	method := functionBody(t, string(files["internal/controller/coralogix/v1alpha1/secretthing_controller.go"]), ") keepItemIDs")
	for _, want := range []string{
		`{List: "settings.fields", ID: "fieldName", MatchBy: []string{"value"}},`,
		`itemids.Needed(body, "item", rules)`,
		`itemids.Keep(body, "item", stored, "", rules)`,
	} {
		if !strings.Contains(method, want) {
			t.Errorf("the method lacks %q:\n%s", want, method)
		}
	}
}

// A kind whose API answers a Get of a deleted resource with another status than 404 (e2e.yaml gone)
// reads that answer in the Get of keepItemIDs too: Update then returns ErrRemoteResourceGone for it, so
// the shared reconciler removes status.id and creates the resource again. Without the key only a 404 counts.
func TestKeepItemIDsReadsTheGoneAnswer(t *testing.T) {
	t.Parallel()
	render := func(e2e *e2eFile) string {
		t.Helper()
		file, err := overrides.Parse([]byte(itemThingFile))
		if err != nil {
			t.Fatal(err)
		}
		entry := kindEntry{Kind: "ItemThing", Resource: "ItemThing"}
		doc, err := (&documents{raw: []byte(syntheticContract(t))}).forKind(entry, file)
		if err != nil {
			t.Fatal(err)
		}
		v, err := validate(doc, entry, source.SDKModule, operatorModule, e2e, file)
		if err != nil {
			t.Fatal(err)
		}
		files, _, err := renderOne(v, operatorModule)
		if err != nil {
			t.Fatal(err)
		}
		return functionBody(t, string(files["internal/controller/coralogix/v1alpha1/itemthing_controller.go"]), ") keepItemIDs")
	}

	withGone := render(&e2eFile{Gone: &e2eGone{Status: 400, Message: "not found"}})
	if !strings.Contains(withGone, "if itemThingGone(apiErr) {") || strings.Contains(withGone, "cxsdk.IsNotFound(apiErr)") {
		t.Errorf("keepItemIDs does not read the gone answer:\n%s", withGone)
	}
	if !strings.Contains(withGone, "coralogixreconciler.ErrRemoteResourceGone") {
		t.Error("keepItemIDs must return ErrRemoteResourceGone for the gone answer")
	}
	plain := render(&e2eFile{})
	if !strings.Contains(plain, "if cxsdk.IsNotFound(apiErr) {") || strings.Contains(plain, "Gone(apiErr)") {
		t.Errorf("a kind with no gone key must read only a 404:\n%s", plain)
	}
}
