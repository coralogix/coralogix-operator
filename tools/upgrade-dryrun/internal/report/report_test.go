package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/fake"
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
		"Alert  4 checked   1 same   0 expected   0 fixed   3 unexpected: 2 changed   1 failed   0 not handled   0 no write   0 not stable",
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

func TestCleanWithExpectedAndFixed(t *testing.T) {
	alerts := []compare.Alert{
		{Status: compare.StatusSame},
		{Status: compare.StatusExpected, Changes: []compare.Change{{Path: "a", Kind: compare.KindAdded, Expected: "new"}}},
		{Status: compare.StatusFixed},
	}
	r := New("v1", "v2", "Alert", alerts, nil, nil, nil)
	if !r.Clean() {
		t.Error("same, expected, and fixed Alerts are clean")
	}
	if r.Summary.Unexpected != 0 || r.Summary.Expected != 1 || r.Summary.Fixed != 1 {
		t.Errorf("summary: %+v", r.Summary)
	}
	r.RemoteChanges = []compare.RemoteChange{{Kind: "webhook", ID: "1", Status: compare.RemoteCreated}}
	if r.Clean() {
		t.Error("a remote object that nothing explains is a finding")
	}
	r.RemoteChanges[0].Expected = "why"
	r.MetadataChanges = []compare.MetadataChange{{Kind: "Alert", Changes: []compare.Change{{Path: "labels"}}}}
	if r.Clean() {
		t.Error("a metadata change that nothing explains is a finding")
	}
	r.MetadataChanges = nil
	r.Bridge = []compare.Alert{{Status: compare.StatusExpected}}
	if !r.Clean() {
		t.Error("an expected bridge change is clean")
	}
}

func TestSettleFixed(t *testing.T) {
	r := New("v1", "v2", "Alert", []compare.Alert{
		{Namespace: "ns", Name: "fixed", Status: compare.StatusFixed, Phase: "before", ID: "7"},
		{Namespace: "ns", Name: "failed", Status: compare.StatusFailed, Phase: "after"},
	}, nil, nil, nil)
	r.RemoteChanges = []compare.RemoteChange{
		{Kind: fake.AlertKind, ID: "7", Status: compare.RemoteCreated},
		{Kind: fake.AlertKind, ID: "8", Status: compare.RemoteCreated},
	}
	r.MetadataChanges = []compare.MetadataChange{
		{Kind: "Alert", Namespace: "ns", Name: "fixed", Changes: []compare.Change{{Path: "finalizers"}, {Path: "labels"}}},
	}
	r.Bridge = []compare.Alert{
		{Namespace: "ns", Name: "fixed", Status: compare.StatusFailed, Phase: "before"},
		{Namespace: "ns", Name: "fixed", Status: compare.StatusFailed, Phase: "bridge"},
		{Namespace: "ns", Name: "failed", Status: compare.StatusFailed, Phase: "before"},
	}
	r.SettleFixed()

	if r.RemoteChanges[0].Expected == "" || r.RemoteChanges[1].Expected != "" {
		t.Errorf("only the remote object of the fixed Alert is expected: %+v", r.RemoteChanges)
	}
	if c := r.MetadataChanges[0].Changes; c[0].Expected == "" || c[1].Expected != "" {
		t.Errorf("only the finalizer of a fixed Alert is expected: %+v", c)
	}
	if len(r.Bridge) != 2 || r.Bridge[0].Phase != "bridge" || r.Bridge[1].Name != "failed" {
		t.Errorf("only the old problem of the fixed Alert leaves the bridge list: %+v", r.Bridge)
	}
}

func TestMarkdown(t *testing.T) {
	r := New("v1", "v2", "Alert", []compare.Alert{
		{Name: "a", Status: compare.StatusExpected, Changes: []compare.Change{
			{Path: "ignoreInfinity", Kind: compare.KindAdded, After: []byte("true"), Expected: "new in the API of v2"}}},
		{Name: "b", Status: compare.StatusExpected, Changes: []compare.Change{
			{Path: "ignoreInfinity", Kind: compare.KindAdded, After: []byte("false"), Expected: "new in the API of v2"}}},
	}, nil, nil, nil)
	r.NotChecked = []KindCount{{Kind: "Connector", Objects: 3}}
	md := r.Markdown()
	for _, want := range []string{
		"### Operator v1 -> v2: no unexpected finding",
		"| Alert | 2 | 0 | 2 | 0 | 0 |",
		"| Connector | 3 | not checked | | | |",
		"- 2 Alerts  `ignoreInfinity` added: new in the API of v2",
		"`````text",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("the markdown has no %q:\n%s", want, md)
		}
	}
	if strings.Contains(r.Text(), "\nCHANGED") {
		t.Error("an expected Alert is no CHANGED finding")
	}
}
