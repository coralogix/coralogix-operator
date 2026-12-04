package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// betaRoot is the synthetic root with a v1beta1 kind, BetaThing, that has the contract of Thing.
func betaRoot(t *testing.T) (string, source.Input) {
	t.Helper()
	root, input := syntheticRoot(t)
	kinds := filepath.Join(root, kindsFile)
	f, err := os.OpenFile(kinds, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("  - kind: BetaThing\n    resource: Thing\n    version: v1beta1\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return root, input
}

// A kind with version: v1beta1 goes to the directories of that version: the types and the
// conversions to the API package, the controller and its registry to the controller package, and
// the sample to the samples of the version. No file of the kind goes to v1alpha1, and the other
// kinds keep their places.
func TestKindVersionPlacesTheFilesInTheVersionDirectories(t *testing.T) {
	t.Parallel()
	root, input := betaRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	read := func(rel string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for _, rel := range []string{
		"api/coralogix/v1beta1/betathing_types.go",
		"api/coralogix/v1beta1/betathing_convert.go",
		"internal/controller/coralogix/v1beta1/betathing_controller.go",
		"internal/controller/coralogix/v1beta1/betathing_coverage_test.go",
		"config/samples/v1beta1/generated/betathing.yaml",
	} {
		text := read(rel)
		if strings.HasSuffix(rel, ".go") && !strings.Contains(text, "\npackage v1beta1\n") {
			t.Errorf("%s is not in package v1beta1", rel)
		}
		if strings.Contains(text, "v1alpha1") {
			t.Errorf("%s names v1alpha1", rel)
		}
	}
	for _, rel := range []string{
		"api/coralogix/v1alpha1/betathing_types.go",
		"internal/controller/coralogix/v1alpha1/betathing_controller.go",
		"config/samples/v1alpha1/generated/betathing.yaml",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err == nil {
			t.Errorf("%s must not exist: the kind is v1beta1", rel)
		}
	}
	if !strings.Contains(read("config/samples/v1beta1/generated/betathing.yaml"), "apiVersion: coralogix.com/v1beta1\n") {
		t.Error("the sample must name the API version of the kind")
	}
	// Each version has a registry that lists only its own kinds.
	beta, alpha := read("internal/controller/coralogix/v1beta1/generated_registry.go"), read("internal/controller/coralogix/v1alpha1/generated_registry.go")
	if !strings.Contains(beta, "BetaThingReconciler") {
		t.Errorf("the v1beta1 registry must hold BetaThing:\n%s", beta)
	}
	if strings.Contains(alpha, "BetaThing") {
		t.Error("the v1alpha1 registry must not hold a v1beta1 kind")
	}
	if strings.Contains(beta, "PatchThing") {
		t.Error("the v1beta1 registry must not hold a v1alpha1 kind")
	}
	project := read("PROJECT")
	if !strings.Contains(project, "  kind: BetaThing\n  path: "+operatorModule+"/api/coralogix/v1beta1\n  version: v1beta1\n") {
		t.Errorf("PROJECT must name the version of the kind:\n%s", project)
	}
	if !strings.Contains(project, "  kind: Thing\n  path: "+operatorModule+"/api/coralogix/v1alpha1\n  version: v1alpha1\n") {
		t.Errorf("PROJECT must keep v1alpha1 for the other kinds:\n%s", project)
	}
}

// The generated e2e test of a v1beta1 kind imports the API package of its version.
func TestKindVersionImportsTheAPIPackageOfTheVersion(t *testing.T) {
	t.Parallel()
	root, input := betaRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "tests/e2e/betathing_generated_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, `coralogixv1beta1 "`+operatorModule+`/api/coralogix/v1beta1"`) || strings.Contains(text, "coralogixv1alpha1") {
		t.Errorf("the e2e test must import v1beta1 only:\n%s", text)
	}
}

// Removing a kind of another version removes its generated files and keeps the handwritten files
// of the same directories.
func TestRemovingAKindOfAnotherVersionRemovesItsFiles(t *testing.T) {
	t.Parallel()
	root, input := betaRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	handwritten := filepath.Join(root, "api/coralogix/v1beta1/handwritten.go")
	if err := os.WriteFile(handwritten, []byte("package v1beta1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	kinds := filepath.Join(root, kindsFile)
	data, err := os.ReadFile(kinds)
	if err != nil {
		t.Fatal(err)
	}
	trimmed := strings.Replace(string(data), "  - kind: BetaThing\n    resource: Thing\n    version: v1beta1\n", "", 1)
	if trimmed == string(data) {
		t.Fatal("the synthetic kinds list has no BetaThing")
	}
	if err := os.WriteFile(kinds, []byte(trimmed), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{
		"api/coralogix/v1beta1/betathing_types.go",
		"internal/controller/coralogix/v1beta1/betathing_controller.go",
		"internal/controller/coralogix/v1beta1/generated_registry.go",
		"config/samples/v1beta1/generated/betathing.yaml",
		"tests/e2e/betathing_generated_test.go",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err == nil {
			t.Errorf("%s must be removed with its kind", rel)
		}
	}
	if _, err := os.Stat(handwritten); err != nil {
		t.Errorf("a handwritten file of the version must stay: %v", err)
	}
}

func TestKindVersionMustBeAKubernetesAPIVersion(t *testing.T) {
	t.Parallel()
	root, _ := betaRoot(t)
	kinds := filepath.Join(root, kindsFile)
	data, err := os.ReadFile(kinds)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"beta1", "v1beta", "V1beta1", "v1/beta1"} {
		replaced := strings.Replace(string(data), "version: v1beta1", "version: "+bad, 1)
		if err := os.WriteFile(kinds, []byte(replaced), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := readKinds(root); err == nil || !strings.Contains(err.Error(), "not a Kubernetes API version") {
			t.Errorf("version %q: readKinds() error = %v, want a version message", bad, err)
		}
	}
}

// A kind with a single enum value that is also its zero value, such as a condition type with one
// operator, accepts that value in the CR.
func TestEnumWithOnlyTheZeroValueIsAccepted(t *testing.T) {
	t.Parallel()
	contract := strings.Replace(syntheticContract(t), "enum: [THING_PRIORITY_UNSPECIFIED, THING_PRIORITY_LOW, THING_PRIORITY_PAGER_DUTY_INCIDENTS]", "enum: [THING_PRIORITY_UNSPECIFIED]", 1)
	if contract == syntheticContract(t) {
		t.Fatal("the contract has no ThingPriority enum to shrink")
	}
	files := checkLifecycleFixture(t, "Thing", contract, enumHead+"    zero: only\n")
	types := string(files["api/coralogix/v1alpha1/thing_types.go"])
	if !strings.Contains(types, "Enum=only") {
		t.Errorf("the CR enum must hold the zero value:\n%s", types)
	}
}

// rejectZero still rejects it: an enum with no accepted value has no value to send.
func TestEnumWithOnlyAZeroValueThatIsRejectedStillFails(t *testing.T) {
	t.Parallel()
	contract := strings.Replace(syntheticContract(t), "enum: [THING_PRIORITY_UNSPECIFIED, THING_PRIORITY_LOW, THING_PRIORITY_PAGER_DUTY_INCIDENTS]", "enum: [THING_PRIORITY_UNSPECIFIED]", 1)
	dir := t.TempDir()
	openAPIPath, overridePath := filepath.Join(dir, "openapi.yaml"), filepath.Join(dir, "behavior-overrides.yaml")
	if err := os.WriteFile(openAPIPath, []byte(contract), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(overridePath, []byte(enumHead+"    zero: only\n    rejectZero: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Check(CheckOptions{Resource: "Thing", OpenAPIPath: openAPIPath, OverridesPath: overridePath})
	if err == nil || !strings.Contains(err.Error(), "every API value is rejected") {
		t.Fatalf("Check() error = %v, want every API value is rejected", err)
	}
}
