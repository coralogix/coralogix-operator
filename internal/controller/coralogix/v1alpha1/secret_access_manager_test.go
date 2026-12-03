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

package v1alpha1

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrlconfig "sigs.k8s.io/controller-runtime/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	"github.com/coralogix/coralogix-operator/v2/internal/config"
)

// The operator runs as a user that RBAC gives no Secret access, or access to some namespaces. Its
// controllers that watch Secrets (Connector, OutboundWebhook) must start with that access, and fail
// to sync their cache with more than it has: that is what the secret access mode is for.
func TestControllersStartWithTheSecretAccessOfTheirRBAC(t *testing.T) {
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "..", "config", "crd", "bases")},
		ErrorIfCRDPathMissing: true,
	}
	adminConfig, err := env.Start()
	require.NoError(t, err, "start envtest: run `make unit-tests`, or set KUBEBUILDER_ASSETS")
	t.Cleanup(func() { _ = env.Stop() })

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, coralogixv1alpha1.AddToScheme(scheme))
	admin, err := client.New(adminConfig, client.Options{Scheme: scheme})
	require.NoError(t, err)
	ctx := context.Background()

	// The operator user may use the custom resources, and nothing else. A Role gives it Secrets.
	const group = "secret-access-operator"
	require.NoError(t, admin.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "ops"}}))
	require.NoError(t, admin.Create(ctx, &rbacv1.ClusterRole{
		ObjectMeta: metav1.ObjectMeta{Name: group},
		Rules: []rbacv1.PolicyRule{{
			APIGroups: []string{"coralogix.com"}, Resources: []string{"*"}, Verbs: []string{"*"},
		}},
	}))
	require.NoError(t, admin.Create(ctx, &rbacv1.ClusterRoleBinding{
		ObjectMeta: metav1.ObjectMeta{Name: group},
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: group},
		Subjects:   []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.GroupKind, Name: group}},
	}))
	require.NoError(t, admin.Create(ctx, &rbacv1.Role{
		ObjectMeta: metav1.ObjectMeta{Name: "secrets", Namespace: "ops"},
		Rules: []rbacv1.PolicyRule{{
			APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"get", "list", "watch"},
		}},
	}))
	user, err := env.AddUser(envtest.User{Name: "secret-access-operator", Groups: []string{group}}, nil)
	require.NoError(t, err)

	// A Role binding is its own object, made per scenario below.
	bindRole := func(t *testing.T) {
		binding := &rbacv1.RoleBinding{
			ObjectMeta: metav1.ObjectMeta{Name: "secrets", Namespace: "ops"},
			RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: "secrets"},
			Subjects:   []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.GroupKind, Name: group}},
		}
		require.NoError(t, admin.Create(ctx, binding))
		t.Cleanup(func() { _ = admin.Delete(ctx, binding) })
	}

	tests := []struct {
		name string
		// access is the mode of the operator.
		access config.SecretAccess
		// bindRole grants the Role of the namespace ops to the operator.
		bindRole bool
		// wantFailure: the controllers cannot sync their cache.
		wantFailure bool
	}{
		{name: "all needs a cluster wide Secret list that RBAC denies", access: config.SecretAccess{Mode: config.SecretAccessAll}, wantFailure: true},
		{name: "none needs no Secret rule", access: config.SecretAccess{Mode: config.SecretAccessNone}},
		{name: "namespaces is served by a Role in each namespace", access: config.SecretAccess{Mode: config.SecretAccessNamespaces, Namespaces: []string{"ops"}}, bindRole: true},
		{name: "namespaces without its Role fails like all", access: config.SecretAccess{Mode: config.SecretAccessNamespaces, Namespaces: []string{"ops"}}, wantFailure: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			previousAccess := config.GetConfig().SecretAccess
			previousClient := config.GetClient()
			t.Cleanup(func() {
				config.GetConfig().SecretAccess = previousAccess
				config.InitClient(previousClient)
			})
			config.GetConfig().SecretAccess = test.access
			if test.bindRole {
				bindRole(t)
			}

			mgr, err := ctrl.NewManager(user.Config(), ctrl.Options{
				Scheme:  scheme,
				Metrics: metricsserver.Options{BindAddress: "0"},
				Cache:   cache.Options{ByObject: test.access.CacheByObject()},
				Client:  client.Options{Cache: &client.CacheOptions{DisableFor: config.UncachedObjects()}},
				Controller: ctrlconfig.Controller{
					SkipNameValidation: ptr.To(true),
					CacheSyncTimeout:   4 * time.Second,
				},
			})
			require.NoError(t, err)
			config.InitClient(mgr.GetClient())
			require.NoError(t, (&ConnectorReconciler{}).SetupWithManager(mgr))
			require.NoError(t, (&OutboundWebhookReconciler{}).SetupWithManager(mgr))

			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel)
			done := make(chan error, 1)
			go func() { done <- mgr.Start(ctx) }()

			select {
			case err := <-done:
				if !test.wantFailure {
					t.Fatalf("the manager stopped: %v", err)
				}
				require.Error(t, err)
			case <-time.After(7 * time.Second):
				if test.wantFailure {
					t.Fatal("the manager runs, but its RBAC denies the Secret watch")
				}
				cancel()
				<-done
			}
		})
	}
}
