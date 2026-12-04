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
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	"github.com/coralogix/coralogix-operator/v2/internal/config"
)

// The fake client of the other tests copies the rules of the API server. This test runs the same
// race against a real API server: a delete during the Create sets deletionTimestamp and changes the
// resourceVersion, and the status.id write must still succeed.
func TestDeleteDuringCreateOnAnAPIServer(t *testing.T) {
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

	ctx := context.Background()
	dashboard := newDashboard(false)
	require.NoError(t, c.Create(ctx, dashboard))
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
