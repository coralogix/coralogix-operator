package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// The file of a released kind that has a request wrapper. It never says where Update takes the id,
// and it never says which request has the wrapper: the contract decides both.
const updateShapeFile = `resource: FlexThing
mode: existing
validators:
  inferred: true
api:
  requestWrapper: thing
`

// updateShapeContract is the contract of FlexThing. Create wraps the resource in "thing". update is
// the Update operation: an old API replaces with a PUT that has the id in the body, and a newer API
// patches by the id in the path.
func updateShapeContract(update string) string {
	collection, item := "", ""
	switch update {
	case "put":
		collection = `
    put:
      tags: [Flex Things Service]
      operationId: FlexThingsService_ReplaceFlexThing
      requestBody:
        required: true
        content:
          application/json:
            schema:
              title: ReplaceFlexThingRequest
              type: object
              required: [thing]
              properties:
                thing: {$ref: '#/components/schemas/FlexThing'}
      responses:
        '200': {description: Replaced, content: {application/json: {schema: {$ref: '#/components/schemas/FlexThing'}}}}`
	case "patch":
		item = `
    patch:
      tags: [Flex Things Service]
      operationId: FlexThingsService_UpdateFlexThing
      parameters:
        - name: updateMask
          in: query
          required: true
          schema: {type: string, pattern: '^[a-z][A-Za-z0-9]*(\.[a-z][A-Za-z0-9]*)*(,[a-z][A-Za-z0-9]*(\.[a-z][A-Za-z0-9]*)*)*$'}
      requestBody:
        required: true
        content:
          application/json:
            schema:
              title: FlexThingUpdate
              type: object
              properties:
                name: {type: string, minLength: 1, x-coralogix-presence: true}
                note: {type: string, x-coralogix-presence: true}
                mode: {$ref: '#/components/schemas/FlexThingMode'}
                target: {$ref: '#/components/schemas/FlexThingTarget'}
                entries:
                  type: array
                  maxItems: 10
                  items: {$ref: '#/components/schemas/FlexThingEntry'}
      responses:
        '200': {description: Updated, content: {application/json: {schema: {$ref: '#/components/schemas/FlexThing'}}}}`
	}
	return `openapi: 3.1.0
info: {title: update shape test, version: 1.0.0}
paths:
  /flex-things:
    post:
      tags: [Flex Things Service]
      operationId: FlexThingsService_CreateFlexThing
      requestBody:
        required: true
        content:
          application/json:
            schema:
              title: CreateFlexThingRequest
              type: object
              required: [thing]
              properties:
                thing: {$ref: '#/components/schemas/FlexThing'}
      responses:
        '200': {description: Created, content: {application/json: {schema: {$ref: '#/components/schemas/FlexThing'}}}}` + collection + `
  /flex-things/{id}:
    parameters:
      - {name: id, in: path, required: true, schema: {type: string}}
    get:
      tags: [Flex Things Service]
      operationId: FlexThingsService_GetFlexThing
      responses:
        '200': {description: Found, content: {application/json: {schema: {$ref: '#/components/schemas/FlexThing'}}}}
    delete:
      tags: [Flex Things Service]
      operationId: FlexThingsService_DeleteFlexThing
      responses:
        '200': {description: Deleted, content: {application/json: {schema: {type: object}}}}` + item + `
components:
  schemas:
    FlexThing:
      type: object
      required: [id, name]
      properties:
        id: {type: string, readOnly: true}
        name: {type: string, minLength: 1}
        note: {type: string, x-coralogix-presence: true}
        mode: {$ref: '#/components/schemas/FlexThingMode'}
        target: {$ref: '#/components/schemas/FlexThingTarget'}
        entries:
          type: array
          maxItems: 10
          items: {$ref: '#/components/schemas/FlexThingEntry'}
    FlexThingEntry:
      type: object
      required: [label]
      properties:
        label: {type: string, minLength: 1}
        level: {$ref: '#/components/schemas/FlexThingLevel'}
        target: {$ref: '#/components/schemas/FlexThingTarget'}
    FlexThingTarget:
      type: object
      properties:
        some: {$ref: '#/components/schemas/FlexThingSome'}
        prefix: {$ref: '#/components/schemas/FlexThingPrefix'}
      oneOf:
        - required: [some]
        - required: [prefix]
    FlexThingSome:
      type: object
      required: [ids]
      properties:
        ids: {type: array, minItems: 1, items: {type: string}}
    FlexThingPrefix:
      type: object
      required: [value]
      properties:
        value: {type: string, minLength: 1}
    FlexThingMode:
      type: string
      enum: [FLEX_THING_MODE_UNSPECIFIED, FLEX_THING_MODE_ONE, FLEX_THING_MODE_TWO]
    FlexThingLevel:
      type: string
      enum: [FLEX_THING_LEVEL_UNSPECIFIED, FLEX_THING_LEVEL_LOW, FLEX_THING_LEVEL_HIGH]
`
}

// renderUpdateShape generates FlexThing from the contract with the one kinds file, and returns the
// generated files by name.
func renderUpdateShape(t *testing.T, contract string) map[string]string {
	t.Helper()
	doc, err := loadDocument([]byte(contract))
	if err != nil {
		t.Fatal(err)
	}
	file, err := overrides.Parse([]byte(updateShapeFile))
	if err != nil {
		t.Fatal(err)
	}
	v, err := validate(doc, kindEntry{Kind: "FlexThing", Resource: "FlexThing"}, source.SDKModule, operatorModule, &e2eFile{}, file)
	if err != nil {
		t.Fatal(err)
	}
	files, _, err := renderOne(v, operatorModule)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for name, data := range files {
		out[name] = string(data)
	}
	return out
}

func wantContains(t *testing.T, name, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("%s misses %q:\n%s", name, want, text)
		}
	}
}

func wantMissing(t *testing.T, name, text string, unwanted ...string) {
	t.Helper()
	for _, bad := range unwanted {
		if strings.Contains(text, bad) {
			t.Errorf("%s has %q:\n%s", name, bad, text)
		}
	}
}

// The contract has Update with no id in its path, so the id goes in the body. The file has no line
// for it.
func TestUpdateIDInBodyComesFromTheContract(t *testing.T) {
	t.Parallel()
	files := renderUpdateShape(t, updateShapeContract("put"))
	convert := files["api/coralogix/v1alpha1/flexthing_convert.go"]
	wantContains(t, "convert", convert, "out.Thing.Id = ptr.To(ptr.Deref(in.Status.ID, \"\"))", "out.Thing = resource")
	controller := files["internal/controller/coralogix/v1alpha1/flexthing_controller.go"]
	wantContains(t, "controller", controller, "FlexThingsServiceReplaceFlexThing(ctx).")
	wantMissing(t, "convert", convert, "UpdateMask")
}

// The API moves Update from a PUT with the id in the body to a PATCH with the id in the path, and
// the body loses the wrapper. The same file generates it: the id goes in the path, the update mask
// is sent, and Create keeps the wrapper.
func TestUpdateMovesToAPatchWithTheSameFile(t *testing.T) {
	t.Parallel()
	files := renderUpdateShape(t, updateShapeContract("patch"))
	convert := files["api/coralogix/v1alpha1/flexthing_convert.go"]
	wantContains(t, "convert", convert,
		"const FlexThingUpdateMask = ",
		"func (in *FlexThing) UpdateRequest(ctx context.Context) (*flexthingsservice.FlexThingUpdate, error) {\n\treturn in.Spec.toFlexThingUpdate(ctx, in.Namespace)\n}",
		"out := &flexthingsservice.CreateFlexThingRequest{}\n\tout.Thing = resource",
		"func (in *FlexThingSpec) toFlexThingUpdate(")
	wantMissing(t, "convert", convert, "Status.ID", "out.Thing.Id")
	controller := files["internal/controller/coralogix/v1alpha1/flexthing_controller.go"]
	wantContains(t, "controller", controller, "FlexThingsServiceUpdateFlexThing(ctx, id).FlexThingUpdate(*body).UpdateMask(coralogixv1alpha1.FlexThingUpdateMask)")
}

// A released kind with a wrapper takes a new string, enum, enum value, and oneOf arm, at the top
// level and in a list item, with no new line in its files. The Update body has no wrapper.
func TestReleasedKindWithAFlatUpdateTakesNewFieldsWithoutOverrides(t *testing.T) {
	t.Parallel()
	before := renderUpdateShape(t, updateShapeContract("patch"))
	contract := updateShapeContract("patch")
	for _, edit := range []struct{ old, new string }{
		// A new string and a new enum, in the resource, the Update body, and the list item.
		{"        note: {type: string, x-coralogix-presence: true}\n        mode:", "        note: {type: string, x-coralogix-presence: true}\n        extra: {type: string, x-coralogix-presence: true}\n        tier: {$ref: '#/components/schemas/FlexThingTier'}\n        mode:"},
		{"                note: {type: string, x-coralogix-presence: true}\n                mode:", "                note: {type: string, x-coralogix-presence: true}\n                extra: {type: string, x-coralogix-presence: true}\n                tier: {$ref: '#/components/schemas/FlexThingTier'}\n                mode:"},
		{"        label: {type: string, minLength: 1}\n", "        label: {type: string, minLength: 1}\n        itemExtra: {type: string, x-coralogix-presence: true}\n        itemTier: {$ref: '#/components/schemas/FlexThingTier'}\n"},
		// A new enum value, at the top level and in the list item.
		{"FLEX_THING_MODE_TWO]", "FLEX_THING_MODE_TWO, FLEX_THING_MODE_THREE]"},
		{"FLEX_THING_LEVEL_HIGH]", "FLEX_THING_LEVEL_HIGH, FLEX_THING_LEVEL_MAX]"},
		// A new oneOf arm, shared by the top level and the list item.
		{"        prefix: {$ref: '#/components/schemas/FlexThingPrefix'}\n      oneOf:\n        - required: [some]\n        - required: [prefix]\n", "        prefix: {$ref: '#/components/schemas/FlexThingPrefix'}\n        regex: {$ref: '#/components/schemas/FlexThingRegex'}\n      oneOf:\n        - required: [some]\n        - required: [prefix]\n        - required: [regex]\n"},
		{"    FlexThingMode:\n", "    FlexThingRegex:\n      type: object\n      required: [pattern]\n      properties:\n        pattern: {type: string, minLength: 1}\n    FlexThingTier:\n      type: string\n      enum: [FLEX_THING_TIER_UNSPECIFIED, FLEX_THING_TIER_GOLD, FLEX_THING_TIER_SILVER]\n    FlexThingMode:\n"},
	} {
		if !strings.Contains(contract, edit.old) {
			t.Fatalf("the contract has no %q", edit.old)
		}
		contract = strings.Replace(contract, edit.old, edit.new, 1)
	}
	after := renderUpdateShape(t, contract)
	types := after["api/coralogix/v1alpha1/flexthing_types.go"]
	wantContains(t, "types", types, "Extra *string", "Tier *string", "ItemExtra *string", "ItemTier *string", "Regex *FlexThingRegex", "three", "max")
	convert := after["api/coralogix/v1alpha1/flexthing_convert.go"]
	wantContains(t, "convert", convert, "out.Extra = in.Extra", "out.ItemExtra = in.ItemExtra", "FLEXTHINGMODE_FLEX_THING_MODE_THREE", "in.Regex")
	if n := strings.Count(convert, "out.Extra = in.Extra"); n != 2 {
		t.Errorf("want extra in the Create and the Update conversion, got %d", n)
	}
	if before["internal/controller/coralogix/v1alpha1/flexthing_controller.go"] != after["internal/controller/coralogix/v1alpha1/flexthing_controller.go"] {
		t.Error("new fields changed the controller")
	}
}

// A key that needs the id of Update in the body stops the run when the contract has it in the path,
// and a key for an id in the path stops it when the contract has it in the body.
func TestUpdateIDKeysMustMatchTheContract(t *testing.T) {
	t.Parallel()
	const ops = "  operations: {create: FlexThingsService_CreateFlexThing, get: FlexThingsService_GetFlexThing, update: FlexThingsService_%s, delete: FlexThingsService_DeleteFlexThing}\n"
	for name, test := range map[string]struct{ update, api, want string }{
		"id in the query with the id in the path": {"patch", "  customMethods: true\n  idInQuery: id\n" + strings.Replace(ops, "%s", "UpdateFlexThing", 1), "has the id in the path of Update"},
		"own path get with the id in the body":    {"put", "  getAtOwnPath: true\n" + strings.Replace(ops, "%s", "ReplaceFlexThing", 1), "has no id in that path"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			doc, err := loadDocument([]byte(updateShapeContract(test.update)))
			if err != nil {
				t.Fatal(err)
			}
			file, err := overrides.Parse([]byte(updateShapeFile + test.api))
			if err != nil {
				t.Fatal(err)
			}
			_, err = validate(doc, kindEntry{Kind: "FlexThing", Resource: "FlexThing"}, source.SDKModule, operatorModule, &e2eFile{}, file)
			wantCode(t, err, codeOverrideInvalid)
			if !strings.Contains(err.Error(), test.want) {
				t.Fatalf("want %q, got %v", test.want, err)
			}
		})
	}
}
