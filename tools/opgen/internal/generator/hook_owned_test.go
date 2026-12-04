package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/issue"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// A field that a hook sets is not rendered, so the shared checks of its contract limits do not
// apply to it. A required string that the API accepts empty is no rule of the generated CR.
func TestRequiredEmptyStringBelowAHookFieldIsNotChecked(t *testing.T) {
	t.Parallel()
	spec := wrappedContract(t, true, true)
	_, err := renderWrapped(t, spec, setByHookFile(wrappedRenames))
	wantCode(t, err, "REQUIRED_VALUE_CAN_BE_EMPTY")
	if _, err := renderWrapped(t, spec, setByHookFile(
		"      title: {requestAs: heading}\n      note: {requestAs: extra.note, setByHook: true}\n      tag: {requestAs: extra.tag}\n")); err != nil {
		t.Fatalf("a string below the hook field is not checked: %v", err)
	}
}

// wrappedModeContract holds an enum whose business values do not use the prefix of its zero value,
// as the note of the resource.
func wrappedModeContract(t *testing.T) string {
	t.Helper()
	spec := strings.ReplaceAll(wrappedContract(t, true, false), "note: {type: string, x-coralogix-presence: true}", "note: {$ref: '#/components/schemas/WrappedMode'}")
	return spec + "    WrappedMode:\n      type: string\n      enum: [WRAPPED_MODE_UNSPECIFIED, FAST, SLOW]\n"
}

// An enum below a field that a hook sets is read with any value prefix: no enums line can name the
// spellings of values that the generator never renders, and the line would change no generated code.
func TestEnumBelowAHookFieldNeedsNoEnumsLine(t *testing.T) {
	t.Parallel()
	spec := wrappedModeContract(t)
	_, err := renderWrapped(t, spec, setByHookFile(wrappedRenames))
	wantCode(t, err, "ENUM_ZERO_INVALID")
	if _, err := renderWrapped(t, spec, setByHookFile(
		"      title: {requestAs: heading}\n      note: {requestAs: extra.note, setByHook: true}\n      tag: {requestAs: extra.tag}\n")); err != nil {
		t.Fatalf("an enum below the hook field has any prefix: %v", err)
	}
}

// A hook field exempts only the enum components below it. An enum component of another field keeps
// the strict prefix rule.
func TestEnumOfAnotherFieldKeepsThePrefixRule(t *testing.T) {
	t.Parallel()
	spec := strings.ReplaceAll(wrappedModeContract(t), "title: {type: string, x-coralogix-presence: true}", "title: {$ref: '#/components/schemas/WrappedOther'}")
	spec = strings.ReplaceAll(spec, "heading: {type: string, x-coralogix-presence: true}", "heading: {$ref: '#/components/schemas/WrappedOther'}")
	spec += "    WrappedOther:\n      type: string\n      enum: [WRAPPED_OTHER_UNSPECIFIED, ONE, TWO]\n"
	_, err := renderWrapped(t, spec, setByHookFile(
		"      title: {requestAs: heading}\n      note: {requestAs: extra.note, setByHook: true}\n      tag: {requestAs: extra.tag}\n"))
	wantCode(t, err, "ENUM_ZERO_INVALID")
}

// sendNullAsEmpty on a top-level field states what the server stores for an omitted value, so the
// contract need not declare a default for a field that Get requires and Create leaves optional.
func TestSendNullAsEmptyStatesTheOmittedValue(t *testing.T) {
	t.Parallel()
	spec := replaceOnce(t, wrappedIDBeside(t), "    WrappedThing:\n      type: object\n      required: [name]\n", "    WrappedThing:\n      type: object\n      required: [name, title]\n")
	rest := "      note: {requestAs: extra.note}\n      tag: {requestAs: extra.tag}\n"
	_, err := renderWrapped(t, spec, wrappedFile("      title: {requestAs: heading}\n"+rest))
	wantCode(t, err, "FIELD_SERVER_DEFAULT_UNDECLARED")
	files, err := renderWrapped(t, spec, wrappedFile("      title: {requestAs: heading, sendNullAsEmpty: true}\n"+rest))
	if err != nil {
		t.Fatal(err)
	}
	create := functionBody(t, string(files["api/coralogix/v1alpha1/wrappedthing_convert.go"]), ") toWrappedThingCreateCreate(")
	if !strings.Contains(create, `""`) {
		t.Errorf("an omitted title must be sent as empty:\n%s", create)
	}
}

// A spec field of a list type keeps a released field that is a plain slice. The list is the value
// itself, with omitempty.
func TestSpecFieldOfAListType(t *testing.T) {
	t.Parallel()
	file := func(fieldType string, value bool) string {
		v := ""
		if value {
			v = ", value: true"
		}
		return wrappedFile(wrappedRenames) + "spec:\n  names: {type: '" + fieldType + "'" + v + "}\nhooks: [beforeCreate, beforeUpdate]\n"
	}
	files, err := renderWrapped(t, wrappedIDBeside(t), file("[]string", true))
	if err != nil {
		t.Fatal(err)
	}
	if types := string(files["api/coralogix/v1alpha1/wrappedthing_types.go"]); !strings.Contains(types, "Names []string `json:\"names,omitempty\"`") {
		t.Errorf("the spec must hold the list itself:\n%s", types)
	}
	if _, err := renderWrapped(t, wrappedIDBeside(t), file("[]WrappedNoteSource", true)); err != nil {
		t.Fatalf("a list of a handwritten type: %v", err)
	}
	for name, text := range map[string]string{
		"a list without value":    file("[]string", false),
		"a list of a number":      file("[]int", true),
		"a list of a lower name":  file("[]note", true),
		"a map":                   file("map[string]string", true),
		"a pointer to a list":     file("*[]string", true),
		"a list of a list":        file("[][]string", true),
		"a bare string":           file("string", true),
		"a list of a qualified":   file("[]pkg.Name", true),
		"an unexported list type": file("[]noteSource", true),
	} {
		if _, err := overrides.Parse([]byte(text)); err == nil {
			t.Errorf("%s: the file parses", name)
		}
	}
}

// A spec field can state its description, which is its doc in the type and so its description in
// the CRD. Without it the field has none.
func TestSpecFieldDescription(t *testing.T) {
	t.Parallel()
	file := wrappedFile(wrappedRenames) + "spec:\n  names: {type: '[]string', value: true, description: The names that the hook reads.}\n  more: {type: '[]string', value: true}\nhooks: [beforeCreate, beforeUpdate]\n"
	files, err := renderWrapped(t, wrappedIDBeside(t), file)
	if err != nil {
		t.Fatal(err)
	}
	types := string(files["api/coralogix/v1alpha1/wrappedthing_types.go"])
	if !strings.Contains(types, "\t// The names that the hook reads.\n\t// +optional\n\tNames []string") {
		t.Errorf("the field must have its description:\n%s", types)
	}
	if !strings.Contains(types, "\t// +optional\n\tMore []string") {
		t.Errorf("a field without a description has only its markers:\n%s", types)
	}
}

// An enum that is the value of a map below a hook field is exempt too.
func TestEnumInAMapBelowAHookFieldNeedsNoEnumsLine(t *testing.T) {
	t.Parallel()
	spec := wrappedModeContract(t)
	spec = strings.ReplaceAll(spec, "note: {$ref: '#/components/schemas/WrappedMode'}", "note: {type: object, additionalProperties: {$ref: '#/components/schemas/WrappedMode'}}")
	_, err := renderWrapped(t, spec, setByHookFile(wrappedRenames))
	if err == nil {
		t.Fatal("without the hook field, the enum of the map keeps the prefix rule")
	}
	if _, err := renderWrapped(t, spec, setByHookFile(
		"      title: {requestAs: heading}\n      note: {requestAs: extra.note, setByHook: true}\n      tag: {requestAs: extra.tag}\n")); err != nil {
		t.Fatalf("an enum in a map below the hook field has any prefix: %v", err)
	}
}

// A request can hold the hook field at another path (requestAs), with an enum component of its own.
// The enums below that path are exempt from the prefix rule too. The shared model still wants the
// Create and Get enums to be one component, so the test looks only for the prefix error.
func TestEnumOfARequestPathBelowAHookFieldNeedsNoEnumsLine(t *testing.T) {
	t.Parallel()
	spec := wrappedModeContract(t)
	spec = replaceOnce(t, spec, "        note: {$ref: '#/components/schemas/WrappedMode'}\n        tag: {type: array, items: {type: string}}\n    WrappedThingCreate:",
		"        note: {$ref: '#/components/schemas/WrappedRequestMode'}\n        tag: {type: array, items: {type: string}}\n    WrappedThingCreate:")
	spec += "    WrappedRequestMode:\n      type: string\n      enum: [WRAPPED_MODE_UNSPECIFIED, FAST, SLOW]\n"
	_, err := renderWrapped(t, spec, setByHookFile(wrappedRenames))
	if err == nil || !strings.Contains(err.Error(), "zero-value prefix") {
		t.Fatalf("without the hook field, the request enum keeps the prefix rule: %v", err)
	}
	_, err = renderWrapped(t, spec, setByHookFile(
		"      title: {requestAs: heading}\n      note: {requestAs: extra.note, setByHook: true}\n      tag: {requestAs: extra.tag}\n"))
	if err != nil && strings.Contains(err.Error(), "zero-value prefix") {
		t.Fatalf("the enum at the request path has any prefix: %v", err)
	}
}

// A required string that the released CR accepts empty is named in requiredMayBeEmpty with a reason.
// The key drops the issue of the shared module for that field, and an entry that matches no issue is
// reported, so a stale line cannot stay.
func TestRequiredMayBeEmpty(t *testing.T) {
	t.Parallel()
	head := "resource: Thing\nmode: existing\nvalidators: {inferred: true}\n"
	valid, err := overrides.Parse([]byte(head + "requiredMayBeEmpty:\n  - {path: parseParameters.destinationField, reason: the released CRD accepts an empty string}\n"))
	if err != nil {
		t.Fatalf("a valid entry: %v", err)
	}
	empty := func(location string) issue.Issue {
		return issue.Issue{Code: "REQUIRED_VALUE_CAN_BE_EMPTY", Location: location}
	}
	report := emptyAcceptedIssues(issue.Report{
		empty("components.schemas.Thing.items.create[].rules[].parameters.parseParameters.destinationField"),
		empty("components.schemas.Thing.items.create[].rules[].parameters.parseParameters.rule"),
		{Code: "ENUM_ZERO_INVALID", Location: "components.schemas.Thing.parseParameters.destinationField"},
	}, valid)
	if len(report) != 2 || report[0].Location != "components.schemas.Thing.items.create[].rules[].parameters.parseParameters.rule" || report[1].Code != "ENUM_ZERO_INVALID" {
		t.Errorf("only the named field leaves the report: %v", report)
	}
	stale := emptyAcceptedIssues(issue.Report{empty("components.schemas.Thing.other.field")}, valid)
	if len(stale) != 2 || stale[1].Code != "OVERRIDE_UNUSED" {
		t.Errorf("an entry that matches no issue is reported: %v", stale)
	}
	for name, file := range map[string]string{
		"a new kind":    "resource: Thing\nmode: new\nrequiredMayBeEmpty:\n  - {path: a.b, reason: x}\n",
		"no reason":     head + "requiredMayBeEmpty:\n  - {path: a.b}\n",
		"a short path":  head + "requiredMayBeEmpty:\n  - {path: b, reason: x}\n",
		"a bad segment": head + "requiredMayBeEmpty:\n  - {path: 'a..b', reason: x}\n",
		"a repeat":      head + "requiredMayBeEmpty:\n  - {path: a.b, reason: x}\n  - {path: a.b, reason: y}\n",
	} {
		if _, err := overrides.Parse([]byte(file)); err == nil {
			t.Errorf("%s: the file parses", name)
		}
	}
}

// An ignored bool can have a Kubernetes default, which the CRD keeps as the released CR had it.
func TestIgnoredFieldDefault(t *testing.T) {
	t.Parallel()
	head := "resource: Thing\nmode: existing\nvalidators: {inferred: true}\ntypes:\n  ThingItem:\n    ignored:\n"
	if _, err := overrides.Parse([]byte(head + "      flag: {type: bool, default: 'true', doc: Ignored.}\n")); err != nil {
		t.Fatalf("a bool default: %v", err)
	}
	for name, field := range map[string]string{
		"a string default": "      note: {type: string, default: x, doc: Ignored.}\n",
		"a bad bool":       "      flag: {type: bool, default: maybe, doc: Ignored.}\n",
	} {
		if _, err := overrides.Parse([]byte(head + field)); err == nil {
			t.Errorf("%s: the file parses", name)
		}
	}
}
