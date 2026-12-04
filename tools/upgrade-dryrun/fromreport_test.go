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
