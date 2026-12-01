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
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	alerts "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"

	"github.com/coralogix/coralogix-operator/v2/internal/config"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

func analyticsAlertSpec(typeDefinition AlertTypeDefinition) *AlertSpec {
	return &AlertSpec{
		Name:           "analytics",
		Priority:       AlertPriorityP3,
		GroupByKeys:    []string{"applicationname"},
		TypeDefinition: typeDefinition,
	}
}

func TestExtractAlertDefPropertiesAnalyticsResultCount(t *testing.T) {
	for _, tc := range []struct {
		name        string
		resultCount *AnalyticsResultCount
		want        *alerts.AnalyticsResultCountType
	}{
		{
			name: "minimal leaves optionals unset",
			resultCount: &AnalyticsResultCount{
				DataprimeQuery:   DataprimeQuery{Query: "source logs | count"},
				TimeframeMinutes: 15,
			},
			want: &alerts.AnalyticsResultCountType{
				DataprimeQuery:   &alerts.DataprimeAlertQuery{Query: ptr.To("source logs | count")},
				TimeframeMinutes: ptr.To[int32](15),
			},
		},
		{
			name: "explicit zero values are sent",
			resultCount: &AnalyticsResultCount{
				DataprimeQuery:    DataprimeQuery{Query: "source logs | count"},
				TimeframeMinutes:  15,
				EvaluationDelayMs: ptr.To[int32](0),
			},
			want: &alerts.AnalyticsResultCountType{
				DataprimeQuery:    &alerts.DataprimeAlertQuery{Query: ptr.To("source logs | count")},
				TimeframeMinutes:  ptr.To[int32](15),
				EvaluationDelayMs: ptr.To[int32](0),
			},
		},
		{
			name: "evaluation period is sent when set",
			resultCount: &AnalyticsResultCount{
				DataprimeQuery:          DataprimeQuery{Query: "source logs | count"},
				TimeframeMinutes:        15,
				EvaluationPeriodMinutes: ptr.To[int32](5),
			},
			want: &alerts.AnalyticsResultCountType{
				DataprimeQuery:          &alerts.DataprimeAlertQuery{Query: ptr.To("source logs | count")},
				TimeframeMinutes:        ptr.To[int32](15),
				EvaluationPeriodMinutes: ptr.To[int32](5),
			},
		},
		{
			name: "rules and operator are sent; a rule without override takes the alert priority",
			resultCount: &AnalyticsResultCount{
				DataprimeQuery:   DataprimeQuery{Query: "source logs | count"},
				TimeframeMinutes: 15,
				Operator:         ptr.To(AnalyticsThresholdOperatorMoreThanOrEquals),
				Rules: []AnalyticsResultCountRule{
					{
						Condition: &AnalyticsResultCountRuleCondition{CountThreshold: ptr.To[int64](3), Expression: ptr.To("errors > 100")},
						Override:  &AlertOverride{Priority: AlertPriorityP1},
					},
					{},
				},
			},
			want: &alerts.AnalyticsResultCountType{
				DataprimeQuery:   &alerts.DataprimeAlertQuery{Query: ptr.To("source logs | count")},
				TimeframeMinutes: ptr.To[int32](15),
				Operator:         alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_MORE_THAN_OR_EQUALS.Ptr(),
				Rules: []alerts.AnalyticsResultCountRule{
					{
						Condition: &alerts.AnalyticsResultCountRuleCondition{CountThreshold: ptr.To[int64](3), Expression: ptr.To("errors > 100")},
						Override:  alerts.AlertDefOverride{Priority: alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P1.Ptr()},
					},
					{Override: alerts.AlertDefOverride{Priority: alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P3.Ptr()}},
				},
			},
		},
		{
			name: "full",
			resultCount: &AnalyticsResultCount{
				DataprimeQuery:    DataprimeQuery{Query: "source logs | count"},
				TimeframeMinutes:  45,
				EvaluationDelayMs: ptr.To[int32](120000),
				NoDataPolicy:      &NoDataPolicy{State: NoDataPolicyStateAlerting, AutoRetireSeconds: ptr.To[int32](3600)},
			},
			want: &alerts.AnalyticsResultCountType{
				DataprimeQuery:    &alerts.DataprimeAlertQuery{Query: ptr.To("source logs | count")},
				TimeframeMinutes:  ptr.To[int32](45),
				EvaluationDelayMs: ptr.To[int32](120000),
				NoDataPolicy: &alerts.NoDataPolicy{
					State:             alerts.NODATAPOLICYSTATE_NO_DATA_POLICY_STATE_ALERTING.Ptr(),
					AutoRetireSeconds: ptr.To[int32](3600),
				},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			props, err := analyticsAlertSpec(AlertTypeDefinition{AnalyticsResultCount: tc.resultCount}).
				ExtractAlertDefProperties(&GetResourceRefProperties{})
			require.NoError(t, err)
			require.Equal(t, alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_ANALYTICS_RESULT_COUNT, props.GetType())
			require.Equal(t, []string{"applicationname"}, props.GroupByKeys)
			require.Nil(t, props.AnalyticsThreshold)
			require.Equal(t, tc.want, props.AnalyticsResultCount)
		})
	}
}

func TestExtractAlertDefPropertiesAnalyticsThreshold(t *testing.T) {
	p1 := &alerts.AlertDefOverride{Priority: alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P1.Ptr()}
	p3 := &alerts.AlertDefOverride{Priority: alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P3.Ptr()}

	t.Run("minimal defaults override to alert priority and leaves operator unset", func(t *testing.T) {
		props, err := analyticsAlertSpec(AlertTypeDefinition{AnalyticsThreshold: &AnalyticsThreshold{
			DataprimeQuery:   DataprimeQuery{Query: "source logs | count into c"},
			TimeframeMinutes: 30,
			Rules:            []AnalyticsThresholdRule{{Condition: AnalyticsThresholdRuleCondition{Threshold: resource.MustParse("10")}}},
		}}).ExtractAlertDefProperties(&GetResourceRefProperties{})
		require.NoError(t, err)
		require.Equal(t, alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_ANALYTICS_THRESHOLD, props.GetType())
		require.Nil(t, props.AnalyticsResultCount)
		require.Equal(t, &alerts.AnalyticsThresholdType{
			DataprimeQuery:   &alerts.DataprimeAlertQuery{Query: ptr.To("source logs | count into c")},
			TimeframeMinutes: ptr.To[int32](30),
			Rules: []alerts.AnalyticsThresholdRule{
				{Condition: &alerts.AnalyticsThresholdRuleCondition{Threshold: ptr.To(10.0)}, Override: p3},
			},
		}, props.AnalyticsThreshold)
	})

	t.Run("full keeps rule order and does not send useRowsAsPermutations", func(t *testing.T) {
		props, err := analyticsAlertSpec(AlertTypeDefinition{AnalyticsThreshold: &AnalyticsThreshold{
			DataprimeQuery:        DataprimeQuery{Query: "source logs | count into c"},
			TimeframeMinutes:      30,
			Operator:              ptr.To(AnalyticsThresholdOperatorLessThan),
			TargetColumn:          ptr.To("c"),
			UseRowsAsPermutations: ptr.To(false),
			EvaluationDelayMs:     ptr.To[int32](60000),
			NoDataPolicy:          &NoDataPolicy{State: NoDataPolicyStateKeepLast},
			Rules: []AnalyticsThresholdRule{
				{Condition: AnalyticsThresholdRuleCondition{Threshold: resource.MustParse("42.5")}, Override: &AlertOverride{Priority: AlertPriorityP1}},
				{Condition: AnalyticsThresholdRuleCondition{Threshold: resource.MustParse("20")}},
			},
		}}).ExtractAlertDefProperties(&GetResourceRefProperties{})
		require.NoError(t, err)
		require.Equal(t, &alerts.AnalyticsThresholdType{
			DataprimeQuery:    &alerts.DataprimeAlertQuery{Query: ptr.To("source logs | count into c")},
			TimeframeMinutes:  ptr.To[int32](30),
			Operator:          alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_LESS_THAN.Ptr(),
			TargetColumn:      ptr.To("c"),
			EvaluationDelayMs: ptr.To[int32](60000),
			NoDataPolicy:      &alerts.NoDataPolicy{State: alerts.NODATAPOLICYSTATE_NO_DATA_POLICY_STATE_KEEP_LAST.Ptr()},
			Rules: []alerts.AnalyticsThresholdRule{
				{Condition: &alerts.AnalyticsThresholdRuleCondition{Threshold: ptr.To(42.5)}, Override: p1},
				{Condition: &alerts.AnalyticsThresholdRuleCondition{Threshold: ptr.To(20.0)}, Override: p3},
			},
		}, props.AnalyticsThreshold)
	})

	t.Run("evaluation period is sent when set and left unset otherwise", func(t *testing.T) {
		spec := func(period *int32) *AlertSpec {
			return analyticsAlertSpec(AlertTypeDefinition{AnalyticsThreshold: &AnalyticsThreshold{
				DataprimeQuery:          DataprimeQuery{Query: "source logs | count into c"},
				TimeframeMinutes:        15,
				EvaluationPeriodMinutes: period,
				Rules:                   []AnalyticsThresholdRule{{Condition: AnalyticsThresholdRuleCondition{Threshold: resource.MustParse("1")}}},
			}})
		}

		props, err := spec(ptr.To[int32](15)).ExtractAlertDefProperties(&GetResourceRefProperties{})
		require.NoError(t, err)
		require.Equal(t, ptr.To[int32](15), props.AnalyticsThreshold.EvaluationPeriodMinutes)

		// Omitted must stay nil so the API applies its default instead of receiving a value the user never set.
		props, err = spec(nil).ExtractAlertDefProperties(&GetResourceRefProperties{})
		require.NoError(t, err)
		require.Nil(t, props.AnalyticsThreshold.EvaluationPeriodMinutes)
	})

	for operator, want := range map[AnalyticsThresholdOperator]alerts.AnalyticsThresholdOperator{
		AnalyticsThresholdOperatorMoreThan:         alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_MORE_THAN_OR_UNSPECIFIED,
		AnalyticsThresholdOperatorLessThan:         alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_LESS_THAN,
		AnalyticsThresholdOperatorMoreThanOrEquals: alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_MORE_THAN_OR_EQUALS,
		AnalyticsThresholdOperatorLessThanOrEquals: alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_LESS_THAN_OR_EQUALS,
		AnalyticsThresholdOperatorEquals:           alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_EQUALS,
		AnalyticsThresholdOperatorNotEquals:        alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_NOT_EQUALS,
	} {
		t.Run("operator "+string(operator), func(t *testing.T) {
			props, err := analyticsAlertSpec(AlertTypeDefinition{AnalyticsThreshold: &AnalyticsThreshold{
				DataprimeQuery:   DataprimeQuery{Query: "source logs | count into c"},
				TimeframeMinutes: 30,
				Operator:         ptr.To(operator),
				Rules:            []AnalyticsThresholdRule{{Condition: AnalyticsThresholdRuleCondition{Threshold: resource.MustParse("1")}}},
			}}).ExtractAlertDefProperties(&GetResourceRefProperties{})
			require.NoError(t, err)
			require.Equal(t, want, props.AnalyticsThreshold.GetOperator())
		})
	}
}

func newRefResource(kind, name, id string) *unstructured.Unstructured {
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(schema.GroupVersionKind{Group: utils.CoralogixAPIGroup, Version: utils.V1alpha1APIVersion, Kind: kind})
	u.SetName(name)
	u.SetNamespace("default")
	if id != "" {
		_ = unstructured.SetNestedField(u.Object, id, "status", "id")
	}
	return u
}

func TestExtractAlertDefPropertiesCaseSettings(t *testing.T) {
	config.InitClient(fake.NewClientBuilder().WithObjects(
		newRefResource(utils.ConnectorKind, "cases-connector", "connector-from-ref"),
		newRefResource(utils.PresetKind, "cases-preset", "preset-from-ref"),
		newRefResource(utils.ConnectorKind, "unsynced-connector", ""),
	).Build())
	refProperties := &GetResourceRefProperties{Ctx: context.Background(), Namespace: "default"}
	backendRef := func(id string) NCRef { return NCRef{BackendRef: &NCBackendRef{ID: id}} }
	resourceRef := func(name string) NCRef { return NCRef{ResourceRef: &ResourceRef{Name: name}} }

	for _, tc := range []struct {
		name         string
		caseSettings *AlertCaseSettings
		want         *alerts.AlertDefCaseSettings
		wantErr      string
	}{
		{
			name: "omitted is not sent",
		},
		{
			name:         "empty object is sent empty",
			caseSettings: &AlertCaseSettings{},
			want:         &alerts.AlertDefCaseSettings{},
		},
		{
			name: "explicit empty lists are kept",
			caseSettings: &AlertCaseSettings{
				EnrichmentQueries: []CaseEnrichmentQuery{},
				Destinations:      []CaseDestination{},
			},
			want: &alerts.AlertDefCaseSettings{
				EnrichmentQueries: []alerts.AlertDefCaseEnrichmentQuery{},
				Destinations:      []alerts.AlertDefCaseDestination{},
			},
		},
		{
			name:         "auto-resolve enabled",
			caseSettings: &AlertCaseSettings{AutoResolveMode: ptr.To(CaseAutoResolveModeEnabled)},
			want: &alerts.AlertDefCaseSettings{
				AutoResolveMode: alerts.ALERTDEFCASEAUTORESOLVEMODE_ALERT_DEF_CASE_AUTO_RESOLVE_MODE_ENABLED.Ptr(),
			},
		},
		{
			name: "full with backend refs",
			caseSettings: &AlertCaseSettings{
				AutoResolveMode: ptr.To(CaseAutoResolveModeDisabled),
				EnrichmentQueries: []CaseEnrichmentQuery{
					{Query: "source logs | limit 1", Type: ptr.To(CaseEnrichmentQueryTypeDataprime)},
				},
				Destinations: []CaseDestination{
					{Connector: backendRef("connector-1"), Preset: ptr.To(backendRef("preset-1")), Condition: "true"},
					{
						Connector: backendRef("connector-2"), Condition: "caseMetadata.notificationReason == 'caseResolved'",
						ConnectorConfigOverrides: []ConfigField{{FieldName: "channel", Template: "cases-resolved"}},
					},
				},
			},
			want: &alerts.AlertDefCaseSettings{
				AutoResolveMode: alerts.ALERTDEFCASEAUTORESOLVEMODE_ALERT_DEF_CASE_AUTO_RESOLVE_MODE_DISABLED.Ptr(),
				EnrichmentQueries: []alerts.AlertDefCaseEnrichmentQuery{
					{Query: "source logs | limit 1", Type: alerts.ALERTDEFCASEENRICHMENTQUERYTYPE_ALERT_DEF_CASE_ENRICHMENT_QUERY_TYPE_DATAPRIME.Ptr()},
				},
				Destinations: []alerts.AlertDefCaseDestination{
					{ConnectorId: "connector-1", PresetId: ptr.To("preset-1"), Condition: "true"},
					{
						ConnectorId: "connector-2", Condition: "caseMetadata.notificationReason == 'caseResolved'",
						ConnectorConfigOverrides: []alerts.V3ConnectorConfigField{{FieldName: ptr.To("channel"), Template: ptr.To("cases-resolved")}},
					},
				},
			},
		},
		{
			name: "query type is left unset when omitted",
			caseSettings: &AlertCaseSettings{
				EnrichmentQueries: []CaseEnrichmentQuery{{Query: "source logs | limit 1"}},
			},
			want: &alerts.AlertDefCaseSettings{
				EnrichmentQueries: []alerts.AlertDefCaseEnrichmentQuery{{Query: "source logs | limit 1"}},
			},
		},
		{
			name: "resource refs are resolved to IDs",
			caseSettings: &AlertCaseSettings{
				Destinations: []CaseDestination{
					{Connector: resourceRef("cases-connector"), Preset: ptr.To(resourceRef("cases-preset")), Condition: "true"},
				},
			},
			want: &alerts.AlertDefCaseSettings{
				Destinations: []alerts.AlertDefCaseDestination{
					{ConnectorId: "connector-from-ref", PresetId: ptr.To("preset-from-ref"), Condition: "true"},
				},
			},
		},
		{
			name: "missing connector resource fails",
			caseSettings: &AlertCaseSettings{
				Destinations: []CaseDestination{{Connector: resourceRef("missing-connector"), Condition: "true"}},
			},
			wantErr: "failed to expand case settings: failed to expand case destination connector ID",
		},
		{
			name: "connector without an ID fails",
			caseSettings: &AlertCaseSettings{
				Destinations: []CaseDestination{{Connector: resourceRef("unsynced-connector"), Condition: "true"}},
			},
			wantErr: "does not have an ID populated",
		},
		{
			name: "missing preset resource fails",
			caseSettings: &AlertCaseSettings{
				Destinations: []CaseDestination{
					{Connector: backendRef("connector-1"), Preset: ptr.To(resourceRef("missing-preset")), Condition: "true"},
				},
			},
			wantErr: "failed to expand case destination preset ID",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := analyticsAlertSpec(AlertTypeDefinition{LogsImmediate: &LogsImmediate{}})
			spec.GroupByKeys = nil
			spec.CaseSettings = tc.caseSettings
			props, err := spec.ExtractAlertDefProperties(refProperties)
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, props.CaseSettings)
		})
	}
}

func TestExtractAlertDefPropertiesCaseSettingsOverrides(t *testing.T) {
	const (
		p2 = alerts.ALERTDEFCASEPRIORITY_ALERT_DEF_CASE_PRIORITY_P2
		p3 = alerts.ALERTDEFCASEPRIORITY_ALERT_DEF_CASE_PRIORITY_P3
		p5 = alerts.ALERTDEFCASEPRIORITY_ALERT_DEF_CASE_PRIORITY_P5
	)

	for _, tc := range []struct {
		name      string
		overrides *CaseSettingsOverrides
		want      *alerts.AlertDefCaseSettingsOverrides
	}{
		{
			name: "omitted keeps the company settings",
		},
		{
			name:      "empty overrides are sent as an empty object",
			overrides: &CaseSettingsOverrides{},
			want:      &alerts.AlertDefCaseSettingsOverrides{},
		},
		{
			name:      "kpi without thresholds is sent so that all KPI timers are off",
			overrides: &CaseSettingsOverrides{Kpi: &CaseKpis{}},
			want:      &alerts.AlertDefCaseSettingsOverrides{Kpi: &alerts.AlertDefCaseKpis{}},
		},
		{
			name: "kpi thresholds",
			overrides: &CaseSettingsOverrides{Kpi: &CaseKpis{Thresholds: []CaseKpiThreshold{
				{Type: CaseKpiTypeTimeToAcknowledge, Priority: AlertPriorityP2, Threshold: "300s", Enabled: ptr.To(true)},
				{Type: CaseKpiTypeTimeToResolve, Priority: AlertPriorityP5, Threshold: "3600s"},
				{Type: CaseKpiTypeTimeToUpdate, Priority: AlertPriorityP3, Threshold: "60s", Enabled: ptr.To(false)},
			}}},
			want: &alerts.AlertDefCaseSettingsOverrides{Kpi: &alerts.AlertDefCaseKpis{Thresholds: []alerts.AlertDefCaseKpiThreshold{
				{Type: alerts.ALERTDEFCASEKPITYPE_ALERT_DEF_CASE_KPI_TYPE_TIME_TO_ACKNOWLEDGE, Priority: p2, Threshold: "300s", Enabled: ptr.To(true)},
				{Type: alerts.ALERTDEFCASEKPITYPE_ALERT_DEF_CASE_KPI_TYPE_TIME_TO_RESOLVE, Priority: p5, Threshold: "3600s"},
				{Type: alerts.ALERTDEFCASEKPITYPE_ALERT_DEF_CASE_KPI_TYPE_TIME_TO_UPDATE, Priority: p3, Threshold: "60s", Enabled: ptr.To(false)},
			}}},
		},
		{
			name:      "disabled priority escalation without rules",
			overrides: &CaseSettingsOverrides{PriorityEscalation: &CasePriorityEscalation{Enabled: false}},
			want: &alerts.AlertDefCaseSettingsOverrides{
				PriorityEscalation: &alerts.AlertDefCasePriorityEscalation{Enabled: false},
			},
		},
		{
			name: "priority escalation rules",
			overrides: &CaseSettingsOverrides{PriorityEscalation: &CasePriorityEscalation{
				Enabled: true,
				Rules: []CasePriorityEscalationRule{
					{FromPriority: AlertPriorityP3, ToPriority: AlertPriorityP2, Period: "36000s"},
					{FromPriority: AlertPriorityP5, ToPriority: AlertPriorityP3, Period: "60s"},
				},
			}},
			want: &alerts.AlertDefCaseSettingsOverrides{PriorityEscalation: &alerts.AlertDefCasePriorityEscalation{
				Enabled: true,
				Rules: []alerts.AlertDefCasePriorityEscalationRule{
					{FromPriority: p3, ToPriority: p2, Period: "36000s"},
					{FromPriority: p5, ToPriority: p3, Period: "60s"},
				},
			}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := analyticsAlertSpec(AlertTypeDefinition{LogsImmediate: &LogsImmediate{}})
			spec.GroupByKeys = nil
			spec.CaseSettings = &AlertCaseSettings{Overrides: tc.overrides}
			props, err := spec.ExtractAlertDefProperties(&GetResourceRefProperties{Ctx: context.Background(), Namespace: "default"})
			require.NoError(t, err)
			require.Equal(t, tc.want, props.CaseSettings.Overrides)
		})
	}
}

func TestExtractAlertDefPropertiesCaseSettingsForEveryAlertType(t *testing.T) {
	want := &alerts.AlertDefCaseSettings{
		AutoResolveMode: alerts.ALERTDEFCASEAUTORESOLVEMODE_ALERT_DEF_CASE_AUTO_RESOLVE_MODE_DISABLED.Ptr(),
	}

	for name, typeDefinition := range map[string]AlertTypeDefinition{
		"logsImmediate":             {LogsImmediate: &LogsImmediate{}},
		"logsThreshold":             {LogsThreshold: &LogsThreshold{}},
		"logsRatioThreshold":        {LogsRatioThreshold: &LogsRatioThreshold{}},
		"logsTimeRelativeThreshold": {LogsTimeRelativeThreshold: &LogsTimeRelativeThreshold{}},
		"metricThreshold":           {MetricThreshold: &MetricThreshold{}},
		"tracingThreshold":          {TracingThreshold: &TracingThreshold{}},
		"tracingImmediate":          {TracingImmediate: &TracingImmediate{}},
		"flow":                      {Flow: &Flow{}},
		"logsAnomaly":               {LogsAnomaly: &LogsAnomaly{}},
		"metricAnomaly":             {MetricAnomaly: &MetricAnomaly{}},
		"logsNewValue":              {LogsNewValue: &LogsNewValue{}},
		"logsUniqueCount":           {LogsUniqueCount: &LogsUniqueCount{MaxUniqueCountPerGroupByKey: ptr.To[uint64](10)}},
		"sloThreshold": {SloThreshold: &SloThreshold{
			SloDefinition: SloDefinition{SloRef: SloRef{BackendRef: &SloBackendRef{ID: ptr.To("slo-1")}}},
			ErrorBudget:   &ErrorBudget{},
		}},
		"analyticsResultCount": {AnalyticsResultCount: &AnalyticsResultCount{}},
		"analyticsThreshold":   {AnalyticsThreshold: &AnalyticsThreshold{}},
	} {
		t.Run(name, func(t *testing.T) {
			spec := analyticsAlertSpec(typeDefinition)
			spec.CaseSettings = &AlertCaseSettings{AutoResolveMode: ptr.To(CaseAutoResolveModeDisabled)}
			props, err := spec.ExtractAlertDefProperties(&GetResourceRefProperties{})
			require.NoError(t, err)
			require.Equal(t, want, props.CaseSettings)
		})
	}
}

func TestExpandAlertScheduleTimeZone(t *testing.T) {
	schedule := func(zone *IANATimeZone) *AlertSchedule {
		return &AlertSchedule{
			TimeZone: "UTC+02",
			ActiveOn: &ActiveOn{
				DayOfWeek: []DayOfWeek{DayOfWeekMonday},
				StartTime: ptr.To(TimeOfDay("08:30")),
				EndTime:   ptr.To(TimeOfDay("20:30")),
				TimeZone:  zone,
			},
		}
	}

	t.Run("an IANA time zone sends the window as it is and ignores the UTC offset", func(t *testing.T) {
		got := expandAlertSchedule(schedule(ptr.To(IANATimeZone("Europe/Berlin"))))
		require.Equal(t, "Europe/Berlin", got.GetTimeZone())
		require.Equal(t, []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED}, got.DayOfWeek)
		require.Equal(t, int32(8), got.StartTime.GetHours())
		require.Equal(t, int32(30), got.StartTime.GetMinutes())
		require.Equal(t, int32(20), got.EndTime.GetHours())
	})

	t.Run("without an IANA time zone the window moves from the UTC offset to UTC", func(t *testing.T) {
		got := expandAlertSchedule(schedule(nil))
		require.Nil(t, got.TimeZone)
		require.Equal(t, []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED}, got.DayOfWeek)
		require.Equal(t, int32(6), got.StartTime.GetHours())
		require.Equal(t, int32(18), got.EndTime.GetHours())
	})
}

// The days of the week move with the day that the start time falls on in UTC.
func TestExpandAlertScheduleDayShift(t *testing.T) {
	tests := []struct {
		name      string
		offset    TimeZone
		days      []DayOfWeek
		start     TimeOfDay
		wantDays  []alerts.DayOfWeek
		wantStart int32
	}{
		{name: "same day", offset: "UTC+02", days: []DayOfWeek{DayOfWeekMonday}, start: "08:30",
			wantDays: []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED}, wantStart: 6},
		{name: "previous day", offset: "UTC+02", days: []DayOfWeek{DayOfWeekMonday, DayOfWeekFriday}, start: "01:30",
			wantDays: []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_SUNDAY, alerts.DAYOFWEEK_DAY_OF_WEEK_THURSDAY}, wantStart: 23},
		{name: "previous day at midnight", offset: "UTC+02", days: []DayOfWeek{DayOfWeekMonday}, start: "00:00",
			wantDays: []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_SUNDAY}, wantStart: 22},
		{name: "next day", offset: "UTC-05", days: []DayOfWeek{DayOfWeekSunday, DayOfWeekFriday}, start: "22:00",
			wantDays: []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED, alerts.DAYOFWEEK_DAY_OF_WEEK_SATURDAY}, wantStart: 3},
		{name: "UTC midnight stays on the day", offset: "UTC+02", days: []DayOfWeek{DayOfWeekMonday}, start: "02:00",
			wantDays: []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED}, wantStart: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := expandAlertSchedule(&AlertSchedule{
				TimeZone: tt.offset,
				ActiveOn: &ActiveOn{DayOfWeek: tt.days, StartTime: ptr.To(tt.start), EndTime: ptr.To(TimeOfDay("23:59"))},
			})
			require.Equal(t, tt.wantDays, got.DayOfWeek)
			require.Equal(t, tt.wantStart, got.StartTime.GetHours())
		})
	}
}

func TestExpandNotificationGroupRouterMode(t *testing.T) {
	tests := []struct {
		name   string
		mode   NotificationRouterMode
		wantID string
	}{
		{name: "omitted mode sends to the default router", wantID: "router_default"},
		{name: "default mode sends to the default router", mode: NotificationRouterModeDefault, wantID: "router_default"},
		{name: "routingLabels mode matches Global Routers by routing labels", mode: NotificationRouterModeRoutingLabels, wantID: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			group, err := expandNotificationGroup(&NotificationGroup{
				Router: &NotificationRouter{NotifyOn: NotifyOnTriggeredAndResolved, Mode: tt.mode},
			}, &GetResourceRefProperties{})
			require.NoError(t, err)
			require.NotNil(t, group.Router)
			require.NotNil(t, group.Router.Id)
			require.Equal(t, tt.wantID, *group.Router.Id)
			require.Equal(t, alerts.NOTIFYON_NOTIFY_ON_TRIGGERED_AND_RESOLVED, *group.Router.NotifyOn)
		})
	}
}
