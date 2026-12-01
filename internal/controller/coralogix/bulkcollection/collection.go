// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package bulkcollection reconciles a custom resource that holds a set of remote objects, each
// under a stable key of the spec, through the bulk operations of the API.
//
// The resource has no status id. Its status holds one entry per key with the id of the remote
// object, and a reconcile makes three bulk calls at most: delete the objects of keys that the spec
// dropped, create the objects of keys that have no id, and replace the others.
//
// The package holds the lifecycle that does not depend on an API: finalizer, selector mismatch,
// deletion, per-key status, the conditions, and what each answer of a bulk call means. A kind
// supplies only what depends on the API: the conversion of one item, and the three bulk calls with
// their answers in the normalized form of this package. The operator generator writes that part.
package bulkcollection

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/go-logr/logr"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/client-go/util/retry"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"

	"github.com/coralogix/coralogix-operator/v2/internal/config"
	coralogixreconciler "github.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/coralogix-reconciler"
	"github.com/coralogix/coralogix-operator/v2/internal/monitoring"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

// State is the synchronization state of one key.
type State string

// The states of a key. A CR type declares the same values as its enum.
const (
	StatePending  State = "Pending"
	StateSynced   State = "Synced"
	StateFailed   State = "Failed"
	StateDeleting State = "Deleting"
)

// Item is the status of one key, in the form that the engine reads and writes. The CR type
// converts it to and from its own status type.
type Item struct {
	Key     string
	ID      string // "" until the remote object exists
	State   State
	Message string
	// Carry is the status entry of the CR that the engine read. Writing the entry back starts from
	// it, so a field that the engine does not know stays as it was. A new entry has none.
	Carry any
}

func (i Item) hasID() bool { return i.ID != "" }

// Subject is the custom resource that the engine reconciles.
type Subject interface {
	client.Object
	GetConditions() []metav1.Condition
	SetConditions([]metav1.Condition)
	GetPrintableStatus() string
	SetPrintableStatus(string)
}

// Backend is what depends on the API. C is one item of the bulk Create request and R one item of
// the bulk Replace request.
//
// A Send method returns the answer in normalized form, nil for an empty answer, and the HTTP
// response and the error of the SDK call as they are: the engine wraps them.
type Backend[T Subject, C, R any] interface {
	// BuildCreate converts the item of key to a Create request item. A conversion error fails that
	// key only.
	BuildCreate(ctx context.Context, cr T, key string) (C, error)
	// BuildReplace converts the item of key to a Replace request item for the remote id.
	BuildReplace(ctx context.Context, cr T, key, id string) (R, error)
	// SendCreate sends one bulk Create. The items are in request order.
	SendCreate(ctx context.Context, items []C) (*CreateAnswer, *http.Response, error)
	// SendReplace sends one bulk Replace.
	SendReplace(ctx context.Context, items []R) (*ReplaceAnswer, *http.Response, error)
	// SendDelete sends one bulk Delete of the ids.
	SendDelete(ctx context.Context, ids []string) (*DeleteAnswer, *http.Response, error)
	// DeleteOne deletes one remote object. It is the fallback when the bulk Delete is not
	// possible; a Backend without a single Delete returns ErrNoSingleDelete.
	DeleteOne(ctx context.Context, id string) (*http.Response, error)
}

// ErrNoSingleDelete is what DeleteOne returns when the API has no Delete of one object. The engine
// then reports what the bulk Delete left undone, and does not retry it.
var ErrNoSingleDelete = errors.New("the API has no delete of one object")

// Config describes one kind.
type Config[T Subject, C, R any] struct {
	// Kind is the custom resource kind, GVK its group version kind.
	Kind string
	GVK  schema.GroupVersionKind
	// Noun names an item in messages and statuses, such as "alert".
	Noun string
	// Finalizer is the finalizer of the kind.
	Finalizer string
	// MinItems and MaxItems bound the keys of a spec; the CRD states the same bounds.
	MinItems, MaxItems int
	// Interval is the period of the resync.
	Interval time.Duration

	// New returns an empty custom resource.
	New func() T
	// Keys returns the keys of the spec, in spec order.
	Keys func(cr T) []string
	// Statuses returns the status entries of the CR. SetStatuses replaces them.
	Statuses    func(cr T) []Item
	SetStatuses func(cr T, items []Item)

	Backend Backend[T, C, R]
}

// Reconciler reconciles a Subject through its Backend.
type Reconciler[T Subject, C, R any] struct {
	cfg Config[T, C, R]
}

// New returns the reconciler of the kind.
func New[T Subject, C, R any](cfg Config[T, C, R]) *Reconciler[T, C, R] {
	return &Reconciler[T, C, R]{cfg: cfg}
}

// Reconcile makes the remote objects of the CR match its spec.
func (r *Reconciler[T, C, R]) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	cr := r.cfg.New()
	if err := config.GetClient().Get(ctx, req.NamespacedName, cr); err != nil {
		if k8serrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, fmt.Errorf("get %s failed", r.cfg.Kind)
	}

	reconcileLog := log.FromContext(ctx).WithValues(
		"gvk", r.cfg.GVK.String(),
		"name", req.Name,
		"namespace", req.Namespace,
	)
	original := r.snapshot(cr)

	if !cr.GetDeletionTimestamp().IsZero() {
		return r.reconcileDeletion(ctx, reconcileLog, cr, original)
	}

	if !config.GetConfig().Selector.Matches(cr.GetLabels(), cr.GetNamespace()) {
		return r.reconcileSelectorMismatch(ctx, reconcileLog, cr, original)
	}

	if !controllerutil.ContainsFinalizer(cr, r.cfg.Finalizer) {
		controllerutil.AddFinalizer(cr, r.cfg.Finalizer)
		if err := config.GetClient().Update(ctx, cr); err != nil {
			if k8serrors.IsConflict(err) {
				return ctrl.Result{Requeue: true}, nil
			}
			return ctrl.Result{}, fmt.Errorf("add %s finalizer failed", r.cfg.Kind)
		}
		return ctrl.Result{Requeue: true}, nil
	}

	keys := r.cfg.Keys(cr)
	if err := r.validateKeys(keys); err != nil {
		return r.finish(ctx, cr, original, utils.ReasonPartialFailure, []error{err})
	}

	statusByKey, err := statusMap(r.cfg.Statuses(cr))
	if err != nil {
		return r.finish(ctx, cr, original, utils.ReasonPartialFailure, []error{err})
	}
	desired := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		desired[key] = struct{}{}
		if _, found := statusByKey[key]; !found {
			statusByKey[key] = Item{Key: key, State: StatePending}
		}
	}

	removedKeys := make([]string, 0)
	for key, status := range statusByKey {
		if _, found := desired[key]; found {
			continue
		}
		if status.hasID() {
			removedKeys = append(removedKeys, key)
		} else {
			delete(statusByKey, key)
		}
	}
	sort.Strings(removedKeys)
	if len(removedKeys) > 0 {
		if cleanupErrs := r.deleteItems(ctx, reconcileLog, statusByKey, removedKeys); len(cleanupErrs) > 0 {
			r.cfg.SetStatuses(cr, sortedStatuses(statusByKey))
			return r.finish(ctx, cr, original, utils.ReasonRemoteDeletionFailed, cleanupErrs)
		}
	}

	var reconcileErrs []error
	createdKeys, createErrs, createRequestErr := r.createItems(ctx, reconcileLog, cr, keys, statusByKey)
	reconcileErrs = append(reconcileErrs, createErrs...)
	if len(createdKeys) > 0 {
		statusRecoveryAttempted, err := r.persistCreatedStatus(ctx, cr, statusByKey, createdKeys)
		if err != nil {
			if statusRecoveryAttempted {
				return ctrl.Result{}, fmt.Errorf("save %s status failed", r.cfg.Kind)
			}
			reconcileErrs = append(reconcileErrs, err)
			r.cfg.SetStatuses(cr, sortedStatuses(statusByKey))
			return r.finish(ctx, cr, original, utils.ReasonRemoteCreationFailed, reconcileErrs)
		}
		if statusRecoveryAttempted {
			return ctrl.Result{Requeue: true}, nil
		}
	}
	if createRequestErr != nil {
		reconcileErrs = append(reconcileErrs, createRequestErr)
		r.cfg.SetStatuses(cr, sortedStatuses(statusByKey))
		return r.finish(ctx, cr, original, utils.ReasonRemoteCreationFailed, reconcileErrs)
	}

	replaceErrs, replaceRequestErr := r.replaceItems(ctx, reconcileLog, cr, keys, statusByKey, createdKeys)
	reconcileErrs = append(reconcileErrs, replaceErrs...)
	if replaceRequestErr != nil {
		reconcileErrs = append(reconcileErrs, replaceRequestErr)
		r.cfg.SetStatuses(cr, sortedStatuses(statusByKey))
		return r.finish(ctx, cr, original, utils.ReasonRemoteUpdateFailed, reconcileErrs)
	}

	r.cfg.SetStatuses(cr, sortedStatuses(statusByKey))
	if len(reconcileErrs) == 0 {
		if err := r.validateSynchronized(desired, statusByKey); err != nil {
			reconcileErrs = append(reconcileErrs, err)
		}
	}
	return r.finish(ctx, cr, original, utils.ReasonPartialFailure, reconcileErrs)
}

func (r *Reconciler[T, C, R]) reconcileDeletion(ctx context.Context, reconcileLog logr.Logger, cr T, original T) (ctrl.Result, error) {
	statusByKey, err := statusMap(r.cfg.Statuses(cr))
	if err != nil {
		return r.finish(ctx, cr, original, utils.ReasonRemoteDeletionFailed, []error{err})
	}
	keys := keysWithIDs(statusByKey)
	if cleanupErrs := r.deleteItems(ctx, reconcileLog, statusByKey, keys); len(cleanupErrs) > 0 {
		r.cfg.SetStatuses(cr, sortedStatuses(statusByKey))
		return r.finish(ctx, cr, original, utils.ReasonRemoteDeletionFailed, cleanupErrs)
	}

	r.cfg.SetStatuses(cr, nil)
	if err := r.updateStatusIfChanged(ctx, cr, original); err != nil {
		if k8serrors.IsNotFound(err) {
			monitoring.DeleteResourceInfoMetric(r.cfg.Kind, cr.GetName(), cr.GetNamespace())
			return ctrl.Result{}, nil
		}
		if k8serrors.IsConflict(err) {
			return ctrl.Result{Requeue: true}, nil
		}
		return ctrl.Result{}, fmt.Errorf("update %s deletion progress failed", r.cfg.Kind)
	}
	if controllerutil.ContainsFinalizer(cr, r.cfg.Finalizer) {
		controllerutil.RemoveFinalizer(cr, r.cfg.Finalizer)
		if err := config.GetClient().Update(ctx, cr); err != nil {
			if k8serrors.IsNotFound(err) {
				monitoring.DeleteResourceInfoMetric(r.cfg.Kind, cr.GetName(), cr.GetNamespace())
				return ctrl.Result{}, nil
			}
			if k8serrors.IsConflict(err) {
				return ctrl.Result{Requeue: true}, nil
			}
			return ctrl.Result{}, fmt.Errorf("remove %s finalizer failed", r.cfg.Kind)
		}
	}
	monitoring.DeleteResourceInfoMetric(r.cfg.Kind, cr.GetName(), cr.GetNamespace())
	return ctrl.Result{}, nil
}

func (r *Reconciler[T, C, R]) reconcileSelectorMismatch(ctx context.Context, reconcileLog logr.Logger, cr T, original T) (ctrl.Result, error) {
	statusByKey, err := statusMap(r.cfg.Statuses(cr))
	if err != nil {
		return r.finish(ctx, cr, original, utils.ReasonRemoteDeletionFailed, []error{err})
	}
	if cleanupErrs := r.deleteItems(ctx, reconcileLog, statusByKey, keysWithIDs(statusByKey)); len(cleanupErrs) > 0 {
		r.cfg.SetStatuses(cr, sortedStatuses(statusByKey))
		return r.finish(ctx, cr, original, utils.ReasonRemoteDeletionFailed, cleanupErrs)
	}

	r.cfg.SetStatuses(cr, nil)
	cr.SetConditions(nil)
	cr.SetPrintableStatus("")
	if err := r.updateStatusIfChanged(ctx, cr, original); err != nil {
		if k8serrors.IsConflict(err) {
			return ctrl.Result{Requeue: true}, nil
		}
		return ctrl.Result{}, fmt.Errorf("clear %s status after selector mismatch failed", r.cfg.Kind)
	}
	if controllerutil.ContainsFinalizer(cr, r.cfg.Finalizer) {
		controllerutil.RemoveFinalizer(cr, r.cfg.Finalizer)
		if err := config.GetClient().Update(ctx, cr); err != nil {
			if k8serrors.IsConflict(err) {
				return ctrl.Result{Requeue: true}, nil
			}
			return ctrl.Result{}, fmt.Errorf("remove %s finalizer after selector mismatch failed", r.cfg.Kind)
		}
	}
	monitoring.DeleteResourceInfoMetric(r.cfg.Kind, cr.GetName(), cr.GetNamespace())
	return ctrl.Result{}, nil
}

// createItems sends one bulk Create for the keys that have no id. It returns the keys that the
// answer created, the errors of single keys, and the error of the request itself.
func (r *Reconciler[T, C, R]) createItems(
	ctx context.Context,
	reconcileLog logr.Logger,
	cr T,
	keys []string,
	statusByKey map[string]Item,
) (map[string]struct{}, []error, error) {
	sorted := sortedKeys(keys)
	items := make([]C, 0, len(sorted))
	requestKeys := make([]string, 0, len(sorted))
	var itemErrs []error
	for _, key := range sorted {
		if statusByKey[key].hasID() {
			continue
		}
		item, err := r.cfg.Backend.BuildCreate(ctx, cr, key)
		if err != nil {
			itemErrs = append(itemErrs, fmt.Errorf("convert %s %q for create: %w", r.cfg.Noun, key, err))
			r.setFailure(statusByKey, key)
			continue
		}
		items = append(items, item)
		requestKeys = append(requestKeys, key)
	}
	createdKeys := make(map[string]struct{}, len(requestKeys))
	if len(items) == 0 {
		return createdKeys, itemErrs, nil
	}

	reconcileLog.Info("Creating remote "+r.cfg.Noun+"s", "count", len(items))
	answer, httpResponse, err := r.cfg.Backend.SendCreate(ctx, items)
	if err != nil {
		return createdKeys, itemErrs, fmt.Errorf("bulk create remote %ss: %w", r.cfg.Noun, cxsdk.NewAPIError(httpResponse, err))
	}
	return createdKeys, append(itemErrs, r.applyCreateAnswer(requestKeys, answer, statusByKey, createdKeys)...), nil
}

// persistCreatedStatus writes remote IDs before the reconcile continues. If the status write
// fails, it retries against the latest object and keeps the returned IDs under their stable keys.
// A failed write does not prove that the API server did not persist the IDs.
func (r *Reconciler[T, C, R]) persistCreatedStatus(
	ctx context.Context,
	cr T,
	statusByKey map[string]Item,
	createdKeys map[string]struct{},
) (bool, error) {
	r.cfg.SetStatuses(cr, sortedStatuses(statusByKey))
	statusUpdateErr := config.GetClient().Status().Update(ctx, cr)
	if statusUpdateErr == nil {
		return false, nil
	}

	err := retry.OnError(retry.DefaultBackoff, k8serrors.IsConflict, func() error {
		latest := r.cfg.New()
		if err := config.GetClient().Get(ctx, client.ObjectKeyFromObject(cr), latest); err != nil {
			return err
		}
		latestStatuses, err := statusMap(r.cfg.Statuses(latest))
		if err != nil {
			return fmt.Errorf("read latest %s status after conflict: %w", r.cfg.Kind, err)
		}
		for key := range createdKeys {
			status, found := statusByKey[key]
			if found && status.hasID() {
				latestStatuses[key] = status
			}
		}
		r.cfg.SetStatuses(latest, sortedStatuses(latestStatuses))
		return config.GetClient().Status().Update(ctx, latest)
	})
	if err != nil {
		return true, fmt.Errorf("persist created %s IDs after status update error: %w", r.cfg.Kind, errors.Join(statusUpdateErr, err))
	}
	return true, nil
}

// replaceItems sends one bulk Replace for the keys that have an id and were not created in this
// reconcile.
func (r *Reconciler[T, C, R]) replaceItems(
	ctx context.Context,
	reconcileLog logr.Logger,
	cr T,
	keys []string,
	statusByKey map[string]Item,
	createdKeys map[string]struct{},
) ([]error, error) {
	sorted := sortedKeys(keys)
	items := make([]R, 0, len(sorted))
	requestIDs := make(map[string]string, len(sorted))
	var itemErrs []error
	for _, key := range sorted {
		if _, created := createdKeys[key]; created {
			continue
		}
		status := statusByKey[key]
		if !status.hasID() {
			continue
		}
		item, err := r.cfg.Backend.BuildReplace(ctx, cr, key, status.ID)
		if err != nil {
			itemErrs = append(itemErrs, fmt.Errorf("convert %s %q for replace: %w", r.cfg.Noun, key, err))
			r.setFailure(statusByKey, key)
			continue
		}
		items = append(items, item)
		requestIDs[status.ID] = key
	}
	if len(items) == 0 {
		return itemErrs, nil
	}

	reconcileLog.Info("Replacing remote "+r.cfg.Noun+"s", "count", len(items))
	answer, httpResponse, err := r.cfg.Backend.SendReplace(ctx, items)
	if err != nil {
		return itemErrs, fmt.Errorf("bulk replace remote %ss: %w", r.cfg.Noun, cxsdk.NewAPIError(httpResponse, err))
	}
	return append(itemErrs, r.applyReplaceAnswer(requestIDs, answer, statusByKey)...), nil
}

// deleteItems deletes the remote objects of keys in one bulk call. A key that the answer confirms
// as gone leaves the status.
func (r *Reconciler[T, C, R]) deleteItems(
	ctx context.Context,
	reconcileLog logr.Logger,
	statusByKey map[string]Item,
	keys []string,
) []error {
	if len(keys) == 0 {
		return nil
	}
	sort.Strings(keys)
	ids := make([]string, 0, len(keys))
	idToKey := make(map[string]string, len(keys))
	for _, key := range keys {
		status := statusByKey[key]
		if !status.hasID() {
			delete(statusByKey, key)
			continue
		}
		status.State = StateDeleting
		status.Message = ""
		statusByKey[key] = status
		ids = append(ids, status.ID)
		idToKey[status.ID] = key
	}
	if len(ids) == 0 {
		return nil
	}

	reconcileLog.Info("Deleting remote "+r.cfg.Noun+"s", "count", len(ids))
	answer, httpResponse, err := r.cfg.Backend.SendDelete(ctx, ids)
	if err != nil {
		if httpResponse != nil && httpResponse.StatusCode == http.StatusBadRequest {
			return r.deleteIndividually(ctx, statusByKey, ids, idToKey)
		}
		apiErr := cxsdk.NewAPIError(httpResponse, err)
		message := coralogixreconciler.SafeReconcileError("delete", utils.ReasonRemoteDeletionFailed, apiErr).Error()
		for _, key := range keys {
			status := statusByKey[key]
			status.Message = message
			statusByKey[key] = status
		}
		return []error{errors.New(message)}
	}
	if answer == nil {
		return []error{fmt.Errorf("bulk delete remote %ss: response is empty", r.cfg.Noun)}
	}
	return r.applyDeleteAnswer(ctx, statusByKey, ids, idToKey, answer)
}

// applyDeleteAnswer drops the keys that the answer confirms as gone. The API does not list an id
// that it does not know, neither as deleted nor as not found, so an id that the answer leaves out
// is checked with a delete of that one object: a 404 confirms that it is gone, and any other
// failure keeps the key.
func (r *Reconciler[T, C, R]) applyDeleteAnswer(
	ctx context.Context,
	statusByKey map[string]Item,
	ids []string,
	idToKey map[string]string,
	answer *DeleteAnswer,
) []error {
	completed := make(map[string]struct{}, len(answer.Deleted)+len(answer.NotFound))
	for _, id := range answer.Deleted {
		completed[id] = struct{}{}
	}
	for _, id := range answer.NotFound {
		completed[id] = struct{}{}
	}
	var resultErrs []error
	var omitted []string
	for _, id := range ids {
		if _, done := completed[id]; done {
			delete(statusByKey, idToKey[id])
			continue
		}
		omitted = append(omitted, id)
	}
	if len(omitted) > 0 {
		resultErrs = append(resultErrs, r.deleteIndividually(ctx, statusByKey, omitted, idToKey)...)
	}
	for id := range completed {
		if _, requested := idToKey[id]; !requested {
			resultErrs = append(resultErrs, fmt.Errorf("bulk delete response returned unknown ID %q", id))
		}
	}
	return resultErrs
}

// deleteIndividually deletes the objects of ids one by one. A 404 is a deletion.
func (r *Reconciler[T, C, R]) deleteIndividually(
	ctx context.Context,
	statusByKey map[string]Item,
	ids []string,
	idToKey map[string]string,
) []error {
	var resultErrs []error
	for _, id := range ids {
		key := idToKey[id]
		httpResponse, err := r.cfg.Backend.DeleteOne(ctx, id)
		if err == nil {
			delete(statusByKey, key)
			continue
		}
		if errors.Is(err, ErrNoSingleDelete) {
			status := statusByKey[key]
			status.Message = fmt.Sprintf("bulk delete response omitted %s %q with ID %q", r.cfg.Noun, key, id)
			statusByKey[key] = status
			resultErrs = append(resultErrs, errors.New(status.Message))
			continue
		}
		apiErr := cxsdk.NewAPIError(httpResponse, err)
		if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
			delete(statusByKey, key)
			continue
		}
		status := statusByKey[key]
		status.Message = r.noun() + " reconciliation failed"
		statusByKey[key] = status
		resultErrs = append(resultErrs, fmt.Errorf("delete %s %q with ID %q: %w", r.cfg.Noun, key, id, apiErr))
	}
	return resultErrs
}

func (r *Reconciler[T, C, R]) finish(ctx context.Context, cr T, original T, reason string, reconcileErrs []error) (ctrl.Result, error) {
	if len(reconcileErrs) > 0 {
		operation := "reconcile"
		switch reason {
		case utils.ReasonRemoteCreationFailed:
			operation = "create"
		case utils.ReasonRemoteUpdateFailed:
			operation = "update"
		}
		conditions := cr.GetConditions()
		safeErr := coralogixreconciler.SafeReconcileError(operation, reason, errors.Join(reconcileErrs...))
		utils.SetSyncedConditionFalse(&conditions, cr.GetGeneration(), reason, safeErr.Error())
		cr.SetConditions(conditions)
		cr.SetPrintableStatus("RemoteUnsynced")
		if err := r.updateStatusIfChanged(ctx, cr, original); err != nil {
			if k8serrors.IsConflict(err) {
				return ctrl.Result{Requeue: true}, nil
			}
			return ctrl.Result{}, fmt.Errorf("update failed %s status failed", r.cfg.Kind)
		}
		monitoring.SetResourceInfoMetricUnsynced(r.cfg.Kind, cr.GetName(), cr.GetNamespace())
		return ctrl.Result{}, safeErr
	}

	conditions := cr.GetConditions()
	utils.SetSyncedConditionTrue(&conditions, cr.GetGeneration(), utils.ReasonRemoteSyncedSuccessfully)
	cr.SetConditions(conditions)
	cr.SetPrintableStatus("RemoteSynced")
	if err := r.updateStatusIfChanged(ctx, cr, original); err != nil {
		if k8serrors.IsConflict(err) {
			return ctrl.Result{Requeue: true}, nil
		}
		return ctrl.Result{}, fmt.Errorf("update synchronized %s status failed", r.cfg.Kind)
	}
	monitoring.SetResourceInfoMetricSynced(r.cfg.Kind, cr.GetName(), cr.GetNamespace())
	return ctrl.Result{RequeueAfter: r.cfg.Interval}, nil
}

// snapshot is a copy of the CR before the reconcile changes its status.
func (r *Reconciler[T, C, R]) snapshot(cr T) T {
	return cr.DeepCopyObject().(T)
}

func (r *Reconciler[T, C, R]) updateStatusIfChanged(ctx context.Context, cr T, original T) error {
	if reflect.DeepEqual(r.cfg.Statuses(original), r.cfg.Statuses(cr)) &&
		reflect.DeepEqual(original.GetConditions(), cr.GetConditions()) &&
		original.GetPrintableStatus() == cr.GetPrintableStatus() {
		return nil
	}
	return config.GetClient().Status().Update(ctx, cr)
}

func (r *Reconciler[T, C, R]) validateKeys(keys []string) error {
	if len(keys) < r.cfg.MinItems || len(keys) > r.cfg.MaxItems {
		return fmt.Errorf("%s must contain between %d and %d %ss, got %d", r.cfg.Kind, r.cfg.MinItems, r.cfg.MaxItems, r.cfg.Noun, len(keys))
	}
	seen := make(map[string]struct{}, len(keys))
	var validationErrs []error
	for _, key := range keys {
		if messages := validation.IsDNS1123Label(key); len(messages) > 0 {
			validationErrs = append(validationErrs, fmt.Errorf("invalid %s key %q: %s", r.cfg.Noun, key, strings.Join(messages, ", ")))
		}
		if _, duplicate := seen[key]; duplicate {
			validationErrs = append(validationErrs, fmt.Errorf("duplicate %s key %q", r.cfg.Noun, key))
		}
		seen[key] = struct{}{}
	}
	return errors.Join(validationErrs...)
}

func (r *Reconciler[T, C, R]) validateSynchronized(desired map[string]struct{}, statuses map[string]Item) error {
	if len(desired) != len(statuses) {
		return fmt.Errorf("%s has %d desired %ss and %d status entries", r.cfg.Kind, len(desired), r.cfg.Noun, len(statuses))
	}
	for key := range desired {
		status, found := statuses[key]
		if !found || !status.hasID() || status.State != StateSynced {
			return fmt.Errorf("%s %q is not synchronized", r.cfg.Noun, key)
		}
	}
	return nil
}

func (r *Reconciler[T, C, R]) setFailure(statuses map[string]Item, key string) {
	status := statuses[key]
	status.Key = key
	status.State = StateFailed
	status.Message = r.noun() + " reconciliation failed"
	statuses[key] = status
}

// noun is the item name at the start of a status message.
func (r *Reconciler[T, C, R]) noun() string { return r.cfg.Noun }
