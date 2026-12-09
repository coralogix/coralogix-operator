package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The request-level fields of a call are the AIP-155 idempotency key of Create and the AIP-163
// validate-only flag. An API that binds the whole request to the body (gRPC body: "*") sends them in
// the JSON body; an API that binds only the resource (body: "thing") sends them as query parameters.
// The synthetic BodyFlagThing has both in the body, and QueryKeyThing has both in the query
// (testdata/openapi.yaml). testdata/hooks/requestfields_check_test.go sends their writes to a fake
// API.

// The reconcile sends the key and never the flag. The check of the validation webhook sends the
// flag and never the key, so a backend that kept the key of a check cannot answer the real Create
// from it.
func TestRequestLevelFieldsGoWhereTheContractPutsThem(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		kind                     string
		create, check, update    []string
		notCreate, notCheck, not []string
	}{
		{
			kind:      "bodyflagthing",
			create:    []string{"requestid.ForObject(cr.UID)", "body.RequestId = ptr.To(requestID)", ".CreateBodyFlagThingRequest(*body).Execute()"},
			notCreate: []string{"ValidateOnly"},
			check:     []string{"body.ValidateOnly = ptr.To(true)", ".CreateBodyFlagThingRequest(*body).Execute()"},
			notCheck:  []string{"requestid", "RequestId"},
			update:    []string{"body.ValidateOnly = ptr.To(true)", ".ReplaceBodyFlagThingRequest(*body).Execute()"},
		},
		{
			kind:      "querykeything",
			create:    []string{"requestid.ForObject(cr.UID)", ".CreateQueryKeyThingRequest(*body).RequestId(requestID).Execute()"},
			notCreate: []string{"ValidateOnly", "body.RequestId"},
			check:     []string{".CreateQueryKeyThingRequest(*body).ValidateOnly(true).Execute()"},
			notCheck:  []string{"requestid", "RequestId"},
			update:    []string{".ReplaceQueryKeyThingRequest(*body).ValidateOnly(true).Execute()"},
			not:       []string{"body.ValidateOnly"},
		},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			controller := readGenerated(t, root, controllerDir+"/"+tc.kind+"_controller.go")
			for _, part := range []struct {
				fn        string
				want, not []string
			}{
				{") HandleCreation(", tc.create, tc.notCreate},
				{") HandleUpdate(", nil, []string{"ValidateOnly"}},
				{") checkCreate(", tc.check, tc.notCheck},
				{") checkUpdate(", tc.update, nil},
			} {
				body := functionBody(t, controller, part.fn)
				for _, want := range part.want {
					if !strings.Contains(body, want) {
						t.Errorf("%s misses %q:\n%s", part.fn, want, body)
					}
				}
				for _, not := range part.not {
					if strings.Contains(body, not) {
						t.Errorf("%s has %q:\n%s", part.fn, not, body)
					}
				}
			}
			for _, not := range tc.not {
				if strings.Contains(controller, not) {
					t.Errorf("the controller has %q", not)
				}
			}
			if e2e := readGenerated(t, root, e2eDir+"/"+tc.kind+"_generated_test.go"); !strings.Contains(e2e, "when the status id is lost") {
				t.Error("the live test has no adoption step for the idempotency key")
			}
		})
	}
}

// The key and the flag are no fields of the CR: the type, the CRD of the golden run, the sample,
// the manifest, the conversion, and the coverage count do not name them.
func TestRequestLevelFieldsAreNoCRFields(t *testing.T) {
	t.Parallel()
	golden := filepath.Join("testdata", "golden")
	for _, kind := range []struct{ lower, name, plural string }{{"bodyflagthing", "BodyFlagThing", "bodyflagthings"}, {"querykeything", "QueryKeyThing", "querykeythings"}} {
		for _, path := range []string{
			filepath.Join(golden, apiDir, kind.lower+"_types.go"),
			filepath.Join(golden, apiDir, kind.lower+"_convert.go"),
			filepath.Join(golden, controllerDir, kind.lower+"_coverage_test.go"),
			filepath.Join(golden, "config", "samples", "v1alpha1", "generated", kind.lower+".yaml"),
			filepath.Join(golden, "manifests", kind.name+".json"),
			filepath.Join("testdata", "crd", "coralogix.com_"+kind.plural+".yaml"),
		} {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			text := strings.ToLower(string(data))
			for _, name := range []string{"validateonly", "validate_only", "requestid", "request_id"} {
				if strings.Contains(text, name) {
					t.Errorf("%s names %s", path, name)
				}
			}
		}
	}
}

// Many released APIs put the flag beside a request wrapper ({"item": {...}, "validateOnly": true}).
// It needs no requestValues line, and the check sets it in the body. A line for it is an error: only
// the check sends the flag.
func TestValidateOnlyBesideARequestWrapper(t *testing.T) {
	t.Parallel()
	contract, err := os.ReadFile(filepath.Join("testdata", "wrapped.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	spec := string(contract)
	spec = replaceOnce(t, spec, "                label: {type: string}\n                requestId: {type: string}\n      responses:\n        '200': {description: Created",
		"                label: {type: string}\n                requestId: {type: string}\n                validateOnly: {type: boolean}\n      responses:\n        '200': {description: Created")
	spec = replaceOnce(t, spec, "                id: {type: string}\n                label: {type: string}\n                requestId: {type: string}\n",
		"                id: {type: string}\n                label: {type: string}\n                requestId: {type: string}\n                validate_only: {type: boolean}\n")
	files, err := renderWrapped(t, spec, wrappedFile(""))
	if err != nil {
		t.Fatal(err)
	}
	controller := string(files[controllerDir+"/wrappedthing_controller.go"])
	for _, fn := range []string{") checkCreate(", ") checkUpdate("} {
		if body := functionBody(t, controller, fn); !strings.Contains(body, "body.ValidateOnly = ptr.To(true)") {
			t.Errorf("%s does not set the flag in the body:\n%s", fn, body)
		}
	}
	for _, fn := range []string{") HandleCreation(", ") HandleUpdate("} {
		if body := functionBody(t, controller, fn); strings.Contains(body, "ValidateOnly") {
			t.Errorf("%s sends the flag:\n%s", fn, body)
		}
	}
	if types := string(files[apiDir+"/wrappedthing_types.go"]); strings.Contains(strings.ToLower(types), "validateonly") {
		t.Errorf("the CR has a field for the flag:\n%s", types)
	}

	file := strings.Replace(wrappedFile(""), "      label: {source: spec.name}\n", "      label: {source: spec.name}\n      validateOnly: {source: omit}\n", 1)
	_, err = renderWrapped(t, spec, file)
	if err == nil || !strings.Contains(err.Error(), codeOverrideInvalid) || !strings.Contains(err.Error(), "api.requestValues.create.validateOnly") {
		t.Fatalf("want %s on api.requestValues.create.validateOnly, got %v", codeOverrideInvalid, err)
	}
}
