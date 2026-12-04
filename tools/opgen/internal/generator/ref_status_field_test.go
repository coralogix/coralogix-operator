package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/model"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

const statusFieldHead = "resource: BodyIDThing\nmode: existing\nvalidators: {inferred: true}\ntypes:\n  BodyIDThing:\n    fields:\n"

// statusField sends another status field of the referenced resource, such as the numeric id that an
// outbound webhook keeps in status.externalId.
func TestReferenceStatusFieldResolvesThatField(t *testing.T) {
	t.Parallel()
	file, err := overrides.Parse([]byte(statusFieldHead + "      webhookId: {ref: {kind: OutboundWebhook, form: named, lookup: LookupWebhookName, statusField: externalId}}\n"))
	if err != nil {
		t.Fatal(err)
	}
	b := &builder{file: file, used: map[overrides.Line]bool{}}
	f := &crField{API: "webhookId", JSON: "webhookId", Optional: true, typ: &model.Type{Kind: model.Integer, Format: "int64"}}
	got, err := b.refField(f, "BodyIDThing", file.Ref("BodyIDThing", "webhookId"), "spec.webhookId")
	if err != nil {
		t.Fatal(err)
	}
	code, _ := b.referenceValue(got, "(*in.WebhookRef)", "spec.webhookRef")
	if !strings.Contains(code, "ResolveNamedNumericResourceIDField(") || !strings.Contains(code, `LookupWebhookName, 64, "externalId")`) {
		t.Errorf("the reference must read status.externalId: %s", code)
	}
}

func TestReferenceStatusFieldNeedsANamedIntegerReference(t *testing.T) {
	t.Parallel()
	for name, line := range map[string]string{
		"plain":          "      webhookId: {ref: {kind: OutboundWebhook, statusField: externalId}}\n",
		"bad identifier": "      webhookId: {ref: {kind: OutboundWebhook, form: named, lookup: LookupWebhookName, statusField: 'a b'}}\n",
	} {
		if _, err := overrides.Parse([]byte(statusFieldHead + line)); err == nil || !strings.Contains(err.Error(), "statusField") {
			t.Errorf("%s: Parse() error = %v, want a statusField message", name, err)
		}
	}
	file, err := overrides.Parse([]byte(statusFieldHead + "      webhookId: {ref: {kind: OutboundWebhook, form: named, lookup: LookupWebhookName, statusField: externalId}}\n"))
	if err != nil {
		t.Fatal(err)
	}
	b := &builder{file: file, used: map[overrides.Line]bool{}}
	str := &crField{API: "webhookId", JSON: "webhookId", Optional: true, typ: &model.Type{Kind: model.String}}
	if _, err := b.refField(str, "BodyIDThing", file.Ref("BodyIDThing", "webhookId"), "spec.webhookId"); err == nil || !strings.Contains(err.Error(), "statusField needs an integer id") {
		t.Errorf("a string id must be rejected, got %v", err)
	}
}

// recorder gives the reconciler an event recorder, and the registry sets it from the manager.
func TestRecorderKeyNeedsAHookAndAddsTheField(t *testing.T) {
	t.Parallel()
	const head = "resource: Thing\nmode: existing\nvalidators: {inferred: true}\n"
	if _, err := overrides.Parse([]byte(head + "recorder: true\n")); err == nil || !strings.Contains(err.Error(), "recorder") {
		t.Fatalf("recorder without a hook: Parse() error = %v", err)
	}
	if _, err := overrides.Parse([]byte("resource: Thing\nmode: new\nrecorder: true\n")); err == nil || !strings.Contains(err.Error(), "recorder") {
		t.Fatalf("recorder in mode new: Parse() error = %v", err)
	}
	files := checkLifecycleFixture(t, "Thing", syntheticContract(t), head+"recorder: true\nhooks: [beforeCreate]\n")
	controller := string(files[controllerDir+"/thing_controller.go"])
	if !strings.Contains(controller, "Recorder record.EventRecorder") || !strings.Contains(controller, `"k8s.io/client-go/tools/record"`) {
		t.Errorf("the reconciler must have a Recorder:\n%s", controller)
	}
	if !strings.Contains(controller, "resources=events,verbs=create;patch") {
		t.Error("the reconciler needs the events RBAC marker")
	}
}
