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

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	teamsservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/teams_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	coralogixreconciler "github.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/coralogix-reconciler"
)

// teamAPI is a fake of the Teams API that has the behavior that the hooks answer to: a quota change
// of 0.01 or less is rejected, a team with a quota from 0.02 to below 0.03 cannot be deleted, and a
// deleted team answers a Get with a 400.
type teamAPI struct {
	mu      sync.Mutex
	quota   float64
	gone    bool
	calls   []string
	updated []map[string]any
}

func (a *teamAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.calls = append(a.calls, r.Method)
	reply := func(status int, body any) {
		out, err := json.Marshal(body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(out)
	}
	fail := func(status int, message string) { reply(status, map[string]any{"code": status, "message": message}) }
	switch r.Method {
	case http.MethodGet:
		if a.gone {
			fail(http.StatusBadRequest, "Bad Request: Invalid argument: Team url not found")
			return
		}
		reply(http.StatusOK, map[string]any{"teamId": map[string]any{"id": 7}, "teamName": "team", "dailyQuota": a.quota, "retention": 1})
	case http.MethodPut:
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		a.updated = append(a.updated, body)
		if q, ok := body["dailyQuota"].(float64); ok {
			if delta := q - a.quota; delta <= 0.01+1e-9 && delta >= -0.01-1e-9 && delta != 0 {
				fail(http.StatusBadRequest, "Bad Request: DailyQuota must be greater than 0.01")
				return
			}
			a.quota = q
		}
		reply(http.StatusOK, map[string]any{})
	case http.MethodDelete:
		if a.gone || (a.quota >= 0.02 && a.quota < 0.03) {
			fail(http.StatusBadRequest, "Bad Request: DailyQuota must be greater than 0.01")
			return
		}
		a.gone = true
		reply(http.StatusOK, map[string]any{})
	}
}

func newTeamHooks(t *testing.T, api *teamAPI) (*TeamReconciler, *coralogixv1alpha1.Team) {
	t.Helper()
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	cs := cxsdk.NewClientSet(cxsdk.NewConfigBuilder().WithURL(server.URL + "/mgmt/openapi/5").Build())
	return &TeamReconciler{Client: cs.Teams(), ClientSet: cs}, &coralogixv1alpha1.Team{
		ObjectMeta: metav1.ObjectMeta{Name: "team", Namespace: "default"},
		Status:     coralogixv1alpha1.TeamStatus{ID: ptr.To("7")},
	}
}

func TestTeamBeforeUpdateLeavesOutAQuotaWithinTheStep(t *testing.T) {
	for name, tc := range map[string]struct {
		remote, spec float64
		sent         bool
	}{
		"same quota":                     {remote: 0.06, spec: 0.06, sent: false},
		"remote keeps 0.01 after a drop": {remote: 0.04, spec: 0.03, sent: false},
		"a rise of one step":             {remote: 0.04, spec: 0.05, sent: false},
		"a rise above the step":          {remote: 0.04, spec: 0.06, sent: true},
		"a drop above the step":          {remote: 0.5, spec: 0.1, sent: true},
		// Create ignores a quota of 0.01 or less and stores 0.02, and Update rejects it.
		"a spec of zero":     {remote: 0.02, spec: 0, sent: false},
		"a negative spec":    {remote: 0.02, spec: -1, sent: false},
		"a spec of the step": {remote: 0.5, spec: 0.01, sent: false},
	} {
		t.Run(name, func(t *testing.T) {
			r, cr := newTeamHooks(t, &teamAPI{quota: tc.remote})
			first := &teamsservice.TeamServiceUpdateTeamRequest{DailyQuota: ptr.To(tc.spec), TeamName: ptr.To("team")}
			require.NoError(t, r.beforeUpdate(context.Background(), logr.Discard(), cr, first))
			require.Equal(t, tc.sent, first.DailyQuota != nil)
			require.Equal(t, "team", *first.TeamName, "the hook changes only the quota")
			// A second run on a fresh body gives the same body.
			second := &teamsservice.TeamServiceUpdateTeamRequest{DailyQuota: ptr.To(tc.spec), TeamName: ptr.To("team")}
			require.NoError(t, r.beforeUpdate(context.Background(), logr.Discard(), cr, second))
			require.Equal(t, first, second)
		})
	}
}

func TestTeamBeforeUpdateFailsForAGoneTeam(t *testing.T) {
	r, cr := newTeamHooks(t, &teamAPI{quota: 0.06, gone: true})
	err := r.beforeUpdate(context.Background(), logr.Discard(), cr, &teamsservice.TeamServiceUpdateTeamRequest{DailyQuota: ptr.To(0.06)})
	require.ErrorContains(t, err, "no longer exists")
	// The shared reconciler reads this marker as a missing remote resource and creates the Team again.
	require.ErrorIs(t, err, coralogixreconciler.ErrRemoteResourceGone)
}

func TestTeamDeleteRaisesAQuotaThatCannotBeMovedBack(t *testing.T) {
	api := &teamAPI{quota: 0.02}
	r, cr := newTeamHooks(t, api)
	require.NoError(t, r.delete(context.Background(), logr.Discard(), cr))
	require.True(t, api.gone)
	require.Len(t, api.updated, 1, "one Update raised the quota")
	require.Equal(t, teamDeletableQuota, api.updated[0]["dailyQuota"])
}

func TestTeamDeleteMakesNoExtraCallForADeletableTeam(t *testing.T) {
	api := &teamAPI{quota: 0.5}
	r, cr := newTeamHooks(t, api)
	require.NoError(t, r.delete(context.Background(), logr.Discard(), cr))
	require.Empty(t, api.updated)
	require.Equal(t, []string{"GET", "DELETE"}, api.calls)
}

// A second run, and a run for a team that is gone already, delete nothing and fail with nothing.
func TestTeamDeleteAcceptsAGoneTeam(t *testing.T) {
	api := &teamAPI{quota: 0.5}
	r, cr := newTeamHooks(t, api)
	require.NoError(t, r.delete(context.Background(), logr.Discard(), cr))
	require.NoError(t, r.delete(context.Background(), logr.Discard(), cr))
	require.Equal(t, []string{"GET", "DELETE", "GET"}, api.calls)
}

func TestTeamGoneReadsABadRequestAboutAMissingTeam(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
		gone   bool
	}{
		"404 for an id that never existed": {http.StatusNotFound, `{"code":404,"message":"Not Found: Could not find team in database: 9"}`, true},
		"400 for a deleted team":           {http.StatusBadRequest, `{"code":400,"message":"Bad Request: Invalid argument: Team url not found"}`, true},
		"400 for a rejected request":       {http.StatusBadRequest, `{"code":400,"message":"Bad Request: DailyQuota must be greater than 0.01"}`, false},
		"403 for a key of a team":          {http.StatusForbidden, `{"code":403,"message":"Permission Denied: "}`, false},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(server.Close)
			cs := cxsdk.NewClientSet(cxsdk.NewConfigBuilder().WithURL(server.URL + "/mgmt/openapi/5").Build())
			_, httpResp, err := cs.Teams().TeamServiceGetTeam(context.Background(), 9).Execute()
			require.Error(t, err)
			require.Equal(t, tc.gone, teamGone(cxsdk.NewAPIError(httpResp, err)), strings.ToLower(name))
		})
	}
}
