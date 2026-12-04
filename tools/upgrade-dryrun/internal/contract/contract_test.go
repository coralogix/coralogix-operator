package contract

import "testing"

const oldContract = `
paths:
  /things/v1:
    post:
      requestBody:
        content:
          application/json:
            schema: {$ref: '#/components/schemas/Thing'}
  /things/v1/{id}:
    put:
      requestBody:
        content:
          application/json:
            schema:
              allOf:
                - $ref: '#/components/schemas/Thing'
components:
  schemas:
    Thing:
      type: object
      properties:
        name: {type: string}
        rules:
          type: array
          items: {$ref: '#/components/schemas/Rule'}
        labels:
          type: object
          additionalProperties: {type: string}
    Rule:
      oneOf:
        - type: object
          properties:
            threshold: {type: number}
        - type: object
          properties:
            pattern: {type: string, x-coralogix-presence: true}
`

func TestField(t *testing.T) {
	c, err := Parse([]byte(oldContract))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		method, route, path string
		known, found        bool
		typ                 string
	}{
		{"POST", "/things/v1", "name", true, true, "string"},
		{"PUT", "/things/v1/7", "name", true, true, "string"},               // a path template, and a one-item allOf
		{"PUT", "/things/v1/7", "rules[3].threshold", true, true, "number"}, // a list item, and a oneOf arm
		{"PUT", "/things/v1/7", "labels.team", true, true, "string"},        // a map value
		{"PUT", "/things/v1/7", "missing", true, false, ""},
		{"DELETE", "/things/v1/7", "name", false, false, ""}, // no such operation
		{"PUT", "/other", "name", false, false, ""},
	}
	for _, tc := range cases {
		field, known := c.Field(tc.method, tc.route, tc.path)
		if known != tc.known || (field != nil) != tc.found || (field != nil && typeOf(c.resolve(field)) != tc.typ) {
			t.Errorf("%s %s %s: field %v, known %v", tc.method, tc.route, tc.path, field, known)
		}
	}
}

func TestHasNoPresence(t *testing.T) {
	c, err := Parse([]byte(oldContract))
	if err != nil {
		t.Fatal(err)
	}
	field := func(path string) map[string]any {
		f, _ := c.Field("POST", "/things/v1", path)
		return f
	}
	if !c.HasNoPresence(field("name")) {
		t.Error("a scalar without the presence mark has no presence")
	}
	if c.HasNoPresence(field("rules[0].pattern")) {
		t.Error("a field with the presence mark has presence")
	}
	if c.HasNoPresence(field("rules")) || c.HasNoPresence(field("labels")) || c.HasNoPresence(nil) {
		t.Error("only a scalar can have no presence")
	}
	unmarked, err := Parse([]byte(`
paths: {}
components:
  schemas: {}
`))
	if err != nil {
		t.Fatal(err)
	}
	if unmarked.HasNoPresence(map[string]any{"type": "string"}) {
		t.Error("a contract without presence marks cannot say that a field has none")
	}
}

func TestSplitPath(t *testing.T) {
	got := splitPath("a.b[0][1].c")
	want := []string{"a", "b", "[]", "[]", "c"}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%v", got)
		}
	}
}
