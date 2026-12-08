// Copyright 2024 Coralogix Ltd.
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
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	dashboards "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/dashboard_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	coralogixreconciler "github.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/coralogix-reconciler"
)

// dashboardReconcilerWithRemote answers every Get of a dashboard with get, or with a 404 when get
// is empty.
func dashboardReconcilerWithRemote(t *testing.T, get string) *DashboardReconciler {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.Contains(r.URL.Path, "/dashboards/dashboards/v1/") {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		if get == "" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":404,"message":"Not Found: dashboard not found"}`))
			return
		}
		_, _ = w.Write([]byte(get))
	}))
	t.Cleanup(server.Close)
	return &DashboardReconciler{ClientSet: cxsdk.NewClientSet(cxsdk.NewConfigBuilder().WithURL(server.URL).WithAPIKey("test").Build())}
}

const canUpdate = `"permissions":{"canRead":true,"canUpdate":true,"canReadAccessPolicy":true,"canUpdateAccessPolicy":true}`

// Update keeps the lock of the remote dashboard when the CR sets none, so a lock set in the UI
// stays, and sends spec.locked when the CR sets it. Create sends spec.locked only. Each hook sets
// the whole field, so a second run sends the same body.
func TestDashboardLockHooks(t *testing.T) {
	for name, tc := range map[string]struct {
		remoteLocked bool
		spec         *bool
		want         bool
	}{
		"a lock set in the UI stays":   {remoteLocked: true, want: true},
		"an unlocked dashboard stays":  {remoteLocked: false, want: false},
		"the CR locks the dashboard":   {remoteLocked: false, spec: ptr.To(true), want: true},
		"the CR unlocks the dashboard": {remoteLocked: true, spec: ptr.To(false), want: false},
		"the CR keeps its own lock":    {remoteLocked: true, spec: ptr.To(true), want: true},
	} {
		t.Run(name, func(t *testing.T) {
			remote := `{"isLocked":false,` + canUpdate + `}`
			if tc.remoteLocked {
				remote = `{"isLocked":true,"lockerAuthorId":"user-1",` + canUpdate + `}`
			}
			r := dashboardReconcilerWithRemote(t, remote)
			cr := dashboardWithContent(`{}`, nil)
			cr.Status.ID = ptr.To(hookTestDashboardID)
			if tc.spec != nil {
				cr.Spec.Locked = ptr.To(coralogixv1alpha1.DashboardLocked(*tc.spec))
			}
			update := &dashboards.ReplaceDashboardRequestDataStructure{Dashboard: &dashboards.Dashboard{}}
			create := &dashboards.CreateDashboardRequestDataStructure{}
			for range 2 {
				require.NoError(t, r.beforeUpdate(context.Background(), logr.Discard(), cr, update))
				require.NoError(t, r.beforeCreate(context.Background(), logr.Discard(), cr, create))
			}
			require.Equal(t, tc.want, ptr.Deref(update.IsLocked, !tc.want))
			if tc.spec == nil {
				require.Nil(t, create.IsLocked)
			} else {
				require.Equal(t, *tc.spec, ptr.Deref(create.IsLocked, !*tc.spec))
			}
		})
	}
}

// A locked dashboard that the API key may not change fails the hook with a message that names the lock and no user, instead of a Replace that answers 403. A
// dashboard that is gone makes the shared reconciler create it again.
func TestDashboardLockHookExplainsARefusedUpdate(t *testing.T) {
	cr := dashboardWithContent(`{}`, nil)
	cr.Status.ID = ptr.To(hookTestDashboardID)
	update := &dashboards.ReplaceDashboardRequestDataStructure{Dashboard: &dashboards.Dashboard{}}

	r := dashboardReconcilerWithRemote(t, `{"isLocked":true,"lockerAuthorId":"user-1","lockerName":"Alice",`+
		`"permissions":{"canRead":true,"canUpdate":false,"canReadAccessPolicy":true,"canUpdateAccessPolicy":false}}`)
	err := r.beforeUpdate(context.Background(), logr.Discard(), cr, update)
	require.ErrorContains(t, err, "locked by another user")
	require.NotContains(t, err.Error(), "Alice")
	require.NotContains(t, err.Error(), "user-1")

	// An unlocked dashboard is sent as before: the Replace reports any refusal.
	r = dashboardReconcilerWithRemote(t, `{"isLocked":false,`+
		`"permissions":{"canRead":true,"canUpdate":false,"canReadAccessPolicy":true,"canUpdateAccessPolicy":false}}`)
	require.NoError(t, r.beforeUpdate(context.Background(), logr.Discard(), cr, update))
	require.False(t, ptr.Deref(update.IsLocked, true))

	r = dashboardReconcilerWithRemote(t, "")
	err = r.beforeUpdate(context.Background(), logr.Discard(), cr, update)
	require.True(t, errors.Is(err, coralogixreconciler.ErrRemoteResourceGone), err)
}

// hookTestDashboardID has the 21 characters of a dashboard id.
const hookTestDashboardID = "GZLHSeqelCbD3I7HbIDtL"

const hookTestContentID = "3d7f1c2a-9e4b-4a11-8f2d-1a2b3c4d5e6f"

func dashboardWithContent(json string, annotations map[string]string) *coralogixv1alpha1.Dashboard {
	return &coralogixv1alpha1.Dashboard{
		ObjectMeta: metav1.ObjectMeta{Name: "dashboard", Namespace: "default", Annotations: annotations},
		Spec:       coralogixv1alpha1.DashboardSpec{Json: ptr.To(json)},
	}
}

func TestDashboardValidateRejectsAContentIDWithTheImportAnnotation(t *testing.T) {
	cr := dashboardWithContent(`{"name":"test","layout":{},"id":"`+hookTestContentID+`"}`,
		map[string]string{coralogixv1alpha1.ImportDashboardIDAnnotationKey: "some-import-id"})

	err := (&DashboardReconciler{}).validate(context.Background(), logr.Discard(), cr)

	require.ErrorContains(t, err, "app.coralogix.com/import-id")
}

func TestDashboardValidateAllowsAMissingOrEmptyContentID(t *testing.T) {
	annotations := map[string]string{coralogixv1alpha1.ImportDashboardIDAnnotationKey: "some-import-id"}
	r := &DashboardReconciler{}

	require.NoError(t, r.validate(context.Background(), logr.Discard(), dashboardWithContent(`{"name":"test","layout":{}}`, annotations)))
	require.NoError(t, r.validate(context.Background(), logr.Discard(), dashboardWithContent(`{"name":"test","layout":{},"id":""}`, annotations)))
}

func TestDashboardValidateAllowsAContentIDWithoutTheImportAnnotation(t *testing.T) {
	cr := dashboardWithContent(`{"name":"test","layout":{},"id":"`+hookTestContentID+`"}`, nil)

	require.NoError(t, (&DashboardReconciler{}).validate(context.Background(), logr.Discard(), cr))
}

// The folder hooks run on every reconcile. Running one twice leaves the same body.
func TestDashboardFolderHooksAreSafeToRepeat(t *testing.T) {
	for _, tt := range []struct {
		name     string
		ref      *coralogixv1alpha1.DashboardFolderRef
		content  dashboards.Dashboard
		wantID   *string
		wantPath []string
	}{
		{
			name:    "an id replaces a path of the content",
			ref:     &coralogixv1alpha1.DashboardFolderRef{BackendRef: &coralogixv1alpha1.DashboardFolderRefBackendRef{ID: ptr.To(hookTestContentID)}},
			content: dashboards.Dashboard{FolderPath: &dashboards.FolderPath{Segments: []string{"from", "content"}}},
			wantID:  ptr.To(hookTestContentID),
		},
		{
			name:     "a path replaces an id of the content",
			ref:      &coralogixv1alpha1.DashboardFolderRef{BackendRef: &coralogixv1alpha1.DashboardFolderRefBackendRef{Path: ptr.To("team/infra/observability")}},
			content:  dashboards.Dashboard{FolderId: &dashboards.UUID{Value: ptr.To(hookTestContentID)}},
			wantPath: []string{"team", "infra", "observability"},
		},
		{
			name:     "no folderRef keeps the folder of the content",
			content:  dashboards.Dashboard{FolderPath: &dashboards.FolderPath{Segments: []string{"from", "content"}}},
			wantPath: []string{"from", "content"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cr := dashboardWithContent(`{}`, nil)
			cr.Spec.FolderRef = tt.ref
			cr.Status.ID = ptr.To(hookTestDashboardID)
			r := dashboardReconcilerWithRemote(t, `{"isLocked":false,"permissions":{"canRead":true,"canUpdate":true,"canReadAccessPolicy":true,"canUpdateAccessPolicy":true}}`)

			create := &dashboards.CreateDashboardRequestDataStructure{Dashboard: tt.content}
			update := &dashboards.ReplaceDashboardRequestDataStructure{Dashboard: ptr.To(tt.content)}
			for range 2 {
				require.NoError(t, r.beforeCreate(context.Background(), logr.Discard(), cr, create))
				require.NoError(t, r.beforeUpdate(context.Background(), logr.Discard(), cr, update))
			}
			for _, got := range []dashboards.Dashboard{create.Dashboard, *update.Dashboard} {
				if tt.wantID != nil {
					require.Equal(t, *tt.wantID, *got.FolderId.Value)
					require.Nil(t, got.FolderPath)
				} else {
					require.Equal(t, tt.wantPath, got.FolderPath.Segments)
					require.Nil(t, got.FolderId)
				}
			}
		})
	}
}

func TestDashboardAdoptDoesNothingWithoutTheAnnotationOrAfterAnImport(t *testing.T) {
	r := &DashboardReconciler{} // no client: adopt must not call the API
	// An id of the content is never adopted, so these calls make no Get.
	body := &dashboards.CreateDashboardRequestDataStructure{Dashboard: dashboards.Dashboard{Id: ptr.To("contentDashboardId001")}}

	id, err := r.adopt(context.Background(), logr.Discard(), dashboardWithContent(`{}`, nil), body)
	require.NoError(t, err)
	require.Empty(t, id)

	imported := dashboardWithContent(`{}`, map[string]string{coralogixv1alpha1.ImportDashboardIDAnnotationKey: "some-import-id"})
	imported.Status.Imported = ptr.To(true)
	id, err = r.adopt(context.Background(), logr.Discard(), imported, body)
	require.NoError(t, err)
	require.Empty(t, id)
}

func TestDashboardCreateIDComesFromTheUID(t *testing.T) {
	cr := dashboardWithContent(`{}`, nil)
	cr.UID = "6f1c2a9e-4b4a-4118-8f2d-1a2b3c4d5e6f"
	id := dashboardCreateID(cr)
	require.Regexp(t, `^[0-9A-Za-z]{21}$`, id)
	require.Equal(t, id, dashboardCreateID(cr.DeepCopy()))

	other := cr.DeepCopy()
	other.UID = "0b6c1f7e-2d3a-4c5b-9e8f-7a6b5c4d3e2f"
	require.NotEqual(t, id, dashboardCreateID(other))
}

func TestDashboardBeforeCreateAsksForTheCreateIDOnlyWithoutAContentID(t *testing.T) {
	cr := dashboardWithContent(`{}`, nil)
	cr.UID = "6f1c2a9e-4b4a-4118-8f2d-1a2b3c4d5e6f"
	r := &DashboardReconciler{}

	body := &dashboards.CreateDashboardRequestDataStructure{}
	for range 2 {
		require.NoError(t, r.beforeCreate(context.Background(), logr.Discard(), cr, body))
		require.Equal(t, dashboardCreateID(cr), *body.Dashboard.Id)
	}

	withID := &dashboards.CreateDashboardRequestDataStructure{Dashboard: dashboards.Dashboard{Id: ptr.To("contentDashboardId001")}}
	require.NoError(t, r.beforeCreate(context.Background(), logr.Discard(), cr, withID))
	require.Equal(t, "contentDashboardId001", *withID.Dashboard.Id)
}
