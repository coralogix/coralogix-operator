package generator

import (
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

const thingPoliciesSDKFile = "go/openapi/gen/thing_policies_service/thing_policies.go"

// A resource that is the whole list of an API (one write replaces every item) has facts that the
// contract does not state. Its manifest carries them in the block "api", so a renderer builds the
// same model that the generator built. The CR shows the API differently in four ways, and the manifest
// says each of them with a fact of its own: an object whose fields sit beside its siblings, a string
// that holds a list, a boolean that has the opposite meaning, and (for a kind with a reference) a
// path into the reference object.
func TestOverwriteKindManifestSaysHowTheCRShowsTheAPI(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	m := readManifest(t, root, "ThingPolicies")
	if m.FormatVersion != 2 {
		t.Errorf("a manifest with an api block and the new facts has format version 2, got %d", m.FormatVersion)
	}
	if m.API == nil || m.API.Overwrite == nil || m.API.RequestWrappers["ThingPolicy"] != "item" ||
		m.API.RequestNames["ThingPolicy.enabled"] != "disabled" || !slices.Equal(m.API.RequestNegated, []string{"ThingPolicy.enabled"}) {
		t.Errorf("the api block lacks a fact of the policy: %+v", m.API)
	}
	if got := entryOf(t, m, "policies[].enabled"); got.Target != "policies[].disabled" || !got.Negate {
		t.Errorf("a boolean that the CR shows as its opposite: %+v", got)
	}
	if got := entryOf(t, m, "policies[].tags"); got.Target != "policies[].tags" || got.JoinedBy != "," || got.Collection != manifest.CollectionList {
		t.Errorf("a string that the CR shows as a list: %+v", got)
	}
	if got := entryOf(t, m, "policies[].level"); !slices.Equal(got.AbsentWhenSet, []string{"policies[].enabled", "policies[].tags"}) {
		t.Errorf("a field that the service fills when a sibling holds a value: %+v", got)
	}
	if got := entryOf(t, m, "policies[].rules"); !got.Inline || got.Target != "" || got.Omit != "" {
		t.Errorf("an object that has no place in the CR: %+v", got)
	}
	if got := entryOf(t, m, "policies[].rules.pattern"); got.Target != "policies[].pattern" {
		t.Errorf("a field of an inlined object has its target in the owner: %+v", got)
	}
	// A computed field of the inlined component is omitted as in any other object.
	if got := entryOf(t, m, "policies[].otherRules"); got.Omit != manifest.OmitComputed {
		t.Errorf("the arm that the CR does not hold: %+v", got)
	}
}

// A resource that the contract alone describes keeps format version 1 and has no api block, so a
// reader of version 1 still reads its manifest.
func TestKindThatNeedsNoNewFactKeepsFormatVersionOne(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"Thing", "ItemThing", "SettingThing"} {
		m := readManifest(t, root, kind)
		if m.FormatVersion != 1 || m.API != nil {
			t.Errorf("%s: version %d, api %+v", kind, m.FormatVersion, m.API)
		}
	}
}

// A later contract adds an optional field to the inlined object and to its owner, and a value to an
// enum. The kind takes each with no new line: the manifest shows the new field of the inlined object
// at the owner, and the enum has the new spelling.
func TestOverwriteKindManifestTakesNewFieldsWithoutOverrides(t *testing.T) {
	t.Parallel()
	editAPI := func(s string) string {
		s = replaceOnce(t, s, "        pattern: {type: string, minLength: 1, x-coralogix-presence: true}\n",
			"        pattern: {type: string, minLength: 1, x-coralogix-presence: true}\n        note: {type: string, x-coralogix-presence: true}\n")
		s = replaceOnce(t, s, "      enum: [THING_POLICY_LEVEL_UNSPECIFIED, THING_POLICY_LEVEL_LOW, THING_POLICY_LEVEL_HIGH]",
			"      enum: [THING_POLICY_LEVEL_UNSPECIFIED, THING_POLICY_LEVEL_LOW, THING_POLICY_LEVEL_HIGH, THING_POLICY_LEVEL_MEDIUM]")
		// A new optional string beside the others, in the response and in the write item.
		s = replaceOnce(t, s, "        level: {$ref: '#/components/schemas/ThingPolicyLevel'}\n        rules: {$ref: '#/components/schemas/ThingPolicyRules'}\n",
			"        level: {$ref: '#/components/schemas/ThingPolicyLevel'}\n        owner: {type: string, x-coralogix-presence: true}\n        rules: {$ref: '#/components/schemas/ThingPolicyRules'}\n")
		return replaceOnce(t, s, "        disabled: {type: boolean}\n        tags: {type: string, maxLength: 200, x-coralogix-presence: true}\n        level: {$ref: '#/components/schemas/ThingPolicyLevel'}\n    ThingPolicyLevel:",
			"        disabled: {type: boolean}\n        tags: {type: string, maxLength: 200, x-coralogix-presence: true}\n        level: {$ref: '#/components/schemas/ThingPolicyLevel'}\n        owner: {type: string, x-coralogix-presence: true}\n    ThingPolicyLevel:")
	}
	editSDK := func(s string) string {
		s = replaceOnce(t, s, "\tTHINGPOLICYLEVEL_THING_POLICY_LEVEL_HIGH        ThingPolicyLevel = \"THING_POLICY_LEVEL_HIGH\"\n",
			"\tTHINGPOLICYLEVEL_THING_POLICY_LEVEL_HIGH        ThingPolicyLevel = \"THING_POLICY_LEVEL_HIGH\"\n\tTHINGPOLICYLEVEL_THING_POLICY_LEVEL_MEDIUM      ThingPolicyLevel = \"THING_POLICY_LEVEL_MEDIUM\"\n")
		s = replaceOnce(t, s, "type ThingPolicyRules struct {\n", "type ThingPolicyRules struct {\n\tNote *string `json:\"note,omitempty\"`\n")
		s = replaceOnce(t, s, "type ThingPolicy struct {\n", "type ThingPolicy struct {\n\tOwner *string `json:\"owner,omitempty\"`\n")
		return replaceOnce(t, s, "type CreateThingPolicyItem struct {\n", "type CreateThingPolicyItem struct {\n\tOwner *string `json:\"owner,omitempty\"`\n")
	}
	root, input := editedRoot(t, editAPI, thingPoliciesSDKFile, editSDK)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatalf("a new field stops the generator: %v", err)
	}
	m := readManifest(t, root, "ThingPolicies")
	if got := entryOf(t, m, "policies[].rules.note"); got.Target != "policies[].note" {
		t.Errorf("a new field of the inlined object: %+v", got)
	}
	if got := entryOf(t, m, "policies[].owner"); got.Target != "policies[].owner" {
		t.Errorf("a new field of the owner: %+v", got)
	}
	level := entryOf(t, m, "policies[].level")
	if len(level.AbsentWhenSet) != 2 {
		t.Errorf("the line of the field stays: %+v", level)
	}
	if got := level.Enum["THING_POLICY_LEVEL_MEDIUM"]; got == nil || *got != "medium" {
		t.Errorf("a new enum value has a spelling: %v", level.Enum)
	}
}

// The facts of the manifest depend on the shape of the CR field, never on a name.
func TestManifestGuardsOfTheNewFacts(t *testing.T) {
	t.Parallel()
	str := &model.Type{Kind: model.String}
	if !joinsString(str) {
		t.Error("a plain string can be shown as a list")
	}
	for name, typ := range map[string]*model.Type{
		"an enum":   {Kind: model.Enum},
		"a bool":    {Kind: model.Bool},
		"a date":    {Kind: model.String, Format: "date-time"},
		"a wrapped": {Kind: model.String, Wrappers: []model.Wrapper{{}}},
	} {
		if joinsString(typ) {
			t.Errorf("%s cannot be shown as a list", name)
		}
	}
	idRef := &crField{refForm: refNamedBackendOnly, GoType: "*ArchiveRetention"}
	if !backendOnlyID(str, idRef) {
		t.Error("a string id that the CR holds in backendRef.id needs no fact")
	}
	for name, c := range map[string]struct {
		typ *model.Type
		cr  *crField
	}{
		"an integer id":          {&model.Type{Kind: model.Integer}, idRef},
		"a numeric reference":    {str, &crField{refForm: refNamedBackendOnly, refIDType: "int64"}},
		"a list of ids":          {str, &crField{refForm: refNamedBackendOnly, GoType: "[]ArchiveRetention"}},
		"a reference with a CR":  {str, &crField{refForm: "named"}},
		"a split reference":      {str, &crField{refForm: "split"}},
		"a resource-only form":   {str, &crField{refForm: "resourceRefOnly"}},
		"a reference with no id": {str, &crField{}},
	} {
		if backendOnlyID(c.typ, c.cr) {
			t.Errorf("%s needs a CR reference that the format cannot state", name)
		}
	}
	if err := checkShape("things[].owner", str, &crField{ref: "Owner", refForm: "named"}); err == nil || !strings.Contains(err.Error(), "reference") {
		t.Errorf("a reference with a CR arm stays refused: %v", err)
	}
}
