package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/source"
	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// The validate_only parameters of the ValidateThing contract (testdata/openapi.yaml).
const (
	createValidateOnlyParam = `      operationId: ValidateThingsService_CreateValidateThing
      parameters:
        - name: validateOnly
          in: query
          required: false
          schema: {type: boolean}
`
	updateValidateOnlyParam = `        - name: validate_only
          in: query
          required: false
          schema: {type: boolean}
`
	validateThingController = "/validatething_controller.go"
	validateThingRule       = "          - validatethings\n"
)

// generateValidateThing generates the synthetic root from the contract with the parameters of
// remove taken out, and returns the root.
func generateValidateThing(t *testing.T, remove ...string) string {
	t.Helper()
	root, input := syntheticRoot(t)
	spec := string(input.OpenAPI)
	for _, param := range remove {
		replacement := ""
		if param == createValidateOnlyParam {
			replacement = "      operationId: ValidateThingsService_CreateValidateThing\n"
		}
		spec = replaceOnce(t, spec, param, replacement)
	}
	input.OpenAPI = []byte(spec)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	return root
}

// A kind whose contract has no validate_only generates the code that it generated before the
// parameter existed: the golden controller without its check, no registry entry, and no rule.
func TestValidateOnlyAbsentGeneratesNoCheck(t *testing.T) {
	t.Parallel()
	root := generateValidateThing(t, createValidateOnlyParam, updateValidateOnlyParam)
	golden, err := os.ReadFile(filepath.Join("testdata", "golden", controllerDir+validateThingController))
	if err != nil {
		t.Fatal(err)
	}
	want := replaceOnce(t, string(golden), "\t\"github.com/coralogix/coralogix-operator/v2/internal/validateonly\"\n", "")
	cut := strings.Index(want, "\n// CheckWrite sends")
	if cut < 0 {
		t.Fatal("the golden controller has no CheckWrite")
	}
	want = want[:cut]
	if got := readGenerated(t, root, controllerDir+validateThingController); got != want {
		t.Errorf("the controller without validate_only differs from the golden one without its check:\n%s", firstDifference(want, got))
	}
	if registry := readGenerated(t, root, controllerDir+"/generated_registry.go"); strings.Contains(registry, "return &coralogixv1alpha1.ValidateThing{}") {
		t.Error("the registry lists a check of ValidateThing")
	}
	if chart := readGenerated(t, root, helmValidationWebhook); strings.Contains(chart, validateThingRule) {
		t.Error("the webhook rules list validatethings")
	}
}

// A kind with validate_only on one call checks only the write of that call. The other write is
// allowed with no request.
func TestValidateOnlyOnOneCall(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		remove  string
		has     string
		lacks   string
		comment string
	}{
		"create only": {updateValidateOnlyParam, "func (r *ValidateThingReconciler) checkCreate(", "checkUpdate", "// The Update call of the API has no validate_only."},
		"update only": {createValidateOnlyParam, "func (r *ValidateThingReconciler) checkUpdate(", "checkCreate", "// The Create call of the API has no validate_only."},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := generateValidateThing(t, tc.remove)
			controller := readGenerated(t, root, controllerDir+validateThingController)
			for _, want := range []string{tc.has, tc.comment, ".ValidateOnly(true).Execute()"} {
				if !strings.Contains(controller, want) {
					t.Errorf("the controller lacks %q", want)
				}
			}
			if strings.Contains(controller, tc.lacks) {
				t.Errorf("the controller has %s", tc.lacks)
			}
			if chart := readGenerated(t, root, helmValidationWebhook); !strings.Contains(chart, validateThingRule) {
				t.Error("the webhook rules do not list validatethings")
			}
		})
	}
}

// The check sends the call of the reconcile with validate_only=true, after the same hooks.
func TestValidateOnlyCheckSendsTheReconcileCall(t *testing.T) {
	t.Parallel()
	golden, err := os.ReadFile(filepath.Join("testdata", "golden", controllerDir+validateThingController))
	if err != nil {
		t.Fatal(err)
	}
	controller := string(golden)
	for _, call := range []string{
		"r.Client.ValidateThingsServiceCreateValidateThing(ctx).CreateValidateThingRequest(*body)",
		"r.Client.ValidateThingsServiceUpdateValidateThing(ctx, id).UpdateValidateThingRequest(*body).UpdateMask(coralogixv1alpha1.ValidateThingUpdateMask)",
	} {
		if !strings.Contains(controller, call+".Execute()") || !strings.Contains(controller, call+".ValidateOnly(true).Execute()") {
			t.Errorf("the reconcile and the check do not both send %s", call)
		}
	}
	for _, hook := range []string{"r.validate(ctx, log, cr)", "r.beforeCreate(ctx, log, cr, body)", "r.beforeUpdate(ctx, log, cr, body)"} {
		if strings.Count(controller, hook) < 2 {
			t.Errorf("the check does not run %s", hook)
		}
	}
	// The check writes no status: only HandleCreation sets it.
	check := controller[strings.Index(controller, "\n// CheckWrite sends"):]
	if strings.Contains(check, "cr.Status =") || strings.Contains(check, "cr.Status.ID =") {
		t.Error("the check writes the status")
	}
}

func TestValidateOnlyNote(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		resource   model.Resource
		data       kindData
		updateOnly bool
		want       string
	}{
		{"no parameter", model.Resource{}, kindData{}, false, ""},
		{"both calls", model.Resource{CreateValidateOnly: true, UpdateValidateOnly: true}, kindData{CreateValidateOnly: "ValidateOnly", UpdateValidateOnly: "ValidateOnly"}, false, ""},
		{"create only", model.Resource{CreateValidateOnly: true}, kindData{CreateValidateOnly: "ValidateOnly"}, false, "the validate-only check covers Create only: Update has no validate_only"},
		{"update only", model.Resource{UpdateValidateOnly: true}, kindData{UpdateValidateOnly: "ValidateOnly"}, false, "the validate-only check covers Update only: Create has no validate_only"},
		{"update path with update", model.Resource{UpdateValidateOnly: true}, kindData{UpdateValidateOnly: "ValidateOnly"}, true, ""},
		{"update path with create only", model.Resource{CreateValidateOnly: true}, kindData{}, true, "no validate-only check: a reconcile sends only Update, and Update has no validate_only"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := validateOnlyNote(&tc.resource, &tc.data, tc.updateOnly); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// The rules hold one entry for each API version with a checked kind, in the order of the kinds.
func TestValidateOnlyRules(t *testing.T) {
	t.Parallel()
	got := validateOnlyRules([]*kindData{
		{Plural: "things", UpdateValidateOnly: "ValidateOnly"},
		{Plural: "plainthings"},
		{Plural: "betathings", Version: "v1beta1", CreateValidateOnly: "ValidateOnly"},
		{Plural: "otherthings", CreateValidateOnly: "ValidateOnly"},
	})
	want := `      - apiGroups:
          - coralogix.com
        apiVersions:
          - v1alpha1
        operations:
          - CREATE
          - UPDATE
        resources:
          - things
          - otherthings
        scope: Namespaced
      - apiGroups:
          - coralogix.com
        apiVersions:
          - v1beta1
        operations:
          - CREATE
          - UPDATE
        resources:
          - betathings
        scope: Namespaced
`
	if got != want {
		t.Errorf("rules:\n%s", firstDifference(want, got))
	}
	if got := validateOnlyRules([]*kindData{{Plural: "plainthings"}}); got != "" {
		t.Errorf("rules without a checked kind: %q", got)
	}
}

// renderValidateThingVariant renders the controller of ValidateThing after change edits its
// generator data. It covers shapes that no fixture kind with validate_only has yet.
func renderValidateThingVariant(t *testing.T, change func(*kindData)) string {
	t.Helper()
	contract, err := os.ReadFile(filepath.Join("testdata", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	override, err := os.ReadFile(filepath.Join("testdata", "root", "tools", "opgen", "kinds", "validatething", "behavior-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := overrides.Parse(override)
	if err != nil {
		t.Fatal(err)
	}
	entry := kindEntry{Kind: "ValidateThing", Resource: "ValidateThing"}
	doc, err := (&documents{raw: contract}).forKind(entry, file)
	if err != nil {
		t.Fatal(err)
	}
	v, err := validate(doc, entry, source.SDKModule, operatorModule, &e2eFile{}, file)
	if err != nil {
		t.Fatal(err)
	}
	d, err := buildKind(v.resource, v.refs, v.entry, operatorModule, v.file, v.updateIDOutsideWrapper, v.createFlat, v.wrapperFields, v.plain)
	if err != nil {
		t.Fatal(err)
	}
	ix, err := indexRefs(v.refs)
	if err != nil {
		t.Fatal(err)
	}
	full, _, e2e, err := buildValues(d, ix, v.e2e)
	if err != nil {
		t.Fatal(err)
	}
	d.E2E = e2e
	change(d)
	files, err := renderKind(d, full)
	if err != nil {
		t.Fatal(err)
	}
	for path, data := range files {
		if strings.HasSuffix(path, validateThingController) {
			return string(data)
		}
	}
	t.Fatal("no controller was rendered")
	return ""
}

// checkOf returns the part of a controller from CheckWrite to the end.
func checkOf(t *testing.T, controller string) string {
	t.Helper()
	at := strings.Index(controller, "\n// CheckWrite sends")
	if at < 0 {
		t.Fatal("the controller has no CheckWrite")
	}
	return controller[at:]
}

// A singleton that always exists sends the Update of the reconcile, with the mask of the set fields,
// and sends nothing when no field is set, as the reconcile does.
func TestValidateOnlyCheckAlwaysExists(t *testing.T) {
	t.Parallel()
	controller := renderValidateThingVariant(t, func(d *kindData) {
		// convert.go makes every kind that always exists a statusless singleton.
		d.Singleton, d.AlwaysExists, d.StatuslessSingleton = true, true, true
		d.CreateValidateOnly = "" // the API has no Create call
	})
	check := checkOf(t, controller)
	call := "r.Client.ValidateThingsServiceUpdateValidateThing(ctx).UpdateValidateThingRequest(*body).UpdateMask(mask)"
	if !strings.Contains(controller[:len(controller)-len(check)], call+".Execute()") || !strings.Contains(check, call+".ValidateOnly(true).Execute()") {
		t.Errorf("the reconcile and the check do not both send %s", call)
	}
	if !strings.Contains(check, "if mask == \"\" {\n\t\t// No field is set, so the reconcile sends nothing.\n\t\treturn nil") {
		t.Error("the check sends a request with an empty mask")
	}
	if strings.Contains(check, "checkCreate(") || strings.Contains(check, "HasIDInStatus") {
		t.Error("the check of a singleton that always exists sends a Create")
	}
}

// A gone answer (e2e.yaml gone) to the Update check allows the resource: the reconcile creates it
// again, so the check of the Update does not apply.
func TestValidateOnlyCheckGone(t *testing.T) {
	t.Parallel()
	controller := renderValidateThingVariant(t, func(d *kindData) {
		d.GoneStatus, d.GoneMessage = 400, "not found"
	})
	check := checkOf(t, controller)
	update := check[strings.Index(check, "func (r *ValidateThingReconciler) checkUpdate("):]
	want := "if err != nil && validateThingGone(cxsdk.NewAPIError(httpResp, err)) {"
	at := strings.Index(update, want)
	if at < 0 {
		t.Fatalf("the Update check does not allow a gone answer:\n%s", update)
	}
	if at > strings.Index(update, "return validateonly.Answer(httpResp, err)") {
		t.Error("the check returns the answer before it allows a gone answer")
	}
	if create := check[:len(check)-len(update)]; strings.Contains(create, "validateThingGone(") {
		t.Error("the Create check allows a gone answer")
	}
}
