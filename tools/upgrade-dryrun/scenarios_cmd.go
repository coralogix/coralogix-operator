package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	sigsyaml "sigs.k8s.io/yaml"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/build"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/coverage"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/kube"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/scenarios"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/snapshot"
)

// alertScenarioFiles are the testdata files whose Alerts join the scenarios of the e2e test: extra
// fields, every reference form, and Secrets. The paths are in the repository.
var alertScenarioFiles = []string{
	"tools/upgrade-dryrun/testdata/t4-alert-extras.yaml",
	"tools/upgrade-dryrun/testdata/t5-secrets.yaml",
}

// alertOfflineCoverageTest is the generated offline coverage test of the Alert. Its offline copies
// send the values and arms that the live e2e test skips.
const alertOfflineCoverageTest = "internal/controller/coralogix/v1beta1/alert_coverage_test.go"

// scenarioResult is the snapshot of every Alert scenario of a version.
type scenarioResult struct {
	data     []byte
	alerts   int
	rejected []string // the variants that the CRD rejects, with the reason
	// warnings are what a strict build fails on: a test spec that the CRD rejects, and items that
	// no spec covers. A build for an older version keeps going: the testdata files are those of
	// this repository, and can hold fields that the older CRD does not know.
	warnings []string
}

// buildAlertScenarios makes the snapshot of every Alert scenario of a version: the scenarios of
// its generated e2e test, the Alerts of the T4 testdata files, and a variant for each field, enum
// value, and presence item that none of them covers. A variant that the CRD of the version rejects
// is dropped. When strict, the specs that are left must still cover every item of the CRD, and the
// CRD must accept every test spec.
func buildAlertScenarios(ctx context.Context, repo string, version *build.Version, ref, assets, workDir string, strict bool) (*scenarioResult, error) {
	source, err := gitShow(ctx, repo, ref, "tests/e2e/alert_generated_test.go")
	if err != nil {
		return nil, err
	}
	// The offline copies of a skipped value or arm. A version that has no such file has none.
	offline, err := gitShow(ctx, repo, ref, alertOfflineCoverageTest)
	if err != nil {
		offline = nil
	}
	crd, err := os.ReadFile(filepath.Join(version.CRDsDir, "coralogix.com_alerts.yaml"))
	if err != nil {
		return nil, fmt.Errorf("read the Alert CRD: %w", err)
	}
	specSchema, err := coverage.SpecSchema(crd, "v1beta1")
	if err != nil {
		return nil, err
	}
	var snapshots [][]byte
	for _, file := range alertScenarioFiles {
		data, err := os.ReadFile(filepath.Join(repo, file))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", file, err)
		}
		snapshots = append(snapshots, data)
	}
	set, left, err := scenarios.Build(source, offline, snapshots, specSchema)
	if err != nil {
		return nil, err
	}
	result := &scenarioResult{}
	if len(left) > 0 {
		err := fmt.Errorf("no spec can carry %d items, such as %s: add a spec to a testdata file", len(left), left[0])
		if strict {
			return nil, err
		}
		result.warnings = append(result.warnings, err.Error())
	}

	rejected, err := rejectedByTheCRD(ctx, set, version.CRDsDir, assets, workDir)
	if err != nil {
		return nil, err
	}
	// The objects that the CRD rejects go out, with every object that refers to one. A test spec
	// that the CRD rejects fails a strict build. An older version keeps going with a warning: the
	// testdata files are those of this repository, and can hold fields that its CRD does not know.
	blocker := snapshot.NewBlocker()
	drop := map[string]bool{}
	for _, x := range rejected {
		drop[x.Kind+"/"+x.Namespace+"/"+x.Name] = true
		blocker.Block(x.Namespace, x.Name)
		if strings.HasPrefix(x.Name, "variant-") {
			result.rejected = append(result.rejected, x.Name+": "+rejectReason(x.Err))
			continue
		}
		err := fmt.Errorf("the CRD rejects the test spec %s %s/%s: %s", x.Kind, x.Namespace, x.Name, rejectReason(x.Err))
		if strict {
			return nil, err
		}
		result.warnings = append(result.warnings, err.Error())
	}
	all, err := set.YAML()
	if err != nil {
		return nil, err
	}
	snap, err := snapshot.Parse(all)
	if err != nil {
		return nil, err
	}
	var kept []*unstructured.Unstructured
	var docs []string
	for _, wave := range snapshot.Waves(snap.Objects) {
		for _, obj := range wave {
			key := obj.GetKind() + "/" + obj.GetNamespace() + "/" + obj.GetName()
			if drop[key] {
				continue
			}
			if blocker.Holds(obj) {
				err := fmt.Errorf("%s refers to an object that the CRD rejects", key)
				if strict {
					return nil, err
				}
				result.warnings = append(result.warnings, err.Error())
				continue
			}
			doc, err := sigsyaml.Marshal(obj.Object)
			if err != nil {
				return nil, fmt.Errorf("encode %s: %w", key, err)
			}
			kept = append(kept, obj)
			docs = append(docs, string(doc))
		}
	}
	result.data = []byte(strings.Join(docs, "---\n"))
	var specs []map[string]any
	for _, obj := range kept {
		if obj.GetKind() == snapshot.CheckedKind {
			spec, _ := obj.Object["spec"].(map[string]any)
			specs = append(specs, spec)
		}
	}
	result.alerts = len(specs)
	if missing := coverage.MissingIn(specs, specSchema); len(missing) > 0 {
		err := fmt.Errorf("after the CRD rejected %d variants, no spec covers %d items, such as %s; rejected:\n  %s",
			len(rejected), len(missing), missing[0], strings.Join(result.rejected, "\n  "))
		if strict {
			return nil, err
		}
		result.warnings = append(result.warnings, err.Error())
	}
	return result, nil
}

// rejectedByTheCRD loads the scenarios into a private API server with the CRDs of the directory,
// and returns the objects that it rejects.
func rejectedByTheCRD(ctx context.Context, set *scenarios.Set, crds, assets, workDir string) ([]kube.LoadError, error) {
	data, err := set.YAML()
	if err != nil {
		return nil, err
	}
	snap, err := snapshot.Parse(data)
	if err != nil {
		return nil, err
	}
	cluster, err := kube.Start(assets, workDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cluster.Stop() }()
	if err := cluster.InstallCRDs(ctx, crds); err != nil {
		return nil, err
	}
	_, rejected, err := cluster.Load(ctx, snap.Namespaces(), snap.Objects)
	return rejected, err
}

// writeAlertScenarios writes the snapshot of every Alert scenario of the --from version to path.
func writeAlertScenarios(ctx context.Context, opts options, path string, out io.Writer) error {
	ref := opts.from
	if ref == "" {
		ref = "HEAD"
	}
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	repo, err := build.RepoRoot(ctx, wd)
	if err != nil {
		return fmt.Errorf("run the tool inside the operator repository: %w", err)
	}
	version, err := resolveVersion(ctx, ref, "", "", "", "--from")
	if err != nil {
		return err
	}
	workDir, err := os.MkdirTemp("", "upgrade-dryrun-scenarios-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(workDir) }()
	// The scenarios of this commit must cover its CRD. An older version keeps going with
	// warnings: see scenarioResult.warnings.
	head, err := build.Git(ctx, repo, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	commit, err := build.Git(ctx, repo, "rev-parse", ref+"^{commit}")
	if err != nil {
		return err
	}
	result, err := buildAlertScenarios(ctx, repo, version, ref, opts.envtestAssets, workDir, commit == head)
	if err != nil {
		return err
	}
	for _, warning := range result.warnings {
		if _, err := fmt.Fprintln(out, "warning:", warning); err != nil {
			return err
		}
	}
	if err := os.WriteFile(path, result.data, 0o600); err != nil {
		return fmt.Errorf("write the scenarios: %w", err)
	}
	_, err = fmt.Fprintf(out, "Wrote %d Alerts of %s to %s; the CRD rejected %d variants, whose items other specs cover.\n",
		result.alerts, ref, path, len(result.rejected))
	return err
}

func gitShow(ctx context.Context, repo, ref, path string) ([]byte, error) {
	data, err := build.Git(ctx, repo, "show", ref+":"+path)
	if err != nil {
		return nil, fmt.Errorf("read %s at %s: %w", path, ref, err)
	}
	return []byte(data), nil
}
