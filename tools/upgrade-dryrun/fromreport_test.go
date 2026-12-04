package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/report"
)

// TestFromReport: a saved JSON report renders again with the exit code of the run.
func TestFromReport(t *testing.T) {
	cases := map[string]struct {
		status string
		code   int
	}{
		"expected": {compare.StatusExpected, exitOK},
		"changed":  {compare.StatusChanged, exitFindings},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r := report.New("v1", "v2", "Alert", []compare.Alert{{Namespace: "ns", Name: "a", Status: tc.status}}, nil, nil, nil)
			data, err := r.JSON()
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "report.json")
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			code, err := run(t.Context(), options{fromReport: path, output: outputMarkdown}, &out)
			if err != nil || code != tc.code {
				t.Fatalf("exit %d, %v; want %d", code, err, tc.code)
			}
			if !strings.HasPrefix(out.String(), "### Operator v1 -> v2") {
				t.Errorf("markdown:\n%s", out.String())
			}
		})
	}
	if code, err := run(t.Context(), options{fromReport: "missing.json", output: outputText}, &bytes.Buffer{}); code != exitToolError || err == nil {
		t.Errorf("a missing report is a tool error: %d %v", code, err)
	}
}

// TestFromReportApprovals: a reviewer approves the change of a saved report, and the exit code
// turns to 0 with no new run. The release notes show the reason.
func TestFromReportApprovals(t *testing.T) {
	r := report.New("v1", "v2", "Alert", []compare.Alert{{Namespace: "ns", Name: "a", Status: compare.StatusChanged,
		Changes: []compare.Change{{Path: "enabled", Kind: compare.KindChanged, Before: []byte("true"), After: []byte("false")}}}},
		nil, nil, nil)
	data, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	reportPath := filepath.Join(dir, "report.json")
	approvalsPath := filepath.Join(dir, "approvals.yaml")
	if err := os.WriteFile(reportPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	approvals := "approvals:\n  - {path: enabled, before: true, after: false, reason: the new default}\n"
	if err := os.WriteFile(approvalsPath, []byte(approvals), 0o600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	code, err := run(t.Context(), options{fromReport: reportPath, output: outputReleaseNotes, approvals: approvalsPath}, &out)
	if err != nil || code != exitOK {
		t.Fatalf("exit %d, %v; want %d", code, err, exitOK)
	}
	if !strings.Contains(out.String(), "`enabled` changed in the API requests of Alert (1 object): the new default") {
		t.Errorf("release notes:\n%s", out.String())
	}

	if err := os.WriteFile(approvalsPath, []byte("approvals: [{path: enabled}]"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, err := run(t.Context(), options{fromReport: reportPath, output: outputText, approvals: approvalsPath},
		&bytes.Buffer{}); code != exitToolError || err == nil {
		t.Errorf("an approval without a reason is a tool error: %d %v", code, err)
	}
}

// TestApprovalsExample: the example of the README and the CI self-test stays a valid file.
func TestApprovalsExample(t *testing.T) {
	approvals, err := report.LoadApprovals("testdata/approvals-example.yaml")
	if err != nil || len(approvals) != 1 {
		t.Fatalf("%v %v", approvals, err)
	}
}
