package generator

import (
	"reflect"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

const plainExampleSpec = `openapi: 3.0.3
info: {title: t, version: "1"}
paths: {}
components:
  schemas:
    Thing:
      type: object
      properties:
        threshold: {type: string, examples: ["300s", "600s"]}
        single: {type: string, example: one}
        both: {type: string, examples: ["plain"]}
        names: {type: array, items: {type: string, examples: [a, b]}}
        listed: {type: array, items: {type: string}, examples: [[x, y]]}
        object: {type: object, examples: [{k: v}]}
        none: {type: string}
`

// The plain examples of the contract: `examples`, `example`, the ones of `items`; an object example is left out.
func TestPlainExamplesAreRead(t *testing.T) {
	t.Parallel()
	doc, err := loadDocument([]byte(plainExampleSpec))
	if err != nil {
		t.Fatal(err)
	}
	got := plainExamples(doc)
	want := map[string][]any{
		"Thing.threshold": {"300s", "600s"},
		"Thing.single":    {"one"},
		"Thing.both":      {"plain"},
		"Thing.names":     {[]any{"a"}},
		"Thing.listed":    {[]any{"x", "y"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("plainExamples = %v, want %v", got, want)
	}
}

func plainBuilder() *builder {
	return &builder{plain: map[string][]any{
		"Thing.f":    {"plain"},
		"Thing.list": {"one"},
	}}
}

// A field without a knob takes the plain example, and a scalar example of a list field is one element.
func TestPlainExampleFillsAFieldWithoutAKnob(t *testing.T) {
	t.Parallel()
	str := &model.Type{Kind: model.String}
	f := &crField{API: "f", JSON: "f", GoName: "F", Optional: true, typ: str}
	plainBuilder().plainExample(f, []string{"Other", "", "Thing"}, "f")
	full, _, err := knobSpecs(t, &e2eFile{}, f)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(full), `{"f":"plain"}`; got != want {
		t.Errorf("full spec = %s, want %s", got, want)
	}
	list := &crField{API: "list", JSON: "list", GoName: "List", Optional: true, typ: &model.Type{Kind: model.List, Elem: str}}
	plainBuilder().plainExample(list, []string{"Thing"}, "list")
	full, _, err = knobSpecs(t, &e2eFile{}, list)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(full), `{"list":["one"]}`; got != want {
		t.Errorf("full spec = %s, want %s", got, want)
	}
}

// The x-coralogix-iac knob wins when both exist, and its other hints stay.
func TestPlainExampleYieldsToTheKnob(t *testing.T) {
	t.Parallel()
	f := knobField(t, "f", &model.Type{Kind: model.String}, `[knob]`)
	f.iac.RequiredByAPI = true
	plainBuilder().plainExample(f, []string{"Thing"}, "f")
	full, _, err := knobSpecs(t, &e2eFile{}, f)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(full), `{"f":"knob"}`; got != want {
		t.Errorf("full spec = %s, want %s", got, want)
	}
	if !f.iac.RequiredByAPI {
		t.Error("the knob lost its other hints")
	}
}

// A plain example keeps the hints of the field, and an enum field takes none.
func TestPlainExampleKeepsOtherHintsAndSkipsEnums(t *testing.T) {
	t.Parallel()
	f := &crField{API: "f", JSON: "f", GoName: "F", Optional: true, typ: &model.Type{Kind: model.String}, iac: &model.IaCHints{RequiredByAPI: true}}
	plainBuilder().plainExample(f, []string{"Thing"}, "f")
	if !f.iac.RequiredByAPI || len(f.iac.Examples) != 1 {
		t.Errorf("hints = %+v, want the example added and requiredByApi kept", f.iac)
	}
	enum := enumField("e", "E", "first", "second")
	b := &builder{plain: map[string][]any{"Thing.e": {"SECOND"}}}
	b.plainExample(enum, []string{"Thing"}, "e")
	if takesExample(enum) {
		t.Error("an enum must take no example")
	}
}

// A plain example that breaks a limit of its field fails with E2E_INVALID, as the knob does.
func TestPlainExampleOutsideTheLimitsIsRefused(t *testing.T) {
	t.Parallel()
	f := &crField{API: "f", JSON: "f", GoName: "F", Optional: true, typ: &model.Type{Kind: model.String, Pattern: `^[0-9]+s$`}}
	plainBuilder().plainExample(f, []string{"Thing"}, "f")
	_, _, err := knobSpecs(t, &e2eFile{}, f)
	shape := shapeOf(t, err, codeE2EInvalid)
	for _, want := range []string{"of the contract", "does not match the pattern", "set the value in " + e2eFileName} {
		if !strings.Contains(shape.msg, want) {
			t.Errorf("message %q does not hold %q", shape.msg, want)
		}
	}
}
