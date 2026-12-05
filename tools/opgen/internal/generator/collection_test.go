package generator

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The synthetic BulkThing is a collection kind: a set of things that one custom resource manages
// with the bulk calls of its API. It has no resource of the contract, and its input is
// collection.yaml.

func collectionPath(root string) string {
	return filepath.Join(root, kindsDir, "bulkthing", collectionFileName)
}

// generateCollection writes a changed collection.yaml and generates.
func generateCollection(t *testing.T, change func(string) string) error {
	t.Helper()
	root, input := syntheticRoot(t)
	data, err := os.ReadFile(collectionPath(root))
	if err != nil {
		t.Fatal(err)
	}
	changed := change(string(data))
	if changed == string(data) {
		t.Fatal("the change did not change the file")
	}
	if err := os.WriteFile(collectionPath(root), []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	return generateFromInput(input, root, root)
}

func TestCollectionRendersTheTypesTheControllerAndTheSample(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	types := readGenerated(t, root, "api/coralogix/v1alpha1/bulkthing_types.go")
	for _, want := range []string{
		"// +kubebuilder:validation:MinItems=1",
		"// +kubebuilder:validation:MaxItems=20",
		"// +listMapKey=key",
		"Spec ThingSpec `json:\"spec\"`",
		"ManagedByOldOperator bool `json:\"managedByOldOperator,omitempty\"`",
		"// Deprecated: no longer set or read.",
		"func (in *BulkThing) HasIDInStatus() bool",
	} {
		if !strings.Contains(types, want) {
			t.Errorf("the types lack %q", want)
		}
	}
	controller := readGenerated(t, root, controllerDir+"/bulkthing_controller.go")
	for _, want := range []string{
		"bulkcollection.New(bulkcollection.Config[*coralogixv1alpha1.BulkThing, bulkthingsservice.ThingToCreate, bulkthingsservice.ThingToReplace]{",
		"Finalizer: \"bulk-thing.coralogix.com/finalizer\"",
		"MaxItems:  20",
		"b.r.Client.BulkThingsServiceBulkCreateThings(ctx).BulkCreateThingsRequest(request).Execute()",
		"bulkcollection.Int(failed.Index)",
		"Skipped:  response.SkippedIds",
		"b.r.Client.BulkThingsServiceDeleteBulkThing(ctx, id).Execute()",
		"created, err := b.r.createItem(ctx, logr.FromContextOrDiscard(ctx), cr, item)",
		"return b.r.replaceItem(ctx, logr.FromContextOrDiscard(ctx), cr, item, id)",
	} {
		if !strings.Contains(controller, want) {
			t.Errorf("the controller lacks %q", want)
		}
	}
	// A request body never reaches a log.
	for _, banned := range []string{"log.", "Info(", "Error("} {
		if strings.Contains(controller, banned) {
			t.Errorf("the controller must not log: found %q", banned)
		}
	}
	sample := readGenerated(t, root, "config/samples/v1alpha1/generated/bulkthing.yaml")
	if !strings.Contains(sample, "name: bulk-thing-sample-first") || strings.Contains(sample, "@{run}") {
		t.Errorf("the sample must replace @{run}:\n%s", sample)
	}
	e2e := readGenerated(t, root, e2eDir+"/bulkthing_generated_test.go")
	for _, want := range []string{
		`Describe("BulkThing (generated)", Ordered`,
		"apiClient.BulkThingsServiceGetBulkThing(ctx, id).Execute()",
		`[]string{"thing", "name"}`,
		"apiClient.BulkThingsServiceDeleteBulkThing(ctx, id).Execute()",
		"decoder.DisallowUnknownFields()",
	} {
		if !strings.Contains(e2e, want) {
			t.Errorf("the e2e test lacks %q", want)
		}
	}
	registry := readGenerated(t, root, controllerDir+"/generated_registry.go")
	if !strings.Contains(registry, "Client:    clientSet.BulkThings(),") || !strings.Contains(registry, "ClientSet: clientSet,") {
		t.Errorf("the registry does not set up the controller:\n%s", registry)
	}
	if !strings.Contains(readGenerated(t, root, "internal/utils/generated_kinds.go"), `"BulkThing"`) {
		t.Error("the kind constant is missing")
	}
	// The kind is in every block that lists the kinds.
	if !strings.Contains(readGenerated(t, root, "config/crd/kustomization.yaml"), "bases/coralogix.com_bulkthings.yaml") {
		t.Error("the CRD kustomization lacks the kind")
	}
	if !strings.Contains(readGenerated(t, root, "tools/opgen/versions.yaml"), "BulkThing:") {
		t.Error("versions.yaml lacks the kind")
	}
	// A collection has no live coverage spec: its items are the specs of another kind, which has them.
	if shards := readGenerated(t, root, e2eDir+"/coverage-shards.yaml"); strings.Contains(shards, "bulkthing") {
		t.Errorf("a collection has no coverage steps:\n%s", shards)
	}
}

// Without delete.single the API has no delete of one object: the engine keeps the key of an id
// that the bulk Delete left out and says so, and the e2e backstop gives up.
func TestCollectionWithoutASingleDelete(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	data, err := os.ReadFile(collectionPath(root))
	if err != nil {
		t.Fatal(err)
	}
	without := strings.Replace(string(data), "  single: BulkThingsServiceDeleteBulkThing\n", "", 1)
	if without == string(data) {
		t.Fatal("the file has no delete.single")
	}
	if err := os.WriteFile(collectionPath(root), []byte(without), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	controller := readGenerated(t, root, controllerDir+"/bulkthing_controller.go")
	if !strings.Contains(controller, "return nil, bulkcollection.ErrNoSingleDelete") || strings.Contains(controller, "DeleteBulkThing") {
		t.Errorf("DeleteOne must report that the API has no single delete:\n%s", controller)
	}
	if strings.Contains(readGenerated(t, root, e2eDir+"/bulkthing_generated_test.go"), "DeleteBulkThing") {
		t.Error("the e2e backstop must not call a delete that the file does not name")
	}
}

// An item spec of another API version is imported, and one of the same version is not.
func TestCollectionImportsTheItemSpecOfAnotherVersion(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	data, err := os.ReadFile(collectionPath(root))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(collectionPath(root), []byte(strings.Replace(string(data), "spec: {kind: Thing, version: v1alpha1}", "spec: {kind: Thing, version: v1beta1}", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	// The generator checks the file and the SDK; the type of the other package is the build's to check.
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	types := readGenerated(t, root, "api/coralogix/v1alpha1/bulkthing_types.go")
	if !strings.Contains(types, `coralogixv1beta1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1"`) || !strings.Contains(types, "Spec coralogixv1beta1.ThingSpec `json:\"spec\"`") {
		t.Errorf("the types do not import the item spec:\n%s", types)
	}
}

func TestCollectionFileErrors(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		change func(string) string
		code   string
		want   string
	}{
		"noun with a space": {func(s string) string { return strings.Replace(s, "noun: thing", "noun: big thing", 1) }, codeCollectionInvalid, "one lower-case word"},
		"items bounds":      {func(s string) string { return strings.Replace(s, "max: 20", "max: 0", 1) }, codeCollectionInvalid, "1 <= min <= max"},
		"item version": {func(s string) string {
			return strings.Replace(s, "kind: Thing, version: v1alpha1}", "kind: Thing, version: one}", 1)
		}, codeCollectionInvalid, "not a Kubernetes API version"},
		"field name": {func(s string) string { return strings.Replace(s, "field: things", "field: Things", 1) }, codeCollectionInvalid,
			"not a lower camel case name"},
		"ignored field twice": {func(s string) string { return strings.Replace(s, "  managedByOldOperator:", "  state:", 1) }, codeCollectionInvalid, "already has state"},
		"ignored without doc": {func(s string) string {
			return strings.Replace(s, "    doc: |\n      Deprecated: no longer set or read. An old operator set it, and a stored object may still\n      hold it. It has no effect.\n", "    doc: \"\"\n", 1)
		}, codeCollectionInvalid, "say why the field has no effect"},
		"fixture above max":   {func(s string) string { return strings.Replace(s, "max: 20", "max: 1", 1) }, codeCollectionInvalid, "items.max is 1"},
		"no room for removal": {func(s string) string { return strings.Replace(s, "min: 1", "min: 2", 1) }, codeCollectionInvalid, "removes one item"},
		"missing operation": {func(s string) string {
			return strings.Replace(s, "  operation: BulkThingsServiceBulkCreateThings\n", "", 1)
		}, codeCollectionInvalid, "create.operation: a value is required"},
		"too few items": {func(s string) string {
			return strings.Replace(s, "    - key: second-thing\n      spec: {name: \"@{run}-second\", kind: advanced, description: the second thing}\n", "", 1)
		}, codeCollectionInvalid, "at least two items"},
		"update field not a string": {func(s string) string { return strings.Replace(s, "spec: {name: \"@{run}-first\"", "spec: {name: 3", 1) }, codeCollectionInvalid, "must be a string"},
		"generated finalizer":       {func(s string) string { return "finalizer: bulk-thing.coralogix.com/finalizer\n" + s }, codeCollectionInvalid, "the value is the generated finalizer"},
		"unknown key":               {func(s string) string { return s + "extra: 1\n" }, codeCollectionInvalid, "extra"},
		"remote path":               {func(s string) string { return strings.Replace(s, "remote: thing.name", "remote: .thing", 1) }, codeCollectionInvalid, "JSON path"},
		"unknown operation": {func(s string) string {
			return strings.Replace(s, "operation: BulkThingsServiceBulkCreateThings", "operation: BulkThingsServiceBulkMakeThings", 1)
		}, codeCollectionSDK, "has no method BulkThingsServiceBulkMakeThings"},
		"request without the list": {func(s string) string { return strings.Replace(s, "items: ThingsToCreate", "items: Things", 1) }, codeCollectionSDK, "has no field Things"},
		"item of another type":     {func(s string) string { return strings.Replace(s, "item: ThingToCreate", "item: ThingToReplace", 1) }, codeCollectionSDK, "holds ThingToCreate, not ThingToReplace"},
		"failure index not a number": {func(s string) string {
			return strings.Replace(s, "failed: {list: FailedToCreate, index: Index, reason: Reason}", "failed: {list: FailedToCreate, index: Reason, reason: Reason}", 1)
		}, codeCollectionSDK, "want an int, int32 or int64"},
		"skipped is not a list of strings": {func(s string) string { return strings.Replace(s, "skipped: SkippedIds", "skipped: Things", 1) }, codeCollectionSDK, "want []string"},
		"wrong accessor":                   {func(s string) string { return strings.Replace(s, "accessor: BulkThings", "accessor: Thingies", 1) }, codeCollectionSDK, "ClientSet has no method Thingies"},
		"unknown package": {func(s string) string {
			return strings.Replace(s, "package: bulk_things_service", "package: nothing_service", 1)
		}, "", ""},
		"single delete takes no id": {func(s string) string {
			return strings.Replace(s, "single: BulkThingsServiceDeleteBulkThing", "single: BulkThingsServiceBulkDeleteThings", 1)
		}, codeCollectionSDK, "must take a context and the id as a string"},
	} {
		t.Run(name, func(t *testing.T) {
			err := generateCollection(t, tc.change)
			if err == nil {
				t.Fatal("want an error")
			}
			if tc.code == "" {
				return // the package is not in the SDK: any error stops the run
			}
			wantCode(t, err, tc.code)
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want %q in:\n%v", tc.want, err)
			}
		})
	}
}

func TestCollectionNeedsItsFile(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := os.Remove(collectionPath(root)); err != nil {
		t.Fatal(err)
	}
	wantCode(t, generateFromInput(input, root, root), codeCollectionInvalid)
}

func TestCollectionEntryHasNoResource(t *testing.T) {
	t.Parallel()
	root, _ := syntheticRoot(t)
	for list, want := range map[string]string{
		"kinds:\n  - {kind: BulkThing, collection: true, resource: Thing}\n": "has no resource of the contract",
		"kinds:\n  - {kind: Thing}\n":                                        "has no resource",
	} {
		if err := os.WriteFile(filepath.Join(root, kindsFile), []byte(list), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := readKinds(root); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: want %q, got %v", list, want, err)
		}
	}
}

// A generated file of a collection that is no longer listed is removed. A handwritten hook file stays.
func TestCollectionFilesLeaveWithTheKind(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	hooks := filepath.Join(root, controllerDir, "bulkthing_hooks.go")
	if err := os.WriteFile(hooks, []byte("package v1alpha1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, kindsFile), []byte("kinds:\n  - {kind: Thing, resource: Thing}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(root, kindsDir))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "thing" {
			if err := os.RemoveAll(filepath.Join(root, kindsDir, e.Name())); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"api/coralogix/v1alpha1/bulkthing_types.go", controllerDir + "/bulkthing_controller.go", e2eDir + "/bulkthing_generated_test.go", "config/samples/v1alpha1/generated/bulkthing.yaml"} {
		if _, err := os.Stat(filepath.Join(root, rel)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s of the removed collection is still there: %v", rel, err)
		}
	}
	if _, err := os.Stat(hooks); err != nil {
		t.Errorf("the handwritten hook file is gone: %v", err)
	}
}
