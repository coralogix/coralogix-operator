package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

const enumHead = "resource: Thing\nmode: existing\nvalidators: {inferred: true}\nenums:\n  ThingPriority:\n"

// A contract value that the line does not name is accepted. A new API value reaches the CRD and
// the conversion of a released kind with no edit of behavior-overrides.yaml.
func TestEnumValueWithoutALineIsAccepted(t *testing.T) {
	t.Parallel()
	files := checkLifecycleFixture(t, "Thing", syntheticContract(t), enumHead+"    zero: unspecified\n    names: {THING_PRIORITY_LOW: alerts}\n")
	types := string(files["api/coralogix/v1alpha1/thing_types.go"])
	convert := string(files["api/coralogix/v1alpha1/thing_convert.go"])
	if !strings.Contains(types, "Enum=unspecified;alerts;pagerDutyIncidents") {
		t.Errorf("the CR enum must hold every contract value:\n%s", types)
	}
	if !strings.Contains(convert, "THINGPRIORITY_THING_PRIORITY_PAGER_DUTY_INCIDENTS") {
		t.Error("the conversion must map the value that no line names")
	}
}

func TestEnumRejectedValueStaysOutOfTheCR(t *testing.T) {
	t.Parallel()
	line := "    zero: unspecified\n    rejected: [{value: THING_PRIORITY_PAGER_DUTY_INCIDENTS, reason: the operator cannot send its config}]\n"
	files := checkLifecycleFixture(t, "Thing", syntheticContract(t), enumHead+line)
	types := string(files["api/coralogix/v1alpha1/thing_types.go"])
	if strings.Contains(types, "agerDuty") || !strings.Contains(types, "Enum=unspecified;low") {
		t.Errorf("a rejected value must not be in the CR enum:\n%s", types)
	}
}

func TestEnumOldValuesKeyFailsWithAMessage(t *testing.T) {
	t.Parallel()
	_, err := overrides.Parse([]byte(enumHead + "    zero: unspecified\n    values: [THING_PRIORITY_LOW]\n"))
	if err == nil || !strings.Contains(err.Error(), "enums.ThingPriority.values: the key is removed") {
		t.Fatalf("Parse() error = %v, want the removed values key message", err)
	}
}

func TestEnumRejectedNeedsAMappingWithAReason(t *testing.T) {
	t.Parallel()
	_, err := overrides.Parse([]byte(enumHead + "    zero: unspecified\n    rejected: [THING_PRIORITY_PAGER_DUTY_INCIDENTS]\n"))
	if err == nil || !strings.Contains(err.Error(), "{value: THING_PRIORITY_PAGER_DUTY_INCIDENTS, reason:") {
		t.Fatalf("Parse() error = %v, want a message that shows the new form", err)
	}
	_, err = overrides.Parse([]byte(enumHead + "    zero: unspecified\n    rejected: [{value: THING_PRIORITY_PAGER_DUTY_INCIDENTS}]\n"))
	if err == nil || !strings.Contains(err.Error(), "needs a reason") {
		t.Fatalf("Parse() error = %v, want a missing reason message", err)
	}
}

// order puts the released values first, in the released order. A contract value that the line does
// not list follows in contract order, so a new API value is still accepted with no edit.
func TestEnumOrderKeepsTheReleasedOrder(t *testing.T) {
	t.Parallel()
	line := "    zero: unspecified\n    order: [THING_PRIORITY_PAGER_DUTY_INCIDENTS]\n    names: {THING_PRIORITY_LOW: alerts}\n"
	files := checkLifecycleFixture(t, "Thing", syntheticContract(t), enumHead+line)
	types := string(files["api/coralogix/v1alpha1/thing_types.go"])
	if !strings.Contains(types, "Enum=unspecified;pagerDutyIncidents;alerts") {
		t.Errorf("the CR enum must list the ordered value first, then the rest in contract order:\n%s", types)
	}
}

func TestEnumOrderRejectsDuplicateAndEmptyValues(t *testing.T) {
	t.Parallel()
	for _, bad := range []string{"order: [THING_PRIORITY_LOW, THING_PRIORITY_LOW]", `order: [""]`} {
		_, err := overrides.Parse([]byte(enumHead + "    zero: unspecified\n    " + bad + "\n"))
		if err == nil || !strings.Contains(err.Error(), "enums.ThingPriority.order") {
			t.Errorf("%s: Parse() error = %v, want an order message", bad, err)
		}
	}
}

// The order can place an accepted zero value, as a released enum has it: the lowest priority comes
// last, and the zero value of the API is the lowest priority.
func TestEnumOrderCanPlaceTheZeroValue(t *testing.T) {
	t.Parallel()
	line := "    zero: unspecified\n    order: [THING_PRIORITY_LOW, THING_PRIORITY_UNSPECIFIED, THING_PRIORITY_PAGER_DUTY_INCIDENTS]\n    names: {THING_PRIORITY_LOW: alerts}\n"
	files := checkLifecycleFixture(t, "Thing", syntheticContract(t), enumHead+line)
	types := string(files["api/coralogix/v1alpha1/thing_types.go"])
	if !strings.Contains(types, "Enum=alerts;unspecified;pagerDutyIncidents") {
		t.Errorf("the CR enum must put the zero value where the order lists it:\n%s", types)
	}
}

// A rejected zero value cannot be placed: it is not in the enum.
func TestEnumOrderCannotPlaceARejectedZeroValue(t *testing.T) {
	t.Parallel()
	line := "    zero: unspecified\n    rejectZero: true\n    order: [THING_PRIORITY_LOW, THING_PRIORITY_UNSPECIFIED]\n"
	dir := t.TempDir()
	openAPIPath, overridePath := filepath.Join(dir, "openapi.yaml"), filepath.Join(dir, "behavior-overrides.yaml")
	if err := os.WriteFile(openAPIPath, []byte(syntheticContract(t)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(overridePath, []byte(enumHead+line), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Check(CheckOptions{Resource: "Thing", OpenAPIPath: openAPIPath, OverridesPath: overridePath})
	if err == nil || !strings.Contains(err.Error(), "is not an accepted API value") {
		t.Fatalf("Check() error = %v, want the order message", err)
	}
}

// released keeps a CR spelling that the API no longer has at the end of the CR enum, so stored
// objects stay valid. The conversion has no entry for it, and a new contract value still reaches
// the CR enum with no edit of the line.
func TestEnumReleasedValueStaysInTheCREnumOnly(t *testing.T) {
	t.Parallel()
	line := "    zero: unspecified\n    released: [{value: 90d, reason: the API no longer has it}]\n"
	files := checkLifecycleFixture(t, "Thing", syntheticContract(t), enumHead+line)
	types := string(files["api/coralogix/v1alpha1/thing_types.go"])
	convert := string(files["api/coralogix/v1alpha1/thing_convert.go"])
	if !strings.Contains(types, `Enum={"unspecified","low","pagerDutyIncidents","90d"}`) {
		t.Errorf("the CR enum must hold every contract value, then the released value:\n%s", types)
	}
	if strings.Contains(convert, `"90d"`) {
		t.Errorf("the conversion must not map a released value:\n%s", convert)
	}
}

// A released value that the contract accepts again is an accepted value, listed once.
func TestEnumReleasedValueThatTheContractAcceptsIsListedOnce(t *testing.T) {
	t.Parallel()
	line := "    zero: unspecified\n    released: [{value: low, reason: the API had dropped it}]\n"
	files := checkLifecycleFixture(t, "Thing", syntheticContract(t), enumHead+line)
	types := string(files["api/coralogix/v1alpha1/thing_types.go"])
	if !strings.Contains(types, "Enum=unspecified;low;pagerDutyIncidents\n") {
		t.Errorf("the CR enum must list the value once:\n%s", types)
	}
}

func TestEnumReleasedNeedsAReasonAndOneValue(t *testing.T) {
	t.Parallel()
	for bad, want := range map[string]string{
		"released: [{value: 90d}]":                                     "needs a reason",
		"released: [{value: 90d, reason: r}, {value: 90d, reason: r}]": "listed twice",
		`released: [{value: "a;b", reason: r}]`:                        "not one CR enum value",
	} {
		_, err := overrides.Parse([]byte(enumHead + "    zero: unspecified\n    " + bad + "\n"))
		if err == nil || !strings.Contains(err.Error(), "enums.ThingPriority.released") || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: Parse() error = %v, want %q", bad, err, want)
		}
	}
}
