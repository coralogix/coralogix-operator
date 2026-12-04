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

package coralogixreconciler

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	"github.com/coralogix/coralogix-operator/v2/internal/config"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

// These tests cover the order of the Create path: the finalizer comes before the remote Create,
// and the status.id write after the Create survives a concurrent delete. Without this order, a CR
// that is deleted during its Create is removed at once, and the remote resource leaks.

// deleteCR deletes the Dashboard of the test, as a user does while the operator runs.
func (h *hookTest) deleteCR() {
	h.t.Helper()
	require.NoError(h.t, h.client.Delete(context.Background(), h.get()))
}

func (h *hookTest) gone() bool {
	h.t.Helper()
	err := h.client.Get(context.Background(), h.req.NamespacedName, &coralogixv1alpha1.Dashboard{})
	if apierrors.IsNotFound(err) {
		return true
	}
	require.NoError(h.t, err)
	return false
}

// A CR that is deleted while its remote resource is created keeps the finalizer and the id. The
// next run deletes the remote resource with that id, and only then removes the finalizer.
func TestDeleteDuringCreateKeepsTheIDAndDeletesTheRemoteResource(t *testing.T) {
	test := newHookTest(t, newDashboard(false))
	r := &hookReconciler{}
	r.create = func(obj *coralogixv1alpha1.Dashboard) (func(context.Context) error, error) {
		test.deleteCR() // the delete arrives while the API creates the resource
		obj.Status = coralogixv1alpha1.DashboardStatus{ID: ptr(remoteID)}
		return nil, nil
	}
	var deletedID *string
	r.deletion = func(obj *coralogixv1alpha1.Dashboard) error {
		deletedID = obj.Status.ID
		return nil
	}

	require.NoError(t, test.reconcile(r))
	got := test.get()
	require.False(t, got.DeletionTimestamp.IsZero(), "the CR is being deleted")
	require.Equal(t, ptr(remoteID), got.Status.ID, "status.id must survive the delete")
	require.Contains(t, got.Finalizers, r.FinalizerName(), "the finalizer must hold the CR")
	require.Zero(t, r.deletions)

	require.NoError(t, test.reconcile(r))
	require.Equal(t, 1, r.creations)
	require.Equal(t, 1, r.deletions, "the next run deletes the remote resource")
	require.Equal(t, ptr(remoteID), deletedID)
	require.True(t, test.gone(), "the CR is gone after the remote delete")
}

// A follow-up step (afterCreate) does not run for a CR that was deleted during its Create. The
// next run deletes the remote resource.
func TestDeleteDuringCreateSkipsTheFollowUp(t *testing.T) {
	test := newHookTest(t, newDashboard(false))
	r := &hookReconciler{saves: true}
	r.create = func(obj *coralogixv1alpha1.Dashboard) (func(context.Context) error, error) {
		test.deleteCR()
		obj.Status = coralogixv1alpha1.DashboardStatus{ID: ptr(remoteID)}
		return func(context.Context) error { return nil }, nil
	}

	require.NoError(t, test.reconcile(r))
	require.Zero(t, r.followUps)
	require.NoError(t, test.reconcile(r))
	require.Equal(t, 1, r.deletions)
	require.True(t, test.gone())
}

// A remote Create that fails leaves the finalizer and no id. A delete then removes the finalizer
// with no remote call: nothing remote exists.
func TestFailedCreateThenDeleteRemovesTheFinalizerWithoutARemoteDelete(t *testing.T) {
	test := newHookTest(t, newDashboard(false))
	r := &hookReconciler{}
	r.create = func(*coralogixv1alpha1.Dashboard) (func(context.Context) error, error) {
		return nil, errors.New("remote create failed")
	}

	require.EqualError(t, test.reconcile(r), "RemoteCreationFailed (operation=create, category=unknown)")
	got := test.get()
	require.Nil(t, got.Status.ID)
	require.Contains(t, got.Finalizers, r.FinalizerName())

	test.deleteCR()
	require.NoError(t, test.reconcile(r))
	require.Equal(t, 1, r.creations, "no Create on the way out")
	require.Zero(t, r.deletions, "there is no id to delete")
	require.True(t, test.gone())
}

// A finalizer write that fails stops the run before the remote Create, so nothing remote exists.
func TestFailedFinalizerWriteCreatesNothing(t *testing.T) {
	for _, tt := range []struct {
		name    string
		err     error
		wantErr bool
	}{
		{name: "error", err: errors.New("patch failed"), wantErr: true},
		// A conflict requeues without an error, as every conflict of the shared reconciler does.
		{name: "conflict", err: apierrors.NewConflict(schema.GroupResource{Group: "coralogix.com", Resource: "dashboards"}, "dashboard", errors.New("changed")), wantErr: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			test := newHookTest(t, newDashboard(false))
			test.patchErr = tt.err
			r := &hookReconciler{create: createWithID(nil)}

			err := test.reconcile(r)
			require.Equal(t, tt.wantErr, err != nil, "error: %v", err)
			require.Zero(t, r.creations, "no remote Create without the finalizer")
			got := test.get()
			require.Nil(t, got.Status.ID)
			require.Empty(t, got.Finalizers)
		})
	}
}

// The finalizer is in the cluster when the remote Create runs.
func TestFinalizerIsWrittenBeforeTheRemoteCreate(t *testing.T) {
	test := newHookTest(t, newDashboard(false))
	r := &hookReconciler{}
	var finalizers []string
	r.create = func(obj *coralogixv1alpha1.Dashboard) (func(context.Context) error, error) {
		finalizers = test.get().Finalizers
		obj.Status = coralogixv1alpha1.DashboardStatus{ID: ptr(remoteID)}
		return nil, nil
	}

	require.NoError(t, test.reconcile(r))
	require.Contains(t, finalizers, r.FinalizerName())
}

// A kind whose CR always has an id (a singleton, or a list that one write replaces) writes the
// remote resource in HandleUpdate. The finalizer is in the cluster before that first write too.
func TestFinalizerIsWrittenBeforeTheFirstRemoteUpdate(t *testing.T) {
	dashboard := newDashboard(true)
	dashboard.Finalizers = nil
	test := newHookTest(t, dashboard)
	r := &hookReconciler{}
	var finalizers []string
	r.update = func(*coralogixv1alpha1.Dashboard) error {
		finalizers = test.get().Finalizers
		return nil
	}

	require.NoError(t, test.reconcile(r))
	require.Contains(t, finalizers, r.FinalizerName())
}

// A normal Create ends with status.id, the finalizer, and RemoteSynced=True. The next run takes
// the Update path.
func TestCreateSavesTheIDAndTheFinalizerAndTheNextRunUpdates(t *testing.T) {
	test := newHookTest(t, newDashboard(false))
	r := &hookReconciler{create: createWithID(nil)}

	require.NoError(t, test.reconcile(r))
	got := test.get()
	require.Equal(t, ptr(remoteID), got.Status.ID)
	require.Contains(t, got.Finalizers, r.FinalizerName())
	require.Equal(t, utils.ReasonRemoteSyncedSuccessfully, syncedReason(got))
	require.Equal(t, "RemoteSynced", got.Status.PrintableStatus)

	require.NoError(t, test.reconcile(r))
	require.Equal(t, 1, r.creations)
	require.Equal(t, 1, r.updates)
}

// A CR without an id that does not match the selector gets no finalizer and no Create. A finalizer
// that a failed Create left is removed with no remote call.
func TestSelectorMismatchWithoutIDCreatesNothing(t *testing.T) {
	for _, tt := range []struct {
		name          string
		ownFinalizer  bool
		singleton     bool
		wantDeletions int
	}{
		{name: "not managed"},
		{name: "not managed singleton", singleton: true},
		{name: "failed create left the finalizer", ownFinalizer: true},
		// A singleton can have a remote resource without an id: a Create that succeeded and failed
		// to save the status leaves it.
		{name: "singleton with the finalizer", ownFinalizer: true, singleton: true, wantDeletions: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dashboard := newDashboard(false)
			if tt.ownFinalizer {
				dashboard.Finalizers = []string{(&hookReconciler{}).FinalizerName()}
			}
			test := newHookTest(t, dashboard)
			originalSelector := config.GetConfig().Selector
			t.Cleanup(func() { config.GetConfig().Selector = originalSelector })
			config.GetConfig().Selector.LabelSelector = mustSelector(t, "team=alpha")

			r := &hookReconciler{create: createWithID(nil), singleton: tt.singleton}
			require.NoError(t, test.reconcile(r))
			require.Zero(t, r.creations)
			require.Equal(t, tt.wantDeletions, r.deletions)
			got := test.get()
			require.Empty(t, got.Finalizers)
			require.Nil(t, got.Status.ID)
		})
	}
}

// The status.id write after a Create holds no resourceVersion, so a change of the CR during the
// Create cannot make it fail with a conflict.
func TestStatusIDWriteAfterCreateIgnoresAConcurrentChange(t *testing.T) {
	test := newHookTest(t, newDashboard(false))
	r := &hookReconciler{}
	r.create = func(obj *coralogixv1alpha1.Dashboard) (func(context.Context) error, error) {
		changed := test.get()
		changed.Labels = map[string]string{"changed": "true"}
		require.NoError(t, test.client.Update(context.Background(), changed))
		obj.Status = coralogixv1alpha1.DashboardStatus{ID: ptr(remoteID)}
		return nil, nil
	}

	require.NoError(t, test.reconcile(r))
	got := test.get()
	require.Equal(t, ptr(remoteID), got.Status.ID)
	require.Equal(t, "true", got.Labels["changed"], "the write of the status keeps the other change")
	require.Equal(t, utils.ReasonRemoteSyncedSuccessfully, syncedReason(got))
}

// The status write after a Create has the effect of a write of the whole status: a field that the
// Create removed is removed in the cluster too. A stale field of an earlier remote resource, such
// as one that an Update kept after a remote 404 removed the id, must not survive the new Create.
func TestStatusIDWriteAfterCreateRemovesTheFieldsThatTheCreateRemoved(t *testing.T) {
	dashboard := newDashboard(false)
	dashboard.Status.Imported = boolPtr(true)
	test := newHookTest(t, dashboard)
	r := &hookReconciler{create: createWithID(nil)} // sets the status to {id} alone

	require.NoError(t, test.reconcile(r))
	got := test.get()
	require.Equal(t, ptr(remoteID), got.Status.ID)
	require.Nil(t, got.Status.Imported, "the Create removed the field")
}
