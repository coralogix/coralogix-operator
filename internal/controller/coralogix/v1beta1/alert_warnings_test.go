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

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/ptr"

	coralogixv1beta1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

func analyticsTypeDefinitions(timeframe int32, period *int32) map[string]coralogixv1beta1.AlertSpecAlertType {
	return map[string]coralogixv1beta1.AlertSpecAlertType{
		"resultCount": {AnalyticsResultCount: &coralogixv1beta1.AlertAnalyticsResultCountType{
			DataprimeQuery:          coralogixv1beta1.AlertDataprimeAlertQuery{Query: "source logs | count"},
			TimeframeMinutes:        timeframe,
			EvaluationPeriodMinutes: period,
		}},
		"threshold": {AnalyticsThreshold: &coralogixv1beta1.AlertAnalyticsThresholdType{
			DataprimeQuery: coralogixv1beta1.AlertDataprimeAlertQuery{Query: "source logs | count into c"},
			Rules: []coralogixv1beta1.AlertAnalyticsThresholdRule{{
				Condition: coralogixv1beta1.AlertAnalyticsThresholdRuleCondition{Threshold: resource.MustParse("1")},
				Override:  &coralogixv1beta1.AlertDefOverride{Priority: "p5"},
			}},
			TimeframeMinutes:        timeframe,
			EvaluationPeriodMinutes: period,
		}},
	}
}

func testAlert(alertType coralogixv1beta1.AlertSpecAlertType) *coralogixv1beta1.Alert {
	return &coralogixv1beta1.Alert{
		ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "default"},
		Spec:       coralogixv1beta1.AlertSpec{Name: "alert", Priority: "p3", AlertType: alertType},
	}
}

func TestEvaluationPeriodWarning(t *testing.T) {
	for _, tc := range []struct {
		name      string
		timeframe int32
		period    *int32
		want      string
	}{
		{
			name:      "greater than the time frame warns",
			timeframe: 5,
			period:    ptr.To[int32](60),
			want: "evaluationPeriodMinutes (60) is longer than timeframeMinutes (5): " +
				"data between evaluations is not covered by any evaluation, so events can be missed",
		},
		{name: "equal to the time frame does not warn", timeframe: 15, period: ptr.To[int32](15)},
		{name: "less than the time frame does not warn", timeframe: 15, period: ptr.To[int32](5)},
		{name: "omitted period does not warn", timeframe: 5, period: nil},
	} {
		for typeName, def := range analyticsTypeDefinitions(tc.timeframe, tc.period) {
			t.Run(tc.name+"/"+typeName, func(t *testing.T) {
				msg, ok := evaluationPeriodWarning(&coralogixv1beta1.AlertSpec{AlertType: def})
				require.Equal(t, tc.want != "", ok)
				require.Equal(t, tc.want, msg)
			})
		}
	}

	t.Run("non-analytics type does not warn", func(t *testing.T) {
		_, ok := evaluationPeriodWarning(&testAlert(coralogixv1beta1.AlertSpecAlertType{LogsImmediate: &coralogixv1beta1.AlertLogsImmediateType{}}).Spec)
		require.False(t, ok)
	})
}

func drainEvents(recorder *record.FakeRecorder) []string {
	var events []string
	for {
		select {
		case e := <-recorder.Events:
			events = append(events, e)
		default:
			return events
		}
	}
}

func TestValidateRecordsEvaluationPeriodWarningAndNeverRejects(t *testing.T) {
	const want = "Warning EvaluationPeriodExceedsTimeframe evaluationPeriodMinutes (60) is longer than timeframeMinutes (5): " +
		"data between evaluations is not covered by any evaluation, so events can be missed"

	for _, tc := range []struct {
		name   string
		period *int32
		want   []string
	}{
		{name: "greater", period: ptr.To[int32](60), want: []string{want}},
		{name: "equal", period: ptr.To[int32](5)},
		{name: "omitted", period: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			alert := testAlert(analyticsTypeDefinitions(5, tc.period)["resultCount"])
			recorder := record.NewFakeRecorder(10)
			reconciler := &AlertReconciler{Recorder: recorder}
			require.NoError(t, reconciler.validate(context.Background(), logr.Discard(), alert))
			require.Equal(t, tc.want, drainEvents(recorder))
		})
	}
}

func TestValidateSkipsEvaluationPeriodWarningForSyncedGeneration(t *testing.T) {
	alert := testAlert(analyticsTypeDefinitions(5, ptr.To[int32](60))["threshold"])
	alert.Generation = 3
	utils.SetSyncedConditionTrue(&alert.Status.Conditions, 3, utils.ReasonRemoteSyncedSuccessfully)

	recorder := record.NewFakeRecorder(10)
	reconciler := &AlertReconciler{Recorder: recorder}

	require.NoError(t, reconciler.validate(context.Background(), logr.Discard(), alert))
	require.Empty(t, drainEvents(recorder), "a synced generation must not record the warning again")

	// A new generation that has not been synced yet records it again.
	alert.Generation = 4
	require.NoError(t, reconciler.validate(context.Background(), logr.Discard(), alert))
	require.Len(t, drainEvents(recorder), 1)
}

func TestWarnEvaluationPeriodWithoutRecorder(t *testing.T) {
	alert := testAlert(analyticsTypeDefinitions(5, ptr.To[int32](60))["resultCount"])
	require.NotPanics(t, func() { (&AlertReconciler{}).warnEvaluationPeriod(alert) })
}
