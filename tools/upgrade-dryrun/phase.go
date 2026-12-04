package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/build"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/fake"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/kube"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/operator"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/snapshot"
)

// phaseRunner runs the operator for one phase.
type phaseRunner struct {
	cluster *kube.Cluster
	api     *fake.Server
	gvk     schema.GroupVersionKind
	// references are the other kinds of the snapshot, such as webhooks. They are not compared,
	// but one that fails stops the Alerts that refer to it, so its failure is a finding.
	references []schema.GroupVersionKind
	wait       kube.WaitOptions
	// quiet is how long the fake must get no request before a phase ends. A phase whose objects
	// are all synced can still have a late reconcile that sends another write.
	quiet    time.Duration
	operator operator.Config
	workDir  string
}

// phaseResult is what one phase did.
type phaseResult struct {
	states []kube.ObjectState // the checked objects
	// remoteIDs maps each remote id in the status of an object of any kind to that object.
	remoteIDs compare.RemoteIDs
	// references are the referenced objects that are not synced at the end of the phase.
	references []failedReference
	// stopped is why the operator stopped by itself during the phase; "" when it did not.
	stopped string
	// denied are the calls of the operator that RBAC denied, such as "list secrets".
	denied []string
	// loaded are the objects of the later waves as the API server stored them, and loadErrors are
	// the objects of those waves that it rejected.
	loaded     []*unstructured.Unstructured
	loadErrors []kube.LoadError
	// statusRejected are the objects whose stored status the CRDs reject.
	statusRejected []kube.LoadError
	// held are the objects of the waves that the blocker held back.
	held []*unstructured.Unstructured
	// timedOut tells that the phase reached its timeout: an object of a late wave that is not
	// handled may only have had no time.
	timedOut bool
}

// failedReference is a referenced object that is not synced after a phase.
type failedReference struct {
	gvk   schema.GroupVersionKind
	state kube.ObjectState
	phase string
}

// handled are the checked kind and the referenced kinds that the version reconciles. The phase
// waits only for their objects: an old version never handles a kind that only a newer version
// has, such as an object that --skip-rejected loads after the CRD upgrade.
func (r phaseRunner) handled(version *build.Version) []schema.GroupVersionKind {
	kinds := []schema.GroupVersionKind{r.gvk}
	for _, gvk := range r.references {
		if version.Handles(gvk.Kind) {
			kinds = append(kinds, gvk)
		}
	}
	return kinds
}

// errStopped ends the wait of a phase whose operator stopped by itself.
var errStopped = errors.New("the operator stopped by itself")

// run resets the conditions of every object, starts the operator version, waits until it handled
// every object and the fake got no request for the quiet time, and stops it. Each of the waves is
// loaded when the operator handled the objects before it (see snapshot.Waves). An operator that
// stops by itself is a finding of the phase, not a failure of the tool: the phase ends, and the
// objects keep the state that they have.
// A blocker, when set, holds back the objects of the waves that refer to a rejected object.
func (r phaseRunner) run(ctx context.Context, phase string, version *build.Version, kubeconfig string, waves [][]*unstructured.Unstructured, blocker *snapshot.Blocker) (*phaseResult, error) {
	kinds := r.handled(version)
	statusRejected, err := r.cluster.ResetConditions(ctx, kinds)
	if err != nil {
		return nil, err
	}
	r.api.SetPhase(phase)
	cfg := r.operator
	cfg.Binary = version.Binary
	cfg.Kubeconfig = kubeconfig
	cfg.LogFile = filepath.Join(r.workDir, "operator-"+phase+".log")
	proc, err := operator.Start(cfg)
	if err != nil {
		return nil, err
	}
	// The states are read before the stop. A stop error (an early exit, which the result reports,
	// or a kill after the stop timeout) does not change them.
	defer func() { _ = proc.Stop() }()

	result := &phaseResult{statusRejected: statusRejected}
	start := time.Now()
	wait := r.wait
	wait.Deadline = start.Add(r.wait.Timeout)
	wait.Abort = func() error {
		if proc.Exited() {
			return errStopped
		}
		return nil
	}
	wait.Panicked = panickedIn(cfg.LogFile)
	// The states are read again below: a late write can change one.
	var byKind map[schema.GroupVersionKind][]kube.ObjectState
	err = r.waitWaves(ctx, kinds, wait, waves, blocker, result)
	result.timedOut = time.Now().After(wait.Deadline)
	switch {
	case errors.Is(err, errStopped):
		result.stopped = proc.ExitReason()
		if byKind, err = r.states(ctx, kinds); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		if err := r.waitQuiet(ctx, proc, start.Add(r.wait.Timeout)); err != nil {
			if !errors.Is(err, errStopped) {
				return nil, err
			}
			result.stopped = proc.ExitReason()
		}
		// A late write can change a state, so read the states again.
		if byKind, err = r.states(ctx, kinds); err != nil {
			return nil, err
		}
	}

	// The operator cannot write the status of an object whose stored status the CRDs reject, and
	// the object keeps the conditions of the last phase: it is not handled.
	notHandled(byKind, statusRejected)
	for gvk, states := range byKind {
		if err := withPanics(gvk.Kind, states, cfg.LogFile); err != nil {
			return nil, err
		}
	}
	result.states = byKind[r.gvk]
	result.remoteIDs = compare.RemoteIDs{}
	for gvk, states := range byKind {
		for _, state := range states {
			result.remoteIDs.Add(state.ID, gvk.Kind, state.Namespace, state.Name)
		}
	}
	for _, gvk := range kinds[1:] {
		for _, state := range byKind[gvk] {
			if state.State != kube.StateSynced {
				result.references = append(result.references, failedReference{gvk: gvk, state: state, phase: phase})
			}
		}
	}
	if result.denied, err = operator.Denials(cfg.LogFile); err != nil {
		return nil, err
	}
	return result, nil
}

// deleteAll starts the version, deletes every object, and waits until the objects are gone. It
// returns the objects that are still there, why the operator stopped by itself (or ""), and the
// calls that RBAC denied.
func (r phaseRunner) deleteAll(ctx context.Context, phase string, version *build.Version, kubeconfig string) ([]kube.Leftover, string, []string, error) {
	r.api.SetPhase(phase)
	cfg := r.operator
	cfg.Binary = version.Binary
	cfg.Kubeconfig = kubeconfig
	cfg.LogFile = filepath.Join(r.workDir, "operator-"+phase+".log")
	proc, err := operator.Start(cfg)
	if err != nil {
		return nil, "", nil, err
	}
	defer func() { _ = proc.Stop() }()

	wait := r.wait
	wait.Abort = func() error {
		if proc.Exited() {
			return errStopped
		}
		return nil
	}
	kinds := append([]schema.GroupVersionKind{r.gvk}, r.references...)
	left, err := r.cluster.DeleteAll(ctx, kinds, wait)
	stopped := ""
	switch {
	case errors.Is(err, errStopped):
		stopped = proc.ExitReason()
		if left, err = r.cluster.DeleteAll(ctx, kinds, kube.WaitOptions{Poll: time.Second}); err != nil {
			return nil, "", nil, err
		}
	case err != nil:
		return nil, "", nil, err
	default:
		if err := r.waitQuiet(ctx, proc, time.Now().Add(r.wait.Timeout)); err != nil {
			if !errors.Is(err, errStopped) {
				return nil, "", nil, err
			}
			stopped = proc.ExitReason()
		}
	}
	denied, err := operator.Denials(cfg.LogFile)
	if err != nil {
		return nil, "", nil, err
	}
	return left, stopped, denied, nil
}

// waitWaves waits until the operator handled every object, then loads each wave and waits again.
func (r phaseRunner) waitWaves(ctx context.Context, kinds []schema.GroupVersionKind, wait kube.WaitOptions, waves [][]*unstructured.Unstructured, blocker *snapshot.Blocker, result *phaseResult) error {
	if _, err := r.cluster.WaitForPhase(ctx, kinds, wait); err != nil {
		return err
	}
	for _, wave := range waves {
		if blocker != nil {
			var load []*unstructured.Unstructured
			for _, obj := range wave {
				if blocker.Holds(obj) {
					result.held = append(result.held, obj)
				} else {
					load = append(load, obj)
				}
			}
			wave = load
		}
		stored, rejected, err := r.cluster.Load(ctx, nil, wave)
		if err != nil {
			return err
		}
		if blocker != nil {
			for _, x := range rejected {
				blocker.Block(x.Namespace, x.Name)
			}
		}
		result.loaded = append(result.loaded, stored...)
		result.loadErrors = append(result.loadErrors, rejected...)
		if _, err := r.cluster.WaitForPhase(ctx, kinds, wait); err != nil {
			return err
		}
	}
	return nil
}

// notHandled marks the objects of the list as not handled.
func notHandled(byKind map[schema.GroupVersionKind][]kube.ObjectState, objects []kube.LoadError) {
	for gvk, states := range byKind {
		for i := range states {
			for _, x := range objects {
				if x.Kind == gvk.Kind && x.Namespace == states[i].Namespace && x.Name == states[i].Name {
					states[i].State, states[i].Reason = kube.StateNotHandled, "StatusRejected"
				}
			}
		}
	}
}

func (r phaseRunner) states(ctx context.Context, kinds []schema.GroupVersionKind) (map[schema.GroupVersionKind][]kube.ObjectState, error) {
	out := map[schema.GroupVersionKind][]kube.ObjectState{}
	for _, gvk := range kinds {
		states, err := r.cluster.States(ctx, gvk)
		if err != nil {
			return nil, err
		}
		out[gvk] = states
	}
	return out, nil
}

// waitQuiet waits until the fake got no request for the quiet time, or until the deadline. A
// deadline is no error: the comparison then shows a write that keeps changing as not stable.
func (r phaseRunner) waitQuiet(ctx context.Context, proc *operator.Process, deadline time.Time) error {
	for {
		if proc.Exited() {
			return errStopped
		}
		if time.Since(r.api.LastRequest()) >= r.quiet || time.Now().After(deadline) {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for the operator to go quiet: %w", ctx.Err())
		case <-time.After(r.wait.Poll):
		}
	}
}

// panickedIn tells whether the log has a panic of the object. It reads the log once per poll.
func panickedIn(logFile string) func(kind, namespace, name string) (bool, error) {
	var panics map[string]string
	var read time.Time
	return func(kind, namespace, name string) (bool, error) {
		if time.Since(read) >= time.Second {
			var err error
			if panics, err = operator.Panics(logFile); err != nil {
				return false, err
			}
			read = time.Now()
		}
		_, found := panics[operator.PanicKey(kind, namespace, name)]
		return found, nil
	}
}

// withPanics gives an object that the operator did not handle the code location of its panic, if
// the log of the phase has one.
func withPanics(kind string, states []kube.ObjectState, logFile string) error {
	panics, err := operator.Panics(logFile)
	if err != nil {
		return err
	}
	for i := range states {
		if reason, found := panics[operator.PanicKey(kind, states[i].Namespace, states[i].Name)]; found && states[i].State == kube.StateNotHandled {
			states[i].Reason = reason
		}
	}
	return nil
}
