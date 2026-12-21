package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// reshapeKind reads the operations of the kind from the contract, as forKind does, and reshapes the
// contract.
func reshapeKind(contract []byte, resource string, file *overrides.File) ([]byte, map[string]overrides.InlineParent, error) {
	if err := (&documents{raw: contract}).resolveOperations(kindEntry{Resource: resource}, file); err != nil {
		return nil, nil, err
	}
	return reshape(contract, resource, file)
}

const widgetContract = `openapi: 3.0.3
info: {title: Widgets, version: v1}
paths:
  /widgets:
    post:
      operationId: WidgetsService_CreateWidget
      responses: {'200': {description: ok}}
  /widgets/{id}:
    get:
      operationId: WidgetsService_GetWidget
      responses: {'200': {description: ok}}
    put:
      operationId: WidgetsService_ReplaceWidget
%s      responses: {'200': {description: ok}}
    patch:
      operationId: WidgetsService_UpdateWidget
      responses: {'200': {description: ok}}
    delete:
      operationId: WidgetsService_DeleteWidget
      responses: {'200': {description: ok}}
`

func discoverWidget(t *testing.T, replaceDeprecated string) string {
	t.Helper()
	doc, err := loadDocument([]byte(strings.Replace(widgetContract, "%s", replaceDeprecated, 1)))
	if err != nil {
		t.Fatal(err)
	}
	return discoveredOperations(doc, "Widget").Update
}

// A PUT that the API deprecates next to its new PATCH leaves one current Update, so a kind that pins
// nothing follows the API from the PUT to the PATCH. Two current operations stay ambiguous.
func TestDiscoveryPrefersTheOperationThatIsNotDeprecated(t *testing.T) {
	t.Parallel()
	if got := discoverWidget(t, "      deprecated: true\n"); got != "WidgetsService_UpdateWidget" {
		t.Errorf("Update = %q, want the PATCH", got)
	}
	if got := discoverWidget(t, ""); got != "" {
		t.Errorf("Update = %q, want none for two current operations", got)
	}
}

func checkOverrides(t *testing.T, resource, openAPI, file string) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "behavior-overrides.yaml")
	if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	return Check(CheckOptions{Resource: resource, OpenAPIPath: openAPI, OverridesPath: path})
}

// A pin of the operations that the contract gives by name stops the run, so a pin never stays after
// the contract could give the operation again, and never hides an API that drops the operation.
func TestRedundantOperationPinStopsTheRun(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join("testdata", "root", "tools", "opgen", "kinds", "keything", "behavior-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	const pin = "api:\n  operations:\n    create: KeyThingsService_CreateKeyThing\n    get: KeyThingsService_GetKeyThing\n    update: KeyThingsService_UpdateKeyThing\n    delete: KeyThingsService_DeleteKeyThing\n"
	if !strings.Contains(string(data), "api:\n") {
		t.Fatal("the fixture has no api section")
	}
	openAPI := filepath.Join("testdata", "openapi.yaml")
	if err := checkOverrides(t, "KeyThing", openAPI, string(data)); err != nil {
		t.Fatalf("without the pin: %v", err)
	}
	err = checkOverrides(t, "KeyThing", openAPI, strings.Replace(string(data), "api:\n", pin, 1))
	if err == nil || !strings.Contains(err.Error(), codeRedundantOperationPin) {
		t.Fatalf("want %s, got %v", codeRedundantOperationPin, err)
	}
}

// A pin that names an operation that the contract does not give by name stays valid.
func TestOperationPinThatTheContractDoesNotGiveStays(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatalf("the kinds that pin operations that the names do not give must generate: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "tools", "opgen", "kinds", "listthing", "behavior-overrides.yaml")); err != nil || !strings.Contains(string(data), "operations:") {
		t.Fatalf("the ListThing kind keeps its pin: %v", err)
	}
}

// idInQuery and getAtOwnPath move operations that the reshape names, so a contract that does not
// give them by name needs a pin. The error says so.
func TestReshapeKeyWithoutOperationsNeedsAPin(t *testing.T) {
	t.Parallel()
	file := "resource: ListThing\nmode: existing\nvalidators:\n  inferred: true\napi:\n  customMethods: true\n  idInQuery: id\n"
	err := checkOverrides(t, "ListThing", filepath.Join("testdata", "openapi.yaml"), file)
	if err == nil || !strings.Contains(err.Error(), "need the lifecycle operations") {
		t.Fatalf("want an error that asks for api.operations, got %v", err)
	}
}

// The synthetic QueryPatchThing takes the id in the optional query parameter for Get, Update, and
// Delete, and Update has a PATCH with a required mask and a body with no id.
const queryPatchOverrides = `resource: QueryPatchThing
mode: existing
validators:
  inferred: true
api:
  serverSetID: true
  customMethods: true
  idInQuery: id
types:
  QueryPatchThing:
    fields:
      id: {readOnly: true}
`

func TestIDInQueryMovesUpdateWithTheSameParameter(t *testing.T) {
	t.Parallel()
	parsed, err := overrides.Parse([]byte(queryPatchOverrides))
	if err != nil {
		t.Fatal(err)
	}
	contract, err := os.ReadFile(filepath.Join("testdata", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := reshapeKind(contract, "QueryPatchThing", parsed)
	if err != nil {
		t.Fatal(err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	create := mappingPath(&doc, "paths", "/query-patch-things")
	for _, method := range []string{"get", "patch", "delete"} {
		if mapValue(create, method) != nil {
			t.Errorf("%s must leave the Create path", method)
		}
	}
	item := mappingPath(&doc, "paths", "/query-patch-things/{id}")
	for _, method := range []string{"get", "patch", "delete"} {
		op := mapValue(item, method)
		if op == nil {
			t.Fatalf("the item path lacks %s", method)
		}
		params := nodeContent(mapValue(op, "parameters"))
		if len(params) == 0 || mapValue(params[0], "in").Value != "path" || mapValue(params[0], "name").Value != "id" {
			t.Errorf("%s must have the id as its first, path parameter", method)
		}
		for _, p := range params[1:] {
			if mapValue(p, "name").Value == "id" {
				t.Errorf("%s still has the id query parameter", method)
			}
		}
	}
	if !parsed.UpdateIDInQuery {
		t.Error("the file must say that Update takes the id in the query")
	}
}

// An Update that takes the id in its body stays where it is, and the file does not say that Update
// takes the id in the query.
func TestIDInQueryKeepsAnUpdateWithTheIDInTheBody(t *testing.T) {
	t.Parallel()
	parsed, err := overrides.Parse([]byte(queryIDOverrides + "  idInQuery: id\n" + queryIDFields + "      entries: {responseMap: true}\n"))
	if err != nil {
		t.Fatal(err)
	}
	contract, err := os.ReadFile(filepath.Join("testdata", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := reshapeKind(contract, "QueryIdThing", parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.UpdateIDInQuery {
		t.Error("Update takes the id in the body: the file must not say query")
	}
}

// The generated Update sends the id with the query setter, after the body and the mask, as Delete
// does.
func TestIDInQueryUpdateGeneratesQuerySetter(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	controller := readGenerated(t, root, controllerDir+"/querypatchthing_controller.go")
	for _, want := range []string{
		"r.Client.QueryPatchThingsServiceUpdateQueryPatchThing(ctx).QueryPatchThingUpdate(*body).UpdateMask(coralogixv1alpha1.QueryPatchThingUpdateMask).Id(id).Execute()",
		"r.Client.QueryPatchThingsServiceDeleteQueryPatchThing(ctx).Id(id).Execute()",
	} {
		if !strings.Contains(controller, want) {
			t.Errorf("the controller lacks %q:\n%s", want, controller)
		}
	}
	if strings.Contains(controller, "UpdateQueryPatchThing(ctx, id)") {
		t.Error("Update must not take the id as an argument")
	}
}

// When the API deprecates a PUT and adds the PATCH that replaces it, a kind that pins no operation
// still generates, with the PATCH.
func TestDeprecatedPutNextToItsPatchNeedsNoEdit(t *testing.T) {
	t.Parallel()
	contract, err := os.ReadFile(filepath.Join("testdata", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	put := `    put:
      tags: [Query Patch Things Service]
      operationId: QueryPatchThingsService_ReplaceQueryPatchThing
      deprecated: true
      requestBody:
        required: true
        content:
          application/json:
            schema:
              title: ReplaceQueryPatchThingRequest
              type: object
              properties:
                id: {type: string}
                name: {type: string}
      responses:
        '200':
          description: Replaced
          content:
            application/json:
              schema: {$ref: '#/components/schemas/UpdateQueryPatchThingResponse'}
`
	marker := "      operationId: QueryPatchThingsService_UpdateQueryPatchThing\n"
	changed := strings.Replace(string(contract), "    patch:\n      tags: [Query Patch Things Service]\n"+marker, put+"    patch:\n      tags: [Query Patch Things Service]\n"+marker, 1)
	if changed == string(contract) {
		t.Fatal("the fixture has no PATCH to put a PUT before")
	}
	path := filepath.Join(t.TempDir(), "openapi.yaml")
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkOverrides(t, "QueryPatchThing", path, queryPatchOverrides); err != nil {
		t.Fatalf("a deprecated PUT next to the PATCH must not need an edit: %v", err)
	}
}
