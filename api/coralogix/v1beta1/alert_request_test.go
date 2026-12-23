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

package v1beta1

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	alerts "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
)

func TestOllyWatcherRequestType(t *testing.T) {
	ctx := context.Background()
	alert := &Alert{Spec: AlertSpec{
		Name: "watcher", Priority: "p1",
		AlertType: AlertSpecAlertType{OllyWatcher: &AlertOllyWatcherType{
			Environments: []string{"production"}, Services: []string{"service"},
		}},
	}}
	want := alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_OLLY_WATCHER
	check := func(props *alerts.AlertDefProperties) {
		t.Helper()
		require.NotNil(t, props)
		require.NotNil(t, props.Type)
		require.Equal(t, want, *props.Type)
		require.NotNil(t, props.OllyWatcher)
		require.Equal(t, []string{"production"}, props.OllyWatcher.Environments)
		require.Equal(t, []string{"service"}, props.OllyWatcher.Services)
	}
	create, err := alert.CreateRequest(ctx, nil)
	require.NoError(t, err)
	SetAlertDefProperties(&alert.Spec, create.AlertDefProperties)
	check(create.AlertDefProperties)

	update, err := alert.UpdateRequest(ctx, nil)
	require.NoError(t, err)
	SetAlertDefProperties(&alert.Spec, update.AlertDefProperties)
	check(update.AlertDefProperties)

	item, err := alert.Spec.ExtractAlertDefProperties(&GetResourceRefProperties{Ctx: ctx})
	require.NoError(t, err)
	check(item)
}

func metricThresholdProps(mv *alerts.MetricMissingValues) *alerts.AlertDefProperties {
	return &alerts.AlertDefProperties{MetricThreshold: &alerts.MetricThresholdType{MissingValues: mv}}
}

func TestSetAlertDefPropertiesKeepsOneMissingValuesStrategy(t *testing.T) {
	tests := []struct {
		name string
		in   *alerts.MetricMissingValues
		want *alerts.MetricMissingValues
	}{
		{
			name: "replaceWithZero wins over a stored percentage",
			in:   &alerts.MetricMissingValues{ReplaceWithZero: ptr.To(true), MinNonNullValuesPct: ptr.To(int64(50))},
			want: &alerts.MetricMissingValues{ReplaceWithZero: ptr.To(true)},
		},
		{
			name: "a defaulted false replaceWithZero yields to the percentage",
			in:   &alerts.MetricMissingValues{ReplaceWithZero: ptr.To(false), MinNonNullValuesPct: ptr.To(int64(50))},
			want: &alerts.MetricMissingValues{MinNonNullValuesPct: ptr.To(int64(50))},
		},
		{
			name: "the percentage alone is sent as it is",
			in:   &alerts.MetricMissingValues{MinNonNullValuesPct: ptr.To(int64(50))},
			want: &alerts.MetricMissingValues{MinNonNullValuesPct: ptr.To(int64(50))},
		},
		{
			name: "replaceWithZero false and no percentage sends no object",
			in:   &alerts.MetricMissingValues{ReplaceWithZero: ptr.To(false)},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			props := metricThresholdProps(tt.in)

			SetAlertDefProperties(&AlertSpec{}, props)
			// The hook runs on every reconcile and must leave the same result.
			SetAlertDefProperties(&AlertSpec{}, props)

			require.Equal(t, tt.want, props.MetricThreshold.MissingValues)
		})
	}
}

func TestSetAlertDefPropertiesNeverSendsUseRowsAsPermutations(t *testing.T) {
	props := &alerts.AlertDefProperties{AnalyticsThreshold: &alerts.AnalyticsThresholdType{
		UseRowsAsPermutations: ptr.To(false),
	}}

	SetAlertDefProperties(&AlertSpec{}, props)

	require.Nil(t, props.AnalyticsThreshold.UseRowsAsPermutations) //nolint:staticcheck // deprecated on purpose: the request never sends it
}

// A router sends the default router, the routing labels (an empty id), or the router id of the
// spec, which the generated conversion already set.
func TestSetRouterID(t *testing.T) {
	for name, tc := range map[string]struct {
		router *AlertNotificationRouter
		id     *string
		want   string
	}{
		"default":        {router: &AlertNotificationRouter{}, want: "router_default"},
		"routing labels": {router: &AlertNotificationRouter{Mode: "routingLabels"}, want: ""},
		"router id": {
			router: &AlertNotificationRouter{Id: ptr.To("router-ui")},
			id:     ptr.To("router-ui"),
			want:   "router-ui",
		},
	} {
		t.Run(name, func(t *testing.T) {
			out := &alerts.AlertDefNotificationGroup{Router: &alerts.NotificationRouter{Id: tc.id}}
			setRouterID(&AlertDefNotificationGroup{Router: tc.router}, out)
			setRouterID(&AlertDefNotificationGroup{Router: tc.router}, out)
			require.Equal(t, tc.want, ptr.Deref(out.Router.Id, "<nil>"))
		})
	}
}

// A router with both an id and a mode is rejected, in the notification group and in an excess group.
func TestRouterConflict(t *testing.T) {
	both := AlertDefNotificationGroup{Router: &AlertNotificationRouter{Id: ptr.To("router-ui"), Mode: "default"}}
	require.ErrorContains(t, RouterConflict(&AlertSpec{NotificationGroup: &both}), "both id and mode")
	require.ErrorContains(t, RouterConflict(&AlertSpec{NotificationGroupExcess: []AlertDefNotificationGroup{both}}), "both id and mode")
	one := AlertDefNotificationGroup{Router: &AlertNotificationRouter{Id: ptr.To("router-ui")}}
	require.NoError(t, RouterConflict(&AlertSpec{NotificationGroup: &one}))
	require.NoError(t, RouterConflict(&AlertSpec{}))
}
