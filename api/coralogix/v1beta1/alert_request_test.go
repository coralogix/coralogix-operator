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
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	alerts "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
)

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
