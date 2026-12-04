package operator

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPanics(t *testing.T) {
	log := filepath.Join(t.TempDir(), "operator.log")
	lines := `not json
{"msg":"Observed a panic","controllerKind":"Alert","namespace":"ns","name":"a","panic":"secret value","stacktrace":"goroutine 1 [running]:\nk8s.io/apimachinery/pkg/util/runtime.logPanic(...)\ngithub.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1.expandLogsUniqueCount(0x1)\n\t/src/x.go:1"}
{"msg":"Observed a panic","controllerKind":"Alert","namespace":"ns","name":"b","stacktrace":"no frames"}
{"msg":"Observed a panic","controllerKind":"Alert","namespace":"ns","name":"d","stacktrace":"goroutine 1 [running]:\ngithub.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/v1beta1.(*AlertReconciler).Reconcile.func1()\n\t/src/c.go:1\npanic({0x1, 0x2})\n\t/go/panic.go:1\nruntime.panicmem(...)\nruntime.sigpanic()\n\t/go/signal.go:1\ngithub.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1.expandAlertSchedule(...)\n\t/src/a.go:95\ngithub.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1.(*AlertSpec).ExtractCreateAlertRequest(0x1)\n\t/src/a.go:1"}
{"msg":"Observed a panic","controllerKind":"Alert","namespace":"ns","name":"e","stacktrace":"goroutine 1 [running]:\npanic({0x1, 0x2})\ngithub.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1.(*AlertSpec).ExtractCreateAlertRequest(0x1)\n\t/src/a.go:1"}
{"msg":"Observed a panic","controllerKind":"Alert","namespace":"ns","name":"z","stacktrace":"k8s.io/apimachinery/pkg/util/runtime.logPanic\n\t/m/runtime.go:142\nsigs.k8s.io/controller-runtime/pkg/internal/controller.(*Controller[...]).Reconcile.func1\n\t/m/controller.go:108\nruntime.gopanic\n\t/go/panic.go:859\nruntime.panicmem\n\t/go/panic.go:336\nruntime.sigpanic\n\t/go/signal_unix.go:931\ngithub.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1.expandAlertSchedule\n\t/src/api/coralogix/v1beta1/alert_handwritten.go:95\ngithub.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/v1beta1.(*AlertReconciler).beforeCreate\n\t/src/alert_hooks.go:40"}
{"msg":"Reconciler error","namespace":"ns","name":"c"}
`
	if err := os.WriteFile(log, []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Panics(log)
	if err != nil {
		t.Fatal(err)
	}
	if got["Alert/ns/a"] != "panic in v1beta1.expandLogsUniqueCount" || got["Alert/ns/b"] != "panic" || len(got) != 5 || got["Alert/ns/z"] != "panic in v1beta1.expandAlertSchedule" ||
		got["Alert/ns/d"] != "panic in v1beta1.expandAlertSchedule" || got["Alert/ns/e"] != "panic in v1beta1.(*AlertSpec).ExtractCreateAlertRequest" {
		t.Errorf("panics: %v", got)
	}
}

func TestDenials(t *testing.T) {
	log := filepath.Join(t.TempDir(), "operator.log")
	text := `{"msg":"Failed to watch","error":"secrets is forbidden: User \"operator-new\" cannot list resource \"secrets\" in API group \"\" at the cluster scope"}
{"msg":"x","error":"alerts.coralogix.com \"a\" is forbidden: User \"operator-new\" cannot patch resource \"alerts\" in API group \"coralogix.com\" in the namespace \"n\""}
{"msg":"again","error":"secrets is forbidden: User \"operator-new\" cannot list resource \"secrets\" in API group \"\" at the cluster scope"}
`
	if err := os.WriteFile(log, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Denials(log)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"list secrets", "patch alerts.coralogix.com"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("denials: %q, want %q", got, want)
	}
}
