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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"

	bodyflagthingsservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/body_flag_things_service"
	querykeythingsservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/query_key_things_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	"github.com/coralogix/coralogix-operator/v2/internal/requestid"
)

// The generator tests copy this file into the controller package of a copy of the operator and run
// it there, next to validatething_check_test.go, whose fake API it uses. It checks where the
// generated code puts the idempotency key and the validate-only flag: in the body (BodyFlagThing)
// or in the query (QueryKeyThing). The reconcile sends the key and never the flag. The check of the
// validation webhook sends the flag and never the key.

const requestFieldsUID = types.UID("0b7f4a52-4c1e-4a43-9f39-2f6c0e1d7a10")

func requestFieldsMeta() metav1.ObjectMeta {
	return metav1.ObjectMeta{Name: "thing", Namespace: "default", UID: requestFieldsUID}
}

// fakeAPIAt starts the fake API and returns its URL.
func fakeAPIAt(t *testing.T, api *fakeAPI) string {
	t.Helper()
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	return server.URL
}

func TestBodyFlagThingSendsTheRequestFieldsInTheBody(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, body: `{"id":"abc","name":"a"}`}
	r := &BodyFlagThingReconciler{Client: bodyflagthingsservice.NewBodyFlagThingsServiceAPIServiceAt(fakeAPIAt(t, api))}
	ctx, log := context.Background(), logr.Discard()
	key, err := requestid.ForObject(requestFieldsUID)
	require.NoError(t, err)

	created := &coralogixv1alpha1.BodyFlagThing{ObjectMeta: requestFieldsMeta(), Spec: coralogixv1alpha1.BodyFlagThingSpec{Name: "a"}}
	require.NoError(t, r.CheckWrite(ctx, log, created.DeepCopy()))
	require.NoError(t, r.HandleCreation(ctx, log, created))
	require.Equal(t, "abc", ptr.Deref(created.Status.ID, ""))
	updated := created.DeepCopy()
	updated.Spec.Name = "b"
	require.NoError(t, r.CheckWrite(ctx, log, updated.DeepCopy()))
	require.NoError(t, r.HandleUpdate(ctx, log, updated))

	sent := api.requests()
	require.Len(t, sent, 4)
	for _, s := range sent {
		require.Empty(t, s.query, "%s %s: the API reads no query parameter", s.method, s.path)
	}
	// The check of a Create: the flag, and no key, so the real Create is never answered from the check.
	require.Equal(t, http.MethodPost, sent[0].method)
	require.Equal(t, map[string]any{"name": "a", "validateOnly": true}, sent[0].body)
	// The Create of the reconcile: the key, and no flag.
	require.Equal(t, http.MethodPost, sent[1].method)
	require.Equal(t, map[string]any{"name": "a", "requestId": key}, sent[1].body)
	// The check of an Update: the flag under the name of the Update body.
	require.Equal(t, http.MethodPut, sent[2].method)
	require.Equal(t, "/body-flag-things/abc", sent[2].path)
	require.Equal(t, map[string]any{"name": "b", "validate_only": true}, sent[2].body)
	// The Update of the reconcile: no flag.
	require.Equal(t, http.MethodPut, sent[3].method)
	require.Equal(t, map[string]any{"name": "b"}, sent[3].body)
}

func TestQueryKeyThingSendsTheRequestFieldsInTheQuery(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, body: `{"id":"abc","name":"a"}`}
	r := &QueryKeyThingReconciler{Client: querykeythingsservice.NewQueryKeyThingsServiceAPIServiceAt(fakeAPIAt(t, api))}
	ctx, log := context.Background(), logr.Discard()
	key, err := requestid.ForObject(requestFieldsUID)
	require.NoError(t, err)

	created := &coralogixv1alpha1.QueryKeyThing{ObjectMeta: requestFieldsMeta(), Spec: coralogixv1alpha1.QueryKeyThingSpec{Name: "a"}}
	require.NoError(t, r.CheckWrite(ctx, log, created.DeepCopy()))
	require.NoError(t, r.HandleCreation(ctx, log, created))
	require.Equal(t, "abc", ptr.Deref(created.Status.ID, ""))
	// A second Create of the same CR, as after a lost status write, sends the same key.
	again := created.DeepCopy()
	again.Status.ID = nil
	require.NoError(t, r.HandleCreation(ctx, log, again))
	updated := created.DeepCopy()
	updated.Spec.Name = "b"
	require.NoError(t, r.CheckWrite(ctx, log, updated.DeepCopy()))
	require.NoError(t, r.HandleUpdate(ctx, log, updated))

	sent := api.requests()
	require.Len(t, sent, 5)
	for _, s := range sent {
		require.NotContains(t, s.body, "validate_only", "%s %s: the flag is never in the body", s.method, s.path)
		require.NotContains(t, s.body, "validateOnly", "%s %s: the flag is never in the body", s.method, s.path)
		require.NotContains(t, s.body, "requestId", "%s %s: the key is never in the body", s.method, s.path)
		require.NotContains(t, s.body, "request_id", "%s %s: the key is never in the body", s.method, s.path)
	}
	// The check of a Create: the flag, and no key.
	require.Equal(t, http.MethodPost, sent[0].method)
	require.Equal(t, map[string][]string{"validate_only": {"true"}}, sent[0].query)
	require.Equal(t, map[string]any{"name": "a"}, sent[0].body)
	// The Create of the reconcile, twice: the same key, and no flag.
	for _, s := range sent[1:3] {
		require.Equal(t, http.MethodPost, s.method)
		require.Equal(t, map[string][]string{"request_id": {key}}, s.query)
		require.Equal(t, map[string]any{"name": "a"}, s.body)
	}
	// The check of an Update: the flag.
	require.Equal(t, http.MethodPut, sent[3].method)
	require.Equal(t, "/query-key-things/abc", sent[3].path)
	require.Equal(t, map[string][]string{"validate_only": {"true"}}, sent[3].query)
	// The Update of the reconcile: no flag.
	require.Equal(t, http.MethodPut, sent[4].method)
	require.Empty(t, sent[4].query)
	require.Equal(t, map[string]any{"name": "b"}, sent[4].body)
}
