package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/build"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/contract"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/fake"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/kube"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/operator"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/report"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/snapshot"
)

// dryRun is one run of the tool. Its steps add their findings to it.
type dryRun struct {
	opts       options
	oldVersion *build.Version
	newVersion *build.Version
	snap       *snapshot.Snapshot
	gvk        schema.GroupVersionKind   // the checked kind
	references []schema.GroupVersionKind // the other kinds of the snapshot
	workDir    string
	cert       tls.Certificate
	caFile     string

	rejected   []report.Rejected
	rewrites   []compare.SpecRewrite
	stops      []report.OperatorStop
	denials    []report.RBACDenial
	failedRefs [][]failedReference
	notes      []string
	warnings   []string // what the API servers did not do in time
	orphans    []string // remote objects that no CR names
	// skipped are the objects that the old CRD rejects, with --skip-rejected. The fresh stage
	// leaves them out too, so both versions create the same objects.
	skipped []kube.LoadError
	// removedKinds are the kinds whose CRDs the new version removes. No later load has their
	// objects: the API server has no CRD to create them with. The CRD REMOVED finding names them.
	removedKinds map[string]bool
}

// stage is one private API server and one fake API with the snapshot loaded.
type stage struct {
	name    string
	api     *fake.Server
	cluster *kube.Cluster
	runner  phaseRunner
	specs   map[string]map[string][]byte // the specs at the last check, by kind and "namespace/name"
	crds    *build.Version               // the version whose CRDs the stage loaded the snapshot with
	served  string                       // the version whose CRDs the API server serves now
	// pending are load waves that the next phase loads: the waves after the first one, and the
	// objects that only the new CRDs accept. rejected are the objects that the API server rejected
	// when the stage loaded the snapshot.
	pending  [][]*unstructured.Unstructured
	rejected []kube.LoadError
	// held are the objects that --skip-rejected held back because they refer to a rejected one.
	held []*unstructured.Unstructured
}

// kinds are the checked kind and the referenced kinds.
func (d *dryRun) kinds() []schema.GroupVersionKind {
	return append([]schema.GroupVersionKind{d.gvk}, d.references...)
}

// newStage starts a private API server and a fake API, installs the CRDs of the version, and
// loads the snapshot and the placeholder Secrets. Call close when the stage is done.
func (d *dryRun) newStage(ctx context.Context, name string, crds *build.Version) (st *stage, closeStage func(), err error) {
	dir := filepath.Join(d.workDir, name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, nil, fmt.Errorf("make the directory of %s: %w", name, err)
	}
	api := fake.New(d.snap.BackendNames())
	api.RequireKey(operator.DummyAPIKey)
	if err := api.Start(d.cert); err != nil {
		return nil, nil, err
	}
	cluster, err := kube.Start(d.opts.envtestAssets, dir)
	if err != nil {
		_ = api.Close()
		return nil, nil, err
	}
	closeStage = func() {
		_ = cluster.Stop()
		_ = api.Close()
	}
	defer func() {
		if err != nil {
			closeStage()
		}
	}()

	if err := cluster.InstallCRDs(ctx, crds.CRDsDir); err != nil {
		return nil, nil, err
	}
	if name == stageUpgrade {
		if err := cluster.SeedStoredVersions(ctx); err != nil {
			return nil, nil, err
		}
	}
	waves := snapshot.Waves(d.loadable())
	var first []*unstructured.Unstructured
	if len(waves) > 0 {
		first, waves = waves[0], waves[1:]
	}
	_, loadErrors, err := cluster.Load(ctx, d.snap.Namespaces(), first)
	if err != nil {
		return nil, nil, err
	}
	if err := cluster.CreateSecrets(ctx, d.snap.SecretRefs()); err != nil {
		return nil, nil, err
	}
	specs, err := d.specs(ctx, cluster)
	if err != nil {
		return nil, nil, err
	}
	return &stage{
		name:     name,
		api:      api,
		cluster:  cluster,
		specs:    specs,
		crds:     crds,
		served:   crds.Ref,
		pending:  waves,
		rejected: loadErrors,
		runner: phaseRunner{
			cluster:    cluster,
			api:        api,
			gvk:        d.gvk,
			references: d.references,
			wait:       kube.WaitOptions{Timeout: d.opts.phaseTimeout, Settle: d.opts.settle, Poll: time.Second},
			quiet:      d.opts.quiet,
			operator: operator.Config{
				Domain: fake.Domain(api.Port()),
				CAFile: d.caFile,
				Kinds:  d.snap.Kinds(),
			},
			workDir: dir,
		},
	}, closeStage, nil
}

// loadable are the objects of the snapshot without the ones that --skip-rejected left out, and
// without the objects of a removed kind.
func (d *dryRun) loadable() []*unstructured.Unstructured {
	skip := map[string]bool{}
	for _, x := range d.skipped {
		skip[x.Kind+"/"+x.Namespace+"/"+x.Name] = true
	}
	var out []*unstructured.Unstructured
	for _, obj := range d.snap.Objects {
		if !skip[obj.GetKind()+"/"+obj.GetNamespace()+"/"+obj.GetName()] && !d.removedKinds[obj.GetKind()] {
			out = append(out, obj)
		}
	}
	return out
}

// recordLoadErrors records the objects that the API server rejected when the stage loaded the
// snapshot: as findings, or, with --skip-rejected in the upgrade stage, as objects that the fresh
// stage leaves out too.
func (d *dryRun) recordLoadErrors(st *stage) {
	if d.opts.skipRejected && st.name == stageUpgrade {
		if len(st.rejected) > 0 {
			where := "loaded after the CRD upgrade, before the bridge phase"
			if d.opts.noBridge {
				where = "left out"
			}
			d.notes = append(d.notes, fmt.Sprintf("%d objects that the CRD of %s rejects, and %d that refer to them, are %s (--skip-rejected)",
				len(st.rejected), st.crds.Ref, len(st.held), where))
		}
		d.skipped = st.rejected
		for _, obj := range st.held {
			d.skipped = append(d.skipped, kube.LoadError{Kind: obj.GetKind(), Namespace: obj.GetNamespace(),
				Name: obj.GetName(), Err: errors.New("refers to an object that the CRD rejects")})
		}
		return
	}
	d.addRejected(rejected(st.rejected, st.crds.Ref))
}

// rejectedBy tells whether the CRD of the version rejected the object.
func (d *dryRun) rejectedBy(kind, namespace, name, version string) bool {
	for _, x := range d.rejected {
		if x.Kind == kind && x.Namespace == namespace && x.Name == name && x.By == version {
			return true
		}
	}
	return false
}

// addRejected adds rejected objects, each once per version.
func (d *dryRun) addRejected(objects []report.Rejected) {
	for _, x := range objects {
		found := false
		for _, old := range d.rejected {
			if old.Kind == x.Kind && old.Namespace == x.Namespace && old.Name == x.Name && old.By == x.By {
				found = true
				break
			}
		}
		if !found {
			d.rejected = append(d.rejected, x)
		}
	}
}

// specs returns the specs of every kind of the snapshot, by kind.
func (d *dryRun) specs(ctx context.Context, cluster *kube.Cluster) (map[string]map[string][]byte, error) {
	out := map[string]map[string][]byte{}
	for _, gvk := range d.kinds() {
		specs, err := cluster.Specs(ctx, gvk)
		if err != nil {
			return nil, err
		}
		out[gvk.Kind] = specs
	}
	return out, nil
}

// checkSpecs records the specs of every kind that changed since the last check of the stage. A
// write-back that drops a field of a webhook breaks it as much as one of an Alert.
func (d *dryRun) checkSpecs(ctx context.Context, st *stage, phase, by string) error {
	current, err := d.specs(ctx, st.cluster)
	if err != nil {
		return err
	}
	for _, gvk := range d.kinds() {
		specSchema, err := st.cluster.SpecSchema(ctx, gvk)
		if err != nil {
			return err
		}
		found, err := compare.SpecRewrites(gvk.Kind, st.specs[gvk.Kind], current[gvk.Kind], phase, by, specSchema)
		if err != nil {
			return err
		}
		d.rewrites = append(d.rewrites, found...)
	}
	st.specs = current
	return nil
}

// addLoaded adds the specs of objects that a phase loaded, as the API server stored them, so the
// next check compares from that moment.
func (st *stage) addLoaded(objects []*unstructured.Unstructured) error {
	for _, obj := range objects {
		spec, err := json.Marshal(obj.Object["spec"])
		if err != nil {
			return fmt.Errorf("encode the spec of %s %s/%s: %w", obj.GetKind(), obj.GetNamespace(), obj.GetName(), err)
		}
		if st.specs[obj.GetKind()] == nil {
			st.specs[obj.GetKind()] = map[string][]byte{}
		}
		st.specs[obj.GetKind()][obj.GetNamespace()+"/"+obj.GetName()] = spec
	}
	return nil
}

// runPhase runs one phase of a stage, records its findings, and checks the specs after it.
func (d *dryRun) runPhase(ctx context.Context, st *stage, phase string, version *build.Version, kubeconfig string) (*phaseResult, error) {
	waves := st.pending
	st.pending = nil
	var blocker *snapshot.Blocker
	if len(waves) > 0 && phase != phaseCreate {
		// Late objects: one that the new CRDs reject too holds the objects that refer to it.
		blocker = snapshot.NewBlocker()
	}
	if phase == phaseCreate && d.opts.skipRejected && st.name == stageUpgrade {
		// An object that refers to a rejected one would fail in every phase, for a reason that
		// the run left out on purpose: it waits with the rejected objects.
		blocker = snapshot.NewBlocker()
		for _, x := range st.rejected {
			blocker.Block(x.Namespace, x.Name)
		}
	}
	result, err := st.runner.run(ctx, phase, version, kubeconfig, waves, blocker)
	if err != nil {
		return nil, err
	}
	st.held = append(st.held, result.held...)
	// A spec of a later wave is checked from the moment the API server stored it.
	if err := st.addLoaded(result.loaded); err != nil {
		return nil, err
	}
	if phase == phaseCreate {
		st.rejected = append(st.rejected, result.loadErrors...)
		d.recordLoadErrors(st)
	} else if len(result.loadErrors) > 0 {
		// Only --skip-rejected loads objects after the create phase. An object that the new CRDs
		// reject too is left out, as the old CRD left it out, and so are the objects that refer
		// to it.
		d.notes = append(d.notes, fmt.Sprintf("%d of them the CRDs of %s reject too, and %d refer to those; they are left out",
			len(result.loadErrors), st.served, len(result.held)))
	}
	d.addRejected(rejected(result.statusRejected, st.served))
	d.addPhaseFindings(stageLabel(st, phase), version, result.stopped, result.denied)
	if result.timedOut {
		d.notes = append(d.notes, fmt.Sprintf("Phase %s reached its timeout of %s: an object that is not handled in it may only have had no time.",
			stageLabel(st, phase), d.opts.phaseTimeout))
	}
	d.failedRefs = append(d.failedRefs, result.references)
	return result, d.checkSpecs(ctx, st, stageLabel(st, phase), version.Ref)
}

func (d *dryRun) addPhaseFindings(phase string, version *build.Version, stopped string, denied []string) {
	if stopped != "" {
		d.stops = append(d.stops, report.OperatorStop{Phase: phase, Version: version.Ref, Reason: stopped})
	}
	if len(denied) > 0 {
		d.denials = append(d.denials, report.RBACDenial{Phase: phase, Version: version.Ref, Calls: denied})
	}
}

// stageLabel names a phase of the fresh stage apart from the phase of the same name of the
// upgrade stage.
func stageLabel(st *stage, phase string) string {
	if st.name == stageUpgrade {
		return phase
	}
	return st.name + " " + phase
}

// The stages of a run.
const (
	stageUpgrade = "upgrade" // the old version creates the objects, and the new version takes over
	stageFresh   = "fresh"   // the new version creates the objects in a fresh cluster
)

// execute runs every step and builds the report.
func (d *dryRun) execute(ctx context.Context) (*report.Report, []fake.Record, error) {
	st, closeStage, err := d.newStage(ctx, stageUpgrade, d.oldVersion)
	if err != nil {
		return nil, nil, err
	}
	defer closeStage()

	// Each version runs with its own ClusterRole, as a Helm install gives it. The chart applies
	// the new role with the new CRDs, so in the bridge phase the old version has the new role.
	oldKubeconfig, err := st.cluster.OperatorKubeconfig(ctx, "old", d.oldVersion.Role)
	if err != nil {
		return nil, nil, err
	}
	newKubeconfig, err := st.cluster.OperatorKubeconfig(ctx, "new", d.newVersion.Role)
	if err != nil {
		return nil, nil, err
	}

	created, err := d.runPhase(ctx, st, phaseCreate, d.oldVersion, oldKubeconfig)
	if err != nil {
		return nil, nil, err
	}
	before, err := d.runPhase(ctx, st, phaseBefore, d.oldVersion, oldKubeconfig)
	if err != nil {
		return nil, nil, err
	}
	remoteBefore := st.api.Objects()
	// A field that the old version changes on every write, such as a random UUID, is volatile. Two
	// Update phases in a row find it. A field that only the Create sets apart is not volatile, so a
	// change of it by the new version still shows.
	if _, err := d.runPhase(ctx, st, phaseRepeat, d.oldVersion, oldKubeconfig); err != nil {
		return nil, nil, err
	}
	remoteRepeat := st.api.Objects()
	volatile, err := compare.Volatile(remoteBefore, remoteRepeat)
	if err != nil {
		return nil, nil, err
	}
	if note := compare.VolatileNote(volatile); note != "" {
		d.notes = append(d.notes, note)
	}
	metaBefore, err := st.cluster.Metadata(ctx, d.kinds())
	if err != nil {
		return nil, nil, err
	}

	// Helm deletes a CRD that leaves the chart, with every object of its kind.
	removed, err := st.cluster.RemovedCRDs(ctx, d.newVersion.CRDsDir)
	if err != nil {
		return nil, nil, err
	}
	removedCRDs := d.removeKinds(st, removed)

	// The new CRDs go in as in a Helm upgrade: the API server then reads and validates every
	// stored object with the new schema.
	if err := st.cluster.InstallCRDs(ctx, d.newVersion.CRDsDir); err != nil {
		var refused *kube.CRDRejected
		if !errors.As(err, &refused) {
			return nil, nil, err
		}
		// Helm fails, and the cluster keeps the old CRDs: no later step can run.
		result := d.report(nil, st.api.Records())
		result.CRDUpgradeRefused = rejectReason(refused.Err)
		result.CRDsRemoved = removedCRDs
		return result, st.api.Records(), nil
	}
	st.served = d.newVersion.Ref
	if err := d.checkSpecs(ctx, st, phaseCRDs, "the CRDs of "+d.newVersion.Ref); err != nil {
		return nil, nil, err
	}
	checkErrors, err := st.cluster.CheckObjects(ctx, d.kinds())
	if err != nil {
		return nil, nil, err
	}
	d.addRejected(rejected(checkErrors, d.newVersion.Ref))

	// With --skip-rejected, the objects that only the new CRDs accept go in now, as a user applies
	// them with the upgrade. The old version, still the leader in the bridge phase, then handles
	// objects with fields that it does not know, and can drop them when it writes the object back.
	remoteBase := remoteRepeat
	var bridgeAlerts []compare.Alert
	late := map[string]bool{}
	var lateBridge []kube.ObjectState // the states of the late Alerts at the end of the bridge phase
	if !d.opts.noBridge {
		lateObjects := d.skippedObjects()
		st.pending = snapshot.Waves(lateObjects)
		for _, obj := range lateObjects {
			if obj.GetKind() == d.gvk.Kind {
				late[obj.GetNamespace()+"/"+obj.GetName()] = true
			}
		}
		bridge, err := d.runPhase(ctx, st, phaseBridge, d.oldVersion, newKubeconfig)
		if err != nil {
			return nil, nil, err
		}
		records := st.api.Records()
		bridgeAlerts, err = d.compareAlerts(before.states, bridge.states, records, phaseBefore, phaseBridge, late,
			bridge.states, phaseBridge, false)
		if err != nil {
			return nil, nil, err
		}
		bridgeAlerts = notSame(bridgeAlerts)
		lateBridge = bridge.states
		if len(lateObjects) > 0 {
			// The late objects have no before and repeat phases, so a second bridge phase finds
			// their volatile fields. Their remote objects are compared from its end. (An object
			// that the bridge phase creates for another reason then shows no more.)
			remoteBridge := st.api.Objects()
			if _, err := d.runPhase(ctx, st, phaseBridgeRepeat, d.oldVersion, newKubeconfig); err != nil {
				return nil, nil, err
			}
			remoteBridgeRepeat := st.api.Objects()
			lateVolatile, err := compare.Volatile(remoteBridge, remoteBridgeRepeat)
			if err != nil {
				return nil, nil, err
			}
			for key, paths := range lateVolatile {
				if volatile[key] == nil {
					volatile[key] = map[string]bool{}
				}
				for path := range paths {
					volatile[key][path] = true
				}
			}
			remoteBase = withNew(remoteRepeat, remoteBridgeRepeat)
		}
	}

	after, err := d.runPhase(ctx, st, phaseAfter, d.newVersion, newKubeconfig)
	if err != nil {
		return nil, nil, err
	}
	d.warnings = append(d.warnings, st.cluster.Warnings...)
	remoteChanges, err := compare.RemoteState(remoteBase, st.api.Objects(), fake.AlertKind, volatile)
	if err != nil {
		return nil, nil, err
	}
	metaAfter, err := st.cluster.Metadata(ctx, d.kinds())
	if err != nil {
		return nil, nil, err
	}
	metadataChanges, err := compare.Metadata(metaBefore, metaAfter)
	if err != nil {
		return nil, nil, err
	}

	var notDeleted []report.NotDeleted
	if !d.opts.noDelete {
		if notDeleted, err = d.deletePhase(ctx, st, newKubeconfig); err != nil {
			return nil, nil, err
		}
	}
	records := st.api.Records()

	var creates []compare.Alert
	var freshRecords []fake.Record
	if !d.opts.noFresh {
		if creates, freshRecords, err = d.freshCreate(ctx, created, records); err != nil {
			return nil, nil, err
		}
	}

	alerts, err := d.compareAlerts(before.states, after.states, records, phaseBefore, phaseAfter, late, lateBridge,
		phaseBridge, true)
	if err != nil {
		return nil, nil, err
	}
	upgrade, bridgeOnly := d.classifiers(ctx)
	upgrade.Classify(alerts)
	upgrade.Classify(creates)
	upgrade.ClassifyRemote(remoteChanges, records,
		[]string{phaseCreate, phaseBefore, phaseRepeat, phaseBridge, phaseBridgeRepeat}, phaseAfter)
	bridgeOnly.Classify(bridgeAlerts)
	all := append(append([]fake.Record(nil), records...), freshRecords...)
	result := d.report(alerts, all)
	result.CRDsRemoved = removedCRDs
	hostChange, hostKnown := compare.HostChange(records, []string{phaseCreate, phaseBefore, phaseRepeat},
		phaseBridge, phaseAfter, phaseDelete)
	result.APIHostChange = hostChange
	if !hostKnown {
		result.Notes = append(result.Notes, "The API host is not compared: the old version made no API request, "+
			"so nothing shows its host.")
	}
	result.Orphans = d.orphans
	result.RemoteChanges = remoteChanges
	result.Bridge = bridgeAlerts
	result.Creates = creates
	result.MetadataChanges = metadataChanges
	result.NotDeleted = notDeleted
	result.Notes = append(result.Notes, compare.Notes(records, phaseBefore, phaseAfter)...)
	result.NotChecked = d.notChecked()
	result.SettleFixed()
	return result, all, nil
}

// existingRewrites splits off the rewrites that the old version made before the upgrade: in the
// phases create, before, and repeat of the upgrade stage, with its own CRDs. A cluster that runs the
// old version has them already, so the upgrade neither makes nor changes them. A rewrite in a later
// phase, or by the new version, stays a finding.
func (d *dryRun) existingRewrites(rewrites []compare.SpecRewrite) (findings, existing []compare.SpecRewrite) {
	for _, w := range rewrites {
		switch {
		case w.Version == d.oldVersion.Ref && (w.Phase == phaseCreate || w.Phase == phaseBefore || w.Phase == phaseRepeat):
			existing = append(existing, w)
		default:
			findings = append(findings, w)
		}
	}
	return findings, existing
}

// classifiers read the API contracts of the two versions. upgrade classifies a change from the
// old version to the new one. bridgeOnly classifies a change of the old version under the new
// CRDs: its requests follow the old contract on both sides. Without both contracts no change is
// classified, so every change stays unexpected, and a note says why.
func (d *dryRun) classifiers(ctx context.Context) (upgrade, bridgeOnly compare.Classifier) {
	if d.oldVersion.Commit == "" || d.newVersion.Commit == "" {
		d.notes = append(d.notes, "Changes are not classified: a version is not a git ref, so the tool does not "+
			"know its API contract. Every change counts as unexpected.")
		return upgrade, bridgeOnly
	}
	oldContract, err := contract.ForCommit(ctx, d.oldVersion.Repo, d.oldVersion.Commit)
	if err != nil {
		d.notes = append(d.notes, fmt.Sprintf("Changes are not classified: the API contract of %s: %v", d.oldVersion.Ref, err))
		return upgrade, bridgeOnly
	}
	newContract, err := contract.ForCommit(ctx, d.newVersion.Repo, d.newVersion.Commit)
	if err != nil {
		d.notes = append(d.notes, fmt.Sprintf("Changes are not classified: the API contract of %s: %v", d.newVersion.Ref, err))
		return upgrade, bridgeOnly
	}
	return compare.Classifier{Old: oldContract, New: newContract, To: d.newVersion.Ref},
		compare.Classifier{Old: oldContract, New: oldContract, To: d.oldVersion.Ref}
}

// notChecked counts the objects of each kind of the snapshot whose requests the tool does not
// compare. They are loaded, because a checked object can refer to them, but a change of their
// requests is never a finding: the report shows them as not checked, never as the same.
func (d *dryRun) notChecked() []report.KindCount {
	var out []report.KindCount
	for _, kind := range d.snap.Kinds() {
		if kind != snapshot.CheckedKind {
			out = append(out, report.KindCount{Kind: kind, Objects: d.snap.Count(kind)})
		}
	}
	return out
}

// report builds the report with the findings that every step adds to the run.
func (d *dryRun) report(alerts []compare.Alert, records []fake.Record) *report.Report {
	result := report.New(d.oldVersion.Ref, d.newVersion.Ref, snapshot.CheckedKind, alerts, d.rewrites, d.rejected,
		unsupported(records))
	result.SpecRewrites, result.ExistingRewrites = d.existingRewrites(result.SpecRewrites)
	result.FailedReferences = failedReferences(d.failedRefs...)
	result.OperatorStops = d.stops
	result.RBACDenials = d.denials
	result.Notes = append([]string(nil), d.notes...)
	for _, warning := range d.warnings {
		result.Notes = append(result.Notes, "The API server was late: "+warning)
	}
	return result
}

// compareAlerts compares the Alerts of two phases. A late Alert (loaded in the bridge phase) has
// no write in the before phase, so it is compared from lateOld, its states in lateOldPhase.
// newIsNewVersion tells that the new version runs in newPhase, so it can fix an old problem.
func (d *dryRun) compareAlerts(old, updated []kube.ObjectState, records []fake.Record, oldPhase, newPhase string,
	late map[string]bool, lateOld []kube.ObjectState, lateOldPhase string, newIsNewVersion bool) ([]compare.Alert, error) {
	var oldStates, newStates, lateStates, lateOldStates []kube.ObjectState
	for _, s := range old {
		if !late[s.Namespace+"/"+s.Name] {
			oldStates = append(oldStates, s)
		}
	}
	for _, s := range lateOld {
		if late[s.Namespace+"/"+s.Name] {
			lateOldStates = append(lateOldStates, s)
		}
	}
	for _, s := range updated {
		if late[s.Namespace+"/"+s.Name] {
			lateStates = append(lateStates, s)
		} else {
			newStates = append(newStates, s)
		}
	}
	alerts, err := compare.Alerts(oldStates, newStates, records, oldPhase, newPhase, newIsNewVersion)
	if err != nil {
		return nil, err
	}
	lateAlerts, err := compare.Alerts(lateOldStates, lateStates, records, lateOldPhase, newPhase, newIsNewVersion)
	if err != nil {
		return nil, err
	}
	return append(alerts, notSame(lateAlerts)...), nil
}

// removeKinds stops checking the kinds whose CRDs the new version removes: no version handles
// their objects any more, and no later load, such as the fresh stage, has them. It returns the findings: a removed CRD with objects in the snapshot. A
// removed CRD without objects in the snapshot is a note, such as a kind that a rollback removes.
func (d *dryRun) removeKinds(st *stage, removed []kube.RemovedCRD) []string {
	gone := map[string]bool{}
	var findings []string
	for _, crd := range removed {
		gone[crd.Kind] = true
		if d.removedKinds == nil {
			d.removedKinds = map[string]bool{}
		}
		d.removedKinds[crd.Kind] = true
		if crd.Objects > 0 {
			findings = append(findings, fmt.Sprintf("%s (%d objects of the snapshot)", crd.Name, crd.Objects))
			continue
		}
		d.notes = append(d.notes, fmt.Sprintf("%s has no CRD %s: Helm deletes it, with every object of the kind in a cluster that has some",
			d.newVersion.Ref, crd.Name))
	}
	var kept []schema.GroupVersionKind
	for _, gvk := range d.references {
		if !gone[gvk.Kind] {
			kept = append(kept, gvk)
		}
	}
	d.references = kept
	st.runner.references = kept
	return findings
}

// skippedObjects are the objects of the snapshot that --skip-rejected left out, without the
// objects of a removed kind.
func (d *dryRun) skippedObjects() []*unstructured.Unstructured {
	skip := map[string]bool{}
	for _, x := range d.skipped {
		skip[x.Kind+"/"+x.Namespace+"/"+x.Name] = true
	}
	var out []*unstructured.Unstructured
	for _, obj := range d.snap.Objects {
		if skip[obj.GetKind()+"/"+obj.GetNamespace()+"/"+obj.GetName()] && !d.removedKinds[obj.GetKind()] {
			out = append(out, obj)
		}
	}
	return out
}

// withNew returns the base with the objects of the current state that the base does not have.
func withNew(base, current compare.Store) compare.Store {
	out := compare.Store{}
	for kind, objects := range base {
		out[kind] = map[string]json.RawMessage{}
		for id, data := range objects {
			out[kind][id] = data
		}
	}
	for kind, objects := range current {
		for id, data := range objects {
			if _, found := out[kind][id]; found {
				continue
			}
			if out[kind] == nil {
				out[kind] = map[string]json.RawMessage{}
			}
			out[kind][id] = data
		}
	}
	return out
}

// deletePhase starts the new version, deletes every CR, and returns what is still there: a CR
// that keeps a finalizer, or a remote object that got no Delete. The new version must delete what
// the old version created.
func (d *dryRun) deletePhase(ctx context.Context, st *stage, kubeconfig string) ([]report.NotDeleted, error) {
	left, stopped, denied, err := st.runner.deleteAll(ctx, phaseDelete, d.newVersion, kubeconfig)
	if err != nil {
		return nil, err
	}
	d.addPhaseFindings(phaseDelete, d.newVersion, stopped, denied)
	var out []report.NotDeleted
	for _, l := range left {
		out = append(out, report.NotDeleted{Kind: l.Kind, Namespace: l.Namespace, Name: l.Name, Finalizers: l.Finalizers})
	}
	remote, err := compare.RemoteState(st.api.Objects(), nil, "", nil)
	if err != nil {
		return nil, err
	}
	for _, r := range remote {
		out = append(out, report.NotDeleted{Kind: r.Kind, ID: r.ID, Name: r.Name})
	}
	return out, nil
}

// freshCreate loads the snapshot into a fresh cluster with the CRDs of the new version, lets the
// new version create every object, and compares each Create with the Create of the old version
// in the upgrade stage. old is the result of the create phase of the upgrade
// stage.
func (d *dryRun) freshCreate(ctx context.Context, old *phaseResult, upgradeRecords []fake.Record) ([]compare.Alert, []fake.Record, error) {
	st, closeStage, err := d.newStage(ctx, stageFresh, d.newVersion)
	if err != nil {
		return nil, nil, err
	}
	defer closeStage()
	kubeconfig, err := st.cluster.OperatorKubeconfig(ctx, "new", d.newVersion.Role)
	if err != nil {
		return nil, nil, err
	}
	created, err := d.runPhase(ctx, st, phaseCreate, d.newVersion, kubeconfig)
	if err != nil {
		return nil, nil, err
	}
	// A remote Alert that no Alert names in its status is a duplicate Create. (The delete phase
	// finds one of the upgrade stage: nothing deletes it.)
	named := map[string]bool{}
	for _, state := range created.states {
		named[state.ID] = true
	}
	var ids []string
	for id := range st.api.Objects()[fake.AlertKind] {
		if !named[id] {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		d.orphans = append(d.orphans, "remote alert "+id+" (fresh stage)")
	}
	d.warnings = append(d.warnings, st.cluster.Warnings...)
	records := st.api.Records()
	// An Alert that the old CRD rejected has no Create of the old version to compare with; the
	// REJECTED finding names it.
	var newStates []kube.ObjectState
	for _, state := range created.states {
		if !d.rejectedBy(d.gvk.Kind, state.Namespace, state.Name, d.oldVersion.Ref) {
			newStates = append(newStates, state)
		}
	}
	creates, err := compare.Creates(old.states, newStates, upgradeRecords, records, phaseCreate, old.remoteIDs,
		created.remoteIDs)
	if err != nil {
		return nil, nil, err
	}
	return notSame(creates), records, nil
}
