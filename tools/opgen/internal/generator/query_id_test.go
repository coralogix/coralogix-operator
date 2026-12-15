package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// The synthetic QueryIDThing has one resource per team. Get and Delete take the id in an optional
// query parameter of the Create path, and Update takes it in the body. The response holds the
// entries as a map from an id that the server makes, and the requests send a list.
const queryIDOverrides = `resource: QueryIdThing
mode: existing
validators:
  inferred: true
api:
  operations:
    create: QueryIdThingsService_CreateQueryIdThing
    get: QueryIdThingsService_GetQueryIdThing
    update: QueryIdThingsService_ReplaceQueryIdThing
    delete: QueryIdThingsService_DeleteQueryIdThing
  serverSetID: true
  updateIDInBody: true
  customMethods: true
`

const queryIDFields = `types:
  QueryIdThing:
    fields:
      id: {readOnly: true}
`

func checkQueryIDThing(t *testing.T, file string) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "behavior-overrides.yaml")
	if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	return Check(CheckOptions{Resource: "QueryIdThing", OpenAPIPath: filepath.Join("testdata", "openapi.yaml"), OverridesPath: path})
}

func reshapeQueryIDThing(t *testing.T, file string, edit func(string) string) (*yaml.Node, error) {
	t.Helper()
	parsed, err := overrides.Parse([]byte(file))
	if err != nil {
		t.Fatal(err)
	}
	contract, err := os.ReadFile(filepath.Join("testdata", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := reshape([]byte(edit(string(contract))), "QueryIdThing", parsed)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	return &doc, nil
}

func identity(s string) string { return s }

// Without the keys, the shared module reads the contract as a singleton, and the entries differ in
// type. With them, opgen gives the module a contract that it accepts.
func TestIDInQueryAndResponseMapGiveTheModelAUsualResource(t *testing.T) {
	t.Parallel()
	if err := checkQueryIDThing(t, queryIDOverrides+queryIDFields); err == nil {
		t.Fatal("without idInQuery and responseMap, the contract must not be eligible")
	}
	full := queryIDOverrides + "  idInQuery: id\n" + queryIDFields + "      entries: {responseMap: true}\n"
	if err := checkQueryIDThing(t, full); err != nil {
		t.Fatalf("with the keys: %v", err)
	}
	// Each key is needed on its own.
	if err := checkQueryIDThing(t, queryIDOverrides+"  idInQuery: id\n"+queryIDFields); err == nil || !strings.Contains(err.Error(), "FIELD_TYPE_INCONSISTENT") {
		t.Fatalf("without responseMap, want FIELD_TYPE_INCONSISTENT, got %v", err)
	}
	if err := checkQueryIDThing(t, queryIDOverrides+queryIDFields+"      entries: {responseMap: true}\n"); err == nil {
		t.Fatal("without idInQuery, the contract must not be eligible")
	}
}

func TestIDInQueryMovesGetAndDeleteToTheItemPath(t *testing.T) {
	t.Parallel()
	doc, err := reshapeQueryIDThing(t, queryIDOverrides+"  idInQuery: id\n"+queryIDFields+"      entries: {responseMap: true}\n", identity)
	if err != nil {
		t.Fatal(err)
	}
	create := mappingPath(doc, "paths", "/query-id-things")
	if mapValue(create, "get") != nil || mapValue(create, "delete") != nil {
		t.Error("Get and Delete must leave the Create path")
	}
	if mapValue(create, "post") == nil || mapValue(create, "put") == nil {
		t.Error("Create and Update stay on the Create path")
	}
	item := mappingPath(doc, "paths", "/query-id-things/{id}")
	for _, method := range []string{"get", "delete"} {
		op := mapValue(item, method)
		if op == nil {
			t.Fatalf("the item path lacks %s", method)
		}
		params := nodeContent(mapValue(op, "parameters"))
		if len(params) != 1 || mapValue(params[0], "in").Value != "path" || mapValue(params[0], "required").Value != "true" || mapValue(params[0], "name").Value != "id" {
			t.Errorf("%s must have the id as a required path parameter", method)
		}
	}
}

func TestResponseMapMakesTheResponseAList(t *testing.T) {
	t.Parallel()
	doc, err := reshapeQueryIDThing(t, queryIDOverrides+"  idInQuery: id\n"+queryIDFields+"      entries: {responseMap: true}\n", identity)
	if err != nil {
		t.Fatal(err)
	}
	entries := mapValue(mapValue(mappingPath(doc, "components", "schemas", "QueryIdThing"), "properties"), "entries")
	if mapValue(entries, "type").Value != "array" || refName(mapValue(entries, "items")) != "QueryIdEntry" {
		t.Errorf("the response entries must be a list of QueryIdEntry")
	}
	if mapValue(entries, "description") == nil {
		t.Error("the description stays")
	}
}

// queryIDCountLimits gives the request lists and the response map of the entries count limits.
func queryIDCountLimits(request, response string) func(string) string {
	return func(s string) string {
		s = strings.ReplaceAll(s, "                entries: {type: array, items: {$ref: '#/components/schemas/QueryIdEntry'}}\n",
			"                entries: {type: array, minItems: 1, maxItems: "+request+", items: {$ref: '#/components/schemas/QueryIdEntry'}}\n")
		return strings.Replace(s, "        entries:\n          type: object\n",
			"        entries:\n          type: object\n          minProperties: 1\n          maxProperties: "+response+"\n", 1)
	}
}

func checkQueryIDThingContract(t *testing.T, file string, edit func(string) string) error {
	t.Helper()
	dir := t.TempDir()
	overridesPath := filepath.Join(dir, "behavior-overrides.yaml")
	if err := os.WriteFile(overridesPath, []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	contract, err := os.ReadFile(filepath.Join("testdata", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	contractPath := filepath.Join(dir, "openapi.yaml")
	if err := os.WriteFile(contractPath, []byte(edit(string(contract))), 0o644); err != nil {
		t.Fatal(err)
	}
	return Check(CheckOptions{Resource: "QueryIdThing", OpenAPIPath: contractPath, OverridesPath: overridesPath})
}

// The response map holds one value for each item of the request list, so its count limits become
// the limits of the list. The same count in all three schemas passes; another count does not.
func TestResponseMapKeepsTheCountLimits(t *testing.T) {
	t.Parallel()
	file := queryIDOverrides + "  idInQuery: id\n" + queryIDFields + "      entries: {responseMap: true}\n"
	doc, err := reshapeQueryIDThing(t, file, queryIDCountLimits("7", "7"))
	if err != nil {
		t.Fatal(err)
	}
	entries := mapValue(mapValue(mappingPath(doc, "components", "schemas", "QueryIdThing"), "properties"), "entries")
	for key, want := range map[string]string{"minItems": "1", "maxItems": "7"} {
		if got := mapValue(entries, key); got == nil || got.Value != want {
			t.Errorf("the response list must have %s %s, got %v", key, want, got)
		}
	}
	for _, key := range []string{"minProperties", "maxProperties"} {
		if mapValue(entries, key) != nil {
			t.Errorf("the response list must not keep %s", key)
		}
	}
	if err := checkQueryIDThingContract(t, file, queryIDCountLimits("7", "7")); err != nil {
		t.Fatalf("the same count limits: %v", err)
	}
	if err := checkQueryIDThingContract(t, file, queryIDCountLimits("7", "8")); err == nil || !strings.Contains(err.Error(), "FIELD_TYPE_INCONSISTENT") {
		t.Fatalf("other count limits: want FIELD_TYPE_INCONSISTENT, got %v", err)
	}
}

func TestIDInQueryAndResponseMapReportWhatTheContractLacks(t *testing.T) {
	t.Parallel()
	file := queryIDOverrides + "  idInQuery: id\n" + queryIDFields + "      entries: {responseMap: true}\n"
	for name, test := range map[string]struct {
		edit func(string) string
		want string
	}{
		"no such query parameter": {func(s string) string {
			return strings.Replace(s, "      operationId: QueryIdThingsService_DeleteQueryIdThing\n      parameters:\n        - {name: id,", "      operationId: QueryIdThingsService_DeleteQueryIdThing\n      parameters:\n        - {name: other,", 1)
		}, "has no query parameter id"},
		"the response is no map": {func(s string) string {
			return strings.Replace(s, "        entries:\n          type: object\n          additionalProperties: {$ref: '#/components/schemas/QueryIdEntry'}\n", "        entries:\n          type: array\n          items: {$ref: '#/components/schemas/QueryIdEntry'}\n", 1)
		}, "not a map of items"},
		"the request is no list": {func(s string) string {
			return strings.Replace(s, "                entries: {type: array, items: {$ref: '#/components/schemas/QueryIdEntry'}}\n", "                entries: {type: string}\n", 1)
		}, "does not send the field as a list"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := reshapeQueryIDThing(t, file, test.edit)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("want an error with %q, got %v", test.want, err)
			}
		})
	}
}

func TestIDInQueryAndResponseMapAreRejectedWhereTheyDoNotApply(t *testing.T) {
	t.Parallel()
	const head = "resource: T\nmode: existing\nvalidators:\n  inferred: true\n"
	const ops = "api:\n  operations: {create: C, get: G, update: U, delete: D}\n"
	for name, test := range map[string]struct{ file, want string }{
		"no operations":        {head + "api:\n  idInQuery: id\n", "needs api.operations"},
		"no delete operation":  {head + "api:\n  operations: {create: C, get: G, update: U}\n  idInQuery: id\n  updateIDInBody: true\n  customMethods: true\n", "api.operations needs create, get, update, and delete"},
		"no id in the body":    {head + ops + "  idInQuery: id\n", "set updateIDInBody and customMethods"},
		"no custom methods":    {head + ops + "  idInQuery: id\n  updateIDInBody: true\n", "set updateIDInBody and customMethods"},
		"get at its own path":  {head + ops + "  idInQuery: id\n  updateIDInBody: true\n  customMethods: true\n  getAtOwnPath: true\n", "cannot go with"},
		"batch get":            {head + ops + "  idInQuery: id\n  updateIDInBody: true\n  customMethods: true\n  getByIDs: ids\n", "cannot go with"},
		"a new kind":           {"resource: T\nmode: new\napi:\n  idInQuery: id\n", "mode new sets no api key"},
		"a new kind response":  {"resource: T\nmode: new\ntypes:\n  T:\n    fields:\n      a: {responseMap: true}\n", "a new kind follows the contract"},
		"a nested response":    {head + "types:\n  Other:\n    fields:\n      a: {responseMap: true}\n", "only a top-level field of the resource"},
		"with a reference":     {head + "types:\n  T:\n    fields:\n      a: {responseMap: true, itemName: name}\n", "the line can set only"},
		"with skip":            {head + "types:\n  T:\n    fields:\n      a: {responseMap: true, skip: true}\n", "skip cannot change another property"},
		"a response map alone": {head + "types:\n  T:\n    fields:\n      a: {responseMap: true}\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := overrides.Parse([]byte(test.file))
			switch {
			case test.want == "" && err != nil:
				t.Fatalf("want no error, got %v", err)
			case test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)):
				t.Fatalf("want an error with %q, got %v", test.want, err)
			}
		})
	}
}

// The generated code sets the id with the query setter of the SDK, never as an argument, and reads
// a Get that the API answers with no entries as a missing resource.
func TestIDInQueryGeneratesQuerySetters(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	controller := readGenerated(t, root, controllerDir+"/queryidthing_controller.go")
	for _, want := range []string{
		"r.Client.QueryIdThingsServiceCreateQueryIdThing(ctx)",
		"r.Client.QueryIdThingsServiceReplaceQueryIdThing(ctx)",
		"r.Client.QueryIdThingsServiceDeleteQueryIdThing(ctx).Id(id).Execute()",
	} {
		if !strings.Contains(controller, want) {
			t.Errorf("the controller lacks %q:\n%s", want, controller)
		}
	}
	if strings.Contains(controller, "GetQueryIdThing") {
		t.Error("the controller must not call Get: a resync is one Update")
	}
	e2e := readGenerated(t, root, e2eDir+"/queryidthing_generated_test.go")
	for _, want := range []string{
		"apiClient.QueryIdThingsServiceGetQueryIdThing(g.ctx).Id(g.id).Execute()",
		"queryIDThingGetKept{ctx: ctx, apiClient: apiClient, id: fullID}",
		"apiClient.QueryIdThingsServiceDeleteQueryIdThing(ctx).Execute()", // the clean start
		"func clearQueryIDThingGenerated(",
		"apiClient.QueryIdThingsServiceDeleteQueryIdThing(ctx).Id(id).Execute()",
		"len(got.Thing.Entries) == 0",
		"for _, item := range got.Thing.Entries {",
	} {
		if !strings.Contains(e2e, want) {
			t.Errorf("the e2e test lacks %q:\n%s", want, e2e)
		}
	}
	// The conversion builds the list that the requests send.
	convert := readGenerated(t, root, "api/coralogix/v1alpha1/queryidthing_convert.go")
	if !strings.Contains(convert, "make([]queryidthingsservice.QueryIdEntry") {
		t.Errorf("the requests send the entries as a list:\n%s", convert)
	}
}

func TestDeleteClearsNeedsAnIDInQuery(t *testing.T) {
	t.Parallel()
	file := &e2eFile{DeleteClears: []string{"entries"}}
	err := deleteClears(&kindData{}, nil, file)
	if err == nil || !strings.Contains(err.Error(), "needs api.idInQuery") {
		t.Fatalf("want an error that names api.idInQuery, got %v", err)
	}
}

// update.key finds an item of a list. It fails when update.field is not an item field, or when no
// item has the field, and the error names update.key.
func TestUpdateKeyMustFindAnItemOfAList(t *testing.T) {
	t.Parallel()
	const base = "values:\n  name: sample\n  entries.address: 198.51.100.0/24\n  entries.label: Office\ndeleteClears: [entries]\n"
	for name, test := range map[string]struct{ update, want string }{
		"a top-level field":      {"update:\n  field: name\n  value: changed\n  key: address\n", "e2e.yaml:update.key"},
		"a key that no item has": {"update:\n  field: entries.label\n  value: Office updated\n  key: nokey\n", "e2e.yaml:update.key"},
	} {
		t.Run(name, func(t *testing.T) {
			root, input := syntheticRoot(t)
			if err := os.WriteFile(filepath.Join(root, kindsDir, "queryidthing", "e2e.yaml"), []byte(base+test.update), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := generateFromInput(input, root, root); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("want an error with %q, got %v", test.want, err)
			}
		})
	}
}

// A Delete that clears the settings of the team makes the kind serial without a line, and both
// Describes start from a clean team, and read a 404 of that Delete as a success.
func TestDeleteClearsMakesTheKindSerialAndCleansBothDescribes(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	path := filepath.Join(root, kindsDir, "queryidthing", "e2e.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), "serial: true\n", "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	e2e := readGenerated(t, root, e2eDir+"/queryidthing_generated_test.go")
	if got := strings.Count(e2e, ", Serial"); got != 2 {
		t.Errorf("both Describes must be serial, got %d:\n%s", got, e2e)
	}
	if got := strings.Count(e2e, "clearQueryIDThingGenerated(ctx, apiClient)\n"); got != 2 {
		t.Errorf("both Describes must start from a clean team, got %d:\n%s", got, e2e)
	}
	helper := e2e[strings.Index(e2e, "func clearQueryIDThingGenerated"):]
	helper = helper[:strings.Index(helper, "\n}\n")]
	if !strings.Contains(helper, "!cxsdk.IsNotFound(apiErr)") {
		t.Errorf("the clean start must accept a 404:\n%s", helper)
	}
}
