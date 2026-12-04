package generator

import (
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// TestCRValueSpellsAnAPIValueAsTheCR turns knob values, which the API writes, into the CR spelling.
func TestCRValueSpellsAnAPIValueAsTheCR(t *testing.T) {
	kind := &crField{API: "kind", JSON: "kind", typ: &model.Type{Kind: model.Enum},
		enum: &enumMap{Values: []enumValue{{API: "KIND_FAST", Name: "fast"}}}}
	retries := &crField{API: "retries", JSON: "retries", typ: &model.Type{Kind: model.Integer},
		intNames: &enumMap{Values: []enumValue{{API: "0", Name: "Never"}, {API: "1", Name: "Once"}}}}
	url := &crField{API: "urlValue", JSON: "url", typ: &model.Type{Kind: model.String}}
	config := &crField{API: "config", JSON: "config", typ: &model.Type{Kind: model.Object},
		object: &crType{Fields: []*crField{kind, url}}}

	tests := []struct {
		name  string
		field *crField
		api   any
		want  string // the JSON of the CR value; "" when the value does not fit
	}{
		{"enum value", kind, "KIND_FAST", `"fast"`},
		{"enum value that the CR does not have", kind, "KIND_SLOW", ""},
		{"named integer", retries, 1, `"Once"`},
		{"integer without a name", retries, 3, ""},
		{"object keys take the CR names", config, map[string]any{"kind": "KIND_FAST", "urlValue": "https://x"}, `{"kind":"fast","url":"https://x"}`},
		{"object key that is not a field", config, map[string]any{"nope": "x"}, ""},
		{"list of objects", &crField{API: "configs", JSON: "configs", typ: &model.Type{Kind: model.List, Elem: &model.Type{Kind: model.Object}}, object: config.object},
			[]any{map[string]any{"kind": "KIND_FAST"}}, `[{"kind":"fast"}]`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := crValue(test.field, test.field.typ, test.api)
			switch {
			case test.want == "" && ok:
				t.Errorf("crValue() = %s, want no value", specJSON(got))
			case test.want != "" && (!ok || specJSON(got) != test.want):
				t.Errorf("crValue() = %s, %v, want %s", specJSON(got), ok, test.want)
			}
		})
	}
}
