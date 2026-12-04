// Command upgrade-dryrun shows which Coralogix API requests change when the operator is upgraded,
// with the same custom resources. It runs the operator against a private Kubernetes API server and
// a fake Coralogix API, both local; nothing reaches a real cluster or the real API.
//
// A run has an upgrade stage and a fresh stage. The phases of the upgrade stage:
//
//	create: load the snapshot and start the old version; it creates each object
//	before: restart the old version; it sends one Update per object
//	repeat: restart the old version again; a remote field that changes on each write is volatile
//	crds:   apply the CRDs of the new version, as Helm does, and check every stored object
//	bridge: restart the old version with the new CRDs, as in the time of a Helm upgrade when the
//	        old pod is still the leader (twice when --skip-rejected loads objects here)
//	after:  start the new version; it sends one Update per object
//	delete: the new version deletes every CR
//
// The fresh stage loads the snapshot with the new CRDs, and the new version creates each object.
// The README lists what the tool compares.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/go-logr/logr"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrllog "sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/build"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/fake"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/kube"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/operator"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/report"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/snapshot"
)

// Exit codes.
const (
	exitOK        = 0 // no unexpected finding: every change is the same, expected, or fixed
	exitFindings  = 1 // an unexpected finding, such as a changed Update or a problem of an Alert
	exitToolError = 2 // the tool could not run
)

// The phases of a run.
const (
	phaseCreate = "create"
	phaseBefore = "before"
	phaseRepeat = "repeat"
	phaseBridge = "bridge"
	// phaseBridgeRepeat runs the bridge again when objects went in before the bridge phase, to
	// find their volatile fields.
	phaseBridgeRepeat = "bridge-repeat"
	phaseAfter        = "after"
	phaseDelete       = "delete"
	// phaseCRDs names the CRD upgrade in a spec rewrite: the API server reads stored objects with
	// the new schema.
	phaseCRDs = "crds"
)

// The output formats.
const (
	outputText = "text"
	outputJSON = "json"
	// outputMarkdown is for a pull request comment or a job summary.
	outputMarkdown = "markdown"
	// outputReleaseNotes is the notes of the upgrade for users, in Markdown.
	outputReleaseNotes = "release-notes"
)

type options struct {
	from          string
	fromBinary    string
	fromCRDs      string
	fromRole      string
	to            string
	toBinary      string
	toCRDs        string
	toRole        string
	output        string
	snapshotPath  string
	envtestAssets string
	workDir       string
	keep          bool
	phaseTimeout  time.Duration
	settle        time.Duration
	quiet         time.Duration
	noBridge      bool
	noDelete      bool
	noFresh       bool
	skipRejected  bool
	// writeScenarios, when set, is the path for the Alert scenarios of --from. The tool writes them
	// and runs no dry run.
	writeScenarios string
	// fromReport, when set, is a JSON report of an earlier run. The tool writes it in the format of
	// --output, and runs no dry run.
	fromReport string
	// approvals, when set, is a YAML file of the changes that a reviewer approved. Each change that
	// it names is expected.
	approvals string
}

func main() {
	opts := parseFlags()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	code, err := run(ctx, opts, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "upgrade-dryrun:", err)
	}
	os.Exit(code)
}

func parseFlags() options {
	var opts options
	flag.StringVar(&opts.from, "from", "", "git ref of the old operator version, such as v2.0.3")
	flag.StringVar(&opts.fromBinary, "from-binary", "", "an operator binary to run instead of building --from")
	flag.StringVar(&opts.fromCRDs, "from-crds", "", "the CRD directory of --from-binary")
	flag.StringVar(&opts.fromRole, "from-role", "",
		"the ClusterRole file of --from-binary; default the role of the checkout of --from-crds")
	flag.StringVar(&opts.to, "to", "", "git ref of the new operator version; default --from (the same version twice)")
	flag.StringVar(&opts.toBinary, "to-binary", "", "an operator binary to run instead of building --to")
	flag.StringVar(&opts.toCRDs, "to-crds", "", "the CRD directory of --to-binary")
	flag.StringVar(&opts.toRole, "to-role", "",
		"the ClusterRole file of --to-binary; default the role of the checkout of --to-crds")
	flag.StringVar(&opts.output, "output", outputText, "the report format: text, json, markdown, or release-notes")
	flag.StringVar(&opts.approvals, "approvals", "",
		"a YAML file of the changes that a reviewer approved for this upgrade; each change that it names is expected")
	flag.StringVar(&opts.snapshotPath, "snapshot", "", "YAML file of the custom resources to load")
	flag.StringVar(&opts.envtestAssets, "envtest-assets", os.Getenv("KUBEBUILDER_ASSETS"),
		"directory of the envtest binaries (kube-apiserver, etcd); default $KUBEBUILDER_ASSETS")
	flag.StringVar(&opts.workDir, "work-dir", "", "directory for the run files; default a new temporary directory")
	flag.BoolVar(&opts.keep, "keep", false,
		"keep the run files: the kubeconfig, the operator logs, and record.json with the request bodies")
	flag.DurationVar(&opts.phaseTimeout, "phase-timeout", 30*time.Minute, "the longest time of one phase")
	flag.DurationVar(&opts.settle, "settle", 60*time.Second,
		"a phase with a failed object ends when no state changed for this time")
	flag.DurationVar(&opts.quiet, "quiet", 10*time.Second,
		"a phase ends only after the fake API got no request for this time")
	flag.BoolVar(&opts.noBridge, "no-bridge", false,
		"skip the bridge phase, in which the old version runs with the new CRDs")
	flag.BoolVar(&opts.noDelete, "no-delete", false,
		"skip the delete phase, in which the new version deletes every object")
	flag.BoolVar(&opts.skipRejected, "skip-rejected", false,
		"run without the objects that the CRD of --from rejects, and list them as a note, not a finding; "+
			"use it to compare an old version on the objects that it can hold")
	flag.StringVar(&opts.writeScenarios, "write-alert-scenarios", "",
		"write the snapshot of every Alert scenario of --from (default HEAD) to this file, and run no dry run")
	flag.StringVar(&opts.fromReport, "from-report", "",
		"write this JSON report of an earlier run in the format of --output, with its exit code, and run no dry run")
	flag.BoolVar(&opts.noFresh, "no-fresh", false,
		"skip the fresh create, in which the new version creates every object in a fresh cluster")
	flag.Parse()
	return opts
}

func run(ctx context.Context, opts options, out io.Writer) (int, error) {
	// envtest logs through controller-runtime; the tool prints its own report.
	ctrllog.SetLogger(logr.Discard())

	if opts.writeScenarios != "" {
		if err := writeAlertScenarios(ctx, opts, opts.writeScenarios, out); err != nil {
			return exitToolError, err
		}
		return exitOK, nil
	}
	switch opts.output {
	case outputText, outputJSON, outputMarkdown, outputReleaseNotes:
	default:
		return exitToolError, fmt.Errorf("--output must be %s, %s, %s, or %s", outputText, outputJSON, outputMarkdown,
			outputReleaseNotes)
	}
	// Read the approvals first: a bad file fails before a long run.
	approvals, err := report.LoadApprovals(opts.approvals)
	if err != nil {
		return exitToolError, err
	}
	if opts.fromReport != "" {
		return rewriteReport(opts.fromReport, opts.output, approvals, out)
	}
	if opts.snapshotPath == "" {
		return exitToolError, errors.New("--snapshot is required")
	}
	if err := fake.CheckHost(ctx); err != nil {
		return exitToolError, err
	}
	if opts.to == "" && opts.toBinary == "" {
		opts.to, opts.toBinary, opts.toCRDs, opts.toRole = opts.from, opts.fromBinary, opts.fromCRDs, opts.fromRole
	}
	oldVersion, err := resolveVersion(ctx, opts.from, opts.fromBinary, opts.fromCRDs, opts.fromRole, "--from")
	if err != nil {
		return exitToolError, err
	}
	newVersion, err := resolveVersion(ctx, opts.to, opts.toBinary, opts.toCRDs, opts.toRole, "--to")
	if err != nil {
		return exitToolError, err
	}
	// A version reconciles only the kinds of its own CRDs. A kind of the snapshot that only the
	// new version has is no finding of the old one.
	for _, v := range []*build.Version{oldVersion, newVersion} {
		if v.Kinds, err = kube.CRDKinds(v.CRDsDir); err != nil {
			return exitToolError, err
		}
	}
	for _, v := range []*build.Version{oldVersion, newVersion} {
		if err := operator.CheckPlatform(v.Binary); err != nil {
			return exitToolError, err
		}
	}
	snap, err := snapshot.Read(opts.snapshotPath)
	if err != nil {
		return exitToolError, err
	}
	alertGVK, err := checkedGVK(snap)
	if err != nil {
		return exitToolError, err
	}

	workDir, cleanup, err := makeWorkDir(opts)
	if err != nil {
		return exitToolError, err
	}
	defer cleanup()

	cert, caPEM, err := fake.NewCertificate()
	if err != nil {
		return exitToolError, err
	}
	caFile := filepath.Join(workDir, "fake-ca.pem")
	if err := os.WriteFile(caFile, caPEM, 0o600); err != nil {
		return exitToolError, fmt.Errorf("write the fake certificate: %w", err)
	}

	d := &dryRun{
		opts:       opts,
		oldVersion: oldVersion,
		newVersion: newVersion,
		snap:       snap,
		gvk:        alertGVK,
		references: referenceKinds(snap, alertGVK),
		workDir:    workDir,
		cert:       cert,
		caFile:     caFile,
	}
	result, records, err := d.execute(ctx)
	if err != nil {
		return exitToolError, err
	}
	if opts.keep {
		if err := writeRecords(filepath.Join(workDir, "record.json"), records); err != nil {
			return exitToolError, err
		}
	}

	runFiles := ""
	if opts.keep {
		runFiles = workDir
	}
	return writeReport(result, opts.output, runFiles, approvals, out)
}

// writeReport applies the approvals, writes the report in the format, and returns the exit code: 0
// when the report has no unexpected finding. runFiles, when set, is the directory of the kept run
// files.
func writeReport(result *report.Report, format, runFiles string, approvals []report.Approval, out io.Writer) (int, error) {
	result.Approve(approvals)
	var output []byte
	switch format {
	case outputJSON:
		var err error
		if output, err = result.JSON(); err != nil {
			return exitToolError, err
		}
	case outputMarkdown:
		output = []byte(result.Markdown())
	case outputReleaseNotes:
		output = []byte(result.ReleaseNotes())
	default:
		text := result.Text()
		if runFiles != "" {
			text += fmt.Sprintf("\nRun files: %s\n", runFiles)
		}
		output = []byte(text)
	}
	if _, err := out.Write(output); err != nil {
		return exitToolError, fmt.Errorf("write the report: %w", err)
	}
	if result.Clean() {
		return exitOK, nil
	}
	return exitFindings, nil
}

// rewriteReport reads a JSON report of an earlier run, applies the approvals, and writes it in the
// format with its exit code. A CI job keeps the JSON report, and renders it for a pull request or
// release notes; a reviewer can approve a change of a saved report with no new run.
func rewriteReport(path, format string, approvals []report.Approval, out io.Writer) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return exitToolError, fmt.Errorf("read the report: %w", err)
	}
	var result report.Report
	if err := json.Unmarshal(data, &result); err != nil {
		return exitToolError, fmt.Errorf("decode the report %s: %w", path, err)
	}
	return writeReport(&result, format, "", approvals, out)
}

func resolveVersion(ctx context.Context, ref, binary, crds, role, flagName string) (*build.Version, error) {
	if binary != "" {
		return build.FromFiles(binary, crds, role)
	}
	if role != "" {
		return nil, fmt.Errorf("%s-role needs %s-binary: a ref takes the role of its commit", flagName, flagName)
	}
	if ref == "" {
		return nil, fmt.Errorf("%s or %s-binary is required", flagName, flagName)
	}
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	repo, err := build.RepoRoot(ctx, wd)
	if err != nil {
		return nil, fmt.Errorf("run the tool inside the operator repository: %w", err)
	}
	if ref == "HEAD" {
		// The tool builds the commit. A developer who tests a change that is not committed would
		// otherwise get a clean report for the old code.
		if dirty, err := build.Git(ctx, repo, "status", "--porcelain", "--untracked-files=no"); err == nil && dirty != "" {
			fmt.Fprintln(os.Stderr, "warning: HEAD is the last commit; the uncommitted changes of the working tree are not in this run")
		}
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	return build.FromRef(ctx, repo, ref, filepath.Join(cacheDir, "coralogix-operator-upgrade-dryrun"))
}

// checkedGVK is the group, version, and kind of the Alerts of the snapshot.
func checkedGVK(snap *snapshot.Snapshot) (schema.GroupVersionKind, error) {
	for _, obj := range snap.Objects {
		if obj.GetKind() == snapshot.CheckedKind {
			return obj.GroupVersionKind(), nil
		}
	}
	return schema.GroupVersionKind{}, fmt.Errorf("the snapshot has no %s", snapshot.CheckedKind)
}

func makeWorkDir(opts options) (string, func(), error) {
	if opts.workDir != "" {
		// Absolute: each operator runs in a directory of its phase, and gets the paths of its
		// kubeconfig and of the CA of the fake below this directory.
		dir, err := filepath.Abs(opts.workDir)
		if err != nil {
			return "", nil, fmt.Errorf("the work directory %s: %w", opts.workDir, err)
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return "", nil, fmt.Errorf("make the work directory: %w", err)
		}
		return dir, func() {}, nil
	}
	dir, err := os.MkdirTemp("", "upgrade-dryrun-")
	if err != nil {
		return "", nil, fmt.Errorf("make the work directory: %w", err)
	}
	if opts.keep {
		return dir, func() {}, nil
	}
	return dir, func() { _ = os.RemoveAll(dir) }, nil
}

func rejected(errs []kube.LoadError, by string) []report.Rejected {
	out := make([]report.Rejected, 0, len(errs))
	for _, e := range errs {
		out = append(out, report.Rejected{Kind: e.Kind, Namespace: e.Namespace, Name: e.Name, By: by,
			Reason: rejectReason(e.Err)})
	}
	return out
}

// notSame drops the Alerts that sent the same Update.
func notSame(alerts []compare.Alert) []compare.Alert {
	var out []compare.Alert
	for _, a := range alerts {
		if a.Status != compare.StatusSame {
			out = append(out, a)
		}
	}
	return out
}

// unsupported lists the endpoints that the fake did not answer, in any phase.
func unsupported(records []fake.Record) []string {
	seen := map[string]bool{}
	for _, rec := range records {
		if rec.Unsupported {
			seen[rec.Method+" "+rec.Path] = true
		}
	}
	out := make([]string, 0, len(seen))
	for endpoint := range seen {
		out = append(out, endpoint)
	}
	sort.Strings(out)
	return out
}

// writeRecords saves the request bodies. They can hold credentials of the snapshot, so the file is
// written only with --keep, and only for the owner.
func writeRecords(path string, records []fake.Record) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("encode the record: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write the record: %w", err)
	}
	return nil
}

// rejectReason returns the field errors of a rejected object, one line, bounded.
func rejectReason(err error) string {
	var causes []string
	var status apierrors.APIStatus
	if errors.As(err, &status) && status.Status().Details != nil {
		for _, c := range status.Status().Details.Causes {
			causes = append(causes, c.Field+": "+c.Message)
		}
	}
	text := strings.Join(causes, "; ")
	if text == "" {
		text = err.Error()
	}
	text = strings.Join(strings.Fields(text), " ")
	if runes := []rune(text); len(runes) > 300 {
		text = string(runes[:300]) + "…"
	}
	return text
}

// failedReferences lists each failed referenced object once, at its first failed phase.
func failedReferences(phases ...[]failedReference) []report.FailedReference {
	seen := map[string]bool{}
	var out []report.FailedReference
	for _, failed := range phases {
		for _, f := range failed {
			key := f.gvk.Kind + "/" + f.state.Namespace + "/" + f.state.Name
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, report.FailedReference{Kind: f.gvk.Kind, Namespace: f.state.Namespace,
				Name: f.state.Name, Phase: f.phase, State: f.state.State, Reason: f.state.Reason})
		}
	}
	return out
}

// referenceKinds returns the kinds of the snapshot other than the checked kind.
func referenceKinds(snap *snapshot.Snapshot, checked schema.GroupVersionKind) []schema.GroupVersionKind {
	seen := map[schema.GroupVersionKind]bool{checked: true}
	var out []schema.GroupVersionKind
	for _, obj := range snap.Objects {
		gvk := obj.GroupVersionKind()
		if !seen[gvk] {
			seen[gvk] = true
			out = append(out, gvk)
		}
	}
	return out
}
