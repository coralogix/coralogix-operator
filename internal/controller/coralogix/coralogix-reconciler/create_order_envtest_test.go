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
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	"github.com/coralogix/coralogix-operator/v2/internal/config"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

// startAPIServer starts an API server with the Dashboard CRD and makes its client the client of
// the operator for the test. It returns the client and the Dashboard of the test, already created.
func startAPIServer(t *testing.T) (client.Client, *coralogixv1alpha1.Dashboard) {
	t.Helper()
	env := &envtest.Environment{
		CRDInstallOptions: envtest.CRDInstallOptions{
			Paths:              []string{filepath.Join("..", "..", "..", "..", "config", "crd", "bases", "coralogix.com_dashboards.yaml")},
			ErrorIfPathMissing: true,
		},
	}
	restConfig, err := env.Start()
	require.NoError(t, err, "start envtest")
	t.Cleanup(func() { _ = env.Stop() })

	scheme := runtime.NewScheme()
	require.NoError(t, coralogixv1alpha1.AddToScheme(scheme))
	c, err := client.New(restConfig, client.Options{Scheme: scheme})
	require.NoError(t, err)

	originalClient, originalScheme := config.GetClient(), config.GetScheme()
	t.Cleanup(func() {
		config.InitClient(originalClient)
		config.InitScheme(originalScheme)
	})
	config.InitClient(c)
	config.InitScheme(scheme)

	dashboard := newDashboard(false)
	require.NoError(t, c.Create(context.Background(), dashboard))
	return c, dashboard
}

// The fake client of the other tests copies the rules of the API server. This test runs the same
// race against a real API server: a delete during the Create sets deletionTimestamp and changes the
// resourceVersion, and the status.id write must still succeed.
func TestDeleteDuringCreateOnAnAPIServer(t *testing.T) {
	c, dashboard := startAPIServer(t)
	ctx := context.Background()
	key := types.NamespacedName{Name: dashboard.Name, Namespace: dashboard.Namespace}
	get := func() *coralogixv1alpha1.Dashboard {
		got := &coralogixv1alpha1.Dashboard{}
		require.NoError(t, c.Get(ctx, key, got))
		return got
	}

	r := &hookReconciler{}
	r.create = func(obj *coralogixv1alpha1.Dashboard) (func(context.Context) error, error) {
		require.NoError(t, c.Delete(ctx, get())) // the delete arrives while the API creates the resource
		obj.Status = coralogixv1alpha1.DashboardStatus{ID: ptr(remoteID)}
		return nil, nil
	}
	var deletedID *string
	r.deletion = func(obj *coralogixv1alpha1.Dashboard) error {
		deletedID = obj.Status.ID
		return nil
	}
	reconcile := func() {
		_, err := ReconcileResource(ctx, ctrl.Request{NamespacedName: key}, &coralogixv1alpha1.Dashboard{}, r)
		require.NoError(t, err)
	}

	reconcile()
	got := get()
	require.False(t, got.DeletionTimestamp.IsZero(), "the CR is being deleted")
	require.Equal(t, ptr(remoteID), got.Status.ID, "status.id must survive the delete")
	require.Contains(t, got.Finalizers, r.FinalizerName())

	reconcile()
	require.Equal(t, 1, r.deletions, "the next run deletes the remote resource")
	require.Equal(t, ptr(remoteID), deletedID)
	require.True(t, apierrors.IsNotFound(c.Get(ctx, key, &coralogixv1alpha1.Dashboard{})), "the CR is gone")
}

// A spec change during the Create makes a new generation. The status write after the Create
// returns it, but the Create sent the older spec. RemoteSynced must not acknowledge the new
// generation until an Update has sent it.
func TestSpecChangeDuringCreateIsNotAcknowledgedOnAnAPIServer(t *testing.T) {
	c, dashboard := startAPIServer(t)
	ctx := context.Background()
	key := types.NamespacedName{Name: dashboard.Name, Namespace: dashboard.Namespace}
	get := func() *coralogixv1alpha1.Dashboard {
		got := &coralogixv1alpha1.Dashboard{}
		require.NoError(t, c.Get(ctx, key, got))
		return got
	}

	r := &hookReconciler{}
	var createdGeneration int64
	r.create = func(obj *coralogixv1alpha1.Dashboard) (func(context.Context) error, error) {
		createdGeneration = obj.Generation
		changed := get() // the user changes the spec while the API creates the resource
		changed.Spec.AccessPolicy = ptr(`{"changed": "during create"}`)
		require.NoError(t, c.Update(ctx, changed))
		obj.Status = coralogixv1alpha1.DashboardStatus{ID: ptr(remoteID)}
		return nil, nil
	}
	var updatedGeneration int64
	r.update = func(obj *coralogixv1alpha1.Dashboard) error {
		updatedGeneration = obj.Generation
		return nil
	}
	reconcile := func() {
		_, err := ReconcileResource(ctx, ctrl.Request{NamespacedName: key}, &coralogixv1alpha1.Dashboard{}, r)
		require.NoError(t, err)
	}

	reconcile()
	got := get()
	require.Greater(t, got.Generation, createdGeneration, "the spec change made a new generation")
	require.Equal(t, ptr(remoteID), got.Status.ID, "status.id is saved")
	synced := meta.FindStatusCondition(got.Status.Conditions, utils.ConditionTypeRemoteSynced)
	require.False(t, synced != nil && synced.Status == metav1.ConditionTrue && synced.ObservedGeneration == got.Generation,
		"RemoteSynced must not acknowledge a generation that the Create did not send")

	reconcile()
	require.Equal(t, 1, r.creations)
	require.Equal(t, got.Generation, updatedGeneration, "the next run sends the new spec with an Update")
	got = get()
	synced = meta.FindStatusCondition(got.Status.Conditions, utils.ConditionTypeRemoteSynced)
	require.NotNil(t, synced)
	require.Equal(t, metav1.ConditionTrue, synced.Status)
	require.Equal(t, got.Generation, synced.ObservedGeneration)
}
