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
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/go-logr/logr"
	"github.com/open-policy-agent/cert-controller/pkg/rotator"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// CertDir is where the chart mounts the Secret of the serving certificate.
const CertDir = "/tmp/k8s-webhook-server/serving-certs"

// Port is the port of the webhook server. The Service of the chart targets it.
const Port = 9443

// Options are the names of the webhook in the cluster. The chart creates each object.
type Options struct {
	// Namespace is the namespace of the operator, which holds the Service and the Secret.
	Namespace string
	// Name names the Service and the ValidatingWebhookConfiguration. The Secret is SecretName.
	Name string
	// CertDir is where the Secret is mounted.
	CertDir string
	// Port is the port of the server.
	Port int
	// TLSOpts change the TLS configuration of the server, such as turning off HTTP/2.
	TLSOpts []func(*tls.Config)
	// APIErrorDetails adds the message field of an API error to a denial (-api-error-details).
	APIErrorDetails bool
}

// SecretName is the name of the Secret that holds the CA and the serving certificate.
func (o Options) SecretName() string {
	return o.Name + "-cert"
}

// Setup adds the webhook to the manager. The rotator of cert-controller makes a CA and a serving
// certificate, keeps them in the Secret, and writes the CA into the caBundle of the
// ValidatingWebhookConfiguration. The webhook server starts when the certificate is mounted and the
// CA is written. Every replica serves the webhook, so none of them needs to be the leader.
func Setup(mgr manager.Manager, options Options, selector Selector, log logr.Logger, kinds []Kind) error {
	handler, err := NewHandler(mgr.GetScheme(), selector, DefaultTimeout, log, kinds)
	if err != nil {
		return err
	}
	handler.details = options.APIErrorDetails
	ready := make(chan struct{})
	failed := &atomic.Bool{}
	scoped := scopedManager{Manager: mgr, config: scopedConfig(mgr.GetConfig(), options.Namespace, options.SecretName(), options.Name), log: log, failed: failed}
	if err := rotator.AddRotator(scoped, &rotator.CertRotator{
		SecretKey:      types.NamespacedName{Namespace: options.Namespace, Name: options.SecretName()},
		CertDir:        options.CertDir,
		CAName:         "coralogix-operator-webhook-ca",
		CAOrganization: "coralogix-operator",
		DNSName:        fmt.Sprintf("%s.%s.svc", options.Name, options.Namespace),
		IsReady:        ready,
		Webhooks:       []rotator.WebhookInfo{{Name: options.Name, Type: rotator.Validating}},
		// The rotator of each replica keeps the Secret valid. A conflict between two of them is retried.
		RequireLeaderElection: false,
		EnableReadinessCheck:  true,
		ControllerName:        "validation-webhook-cert-rotator",
	}); err != nil {
		return fmt.Errorf("unable to set up the certificate of the validation webhook: %w", err)
	}
	server := webhook.NewServer(webhook.Options{Port: options.Port, CertDir: options.CertDir, TLSOpts: options.TLSOpts})
	server.Register(Path, &webhook.Admission{Handler: handler})
	// The pod is ready when the webhook serves, so a rollout sends no write to a pod that would refuse
	// the connection. After a failure of the webhook the pod is ready again: the webhook is optional,
	// so it must not block a rollout. The API server then allows every write (failurePolicy: Ignore).
	started := server.StartedChecker()
	if err := mgr.AddReadyzCheck("validation-webhook", func(req *http.Request) error {
		if failed.Load() {
			return nil
		}
		return started(req)
	}); err != nil {
		return fmt.Errorf("unable to add the readiness check of the validation webhook: %w", err)
	}
	return scoped.Add(&serverAfterCerts{server: server, ready: ready})
}

// serverAfterCerts starts the webhook server once the certificate exists. The server reads the
// certificate when it starts, so an earlier start fails.
type serverAfterCerts struct {
	server webhook.Server
	ready  <-chan struct{}
}

func (s *serverAfterCerts) Start(ctx context.Context) error {
	select {
	case <-s.ready:
		return s.server.Start(ctx)
	case <-ctx.Done():
		return nil
	}
}

// NeedLeaderElection is false: every replica serves the webhook.
func (s *serverAfterCerts) NeedLeaderElection() bool {
	return false
}

// scopedManager gives the rotator a client configuration that reads only the objects of the webhook.
type scopedManager struct {
	manager.Manager
	config *rest.Config
	log    logr.Logger
	failed *atomic.Bool // set when a runnable of the webhook stops with an error
}

func (m scopedManager) GetConfig() *rest.Config {
	return m.config
}

// Add keeps an error of a runnable of the webhook from stopping the manager. The rotator adds three
// runnables here: itself, its cache, and the controller that writes the caBundle. Setup adds the
// webhook server. The rotator stops with an error when it cannot write the Secret or the caBundle,
// or when the kubelet never mounts the certificate. The controller stops with an error when its
// informers do not sync, such as when the roles of the chart are missing. The server stops with an
// error when it cannot bind its port or read the certificate. The webhook is optional, so the other
// controllers keep running, and the webhook stays off until the operator restarts. The cache is
// added as it is: a cache retries a failed list, and stops with an error only when it is started
// twice.
func (m scopedManager) Add(r manager.Runnable) error {
	if _, isCache := r.(cache.Cache); isCache {
		return m.Manager.Add(r)
	}
	return m.Manager.Add(&optionalRunnable{runnable: r, log: m.log, failed: m.failed})
}

// optionalRunnable runs a runnable of the webhook and logs its error instead of returning it.
type optionalRunnable struct {
	runnable manager.Runnable
	log      logr.Logger
	failed   *atomic.Bool
}

func (r *optionalRunnable) Start(ctx context.Context) error {
	if err := r.runnable.Start(ctx); err != nil && ctx.Err() == nil {
		r.log.Error(err, "The validation webhook stopped. The webhook is off until the operator restarts")
		r.failed.Store(true)
		<-ctx.Done()
	}
	return nil
}

// NeedLeaderElection returns the value of the wrapped runnable, and true, the default of the
// manager, when it does not say.
func (r *optionalRunnable) NeedLeaderElection() bool {
	if election, ok := r.runnable.(manager.LeaderElectionRunnable); ok {
		return election.NeedLeaderElection()
	}
	return true
}

// scopedConfig returns a copy of cfg whose list and watch requests of the Secrets of namespace, and
// of the ValidatingWebhookConfigurations, select one object by name. The rotator reads both through
// an informer, which would otherwise list every Secret of the namespace with its data and every
// webhook configuration of the cluster. RBAC allows a list or a watch with resourceNames only when
// the request selects that name, so the roles of the chart can name the two objects.
func scopedConfig(cfg *rest.Config, namespace, secret, configuration string) *rest.Config {
	scoped := rest.CopyConfig(cfg)
	scoped.Wrap(func(next http.RoundTripper) http.RoundTripper {
		return &nameScope{next: next, names: map[string]string{
			"/api/v1/namespaces/" + namespace + "/secrets":                          secret,
			"/apis/admissionregistration.k8s.io/v1/validatingwebhookconfigurations": configuration,
		}}
	})
	return scoped
}

// nameScope adds a metadata.name field selector to a GET of a listed collection path.
type nameScope struct {
	next  http.RoundTripper
	names map[string]string // the collection path, and the one name to select
}

func (s *nameScope) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != http.MethodGet {
		return s.next.RoundTrip(req)
	}
	for path, name := range s.names {
		// A suffix: the host of the configuration can have a path, such as a proxy.
		if strings.HasSuffix(req.URL.Path, path) {
			req = req.Clone(req.Context())
			query := req.URL.Query()
			query.Set("fieldSelector", "metadata.name="+name)
			req.URL.RawQuery = query.Encode()
			break
		}
	}
	return s.next.RoundTrip(req)
}
