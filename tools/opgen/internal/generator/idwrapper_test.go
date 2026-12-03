package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// The API holds the id inside a one-property object, as the id of a team is. The behavior file has
// the two lines that the contract does not state: the operations, and the property that holds only
// the id in the Create response.
const boxedIDThingOverrides = `resource: BoxedIdThing
mode: existing
validators: {inferred: true}
api:
  operations:
    create: BoxedIdThingsService_CreateBoxedIdThing
    get: BoxedIdThingsService_GetBoxedIdThing
    update: BoxedIdThingsService_UpdateBoxedIdThing
    delete: BoxedIdThingsService_DeleteBoxedIdThing
  idProperty: thingId
  createResponseOnlyIDProperty: thingId
unwrap: [BoxedId]
`

func renderBoxedIDThing(t *testing.T, behavior string) (map[string][]byte, error) {
	t.Helper()
	return renderBoxedIDThingE2E(t, behavior, &e2eFile{})
}

func renderBoxedIDThingE2E(t *testing.T, behavior string, e2e *e2eFile) (map[string][]byte, error) {
	t.Helper()
	contract, err := os.ReadFile(filepath.Join("testdata", "boxedidthing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := overrides.Parse([]byte(behavior))
	if err != nil {
		t.Fatal(err)
	}
	entry := kindEntry{Kind: "BoxedIdThing", Resource: "BoxedIdThing"}
	doc, err := (&documents{raw: contract}).forKind(entry, file)
	if err != nil {
		t.Fatal(err)
	}
	v, err := validate(doc, entry, source.SDKModule, operatorModule, e2e, file)
	if err != nil {
		return nil, err
	}
	files, _, err := renderOne(v, operatorModule)
	return files, err
}

func TestIDInsideAWrapperIsReadFromTheCreateResponse(t *testing.T) {
	files, err := renderBoxedIDThing(t, boxedIDThingOverrides)
	if err != nil {
		t.Fatal(err)
	}
	controller := string(files["internal/controller/coralogix/v1alpha1/boxedidthing_controller.go"])
	for _, want := range []string{
		"resp.ThingId.Id == nil",
		"idValue := *resp.ThingId.Id",
		"id := strconv.FormatInt(int64(idValue), 10)",
		"strconv.ParseInt(id, 10, 64)",
	} {
		if !strings.Contains(controller, want) {
			t.Errorf("controller misses %q", want)
		}
	}
	// The SDK id is inside the wrapper, so the CR has no field for it.
	types := string(files["api/coralogix/v1alpha1/boxedidthing_types.go"])
	if strings.Contains(types, "ThingId") {
		t.Error("the CR must not show the id")
	}
}

func TestIDInsideAWrapperNeedsACreateResponseThatHoldsOnlyTheID(t *testing.T) {
	_, err := renderBoxedIDThing(t, strings.Replace(boxedIDThingOverrides, "  createResponseOnlyIDProperty: thingId\n", "", 1))
	if err == nil {
		t.Fatal("a wrapped id with no create response id must stop the run")
	}
}

// The API answers a Get of a deleted resource with a 400, not a 404. The key gone makes the live
// tests read that answer as a missing resource, besides a 404.
func TestGoneAnswerIsReadAsAMissingResource(t *testing.T) {
	files, err := renderBoxedIDThingE2E(t, boxedIDThingOverrides, &e2eFile{Gone: &e2eGone{Status: 400, Message: " Not Found "}})
	if err != nil {
		t.Fatal(err)
	}
	test := string(files["tests/e2e/boxedidthing_generated_test.go"])
	for _, want := range []string{
		"func boxedIdThingGone(httpResp *http.Response, err error) bool {",
		"cxsdk.Code(apiErr) == 400",
		`"not found")`,
		"return boxedIdThingGone(httpResp, err)",
		"if boxedIdThingGone(httpResp, err) {",
	} {
		if !strings.Contains(test, want) {
			t.Errorf("the e2e test misses %q", want)
		}
	}
	// Every wait for a deletion reads the gone answer, the adoption step included: the kind has an
	// idempotency key, so it has that step.
	if !strings.Contains(test, "adopts the remote BoxedIdThing") {
		t.Fatal("the kind has no adoption step to check")
	}
	if strings.Contains(test, "return cxsdk.IsNotFound(cxsdk.NewAPIError(httpResp, err))") {
		t.Error("a wait for a deletion reads only a 404, and ignores the gone key")
	}
	plain, err := renderBoxedIDThing(t, boxedIDThingOverrides)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plain["tests/e2e/boxedidthing_generated_test.go"]), "Gone(") {
		t.Error("a kind with no gone key reads only a 404 as missing")
	}
}

func TestGoneNeedsAClientErrorAndAMessage(t *testing.T) {
	for name, gone := range map[string]*e2eGone{
		"404 is read already":     {Status: 404, Message: "not found"},
		"a server error":          {Status: 500, Message: "not found"},
		"no message":              {Status: 400},
		"a message of only blank": {Status: 400, Message: "  "},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := renderBoxedIDThingE2E(t, boxedIDThingOverrides, &e2eFile{Gone: gone})
			wantCode(t, err, codeE2EInvalid)
		})
	}
}
