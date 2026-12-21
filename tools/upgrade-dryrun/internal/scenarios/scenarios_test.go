package scenarios

import (
	"os"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/snapshot"
)

// e2eTest is the generated e2e test of the Alert in this repository.
const e2eTest = "../../../../tests/e2e/alert_generated_test.go"

func TestParseTheGeneratedTest(t *testing.T) {
	source, err := os.ReadFile(e2eTest)
	if err != nil {
		t.Fatal(err)
	}
	set, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Scenarios) < 10 {
		t.Errorf("scenarios: %d", len(set.Scenarios))
	}
	kinds := map[string]bool{}
	for _, f := range set.Fixtures {
		kinds[f.Kind] = true
	}
	for _, kind := range []string{"Connector", "OutboundWebhook", "SLO", "Alert"} {
		if !kinds[kind] {
			t.Errorf("no %s fixture: %+v", kind, set.Fixtures)
		}
	}
	data, err := set.YAML()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "-sample") {
		t.Error("a sample name was not replaced with the name of its fixture")
	}
	snap, err := snapshot.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := snap.Count("Alert"); got != len(set.Scenarios)+1 {
		t.Errorf("Alerts in the snapshot: %d, want %d scenarios and the flow member", got, len(set.Scenarios))
	}
}

// The offline copies of the generated offline coverage test join the scenarios, with the
// substitutions of the e2e test. The live steps of that file do not: the e2e test holds them.
func TestAddOfflineTakesTheOfflineCopies(t *testing.T) {
	const source = "package v1beta1\n\nvar alertCoverageSpecs = []alertCoverageSpec{\n" +
		"\t{name: \"step 1 copy 1\", spec: `{\"name\": \"live\"}`},\n" +
		"\t{name: \"offline copy 1\", spec: `{\"name\": \"connector-sample\"}`, expect: []string{\"x\"}},\n}\n"
	set := &Set{replacements: [][2]string{{"connector-sample", "@{run}-connector"}}}
	if err := set.AddOffline([]byte(source)); err != nil {
		t.Fatal(err)
	}
	if len(set.Scenarios) != 1 {
		t.Fatalf("scenarios: %+v", set.Scenarios)
	}
	if got := set.Scenarios[0]; got.Name != "scenario-offline-1" || got.Spec != `{"name": "scenarios-connector"}` {
		t.Errorf("scenario: %+v", got)
	}
	if err := set.AddOffline([]byte("package v1beta1\n")); err != nil || len(set.Scenarios) != 1 {
		t.Errorf("a source without offline copies added scenarios or failed: %v", err)
	}
}
