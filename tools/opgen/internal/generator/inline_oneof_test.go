package generator

import (
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// The synthetic Thing nests its fields in props, as the response and both requests do. props has a
// oneOf over two of its fields, and a field that the CR does not show.
const inlineOneOfContract = `
openapi: 3.0.3
info: {title: t, version: '1'}
paths:
  /things:
    post:
      operationId: ThingsService_CreateThing
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                props:
                  allOf: [{$ref: '#/components/schemas/ThingProps'}]
                  description: The properties
      responses: {'200': {description: ok, content: {application/json: {schema: {$ref: '#/components/schemas/CreateThingResponse'}}}}}
    put:
      operationId: ThingsService_ReplaceThing
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                id: {type: string}
                props:
                  allOf: [{$ref: '#/components/schemas/ThingProps'}]
                  description: The properties
      responses: {'200': {description: ok, content: {application/json: {schema: {$ref: '#/components/schemas/CreateThingResponse'}}}}}
  /things/{id}:
    get:
      operationId: ThingsService_GetThing
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses: {'200': {description: ok, content: {application/json: {schema: {$ref: '#/components/schemas/CreateThingResponse'}}}}}
    delete:
      operationId: ThingsService_DeleteThing
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses: {'200': {description: ok}}
components:
  schemas:
    CreateThingResponse:
      type: object
      properties:
        thing: {$ref: '#/components/schemas/Thing'}
    Thing:
      type: object
      properties:
        id: {type: string}
        props:
          allOf: [{$ref: '#/components/schemas/ThingProps'}]
          description: The properties
    ThingProps:
      type: object
      properties:
        name: {type: string}
        alpha: {type: string}
        beta: {type: string}
        internal: {type: boolean}
      required: [name]
      oneOf:
        - {required: [alpha], type: object}
        - {required: [beta], type: object}
`

const inlineOneOfOverrides = "resource: Thing\nmode: existing\nvalidators: {inferred: true}\napi:\n  serverSetID: true\n  operations:\n    create: ThingsService_CreateThing\n    get: ThingsService_GetThing\n    update: ThingsService_ReplaceThing\n    delete: ThingsService_DeleteThing\ntypes:\n  Thing:\n    fields:\n      props: {inline: true, required: true}\n      internal: {skip: true}\n"

func reshapeInlineOneOf(t *testing.T, contract, file string) ([]byte, *overrides.File, error) {
	t.Helper()
	parsed, err := overrides.Parse([]byte(file))
	if err != nil {
		t.Fatal(err)
	}
	out, parents, err := reshape([]byte(contract), "Thing", parsed)
	parsed.Inlined = parents
	return out, parsed, err
}

func schemaProperties(t *testing.T, doc *yaml.Node, path ...string) []string {
	t.Helper()
	node := mappingPath(doc, path...)
	if node == nil {
		t.Fatalf("no %v", path)
	}
	var names []string
	for i := 0; i+1 < len(node.Content); i += 2 {
		names = append(names, node.Content[i].Value)
	}
	return names
}

// An inlined object with a oneOf moves its oneOf to the resource, and the Create and Update bodies
// are flattened the same way, so the shared model sees the same root oneOf group in all three. The
// renderer nests the fields again at the object, with no requestAs line.
func TestInlineOfAnObjectWithAOneOfMovesTheOneOfAndFlattensTheRequests(t *testing.T) {
	t.Parallel()
	out, file, err := reshapeInlineOneOf(t, inlineOneOfContract, inlineOneOfOverrides)
	if err != nil {
		t.Fatal(err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		path []string
		want []string
	}{
		{[]string{"components", "schemas", "Thing", "properties"}, []string{"id", "name", "alpha", "beta", "internal"}},
		{[]string{"paths", "/things", "post", "requestBody", "content", "application/json", "schema", "properties"}, []string{"name", "alpha", "beta", "internal"}},
		{[]string{"paths", "/things", "put", "requestBody", "content", "application/json", "schema", "properties"}, []string{"id", "name", "alpha", "beta", "internal"}},
	} {
		if got := schemaProperties(t, &doc, c.path...); !slices.Equal(got, c.want) {
			t.Errorf("%v has %v, want %v", c.path, got, c.want)
		}
	}
	for _, path := range [][]string{
		{"components", "schemas", "Thing"},
		{"paths", "/things", "post", "requestBody", "content", "application/json", "schema"},
		{"paths", "/things", "put", "requestBody", "content", "application/json", "schema"},
	} {
		if mapValue(mappingPath(&doc, path...), "oneOf") == nil {
			t.Errorf("%v has no oneOf", path)
		}
	}
	if !file.FlattenedRequests["props"] {
		t.Error("the file does not record the flattened requests")
	}
	for field, want := range map[string][]string{"name": {"props", "name"}, "alpha": {"props", "alpha"}, "id": nil} {
		if got := file.FlattenedRequestPath("Thing", field); !slices.Equal(got, want) {
			t.Errorf("request path of %s = %v, want %v", field, got, want)
		}
	}
}

// A line that names the request path of a field wins over the derived path, and the shared model
// never sees it.
func TestFlattenedRequestPathUsesARequestAsLine(t *testing.T) {
	t.Parallel()
	_, file, err := reshapeInlineOneOf(t, inlineOneOfContract, strings.Replace(inlineOneOfOverrides, "      internal: {skip: true}\n", "      internal: {skip: true}\n      name: {requestAs: props.name}\n", 1))
	if err != nil {
		t.Fatal(err)
	}
	if got := file.FlattenedRequestPath("Thing", "name"); !slices.Equal(got, []string{"props", "name"}) {
		t.Errorf("request path = %v", got)
	}
	if !file.RequestAsFlattened("Thing", "name") {
		t.Error("the requestAs below a flattened object is for the renderer only")
	}
	if policy := file.Policy(); policy.RequestNames["Thing.name"] != "" {
		t.Errorf("the shared model got the requestAs %q", policy.RequestNames["Thing.name"])
	}
}

// renderableInlineOneOfContract is the inline fixture as a contract that renders: the id is in the
// path of Update, and the strings have a minimum length. method is the verb of Update; a PATCH takes
// an update mask in its query.
func renderableInlineOneOfContract(method string) string {
	mask := ""
	if method == "patch" {
		mask = "        - name: updateMask\n          in: query\n          required: true\n          schema:\n            type: string\n            pattern: '^[a-z][A-Za-z0-9]*(\\.[a-z][A-Za-z0-9]*)*(,[a-z][A-Za-z0-9]*(\\.[a-z][A-Za-z0-9]*)*)*$'\n"
	}
	return strings.NewReplacer("@METHOD@", method, "@MASK@", mask).Replace(`
openapi: 3.0.3
info: {title: t, version: '1'}
paths:
  /things:
    post:
      tags: [Things Service]
      operationId: ThingsService_CreateThing
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                props:
                  allOf: [{$ref: '#/components/schemas/ThingProps'}]
                  description: The properties
      responses: {'200': {description: ok, content: {application/json: {schema: {$ref: '#/components/schemas/CreateThingResponse'}}}}}
  /things/{id}:
    get:
      tags: [Things Service]
      operationId: ThingsService_GetThing
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses: {'200': {description: ok, content: {application/json: {schema: {$ref: '#/components/schemas/CreateThingResponse'}}}}}
    @METHOD@:
      tags: [Things Service]
      operationId: ThingsService_ReplaceThing
      parameters:
        - {name: id, in: path, required: true, schema: {type: string}}
@MASK@      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                props:
                  allOf: [{$ref: '#/components/schemas/ThingProps'}]
                  description: The properties
      responses: {'200': {description: ok, content: {application/json: {schema: {$ref: '#/components/schemas/CreateThingResponse'}}}}}
    delete:
      tags: [Things Service]
      operationId: ThingsService_DeleteThing
      parameters: [{name: id, in: path, required: true, schema: {type: string}}]
      responses: {'200': {description: ok, content: {application/json: {schema: {type: object}}}}}
components:
  schemas:
    CreateThingResponse:
      type: object
      properties:
        thing: {$ref: '#/components/schemas/Thing'}
    Thing:
      type: object
      required: [id]
      properties:
        id: {type: string, readOnly: true}
        props:
          allOf: [{$ref: '#/components/schemas/ThingProps'}]
          description: The properties
    ThingProps:
      type: object
      properties:
        name: {type: string, minLength: 1}
        alpha: {type: string, minLength: 1}
        beta: {type: string, minLength: 1}
        internal: {type: boolean}
      required: [name]
      oneOf:
        - {required: [alpha], type: object}
        - {required: [beta], type: object}
`)
}

const renderableInlineOneOfOverrides = "resource: Thing\nmode: existing\nvalidators: {inferred: true}\napi:\n  operations:\n    create: ThingsService_CreateThing\n    get: ThingsService_GetThing\n    update: ThingsService_ReplaceThing\n    delete: ThingsService_DeleteThing\ntypes:\n  Thing:\n    fields:\n      props: {inline: true, required: true}\n      internal: {skip: true}\n"

// A PATCH Update with an update mask cannot restore the nested request paths of an inlined object:
// the mask would name fields that the body does not have, and both arms of the oneOf. Such a kind
// is rejected, and the same kind with a full-replace Update renders.
func TestInlineOneOfRejectsAMaskedPatchUpdate(t *testing.T) {
	t.Parallel()
	if _, err := renderNamedKindFixture(t, "Thing", renderableInlineOneOfContract("put"), renderableInlineOneOfOverrides); err != nil {
		t.Fatalf("the full-replace kind should render: %v", err)
	}
	_, err := renderNamedKindFixture(t, "Thing", renderableInlineOneOfContract("patch"), renderableInlineOneOfOverrides)
	if err == nil || !strings.Contains(err.Error(), "full-replace Update or an Update without a mask") {
		t.Fatalf("want a rejection of the masked PATCH, got %v", err)
	}
}

// A field of the object that has the name of another field of the request would be a key twice in
// the flat request, and a name that both list as required would be listed twice.
func TestInlineOneOfRejectsANameThatTheRequestAlreadyHas(t *testing.T) {
	t.Parallel()
	body := "              type: object\n              properties:\n                props:"
	for name, c := range map[string]struct{ replace, want string }{
		"a property":      {"              type: object\n              properties:\n                alpha: {type: string}\n                props:", `has the field "alpha"`},
		"a required name": {"              type: object\n              required: [name]\n              properties:\n                props:", `requires "name"`},
	} {
		t.Run(name, func(t *testing.T) {
			contract := strings.Replace(inlineOneOfContract, body, c.replace, 1)
			_, _, err := reshapeInlineOneOf(t, contract, inlineOneOfOverrides)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want an inline issue that says %q, got %v", c.want, err)
			}
		})
	}
}

// A request with a oneOf of its own cannot take the oneOf of the object.
func TestInlineOneOfNeedsRequestsWithoutAOneOf(t *testing.T) {
	t.Parallel()
	contract := strings.Replace(inlineOneOfContract, "              type: object\n              properties:\n                props:", "              type: object\n              oneOf: [{required: [props], type: object}]\n              properties:\n                props:", 1)
	_, _, err := reshapeInlineOneOf(t, contract, inlineOneOfOverrides)
	if err == nil || !strings.Contains(err.Error(), "oneOf of its own") {
		t.Fatalf("want INLINE_UNSUPPORTED for a request with a oneOf, got %v", err)
	}
}

// The resource and the other inlined objects must have no oneOf of their own.
func TestInlineOneOfNeedsAResourceWithoutAOneOf(t *testing.T) {
	t.Parallel()
	contract := strings.Replace(inlineOneOfContract, "    Thing:\n      type: object\n", "    Thing:\n      type: object\n      oneOf: [{required: [id], type: object}]\n", 1)
	_, _, err := reshapeInlineOneOf(t, contract, inlineOneOfOverrides)
	if err == nil || !strings.Contains(err.Error(), "has a oneOf, which moves to the resource") {
		t.Fatalf("want INLINE_UNSUPPORTED for a resource with a oneOf, got %v", err)
	}
}

// An object without a oneOf keeps the requests as they are, and a skipped field of it counts as
// named: the rebuilt object leaves it out.
func TestInlineWithoutAOneOfKeepsTheRequestsAndAcceptsASkippedField(t *testing.T) {
	t.Parallel()
	contract := strings.Replace(inlineOneOfContract, "      oneOf:\n        - {required: [alpha], type: object}\n        - {required: [beta], type: object}\n", "", 1)
	file := strings.Replace(inlineOneOfOverrides, "      internal: {skip: true}\n", "      internal: {skip: true}\n      name: {requestAs: props.name}\n      alpha: {requestAs: props.alpha}\n      beta: {requestAs: props.beta}\n", 1)
	out, parsed, err := reshapeInlineOneOf(t, contract, file)
	if err != nil {
		t.Fatal(err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	if got := schemaProperties(t, &doc, "paths", "/things", "post", "requestBody", "content", "application/json", "schema", "properties"); !slices.Equal(got, []string{"props"}) {
		t.Errorf("the request of an object without a oneOf changed: %v", got)
	}
	if len(parsed.FlattenedRequests) != 0 {
		t.Error("an object without a oneOf must not flatten the requests")
	}
	// Without the line of a field, the request would lose it.
	_, _, err = reshapeInlineOneOf(t, contract, strings.Replace(file, "      beta: {requestAs: props.beta}\n", "", 1))
	if err == nil || !strings.Contains(err.Error(), "props.beta") {
		t.Fatalf("want INLINE_UNSUPPORTED for props.beta, got %v", err)
	}
}
