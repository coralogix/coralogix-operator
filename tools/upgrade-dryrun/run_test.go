//go:build dryrun

package main

// These tests build released operator versions and run them, so they take minutes. Run them with
// `make upgrade-dryrun-run-tests`; `go test` without the build tag skips them.

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/report"
)

// runTool runs the tool and decodes its JSON report.
func runTool(t *testing.T, opts options) (int, *report.Report) {
	t.Helper()
	assets := os.Getenv("KUBEBUILDER_ASSETS")
	if assets == "" {
		t.Fatal("set KUBEBUILDER_ASSETS to the envtest binaries")
	}
	opts.envtestAssets = assets
	opts.output = outputJSON
	opts.phaseTimeout = 3 * time.Minute
	opts.settle = 20 * time.Second
	opts.quiet = 5 * time.Second
	var out bytes.Buffer
	code, err := run(context.Background(), opts, &out)
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out.String())
	}
	var r report.Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("decode the report: %v\n%s", err, out.String())
	}
	return code, &r
}

// TestSameVersion is T1: the latest release against itself sends the same Update for every Alert
// and rewrites no spec. The testdata can hold fields that the CRD of the release does not know, so
// the objects that it rejects are left out (--skip-rejected).
func TestSameVersion(t *testing.T) {
	version := latestRelease(t)
	t.Logf("the latest release: %s", version)
	for _, snap := range []string{"testdata/t1-alerts.yaml", "testdata/t1-references.yaml"} {
		t.Run(snap, func(t *testing.T) {
			code, r := runTool(t, options{from: version, snapshotPath: snap, skipRejected: true})
			if code != exitOK || !r.Clean() {
				text := r.Text()
				t.Fatalf("exit %d, want %d\n%s", code, exitOK, text)
			}
			if r.Summary.Checked == 0 {
				t.Fatal("no Alert was checked")
			}
		})
	}
}

// latestRelease returns the newest release tag that HEAD contains, as the upgrade check of the
// workflow finds it. Pre-release tags (v1.2.3-rc.1) are left out.
func latestRelease(t *testing.T) string {
	t.Helper()
	return strings.TrimSpace(command(t, ".", "git", "describe", "--tags", "--abbrev=0",
		"--match", "v[0-9]*", "--exclude", "*-*", "HEAD"))
}

// TestAllAlertScenarios is T4: every Alert scenario of the generated e2e test, the Alerts of the
// T4 testdata files (extra fields, every reference form, Secrets), and a variant for each field,
// enum value, and presence item that none of them covers. The operator at HEAD against itself
// sends the same Update for each, and every Alert syncs, so the fake answers every request that an
// Alert needs, and every step of the tool runs clean on every shape of Alert.
func TestAllAlertScenarios(t *testing.T) {
	path := alertScenarioSnapshot(t)
	code, r := runTool(t, options{from: "HEAD", snapshotPath: path})
	if code != exitOK || !r.Clean() {
		t.Fatalf("exit %d, want %d\n%s", code, exitOK, r.Text())
	}
}

// alertScenarioSnapshot writes the Alert scenarios of HEAD as a snapshot file, as
// --write-alert-scenarios does.
func alertScenarioSnapshot(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	repo := strings.TrimSpace(command(t, ".", "git", "rev-parse", "--show-toplevel"))
	head, err := resolveVersion(ctx, "HEAD", "", "", "", "--from")
	if err != nil {
		t.Fatal(err)
	}
	result, err := buildAlertScenarios(ctx, repo, head, "HEAD", os.Getenv("KUBEBUILDER_ASSETS"), t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d Alerts; the CRD rejected %d variants, whose items other specs cover", result.alerts, len(result.rejected))
	path := filepath.Join(t.TempDir(), "alert-scenarios.yaml")
	if err := os.WriteFile(path, result.data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestEnabledRewrite is T2: v2.0.3 drops `enabled: false` when it writes the Alert back, and the API
// server applies the default true. The tool reports the rewrite in the create phase, as one that
// the clusters of v2.0.3 have already: the upgrade does not change it, so it is no finding. Both
// versions then send the same Update, because the stored spec is already wrong before the upgrade.
func TestEnabledRewrite(t *testing.T) {
	code, r := runTool(t, options{from: "v2.0.3", to: "v2.0.4", snapshotPath: "testdata/t2-enabled.yaml"})
	if code != exitOK || len(r.SpecRewrites) != 0 {
		t.Fatalf("exit %d, want %d, and no rewrite finding\n%s", code, exitOK, r.Text())
	}
	if len(r.ExistingRewrites) != 1 {
		t.Fatalf("rewrites before the upgrade: %d, want 1\n%s", len(r.ExistingRewrites), r.Text())
	}
	w := r.ExistingRewrites[0]
	if w.Name != "disabled" || w.Phase != phaseCreate || w.Version != "v2.0.3" {
		t.Errorf("rewrite: %+v", w)
	}
	if len(w.Changes) != 1 || w.Changes[0].Path != "enabled" ||
		string(w.Changes[0].Before) != "false" || string(w.Changes[0].After) != "true" {
		t.Errorf("rewrite changes: %+v\n%s", w.Changes, r.Text())
	}
	if r.Summary.Same != r.Summary.Checked {
		t.Errorf("both versions send the same Update\n%s", r.Text())
	}
}

// TestInjectedChange is T3: an operator built with one changed request field shows that field as
// changed for every Alert, and nothing else.
func TestInjectedChange(t *testing.T) {
	binary, crds := buildPatched(t, "v2.24.1", patch{"api/coralogix/v1beta1/alert_request.go",
		"\tsetRuleOverrides(props)\n",
		"\tsetRuleOverrides(props)\n\tprops.Description = alerts.PtrString(\"injected change\")\n"})

	code, r := runTool(t, options{from: "v2.24.1", toBinary: binary, toCRDs: crds, snapshotPath: "testdata/t1-alerts.yaml"})
	if code != exitFindings {
		t.Fatalf("exit %d, want %d\n%s", code, exitFindings, r.Text())
	}
	if r.Summary.Changed != r.Summary.Checked || r.Summary.Checked == 0 {
		t.Fatalf("every Alert changes\n%s", r.Text())
	}
	for _, a := range r.Alerts {
		if len(a.Changes) != 1 {
			t.Errorf("%s: %d changes, want 1\n%s", a.Name, len(a.Changes), r.Text())
			continue
		}
		c := a.Changes[0]
		if c.Path != "alertDefProperties.description" || string(c.After) != `"injected change"` || c.Kind != compare.KindChanged {
			t.Errorf("%s: change %+v", a.Name, c)
		}
	}
}

// TestRenamedFinalizer is T6: a new version that renames its finalizer leaves the old one on each
// Alert, so a delete waits forever. The tool shows the Alerts that the delete phase cannot remove.
// (The operator adds its finalizer only to an object without one, so the stored finalizer does not
// change before the delete.)
func TestRenamedFinalizer(t *testing.T) {
	binary, crds := buildPatched(t, "HEAD", patch{"internal/controller/coralogix/v1beta1/alert_controller.go",
		`return "alert.coralogix.com/finalizer"`, `return "alert.coralogix.com/finalizer-v2"`})
	code, r := runTool(t, options{from: "HEAD", toBinary: binary, toCRDs: crds, snapshotPath: "testdata/t1-alerts.yaml"})
	if code != exitFindings {
		t.Fatalf("exit %d, want %d\n%s", code, exitFindings, r.Text())
	}
	stuck := 0
	for _, n := range r.NotDeleted {
		if n.Kind == "Alert" && strings.Join(n.Finalizers, ",") == "alert.coralogix.com/finalizer" {
			stuck++
		}
	}
	if stuck != r.Summary.Checked || stuck == 0 {
		t.Errorf("every Alert keeps the old finalizer: %d of %d\n%s", stuck, r.Summary.Checked, r.Text())
	}
}

// TestBridgeDropsNewFields is T8: with --skip-rejected, the Alerts that only the new CRD accepts go
// in while the old operator is still the leader. v2.0.5 does not know evaluationDelayMs, so it drops
// the field when it writes the Alert back, as an old pod does during a Helm upgrade.
func TestBridgeDropsNewFields(t *testing.T) {
	code, r := runTool(t, options{from: "v2.0.5", to: "v2.24.1", snapshotPath: "testdata/t1-alerts.yaml",
		skipRejected: true, noFresh: true})
	if code != exitFindings {
		t.Fatalf("exit %d, want %d\n%s", code, exitFindings, r.Text())
	}
	dropped := 0
	for _, w := range r.SpecRewrites {
		if w.Phase != phaseBridge || w.Version != "v2.0.5" {
			continue
		}
		for _, c := range w.Changes {
			if strings.HasSuffix(c.Path, ".evaluationDelayMs") && c.Kind == compare.KindRemoved {
				dropped++
			}
		}
	}
	if dropped != 2 {
		t.Errorf("evaluationDelayMs dropped in the bridge phase: %d Alerts, want 2\n%s", dropped, r.Text())
	}
	// The Create of a late Alert and the Update after it are one stable write.
	for _, a := range r.Bridge {
		if a.Status == compare.StatusNotStable {
			t.Errorf("%s is not stable in the bridge phase\n%s", a.Name, r.Text())
		}
	}
}

// TestBridgeKeepsNewFields is T9, the opposite of T8 for this commit: this commit is the old
// operator of the next upgrade. The new CRD has a field that this commit does not know, and an
// Alert with it goes in during the bridge. The old operator writes only its finalizer and status, so
// the field stays.
func TestBridgeKeepsNewFields(t *testing.T) {
	binary, crds := buildPatched(t, "HEAD", patch{"config/crd/bases/coralogix.com_alerts.yaml",
		"            description: AlertSpec defines the desired state of a Alert.\n            properties:\n",
		"            description: AlertSpec defines the desired state of a Alert.\n            properties:\n" +
			"              futureField:\n                type: string\n"})
	code, r := runTool(t, options{from: "HEAD", toBinary: binary, toCRDs: crds, snapshotPath: "testdata/t9-new-field.yaml",
		skipRejected: true, noFresh: true})
	if code == exitToolError {
		t.Fatalf("exit %d\n%s", code, r.Text())
	}
	// The old CRD rejects the Alert, so it goes in during the bridge.
	late := false
	for _, note := range r.Notes {
		late = late || strings.HasPrefix(note, "1 objects that the CRD of HEAD rejects, and 0 that refer to them, are loaded after the CRD upgrade")
	}
	if !late {
		t.Fatalf("the Alert did not go in during the bridge\n%s", r.Text())
	}
	// It syncs: an Alert with a problem in the bridge is listed.
	for _, a := range r.Bridge {
		t.Errorf("%s/%s: %s in phase %s\n%s", a.Namespace, a.Name, a.Status, a.Phase, r.Text())
	}
	for _, w := range r.SpecRewrites {
		for _, c := range w.Changes {
			if c.Path == "futureField" {
				t.Errorf("%s %s in phase %s: %s %s\n%s", w.Kind, w.Name, w.Phase, c.Path, c.Kind, r.Text())
			}
		}
	}
}

// TestMissingRBACRule is T7: a new version whose ClusterRole lacks a rule that it needs. The
// operator watches Secrets for webhooks that read one, so a role without Secrets is denied.
func TestMissingRBACRule(t *testing.T) {
	binary, crds := buildPatched(t, "HEAD", patch{"charts/coralogix-operator/templates/cluster_role.yaml",
		"    resources:\n      - secrets\n", "    resources:\n      - secrets-renamed\n"})
	code, r := runTool(t, options{from: "HEAD", toBinary: binary, toCRDs: crds, snapshotPath: "testdata/t5-secrets.yaml"})
	if code != exitFindings {
		t.Fatalf("exit %d, want %d\n%s", code, exitFindings, r.Text())
	}
	denied := false
	for _, d := range r.RBACDenials {
		for _, call := range d.Calls {
			if strings.HasSuffix(call, " secrets") {
				denied = true
			}
		}
	}
	if !denied {
		t.Errorf("the report shows no denied Secret call\n%s", r.Text())
	}
}

// patch replaces one text in one file of a checkout.
type patch struct {
	file, old, replacement string
}

// buildPatched builds the operator at a ref with patches. The CRDs and the RBAC role of the
// result are those of the patched checkout.
func buildPatched(t *testing.T, ref string, patches ...patch) (binary, crds string) {
	t.Helper()
	repo := strings.TrimSpace(command(t, ".", "git", "rev-parse", "--show-toplevel"))
	src := filepath.Join(t.TempDir(), "src")
	command(t, repo, "git", "worktree", "add", "--detach", src, ref)
	t.Cleanup(func() { _, _ = exec.Command("git", "-C", repo, "worktree", "remove", "--force", src).CombinedOutput() })

	for _, p := range patches {
		path := filepath.Join(src, p.file)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), p.old) {
			t.Fatalf("%s at %s has no text %q", p.file, ref, p.old)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(data), p.old, p.replacement, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	binary = filepath.Join(t.TempDir(), "manager")
	command(t, src, "go", "build", "-o", binary, "./cmd")
	return binary, filepath.Join(src, "config", "crd", "bases")
}

func command(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
	return string(out)
}
