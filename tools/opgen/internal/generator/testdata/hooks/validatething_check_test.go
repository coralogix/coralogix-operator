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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	validatethingsservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/validate_things_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	"github.com/coralogix/coralogix-operator/v2/internal/validateonly"
)

// The generator tests copy this file into the controller package of a copy of the operator and run
// it there. It checks the generated validate-only check of ValidateThing against a fake API, through
// the admission handler of the webhook.

// sentRequest is one request that the fake API received.
type sentRequest struct {
	method string
	path   string
	query  map[string][]string
	body   map[string]any
}

// fakeAPI answers every request with status and body, and records it.
type fakeAPI struct {
	mu     sync.Mutex
	sent   []sentRequest
	status int
	body   string
	delay  time.Duration
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	data, _ := io.ReadAll(r.Body)
	sent := sentRequest{method: r.Method, path: r.URL.Path, query: r.URL.Query()}
	_ = json.Unmarshal(data, &sent.body)
	f.mu.Lock()
	f.sent = append(f.sent, sent)
	f.mu.Unlock()
	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-r.Context().Done():
			return
		}
	}
	w.WriteHeader(f.status)
	_, _ = w.Write([]byte(f.body))
}

func (f *fakeAPI) requests() []sentRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sentRequest(nil), f.sent...)
}

// matchAll is a selector that matches every resource, or none.
type matchAll bool

func (m matchAll) Matches(map[string]string, string) bool { return bool(m) }

func newValidateThingHandler(t *testing.T, api *fakeAPI, selector validateonly.Selector, timeout time.Duration) *validateonly.Handler {
	t.Helper()
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	scheme := runtime.NewScheme()
	require.NoError(t, coralogixv1alpha1.AddToScheme(scheme))
	r := &ValidateThingReconciler{Client: validatethingsservice.NewValidateThingsServiceAPIServiceAt(server.URL)}
	h, err := validateonly.NewHandler(scheme, selector, timeout, logr.Discard(), []validateonly.Kind{{
		Object: func() client.Object { return &coralogixv1alpha1.ValidateThing{} },
		Check:  r.CheckWrite,
	}})
	require.NoError(t, err)
	return h
}

func validateThing(name string, id *string) *coralogixv1alpha1.ValidateThing {
	return &coralogixv1alpha1.ValidateThing{
		TypeMeta:   metav1.TypeMeta{APIVersion: coralogixv1alpha1.GroupVersion.String(), Kind: "ValidateThing"},
		ObjectMeta: metav1.ObjectMeta{Name: "thing", Namespace: "default"},
		Spec:       coralogixv1alpha1.ValidateThingSpec{Name: name},
		Status:     coralogixv1alpha1.ValidateThingStatus{ID: id},
	}
}

func admissionRequest(t *testing.T, op admissionv1.Operation, obj, old *coralogixv1alpha1.ValidateThing) admission.Request {
	t.Helper()
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{
		Operation: op,
		Kind:      metav1.GroupVersionKind{Group: coralogixv1alpha1.GroupVersion.Group, Version: coralogixv1alpha1.GroupVersion.Version, Kind: "ValidateThing"},
		Namespace: "default",
		Name:      "thing",
	}}
	if obj != nil {
		data, err := json.Marshal(obj)
		require.NoError(t, err)
		req.Object = runtime.RawExtension{Raw: data}
	}
	if old != nil {
		data, err := json.Marshal(old)
		require.NoError(t, err)
		req.OldObject = runtime.RawExtension{Raw: data}
	}
	return req
}

// A CR without status.id is checked with Create, and a CR with one with Update. Both send
// validate_only=true, and the hooks run with validateonly.PlanCheck true.
func TestValidateThingCheckSendsTheWriteOfTheReconcile(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, body: `{"id":"abc","name":"a"}`}
	h := newValidateThingHandler(t, api, matchAll(true), validateonly.DefaultTimeout)

	resp := h.Handle(context.Background(), admissionRequest(t, admissionv1.Create, validateThing("a", nil), nil))
	require.True(t, resp.Allowed)
	require.Empty(t, resp.Warnings)
	resp = h.Handle(context.Background(), admissionRequest(t, admissionv1.Update, validateThing("b", ptr.To("abc")), validateThing("a", ptr.To("abc"))))
	require.True(t, resp.Allowed)

	sent := api.requests()
	require.Len(t, sent, 2)
	require.Equal(t, http.MethodPost, sent[0].method)
	require.Equal(t, "/validate-things", sent[0].path)
	require.Equal(t, []string{"true"}, sent[0].query["validateOnly"])
	require.Equal(t, map[string]any{"name": "a", "description": "plan-check"}, sent[0].body)

	require.Equal(t, http.MethodPatch, sent[1].method)
	require.Equal(t, "/validate-things/abc", sent[1].path)
	require.Equal(t, []string{"true"}, sent[1].query["validate_only"])
	require.Equal(t, []string{coralogixv1alpha1.ValidateThingUpdateMask}, sent[1].query["updateMask"])
	require.Equal(t, map[string]any{"name": "b", "description": "plan-check"}, sent[1].body)
}

// A 400, 409, or 422 denies the write with the status. The message of the API is added only with
// -api-error-details (internal/validateonly tests it). A 2xx answer that the SDK cannot read allows
// the write. Any other answer allows it with a warning that has only fixed text and the status.
func TestValidateThingCheckAnswers(t *testing.T) {
	long := strings.Repeat("x", 2000)
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		delay   time.Duration
		allowed bool
		text    string
	}{
		{"400", http.StatusBadRequest, `{"code":400,"message":"name   is\ntaken"}`, 0, false, "the Coralogix API rejected this ValidateThing (HTTP 400)"},
		{"409", http.StatusConflict, `{"message":"conflict"}`, 0, false, "the Coralogix API rejected this ValidateThing (HTTP 409)"},
		{"422 without a message", http.StatusUnprocessableEntity, `not json`, 0, false, "the Coralogix API rejected this ValidateThing (HTTP 422)"},
		{"400 with a long message", http.StatusBadRequest, `{"message":"` + long + `"}`, 0, false, ""},
		{"200 with a body that the SDK cannot read", http.StatusOK, `not json`, 0, true, ""},
		{"503", http.StatusServiceUnavailable, `{"message":"secret detail"}`, 0, true, "the Coralogix API could not check this ValidateThing (HTTP 503); the operator reports any error in the status of the resource"},
		{"429", http.StatusTooManyRequests, ``, 0, true, "the Coralogix API could not check this ValidateThing (HTTP 429); the operator reports any error in the status of the resource"},
		{"403", http.StatusForbidden, `{"message":"secret detail"}`, 0, true, "the Coralogix API could not check this ValidateThing (HTTP 403); the operator reports any error in the status of the resource"},
		{"timeout", http.StatusOK, `{}`, time.Second, true, "the Coralogix API could not check this ValidateThing (no answer); the operator reports any error in the status of the resource"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &fakeAPI{status: tc.status, body: tc.body, delay: tc.delay}
			h := newValidateThingHandler(t, api, matchAll(true), 100*time.Millisecond)
			resp := h.Handle(context.Background(), admissionRequest(t, admissionv1.Create, validateThing("a", nil), nil))
			require.Equal(t, tc.allowed, resp.Allowed)
			if tc.allowed && tc.text == "" {
				require.Empty(t, resp.Warnings)
				return
			}
			if tc.allowed {
				require.Equal(t, []string{tc.text}, resp.Warnings)
				return
			}
			require.Empty(t, resp.Warnings)
			message := resp.Result.Message
			if tc.text != "" {
				require.Equal(t, tc.text, message)
			}
			require.Less(t, len(message), 600, "the denial message is bounded")
		})
	}
}

// A skipped request sends nothing to the API, and allows the write without a warning.
func TestValidateThingCheckSkips(t *testing.T) {
	deleting := validateThing("b", ptr.To("abc"))
	deleting.DeletionTimestamp = ptr.To(metav1.Now())
	deleting.Finalizers = []string{"validate-thing.coralogix.com/finalizer"}
	statusOnly := validateThing("a", ptr.To("abc"))
	statusOnly.Labels = map[string]string{"changed": "true"}
	for _, tc := range []struct {
		name     string
		selector matchAll
		req      admission.Request
	}{
		{"outside the selectors", false, admissionRequest(t, admissionv1.Create, validateThing("a", nil), nil)},
		{"an update with the same spec", true, admissionRequest(t, admissionv1.Update, statusOnly, validateThing("a", ptr.To("abc")))},
		{"a delete", true, admissionRequest(t, admissionv1.Delete, nil, validateThing("a", ptr.To("abc")))},
		{"a resource that is being deleted", true, admissionRequest(t, admissionv1.Update, deleting, validateThing("a", ptr.To("abc")))},
		{"a body that the validate hook rejects", true, admissionRequest(t, admissionv1.Create, validateThing(forbiddenName, nil), nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &fakeAPI{status: http.StatusBadRequest, body: `{"message":"rejected"}`}
			h := newValidateThingHandler(t, api, tc.selector, validateonly.DefaultTimeout)
			resp := h.Handle(context.Background(), tc.req)
			require.True(t, resp.Allowed)
			require.Empty(t, resp.Warnings)
			require.Empty(t, api.requests())
		})
	}
}

// The reconcile runs the same hooks without the mark.
func TestValidateThingHooksOutsideTheCheck(t *testing.T) {
	r := &ValidateThingReconciler{}
	body := &validatethingsservice.CreateValidateThingRequest{}
	require.NoError(t, r.beforeCreate(context.Background(), logr.Discard(), validateThing("a", nil), body))
	require.Equal(t, "reconcile", ptr.Deref(body.Description, ""))
}
