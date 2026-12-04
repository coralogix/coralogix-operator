package generator

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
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
	t.Parallel()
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
	t.Parallel()
	_, err := renderBoxedIDThing(t, strings.Replace(boxedIDThingOverrides, "  createResponseOnlyIDProperty: thingId\n", "", 1))
	if err == nil {
		t.Fatal("a wrapped id with no create response id must stop the run")
	}
}

// The API answers a Get of a deleted resource with a 400, not a 404. The key gone makes the live
// tests read that answer as a missing resource, besides a 404.
func TestGoneAnswerIsReadAsAMissingResource(t *testing.T) {
	t.Parallel()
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

// The controller reads the answer too: a CR whose remote was deleted must delete, and a remote that
// disappears while the CR stays must be created again. Without the key only a 404 counts.
func TestGoneAnswerIsReadByTheController(t *testing.T) {
	t.Parallel()
	files, err := renderBoxedIDThingE2E(t, boxedIDThingOverrides, &e2eFile{Gone: &e2eGone{Status: 400, Message: "not found"}})
	if err != nil {
		t.Fatal(err)
	}
	controller := string(files["internal/controller/coralogix/v1alpha1/boxedidthing_controller.go"])
	update := functionBody(t, controller, ") HandleUpdate")
	del := functionBody(t, controller, ") HandleDeletion")
	for name, want := range map[string]struct{ body, text string }{
		"the helper":    {controller, "func boxedIdThingGone(apiErr error) bool {"},
		"the status":    {controller, "cxsdk.Code(apiErr) == 400"},
		"update marker": {update, "errors.Join(coralogixreconciler.ErrRemoteResourceNotFound, apiErr)"},
		"update check":  {update, "if boxedIdThingGone(apiErr) {"},
		"delete check":  {del, "!boxedIdThingGone(apiErr)"},
	} {
		if !strings.Contains(want.body, want.text) {
			t.Errorf("%s: the controller misses %q", name, want.text)
		}
	}
	plain, err := renderBoxedIDThing(t, boxedIDThingOverrides)
	if err != nil {
		t.Fatal(err)
	}
	other := string(plain["internal/controller/coralogix/v1alpha1/boxedidthing_controller.go"])
	if strings.Contains(other, "Gone(") || strings.Contains(other, "ErrRemoteResourceNotFound") {
		t.Error("a kind with no gone key reads only a 404 as missing")
	}
	if !strings.Contains(functionBody(t, other, ") HandleDeletion"), "!cxsdk.IsNotFound(apiErr)") {
		t.Error("a kind with no gone key must keep the 404 check on Delete")
	}
}

// The message is written into Go source, so a quote or a backslash in it must not break the file.
func TestGoneMessageIsQuotedInTheGeneratedGo(t *testing.T) {
	t.Parallel()
	message := `no "such" team \ gone`
	files, err := renderBoxedIDThingE2E(t, boxedIDThingOverrides, &e2eFile{Gone: &e2eGone{Status: 400, Message: message}})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"tests/e2e/boxedidthing_generated_test.go", "internal/controller/coralogix/v1alpha1/boxedidthing_controller.go"} {
		src := files[path]
		if _, err := parser.ParseFile(token.NewFileSet(), path, src, parser.AllErrors); err != nil {
			t.Errorf("%s does not parse: %v", path, err)
		}
		if !strings.Contains(string(src), strconvQuote(message)) {
			t.Errorf("%s does not hold the quoted message", path)
		}
	}
}

func strconvQuote(s string) string { return strconv.Quote(strings.ToLower(s)) }

// An API that only a key of a certain kind may call answers 403 to any other key. skipOnForbidden
// makes the live tests skip then, so a run with the wrong key does not fail.
func TestSkipOnForbiddenSkipsTheLiveTests(t *testing.T) {
	t.Parallel()
	reason := "the API takes only an organization key"
	files, err := renderBoxedIDThingE2E(t, boxedIDThingOverrides, &e2eFile{SkipOnForbidden: reason})
	if err != nil {
		t.Fatal(err)
	}
	test := string(files["tests/e2e/boxedidthing_generated_test.go"])
	for _, want := range []string{
		"skipBoxedIdThingWhenForbidden(ctx, apiClient)",
		"func skipBoxedIdThingWhenForbidden(ctx context.Context, apiClient ",
		"int64(1)).Execute()",
		"== http.StatusForbidden",
		`Skip("the API takes only an organization key")`,
		// A 403 in CI means a misconfigured key: the tests fail there, and skip only locally.
		`if os.Getenv("CI") != "" {`,
		`Fail("the API key of this job may not use the BoxedIdThing API: " + "the API takes only an organization key")`,
		// The specs leave the shared jobs: make e2e-tests filters this label out.
		`Label("org-key")`,
	} {
		if !strings.Contains(test, want) {
			t.Errorf("the e2e test misses %q", want)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "e2e.go", test, parser.AllErrors); err != nil {
		t.Errorf("the e2e test does not parse: %v", err)
	}
	plain, err := renderBoxedIDThing(t, boxedIDThingOverrides)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plain["tests/e2e/boxedidthing_generated_test.go"]), "WhenForbidden") {
		t.Error("a kind with no skipOnForbidden key skips nothing")
	}
	_, err = renderBoxedIDThingE2E(t, boxedIDThingOverrides, &e2eFile{SkipOnForbidden: "   "})
	wantCode(t, err, codeE2EInvalid)
}

func TestGoneNeedsAClientErrorAndAMessage(t *testing.T) {
	t.Parallel()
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

// A kind that only an organization key may use keeps its coverage steps. They carry the label
// org-key too: the shards leave it out and the org-key job runs it. Thing has coverage steps.
func TestSkipOnForbiddenLabelsTheCoverageSpecsToo(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	writeThingE2E(t, root, "values:\n  destinations: [https://example.com]\nskipOnForbidden: the API takes only an organization key\n")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	test := readGenerated(t, root, "tests/e2e/thing_generated_test.go")
	for _, want := range []string{
		`Describe("Thing (generated)", Ordered, Label("org-key"), func() {`,
		`Describe("Thing (coverage)", Ordered, Label("coverage", "org-key"), func() {`,
	} {
		if !strings.Contains(test, want) {
			t.Errorf("the e2e test misses %q", want)
		}
	}
	if n := strings.Count(test, "skipThingWhenForbidden(ctx, apiClient)"); n != 2 {
		t.Errorf("both Describes must check the access, got %d calls", n)
	}
	shards := readGenerated(t, root, "tests/e2e/coverage-shards.yaml")
	if strings.Contains(shards, "coverage-thing-") {
		t.Errorf("a shard lists a step of the org-key kind:\n%s", shards)
	}
	if !strings.Contains(shards, "coverage && !org-key") {
		t.Errorf("the rest shard must leave out the org-key label:\n%s", shards)
	}
}
