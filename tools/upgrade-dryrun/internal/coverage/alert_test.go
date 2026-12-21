package coverage_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/coverage"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/scenarios"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/snapshot"
)

const repo = "../../../.."

// t4Snapshots are the testdata files whose Alerts T4 runs with the scenarios of the e2e test.
var t4Snapshots = []string{"../../testdata/t4-alert-extras.yaml", "../../testdata/t5-secrets.yaml"}

// TestAlertTestsCoverTheCRD checks that the Alert specs of T4 set every field and every enum value
// of the Alert CRD of this repository, leave out each optional field, set each scalar to its zero
// value, and give each list two items, where the CRD allows it. A new field fails this test until a
// spec or a variant covers it. The run test checks the same on the specs that the CRD accepts.
func TestAlertTestsCoverTheCRD(t *testing.T) {
	specSchema := alertSpecSchema(t)
	source, err := os.ReadFile(filepath.Join(repo, "tests/e2e/alert_generated_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	offline, err := os.ReadFile(filepath.Join(repo, "internal/controller/coralogix/v1beta1/alert_coverage_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	var snapshots [][]byte
	for _, file := range t4Snapshots {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		snapshots = append(snapshots, data)
	}
	set, left, err := scenarios.Build(source, offline, snapshots, specSchema)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) > 0 {
		t.Errorf("no spec can carry %d items. Add a spec to a testdata file:\n%s", len(left), lines(left))
	}
	data, err := set.YAML()
	if err != nil {
		t.Fatal(err)
	}
	if missing := coverage.MissingIn(alertSpecs(t, data), specSchema); len(missing) > 0 {
		t.Errorf("no dry-run test spec covers %d Alert items. Add them to a testdata file:\n%s",
			len(missing), lines(missing))
	}
}

func lines(items []coverage.Item) string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = "  " + item.String()
	}
	return strings.Join(out, "\n")
}

func alertSpecs(t *testing.T, data []byte) []map[string]any {
	t.Helper()
	snap, err := snapshot.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	var specs []map[string]any
	for _, obj := range snap.Objects {
		if obj.GetKind() == "Alert" {
			spec, _ := obj.Object["spec"].(map[string]any)
			specs = append(specs, spec)
		}
	}
	return specs
}

func alertSpecSchema(t *testing.T) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo, "config/crd/bases/coralogix.com_alerts.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	specSchema, err := coverage.SpecSchema(data, "v1beta1")
	if err != nil {
		t.Fatal(err)
	}
	return specSchema
}
