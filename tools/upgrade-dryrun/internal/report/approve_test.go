package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
)

func writeApprovals(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "approvals.yaml")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadApprovals(t *testing.T) {
	approvals, err := LoadApprovals(writeApprovals(t, `
approvals:
  - in: request
    path: alertDefProperties.enabled
    before: true
    after: false
    reason: the new version fixes the default
  - path: x
    kind: changed
    before: null
    reason: an explicit null
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(approvals) != 2 || string(approvals[0].Before) != "true" || string(approvals[0].After) != "false" {
		t.Fatalf("approvals: %+v", approvals)
	}
	if string(approvals[1].Before) != "null" || approvals[1].After != nil {
		t.Errorf("null is a value, and a missing key is none: %q %q", approvals[1].Before, approvals[1].After)
	}
	if approvals, err := LoadApprovals(""); approvals != nil || err != nil {
		t.Errorf("no file is no approval: %v %v", approvals, err)
	}

	for name, text := range map[string]string{
		"no reason":        "approvals: [{path: a}]",
		"no path":          "approvals: [{reason: r}]",
		"unknown in":       "approvals: [{path: a, reason: r, in: status}]",
		"unknown kind":     "approvals: [{path: a, reason: r, kind: moved}]",
		"added with old":   "approvals: [{path: a, reason: r, kind: added, before: 1}]",
		"removed with new": "approvals: [{path: a, reason: r, kind: removed, after: 1}]",
		"unknown key":      "approvals: [{path: a, reason: r, value: 1}]",
	} {
		if _, err := LoadApprovals(writeApprovals(t, text)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := LoadApprovals("missing.yaml"); err == nil {
		t.Error("a missing file is an error")
	}
}

func TestApprove(t *testing.T) {
	r := sample()
	r.MetadataChanges = []compare.MetadataChange{{Kind: "Alert", Namespace: "ns", Name: "a",
		Changes: []compare.Change{{Path: "labels.team", Kind: compare.KindAdded, After: json.RawMessage(`"a"`)}}}}
	if r.Clean() {
		t.Fatal("the sample has findings")
	}
	approvals := []Approval{
		{In: InRequest, Path: "alertDefProperties.enabled", Before: json.RawMessage("true"), After: json.RawMessage("false"),
			Reason: "the new version fixes the default"},
		{In: InSpec, Path: "enabled", Kind: compare.KindChanged, Reason: "the new CRD sets enabled"},
		{In: InMetadata, Path: "labels.team", Kind: compare.KindAdded, After: json.RawMessage(`"a"`), Reason: "a team label"},
		// The values differ: no match.
		{Path: "alertDefProperties.enabled", Before: json.RawMessage("false"), Reason: "another value"},
	}
	r.Approve(approvals)

	if r.Summary.Expected != 2 || r.Summary.Changed != 0 || r.Summary.Failed != 1 {
		t.Errorf("the approved Alerts are expected: %+v", r.Summary)
	}
	if got := r.Alerts[0].Changes[0].Expected; got != ApprovedPrefix+"the new version fixes the default" {
		t.Errorf("the reason: %q", got)
	}
	if r.unexpectedRewrites() || r.unexpectedMetadata() {
		t.Error("the approved spec and metadata changes are no finding")
	}
	if r.Clean() {
		t.Error("an approval never hides a failed Alert")
	}
	if len(r.Notes) != 1 || !strings.Contains(r.Notes[0], "alertDefProperties.enabled matches no change") {
		t.Errorf("the unused approval gets a note: %v", r.Notes)
	}
	text := r.Text()
	if strings.Contains(text, "SPEC REWRITTEN") || strings.Contains(text, "\nCHANGED") || strings.Contains(text, "METADATA") {
		t.Errorf("approved changes are no finding in the text:\n%s", text)
	}

	// A saved report takes the same file again: the approved changes still match, and the note
	// is not repeated.
	r.Approve(approvals)
	if len(r.Notes) != 1 || r.Summary.Expected != 2 {
		t.Errorf("a second Approve changes nothing: %v %+v", r.Notes, r.Summary)
	}

	// Without the failed Alert, the report is clean.
	r.Alerts = r.Alerts[:3]
	r.count()
	if !r.Clean() {
		t.Error("every finding is approved")
	}
}

func TestApproveIn(t *testing.T) {
	r := New("v1", "v2", "Alert", nil, nil, nil, nil)
	r.RemoteChanges = []compare.RemoteChange{{Kind: "webhook", ID: "1", Status: compare.RemoteChanged,
		Changes: []compare.Change{{Path: "name", Kind: compare.KindChanged, Before: json.RawMessage(`"a"`), After: json.RawMessage(`"b"`)}}}}
	r.Approve([]Approval{{In: InRequest, Path: "name", Reason: "a request change"}})
	if r.RemoteChanges[0].Changes[0].Expected != "" {
		t.Error("an approval of a request does not match a remote change")
	}
	r.Approve([]Approval{{Path: "name", Reason: "any place"}})
	if !r.Clean() {
		t.Error("an approval without in matches each place")
	}
}

func TestReleaseNotes(t *testing.T) {
	r := New("v1", "v2", "Alert", []compare.Alert{
		{Namespace: "ns", Name: "a", Status: compare.StatusExpected, Changes: []compare.Change{
			{Path: "ignoreInfinity", Kind: compare.KindAdded, After: json.RawMessage("true"), Expected: "new in the API of v2"},
			{Path: "name", Kind: compare.KindAdded, After: json.RawMessage(`""`), Expected: compare.ReasonUnsetEmpty},
		}},
		{Namespace: "ns", Name: "b", Status: compare.StatusChanged, Changes: []compare.Change{enabledChange()}},
		{Namespace: "ns", Name: "c", Status: compare.StatusFixed, Phase: "before", Reason: "RemoteCreationFailed"},
	}, nil, nil, nil)
	// The same Alert in the fresh creates counts once.
	r.Creates = []compare.Alert{{Namespace: "ns", Name: "a", Status: compare.StatusExpected, Changes: []compare.Change{
		{Path: "ignoreInfinity", Kind: compare.KindAdded, After: json.RawMessage("false"), Expected: "new in the API of v2"}}}}
	r.NotChecked = []KindCount{{Kind: "Connector", Objects: 2}}
	// The items of a list are one note.
	r.Alerts[0].Changes = append(r.Alerts[0].Changes,
		compare.Change{Path: "groups[0].not", Kind: compare.KindAdded, After: json.RawMessage("true"), Expected: "new in the API of v2"},
		compare.Change{Path: "groups[1].not", Kind: compare.KindAdded, After: json.RawMessage("true"), Expected: "new in the API of v2"})

	notes := r.ReleaseNotes()
	if !strings.Contains(notes, "**Warning:**") {
		t.Errorf("an unexpected finding gets a warning:\n%s", notes)
	}
	r.Approve([]Approval{{Path: "alertDefProperties.enabled", Reason: "the new version fixes the default"}})
	notes = r.ReleaseNotes()
	for _, want := range []string{
		"## Operator v1 -> v2",
		"### Behavior changes\n\n- `alertDefProperties.enabled` changed in the API requests of Alert (1 object): the new version fixes the default",
		"- `ignoreInfinity` added in the API requests of Alert (1 object): new in the API of v2",
		"### Fixed\n\n- 1 Alert   in phase before, reason RemoteCreationFailed",
		"### API changes\n\n",
		"### Not checked\n\n- Connector (2 objects)",
		"- `groups[*].not` added in the API requests of Alert (1 object): new in the API of v2",
	} {
		if !strings.Contains(notes, want) {
			t.Errorf("the notes have no %q:\n%s", want, notes)
		}
	}
	if strings.Contains(notes, "Warning") || strings.Contains(notes, "`name`") {
		t.Errorf("a clean report has no warning, and an empty value without presence is no note:\n%s", notes)
	}

	same := New("v1", "v2", "Alert", []compare.Alert{{Status: compare.StatusSame}}, nil, nil, nil).ReleaseNotes()
	if !strings.Contains(same, "No change for users") {
		t.Errorf("same requests:\n%s", same)
	}
	failed := New("v1", "v2", "Alert", []compare.Alert{{Status: compare.StatusFailed}}, nil, nil, nil).ReleaseNotes()
	if strings.Contains(failed, "No change for users") || !strings.Contains(failed, "No expected change.") {
		t.Errorf("a report with findings never says that nothing changed:\n%s", failed)
	}
}

func TestPathMatches(t *testing.T) {
	for _, tc := range []struct {
		pattern, path string
		want          bool
	}{
		{"a.b", "a.b", true},
		{"a.b", "a.bc", false},
		{"a[*].b", "a[0].b", true},
		{"a[*].b", "a[12].b", true},
		{"a[*].b[*]", "a[1].b[2]", true},
		{"a[*].b", "a[x].b", false},
		{"a[*].b", "a[].b", false},
		{"a[*].b", "a.b", false},
		{"a[*].b", "a[0].b.c", false},
		{"a[0].b", "a[1].b", false},
	} {
		if got := pathMatches(tc.pattern, tc.path); got != tc.want {
			t.Errorf("pathMatches(%q, %q) = %v", tc.pattern, tc.path, got)
		}
	}
}
