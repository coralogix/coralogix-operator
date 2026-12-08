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
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/cache/informertest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	cxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

// The generator tests run the generated checks against a fake API through this handler
// (tools/opgen/internal/generator/testdata/hooks/validatething_check_test.go). These tests cover
// the handler with a check that only records its calls.

type selectorFunc func(labels map[string]string, namespace string) bool

func (f selectorFunc) Matches(labels map[string]string, namespace string) bool {
	return f(labels, namespace)
}

var matchEverything = selectorFunc(func(map[string]string, string) bool { return true })

// openAPIError is an SDK error of an answer that is not 2xx.
type openAPIError struct{ body string }

func (e openAPIError) Error() string      { return "status" }
func (e openAPIError) Body() []byte       { return []byte(e.body) }
func (e openAPIError) Model() interface{} { return nil }

// apiAnswer returns the check error of an API answer with status and body.
func apiAnswer(status int, body string) error {
	return Answer(&http.Response{StatusCode: status}, openAPIError{body: body})
}

// recordingCheck returns a check that returns err and counts its calls.
func recordingCheck(err error, calls *int, sawPlanCheck *bool) func(context.Context, logr.Logger, client.Object) error {
	return func(ctx context.Context, _ logr.Logger, _ client.Object) error {
		*calls++
		if sawPlanCheck != nil {
			*sawPlanCheck = PlanCheck(ctx)
		}
		return err
	}
}

func newTestHandler(t *testing.T, selector Selector, check func(context.Context, logr.Logger, client.Object) error) *Handler {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, coralogixv1alpha1.AddToScheme(scheme))
	h, err := NewHandler(scheme, selector, DefaultTimeout, logr.Discard(), []Kind{{
		Object: func() client.Object { return &coralogixv1alpha1.Scope{} },
		Check:  check,
	}})
	require.NoError(t, err)
	h.details = true
	return h
}

func scope(name string) *coralogixv1alpha1.Scope {
	return &coralogixv1alpha1.Scope{
		TypeMeta:   metav1.TypeMeta{APIVersion: coralogixv1alpha1.GroupVersion.String(), Kind: "Scope"},
		ObjectMeta: metav1.ObjectMeta{Name: "scope", Namespace: "default", Labels: map[string]string{"team": "a"}},
		Spec:       coralogixv1alpha1.ScopeSpec{Name: name, DefaultExpression: "<v1>true"},
	}
}

func request(t *testing.T, op admissionv1.Operation, kind string, obj, old client.Object) admission.Request {
	t.Helper()
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{
		Operation: op,
		Kind:      metav1.GroupVersionKind{Group: coralogixv1alpha1.GroupVersion.Group, Version: coralogixv1alpha1.GroupVersion.Version, Kind: kind},
		Namespace: "default",
		Name:      "scope",
	}}
	for raw, o := range map[*runtime.RawExtension]client.Object{&req.Object: obj, &req.OldObject: old} {
		if o == nil {
			continue
		}
		data, err := json.Marshal(o)
		require.NoError(t, err)
		raw.Raw = data
	}
	return req
}

func TestHandlerRunsTheCheckWithThePlanCheckMark(t *testing.T) {
	calls, saw := 0, false
	h := newTestHandler(t, matchEverything, recordingCheck(nil, &calls, &saw))
	resp := h.Handle(context.Background(), request(t, admissionv1.Create, "Scope", scope("a"), nil))
	require.True(t, resp.Allowed)
	require.Empty(t, resp.Warnings)
	require.Equal(t, 1, calls)
	require.False(t, saw, "the handler leaves the mark to the generated check")

	resp = h.Handle(context.Background(), request(t, admissionv1.Update, "Scope", scope("b"), scope("a")))
	require.True(t, resp.Allowed)
	require.Equal(t, 2, calls)
	require.True(t, PlanCheck(WithPlanCheck(context.Background())))
	require.False(t, PlanCheck(context.Background()))
}

func TestHandlerAnswers(t *testing.T) {
	long := strings.Repeat("y", 2000)
	for _, tc := range []struct {
		name    string
		err     error
		allowed bool
		message string
		warning string
	}{
		{"400 denies with the message", apiAnswer(http.StatusBadRequest, `{"message":"bad   name"}`), false, "the Coralogix API rejected this Scope (HTTP 400): bad name", ""},
		{"409 denies", apiAnswer(http.StatusConflict, `{"message":"taken"}`), false, "the Coralogix API rejected this Scope (HTTP 409): taken", ""},
		{"422 denies without a message", apiAnswer(http.StatusUnprocessableEntity, `<html>`), false, "the Coralogix API rejected this Scope (HTTP 422)", ""},
		{"500 warns", apiAnswer(http.StatusInternalServerError, `{"message":"internal detail"}`), true, "", "the Coralogix API could not check this Scope (HTTP 500); the operator reports any error in the status of the resource"},
		{"401 warns", apiAnswer(http.StatusUnauthorized, `{"message":"internal detail"}`), true, "", "the Coralogix API could not check this Scope (HTTP 401); the operator reports any error in the status of the resource"},
		{"404 warns", apiAnswer(http.StatusNotFound, `{"message":"Not Found"}`), true, "", "the Coralogix API could not check this Scope (HTTP 404); the operator reports any error in the status of the resource"},
		{"no answer warns", Answer(nil, context.DeadlineExceeded), true, "", "the Coralogix API could not check this Scope (no answer); the operator reports any error in the status of the resource"},
		{"a write that cannot be built is skipped", errors.New("a reference has no id: secret detail"), true, "", ""},
		{"a reference with no id yet warns", fmt.Errorf("spec.connector: %w", utils.NewReferenceNotReady("Connector", "slack", false, errors.New("ID is not populated for Connector slack"))), true, "", `the Coralogix API did not check this Scope: Connector "slack" has no id yet; the operator reports any error in the status of the resource`},
		{"a reference that does not exist yet warns", fmt.Errorf("spec.connector: %w", utils.NewReferenceNotReady("Connector", "slack", true, errors.New("connectors.coralogix.com \"slack\" not found"))), true, "", `the Coralogix API did not check this Scope: Connector "slack" does not exist yet; the operator reports any error in the status of the resource`},
		{"a wrapped answer still counts", errors.Join(errors.New("context"), apiAnswer(http.StatusBadRequest, `{"message":"x"}`)), false, "the Coralogix API rejected this Scope (HTTP 400): x", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			h := newTestHandler(t, matchEverything, recordingCheck(tc.err, &calls, nil))
			resp := h.Handle(context.Background(), request(t, admissionv1.Create, "Scope", scope("a"), nil))
			require.Equal(t, tc.allowed, resp.Allowed)
			require.Equal(t, 1, calls)
			if tc.allowed {
				if tc.warning == "" {
					require.Empty(t, resp.Warnings)
				} else {
					require.Equal(t, []string{tc.warning}, resp.Warnings)
				}
				return
			}
			require.Equal(t, tc.message, resp.Result.Message)
			require.Equal(t, int32(http.StatusForbidden), resp.Result.Code)
		})
	}
	t.Run("without -api-error-details a denial has no message", func(t *testing.T) {
		calls := 0
		h := newTestHandler(t, matchEverything, recordingCheck(apiAnswer(http.StatusBadRequest, `{"message":"secret value"}`), &calls, nil))
		h.details = false
		resp := h.Handle(context.Background(), request(t, admissionv1.Create, "Scope", scope("a"), nil))
		require.False(t, resp.Allowed)
		require.Equal(t, "the Coralogix API rejected this Scope (HTTP 400)", resp.Result.Message)
	})
	t.Run("a panic allows with a warning", func(t *testing.T) {
		h := newTestHandler(t, matchEverything, func(context.Context, logr.Logger, client.Object) error {
			panic("a bug in a conversion")
		})
		resp := h.Handle(context.Background(), request(t, admissionv1.Create, "Scope", scope("a"), nil))
		require.True(t, resp.Allowed)
		require.Equal(t, []string{"the operator could not check this Scope; the operator reports any error in the status of the resource"}, resp.Warnings)
	})
	t.Run("a timeout before the write warns", func(t *testing.T) {
		calls := 0
		h := newTestHandler(t, matchEverything, recordingCheck(fmt.Errorf("lookup: %w", context.DeadlineExceeded), &calls, nil))
		resp := h.Handle(context.Background(), request(t, admissionv1.Create, "Scope", scope("a"), nil))
		require.True(t, resp.Allowed)
		require.Equal(t, []string{"the Coralogix API could not check this Scope (no answer); the operator reports any error in the status of the resource"}, resp.Warnings)
	})
	t.Run("a long message is cut", func(t *testing.T) {
		calls := 0
		h := newTestHandler(t, matchEverything, recordingCheck(apiAnswer(http.StatusBadRequest, `{"message":"`+long+`"}`), &calls, nil))
		resp := h.Handle(context.Background(), request(t, admissionv1.Create, "Scope", scope("a"), nil))
		require.False(t, resp.Allowed)
		require.Less(t, len(resp.Result.Message), 600)
		require.True(t, strings.HasSuffix(resp.Result.Message, "..."))
	})
}

// The fixed text of an answer never holds the body of the API.
func TestAnswerErrorHidesTheBody(t *testing.T) {
	err := apiAnswer(http.StatusBadRequest, `{"message":"secret detail"}`)
	require.NotContains(t, err.Error(), "secret")
	require.Equal(t, http.StatusBadRequest, cxsdk.Code(err))
	require.NoError(t, Answer(&http.Response{StatusCode: http.StatusOK}, nil))
}

// A 2xx answer whose body the SDK cannot decode is an accepted write: the check never reads it.
func TestAnswerAcceptsAnUnreadable2xx(t *testing.T) {
	require.NoError(t, Answer(&http.Response{StatusCode: http.StatusOK}, errors.New("no value given for required property id")))
	require.Error(t, Answer(&http.Response{StatusCode: http.StatusBadRequest}, errors.New("bad request")))
}

func TestHandlerSkips(t *testing.T) {
	deleting := scope("b")
	deleting.DeletionTimestamp = ptr.To(metav1.Now())
	deleting.Finalizers = []string{"scope.coralogix.com/finalizer"}
	labelsOnly := scope("a")
	labelsOnly.Labels = map[string]string{"team": "b"}
	statusOnly := scope("a")
	statusOnly.Status.ID = ptr.To("abc")
	outside := selectorFunc(func(labels map[string]string, _ string) bool { return labels["team"] == "z" })
	for _, tc := range []struct {
		name     string
		selector Selector
		req      admission.Request
	}{
		{"a delete", matchEverything, request(t, admissionv1.Delete, "Scope", nil, scope("a"))},
		{"a connect", matchEverything, request(t, admissionv1.Connect, "Scope", scope("a"), nil)},
		{"another kind", matchEverything, request(t, admissionv1.Create, "Alert", scope("a"), nil)},
		{"an object that cannot be decoded", matchEverything, admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{
			Operation: admissionv1.Create,
			Kind:      metav1.GroupVersionKind{Group: coralogixv1alpha1.GroupVersion.Group, Version: coralogixv1alpha1.GroupVersion.Version, Kind: "Scope"},
			Object:    runtime.RawExtension{Raw: []byte("{")},
		}}},
		{"outside the selectors", outside, request(t, admissionv1.Create, "Scope", scope("a"), nil)},
		{"a resource that is being deleted", matchEverything, request(t, admissionv1.Update, "Scope", deleting, scope("a"))},
		{"an update of the labels only", matchEverything, request(t, admissionv1.Update, "Scope", labelsOnly, scope("a"))},
		{"an update of the status only", matchEverything, request(t, admissionv1.Update, "Scope", statusOnly, scope("a"))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			h := newTestHandler(t, tc.selector, recordingCheck(apiAnswer(http.StatusBadRequest, `{}`), &calls, nil))
			resp := h.Handle(context.Background(), tc.req)
			require.True(t, resp.Allowed)
			require.Empty(t, resp.Warnings)
			require.Zero(t, calls)
		})
	}
}

func TestSameSpec(t *testing.T) {
	require.True(t, sameSpec([]byte(`{"spec":{"a":1,"b":[1,2]},"status":{"id":"x"}}`), []byte(`{"spec":{"b":[1,2],"a":1}}`)))
	require.False(t, sameSpec([]byte(`{"spec":{"a":1}}`), []byte(`{"spec":{"a":2}}`)))
	require.False(t, sameSpec([]byte(`{`), []byte(`{"spec":{}}`)), "an object that cannot be read counts as changed")
}

// The rotator lists and watches only the Secret and the configuration of the webhook, so the roles
// of the chart can name them.
func TestScopedConfigSelectsTheWebhookObjects(t *testing.T) {
	var got []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	cfg := scopedConfig(&rest.Config{Host: server.URL + "/proxy"}, "ops", "hook-cert", "hook")
	transport, err := rest.TransportFor(cfg)
	require.NoError(t, err)
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/proxy/api/v1/namespaces/ops/secrets?watch=true"},
		{http.MethodGet, "/proxy/apis/admissionregistration.k8s.io/v1/validatingwebhookconfigurations"},
		{http.MethodGet, "/proxy/api/v1/namespaces/other/secrets"},
		{http.MethodPut, "/proxy/api/v1/namespaces/ops/secrets/hook-cert"},
	} {
		req, err := http.NewRequest(tc.method, server.URL+tc.path, nil)
		require.NoError(t, err)
		resp, err := transport.RoundTrip(req)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
	}
	require.Equal(t, []string{
		"GET /proxy/api/v1/namespaces/ops/secrets?fieldSelector=metadata.name%3Dhook-cert&watch=true",
		"GET /proxy/apis/admissionregistration.k8s.io/v1/validatingwebhookconfigurations?fieldSelector=metadata.name%3Dhook",
		"GET /proxy/api/v1/namespaces/other/secrets?",
		"PUT /proxy/api/v1/namespaces/ops/secrets/hook-cert?",
	}, got)
}

// The server starts only after the certificate is ready, and a stop before that is no error.
func TestServerAfterCertsWaitsForTheCertificate(t *testing.T) {
	ready := make(chan struct{})
	s := &serverAfterCerts{ready: ready}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	require.NoError(t, s.Start(ctx))
	require.False(t, s.NeedLeaderElection())
}

// addRecorder is a manager that records the runnables added to it.
type addRecorder struct {
	manager.Manager
	added []manager.Runnable
}

func (m *addRecorder) Add(r manager.Runnable) error {
	m.added = append(m.added, r)
	return nil
}

// failingRunnable stops at once with an error, as the caBundle controller does when its informers
// do not sync.
type failingRunnable struct{ leader bool }

func (failingRunnable) Start(context.Context) error {
	return errors.New("timed out waiting for cache to be synced")
}
func (f failingRunnable) NeedLeaderElection() bool { return f.leader }

// An error of any runnable of the certificate setup does not stop the manager, and each keeps its
// leader election. The cache of the rotator is added as it is.
func TestScopedManagerKeepsTheManagerRunning(t *testing.T) {
	recorder := &addRecorder{}
	failed := &atomic.Bool{}
	scoped := scopedManager{Manager: recorder, log: logr.Discard(), failed: failed}
	require.NoError(t, scoped.Add(failingRunnable{leader: false}))
	require.NoError(t, scoped.Add(manager.RunnableFunc(func(context.Context) error { return errors.New("failed") })))
	var c cache.Cache = &informertest.FakeInformers{}
	require.NoError(t, scoped.Add(c))
	require.Len(t, recorder.added, 3)
	require.Same(t, c, recorder.added[2])

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- recorder.added[0].Start(ctx) }()
	select {
	case <-done:
		t.Fatal("a failed runnable returned before the manager stopped")
	case <-time.After(50 * time.Millisecond):
	}
	require.True(t, failed.Load(), "a failure is not reported to the readiness check")
	cancel()
	require.NoError(t, <-done)
	require.False(t, recorder.added[0].(manager.LeaderElectionRunnable).NeedLeaderElection())
	require.True(t, recorder.added[1].(manager.LeaderElectionRunnable).NeedLeaderElection())
}
