// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	casesettingsservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/case_settings_service"

	coralogixreconciler "github.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/coralogix-reconciler"
)

const (
	testCaseSettingsID   = "0b7d1c2e-3f4a-4b5c-8d6e-7f8091a2b3c4"
	testCaseCodeID1      = "11111111-1111-4111-8111-111111111111"
	testCaseCodeID2      = "22222222-2222-4222-8222-222222222222"
	testCaseOverrideID   = "33333333-3333-4333-8333-333333333333"
	testCaseOverrideKey  = "team"
	testCaseOverrideTeam = "payments"
)

// caseSettingsStoredAPI answers the Get of keepItemIDs and counts the calls.
type caseSettingsStoredAPI struct {
	status int
	calls  int
}

func (a *caseSettingsStoredAPI) serve(t *testing.T) *CaseSettingsReconciler {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.calls++
		require.Equal(t, http.MethodGet, r.Method)
		require.True(t, strings.HasSuffix(r.URL.Path, "/"+testCaseSettingsID), r.URL.Path)
		if a.status != 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(a.status)
			_, _ = w.Write([]byte(`{"code":404,"message":"Not Found: TeamConfig not found"}`))
			return
		}
		stored := map[string]any{
			"id":                      testCaseSettingsID,
			"createTime":              "2026-01-01T00:00:00Z",
			"updateTime":              "2026-01-01T00:00:00Z",
			"globalIndicatorSettings": map[string]any{},
			"caseLifecycle": map[string]any{
				"suppressionPeriod":          "180s",
				"resolutionSnoozePeriod":     "600s",
				"alertSuppressionStrategy":   "ALERT_SUPPRESSION_STRATEGY_IGNORE",
				"autoResolve":                map[string]any{"enabled": false, "inactivePeriod": "86400s"},
				"autoClose":                  map[string]any{"enabled": false, "postResolutionPeriod": "604800s"},
				"kpi":                        map[string]any{"thresholds": []map[string]any{}},
				"priorityEscalationSettings": map[string]any{"enabled": false},
				"priorityUpdatesSettings":    map[string]any{"allowedUpdates": []string{"CASE_PRIORITY_UPDATE_SETTING_ESCALATION"}},
				"resolutionCodes": map[string]any{
					"enforcement":  "RESOLUTION_CODE_ENFORCEMENT_OPTIONAL",
					"defaultCodes": []map[string]any{},
					"customCodes": []map[string]any{
						{"id": testCaseCodeID1, "label": "same", "enabled": true, "order": 0},
						{"id": testCaseCodeID2, "label": "same", "enabled": true, "order": 1},
					},
				},
			},
			"labelOverrides": map[string]any{"items": []map[string]any{
				{"id": testCaseOverrideID, "label": map[string]any{"key": testCaseOverrideKey, "value": testCaseOverrideTeam}, "caseLifecycle": map[string]any{}},
			}},
		}
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(stored))
	}))
	t.Cleanup(server.Close)
	cs := cxsdk.NewClientSet(cxsdk.NewConfigBuilder().WithURL(server.URL + "/mgmt/openapi/5").Build())
	return &CaseSettingsReconciler{Client: cs.CaseSettings()}
}

func caseSettingsStoredBody() *casesettingsservice.UpdateCaseSettingsRequest {
	return &casesettingsservice.UpdateCaseSettingsRequest{
		CaseLifecycle: &casesettingsservice.UpdateCaseSettingsCaseLifecycle{
			ResolutionCodes: &casesettingsservice.UpdateCaseSettingsResolutionCodeSettings{
				CustomCodes: []casesettingsservice.UpdateCaseSettingsCustomResolutionCode{
					{Label: "same", Enabled: ptr.To(true), Order: ptr.To(int32(0))},
					{Label: "same", Enabled: ptr.To(true), Order: ptr.To(int32(1))},
					{Label: "new", Enabled: ptr.To(true), Order: ptr.To(int32(2))},
				},
			},
		},
		LabelOverrides: &casesettingsservice.UpdateCaseSettingsLabelOverrides{Items: []casesettingsservice.UpdateCaseSettingsLabelOverride{
			{Label: casesettingsservice.LabelOverrideLabel{Key: testCaseOverrideKey, Value: testCaseOverrideTeam}},
			{Label: casesettingsservice.LabelOverrideLabel{Key: testCaseOverrideKey, Value: "other"}},
		}},
	}
}

func TestCaseSettingsKeepItemIDsKeepsStoredIDsAndIsSafeToRepeat(t *testing.T) {
	api := &caseSettingsStoredAPI{}
	r := api.serve(t)

	body := caseSettingsStoredBody()
	require.NoError(t, r.keepItemIDs(context.Background(), testCaseSettingsID, body))
	first, err := json.Marshal(body)
	require.NoError(t, err)

	codes := body.CaseLifecycle.ResolutionCodes.CustomCodes
	require.Equal(t, testCaseCodeID1, ptr.Deref(codes[0].Id, ""))
	require.Equal(t, testCaseCodeID2, ptr.Deref(codes[1].Id, ""), "a repeated label takes the next stored id")
	require.Nil(t, codes[2].Id, "a code that the API does not know gets a new id from the API")
	overrides := body.LabelOverrides.Items
	require.Equal(t, testCaseOverrideID, ptr.Deref(overrides[0].Id, ""))
	require.Nil(t, overrides[1].Id)

	// The second run on the same body changes nothing, and on a fresh body gives the same result.
	require.NoError(t, r.keepItemIDs(context.Background(), testCaseSettingsID, body))
	second, err := json.Marshal(body)
	require.NoError(t, err)
	require.JSONEq(t, string(first), string(second))
	again := caseSettingsStoredBody()
	require.NoError(t, r.keepItemIDs(context.Background(), testCaseSettingsID, again))
	third, err := json.Marshal(again)
	require.NoError(t, err)
	require.JSONEq(t, string(first), string(third))
}

func TestCaseSettingsKeepItemIDsKeepsIDsThatTheBodyNames(t *testing.T) {
	api := &caseSettingsStoredAPI{}
	r := api.serve(t)

	body := caseSettingsStoredBody()
	codes := body.CaseLifecycle.ResolutionCodes.CustomCodes
	codes[1].Id = ptr.To(testCaseCodeID1)
	require.NoError(t, r.keepItemIDs(context.Background(), testCaseSettingsID, body))
	// The method replaces the body, so read the list again.
	codes = body.CaseLifecycle.ResolutionCodes.CustomCodes
	require.Equal(t, testCaseCodeID1, ptr.Deref(codes[1].Id, ""))
	require.Equal(t, testCaseCodeID2, ptr.Deref(codes[0].Id, ""), "an id that another item names is not given twice")
}

func TestCaseSettingsKeepItemIDsMakesNoCallWithoutItems(t *testing.T) {
	api := &caseSettingsStoredAPI{}
	r := api.serve(t)

	require.NoError(t, r.keepItemIDs(context.Background(), testCaseSettingsID, &casesettingsservice.UpdateCaseSettingsRequest{}))
	require.Zero(t, api.calls)
}

func TestCaseSettingsKeepItemIDsReportsAGoneResource(t *testing.T) {
	api := &caseSettingsStoredAPI{status: http.StatusNotFound}
	r := api.serve(t)

	err := r.keepItemIDs(context.Background(), testCaseSettingsID, caseSettingsStoredBody())
	require.ErrorIs(t, err, coralogixreconciler.ErrRemoteResourceGone)
}
