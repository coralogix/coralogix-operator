package generator

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"go.yaml.in/yaml/v4"
)

// knobField is an optional field of type t with the examples of a knob. The examples are YAML, as the
// contract writes them, so a number takes the Go type that the SDK reads.
func knobField(t *testing.T, api string, typ *model.Type, examples string) *crField {
	t.Helper()
	var values []any
	if err := yaml.Unmarshal([]byte(examples), &values); err != nil {
		t.Fatal(err)
	}
	return &crField{API: api, JSON: api, GoName: goName(api), Optional: true, typ: typ, iac: &model.IaCHints{Examples: values}}
}

func knobSpecs(t *testing.T, file *e2eFile, fields ...*crField) (full, minimal *omap, err error) {
	t.Helper()
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: fields}}
	v := &sampleValues{file: file, used: map[string]bool{}}
	full, minimal, _, err = v.specs(d)
	return full, minimal, err
}

func ptr[T any](v T) *T { return &v }

func specJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(data)
}

// A field takes the first example of its knob, in the spelling that the CRD admits.
func TestExampleKnobGivesTheValue(t *testing.T) {
	t.Parallel()
	str := &model.Type{Kind: model.String}
	integer := &model.Type{Kind: model.Integer, Format: "int64"}
	number := &model.Type{Kind: model.Number, Format: "double"}
	tests := []struct {
		name     string
		typ      *model.Type
		examples string
		file     *e2eFile
		want     string // the JSON of the full spec
	}{
		{"string", str, `[hello, other]`, nil, `{"f":"hello"}`},
		{"bool", &model.Type{Kind: model.Bool}, `[false]`, nil, `{"f":false}`},
		{"integer", integer, `[10]`, nil, `{"f":10}`},
		{"exact int64 above 2^53", integer, `[9007199254740993]`, nil, `{"f":9007199254740993}`},
		{"whole number of a quantity", number, `[2]`, nil, `{"f":2}`},
		{"fraction of a quantity", number, `[0.5]`, nil, `{"f":"0.5"}`},
		{"list of quantities", &model.Type{Kind: model.List, Elem: number}, `[[1.5, 2]]`, nil, `{"f":["1.5",2]}`},
		{"list of strings", &model.Type{Kind: model.List, Elem: str}, `[[a, b]]`, nil, `{"f":["a","b"]}`},
		{"e2e.yaml wins", str, `[hello]`, &e2eFile{Values: map[string]any{"f": "from-file"}}, `{"f":"from-file"}`},
		{"no example", str, `[]`, nil, `{"f":"sample-f"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			file := test.file
			if file == nil {
				file = &e2eFile{}
			}
			full, _, err := knobSpecs(t, file, knobField(t, "f", test.typ, test.examples))
			if err != nil {
				t.Fatal(err)
			}
			if got := specJSON(full); got != test.want {
				t.Errorf("full spec = %s, want %s", got, test.want)
			}
		})
	}
}

// An enum, an object, and a field that the CR holds in another form than the API take no example.
func TestExampleKnobSkipsOtherShapes(t *testing.T) {
	t.Parallel()
	enum := enumField("e", "E", "first", "second")
	enum.iac = &model.IaCHints{Examples: []any{"SECOND"}}
	ref := knobField(t, "r", &model.Type{Kind: model.String}, `[backend-id]`)
	ref.ref = "Other"
	object := objectField("o", model.Object, &crType{schema: "O", Fields: []*crField{{API: "x", JSON: "x", GoName: "X", typ: &model.Type{Kind: model.String}}}})
	object.iac = &model.IaCHints{Examples: []any{map[string]any{"x": "y"}}}
	for _, f := range []*crField{enum, ref, object} {
		if takesExample(f) {
			t.Errorf("%s must take no example", f.API)
		}
	}
	full, _, err := knobSpecs(t, &e2eFile{}, enum, object)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(full), `{"e":"first","o":{"x":"sample-x"}}`; got != want {
		t.Errorf("full spec = %s, want %s", got, want)
	}
}

// An example that breaks a limit of its field fails with E2E_INVALID, and the message names the knob.
func TestExampleKnobOutsideTheLimitsIsRefused(t *testing.T) {
	t.Parallel()
	str := &model.Type{Kind: model.String}
	tests := []struct {
		name     string
		typ      *model.Type
		examples string
		problem  string
	}{
		{"above the maximum", &model.Type{Kind: model.Integer, Maximum: ptr(10.0)}, `[11]`, "is above the maximum 10"},
		{"below the minimum", &model.Type{Kind: model.Number, Minimum: ptr(1.0)}, `[0.5]`, "is below the minimum 1"},
		{"a fraction for an integer", &model.Type{Kind: model.Integer}, `[1.5]`, "is not an integer"},
		{"outside int32", &model.Type{Kind: model.Integer, Format: "int32"}, `[3000000000]`, "does not fit int32"},
		{"a string for a number", &model.Type{Kind: model.Number}, `["1"]`, "is not a number"},
		{"a number for a string", str, `[1]`, "is not a string"},
		{"too long", &model.Type{Kind: model.String, MaxLength: ptr(int64(3))}, `[abcd]`, "is longer than 3 characters"},
		{"too short", &model.Type{Kind: model.String, MinLength: ptr(int64(3))}, `[ab]`, "is shorter than 3 characters"},
		{"pattern", &model.Type{Kind: model.String, Pattern: `^[a-z]+$`}, `[ABC]`, "does not match the pattern"},
		{"date-time", &model.Type{Kind: model.String, Format: "date-time"}, `[yesterday]`, "is not a date-time"},
		{"too many items", &model.Type{Kind: model.List, Elem: str, MaxItems: ptr(int64(1))}, `[[a, b]]`, "has more than 1 items"},
		{"an item twice in a set", &model.Type{Kind: model.Set, Elem: str}, `[[a, a]]`, "twice in a set"},
		{"a bad item", &model.Type{Kind: model.List, Elem: &model.Type{Kind: model.Integer, Maximum: ptr(5.0)}}, `[[1, 9]]`, "has an item 9 that is above the maximum 5"},
		{"a scalar for a list", &model.Type{Kind: model.List, Elem: str}, `[a]`, "is not a list"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			_, _, err := knobSpecs(t, &e2eFile{}, knobField(t, "f", test.typ, test.examples))
			shape := shapeOf(t, err, codeE2EInvalid)
			for _, want := range []string{"x-coralogix-iac example", test.problem, "set the value in " + e2eFileName} {
				if !strings.Contains(shape.msg, want) {
					t.Errorf("message %q does not hold %q", shape.msg, want)
				}
			}
			if shape.path != e2eFileName+":values.f" {
				t.Errorf("path = %q, want the e2e.yaml line that fixes it", shape.path)
			}
		})
	}
}

// A line of e2e.yaml wins over an example that breaks a limit: the example is not read.
func TestExampleKnobOutsideTheLimitsYieldsToE2E(t *testing.T) {
	t.Parallel()
	f := knobField(t, "f", &model.Type{Kind: model.Integer, Maximum: ptr(10.0)}, `[11]`)
	full, _, err := knobSpecs(t, &e2eFile{Values: map[string]any{"f": 7}}, f)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(full), `{"f":7}`; got != want {
		t.Errorf("full spec = %s, want %s", got, want)
	}
}

// An integer with names (integerNames) takes the name of its example.
func TestExampleKnobOfANamedInteger(t *testing.T) {
	t.Parallel()
	names := &enumMap{Values: []enumValue{{API: "1", Name: "Sunday"}, {API: "2", Name: "Monday"}}}
	f := knobField(t, "day", &model.Type{Kind: model.Integer}, `[2]`)
	f.intNames = names
	full, _, err := knobSpecs(t, &e2eFile{}, f)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(full), `{"day":"Monday"}`; got != want {
		t.Errorf("full spec = %s, want %s", got, want)
	}
	unnamed := knobField(t, "day", &model.Type{Kind: model.Integer}, `[9]`)
	unnamed.intNames = names
	_, _, err = knobSpecs(t, &e2eFile{}, unnamed)
	if shape := shapeOf(t, err, codeE2EInvalid); !strings.Contains(shape.msg, "has no name") {
		t.Errorf("message %q must say that the number has no name", shape.msg)
	}
}

// requiredByApi puts an optional field in the minimal spec. An arm of a group that allows none is set too.
func TestRequiredByAPIKnobSetsTheMinimalSpec(t *testing.T) {
	t.Parallel()
	needed := &crField{API: "needed", JSON: "needed", GoName: "Needed", Optional: true, typ: &model.Type{Kind: model.String},
		iac: &model.IaCHints{RequiredByAPI: true}}
	plain := &crField{API: "plain", JSON: "plain", GoName: "Plain", Optional: true, typ: &model.Type{Kind: model.String}}
	_, minimal, err := knobSpecs(t, &e2eFile{}, needed, plain)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(minimal), `{"needed":"sample-needed"}`; got != want {
		t.Errorf("minimal spec = %s, want %s", got, want)
	}

	a := objectField("a", model.Object, &crType{schema: "A"})
	b := objectField("b", model.Object, &crType{schema: "B"})
	b.iac = &model.IaCHints{RequiredByAPI: true}
	d := &kindData{Kind: "Thing", Spec: &crType{Name: "ThingSpec", Fields: []*crField{a, b}}}
	d.Spec.groups = []model.OneOfGroup{{Arms: []string{"a", "b"}, AllowNone: true}}
	v := &sampleValues{file: &e2eFile{}, used: map[string]bool{}}
	_, minimal, _, err = v.specs(d)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := specJSON(minimal), `{"b":{}}`; got != want {
		t.Errorf("minimal spec = %s, want %s", got, want)
	}
}
