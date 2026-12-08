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

package validateonly

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"
	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
)

// The operator user has only the rules of the chart (templates/validation_webhook.yaml): list,
// watch, and update of its Secret and of its ValidatingWebhookConfiguration, each by name. With
// them the rotator fills the Secret and writes the CA into the configuration, and the server then
// serves TLS with a certificate for the Service name.
func TestSetupWorksWithTheRolesOfTheChart(t *testing.T) {
	env := &envtest.Environment{}
	adminConfig, err := env.Start()
	require.NoError(t, err, "start envtest: run `make unit-tests`, or set KUBEBUILDER_ASSETS")
	t.Cleanup(func() { _ = env.Stop() })
	ctrl.SetLogger(zap.New(zap.WriteTo(os.Stderr)))

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	admin, err := client.New(adminConfig, client.Options{Scheme: scheme})
	require.NoError(t, err)
	ctx := context.Background()

	const namespace, name, user = "ops", "hook", "webhook-operator"
	options := Options{Namespace: namespace, Name: name, CertDir: t.TempDir(), Port: freePort(t)}
	require.NoError(t, admin.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: namespace}}))
	// The objects that the chart creates.
	require.NoError(t, admin.Create(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: options.SecretName(), Namespace: namespace}}))
	// Another Secret, which the operator must not read.
	require.NoError(t, admin.Create(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "other", Namespace: namespace}, StringData: map[string]string{"k": "v"}}))
	require.NoError(t, admin.Create(ctx, &admissionregistrationv1.ValidatingWebhookConfiguration{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Webhooks: []admissionregistrationv1.ValidatingWebhook{{
			Name:                    "validate-only.coralogix.com",
			AdmissionReviewVersions: []string{"v1"},
			SideEffects:             ptr.To(admissionregistrationv1.SideEffectClassNone),
			FailurePolicy:           ptr.To(admissionregistrationv1.Ignore),
			ClientConfig: admissionregistrationv1.WebhookClientConfig{
				Service: &admissionregistrationv1.ServiceReference{Namespace: namespace, Name: name, Path: ptr.To(Path)},
			},
		}},
	}))
	verbs := []string{"list", "update", "watch"}
	require.NoError(t, admin.Create(ctx, &rbacv1.Role{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Rules:      []rbacv1.PolicyRule{{APIGroups: []string{""}, Resources: []string{"secrets"}, ResourceNames: []string{options.SecretName()}, Verbs: verbs}},
	}))
	require.NoError(t, admin.Create(ctx, &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: name},
		Subjects:   []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: user}},
	}))
	require.NoError(t, admin.Create(ctx, &rbacv1.ClusterRole{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Rules:      []rbacv1.PolicyRule{{APIGroups: []string{"admissionregistration.k8s.io"}, Resources: []string{"validatingwebhookconfigurations"}, ResourceNames: []string{name}, Verbs: verbs}},
	}))
	require.NoError(t, admin.Create(ctx, &rbacv1.ClusterRoleBinding{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: name},
		Subjects:   []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: user}},
	}))
	operator, err := env.AddUser(envtest.User{Name: user}, nil)
	require.NoError(t, err)

	mgr, err := ctrl.NewManager(operator.Config(), ctrl.Options{Scheme: scheme, Metrics: metricsserver.Options{BindAddress: "0"}})
	require.NoError(t, err)
	require.NoError(t, Setup(mgr, options, matchEverything, logr.Discard(), nil))
	runCtx, cancel := context.WithCancel(ctx)
	t.Cleanup(cancel)
	done := make(chan error, 1)
	go func() { done <- mgr.Start(runCtx) }()

	// The kubelet mounts the Secret into CertDir once it has the certificate.
	secret := &corev1.Secret{}
	require.Eventually(t, func() bool {
		if admin.Get(ctx, client.ObjectKey{Namespace: namespace, Name: options.SecretName()}, secret) != nil {
			return false
		}
		return len(secret.Data["tls.crt"]) > 0 && len(secret.Data["ca.crt"]) > 0
	}, 30*time.Second, 100*time.Millisecond, "the rotator did not fill the Secret")
	for _, key := range []string{"tls.crt", "tls.key"} {
		require.NoError(t, os.WriteFile(filepath.Join(options.CertDir, key), secret.Data[key], 0o600))
	}

	require.Eventually(t, func() bool {
		configuration := &admissionregistrationv1.ValidatingWebhookConfiguration{}
		if admin.Get(ctx, client.ObjectKey{Name: name}, configuration) != nil {
			return false
		}
		return string(configuration.Webhooks[0].ClientConfig.CABundle) == string(secret.Data["ca.crt"])
	}, 30*time.Second, 100*time.Millisecond, "the rotator did not write the CA into the configuration")

	// The server serves a certificate for the Service name, signed by the CA in the configuration.
	roots := x509.NewCertPool()
	require.True(t, roots.AppendCertsFromPEM(secret.Data["ca.crt"]))
	require.Eventually(t, func() bool {
		conn, err := tls.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(options.Port)), &tls.Config{RootCAs: roots, ServerName: name + "." + namespace + ".svc"})
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}, 60*time.Second, 200*time.Millisecond, "the webhook server did not serve the certificate")

	cancel()
	require.NoError(t, <-done)
}

// freePort returns a TCP port that nothing listens on.
func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	require.NoError(t, listener.Close())
	return port
}
