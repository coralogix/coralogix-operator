package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
)

func enabledChange() compare.Change {
	return compare.Change{Path: "alertDefProperties.enabled", Kind: compare.KindChanged,
		Before: json.RawMessage("true"), After: json.RawMessage("false")}
}

func sample() *Report {
	return New("v2.0.3", "v2.0.4", "Alert", []compare.Alert{
		{Namespace: "ns", Name: "a", Status: compare.StatusChanged, Request: "PUT /x", Changes: []compare.Change{enabledChange()}},
		{Namespace: "ns", Name: "b", Status: compare.StatusChanged, Request: "PUT /x", Changes: []compare.Change{enabledChange()}},
		{Namespace: "ns", Name: "c", Status: compare.StatusSame, Request: "PUT /x"},
		{Namespace: "ns", Name: "d", Status: compare.StatusFailed, Phase: "after", Reason: "RemoteUpdateFailed"},
	}, []compare.SpecRewrite{
		{Kind: "Alert", Namespace: "ns", Name: "c", Phase: "create", Version: "v2.0.3", Changes: []compare.Change{{Path: "enabled",
			Kind: compare.KindChanged, Before: json.RawMessage("false"), After: json.RawMessage("true")}}},
	}, nil, nil)
}

func TestText(t *testing.T) {
	text := sample().Text()
	for _, want := range []string{
		"Operator v2.0.3 -> v2.0.4",
		"Alert  4 checked   1 same   2 changed   1 failed   0 not handled   0 no write   0 not stable",
		"  2 Alerts  alertDefProperties.enabled   true -> false",
		"CHANGED      Alert ns/a   PUT /x",
		"FAILED       Alert ns/d (in phase after, reason RemoteUpdateFailed)",
		"1 spec rewrites by the operator",
		"SPEC REWRITTEN Alert ns/c (in phase create, by v2.0.3)",
		"  spec.enabled   false -> true",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the text has no line %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "CHANGED      Alert ns/c") {
		t.Errorf("a same Alert is not listed:\n%s", text)
	}
}

func TestJSON(t *testing.T) {
	data, err := sample().JSON()
	if err != nil {
		t.Fatal(err)
	}
	var back Report
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if back.Summary.Changed != 2 || back.Summary.Failed != 1 || len(back.Alerts) != 4 || len(back.SpecRewrites) != 1 {
		t.Errorf("summary %+v, alerts %d", back.Summary, len(back.Alerts))
	}
	if string(back.Alerts[0].Changes[0].After) != "false" {
		t.Errorf("change: %+v", back.Alerts[0].Changes[0])
	}
}

func TestClean(t *testing.T) {
	if sample().Clean() {
		t.Error("a report with changes is not clean")
	}
	same := New("a", "a", "Alert", []compare.Alert{{Status: compare.StatusSame}}, nil, nil, nil)
	if !same.Clean() {
		t.Error("a report with only same Alerts is clean")
	}
	if New("a", "a", "Alert", nil, nil, nil, []string{"POST /x"}).Clean() {
		t.Error("an unsupported endpoint is a finding")
	}
}

func TestUpgradeBlockers(t *testing.T) {
	r := New("v1", "v2", "Alert", nil, nil, nil, nil)
	if !r.Clean() {
		t.Fatal("an empty report is clean")
	}
	r.CRDUpgradeRefused = "spec.versions: must keep v1alpha1"
	r.APIHostChange = "localhost -> api.localhost"
	if r.Clean() {
		t.Fatal("a refused CRD upgrade and a new host are findings")
	}
	text := r.Text()
	for _, want := range []string{
		"CRD UPGRADE REFUSED  the API server refuses the CRDs of v2",
		"  spec.versions: must keep v1alpha1",
		"API HOST CHANGED  localhost -> api.localhost",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
}
