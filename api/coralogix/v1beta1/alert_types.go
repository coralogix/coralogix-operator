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

package v1beta1

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oapicxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	alerts "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
	slos "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/slos_service"

	"github.com/coralogix/coralogix-operator/v2/internal/config"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.printableStatus"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
// Alert is the Schema for the Alerts API.
//
// Note that this is only for the latest version of the Alerts API. If your account has been created before March 2025, make sure that your account has been migrated before using advanced features of alerts.
//
// **Added in v0.4.0**
type Alert struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AlertSpec   `json:"spec,omitempty"`
	Status AlertStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// AlertList contains a list of Alert.
type AlertList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Alert `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Alert{}, &AlertList{})
}

var (
	AlertPriorityToOpenAPIPriority = map[AlertPriority]alerts.AlertDefPriority{
		AlertPriorityP1: alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P1,
		AlertPriorityP2: alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P2,
		AlertPriorityP3: alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P3,
		AlertPriorityP4: alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P4,
		AlertPriorityP5: alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P5_OR_UNSPECIFIED,
	}
	LogSeverityToOpenAPISeverity = map[LogSeverity]alerts.LogSeverity{
		LogSeverityDebug:    alerts.LOGSEVERITY_LOG_SEVERITY_DEBUG,
		LogSeverityInfo:     alerts.LOGSEVERITY_LOG_SEVERITY_INFO,
		LogSeverityWarning:  alerts.LOGSEVERITY_LOG_SEVERITY_WARNING,
		LogSeverityError:    alerts.LOGSEVERITY_LOG_SEVERITY_ERROR,
		LogSeverityCritical: alerts.LOGSEVERITY_LOG_SEVERITY_CRITICAL,
		LogSeverityVerbose:  alerts.LOGSEVERITY_LOG_SEVERITY_VERBOSE_UNSPECIFIED,
	}
	LogsFiltersOperationToOpenAPIOperation = map[LogFilterOperationType]alerts.LogFilterOperationType{
		LogFilterOperationTypeIs:         alerts.LOGFILTEROPERATIONTYPE_LOG_FILTER_OPERATION_TYPE_IS_OR_UNSPECIFIED,
		LogFilterOperationTypeIncludes:   alerts.LOGFILTEROPERATIONTYPE_LOG_FILTER_OPERATION_TYPE_INCLUDES,
		LogFilterOperationTypeEndWith:    alerts.LOGFILTEROPERATIONTYPE_LOG_FILTER_OPERATION_TYPE_ENDS_WITH,
		LogFilterOperationTypeStartsWith: alerts.LOGFILTEROPERATIONTYPE_LOG_FILTER_OPERATION_TYPE_STARTS_WITH,
	}
	DaysOfWeekToOpenAPIDayOfWeek = map[DayOfWeek]alerts.DayOfWeek{
		DayOfWeekSunday:    alerts.DAYOFWEEK_DAY_OF_WEEK_SUNDAY,
		DayOfWeekMonday:    alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED,
		DayOfWeekTuesday:   alerts.DAYOFWEEK_DAY_OF_WEEK_TUESDAY,
		DayOfWeekWednesday: alerts.DAYOFWEEK_DAY_OF_WEEK_WEDNESDAY,
		DayOfWeekThursday:  alerts.DAYOFWEEK_DAY_OF_WEEK_THURSDAY,
		DayOfWeekFriday:    alerts.DAYOFWEEK_DAY_OF_WEEK_FRIDAY,
		DayOfWeekSaturday:  alerts.DAYOFWEEK_DAY_OF_WEEK_SATURDAY,
	}
	NotifyOnToOpenAPINotifyOn = map[NotifyOn]alerts.NotifyOn{
		NotifyOnTriggeredOnly:        alerts.NOTIFYON_NOTIFY_ON_TRIGGERED_ONLY_UNSPECIFIED,
		NotifyOnTriggeredAndResolved: alerts.NOTIFYON_NOTIFY_ON_TRIGGERED_AND_RESOLVED,
	}
	AutoRetireTimeframeToOpenAPIAutoRetireTimeframe = map[AutoRetireTimeframe]alerts.V3AutoRetireTimeframe{
		AutoRetireTimeframeNeverOrUnspecified: alerts.V3AUTORETIRETIMEFRAME_AUTO_RETIRE_TIMEFRAME_NEVER_OR_UNSPECIFIED,
		AutoRetireTimeframe5M:                 alerts.V3AUTORETIRETIMEFRAME_AUTO_RETIRE_TIMEFRAME_MINUTES_5,
		AutoRetireTimeframe10M:                alerts.V3AUTORETIRETIMEFRAME_AUTO_RETIRE_TIMEFRAME_MINUTES_10,
		AutoRetireTimeframe1H:                 alerts.V3AUTORETIRETIMEFRAME_AUTO_RETIRE_TIMEFRAME_HOUR_1,
		AutoRetireTimeframe2H:                 alerts.V3AUTORETIRETIMEFRAME_AUTO_RETIRE_TIMEFRAME_HOURS_2,
		AutoRetireTimeframe6H:                 alerts.V3AUTORETIRETIMEFRAME_AUTO_RETIRE_TIMEFRAME_HOURS_6,
		AutoRetireTimeframe12H:                alerts.V3AUTORETIRETIMEFRAME_AUTO_RETIRE_TIMEFRAME_HOURS_12,
		AutoRetireTimeframe24H:                alerts.V3AUTORETIRETIMEFRAME_AUTO_RETIRE_TIMEFRAME_HOURS_24,
	}
	LogsTimeWindowToOpenAPI = map[LogsTimeWindowValue]alerts.LogsTimeWindowValue{
		LogsTimeWindow5Minutes:  alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_MINUTES_5_OR_UNSPECIFIED,
		LogsTimeWindow10Minutes: alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_MINUTES_10,
		LogsTimeWindow15Minutes: alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_MINUTES_15,
		LogsTimeWindow20Minutes: alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_MINUTES_20,
		LogsTimeWindow30Minutes: alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_MINUTES_30,
		LogsTimeWindowHour:      alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_HOUR_1,
		LogsTimeWindow2Hours:    alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_HOURS_2,
		LogsTimeWindow4Hours:    alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_HOURS_4,
		LogsTimeWindow6Hours:    alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_HOURS_6,
		LogsTimeWindow12Hours:   alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_HOURS_12,
		LogsTimeWindow24Hours:   alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_HOURS_24,
		LogsTimeWindow36Hours:   alerts.LOGSTIMEWINDOWVALUE_LOGS_TIME_WINDOW_VALUE_HOURS_36,
	}
	LogsThresholdConditionTypeToOpenAPI = map[LogsThresholdConditionType]alerts.LogsThresholdConditionType{
		LogsThresholdConditionTypeMoreThan:  alerts.LOGSTHRESHOLDCONDITIONTYPE_LOGS_THRESHOLD_CONDITION_TYPE_MORE_THAN_OR_UNSPECIFIED,
		LogsThresholdConditionTypeLessThan:  alerts.LOGSTHRESHOLDCONDITIONTYPE_LOGS_THRESHOLD_CONDITION_TYPE_LESS_THAN,
		LogsThresholdConditionTypeEquals:    alerts.LOGSTHRESHOLDCONDITIONTYPE_LOGS_THRESHOLD_CONDITION_TYPE_EQUALS,
		LogsThresholdConditionTypeNotEquals: alerts.LOGSTHRESHOLDCONDITIONTYPE_LOGS_THRESHOLD_CONDITION_TYPE_NOT_EQUALS,
	}
	LogsRatioTimeWindowToOpenAPI = map[LogsRatioTimeWindowValue]alerts.LogsRatioTimeWindowValue{
		LogsRatioTimeWindowMinutes5:  alerts.LOGSRATIOTIMEWINDOWVALUE_LOGS_RATIO_TIME_WINDOW_VALUE_MINUTES_5_OR_UNSPECIFIED,
		LogsRatioTimeWindowMinutes10: alerts.LOGSRATIOTIMEWINDOWVALUE_LOGS_RATIO_TIME_WINDOW_VALUE_MINUTES_10,
		LogsRatioTimeWindowMinutes15: alerts.LOGSRATIOTIMEWINDOWVALUE_LOGS_RATIO_TIME_WINDOW_VALUE_MINUTES_15,
		LogsRatioTimeWindowMinutes30: alerts.LOGSRATIOTIMEWINDOWVALUE_LOGS_RATIO_TIME_WINDOW_VALUE_MINUTES_30,
		LogsRatioTimeWindow1Hour:     alerts.LOGSRATIOTIMEWINDOWVALUE_LOGS_RATIO_TIME_WINDOW_VALUE_HOUR_1,
		LogsRatioTimeWindowHours2:    alerts.LOGSRATIOTIMEWINDOWVALUE_LOGS_RATIO_TIME_WINDOW_VALUE_HOURS_2,
		LogsRatioTimeWindowHours4:    alerts.LOGSRATIOTIMEWINDOWVALUE_LOGS_RATIO_TIME_WINDOW_VALUE_HOURS_4,
		LogsRatioTimeWindowHours6:    alerts.LOGSRATIOTIMEWINDOWVALUE_LOGS_RATIO_TIME_WINDOW_VALUE_HOURS_6,
		LogsRatioTimeWindowHours12:   alerts.LOGSRATIOTIMEWINDOWVALUE_LOGS_RATIO_TIME_WINDOW_VALUE_HOURS_12,
		LogsRatioTimeWindowHours24:   alerts.LOGSRATIOTIMEWINDOWVALUE_LOGS_RATIO_TIME_WINDOW_VALUE_HOURS_24,
		LogsRatioTimeWindowHours36:   alerts.LOGSRATIOTIMEWINDOWVALUE_LOGS_RATIO_TIME_WINDOW_VALUE_HOURS_36,
	}
	LogsRatioConditionTypeToOpenAPI = map[LogsRatioConditionType]alerts.LogsRatioConditionType{
		LogsRatioConditionTypeMoreThan: alerts.LOGSRATIOCONDITIONTYPE_LOGS_RATIO_CONDITION_TYPE_MORE_THAN_OR_UNSPECIFIED,
		LogsRatioConditionTypeLessThan: alerts.LOGSRATIOCONDITIONTYPE_LOGS_RATIO_CONDITION_TYPE_LESS_THAN,
	}
	LogsRatioGroupByForToOpenAPI = map[LogsRatioGroupByFor]alerts.LogsRatioGroupByFor{
		LogsRatioGroupByForBoth:            alerts.LOGSRATIOGROUPBYFOR_LOGS_RATIO_GROUP_BY_FOR_BOTH_OR_UNSPECIFIED,
		LogsRatioGroupByForNumeratorOnly:   alerts.LOGSRATIOGROUPBYFOR_LOGS_RATIO_GROUP_BY_FOR_NUMERATOR_ONLY,
		LogsRatioGroupByForDenominatorOnly: alerts.LOGSRATIOGROUPBYFOR_LOGS_RATIO_GROUP_BY_FOR_DENUMERATOR_ONLY,
	}
	LogsTimeRelativeComparedToOpenAPI = map[LogsTimeRelativeComparedTo]alerts.LogsTimeRelativeComparedTo{
		LogsTimeRelativeComparedToPreviousHour:      alerts.LOGSTIMERELATIVECOMPAREDTO_LOGS_TIME_RELATIVE_COMPARED_TO_PREVIOUS_HOUR_OR_UNSPECIFIED,
		LogsTimeRelativeComparedToSameHourYesterday: alerts.LOGSTIMERELATIVECOMPAREDTO_LOGS_TIME_RELATIVE_COMPARED_TO_SAME_HOUR_YESTERDAY,
		LogsTimeRelativeComparedToSameHourLastWeek:  alerts.LOGSTIMERELATIVECOMPAREDTO_LOGS_TIME_RELATIVE_COMPARED_TO_SAME_HOUR_LAST_WEEK,
		LogsTimeRelativeComparedToYesterday:         alerts.LOGSTIMERELATIVECOMPAREDTO_LOGS_TIME_RELATIVE_COMPARED_TO_YESTERDAY,
		LogsTimeRelativeComparedToSameDayLastWeek:   alerts.LOGSTIMERELATIVECOMPAREDTO_LOGS_TIME_RELATIVE_COMPARED_TO_SAME_DAY_LAST_WEEK,
		LogsTimeRelativeComparedToSameDayLastMonth:  alerts.LOGSTIMERELATIVECOMPAREDTO_LOGS_TIME_RELATIVE_COMPARED_TO_SAME_DAY_LAST_MONTH,
	}
	LogsTimeRelativeConditionTypeToOpenAPI = map[LogsTimeRelativeConditionType]alerts.LogsTimeRelativeConditionType{
		LogsTimeRelativeConditionTypeMoreThan: alerts.LOGSTIMERELATIVECONDITIONTYPE_LOGS_TIME_RELATIVE_CONDITION_TYPE_MORE_THAN_OR_UNSPECIFIED,
		LogsTimeRelativeConditionTypeLessThan: alerts.LOGSTIMERELATIVECONDITIONTYPE_LOGS_TIME_RELATIVE_CONDITION_TYPE_LESS_THAN,
	}
	MetricThresholdConditionTypeToOpenAPI = map[MetricThresholdConditionType]alerts.MetricThresholdConditionType{
		MetricThresholdConditionTypeMoreThan:         alerts.METRICTHRESHOLDCONDITIONTYPE_METRIC_THRESHOLD_CONDITION_TYPE_MORE_THAN_OR_UNSPECIFIED,
		MetricThresholdConditionTypeLessThan:         alerts.METRICTHRESHOLDCONDITIONTYPE_METRIC_THRESHOLD_CONDITION_TYPE_LESS_THAN,
		MetricThresholdConditionTypeMoreThanOrEquals: alerts.METRICTHRESHOLDCONDITIONTYPE_METRIC_THRESHOLD_CONDITION_TYPE_MORE_THAN_OR_EQUALS,
		MetricThresholdConditionTypeLessThanOrEquals: alerts.METRICTHRESHOLDCONDITIONTYPE_METRIC_THRESHOLD_CONDITION_TYPE_LESS_THAN_OR_EQUALS,
		MetricThresholdConditionTypeEquals:           alerts.METRICTHRESHOLDCONDITIONTYPE_METRIC_THRESHOLD_CONDITION_TYPE_EQUALS,
		MetricThresholdConditionTypeNotEquals:        alerts.METRICTHRESHOLDCONDITIONTYPE_METRIC_THRESHOLD_CONDITION_TYPE_NOT_EQUALS,
	}
	AnalyticsThresholdOperatorToOpenAPI = map[AnalyticsThresholdOperator]alerts.AnalyticsThresholdOperator{
		AnalyticsThresholdOperatorMoreThan:         alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_MORE_THAN_OR_UNSPECIFIED,
		AnalyticsThresholdOperatorLessThan:         alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_LESS_THAN,
		AnalyticsThresholdOperatorMoreThanOrEquals: alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_MORE_THAN_OR_EQUALS,
		AnalyticsThresholdOperatorLessThanOrEquals: alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_LESS_THAN_OR_EQUALS,
		AnalyticsThresholdOperatorEquals:           alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_EQUALS,
		AnalyticsThresholdOperatorNotEquals:        alerts.ANALYTICSTHRESHOLDOPERATOR_ANALYTICS_THRESHOLD_OPERATOR_NOT_EQUALS,
	}
	MetricTimeWindowToOpenAPI = map[MetricTimeWindowSpecificValue]alerts.MetricTimeWindowValue{
		MetricTimeWindowValue1Minute:   alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_MINUTES_1_OR_UNSPECIFIED,
		MetricTimeWindowValue5Minutes:  alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_MINUTES_5,
		MetricTimeWindowValue10Minutes: alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_MINUTES_10,
		MetricTimeWindowValue15Minutes: alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_MINUTES_15,
		MetricTimeWindowValue20Minutes: alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_MINUTES_20,
		MetricTimeWindowValue30Minutes: alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_MINUTES_30,
		MetricTimeWindowValue1Hour:     alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_HOUR_1,
		MetricTimeWindowValue2Hours:    alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_HOURS_2,
		MetricTimeWindowValue4Hours:    alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_HOURS_4,
		MetricTimeWindowValue6Hours:    alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_HOURS_6,
		MetricTimeWindowValue12Hours:   alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_HOURS_12,
		MetricTimeWindowValue24Hours:   alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_HOURS_24,
		MetricTimeWindowValue36Hours:   alerts.METRICTIMEWINDOWVALUE_METRIC_TIME_WINDOW_VALUE_HOURS_36,
	}
	TracingTimeWindowSpecificValueToOpenAPI = map[TracingTimeWindowSpecificValue]alerts.TracingTimeWindowValue{
		TracingTimeWindowValue5Minutes:  alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_MINUTES_5_OR_UNSPECIFIED,
		TracingTimeWindowValue10Minutes: alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_MINUTES_10,
		TracingTimeWindowValue15Minutes: alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_MINUTES_15,
		TracingTimeWindowValue20Minutes: alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_MINUTES_20,
		TracingTimeWindowValue30Minutes: alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_MINUTES_30,
		TracingTimeWindowValue1Hour:     alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_HOUR_1,
		TracingTimeWindowValue2Hours:    alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_HOURS_2,
		TracingTimeWindowValue4Hours:    alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_HOURS_4,
		TracingTimeWindowValue6Hours:    alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_HOURS_6,
		TracingTimeWindowValue12Hours:   alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_HOURS_12,
		TracingTimeWindowValue24Hours:   alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_HOURS_24,
		TracingTimeWindowValue36Hours:   alerts.TRACINGTIMEWINDOWVALUE_TRACING_TIME_WINDOW_VALUE_HOURS_36,
	}
	TracingFilterOperationTypeToOpenAPI = map[TracingFilterOperationType]alerts.TracingFilterOperationType{
		TracingFilterOperationTypeIs:         alerts.TRACINGFILTEROPERATIONTYPE_TRACING_FILTER_OPERATION_TYPE_IS_OR_UNSPECIFIED,
		TracingFilterOperationTypeIncludes:   alerts.TRACINGFILTEROPERATIONTYPE_TRACING_FILTER_OPERATION_TYPE_INCLUDES,
		TracingFilterOperationTypeEndsWith:   alerts.TRACINGFILTEROPERATIONTYPE_TRACING_FILTER_OPERATION_TYPE_ENDS_WITH,
		TracingFilterOperationTypeStartsWith: alerts.TRACINGFILTEROPERATIONTYPE_TRACING_FILTER_OPERATION_TYPE_STARTS_WITH,
		TracingFilterOperationTypeIsNot:      alerts.TRACINGFILTEROPERATIONTYPE_TRACING_FILTER_OPERATION_TYPE_IS_NOT,
	}
	TimeframeTypeToOpenAPI = map[FlowTimeframeType]alerts.TimeframeType{
		TimeframeTypeUnspecified: alerts.TIMEFRAMETYPE_TIMEFRAME_TYPE_UNSPECIFIED,
		TimeframeTypeUpTo:        alerts.TIMEFRAMETYPE_TIMEFRAME_TYPE_UP_TO,
	}
	FlowStageGroupAlertsOpToOpenAPI = map[FlowStageGroupAlertsOp]alerts.AlertsOp{
		FlowStageGroupAlertsOpAnd: alerts.ALERTSOP_ALERTS_OP_AND_OR_UNSPECIFIED,
		FlowStageGroupAlertsOpOr:  alerts.ALERTSOP_ALERTS_OP_OR,
	}
	FlowStageGroupNextOpToOpenAPI = map[FlowStageGroupAlertsOp]alerts.NextOp{
		FlowStageGroupAlertsOpAnd: alerts.NEXTOP_NEXT_OP_AND_OR_UNSPECIFIED,
		FlowStageGroupAlertsOpOr:  alerts.NEXTOP_NEXT_OP_OR,
	}
	MetricAnomalyConditionTypeToOpenAPI = map[MetricAnomalyConditionType]alerts.MetricAnomalyConditionType{
		MetricAnomalyConditionTypeMoreThanUsual: alerts.METRICANOMALYCONDITIONTYPE_METRIC_ANOMALY_CONDITION_TYPE_MORE_THAN_USUAL_OR_UNSPECIFIED,
		MetricAnomalyConditionTypeLessThanUsual: alerts.METRICANOMALYCONDITIONTYPE_METRIC_ANOMALY_CONDITION_TYPE_LESS_THAN_USUAL,
	}
	LogsAnomalyConditionTypeToOpenAPI = map[LogsAnomalyConditionType]alerts.LogsAnomalyConditionType{
		LogsAnomalyConditionTypeMoreThanUsual: alerts.LOGSANOMALYCONDITIONTYPE_LOGS_ANOMALY_CONDITION_TYPE_MORE_THAN_USUAL_OR_UNSPECIFIED,
	}
	TracingThresholdConditionTypeToOpenAPI = map[TracingThresholdConditionType]alerts.TracingThresholdConditionType{
		TracingThresholdConditionTypeMoreThan: alerts.TRACINGTHRESHOLDCONDITIONTYPE_TRACING_THRESHOLD_CONDITION_TYPE_MORE_THAN_OR_UNSPECIFIED,
	}
	LogsNewValueTimeWindowValueToOpenAPI = map[LogsNewValueTimeWindowSpecificValue]alerts.LogsNewValueTimeWindowValue{
		LogsNewValueTimeWindowValue12Hours: alerts.LOGSNEWVALUETIMEWINDOWVALUE_LOGS_NEW_VALUE_TIME_WINDOW_VALUE_HOURS_12_OR_UNSPECIFIED,
		LogsNewValueTimeWindowValue24Hours: alerts.LOGSNEWVALUETIMEWINDOWVALUE_LOGS_NEW_VALUE_TIME_WINDOW_VALUE_HOURS_24,
		LogsNewValueTimeWindowValue48Hours: alerts.LOGSNEWVALUETIMEWINDOWVALUE_LOGS_NEW_VALUE_TIME_WINDOW_VALUE_HOURS_48,
		LogsNewValueTimeWindowValue72Hours: alerts.LOGSNEWVALUETIMEWINDOWVALUE_LOGS_NEW_VALUE_TIME_WINDOW_VALUE_HOURS_72,
		LogsNewValueTimeWindowValue1Week:   alerts.LOGSNEWVALUETIMEWINDOWVALUE_LOGS_NEW_VALUE_TIME_WINDOW_VALUE_WEEK_1,
		LogsNewValueTimeWindowValue1Month:  alerts.LOGSNEWVALUETIMEWINDOWVALUE_LOGS_NEW_VALUE_TIME_WINDOW_VALUE_MONTH_1,
		LogsNewValueTimeWindowValue2Months: alerts.LOGSNEWVALUETIMEWINDOWVALUE_LOGS_NEW_VALUE_TIME_WINDOW_VALUE_MONTHS_2,
		LogsNewValueTimeWindowValue3Months: alerts.LOGSNEWVALUETIMEWINDOWVALUE_LOGS_NEW_VALUE_TIME_WINDOW_VALUE_MONTHS_3,
	}
	LogsUniqueCountTimeWindowValueToOpenAPI = map[LogsUniqueCountTimeWindowSpecificValue]alerts.LogsUniqueValueTimeWindowValue{
		LogsUniqueCountTimeWindowValue1Minute:   alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_MINUTE_1_OR_UNSPECIFIED,
		LogsUniqueCountTimeWindowValue5Minutes:  alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_MINUTES_5,
		LogsUniqueCountTimeWindowValue10Minutes: alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_MINUTES_10,
		LogsUniqueCountTimeWindowValue15Minutes: alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_MINUTES_15,
		LogsUniqueCountTimeWindowValue20Minutes: alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_MINUTES_20,
		LogsUniqueCountTimeWindowValue30Minutes: alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_MINUTES_30,
		LogsUniqueCountTimeWindowValue1Hour:     alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_HOURS_1,
		LogsUniqueCountTimeWindowValue2Hours:    alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_HOURS_2,
		LogsUniqueCountTimeWindowValue4Hours:    alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_HOURS_4,
		LogsUniqueCountTimeWindowValue6Hours:    alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_HOURS_6,
		LogsUniqueCountTimeWindowValue12Hours:   alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_HOURS_12,
		LogsUniqueCountTimeWindowValue24Hours:   alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_HOURS_24,
		LogsUniqueCountTimeWindowValue36Hours:   alerts.LOGSUNIQUEVALUETIMEWINDOWVALUE_LOGS_UNIQUE_VALUE_TIME_WINDOW_VALUE_HOURS_36,
	}
	NoDataPolicyStateToOpenAPI = map[NoDataPolicyState]alerts.NoDataPolicyState{
		NoDataPolicyStateOk:       alerts.NODATAPOLICYSTATE_NO_DATA_POLICY_STATE_OK,
		NoDataPolicyStateAlerting: alerts.NODATAPOLICYSTATE_NO_DATA_POLICY_STATE_ALERTING,
		NoDataPolicyStateKeepLast: alerts.NODATAPOLICYSTATE_NO_DATA_POLICY_STATE_KEEP_LAST,
		NoDataPolicyStateNoData:   alerts.NODATAPOLICYSTATE_NO_DATA_POLICY_STATE_NO_DATA,
	}
	CaseAutoResolveModeToOpenAPI = map[CaseAutoResolveMode]alerts.AlertDefCaseAutoResolveMode{
		CaseAutoResolveModeEnabled:  alerts.ALERTDEFCASEAUTORESOLVEMODE_ALERT_DEF_CASE_AUTO_RESOLVE_MODE_ENABLED,
		CaseAutoResolveModeDisabled: alerts.ALERTDEFCASEAUTORESOLVEMODE_ALERT_DEF_CASE_AUTO_RESOLVE_MODE_DISABLED,
	}
	CaseEnrichmentQueryTypeToOpenAPI = map[CaseEnrichmentQueryType]alerts.AlertDefCaseEnrichmentQueryType{
		CaseEnrichmentQueryTypeDataprime: alerts.ALERTDEFCASEENRICHMENTQUERYTYPE_ALERT_DEF_CASE_ENRICHMENT_QUERY_TYPE_DATAPRIME,
	}
	CaseKpiTypeToOpenAPI = map[CaseKpiType]alerts.AlertDefCaseKpiType{
		CaseKpiTypeTimeToAcknowledge: alerts.ALERTDEFCASEKPITYPE_ALERT_DEF_CASE_KPI_TYPE_TIME_TO_ACKNOWLEDGE,
		CaseKpiTypeTimeToResolve:     alerts.ALERTDEFCASEKPITYPE_ALERT_DEF_CASE_KPI_TYPE_TIME_TO_RESOLVE,
		CaseKpiTypeTimeToUpdate:      alerts.ALERTDEFCASEKPITYPE_ALERT_DEF_CASE_KPI_TYPE_TIME_TO_UPDATE,
	}
	// Case priorities are a separate API enum from alert priorities: P5 is an explicit value here.
	AlertPriorityToOpenAPICasePriority = map[AlertPriority]alerts.AlertDefCasePriority{
		AlertPriorityP1: alerts.ALERTDEFCASEPRIORITY_ALERT_DEF_CASE_PRIORITY_P1,
		AlertPriorityP2: alerts.ALERTDEFCASEPRIORITY_ALERT_DEF_CASE_PRIORITY_P2,
		AlertPriorityP3: alerts.ALERTDEFCASEPRIORITY_ALERT_DEF_CASE_PRIORITY_P3,
		AlertPriorityP4: alerts.ALERTDEFCASEPRIORITY_ALERT_DEF_CASE_PRIORITY_P4,
		AlertPriorityP5: alerts.ALERTDEFCASEPRIORITY_ALERT_DEF_CASE_PRIORITY_P5,
	}
)

// AlertSpec defines the desired state of a Coralogix Alert. For more info check - https://coralogix.com/docs/getting-started-with-coralogix-alerts/.
// +kubebuilder:validation:XValidation:rule="!has(self.alertType.logsImmediate) || !has(self.groupByKeys)",message="groupByKeys is not supported for this alert type"
// +kubebuilder:validation:XValidation:rule="!(self.phantomMode && has(self.notificationGroup))",message="Phantom alerts must not have a notification group set"
type AlertSpec struct {
	// Name of the alert
	//+kubebuilder:validation:MinLength=0
	Name string `json:"name"`

	// Description of the alert
	// +optional
	Description string `json:"description,omitempty"`

	// Priority of the alert.
	// +kubebuilder:default=p5
	Priority AlertPriority `json:"priority"`

	// Enable/disable the alert.
	//+kubebuilder:default=true
	Enabled *bool `json:"enabled,omitempty"`

	// Grouping fields for multiple alerts.
	// +optional
	GroupByKeys []string `json:"groupByKeys"`

	// Data sources to run the alert on.
	// +optional
	DataSources []AlertDataSource `json:"dataSources,omitempty"`

	// Settings for the attached incidents.
	// +optional
	IncidentsSettings *IncidentsSettings `json:"incidentsSettings,omitempty"`

	// Where notifications should be sent to.
	// +optional
	NotificationGroup *NotificationGroup `json:"notificationGroup,omitempty"`

	// Do not use.
	// Deprecated: Legacy field for when multiple notification groups were attached.
	// +optional
	NotificationGroupExcess []NotificationGroup `json:"notificationGroupExcess,omitempty"`

	// Settings for the cases opened by the alert (preview).
	// When omitted, case settings are reset to the defaults: auto-resolve enabled, no enrichment query and no case destinations.
	// +optional
	CaseSettings *AlertCaseSettings `json:"caseSettings,omitempty"`

	// Labels attached to the alert.
	// +optional
	EntityLabels map[string]string `json:"entityLabels,omitempty"`
	//+kubebuilder:default=false
	PhantomMode bool `json:"phantomMode,omitempty"`

	// Alert activity schedule. Will be activated all the time if not specified.
	// +optional
	Schedule *AlertSchedule `json:"schedule,omitempty"`

	// JSON string representing the access policy for this alert. Defines granular permissions for users and groups.
	// When set, the operator owns the policy and re-applies it on every reconcile, reverting changes made elsewhere.
	// Set to "" to keep the alert without a policy; a policy added elsewhere is removed on the next reconcile.
	// When omitted, the policy is not managed and is left unchanged.
	// Setting the policy requires the alerts:UpdateAccessPolicy permission on the operator's API key.
	// Permissions the policy leaves out are denied. The policy must keep granting the operator's API key alerts:ReadConfig,
	// alerts:UpdateConfig and the read/update pair for the alert's type (for example alerts:LogsReadConfig and
	// alerts:LogsUpdateConfig for logs alerts). Otherwise the API denies the operator's requests for the alert
	// and the Alert stays RemoteSynced=False until the policy grants them again.
	// +optional
	AccessPolicy *string `json:"accessPolicy,omitempty"`

	// Type of alert.
	TypeDefinition AlertTypeDefinition `json:"alertType"`
}

// AccessPolicyManagedAnnotation is the annotation operator 2.17.0 wrote on Alerts and AlertSets
// that carried an access policy, to avoid recreating them on a not-found response.
//
// Deprecated: the operator no longer reads or writes it. The API answers a policy denial with
// 403, not 404, so a deleted alert is recreated regardless. An existing value has no effect.
const AccessPolicyManagedAnnotation = "alerts.coralogix.com/access-policy-managed"

// Data source to run the alert on.
type AlertDataSource struct {
	//+kubebuilder:validation:MinLength=1
	// Data space of the data source.
	DataSpace string `json:"dataSpace"`

	//+kubebuilder:validation:MinLength=1
	// Dataset of the data source.
	DataSet string `json:"dataSet"`
}

// AlertStatus defines the observed state of Alert
type AlertStatus struct {
	// +optional
	ID *string `json:"id,omitempty"`

	// Deprecated: no longer set or read. Operator 2.17.0 set it while an access policy was applied, to avoid
	// recreating the alert on a not-found response. The API answers a policy denial with 403, not 404, so the
	// operator now recreates a deleted alert regardless. A value written by 2.17.0 may remain and has no effect.
	// +optional
	AccessPolicyManaged bool `json:"accessPolicyManaged,omitempty"`

	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// +optional
	PrintableStatus string `json:"printableStatus,omitempty"`
}

func (a *Alert) GetConditions() []metav1.Condition {
	return a.Status.Conditions
}

func (a *Alert) SetConditions(conditions []metav1.Condition) {
	a.Status.Conditions = conditions
}

func (a *Alert) HasIDInStatus() bool {
	return a.Status.ID != nil && *a.Status.ID != ""
}

func (a *Alert) GetPrintableStatus() string {
	return a.Status.PrintableStatus
}

func (a *Alert) SetPrintableStatus(printableStatus string) {
	a.Status.PrintableStatus = printableStatus
}

// +kubebuilder:validation:Pattern=`^UTC[+-]\d{2}$`
// +kubebuilder:default=UTC+00
// A time zone expressed in UTC offsets.
type TimeZone string

// The schedule for when the alert is active.
type AlertSchedule struct {
	//+kubebuilder:default=UTC+00
	// Time zone, as a UTC offset. It is ignored when activeOn.timeZone is set.
	TimeZone TimeZone `json:"timeZone"`

	// Schedule to have the alert active.
	// +optional
	ActiveOn *ActiveOn `json:"activeOn,omitempty"`
}

// Settings for attached incidents.
type IncidentsSettings struct {

	// When to notify.
	//+kubebuilder:default=triggeredOnly
	NotifyOn NotifyOn `json:"notifyOn,omitempty"`

	// When to re-notify.
	RetriggeringPeriod RetriggeringPeriod `json:"retriggeringPeriod,omitempty"`
}

// +kubebuilder:validation:Enum=triggeredOnly;triggeredAndResolved
// When to notify.
type NotifyOn string

const (
	NotifyOnTriggeredOnly        NotifyOn = "triggeredOnly"
	NotifyOnTriggeredAndResolved NotifyOn = "triggeredAndResolved"
)

// +kubebuilder:validation:Enum={"never","5m","10m","1h","2h","6h","12h","24h"}
// Automatically retire the alert after...
type AutoRetireTimeframe string

const (
	AutoRetireTimeframeNeverOrUnspecified AutoRetireTimeframe = "never"
	AutoRetireTimeframe5M                 AutoRetireTimeframe = "5m"
	AutoRetireTimeframe10M                AutoRetireTimeframe = "10m"
	AutoRetireTimeframe1H                 AutoRetireTimeframe = "1h"
	AutoRetireTimeframe2H                 AutoRetireTimeframe = "2h"
	AutoRetireTimeframe6H                 AutoRetireTimeframe = "6h"
	AutoRetireTimeframe12H                AutoRetireTimeframe = "12h"
	AutoRetireTimeframe24H                AutoRetireTimeframe = "24h"
)

// +kubebuilder:validation:Enum=ok;alerting;keepLast;noData
// State to use when no data is present.
type NoDataPolicyState string

const (
	NoDataPolicyStateOk       NoDataPolicyState = "ok"
	NoDataPolicyStateAlerting NoDataPolicyState = "alerting"
	NoDataPolicyStateKeepLast NoDataPolicyState = "keepLast"
	NoDataPolicyStateNoData   NoDataPolicyState = "noData"
)

// NoDataPolicy defines how to handle missing data in alerts.
type NoDataPolicy struct {
	// State to use when no data is present.
	State NoDataPolicyState `json:"state"`

	// The timeframe in seconds for auto retiring values that were detected as no-data.
	// Must be a multiple of 60 seconds.
	// +optional
	AutoRetireSeconds *int32 `json:"autoRetireSeconds,omitempty"`
}

// When to re-trigger the alert.
type RetriggeringPeriod struct {
	// Delay between re-triggered alerts.
	// +optional
	Minutes *int64 `json:"minutes,omitempty"`
}

// Notification group to use for alert notifications.
// +kubebuilder:validation:XValidation:rule="!(has(self.destinations) && has(self.router))", message="At most one of Destinations or Router can be set."
type NotificationGroup struct {
	// Group notification by these keys.
	// +optional
	GroupByKeys []string `json:"groupByKeys"`

	// Webhooks to trigger for notifications.
	// +optional
	Webhooks []WebhookSettings `json:"webhooks"`

	// Do not use.
	// Deprecated: This field is deprecated and will be removed in a future version.
	// +optional
	Destinations []NotificationDestination `json:"destinations,omitempty"`

	// The router for notifications (Notification Center feature) where to route notifications to.
	// +optional
	Router *NotificationRouter `json:"router,omitempty"`
}

// Settings for the cases opened by the alert (preview).
type AlertCaseSettings struct {
	// Whether cases are resolved automatically when the alert resolves (preview). Enabled when omitted.
	// +optional
	AutoResolveMode *CaseAutoResolveMode `json:"autoResolveMode,omitempty"`

	// Queries that enrich the cases opened by the alert (preview).
	// +kubebuilder:validation:MaxItems=1
	// +optional
	EnrichmentQueries []CaseEnrichmentQuery `json:"enrichmentQueries,omitempty"`

	// Where case notifications are sent (preview).
	// +kubebuilder:validation:MaxItems=100
	// +optional
	Destinations []CaseDestination `json:"destinations,omitempty"`

	// Case settings that replace the company case settings for the cases opened by the alert (preview).
	// Each omitted part keeps the company settings for that part.
	// +optional
	Overrides *CaseSettingsOverrides `json:"overrides,omitempty"`
}

// Case settings that replace the company case settings (preview).
type CaseSettingsOverrides struct {
	// KPI thresholds for the cases opened by the alert.
	// When omitted, the company KPI settings apply.
	// When set, the value replaces the company KPI settings as a whole.
	// +optional
	Kpi *CaseKpis `json:"kpi,omitempty"`

	// Priority escalation settings for the cases opened by the alert.
	// When omitted, the company priority escalation settings apply.
	// When set, the value replaces the company settings as a whole.
	// +optional
	PriorityEscalation *CasePriorityEscalation `json:"priorityEscalation,omitempty"`
}

// KPI thresholds for the cases opened by the alert (preview).
type CaseKpis struct {
	// KPI thresholds. At most one entry for each type and priority.
	// For each priority, the time to acknowledge must be less than or equal to the time to resolve.
	// An empty or omitted list turns off all KPI timers of these cases.
	// +kubebuilder:validation:MaxItems=15
	// +optional
	Thresholds []CaseKpiThreshold `json:"thresholds,omitempty"`
}

// One KPI threshold for one KPI type and one case priority (preview).
type CaseKpiThreshold struct {
	// KPI type to which this threshold applies.
	Type CaseKpiType `json:"type"`

	// Case priority to which this threshold applies.
	Priority AlertPriority `json:"priority"`

	// Time after which the KPI is breached.
	// Whole number of seconds greater than zero, for example 300s is 5 minutes.
	// +kubebuilder:validation:Pattern=`^[1-9][0-9]{0,10}s$`
	Threshold string `json:"threshold"`

	// When false, this KPI timer does not run for cases of this priority. False when omitted.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`
}

// +kubebuilder:validation:Enum=timeToAcknowledge;timeToResolve;timeToUpdate
// Case KPI type (preview).
type CaseKpiType string

const (
	CaseKpiTypeTimeToAcknowledge CaseKpiType = "timeToAcknowledge"
	CaseKpiTypeTimeToResolve     CaseKpiType = "timeToResolve"
	CaseKpiTypeTimeToUpdate      CaseKpiType = "timeToUpdate"
)

// Rules that raise the priority of unacknowledged cases opened by the alert (preview).
type CasePriorityEscalation struct {
	// Enable or disable priority escalation for these cases. When false, no rule is applied.
	Enabled bool `json:"enabled"`

	// Escalation rules. Each rule applies to cases at its fromPriority.
	// At most one rule for each fromPriority. P1 cannot be a fromPriority, so the list has at most 4 rules.
	// An empty or omitted list means that no rule applies, also when enabled is true.
	// +kubebuilder:validation:MaxItems=4
	// +optional
	Rules []CasePriorityEscalationRule `json:"rules,omitempty"`
}

// A case at fromPriority that stays unacknowledged for at least period is raised to toPriority (preview).
type CasePriorityEscalationRule struct {
	// Priority that the case must have for this rule to apply.
	// P1 is not accepted by the API, because no priority is more severe.
	FromPriority AlertPriority `json:"fromPriority"`

	// Priority to which the case is raised. Must be more severe than fromPriority.
	ToPriority AlertPriority `json:"toPriority"`

	// Time that a case can stay unacknowledged at fromPriority before it is escalated.
	// Whole number of seconds greater than zero, for example 36000s is 10 hours.
	// +kubebuilder:validation:Pattern=`^[1-9][0-9]{0,10}s$`
	Period string `json:"period"`
}

// +kubebuilder:validation:Enum=enabled;disabled
// Case auto-resolve mode (preview).
type CaseAutoResolveMode string

const (
	CaseAutoResolveModeEnabled  CaseAutoResolveMode = "enabled"
	CaseAutoResolveModeDisabled CaseAutoResolveMode = "disabled"
)

// Query that enriches the cases opened by the alert (preview).
type CaseEnrichmentQuery struct {
	// The enrichment query.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=65535
	Query string `json:"query"`

	// The query language. DataPrime when omitted.
	// +optional
	Type *CaseEnrichmentQueryType `json:"type,omitempty"`
}

// +kubebuilder:validation:Enum=dataprime
// Case enrichment query language (preview).
type CaseEnrichmentQueryType string

const (
	CaseEnrichmentQueryTypeDataprime CaseEnrichmentQueryType = "dataprime"
)

// Destination for case notifications (preview).
type CaseDestination struct {
	// Connector to send case notifications to. The connector must support the cases entity type.
	Connector NCRef `json:"connector"`

	// Preset for the case notifications. Must be a cases preset for the connector type.
	// The default preset of the connector type is used when omitted.
	// +optional
	Preset *NCRef `json:"preset,omitempty"`

	// Routing condition evaluated against the case notification. Use "true" to notify on every case notification, or filter on caseMetadata.notificationReason (for example caseMetadata.notificationReason == 'caseResolved').
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=20000
	Condition string `json:"condition"`

	// Connector configuration fields that override the connector's own values for case notifications.
	// +optional
	ConnectorConfigOverrides []ConfigField `json:"connectorConfigOverrides,omitempty"`
}

// Settings for a notification webhook.
type WebhookSettings struct {

	// When to re-trigger.
	RetriggeringPeriod RetriggeringPeriod `json:"retriggeringPeriod"`

	// +kubebuilder:default=triggeredOnly
	// When to notify.
	NotifyOn NotifyOn `json:"notifyOn"`

	// Type and spec of webhook.
	Integration IntegrationType `json:"integration"`
}

// Type and spec of the webhook.
// +kubebuilder:validation:XValidation:rule="has(self.integrationRef) || has(self.recipients)",message="Exactly one of integrationRef or recipients is required"
type IntegrationType struct {

	// Reference to the webhook.
	// +optional
	IntegrationRef *IntegrationRef `json:"integrationRef,omitempty"`

	// Recipients for the notification.
	// +optional
	Recipients []string `json:"recipients,omitempty"`
}

// Reference to the integration.
// +kubebuilder:validation:XValidation:rule="has(self.backendRef) || has(self.resourceRef)",message="Exactly one of backendRef or resourceRef is required"
type IntegrationRef struct {

	// Backend reference for the outbound webhook.
	// +optional
	BackendRef *OutboundWebhookBackendRef `json:"backendRef,omitempty"`

	// Resource reference for use with the alert notification.
	// +optional
	ResourceRef *ResourceRef `json:"resourceRef,omitempty"`
}

// Outbound webhook reference.
// +kubebuilder:validation:XValidation:rule="has(self.id) != has(self.name)",message="One of id or name is required"
type OutboundWebhookBackendRef struct {
	// Webhook ID.
	// +optional
	ID *int64 `json:"id,omitempty"`

	// Name of the webhook.
	// +optional
	Name *string `json:"name,omitempty"`
}

// Reference to the alert on Coralogix.
// +kubebuilder:validation:XValidation:rule="has(self.id) != has(self.name)",message="One of id or name is required"
type AlertBackendRef struct {

	// Alert ID.
	// +optional
	ID *string `json:"id,omitempty"`

	// Name of the alert.
	// +optional
	Name *string `json:"name,omitempty"`
}

// Reference to a resource within the cluster.
type ResourceRef struct {
	// Name of the resource.
	Name string `json:"name"`

	// Kubernetes namespace.
	// +optional
	Namespace *string `json:"namespace,omitempty"`
}

type NotificationDestination struct {
	// Connector is the connector for the destination. Should be one of backendRef or resourceRef.
	Connector NCRef `json:"connector"`

	// Preset is the preset for the destination. Should be one of backendRef or resourceRef.
	// +optional
	Preset *NCRef `json:"preset,omitempty"`

	// +kubebuilder:default=triggeredOnly
	// When to notify.
	NotifyOn NotifyOn `json:"notifyOn"`

	//+kubebuilder:validation:Minimum=0
	// The time in minutes before a new notification is sent for this destination.
	// +optional
	RetriggeringPeriodMinutes *int64 `json:"retriggeringPeriodMinutes,omitempty"`

	// The routing configuration to override from the connector/preset for triggered notifications.
	TriggeredRoutingOverrides NotificationRouting `json:"triggeredRoutingOverrides"`

	// Optional routing configuration to override from the connector/preset for resolved notifications.
	// +optional
	ResolvedRoutingOverrides *NotificationRouting `json:"resolvedRoutingOverrides,omitempty"`
}

type NotificationRouter struct {
	// +kubebuilder:default=triggeredOnly
	// When to notify.
	NotifyOn NotifyOn `json:"notifyOn"`

	// How the router is chosen. `default` sends notifications to the default router
	// (router_default). `routingLabels` sends them to every Global Router whose routing labels
	// match the Alert's `routing.`-prefixed entity labels, such as `routing.team`.
	// Omitted means `default`.
	// +optional
	Mode NotificationRouterMode `json:"mode,omitempty"`
}

// +kubebuilder:validation:Enum=default;routingLabels
// How a notification router is chosen.
type NotificationRouterMode string

const (
	NotificationRouterModeDefault       NotificationRouterMode = "default"
	NotificationRouterModeRoutingLabels NotificationRouterMode = "routingLabels"
)

// +kubebuilder:validation:XValidation:rule="has(self.backendRef) != has(self.resourceRef)",message="Exactly one of backendRef or resourceRef must be set"
type NCRef struct {
	// BackendRef is a reference to a backend resource.
	// +optional
	BackendRef *NCBackendRef `json:"backendRef,omitempty"`

	// ResourceRef is a reference to a Kubernetes resource.
	// +optional
	ResourceRef *ResourceRef `json:"resourceRef,omitempty"`
}

type NCBackendRef struct {
	ID string `json:"id"`
}

type NotificationRouting struct {
	// +optional
	ConfigOverrides *SourceOverrides `json:"configOverrides,omitempty"`
}

type SourceOverrides struct {
	// The ID of the output schema to use for routing notifications
	PayloadType string `json:"payloadType"`

	// Notification message configuration fields.
	// +optional
	MessageConfigFields []ConfigField `json:"messageConfigFields,omitempty"`

	// Connector configuration fields.
	// +optional
	ConnectorConfigFields []ConfigField `json:"connectorConfigFields,omitempty"`
}

type ConfigField struct {
	// The name of the configuration field.
	FieldName string `json:"fieldName"`

	// The template for the configuration field.
	Template string `json:"template"`
}

type ActiveOn struct {
	DayOfWeek []DayOfWeek `json:"dayOfWeek"`
	// +kubebuilder:default="00:00"
	StartTime *TimeOfDay `json:"startTime,omitempty"`
	// +kubebuilder:default="23:59"
	EndTime *TimeOfDay `json:"endTime,omitempty"`
	// Time zone of the schedule, as an IANA Time Zone Database name such as `Europe/Berlin`. The days of the week, start time and end time are wall-clock time in this zone, and daylight saving time is applied automatically. The name must be spelled as in the IANA database; fixed UTC offsets such as `+02:00` or `UTC+2` are rejected. When it is set, schedule.timeZone is ignored.
	// +optional
	TimeZone *IANATimeZone `json:"timeZone,omitempty"`
}

// +kubebuilder:validation:Pattern=`^[A-Za-z][A-Za-z0-9_+\-]*(/[A-Za-z0-9_+\-]+)*$`
// An IANA Time Zone Database name, such as Europe/Berlin.
type IANATimeZone string

// +kubebuilder:validation:Pattern=`^(0\d|1\d|2[0-3]):[0-5]\d$`
// Time of day.
type TimeOfDay string

// +kubebuilder:validation:Enum=sunday;monday;tuesday;wednesday;thursday;friday;saturday
// Day of the week.
type DayOfWeek string

// Day of the week values.
const (
	DayOfWeekSunday    DayOfWeek = "sunday"
	DayOfWeekMonday    DayOfWeek = "monday"
	DayOfWeekTuesday   DayOfWeek = "tuesday"
	DayOfWeekWednesday DayOfWeek = "wednesday"
	DayOfWeekThursday  DayOfWeek = "thursday"
	DayOfWeekFriday    DayOfWeek = "friday"
	DayOfWeekSaturday  DayOfWeek = "saturday"
)

// Alert type definitions.
// +kubebuilder:validation:XValidation:rule="(has(self.logsImmediate) ? 1 : 0) + (has(self.logsThreshold) ? 1 : 0) + (has(self.logsRatioThreshold) ? 1 : 0) + (has(self.logsTimeRelativeThreshold) ? 1 : 0) + (has(self.metricThreshold) ? 1 : 0) + (has(self.tracingThreshold) ? 1 : 0) + (has(self.tracingImmediate) ? 1 : 0) + (has(self.flow) ? 1 : 0) + (has(self.logsAnomaly) ? 1 : 0) + (has(self.metricAnomaly) ? 1 : 0) + (has(self.logsNewValue) ? 1 : 0) + (has(self.logsUniqueCount) ? 1 : 0) + (has(self.sloThreshold) ? 1 : 0) + (has(self.analyticsResultCount) ? 1 : 0) + (has(self.analyticsThreshold) ? 1 : 0) == 1", message="Exactly one of logsImmediate, logsThreshold, logsRatioThreshold, logsTimeRelativeThreshold, metricThreshold, tracingThreshold, tracingImmediate, flow, logsAnomaly, metricAnomaly, logsNewValue, logsUniqueCount, sloThreshold, analyticsResultCount, analyticsThreshold must be set"
type AlertTypeDefinition struct {

	// Immediate alerts for logs.
	// +optional
	LogsImmediate *LogsImmediate `json:"logsImmediate,omitempty"`

	// Alerts for when a log crosses a threshold.
	// +optional
	LogsThreshold *LogsThreshold `json:"logsThreshold,omitempty"`

	// Alerts for when a log exceeds a defined ratio.
	// +optional
	LogsRatioThreshold *LogsRatioThreshold `json:"logsRatioThreshold,omitempty"`

	// Alerts are sent when the number of logs matching a filter is more than or less than a threshold over a specific time window.
	// +optional
	LogsTimeRelativeThreshold *LogsTimeRelativeThreshold `json:"logsTimeRelativeThreshold,omitempty"`

	// Alerts for when a metric crosses a threshold.
	// +optional
	MetricThreshold *MetricThreshold `json:"metricThreshold,omitempty"`

	// Alerts for when traces crosses a threshold.
	// +optional
	TracingThreshold *TracingThreshold `json:"tracingThreshold,omitempty"`

	// Immediate alerts for traces.
	// +optional
	TracingImmediate *TracingImmediate `json:"tracingImmediate,omitempty"`

	// Flow alerts chaining multiple alerts together.
	// +optional
	Flow *Flow `json:"flow,omitempty"`

	// Anomaly alerts for logs.
	// +optional
	LogsAnomaly *LogsAnomaly `json:"logsAnomaly,omitempty"`

	// Anomaly alerts for metrics.
	// +optional
	MetricAnomaly *MetricAnomaly `json:"metricAnomaly,omitempty"`

	// Alerts when a new log value appears.
	// +optional
	LogsNewValue *LogsNewValue `json:"logsNewValue,omitempty"`

	// Alerts for unique count changes.
	// +optional
	LogsUniqueCount *LogsUniqueCount `json:"logsUniqueCount,omitempty"`

	// Alerts for SLO thresholds.
	// +optional
	SloThreshold *SloThreshold `json:"sloThreshold,omitempty"`

	// Alerts on the number of rows a DataPrime query returns (preview).
	// +optional
	AnalyticsResultCount *AnalyticsResultCount `json:"analyticsResultCount,omitempty"`

	// Alerts for when a DataPrime query result column crosses a threshold (preview).
	// +optional
	AnalyticsThreshold *AnalyticsThreshold `json:"analyticsThreshold,omitempty"`
}

// DataPrime query for analytics alerts.
type DataprimeQuery struct {
	// DataPrime query text, e.g. `source logs | filter $m.severity == Severity.ERROR | count`.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=65535
	Query string `json:"query"`
}

// Alerts on the number of rows a DataPrime query returns (preview).
type AnalyticsResultCount struct {
	// DataPrime query that triggers the alert when it returns results.
	DataprimeQuery DataprimeQuery `json:"dataprimeQuery"`

	// Per-priority trigger rules. Each rule compares the number of result rows that meet its condition to its count threshold;
	// when several rules hold, the highest priority wins. When unset, the alert fires at its own priority on any result row.
	// +kubebuilder:validation:MaxItems=5
	// +optional
	Rules []AnalyticsResultCountRule `json:"rules,omitempty"`

	// Comparison operator applied to the row count of every rule. When unset, moreThan.
	// +optional
	Operator *AnalyticsThresholdOperator `json:"operator,omitempty"`

	// Time frame in minutes the query is evaluated over.
	// +kubebuilder:validation:Minimum=1
	TimeframeMinutes int32 `json:"timeframeMinutes"`

	// How often the alert is evaluated, in minutes. Each evaluation runs the query over the last timeframeMinutes.
	// When unset, the API uses the smaller of 10 and timeframeMinutes; removing the field resets the period to that default.
	// The API checks the range (1-1440). May exceed timeframeMinutes, in which case data between evaluations is not covered by any evaluation.
	// +optional
	EvaluationPeriodMinutes *int32 `json:"evaluationPeriodMinutes,omitempty"`

	// Evaluation delay in milliseconds.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=10800000
	// +optional
	EvaluationDelayMs *int32 `json:"evaluationDelayMs,omitempty"`

	// Policy for handling missing data.
	// +optional
	NoDataPolicy *NoDataPolicy `json:"noDataPolicy,omitempty"`
}

// Alerts for when a DataPrime query result column crosses a threshold (preview).
type AnalyticsThreshold struct {
	// DataPrime query whose results are evaluated against the rules.
	DataprimeQuery DataprimeQuery `json:"dataprimeQuery"`

	// Rules that match the alert to the data. Each rule must have a different priority.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=5
	Rules []AnalyticsThresholdRule `json:"rules"`

	// Comparison operator applied to the rule thresholds. Defaults to moreThan when unset.
	// +optional
	Operator *AnalyticsThresholdOperator `json:"operator,omitempty"`

	// Numeric column of the query result to compare against the thresholds.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	TargetColumn *string `json:"targetColumn,omitempty"`

	// Time frame in minutes the query is evaluated over.
	// +kubebuilder:validation:Minimum=1
	TimeframeMinutes int32 `json:"timeframeMinutes"`

	// How often the alert is evaluated, in minutes. Each evaluation runs the query over the last timeframeMinutes.
	// When unset, the API uses the smaller of 10 and timeframeMinutes; removing the field resets the period to that default.
	// The API checks the range (1-1440). May exceed timeframeMinutes, in which case data between evaluations is not covered by any evaluation.
	// +optional
	EvaluationPeriodMinutes *int32 `json:"evaluationPeriodMinutes,omitempty"`

	// Deprecated: leave this field out. The operator ignores it and does not send it to the API.
	// The field stays so that stored objects and manifests that set it stay valid.
	// The API derives the value from the DataPrime query: true when the query has group-by keys.
	// +optional
	UseRowsAsPermutations *bool `json:"useRowsAsPermutations,omitempty"`

	// Evaluation delay in milliseconds.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=10800000
	// +optional
	EvaluationDelayMs *int32 `json:"evaluationDelayMs,omitempty"`

	// Policy for handling missing data.
	// +optional
	NoDataPolicy *NoDataPolicy `json:"noDataPolicy,omitempty"`
}

// A per-priority trigger rule of an analyticsResultCount alert.
type AnalyticsResultCountRule struct {
	// Which result rows the rule counts and the count it is compared against. When unset, every row counts against 0.
	// +optional
	Condition *AnalyticsResultCountRuleCondition `json:"condition,omitempty"`

	// Alert property overrides. Defaults to the alert priority when unset.
	// +optional
	Override *AlertOverride `json:"override,omitempty"`
}

// Which result rows a rule counts, and the count it is compared against.
type AnalyticsResultCountRuleCondition struct {
	// Number of matching result rows the operator compares against. When unset, 0.
	// +optional
	CountThreshold *int64 `json:"countThreshold,omitempty"`

	// DataPrime boolean expression over the columns of the query result. Only rows it holds for are counted.
	// When unset, every result row counts.
	// +optional
	Expression *string `json:"expression,omitempty"`
}

// Rules that match the alert to the data.
type AnalyticsThresholdRule struct {
	// Conditions to match for the rule.
	Condition AnalyticsThresholdRuleCondition `json:"condition"`

	// Alert property overrides. Defaults to the alert priority when unset.
	// +optional
	Override *AlertOverride `json:"override,omitempty"`
}

// Conditions to match for the rule.
type AnalyticsThresholdRuleCondition struct {
	// Threshold to compare the target column against.
	Threshold resource.Quantity `json:"threshold"`
}

// +kubebuilder:validation:Enum=moreThan;lessThan;moreThanOrEquals;lessThanOrEquals;equals;notEquals
// Analytics threshold operator.
type AnalyticsThresholdOperator string

// Analytics threshold operator values.
const (
	AnalyticsThresholdOperatorMoreThan         AnalyticsThresholdOperator = "moreThan"
	AnalyticsThresholdOperatorLessThan         AnalyticsThresholdOperator = "lessThan"
	AnalyticsThresholdOperatorMoreThanOrEquals AnalyticsThresholdOperator = "moreThanOrEquals"
	AnalyticsThresholdOperatorLessThanOrEquals AnalyticsThresholdOperator = "lessThanOrEquals"
	AnalyticsThresholdOperatorEquals           AnalyticsThresholdOperator = "equals"
	AnalyticsThresholdOperatorNotEquals        AnalyticsThresholdOperator = "notEquals"
)

// Immediate alerts for logs.
// Read more at https://coralogix.com/docs/user-guides/alerting/create-an-alert/logs/immediate-notifications/
type LogsImmediate struct {
	// Filter to filter the logs with.
	// +optional
	LogsFilter *LogsFilter `json:"logsFilter,omitempty"`

	// Filter for the notification payload.
	// +optional
	NotificationPayloadFilter []string `json:"notificationPayloadFilter"`
}

// Alerts for when a log crosses a threshold.
// Read more at https://coralogix.com/docs/user-guides/alerting/create-an-alert/logs/threshold-alerts/
type LogsThreshold struct {
	// Filter to filter the logs with.
	// +optional
	LogsFilter *LogsFilter `json:"logsFilter,omitempty"`

	// How to work with undetected values.
	// +optional
	UndetectedValuesManagement *UndetectedValuesManagement `json:"undetectedValuesManagement,omitempty"`

	// Policy for handling missing data.
	// +optional
	NoDataPolicy *NoDataPolicy `json:"noDataPolicy,omitempty"`

	// Evaluation delay in milliseconds.
	// +optional
	EvaluationDelayMs *int32 `json:"evaluationDelayMs,omitempty"`

	// +kubebuilder:validation:MinItems=1
	// Rules that match the alert to the data.
	Rules []LogsThresholdRule `json:"rules"`

	// Filter for the notification payload.
	// +optional
	NotificationPayloadFilter []string `json:"notificationPayloadFilter"`
}

// The rule to match the alert's conditions.
type LogsThresholdRule struct {
	// Condition to match
	Condition LogsThresholdRuleCondition `json:"condition"`

	// Alert overrides.
	// +optional
	Override *AlertOverride `json:"override"`
}

// Threshold rules for logs.
type LogsThresholdRuleCondition struct {
	// Time window in which the condition is checked.
	TimeWindow LogsTimeWindow `json:"timeWindow"`
	// Threshold to match to.
	Threshold resource.Quantity `json:"threshold"`
	// Condition type.
	LogsThresholdConditionType LogsThresholdConditionType `json:"logsThresholdConditionType"`
}

// Time window in which the condition is checked.
type LogsTimeWindow struct {
	SpecificValue LogsTimeWindowValue `json:"specificValue,omitempty"`
}

// +kubebuilder:validation:Enum={"5m","10m","15m", "20m","30m","1h","2h","4h","6h","12h","24h","36h"}
// Logs time window type
type LogsTimeWindowValue string

// Logs time window values
const (
	LogsTimeWindow5Minutes  LogsTimeWindowValue = "5m"
	LogsTimeWindow10Minutes LogsTimeWindowValue = "10m"
	LogsTimeWindow15Minutes LogsTimeWindowValue = "15m"
	LogsTimeWindow20Minutes LogsTimeWindowValue = "20m"
	LogsTimeWindow30Minutes LogsTimeWindowValue = "30m"
	LogsTimeWindowHour      LogsTimeWindowValue = "1h"
	LogsTimeWindow2Hours    LogsTimeWindowValue = "2h"
	LogsTimeWindow4Hours    LogsTimeWindowValue = "4h"
	LogsTimeWindow6Hours    LogsTimeWindowValue = "6h"
	LogsTimeWindow12Hours   LogsTimeWindowValue = "12h"
	LogsTimeWindow24Hours   LogsTimeWindowValue = "24h"
	LogsTimeWindow36Hours   LogsTimeWindowValue = "36h"
)

// +kubebuilder:validation:Enum=moreThan;lessThan;equals;notEquals
// ConditionType type.
type LogsThresholdConditionType string

// Condition type values.
const (
	LogsThresholdConditionTypeMoreThan  LogsThresholdConditionType = "moreThan"
	LogsThresholdConditionTypeLessThan  LogsThresholdConditionType = "lessThan"
	LogsThresholdConditionTypeEquals    LogsThresholdConditionType = "equals"
	LogsThresholdConditionTypeNotEquals LogsThresholdConditionType = "notEquals"
)

// Override alert properties
type AlertOverride struct {
	// Priority to override it
	Priority AlertPriority `json:"priority"`
}

// Logs ratio alerts.
// Read more at https://coralogix.com/docs/user-guides/alerting/create-an-alert/logs/ratio-alerts/
// +kubebuilder:validation:XValidation:rule="!has(self.undetectedValuesManagement) || self.rules.exists(r, r.condition.conditionType == 'lessThan')",message="undetectedValuesManagement requires at least one rule with a lessThan condition"
type LogsRatioThreshold struct {
	Numerator        LogsFilter `json:"numerator"`
	NumeratorAlias   string     `json:"numeratorAlias"`
	Denominator      LogsFilter `json:"denominator"`
	DenominatorAlias string     `json:"denominatorAlias"`

	// Evaluation delay in milliseconds.
	// +optional
	EvaluationDelayMs *int32 `json:"evaluationDelayMs,omitempty"`

	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=5
	// Rules that match the alert to the data.
	Rules []LogsRatioThresholdRule `json:"rules"`

	// Which side of the ratio the group-by keys are applied to.
	// +optional
	GroupByFor *LogsRatioGroupByFor `json:"groupByFor,omitempty"`

	//+kubebuilder:default=false
	// Ignore infinity on the threshold value.
	// +optional
	IgnoreInfinity bool `json:"ignoreInfinity,omitempty"`

	// Filter for the notification payload.
	// +optional
	NotificationPayloadFilter []string `json:"notificationPayloadFilter,omitempty"`

	// How to work with undetected values.
	// +optional
	UndetectedValuesManagement *UndetectedValuesManagement `json:"undetectedValuesManagement,omitempty"`
}

// +kubebuilder:validation:Enum=both;numeratorOnly;denominatorOnly
// Which side of the ratio the group-by keys are applied to.
type LogsRatioGroupByFor string

// Group-by-for values.
const (
	LogsRatioGroupByForBoth            LogsRatioGroupByFor = "both"
	LogsRatioGroupByForNumeratorOnly   LogsRatioGroupByFor = "numeratorOnly"
	LogsRatioGroupByForDenominatorOnly LogsRatioGroupByFor = "denominatorOnly"
)

// The rule to match the alert's conditions.
type LogsRatioThresholdRule struct {
	// Condition to match
	Condition LogsRatioCondition `json:"condition"`
	// +optional
	Override *AlertOverride `json:"override"`
}

// Logs ratio condition for matching alerts.
type LogsRatioCondition struct {
	// Threshold to pass.
	Threshold resource.Quantity `json:"threshold"`

	// Time window to evaluate.
	TimeWindow LogsRatioTimeWindow `json:"timeWindow"`

	// Condition to evaluate with.
	ConditionType LogsRatioConditionType `json:"conditionType"`
}

type LogsRatioTimeWindow struct {
	SpecificValue LogsRatioTimeWindowValue `json:"specificValue,omitempty"`
}

// +kubebuilder:validation:Enum={"5m","10m","15m","30m","1h","2h","4h","6h","12h","24h","36h"}
// Time window type.
type LogsRatioTimeWindowValue string

// Time window values.
const (
	LogsRatioTimeWindowMinutes5  LogsRatioTimeWindowValue = "5m"
	LogsRatioTimeWindowMinutes10 LogsRatioTimeWindowValue = "10m"
	LogsRatioTimeWindowMinutes15 LogsRatioTimeWindowValue = "15m"
	LogsRatioTimeWindowMinutes30 LogsRatioTimeWindowValue = "30m"
	LogsRatioTimeWindow1Hour     LogsRatioTimeWindowValue = "1h"
	LogsRatioTimeWindowHours2    LogsRatioTimeWindowValue = "2h"
	LogsRatioTimeWindowHours4    LogsRatioTimeWindowValue = "4h"
	LogsRatioTimeWindowHours6    LogsRatioTimeWindowValue = "6h"
	LogsRatioTimeWindowHours12   LogsRatioTimeWindowValue = "12h"
	LogsRatioTimeWindowHours24   LogsRatioTimeWindowValue = "24h"
	LogsRatioTimeWindowHours36   LogsRatioTimeWindowValue = "36h"
)

// +kubebuilder:validation:Enum=moreThan;lessThan
// ConditionType type.
type LogsRatioConditionType string

// Condition type values.
const (
	LogsRatioConditionTypeMoreThan LogsRatioConditionType = "moreThan"
	LogsRatioConditionTypeLessThan LogsRatioConditionType = "lessThan"
)

// The rule to match the alert's conditions.
type LogsTimeRelativeRule struct {
	// The condition to match to.
	Condition LogsTimeRelativeCondition `json:"condition"`
	// +optional
	Override *AlertOverride `json:"override"`
}

// Logs time relative condition to match.
type LogsTimeRelativeCondition struct {
	// Threshold to match.
	Threshold resource.Quantity `json:"threshold"`

	// Comparison window.
	ComparedTo LogsTimeRelativeComparedTo `json:"comparedTo"`

	// How to compare.
	ConditionType LogsTimeRelativeConditionType `json:"conditionType"`
}

// +kubebuilder:validation:Enum=previousHour;sameHourYesterday;sameHourLastWeek;yesterday;sameDayLastWeek;sameDayLastMonth
// Comparison window type.
type LogsTimeRelativeComparedTo string

// Comparison window values.
const (
	LogsTimeRelativeComparedToPreviousHour      LogsTimeRelativeComparedTo = "previousHour"
	LogsTimeRelativeComparedToSameHourYesterday LogsTimeRelativeComparedTo = "sameHourYesterday"
	LogsTimeRelativeComparedToSameHourLastWeek  LogsTimeRelativeComparedTo = "sameHourLastWeek"
	LogsTimeRelativeComparedToYesterday         LogsTimeRelativeComparedTo = "yesterday"
	LogsTimeRelativeComparedToSameDayLastWeek   LogsTimeRelativeComparedTo = "sameDayLastWeek"
	LogsTimeRelativeComparedToSameDayLastMonth  LogsTimeRelativeComparedTo = "sameDayLastMonth"
)

// +kubebuilder:validation:Enum=moreThan;lessThan
// ConditionType type.
type LogsTimeRelativeConditionType string

// Condition type values.
const (
	LogsTimeRelativeConditionTypeMoreThan LogsTimeRelativeConditionType = "moreThan"
	LogsTimeRelativeConditionTypeLessThan LogsTimeRelativeConditionType = "lessThan"
)

// Alerts are sent when the number of logs matching a filter is more than or less than a threshold over a specific time window.
// Read more at https://coralogix.com/docs/user-guides/alerting/create-an-alert/logs/time-relative-alerts/
type LogsTimeRelativeThreshold struct {
	LogsFilter LogsFilter `json:"logsFilter"`
	// +kubebuilder:validation:MinItems=1
	// Rules that match the alert to the data.
	Rules []LogsTimeRelativeRule `json:"rules"`

	//+kubebuilder:default=false
	// Ignore infinity on the threshold value.
	IgnoreInfinity bool `json:"ignoreInfinity"`

	// Filter for the notification payload.
	// +optional
	NotificationPayloadFilter []string `json:"notificationPayloadFilter"`

	// How to work with undetected values.
	// +optional
	UndetectedValuesManagement *UndetectedValuesManagement `json:"undetectedValuesManagement"`

	// Evaluation delay in milliseconds.
	// +optional
	EvaluationDelayMs *int32 `json:"evaluationDelayMs,omitempty"`
}

// Alerts for when a metric crosses a threshold.
// Read more at https://coralogix.com/docs/user-guides/alerting/create-an-alert/metrics/threshold-alerts/
type MetricThreshold struct {
	// Filter for metrics
	MetricFilter MetricFilter `json:"metricFilter"`
	// +kubebuilder:validation:MinItems=1
	// Rules that match the alert to the data.
	Rules []MetricThresholdRule `json:"rules"`

	MissingValues MetricMissingValues `json:"missingValues"`

	// How to work with undetected values.
	// +optional
	UndetectedValuesManagement *UndetectedValuesManagement `json:"undetectedValuesManagement,omitempty"`

	// Policy for handling missing data.
	// +optional
	NoDataPolicy *NoDataPolicy `json:"noDataPolicy,omitempty"`

	// Evaluation delay in milliseconds.
	// +optional
	EvaluationDelayMs *int32 `json:"evaluationDelayMs,omitempty"`
}

// Filter for metrics
type MetricFilter struct {
	// PromQL query: https://coralogix.com/academy/mastering-metrics-in-coralogix/promql-fundamentals/
	Promql string `json:"promql,omitempty"`
}

// Rules that match the alert to the data.
type MetricThresholdRule struct {
	// Conditions to match for the rule.
	Condition MetricThresholdRuleCondition `json:"condition"`
	// Alert property overrides
	// +optional
	Override *AlertOverride `json:"override"`
}

// Conditions to match for the rule.
type MetricThresholdRuleCondition struct {
	Threshold resource.Quantity `json:"threshold"`
	// +kubebuilder:validation:Maximum:=100
	ForOverPct    uint32                       `json:"forOverPct"`
	OfTheLast     MetricTimeWindow             `json:"ofTheLast"`
	ConditionType MetricThresholdConditionType `json:"conditionType"`
}

// Time window type.
// +kubebuilder:validation:XValidation:rule="has(self.specificValue) != has(self.dynamicDuration)",message="Exactly one of specificValue or dynamicDuration is required"
type MetricTimeWindow struct {
	// +optional
	SpecificValue *MetricTimeWindowSpecificValue `json:"specificValue,omitempty"`
	// +optional
	// +kubebuilder:validation:Pattern:="^(0|(([0-9]+)y)?(([0-9]+)w)?(([0-9]+)d)?(([0-9]+)h)?(([0-9]+)m)?(([0-9]+)s)?(([0-9]+)ms)?)$"
	DynamicDuration *string `json:"dynamicDuration,omitempty"`
}

// Time window type.
type MetricAnomalyTimeWindow struct {
	SpecificValue MetricTimeWindowSpecificValue `json:"specificValue"`
}

// +kubebuilder:validation:Enum={"1m","5m","10m","15m","20m","30m","1h","2h","4h","6h","12h","24h","36h"}
// Time window type.
type MetricTimeWindowSpecificValue string

// Time window values.
const (
	MetricTimeWindowValue1Minute   MetricTimeWindowSpecificValue = "1m"
	MetricTimeWindowValue5Minutes  MetricTimeWindowSpecificValue = "5m"
	MetricTimeWindowValue10Minutes MetricTimeWindowSpecificValue = "10m"
	MetricTimeWindowValue15Minutes MetricTimeWindowSpecificValue = "15m"
	MetricTimeWindowValue20Minutes MetricTimeWindowSpecificValue = "20m"
	MetricTimeWindowValue30Minutes MetricTimeWindowSpecificValue = "30m"
	MetricTimeWindowValue1Hour     MetricTimeWindowSpecificValue = "1h"
	MetricTimeWindowValue2Hours    MetricTimeWindowSpecificValue = "2h"
	MetricTimeWindowValue4Hours    MetricTimeWindowSpecificValue = "4h"
	MetricTimeWindowValue6Hours    MetricTimeWindowSpecificValue = "6h"
	MetricTimeWindowValue12Hours   MetricTimeWindowSpecificValue = "12h"
	MetricTimeWindowValue24Hours   MetricTimeWindowSpecificValue = "24h"
	MetricTimeWindowValue36Hours   MetricTimeWindowSpecificValue = "36h"
)

// +kubebuilder:validation:Enum=moreThan;lessThan;moreThanOrEquals;lessThanOrEquals;equals;notEquals
// ConditionType type.
type MetricThresholdConditionType string

// ConditionType type value.
const (
	MetricThresholdConditionTypeMoreThan         MetricThresholdConditionType = "moreThan"
	MetricThresholdConditionTypeLessThan         MetricThresholdConditionType = "lessThan"
	MetricThresholdConditionTypeMoreThanOrEquals MetricThresholdConditionType = "moreThanOrEquals"
	MetricThresholdConditionTypeLessThanOrEquals MetricThresholdConditionType = "lessThanOrEquals"
	MetricThresholdConditionTypeEquals           MetricThresholdConditionType = "equals"
	MetricThresholdConditionTypeNotEquals        MetricThresholdConditionType = "notEquals"
)

// Missing values strategies.
type MetricMissingValues struct {
	// +kubebuilder:default=false
	// Replace missing values with 0s
	ReplaceWithZero bool `json:"replaceWithZero,omitempty"`
	// +kubebuilder:validation:Maximum:=100
	// Replace with a number
	// +optional
	MinNonNullValuesPct *int64 `json:"minNonNullValuesPct,omitempty"`
}

// Tracing threshold alert
// Read more at https://coralogix.com/docs/user-guides/alerting/create-an-alert/traces/tracing-alerts/
type TracingThreshold struct {
	// Filter the base collection.
	// +optional
	TracingFilter *TracingFilter `json:"tracingFilter,omitempty"`

	// +kubebuilder:validation:MinItems=1
	// Rules that match the alert to the data.
	Rules []TracingThresholdRule `json:"rules"`

	// Filter for the notification payload.
	// +optional
	NotificationPayloadFilter []string `json:"notificationPayloadFilter"`
}

// Tracing immediate alert
// Read more at https://coralogix.com/docs/user-guides/alerting/create-an-alert/traces/tracing-alerts/
type TracingImmediate struct {
	// +optional
	TracingFilter *TracingFilter `json:"tracingFilter,omitempty"`

	// Filter for the notification payload.
	// +optional
	NotificationPayloadFilter []string `json:"notificationPayloadFilter"`
}

// A simple tracing filter.
type TracingFilter struct {
	Simple *TracingSimpleFilter `json:"simple,omitempty"`
}

// Filter - values and operation.
type TracingFilterType struct {
	Values    []string                   `json:"values"`
	Operation TracingFilterOperationType `json:"operation"`
}

// +kubebuilder:validation:Enum=includes;endsWith;startsWith;isNot;is
// Tracing filter operations.
type TracingFilterOperationType string

// Tracing filter operation values.
const (
	TracingFilterOperationTypeIs         TracingFilterOperationType = "is"
	TracingFilterOperationTypeIncludes   TracingFilterOperationType = "includes"
	TracingFilterOperationTypeEndsWith   TracingFilterOperationType = "endsWith"
	TracingFilterOperationTypeStartsWith TracingFilterOperationType = "startsWith"
	TracingFilterOperationTypeIsNot      TracingFilterOperationType = "isNot"
)

// Simple tracing filter paired with a latency.
type TracingSimpleFilter struct {
	TracingLabelFilters *TracingLabelFilters `json:"tracingLabelFilters,omitempty"`
	LatencyThresholdMs  *uint64              `json:"latencyThresholdMs,omitempty"`
}

// Filter for traces.
type TracingLabelFilters struct {
	// +optional
	ApplicationName []TracingFilterType `json:"applicationName"`
	// +optional
	SubsystemName []TracingFilterType `json:"subsystemName"`
	// +optional
	ServiceName []TracingFilterType `json:"serviceName"`
	// +optional
	OperationName []TracingFilterType `json:"operationName"`
	// +optional
	SpanFields []TracingSpanFieldsFilterType `json:"spanFields"`
}

// Filter for spans
type TracingSpanFieldsFilterType struct {
	Key        string            `json:"key"`
	FilterType TracingFilterType `json:"filterType"`
}

// The rule to match the alert's conditions.
type TracingThresholdRule struct {
	// The condition to match to.
	Condition TracingThresholdRuleCondition `json:"condition"`
}

// Tracing Threshold condition.
type TracingThresholdRuleCondition struct {
	// Threshold amount.
	SpanAmount resource.Quantity `json:"spanAmount"`

	// Time window to evaluate.
	TimeWindow TracingTimeWindow `json:"timeWindow"`

	//+kubebuilder:default=moreThan
	// Condition type.
	// +optional
	ConditionType TracingThresholdConditionType `json:"conditionType,omitempty"`
}

// +kubebuilder:validation:Enum=moreThan
// ConditionType type.
type TracingThresholdConditionType string

// Condition type values.
const (
	TracingThresholdConditionTypeMoreThan TracingThresholdConditionType = "moreThan"
)

// Tracing time window.
type TracingTimeWindow struct {
	SpecificValue TracingTimeWindowSpecificValue `json:"specificValue,omitempty"`
}

// +kubebuilder:validation:Enum={"5m","10m","15m","20m","30m","1h","2h","4h","6h","12h","24h","36h"}
// Time window type for tracing.
type TracingTimeWindowSpecificValue string

// Time window values.
const (
	TracingTimeWindowValue5Minutes  TracingTimeWindowSpecificValue = "5m"
	TracingTimeWindowValue10Minutes TracingTimeWindowSpecificValue = "10m"
	TracingTimeWindowValue15Minutes TracingTimeWindowSpecificValue = "15m"
	TracingTimeWindowValue20Minutes TracingTimeWindowSpecificValue = "20m"
	TracingTimeWindowValue30Minutes TracingTimeWindowSpecificValue = "30m"
	TracingTimeWindowValue1Hour     TracingTimeWindowSpecificValue = "1h"
	TracingTimeWindowValue2Hours    TracingTimeWindowSpecificValue = "2h"
	TracingTimeWindowValue4Hours    TracingTimeWindowSpecificValue = "4h"
	TracingTimeWindowValue6Hours    TracingTimeWindowSpecificValue = "6h"
	TracingTimeWindowValue12Hours   TracingTimeWindowSpecificValue = "12h"
	TracingTimeWindowValue24Hours   TracingTimeWindowSpecificValue = "24h"
	TracingTimeWindowValue36Hours   TracingTimeWindowSpecificValue = "36h"
)

// Alert to chain multiple alerts together.
// Read more at https://coralogix.com/docs/user-guides/alerting/create-an-alert/flow-alerts/
type Flow struct {
	Stages []FlowStage `json:"stages"`
	// +kubebuilder:default=false
	EnforceSuppression bool `json:"enforceSuppression"`
}

// Stages to go through.
type FlowStage struct {
	// Type of stage.
	FlowStagesType FlowStagesType `json:"flowStagesType"`

	TimeframeMs int64 `json:"timeframeMs"`
	// Type of timeframe.
	TimeframeType FlowTimeframeType `json:"timeframeType"`
}

// Flow stage for the flow alert.
type FlowStagesType struct {
	Groups []FlowStageGroup `json:"groups"`
}

// Flow stage grouping.
type FlowStageGroup struct {
	// Alerts to group.
	AlertDefs []FlowStagesGroupsAlertDefs `json:"alertDefs"`

	// Link to the next alert.
	NextOp FlowStageGroupAlertsOp `json:"nextOp"`

	// Operation for the alert.
	AlertsOp FlowStageGroupAlertsOp `json:"alertsOp"`
}

// Alert references.
type FlowStagesGroupsAlertDefs struct {
	AlertRef AlertRef `json:"alertRef"`
	// +kubebuilder:default=false
	// Inversion.
	Not bool `json:"not"`
}

// Reference for an alert, backend or Kubernetes resource
// +kubebuilder:validation:XValidation:rule="has(self.backendRef) != has(self.resourceRef)",message="Exactly one of backendRef or resourceRef must be set"
type AlertRef struct {
	// Coralogix id reference.
	// +optional
	BackendRef *AlertBackendRef `json:"backendRef"`

	// Kubernetes resource reference.
	// +optional
	ResourceRef *ResourceRef `json:"resourceRef"`
}

// +kubebuilder:validation:Enum=and;or
// Flow stage operation type
type FlowStageGroupAlertsOp string

// Flow stage operation links.
const (
	FlowStageGroupAlertsOpAnd FlowStageGroupAlertsOp = "and"
	FlowStageGroupAlertsOpOr  FlowStageGroupAlertsOp = "or"
)

// +kubebuilder:validation:Enum=unspecified;upTo
// Type of timeframe
type FlowTimeframeType string

// Timeframe Type values.
const (
	TimeframeTypeUnspecified FlowTimeframeType = "unspecified"
	TimeframeTypeUpTo        FlowTimeframeType = "upTo"
)

// Logs anomaly alert
// Read more at https://coralogix.com/docs/user-guides/alerting/create-an-alert/logs/anomaly-detection-alerts/
type LogsAnomaly struct {
	// Filter to filter the logs with.
	// +optional
	LogsFilter *LogsFilter `json:"logsFilter,omitempty"`

	// +kubebuilder:validation:MinItems=1
	// Rules that match the alert to the data.
	Rules []LogsAnomalyRule `json:"rules"`

	// Filter for the notification payload.
	// +optional
	NotificationPayloadFilter []string `json:"notificationPayloadFilter"`

	// Evaluation delay in milliseconds.
	// +optional
	EvaluationDelayMs *int32 `json:"evaluationDelayMs,omitempty"`

	// Settings for anomaly alerts.
	// +optional
	AnomalyAlertSettings *AnomalyAlertSettings `json:"anomalyAlertSettings,omitempty"`
}

// The rule to match the alert's conditions.
type LogsAnomalyRule struct {
	// Condition to match to.
	Condition LogsAnomalyCondition `json:"condition"`
}

// Condition for the logs anomaly alert.
type LogsAnomalyCondition struct {
	//+kubebuilder:default=0
	// Minimum value
	MinimumThreshold resource.Quantity `json:"minimumThreshold"`
	// Time window to evaluate.
	TimeWindow LogsTimeWindow `json:"timeWindow"`
	//+kubebuilder:default=moreThanUsual
	// Condition type.
	// +optional
	ConditionType LogsAnomalyConditionType `json:"conditionType,omitempty"`
}

// +kubebuilder:validation:Enum=moreThanUsual
// ConditionType type.
type LogsAnomalyConditionType string

// Condition type values.
const (
	LogsAnomalyConditionTypeMoreThanUsual LogsAnomalyConditionType = "moreThanUsual"
)

// Settings for anomaly alerts.
type AnomalyAlertSettings struct {
	// The percentage of deviation from the baseline for triggering the alert.
	PercentageOfDeviation resource.Quantity `json:"percentageOfDeviation"`
}

// Metric anomaly alert
// Read more at https://coralogix.com/docs/user-guides/alerting/create-an-alert/metrics/anomaly-detection-alerts/
type MetricAnomaly struct {
	// PromQL filter for metrics
	MetricFilter MetricFilter `json:"metricFilter"`

	// +kubebuilder:validation:MinItems=1
	// Rules that match the alert to the data.
	Rules []MetricAnomalyRule `json:"rules"`

	// Evaluation delay in milliseconds.
	// +optional
	EvaluationDelayMs *int32 `json:"evaluationDelayMs,omitempty"`

	// Settings for anomaly alerts.
	// +optional
	AnomalyAlertSettings *AnomalyAlertSettings `json:"anomalyAlertSettings,omitempty"`
}

// Condition to match to.
type MetricAnomalyCondition struct {
	// Threshold to clear.
	Threshold resource.Quantity `json:"threshold"`

	// +kubebuilder:validation:Maximum:=100
	// Percentage for the threshold
	ForOverPct int64 `json:"forOverPct"`

	// Time window to match within
	OfTheLast MetricAnomalyTimeWindow `json:"ofTheLast"`
	// +kubebuilder:validation:Maximum:=100
	// Replace with a number
	MinNonNullValuesPct int64 `json:"minNonNullValuesPct"`
	// Condition type.
	ConditionType MetricAnomalyConditionType `json:"conditionType"`
}

// +kubebuilder:validation:Enum=moreThanUsual;lessThanUsual
// ConditionType type.
type MetricAnomalyConditionType string

// Condition type values.
const (
	MetricAnomalyConditionTypeMoreThanUsual MetricAnomalyConditionType = "moreThanUsual"
	MetricAnomalyConditionTypeLessThanUsual MetricAnomalyConditionType = "lessThanUsual"
)

// The rule to match the alert's conditions.
type MetricAnomalyRule struct {
	// Condition to match to.
	Condition MetricAnomalyCondition `json:"condition"`
}

// Alert for when a new value is logged
// Read more at https://coralogix.com/docs/user-guides/alerting/create-an-alert/logs/new-value-alerts/
type LogsNewValue struct {
	// Filter to filter the logs with.
	LogsFilter *LogsFilter `json:"logsFilter"`

	// +kubebuilder:validation:MinItems=1
	// Rules that match the alert to the data.
	Rules []LogsNewValueRule `json:"rules"`

	// Filter for the notification payload.
	// +optional
	NotificationPayloadFilter []string `json:"notificationPayloadFilter"`
}

// The rule to match the alert's conditions.
type LogsNewValueRule struct {
	// Condition to match to
	Condition LogsNewValueRuleCondition `json:"condition"`
}

// Condition to match.
type LogsNewValueRuleCondition struct {
	// Where to look
	KeypathToTrack string `json:"keypathToTrack"`
	// Which time window.
	TimeWindow LogsNewValueTimeWindow `json:"timeWindow"`
}

// New values time window.
type LogsNewValueTimeWindow struct {
	SpecificValue LogsNewValueTimeWindowSpecificValue `json:"specificValue,omitempty"`
}

// +kubebuilder:validation:Enum={"12h","24h","48h","72h","1w","1mo","2mo","3mo"}
// Time windows.
type LogsNewValueTimeWindowSpecificValue string

// Time windows values.
const (
	LogsNewValueTimeWindowValue12Hours LogsNewValueTimeWindowSpecificValue = "12h"
	LogsNewValueTimeWindowValue24Hours LogsNewValueTimeWindowSpecificValue = "24h"
	LogsNewValueTimeWindowValue48Hours LogsNewValueTimeWindowSpecificValue = "48h"
	LogsNewValueTimeWindowValue72Hours LogsNewValueTimeWindowSpecificValue = "72h"
	LogsNewValueTimeWindowValue1Week   LogsNewValueTimeWindowSpecificValue = "1w"
	LogsNewValueTimeWindowValue1Month  LogsNewValueTimeWindowSpecificValue = "1mo"
	LogsNewValueTimeWindowValue2Months LogsNewValueTimeWindowSpecificValue = "2mo"
	LogsNewValueTimeWindowValue3Months LogsNewValueTimeWindowSpecificValue = "3mo"
)

type LogsUniqueCount struct {
	// Filter to filter the logs with.
	LogsFilter *LogsFilter `json:"logsFilter"`

	// +kubebuilder:validation:MinItems=1
	// Rules that match the alert to the data.
	Rules []LogsUniqueCountRule `json:"rules"`

	// Filter for the notification payload.
	// +optional
	NotificationPayloadFilter []string `json:"notificationPayloadFilter"`
	// +optional
	MaxUniqueCountPerGroupByKey *uint64 `json:"maxUniqueCountPerGroupByKey"`
	UniqueCountKeypath          string  `json:"uniqueCountKeypath"`
}

// Condition for the logs unique count alerts.
type LogsUniqueCountCondition struct {
	// Threshold to cross
	Threshold int64 `json:"threshold"`

	// Time window to evaluate.
	TimeWindow LogsUniqueCountTimeWindow `json:"timeWindow"`
}

// Time window.
type LogsUniqueCountTimeWindow struct {
	SpecificValue LogsUniqueCountTimeWindowSpecificValue `json:"specificValue"`
}

// +kubebuilder:validation:Enum={"1m","5m","10m","15m","20m","30m","1h","2h","4h","6h","12h","24h","36h"}
// Time windows for Logs Unique Count
type LogsUniqueCountTimeWindowSpecificValue string

// Time window values.
const (
	LogsUniqueCountTimeWindowValue1Minute   LogsUniqueCountTimeWindowSpecificValue = "1m"
	LogsUniqueCountTimeWindowValue5Minutes  LogsUniqueCountTimeWindowSpecificValue = "5m"
	LogsUniqueCountTimeWindowValue10Minutes LogsUniqueCountTimeWindowSpecificValue = "10m"
	LogsUniqueCountTimeWindowValue15Minutes LogsUniqueCountTimeWindowSpecificValue = "15m"
	LogsUniqueCountTimeWindowValue20Minutes LogsUniqueCountTimeWindowSpecificValue = "20m"
	LogsUniqueCountTimeWindowValue30Minutes LogsUniqueCountTimeWindowSpecificValue = "30m"
	LogsUniqueCountTimeWindowValue1Hour     LogsUniqueCountTimeWindowSpecificValue = "1h"
	LogsUniqueCountTimeWindowValue2Hours    LogsUniqueCountTimeWindowSpecificValue = "2h"
	LogsUniqueCountTimeWindowValue4Hours    LogsUniqueCountTimeWindowSpecificValue = "4h"
	LogsUniqueCountTimeWindowValue6Hours    LogsUniqueCountTimeWindowSpecificValue = "6h"
	LogsUniqueCountTimeWindowValue12Hours   LogsUniqueCountTimeWindowSpecificValue = "12h"
	LogsUniqueCountTimeWindowValue24Hours   LogsUniqueCountTimeWindowSpecificValue = "24h"
	LogsUniqueCountTimeWindowValue36Hours   LogsUniqueCountTimeWindowSpecificValue = "36h"
)

// The rule to match the alert's conditions.
type LogsUniqueCountRule struct {
	// Condition to match to.
	Condition LogsUniqueCountCondition `json:"condition"`
}

// A filter for logs.
type LogsFilter struct {
	// Simple lucene filter.
	SimpleFilter LogsSimpleFilter `json:"simpleFilter,omitempty"`
}

// Simple lucene filter.
type LogsSimpleFilter struct {
	// The query.
	// +optional
	LuceneQuery *string `json:"luceneQuery,omitempty"`

	// Filter for labels.
	// +optional
	LabelFilters *LabelFilters `json:"labelFilters,omitempty"`
}

// Filters for labels.
type LabelFilters struct {
	// Application name to filter for.
	// +optional
	ApplicationName []LabelFilterType `json:"applicationName"`
	// Subsystem name to filter for.
	// +optional
	SubsystemName []LabelFilterType `json:"subsystemName"`
	// Severity to filter for.
	// +optional
	Severity []LogSeverity `json:"severity"`
}

// Label filter specifications
type LabelFilterType struct {
	// The value
	//+kubebuilder:validation:MinLength=0
	Value string `json:"value"`

	//+kubebuilder:default=is
	// Operation to apply.
	Operation LogFilterOperationType `json:"operation"`
}

// How to work with undetected values.
// Read more here: https://coralogix.com/docs/user-guides/alerting/create-an-alert/metrics/threshold-alerts/#manage-undetected-values
type UndetectedValuesManagement struct {

	//+kubebuilder:default=false
	// Deactivate triggering the alert on undetected values.
	TriggerUndetectedValues bool `json:"triggerUndetectedValues"`

	//+kubebuilder:default=never
	// Automatically retire the alerts after this time.
	AutoRetireTimeframe AutoRetireTimeframe `json:"autoRetireTimeframe"`
}

// +kubebuilder:validation:XValidation:rule="has(self.errorBudget) != has(self.burnRate)",message="Exactly one of errorBudget or burnRate is required"
type SloThreshold struct {
	SloDefinition SloDefinition `json:"sloDefinition"`

	// +optional
	ErrorBudget *ErrorBudget `json:"errorBudget,omitempty"`

	// +optional
	BurnRate *BurnRate `json:"burnRate,omitempty"`
}

type SloDefinition struct {
	SloRef SloRef `json:"sloRef"`
}

// +kubebuilder:validation:XValidation:rule="has(self.backendRef) != has(self.resourceRef)",message="Exactly one of backendRef or resourceRef must be set"
type SloRef struct {
	// +optional
	BackendRef *SloBackendRef `json:"backendRef,omitempty"`
	// +optional
	ResourceRef *ResourceRef `json:"resourceRef,omitempty"`
}

// +kubebuilder:validation:XValidation:rule="has(self.id) != has(self.name)",message="Exactly one of id or name must be set"
type SloBackendRef struct {
	// +optional
	ID *string `json:"id,omitempty"`
	// +optional
	Name *string `json:"name,omitempty"`
}

type ErrorBudget struct {
	Rules []SloThresholdRule `json:"rules"`
}

type SloThresholdRule struct {
	// Condition to match
	Condition SloThresholdRuleCondition `json:"condition"`
	// Alert overrides.
	// +optional
	Override *AlertOverride `json:"override"`
}

type SloThresholdRuleCondition struct {
	// Threshold to match to.
	Threshold resource.Quantity `json:"threshold"`
}

type BurnRate struct {
	Rules        []BurnRateRule  `json:"rules"`
	BurnRateType SloBurnRateType `json:"type"`
}

// +kubebuilder:validation:XValidation:rule="has(self.single) != has(self.dual)",message="Exactly one of single or dual must be set"
type SloBurnRateType struct {
	// +optional
	Single *SloBurnRateTypeSingle `json:"single"`
	// +optional
	Dual *SloBurnRateTypeDual `json:"dual"`
}

type SloBurnRateTypeSingle struct {
	TimeDuration TimeDuration `json:"timeDuration"`
}

type SloBurnRateTypeDual struct {
	TimeDuration TimeDuration `json:"timeDuration"`
}

type TimeDuration struct {
	Duration int              `json:"duration"`
	Unit     TimeDurationUnit `json:"unit"`
}

type BurnRateRule struct {
	// Condition to match
	Condition BurnRateRuleCondition `json:"condition"`
	// Alert overrides.
	// +optional
	Override *AlertOverride `json:"override"`
}

type BurnRateRuleCondition struct {
	Threshold resource.Quantity `json:"threshold"`
}

// +kubebuilder:validation:Enum=is;includes;endsWith;startsWith
// Operation type for log filters.
type LogFilterOperationType string

// Operation type for log filter values.
const (
	LogFilterOperationTypeIs         LogFilterOperationType = "is"
	LogFilterOperationTypeIncludes   LogFilterOperationType = "includes"
	LogFilterOperationTypeEndWith    LogFilterOperationType = "endsWith"
	LogFilterOperationTypeStartsWith LogFilterOperationType = "startsWith"
)

// +kubebuilder:validation:Enum=unspecified;hours
// Time duration unit for a Burn Rate Slo.
type TimeDurationUnit string

// Operation type for log filter values.
const (
	TimeDurationUnitUnspecified TimeDurationUnit = "unspecified"
	TimeDurationUnitHours       TimeDurationUnit = "hours"
)

// +kubebuilder:validation:Enum=debug;info;warning;error;critical;verbose
// How severe a log is.
type LogSeverity string

// Severity values.
const (
	LogSeverityDebug    LogSeverity = "debug"
	LogSeverityInfo     LogSeverity = "info"
	LogSeverityWarning  LogSeverity = "warning"
	LogSeverityError    LogSeverity = "error"
	LogSeverityCritical LogSeverity = "critical"
	LogSeverityVerbose  LogSeverity = "verbose"
)

// +kubebuilder:validation:Enum=p1;p2;p3;p4;p5
// Alert priorities.
type AlertPriority string

// Priority values.
const (
	AlertPriorityP1 AlertPriority = "p1"
	AlertPriorityP2 AlertPriority = "p2"
	AlertPriorityP3 AlertPriority = "p3"
	AlertPriorityP4 AlertPriority = "p4"
	AlertPriorityP5 AlertPriority = "p5"
)

func NewDefaultAlertStatus() *AlertStatus {
	return &AlertStatus{
		ID: ptr.To(""),
	}
}

// ExtractCreateAccessPolicy returns the access policy to send on create. An empty policy is omitted.
func (in *AlertSpec) ExtractCreateAccessPolicy() *string {
	if ptr.Deref(in.AccessPolicy, "") == "" {
		return nil
	}
	return in.AccessPolicy
}

// ExtractAccessPolicyAction returns the access policy change to send on replace:
// nil leaves the remote policy unchanged, "" deletes it, anything else upserts it.
func (in *AlertSpec) ExtractAccessPolicyAction() *alerts.AccessPolicyAction {
	switch {
	case in.AccessPolicy == nil:
		return nil
	case *in.AccessPolicy == "":
		return &alerts.AccessPolicyAction{Delete: map[string]interface{}{}}
	default:
		return &alerts.AccessPolicyAction{Upsert: in.AccessPolicy}
	}
}

// AccessPolicyMayDenyOperator reports whether the remote alert may carry a policy the operator applied,
// from the status tombstone, the AccessPolicyManagedAnnotation record, or the spec.
//
// Deprecated: the operator no longer uses it. The API answers a policy denial with 403, not 404, so a
// not-found response always means the alert is absent.
func (in *AlertSpec) AccessPolicyMayDenyOperator(managed bool, annotations map[string]string) bool {
	if managed {
		return true
	}
	if _, recorded := annotations[AccessPolicyManagedAnnotation]; recorded {
		return true
	}
	return ptr.Deref(in.AccessPolicy, "") != ""
}

func (in *AlertSpec) ExtractAlertDefProperties(listingAlertsAndWebhooksProperties *GetResourceRefProperties) (*alerts.AlertDefProperties, error) {
	notificationGroup, err := expandNotificationGroup(in.NotificationGroup, listingAlertsAndWebhooksProperties)
	if err != nil {
		return nil, fmt.Errorf("failed to expand notification group: %w", err)
	}

	notificationGroupExcess, err := expandNotificationGroupExcess(in.NotificationGroupExcess, listingAlertsAndWebhooksProperties)
	if err != nil {
		return nil, fmt.Errorf("failed to expand notification group excess: %w", err)
	}

	caseSettings, err := expandCaseSettings(in.CaseSettings, listingAlertsAndWebhooksProperties)
	if err != nil {
		return nil, fmt.Errorf("failed to expand case settings: %w", err)
	}

	priority := AlertPriorityToOpenAPIPriority[in.Priority]

	dataSources := expandAlertDataSources(in.DataSources)

	if logsImmediate := in.TypeDefinition.LogsImmediate; logsImmediate != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_IMMEDIATE_OR_UNSPECIFIED.Ptr(),
			LogsImmediate:           expandLogsImmediate(logsImmediate),
		}, nil
	} else if logsThreshold := in.TypeDefinition.LogsThreshold; logsThreshold != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_THRESHOLD.Ptr(),
			LogsThreshold:           expandLogsThreshold(logsThreshold, priority),
		}, nil
	} else if logsRatioThreshold := in.TypeDefinition.LogsRatioThreshold; logsRatioThreshold != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_RATIO_THRESHOLD.Ptr(),
			LogsRatioThreshold:      expandLogsRatioThreshold(logsRatioThreshold, priority),
		}, nil
	} else if logsTimeRelativeThreshold := in.TypeDefinition.LogsTimeRelativeThreshold; logsTimeRelativeThreshold != nil {
		return &alerts.AlertDefProperties{
			Name:                      alerts.PtrString(in.Name),
			Description:               alerts.PtrString(in.Description),
			Enabled:                   in.Enabled,
			Priority:                  priority.Ptr(),
			GroupByKeys:               in.GroupByKeys,
			DataSources:               dataSources,
			IncidentsSettings:         expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:         notificationGroup,
			NotificationGroupExcess:   notificationGroupExcess,
			CaseSettings:              caseSettings,
			EntityLabels:              in.EntityLabels,
			PhantomMode:               alerts.PtrBool(in.PhantomMode),
			ActiveOn:                  expandAlertSchedule(in.Schedule),
			Type:                      alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_TIME_RELATIVE_THRESHOLD.Ptr(),
			LogsTimeRelativeThreshold: expandLogsTimeRelativeThreshold(logsTimeRelativeThreshold, priority),
		}, nil
	} else if metricThreshold := in.TypeDefinition.MetricThreshold; metricThreshold != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_METRIC_THRESHOLD.Ptr(),
			MetricThreshold:         expandMetricThreshold(metricThreshold, priority),
		}, nil
	} else if tracingThreshold := in.TypeDefinition.TracingThreshold; tracingThreshold != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_TRACING_THRESHOLD.Ptr(),
			TracingThreshold:        expandTracingThreshold(tracingThreshold),
		}, nil
	} else if tracingImmediate := in.TypeDefinition.TracingImmediate; tracingImmediate != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_TRACING_IMMEDIATE.Ptr(),
			TracingImmediate:        expandTracingImmediate(tracingImmediate),
		}, nil
	} else if flow := in.TypeDefinition.Flow; flow != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_FLOW.Ptr(),
			Flow:                    expandFlow(listingAlertsAndWebhooksProperties, flow),
		}, nil
	} else if logsAnomaly := in.TypeDefinition.LogsAnomaly; logsAnomaly != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_ANOMALY.Ptr(),
			LogsAnomaly:             expandLogsAnomaly(logsAnomaly),
		}, nil
	} else if metricAnomaly := in.TypeDefinition.MetricAnomaly; metricAnomaly != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_METRIC_ANOMALY.Ptr(),
			MetricAnomaly:           expandMetricAnomaly(metricAnomaly),
		}, nil
	} else if logsNewValue := in.TypeDefinition.LogsNewValue; logsNewValue != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_NEW_VALUE.Ptr(),
			LogsNewValue:            expandLogsNewValue(logsNewValue),
		}, nil
	} else if logsUniqueCount := in.TypeDefinition.LogsUniqueCount; logsUniqueCount != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_UNIQUE_COUNT.Ptr(),
			LogsUniqueCount:         expandLogsUniqueCount(logsUniqueCount),
		}, nil
	} else if sloThreshold := in.TypeDefinition.SloThreshold; sloThreshold != nil {
		sloThresholdType, err := expandSloThreshold(listingAlertsAndWebhooksProperties, sloThreshold)
		if err != nil {
			return nil, fmt.Errorf("failed to expand SLO threshold: %w", err)
		}
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_SLO_THRESHOLD.Ptr(),
			SloThreshold:            sloThresholdType,
		}, nil
	} else if analyticsResultCount := in.TypeDefinition.AnalyticsResultCount; analyticsResultCount != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_ANALYTICS_RESULT_COUNT.Ptr(),
			AnalyticsResultCount:    expandAnalyticsResultCount(analyticsResultCount, priority),
		}, nil
	} else if analyticsThreshold := in.TypeDefinition.AnalyticsThreshold; analyticsThreshold != nil {
		return &alerts.AlertDefProperties{
			Name:                    alerts.PtrString(in.Name),
			Description:             alerts.PtrString(in.Description),
			Enabled:                 in.Enabled,
			Priority:                priority.Ptr(),
			GroupByKeys:             in.GroupByKeys,
			DataSources:             dataSources,
			IncidentsSettings:       expandIncidentsSettings(in.IncidentsSettings),
			NotificationGroup:       notificationGroup,
			NotificationGroupExcess: notificationGroupExcess,
			CaseSettings:            caseSettings,
			EntityLabels:            in.EntityLabels,
			PhantomMode:             alerts.PtrBool(in.PhantomMode),
			ActiveOn:                expandAlertSchedule(in.Schedule),
			Type:                    alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_ANALYTICS_THRESHOLD.Ptr(),
			AnalyticsThreshold:      expandAnalyticsThreshold(analyticsThreshold, priority),
		}, nil
	}

	return nil, fmt.Errorf("unsupported alert type definition")
}

func expandIncidentsSettings(incidentsSettings *IncidentsSettings) *alerts.AlertDefIncidentSettings {
	if incidentsSettings == nil {
		return nil
	}

	alertDefIncidentSettings := &alerts.AlertDefIncidentSettings{
		NotifyOn: NotifyOnToOpenAPINotifyOn[incidentsSettings.NotifyOn].Ptr(),
	}

	if incidentsSettings.RetriggeringPeriod.Minutes != nil {
		alertDefIncidentSettings.Minutes = incidentsSettings.RetriggeringPeriod.Minutes
	}

	return alertDefIncidentSettings
}

func expandNotificationGroupExcess(excess []NotificationGroup, listingAlertsAndWebhooksProperties *GetResourceRefProperties) ([]alerts.AlertDefNotificationGroup, error) {
	result := make([]alerts.AlertDefNotificationGroup, 0, len(excess))
	var errs error
	for _, group := range excess {
		ng, err := expandNotificationGroup(&group, listingAlertsAndWebhooksProperties)
		if err != nil {
			errs = errors.Join(errs, fmt.Errorf("failed to expand notification group: %w", err))
			continue
		}
		result = append(result, *ng)
	}

	if errs != nil {
		return nil, errs
	}

	return result, nil
}

func expandNotificationGroup(notificationGroup *NotificationGroup, listingAlertsAndWebhooksProperties *GetResourceRefProperties) (*alerts.AlertDefNotificationGroup, error) {
	if notificationGroup == nil {
		return nil, nil
	}

	webhooks, err := expandWebhooksSettings(notificationGroup.Webhooks, listingAlertsAndWebhooksProperties)
	if err != nil {
		return nil, fmt.Errorf("failed to expand webhooks settings: %w", err)
	}

	var destinations []alerts.NotificationDestination
	var router *alerts.NotificationRouter
	if notificationGroup.Destinations != nil {
		destinations, err = expandNotificationDestinations(notificationGroup.Destinations, listingAlertsAndWebhooksProperties)
		if err != nil {
			return nil, fmt.Errorf("failed to expand notification destinations: %w", err)
		}
	} else if notificationGroup.Router != nil {
		notifyOn := NotifyOnToOpenAPINotifyOn[notificationGroup.Router.NotifyOn]
		// An empty router ID tells the API to match Global Routers by the alert's routing labels.
		routerID := "router_default"
		if notificationGroup.Router.Mode == NotificationRouterModeRoutingLabels {
			routerID = ""
		}
		router = &alerts.NotificationRouter{
			Id:       alerts.PtrString(routerID),
			NotifyOn: notifyOn.Ptr(),
		}
	}

	return &alerts.AlertDefNotificationGroup{
		GroupByKeys:  notificationGroup.GroupByKeys,
		Webhooks:     webhooks,
		Destinations: destinations,
		Router:       router,
	}, nil
}

func expandWebhooksSettings(webhooksSettings []WebhookSettings, listingAlertsAndWebhooksProperties *GetResourceRefProperties) ([]alerts.AlertDefWebhooksSettings, error) {
	result := make([]alerts.AlertDefWebhooksSettings, len(webhooksSettings))
	var errs error
	for i, setting := range webhooksSettings {
		expandedWebhookSetting, err := expandWebhookSetting(setting, listingAlertsAndWebhooksProperties)
		if err != nil {
			errs = errors.Join(errs, fmt.Errorf("failed to expand webhook setting: %w", err))
			continue
		}
		result[i] = *expandedWebhookSetting
	}

	if errs != nil {
		return nil, errs
	}
	return result, nil
}

func expandWebhookSetting(webhooksSetting WebhookSettings, listingAlertsAndWebhooksProperties *GetResourceRefProperties) (*alerts.AlertDefWebhooksSettings, error) {
	notifyOn := NotifyOnToOpenAPINotifyOn[webhooksSetting.NotifyOn]
	integration, err := expandIntegration(webhooksSetting.Integration, listingAlertsAndWebhooksProperties)
	if err != nil {
		return nil, fmt.Errorf("failed to expand integration: %w", err)
	}
	return &alerts.AlertDefWebhooksSettings{
		NotifyOn:    notifyOn.Ptr(),
		Integration: integration,
		Minutes:     webhooksSetting.RetriggeringPeriod.Minutes,
	}, nil
}

func expandIntegration(integration IntegrationType, listingWebhooksProperties *GetResourceRefProperties) (*alerts.V3IntegrationType, error) {
	if integrationRef := integration.IntegrationRef; integrationRef != nil {
		var integrationID *int64
		var err error

		if resourceRef := integrationRef.ResourceRef; resourceRef != nil {
			if namespace := resourceRef.Namespace; namespace != nil {
				listingWebhooksProperties.Namespace = *namespace
			}
			integrationID, err = convertCRNameToIntegrationID(resourceRef.Name, listingWebhooksProperties)
			if err != nil {
				return nil, fmt.Errorf("failed to convert CR name to integration ID: %w", err)
			}
		} else if backendRef := integrationRef.BackendRef; backendRef != nil {
			if id := backendRef.ID; id != nil {
				integrationID = id
			} else if name := backendRef.Name; name != nil {
				integrationID, err = convertNameToIntegrationID(*name, listingWebhooksProperties)
				if err != nil {
					return nil, fmt.Errorf("failed to convert name to integration ID: %w", err)
				}
			}
		} else {
			return nil, fmt.Errorf("integration type not found")
		}

		return &alerts.V3IntegrationType{
			IntegrationId: integrationID,
		}, nil
	} else if recipients := integration.Recipients; recipients != nil {
		return &alerts.V3IntegrationType{
			Recipients: &alerts.Recipients{
				Emails: recipients,
			},
		}, nil
	}

	return nil, fmt.Errorf("integration type not found")
}

func convertNameToIntegrationID(name string, properties *GetResourceRefProperties) (*int64, error) {
	if properties.WebhookNameToId == nil {
		if err := fillWebhookNameToId(properties); err != nil {
			return nil, err
		}
	}

	id, ok := properties.WebhookNameToId[name]
	if !ok {
		return nil, fmt.Errorf("webhook %s not found", name)
	}

	return &id, nil
}

func fillWebhookNameToId(properties *GetResourceRefProperties) error {
	log, client, ctx := properties.Log, properties.ClientSet.Webhooks(), properties.Ctx
	log.V(1).Info("Listing webhooks from the backend")
	webhooks, httpResp, err := client.OutgoingWebhooksServiceListAllOutgoingWebhooks(ctx).Execute()
	if err != nil {
		return fmt.Errorf("failed to list webhooks: %w", oapicxsdk.NewAPIError(httpResp, err))
	}

	properties.WebhookNameToId = make(map[string]int64)
	for _, webhook := range webhooks.Deployed {
		properties.WebhookNameToId[webhook.Name] = webhook.ExternalId
	}

	return nil
}

func expandAlertDataSources(dataSources []AlertDataSource) []alerts.AlertDefDataSource {
	if len(dataSources) == 0 {
		return nil
	}

	result := make([]alerts.AlertDefDataSource, len(dataSources))
	for i, dataSource := range dataSources {
		result[i] = alerts.AlertDefDataSource{
			DataSpace: alerts.PtrString(dataSource.DataSpace),
			DataSet:   alerts.PtrString(dataSource.DataSet),
		}
	}

	return result
}

func expandNotificationDestinations(destinations []NotificationDestination, properties *GetResourceRefProperties) ([]alerts.NotificationDestination, error) {
	var result []alerts.NotificationDestination
	for _, destination := range destinations {
		connectorId, err := getResourceID(destination.Connector, properties, utils.ConnectorKind)
		if err != nil {
			return nil, fmt.Errorf("failed to expand connector ID: %w", err)
		}

		var presetId *string
		if destination.Preset != nil {
			id, err := getResourceID(*destination.Preset, properties, utils.PresetKind)
			if err != nil {
				return nil, fmt.Errorf("failed to expand preset ID: %w", err)
			}

			presetId = &id
		}

		triggeredRoutingOverrides := expandRoutingOverrides(destination.TriggeredRoutingOverrides)
		var resolvedRoutingOverrides *alerts.V3SourceOverrides
		if destination.ResolvedRoutingOverrides != nil {
			resolvedRoutingOverrides = expandRoutingOverrides(*destination.ResolvedRoutingOverrides)
		}

		notificationDestination := alerts.NotificationDestination{
			ConnectorId:               alerts.PtrString(connectorId),
			PresetId:                  presetId,
			NotifyOn:                  NotifyOnToOpenAPINotifyOn[destination.NotifyOn].Ptr(),
			RetriggeringPeriodMinutes: destination.RetriggeringPeriodMinutes,
			TriggeredRoutingOverrides: &alerts.NotificationRouting{
				ConfigOverrides: triggeredRoutingOverrides,
			},
			ResolvedRouteOverrides: &alerts.NotificationRouting{
				ConfigOverrides: resolvedRoutingOverrides,
			},
		}

		result = append(result, notificationDestination)
	}

	return result, nil
}

func expandCaseSettings(caseSettings *AlertCaseSettings, properties *GetResourceRefProperties) (*alerts.AlertDefCaseSettings, error) {
	if caseSettings == nil {
		return nil, nil
	}

	var autoResolveMode *alerts.AlertDefCaseAutoResolveMode
	if caseSettings.AutoResolveMode != nil {
		autoResolveMode = CaseAutoResolveModeToOpenAPI[*caseSettings.AutoResolveMode].Ptr()
	}

	var enrichmentQueries []alerts.AlertDefCaseEnrichmentQuery
	if caseSettings.EnrichmentQueries != nil {
		enrichmentQueries = make([]alerts.AlertDefCaseEnrichmentQuery, 0, len(caseSettings.EnrichmentQueries))
	}
	for _, query := range caseSettings.EnrichmentQueries {
		enrichmentQuery := alerts.AlertDefCaseEnrichmentQuery{Query: query.Query}
		if query.Type != nil {
			enrichmentQuery.Type = CaseEnrichmentQueryTypeToOpenAPI[*query.Type].Ptr()
		}
		enrichmentQueries = append(enrichmentQueries, enrichmentQuery)
	}

	var destinations []alerts.AlertDefCaseDestination
	if caseSettings.Destinations != nil {
		destinations = make([]alerts.AlertDefCaseDestination, 0, len(caseSettings.Destinations))
	}
	for _, destination := range caseSettings.Destinations {
		connectorId, err := getResourceID(destination.Connector, properties, utils.ConnectorKind)
		if err != nil {
			return nil, fmt.Errorf("failed to expand case destination connector ID: %w", err)
		}

		var presetId *string
		if destination.Preset != nil {
			id, err := getResourceID(*destination.Preset, properties, utils.PresetKind)
			if err != nil {
				return nil, fmt.Errorf("failed to expand case destination preset ID: %w", err)
			}

			presetId = &id
		}

		destinations = append(destinations, alerts.AlertDefCaseDestination{
			ConnectorId: connectorId,
			PresetId:    presetId,
			Condition:   destination.Condition,

			ConnectorConfigOverrides: extractConnectorOverrides(destination.ConnectorConfigOverrides),
		})
	}

	return &alerts.AlertDefCaseSettings{
		AutoResolveMode:   autoResolveMode,
		EnrichmentQueries: enrichmentQueries,
		Destinations:      destinations,
		Overrides:         expandCaseSettingsOverrides(caseSettings.Overrides),
	}, nil
}

func expandCaseSettingsOverrides(overrides *CaseSettingsOverrides) *alerts.AlertDefCaseSettingsOverrides {
	if overrides == nil {
		return nil
	}

	return &alerts.AlertDefCaseSettingsOverrides{
		Kpi:                expandCaseKpis(overrides.Kpi),
		PriorityEscalation: expandCasePriorityEscalation(overrides.PriorityEscalation),
	}
}

func expandCaseKpis(kpis *CaseKpis) *alerts.AlertDefCaseKpis {
	if kpis == nil {
		return nil
	}

	var thresholds []alerts.AlertDefCaseKpiThreshold
	for _, threshold := range kpis.Thresholds {
		thresholds = append(thresholds, alerts.AlertDefCaseKpiThreshold{
			Type:      CaseKpiTypeToOpenAPI[threshold.Type],
			Priority:  AlertPriorityToOpenAPICasePriority[threshold.Priority],
			Threshold: threshold.Threshold,
			Enabled:   threshold.Enabled,
		})
	}

	return &alerts.AlertDefCaseKpis{Thresholds: thresholds}
}

func expandCasePriorityEscalation(escalation *CasePriorityEscalation) *alerts.AlertDefCasePriorityEscalation {
	if escalation == nil {
		return nil
	}

	var rules []alerts.AlertDefCasePriorityEscalationRule
	for _, rule := range escalation.Rules {
		rules = append(rules, alerts.AlertDefCasePriorityEscalationRule{
			FromPriority: AlertPriorityToOpenAPICasePriority[rule.FromPriority],
			ToPriority:   AlertPriorityToOpenAPICasePriority[rule.ToPriority],
			Period:       rule.Period,
		})
	}

	return &alerts.AlertDefCasePriorityEscalation{
		Enabled: escalation.Enabled,
		Rules:   rules,
	}
}

func expandRoutingOverrides(overrides NotificationRouting) *alerts.V3SourceOverrides {
	if overrides.ConfigOverrides == nil {
		return nil
	}

	connectorOverrides := extractConnectorOverrides(overrides.ConfigOverrides.ConnectorConfigFields)
	presetOverrides := extractPresetOverrides(overrides.ConfigOverrides.MessageConfigFields)

	sourceOverrides := &alerts.V3SourceOverrides{
		ConnectorConfigFields: connectorOverrides,
		MessageConfigFields:   presetOverrides,
		PayloadType:           alerts.PtrString(overrides.ConfigOverrides.PayloadType),
	}

	return sourceOverrides
}

func extractConnectorOverrides(overrides []ConfigField) []alerts.V3ConnectorConfigField {
	var result []alerts.V3ConnectorConfigField
	for _, override := range overrides {
		result = append(result, alerts.V3ConnectorConfigField{
			FieldName: alerts.PtrString(override.FieldName),
			Template:  alerts.PtrString(override.Template),
		})
	}

	return result
}

func extractPresetOverrides(overrides []ConfigField) []alerts.V3MessageConfigField {
	var result []alerts.V3MessageConfigField
	for _, override := range overrides {
		result = append(result, alerts.V3MessageConfigField{
			FieldName: alerts.PtrString(override.FieldName),
			Template:  alerts.PtrString(override.Template),
		})
	}

	return result
}

func getResourceID(ref NCRef, properties *GetResourceRefProperties, kind string) (string, error) {
	if ref.BackendRef != nil {
		return ref.BackendRef.ID, nil
	}
	if ref.ResourceRef != nil {
		return extractIdFromResourceRef(ref.ResourceRef, properties, kind)
	}

	return "", fmt.Errorf("resource reference should have either backendRef or resourceRef")
}

func extractIdFromResourceRef(ref *ResourceRef, properties *GetResourceRefProperties, kind string) (string, error) {
	ctx, namespace := properties.Ctx, properties.Namespace
	if ref.Namespace != nil {
		namespace = *ref.Namespace
	}

	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(schema.GroupVersionKind{
		Group:   utils.CoralogixAPIGroup,
		Kind:    kind,
		Version: utils.V1alpha1APIVersion,
	})

	if err := config.GetClient().Get(ctx, client.ObjectKey{Name: ref.Name, Namespace: namespace}, u); err != nil {
		return "", fmt.Errorf("failed to get resource: %w", err)
	}

	if !config.GetConfig().Selector.Matches(u.GetLabels(), u.GetNamespace()) {
		return "", fmt.Errorf("resource %s does not match selector", u.GetName())
	}

	id, found, err := unstructured.NestedString(u.Object, "status", "id")
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("resource %s does not have an ID populated", u.GetName())
	}

	return id, nil
}

func expandAlertSchedule(alertSchedule *AlertSchedule) *alerts.ActivitySchedule {
	if alertSchedule == nil {
		return nil
	}

	daysOfWeek := expandDaysOfWeek(alertSchedule.ActiveOn.DayOfWeek)
	start := expandTime(alertSchedule.ActiveOn.StartTime)
	end := expandTime(alertSchedule.ActiveOn.EndTime)

	// With an IANA time zone, the API applies the zone, so the window is sent as it is.
	if zone := alertSchedule.ActiveOn.TimeZone; zone != nil {
		return &alerts.ActivitySchedule{
			DayOfWeek: daysOfWeek,
			StartTime: start,
			EndTime:   end,
			TimeZone:  alerts.PtrString(string(*zone)),
		}
	}

	utc := extractUTC(alertSchedule.TimeZone)
	start, end, daysOfWeek = convertTimeFramesToGMT(start, end, daysOfWeek, utc)

	return &alerts.ActivitySchedule{
		DayOfWeek: daysOfWeek,
		StartTime: start,
		EndTime:   end,
	}
}

func extractUTC(timeZone TimeZone) int32 {
	parts := strings.Split(string(timeZone), "UTC")
	if len(parts) < 2 {
		return 0
	}
	utcStr := parts[1]
	utc, err := strconv.Atoi(utcStr)
	if err != nil {
		return 0
	}
	return int32(utc)
}

func expandTime(time *TimeOfDay) *alerts.TimeOfDay {
	if time == nil {
		return nil
	}

	timeArr := strings.Split(string(*time), ":")
	hours, _ := strconv.Atoi(timeArr[0])
	minutes, _ := strconv.Atoi(timeArr[1])

	return &alerts.TimeOfDay{
		Hours:   alerts.PtrInt32(int32(hours)),
		Minutes: alerts.PtrInt32(int32(minutes)),
	}
}

func convertTimeFramesToGMT(start, end *alerts.TimeOfDay, daysOfWeek []alerts.DayOfWeek, utc int32) (*alerts.TimeOfDay, *alerts.TimeOfDay, []alerts.DayOfWeek) {
	var dayToIndex = map[alerts.DayOfWeek]int{
		alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED: 0,
		alerts.DAYOFWEEK_DAY_OF_WEEK_TUESDAY:               1,
		alerts.DAYOFWEEK_DAY_OF_WEEK_WEDNESDAY:             2,
		alerts.DAYOFWEEK_DAY_OF_WEEK_THURSDAY:              3,
		alerts.DAYOFWEEK_DAY_OF_WEEK_FRIDAY:                4,
		alerts.DAYOFWEEK_DAY_OF_WEEK_SATURDAY:              5,
		alerts.DAYOFWEEK_DAY_OF_WEEK_SUNDAY:                6,
	}

	var indexToDay = []alerts.DayOfWeek{
		alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED,
		alerts.DAYOFWEEK_DAY_OF_WEEK_TUESDAY,
		alerts.DAYOFWEEK_DAY_OF_WEEK_WEDNESDAY,
		alerts.DAYOFWEEK_DAY_OF_WEEK_THURSDAY,
		alerts.DAYOFWEEK_DAY_OF_WEEK_FRIDAY,
		alerts.DAYOFWEEK_DAY_OF_WEEK_SATURDAY,
		alerts.DAYOFWEEK_DAY_OF_WEEK_SUNDAY,
	}
	daysOfWeekOffset := daysOfWeekOffsetToGMT(start, utc)
	start.Hours = alerts.PtrInt32(convertUtcToGmt(start.GetHours(), utc))
	end.Hours = alerts.PtrInt32(convertUtcToGmt(end.GetHours(), utc))
	if daysOfWeekOffset != 0 {
		for i, d := range daysOfWeek {
			idx := (dayToIndex[d] + int(daysOfWeekOffset) + 7) % 7
			daysOfWeek[i] = indexToDay[idx]
		}
	}

	return start, end, daysOfWeek
}

// daysOfWeekOffsetToGMT returns the number of days that the start time moves when it goes from the UTC
// offset to UTC: -1 when it falls on the previous day, 1 on the next day. The division rounds down, because
// Go integer division rounds toward zero and would give 0 for a start time that moves back past midnight.
func daysOfWeekOffsetToGMT(start *alerts.TimeOfDay, utc int32) int32 {
	hours := start.GetHours() - utc
	days := hours / 24
	if hours%24 != 0 && hours < 0 {
		days--
	}
	return days
}

func convertUtcToGmt(hours, utc int32) int32 {
	hours -= utc
	if hours < 0 {
		hours += 24
	} else if hours >= 24 {
		hours -= 24
	}

	return hours
}

func expandDaysOfWeek(week []DayOfWeek) []alerts.DayOfWeek {
	result := make([]alerts.DayOfWeek, len(week))
	for i, d := range week {
		result[i] = DaysOfWeekToOpenAPIDayOfWeek[d]
	}

	return result
}

func expandSloThreshold(listingSloProperties *GetResourceRefProperties, sloThreshold *SloThreshold) (*alerts.SloThresholdType, error) {
	sloId, err := getSloId(listingSloProperties, sloThreshold.SloDefinition.SloRef)
	if err != nil {
		return nil, fmt.Errorf("failed to get SLO ID: %w", err)
	}
	return expandSloThresholdType(sloId, sloThreshold)
}

func getSloId(listingSloProperties *GetResourceRefProperties, sloRef SloRef) (string, error) {
	if backendRef := sloRef.BackendRef; backendRef != nil {
		if backendRef.ID != nil {
			return *backendRef.ID, nil
		} else if name := backendRef.Name; name != nil {
			return convertSloBackendNameToId(listingSloProperties, name)
		}
		return "", fmt.Errorf("SLO backend reference must have either ID or Name")
	} else if resourceRef := sloRef.ResourceRef; resourceRef != nil {
		if namespace := resourceRef.Namespace; namespace != nil {
			listingSloProperties.Namespace = *namespace
		}
		return convertSloCrNameToID(listingSloProperties, resourceRef.Name)
	}
	return "", fmt.Errorf("SLO reference must have either backendRef or resourceRef")
}

func convertSloBackendNameToId(listingSloProperties *GetResourceRefProperties, name *string) (string, error) {
	listingSloProperties.Log.V(1).Info("Listing SLOs from the backend")
	filters := []slos.SloFilter{
		{
			Field: &slos.SloFilterField{
				ConstFilter: slos.SLOCONSTANTFILTERFIELD_SLO_CONST_FILTER_FIELD_SLO_NAME.Ptr(),
			},
			Predicate: &slos.SloFilterPredicate{
				Is: &slos.IsFilterPredicate{
					StringValues: &slos.StringValues{
						Values: []string{*name},
					},
				},
			},
		},
	}
	listResp, httpResp, err := listingSloProperties.ClientSet.SLOs().
		SlosServiceListSlos(listingSloProperties.Ctx).
		Filters(filters).
		Execute()
	if err != nil {
		return "", fmt.Errorf("failed to list SLOs: %w", oapicxsdk.NewAPIError(httpResp, err))
	}
	for _, slo := range listResp.Slos {
		if slo.Name == *name && slo.Id != nil {
			return *slo.Id, nil
		}
	}
	return "", fmt.Errorf("SLO with name %s not found", *name)
}

func convertSloCrNameToID(listingSloProperties *GetResourceRefProperties, sloCrName string) (string, error) {
	ctx, namespace := listingSloProperties.Ctx, listingSloProperties.Namespace
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(schema.GroupVersionKind{
		Group:   utils.CoralogixAPIGroup,
		Kind:    "SLO",
		Version: utils.V1alpha1APIVersion,
	})

	if err := config.GetClient().Get(ctx, client.ObjectKey{Name: sloCrName, Namespace: namespace}, u); err != nil {
		return "", fmt.Errorf("failed to get slo, name: %s, namespace: %s, error: %w", sloCrName, namespace, err)
	}

	if !config.GetConfig().Selector.Matches(u.GetLabels(), u.GetNamespace()) {
		return "", fmt.Errorf("slo %s does not match selector", u.GetName())
	}

	id, found, err := unstructured.NestedString(u.Object, "status", "id")
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("status.id not found")
	}

	return id, nil
}

func expandSloThresholdType(sloId string, sloThreshold *SloThreshold) (*alerts.SloThresholdType, error) {
	if errorBudget := sloThreshold.ErrorBudget; errorBudget != nil {
		return &alerts.SloThresholdType{
			ErrorBudget: &alerts.ErrorBudgetThreshold{
				Rules: expandSloErrorBudgetRules(errorBudget.Rules),
			},
			SloDefinition: &alerts.V3SloDefinition{
				SloId: alerts.PtrString(sloId),
			},
		}, nil
	} else if burnRate := sloThreshold.BurnRate; burnRate != nil {
		return &alerts.SloThresholdType{
			BurnRate: expandSloBurnRate(*burnRate),
			SloDefinition: &alerts.V3SloDefinition{
				SloId: alerts.PtrString(sloId),
			},
		}, nil
	}

	return nil, fmt.Errorf("unsupported SLO threshold type")
}

func expandSloErrorBudgetRules(rules []SloThresholdRule) []alerts.SloThresholdRule {
	result := make([]alerts.SloThresholdRule, 0, len(rules))
	for _, rule := range rules {
		result = append(result, *expandSloThresholdRule(rule))
	}
	return result
}

func expandSloThresholdRule(rule SloThresholdRule) *alerts.SloThresholdRule {
	return &alerts.SloThresholdRule{
		Condition: expandSloThresholdRuleCondition(rule.Condition),
		Override:  expandAlertOverride(rule.Override, alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P1),
	}
}

func expandSloThresholdRuleCondition(condition SloThresholdRuleCondition) *alerts.SloThresholdCondition {
	return &alerts.SloThresholdCondition{
		Threshold: alerts.PtrFloat64(condition.Threshold.AsApproximateFloat64()),
	}
}

func expandSloBurnRate(burnRate BurnRate) *alerts.BurnRateThreshold {
	if burnRate.BurnRateType.Single != nil {
		duration := strconv.Itoa(burnRate.BurnRateType.Single.TimeDuration.Duration)
		return &alerts.BurnRateThreshold{
			Rules: expandSloBurnRateRules(burnRate.Rules),
			Single: &alerts.BurnRateTypeSingle{
				TimeDuration: &alerts.TimeDuration{
					Unit:     expandDurationUnit(burnRate.BurnRateType.Single.TimeDuration.Unit),
					Duration: &duration,
				},
			},
		}
	}
	duration := strconv.Itoa(burnRate.BurnRateType.Dual.TimeDuration.Duration)
	return &alerts.BurnRateThreshold{
		Rules: expandSloBurnRateRules(burnRate.Rules),
		Dual: &alerts.BurnRateTypeDual{
			TimeDuration: &alerts.TimeDuration{
				Duration: &duration,
				Unit:     expandDurationUnit(burnRate.BurnRateType.Dual.TimeDuration.Unit),
			},
		},
	}
}

func expandDurationUnit(durationUnit TimeDurationUnit) *alerts.DurationUnit {
	if durationUnit == TimeDurationUnitHours {
		return alerts.DURATIONUNIT_DURATION_UNIT_HOURS.Ptr()
	}
	return alerts.DURATIONUNIT_DURATION_UNIT_UNSPECIFIED.Ptr()
}

func expandSloBurnRateRules(rules []BurnRateRule) []alerts.SloThresholdRule {
	result := make([]alerts.SloThresholdRule, 0, len(rules))
	for _, rule := range rules {
		result = append(result, *expandSloBurnRateRule(rule))
	}
	return result
}

func expandSloBurnRateRule(rule BurnRateRule) *alerts.SloThresholdRule {
	return &alerts.SloThresholdRule{
		Condition: expandSloBurnRateRuleCondition(rule.Condition),
		Override:  expandAlertOverride(rule.Override, alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P1),
	}
}

func expandSloBurnRateRuleCondition(condition BurnRateRuleCondition) *alerts.SloThresholdCondition {
	return &alerts.SloThresholdCondition{
		Threshold: alerts.PtrFloat64(condition.Threshold.AsApproximateFloat64()),
	}
}

func expandLogsUniqueCount(uniqueCount *LogsUniqueCount) *alerts.LogsUniqueCountType {
	return &alerts.LogsUniqueCountType{
		LogsFilter:                  expandLogsFilter(uniqueCount.LogsFilter),
		Rules:                       expandLogsUniqueCountRules(uniqueCount.Rules),
		NotificationPayloadFilter:   uniqueCount.NotificationPayloadFilter,
		MaxUniqueCountPerGroupByKey: alerts.PtrString(strconv.FormatUint(*uniqueCount.MaxUniqueCountPerGroupByKey, 10)),
		UniqueCountKeypath:          alerts.PtrString(uniqueCount.UniqueCountKeypath),
	}
}

func expandLogsUniqueCountRules(rules []LogsUniqueCountRule) []alerts.LogsUniqueCountRule {
	result := make([]alerts.LogsUniqueCountRule, len(rules))
	for i := range rules {
		result[i] = *expandLogsUniqueCountRule(rules[i])
	}

	return result
}

func expandLogsUniqueCountRule(rule LogsUniqueCountRule) *alerts.LogsUniqueCountRule {
	return &alerts.LogsUniqueCountRule{
		Condition: expandLogsUniqueCountCondition(rule.Condition),
	}
}

func expandLogsUniqueCountCondition(condition LogsUniqueCountCondition) *alerts.LogsUniqueCountCondition {
	return &alerts.LogsUniqueCountCondition{
		MaxUniqueCount: alerts.PtrString(strconv.FormatInt(condition.Threshold, 10)),
		TimeWindow:     expandLogsUniqueCountTimeWindow(condition.TimeWindow),
	}
}

func expandLogsUniqueCountTimeWindow(timeWindow LogsUniqueCountTimeWindow) *alerts.LogsUniqueValueTimeWindow {
	return &alerts.LogsUniqueValueTimeWindow{
		LogsUniqueValueTimeWindowSpecificValue: LogsUniqueCountTimeWindowValueToOpenAPI[timeWindow.SpecificValue].Ptr(),
	}
}

func expandLogsNewValue(logsNewValue *LogsNewValue) *alerts.LogsNewValueType {
	return &alerts.LogsNewValueType{
		LogsFilter:                expandLogsFilter(logsNewValue.LogsFilter),
		Rules:                     expandLogsNewValueRules(logsNewValue.Rules),
		NotificationPayloadFilter: logsNewValue.NotificationPayloadFilter,
	}
}

func expandLogsNewValueRules(rules []LogsNewValueRule) []alerts.LogsNewValueRule {
	result := make([]alerts.LogsNewValueRule, len(rules))
	for i := range rules {
		result[i] = *expandLogsNewValueRule(rules[i])
	}

	return result
}

func expandLogsNewValueRule(rule LogsNewValueRule) *alerts.LogsNewValueRule {
	return &alerts.LogsNewValueRule{
		Condition: expandLogsNewValueRuleCondition(rule.Condition),
	}
}

func expandLogsNewValueRuleCondition(condition LogsNewValueRuleCondition) *alerts.LogsNewValueCondition {
	return &alerts.LogsNewValueCondition{
		KeypathToTrack: alerts.PtrString(condition.KeypathToTrack),
		TimeWindow:     expandLogsNewValueTimeWindow(condition.TimeWindow),
	}
}

func expandLogsNewValueTimeWindow(timeWindow LogsNewValueTimeWindow) *alerts.LogsNewValueTimeWindow {
	return &alerts.LogsNewValueTimeWindow{
		LogsNewValueTimeWindowSpecificValue: LogsNewValueTimeWindowValueToOpenAPI[timeWindow.SpecificValue].Ptr(),
	}
}

func expandMetricAnomaly(metricAnomaly *MetricAnomaly) *alerts.MetricAnomalyType {
	return &alerts.MetricAnomalyType{
		MetricFilter: &alerts.MetricFilter{
			Promql: alerts.PtrString(metricAnomaly.MetricFilter.Promql),
		},
		Rules:                expandMetricAnomalyRules(metricAnomaly.Rules),
		EvaluationDelayMs:    metricAnomaly.EvaluationDelayMs,
		AnomalyAlertSettings: expandAnomalyAlertSettings(metricAnomaly.AnomalyAlertSettings),
	}
}

func expandMetricAnomalyRules(rules []MetricAnomalyRule) []alerts.MetricAnomalyRule {
	result := make([]alerts.MetricAnomalyRule, len(rules))
	for i := range rules {
		result[i] = *expandMetricAnomalyRule(rules[i])
	}
	return result
}

func expandMetricAnomalyRule(rule MetricAnomalyRule) *alerts.MetricAnomalyRule {
	return &alerts.MetricAnomalyRule{
		Condition: expandMetricAnomalyCondition(rule.Condition),
	}
}

func expandMetricAnomalyCondition(condition MetricAnomalyCondition) *alerts.MetricAnomalyCondition {
	return &alerts.MetricAnomalyCondition{
		Threshold:           alerts.PtrFloat64(condition.Threshold.AsApproximateFloat64()),
		ForOverPct:          alerts.PtrInt64(condition.ForOverPct),
		OfTheLast:           expandAnomalyMetricTimeWindow(condition.OfTheLast),
		MinNonNullValuesPct: alerts.PtrInt64(condition.MinNonNullValuesPct),
		ConditionType:       MetricAnomalyConditionTypeToOpenAPI[condition.ConditionType].Ptr(),
	}
}

func expandLogsAnomaly(anomaly *LogsAnomaly) *alerts.LogsAnomalyType {
	return &alerts.LogsAnomalyType{
		LogsFilter:                expandLogsFilter(anomaly.LogsFilter),
		Rules:                     expandLogsAnomalyRules(anomaly.Rules),
		NotificationPayloadFilter: anomaly.NotificationPayloadFilter,
		EvaluationDelayMs:         anomaly.EvaluationDelayMs,
		AnomalyAlertSettings:      expandAnomalyAlertSettings(anomaly.AnomalyAlertSettings),
	}
}

func expandAnomalyAlertSettings(settings *AnomalyAlertSettings) *alerts.AnomalyAlertSettings {
	if settings == nil {
		return nil
	}

	return &alerts.AnomalyAlertSettings{
		PercentageOfDeviation: alerts.PtrFloat32(float32(settings.PercentageOfDeviation.AsApproximateFloat64())),
	}
}

func expandLogsAnomalyRules(rules []LogsAnomalyRule) []alerts.LogsAnomalyRule {
	result := make([]alerts.LogsAnomalyRule, len(rules))
	for i := range rules {
		result[i] = *expandLogsAnomalyRule(rules[i])
	}

	return result
}

func expandLogsAnomalyRule(rule LogsAnomalyRule) *alerts.LogsAnomalyRule {
	return &alerts.LogsAnomalyRule{
		Condition: expandLogsAnomalyRuleCondition(rule.Condition),
	}
}

func expandLogsAnomalyRuleCondition(condition LogsAnomalyCondition) *alerts.LogsAnomalyCondition {
	conditionType := alerts.LOGSANOMALYCONDITIONTYPE_LOGS_ANOMALY_CONDITION_TYPE_MORE_THAN_USUAL_OR_UNSPECIFIED
	if ct, ok := LogsAnomalyConditionTypeToOpenAPI[condition.ConditionType]; ok {
		conditionType = ct
	}

	return &alerts.LogsAnomalyCondition{
		MinimumThreshold: alerts.PtrFloat64(condition.MinimumThreshold.AsApproximateFloat64()),
		TimeWindow:       expandLogsTimeWindow(condition.TimeWindow),
		ConditionType:    conditionType.Ptr(),
	}
}

func expandFlow(listingAlertsProperties *GetResourceRefProperties, flow *Flow) *alerts.FlowType {
	return &alerts.FlowType{
		Stages:             expandFlowStages(listingAlertsProperties, flow.Stages),
		EnforceSuppression: alerts.PtrBool(flow.EnforceSuppression),
	}
}

func expandFlowStages(listingAlertsProperties *GetResourceRefProperties, stages []FlowStage) []alerts.FlowStages {
	result := make([]alerts.FlowStages, len(stages))
	for i, stage := range stages {
		result[i] = *expandFlowStage(listingAlertsProperties, stage)
	}

	return result
}

func expandFlowStage(listingAlertsProperties *GetResourceRefProperties, stage FlowStage) *alerts.FlowStages {
	return &alerts.FlowStages{
		FlowStagesGroups: expandFlowStagesType(listingAlertsProperties, stage.FlowStagesType),
		TimeframeMs:      alerts.PtrString(strconv.FormatInt(stage.TimeframeMs, 10)),
		TimeframeType:    TimeframeTypeToOpenAPI[stage.TimeframeType].Ptr(),
	}
}

func expandFlowStagesType(listingAlertsProperties *GetResourceRefProperties, stagesType FlowStagesType) *alerts.FlowStagesGroups {
	return &alerts.FlowStagesGroups{
		Groups: expandFlowStagesGroups(listingAlertsProperties, stagesType.Groups),
	}
}

func expandFlowStagesGroups(listingAlertsProperties *GetResourceRefProperties, groups []FlowStageGroup) []alerts.FlowStagesGroup {
	result := make([]alerts.FlowStagesGroup, len(groups))
	for i, group := range groups {
		result[i] = *expandFlowStagesGroup(listingAlertsProperties, group)
	}

	return result
}

func expandFlowStagesGroup(listingWebhooksProperties *GetResourceRefProperties, group FlowStageGroup) *alerts.FlowStagesGroup {
	return &alerts.FlowStagesGroup{
		AlertDefs: expandFlowStagesGroupsAlertDefs(listingWebhooksProperties, group.AlertDefs),
		NextOp:    FlowStageGroupNextOpToOpenAPI[group.NextOp].Ptr(),
		AlertsOp:  FlowStageGroupAlertsOpToOpenAPI[group.AlertsOp].Ptr(),
	}
}

func expandFlowStagesGroupsAlertDefs(listingAlertsProperties *GetResourceRefProperties, alertDefs []FlowStagesGroupsAlertDefs) []alerts.FlowStagesGroupsAlertDefs {
	result := make([]alerts.FlowStagesGroupsAlertDefs, len(alertDefs))
	var errs error
	for i := range alertDefs {
		expandedAlertDef, err := expandFlowStagesGroupsAlertDef(listingAlertsProperties, alertDefs[i])
		if err != nil {
			errs = errors.Join(errs, err)
			continue
		}
		result[i] = *expandedAlertDef
	}

	return result
}

func expandFlowStagesGroupsAlertDef(listingAlertsProperties *GetResourceRefProperties, defs FlowStagesGroupsAlertDefs) (*alerts.FlowStagesGroupsAlertDefs, error) {
	id, err := expandAlertRef(listingAlertsProperties, defs.AlertRef)
	if err != nil {
		return nil, err
	}

	return &alerts.FlowStagesGroupsAlertDefs{
		Id:  alerts.PtrString(id),
		Not: alerts.PtrBool(defs.Not),
	}, nil
}

func expandAlertRef(listingAlertsProperties *GetResourceRefProperties, ref AlertRef) (string, error) {
	if backendRef := ref.BackendRef; backendRef != nil {
		if id := backendRef.ID; id != nil {
			return *id, nil
		} else if name := backendRef.Name; name != nil {
			return convertAlertNameToID(listingAlertsProperties, *name)
		}
	} else if resourceRef := ref.ResourceRef; resourceRef != nil {
		if namespace := resourceRef.Namespace; namespace != nil {
			listingAlertsProperties.Namespace = *namespace
		}
		return convertAlertCrNameToID(listingAlertsProperties, resourceRef.Name)
	}

	return "", fmt.Errorf("alert ref not found")
}

func convertAlertCrNameToID(listingAlertsProperties *GetResourceRefProperties, alertCrName string) (string, error) {
	ctx, namespace := listingAlertsProperties.Ctx, listingAlertsProperties.Namespace
	alertCR := &Alert{}
	err := config.GetClient().Get(ctx, client.ObjectKey{Name: alertCrName, Namespace: namespace}, alertCR)
	if err != nil {
		return "", fmt.Errorf("failed to get alert %w", err)
	}

	if alertCR.Status.ID == nil {
		return "", fmt.Errorf("alert with name %s has no ID", alertCrName)
	}

	return *alertCR.Status.ID, nil
}

func convertAlertNameToID(listingAlertsProperties *GetResourceRefProperties, alertName string) (string, error) {
	if listingAlertsProperties.AlertNameToId == nil {
		listingAlertsProperties.AlertNameToId = make(map[string]string)
		log, alertsClient, ctx := listingAlertsProperties.Log, listingAlertsProperties.ClientSet.Alerts(), listingAlertsProperties.Ctx
		log.V(1).Info("Listing all alerts")
		listAlertsResp, httpResp, err := alertsClient.AlertDefsServiceListAlertDefs(ctx).Execute()
		if err != nil {
			return "", fmt.Errorf("failed to list all alerts %w", oapicxsdk.NewAPIError(httpResp, err))
		}

		for _, alert := range listAlertsResp.GetAlertDefs() {
			props := alert.GetAlertDefProperties()
			if props.Name == nil {
				log.V(1).Info("Skipping alert with missing name", "alertID", alert.GetId())
				continue
			}

			listingAlertsProperties.AlertNameToId[*props.Name] = alert.GetId()
		}
	}

	alertID, ok := listingAlertsProperties.AlertNameToId[alertName]
	if !ok {
		return "", fmt.Errorf("alert with name %s not found", alertName)
	}

	return alertID, nil
}

func expandTracingThreshold(tracingThreshold *TracingThreshold) *alerts.TracingThresholdType {
	tracingThresholdType := &alerts.TracingThresholdType{
		Rules:                     expandTracingThresholdRules(tracingThreshold.Rules),
		NotificationPayloadFilter: tracingThreshold.NotificationPayloadFilter,
	}

	if tracingFilter := tracingThreshold.TracingFilter; tracingFilter != nil {
		tracingThresholdType.TracingFilter = expandTracingFilter(tracingFilter)
	}

	return tracingThresholdType
}

func expandTracingImmediate(tracingImmediate *TracingImmediate) *alerts.TracingImmediateType {
	result := &alerts.TracingImmediateType{
		NotificationPayloadFilter: tracingImmediate.NotificationPayloadFilter,
	}

	if tracingFilter := tracingImmediate.TracingFilter; tracingFilter != nil {
		result.TracingFilter = expandTracingFilter(tracingFilter)
	}

	return result
}

func expandTracingFilter(filter *TracingFilter) *alerts.TracingFilter {
	if filter == nil {
		return nil
	}

	return &alerts.TracingFilter{
		SimpleFilter: expandTracingSimpleFilter(filter.Simple),
	}
}

func expandTracingSimpleFilter(filter *TracingSimpleFilter) *alerts.TracingSimpleFilter {
	var latencyThresholdStr string
	if filter.LatencyThresholdMs != nil {
		latencyThresholdStr = strconv.FormatUint(*filter.LatencyThresholdMs, 10)
	}

	return &alerts.TracingSimpleFilter{
		TracingLabelFilters: expandTracingLabelFilters(filter.TracingLabelFilters),
		LatencyThresholdMs:  alerts.PtrString(latencyThresholdStr),
	}
}

func expandTracingLabelFilters(filters *TracingLabelFilters) *alerts.TracingLabelFilters {
	if filters == nil {
		return nil
	}

	return &alerts.TracingLabelFilters{
		ApplicationName: expandTracingFilterTypes(filters.ApplicationName),
		SubsystemName:   expandTracingFilterTypes(filters.SubsystemName),
		ServiceName:     expandTracingFilterTypes(filters.ServiceName),
		OperationName:   expandTracingFilterTypes(filters.OperationName),
		SpanFields:      expandTracingSpanFieldsFilterTypes(filters.SpanFields),
	}
}

func expandTracingFilterTypes(filters []TracingFilterType) []alerts.TracingFilterType {
	result := make([]alerts.TracingFilterType, len(filters))
	for i := range filters {
		result[i] = *expandTracingFilterType(filters[i])
	}

	return result
}

func expandTracingFilterType(filterType TracingFilterType) *alerts.TracingFilterType {
	return &alerts.TracingFilterType{
		Values:    filterType.Values,
		Operation: TracingFilterOperationTypeToOpenAPI[filterType.Operation].Ptr(),
	}
}

func expandTracingSpanFieldsFilterTypes(fields []TracingSpanFieldsFilterType) []alerts.TracingSpanFieldsFilterType {
	result := make([]alerts.TracingSpanFieldsFilterType, len(fields))
	for i := range fields {
		result[i] = *expandTracingSpanFieldsFilterType(fields[i])
	}

	return result
}

func expandTracingSpanFieldsFilterType(filterType TracingSpanFieldsFilterType) *alerts.TracingSpanFieldsFilterType {
	return &alerts.TracingSpanFieldsFilterType{
		Key:        alerts.PtrString(filterType.Key),
		FilterType: expandTracingFilterType(filterType.FilterType),
	}
}

func expandTracingThresholdRules(rules []TracingThresholdRule) []alerts.TracingThresholdRule {
	result := make([]alerts.TracingThresholdRule, len(rules))
	for i := range rules {
		result[i] = *expandTracingThresholdRule(rules[i])
	}

	return result
}

func expandTracingThresholdRule(rule TracingThresholdRule) *alerts.TracingThresholdRule {
	return &alerts.TracingThresholdRule{
		Condition: expandTracingThresholdCondition(rule.Condition),
	}
}

func expandTracingThresholdCondition(condition TracingThresholdRuleCondition) *alerts.TracingThresholdCondition {
	conditionType := alerts.TRACINGTHRESHOLDCONDITIONTYPE_TRACING_THRESHOLD_CONDITION_TYPE_MORE_THAN_OR_UNSPECIFIED
	if ct, ok := TracingThresholdConditionTypeToOpenAPI[condition.ConditionType]; ok {
		conditionType = ct
	}

	return &alerts.TracingThresholdCondition{
		SpanAmount:    alerts.PtrFloat64(condition.SpanAmount.AsApproximateFloat64()),
		TimeWindow:    expandTracingTimeWindow(condition.TimeWindow),
		ConditionType: conditionType.Ptr(),
	}
}

func expandTracingTimeWindow(timeWindow TracingTimeWindow) *alerts.TracingTimeWindow {
	return &alerts.TracingTimeWindow{
		TracingTimeWindowValue: TracingTimeWindowSpecificValueToOpenAPI[timeWindow.SpecificValue].Ptr(),
	}
}

func expandMetricThreshold(threshold *MetricThreshold, priority alerts.AlertDefPriority) *alerts.MetricThresholdType {
	thresholdType := &alerts.MetricThresholdType{
		MetricFilter:               expandMetricFilter(threshold.MetricFilter),
		Rules:                      expandMetricThresholdRules(threshold.Rules, priority),
		UndetectedValuesManagement: expandUndetectedValuesManagement(threshold.UndetectedValuesManagement),
		NoDataPolicy:               expandNoDataPolicy(threshold.NoDataPolicy),
		EvaluationDelayMs:          threshold.EvaluationDelayMs,
	}

	missingValues := expandMetricMissingValues(&threshold.MissingValues)
	if missingValues != nil {
		thresholdType.MissingValues = missingValues
	}

	return thresholdType
}

func expandAnalyticsResultCount(resultCount *AnalyticsResultCount, priority alerts.AlertDefPriority) *alerts.AnalyticsResultCountType {
	resultCountType := &alerts.AnalyticsResultCountType{
		DataprimeQuery:          expandDataprimeQuery(resultCount.DataprimeQuery),
		Rules:                   expandAnalyticsResultCountRules(resultCount.Rules, priority),
		TimeframeMinutes:        alerts.PtrInt32(resultCount.TimeframeMinutes),
		EvaluationPeriodMinutes: resultCount.EvaluationPeriodMinutes,
		EvaluationDelayMs:       resultCount.EvaluationDelayMs,
		NoDataPolicy:            expandNoDataPolicy(resultCount.NoDataPolicy),
	}
	if resultCount.Operator != nil {
		resultCountType.Operator = AnalyticsThresholdOperatorToOpenAPI[*resultCount.Operator].Ptr()
	}

	return resultCountType
}

func expandAnalyticsResultCountRules(rules []AnalyticsResultCountRule, priority alerts.AlertDefPriority) []alerts.AnalyticsResultCountRule {
	if len(rules) == 0 {
		return nil
	}
	result := make([]alerts.AnalyticsResultCountRule, len(rules))
	for i := range rules {
		result[i] = alerts.AnalyticsResultCountRule{Override: *expandAlertOverride(rules[i].Override, priority)}
		if condition := rules[i].Condition; condition != nil {
			result[i].Condition = &alerts.AnalyticsResultCountRuleCondition{
				CountThreshold: condition.CountThreshold,
				Expression:     condition.Expression,
			}
		}
	}

	return result
}

func expandAnalyticsThreshold(threshold *AnalyticsThreshold, priority alerts.AlertDefPriority) *alerts.AnalyticsThresholdType {
	thresholdType := &alerts.AnalyticsThresholdType{
		DataprimeQuery:          expandDataprimeQuery(threshold.DataprimeQuery),
		Rules:                   expandAnalyticsThresholdRules(threshold.Rules, priority),
		TargetColumn:            threshold.TargetColumn,
		TimeframeMinutes:        alerts.PtrInt32(threshold.TimeframeMinutes),
		EvaluationPeriodMinutes: threshold.EvaluationPeriodMinutes,
		// UseRowsAsPermutations is not sent: the API derives it from the group-by keys of the query.
		EvaluationDelayMs: threshold.EvaluationDelayMs,
		NoDataPolicy:      expandNoDataPolicy(threshold.NoDataPolicy),
	}

	if threshold.Operator != nil {
		thresholdType.Operator = AnalyticsThresholdOperatorToOpenAPI[*threshold.Operator].Ptr()
	}

	return thresholdType
}

func expandDataprimeQuery(query DataprimeQuery) *alerts.DataprimeAlertQuery {
	return &alerts.DataprimeAlertQuery{
		Query: alerts.PtrString(query.Query),
	}
}

func expandAnalyticsThresholdRules(rules []AnalyticsThresholdRule, priority alerts.AlertDefPriority) []alerts.AnalyticsThresholdRule {
	result := make([]alerts.AnalyticsThresholdRule, len(rules))
	for i := range rules {
		result[i] = alerts.AnalyticsThresholdRule{
			Condition: &alerts.AnalyticsThresholdRuleCondition{
				Threshold: alerts.PtrFloat64(rules[i].Condition.Threshold.AsApproximateFloat64()),
			},
			Override: expandAlertOverride(rules[i].Override, priority),
		}
	}

	return result
}

func expandMetricFilter(metricFilter MetricFilter) *alerts.MetricFilter {
	return &alerts.MetricFilter{
		Promql: alerts.PtrString(metricFilter.Promql),
	}
}

func expandMetricThresholdRules(rules []MetricThresholdRule, priority alerts.AlertDefPriority) []alerts.MetricThresholdRule {
	result := make([]alerts.MetricThresholdRule, len(rules))
	for i := range rules {
		result[i] = *expandMetricThresholdRule(rules[i], priority)
	}

	return result
}

func expandMetricThresholdRule(rule MetricThresholdRule, priority alerts.AlertDefPriority) *alerts.MetricThresholdRule {
	return &alerts.MetricThresholdRule{
		Condition: expandMetricThresholdCondition(rule.Condition),
		Override:  expandAlertOverride(rule.Override, priority),
	}
}

func expandMetricThresholdCondition(condition MetricThresholdRuleCondition) *alerts.MetricThresholdCondition {
	metricThresholdCondition := &alerts.MetricThresholdCondition{
		Threshold:     alerts.PtrFloat64(condition.Threshold.AsApproximateFloat64()),
		ForOverPct:    alerts.PtrInt64(int64(condition.ForOverPct)),
		ConditionType: MetricThresholdConditionTypeToOpenAPI[condition.ConditionType].Ptr(),
	}

	ofTheLast := expandMetricTimeWindow(condition.OfTheLast)
	if ofTheLast != nil {
		metricThresholdCondition.OfTheLast = ofTheLast
	}

	return metricThresholdCondition
}

func expandMetricTimeWindow(timeWindow MetricTimeWindow) *alerts.MetricTimeWindow {
	if specificValue := timeWindow.SpecificValue; specificValue != nil {
		return &alerts.MetricTimeWindow{
			MetricTimeWindowSpecificValue: MetricTimeWindowToOpenAPI[*specificValue].Ptr(),
		}
	} else if dynamicTimeWindow := timeWindow.DynamicDuration; dynamicTimeWindow != nil {
		return &alerts.MetricTimeWindow{
			MetricTimeWindowDynamicDuration: dynamicTimeWindow,
		}
	}

	return nil
}

func expandAnomalyMetricTimeWindow(timeWindow MetricAnomalyTimeWindow) *alerts.MetricTimeWindow {
	return &alerts.MetricTimeWindow{
		MetricTimeWindowSpecificValue: MetricTimeWindowToOpenAPI[timeWindow.SpecificValue].Ptr(),
	}
}

func expandMetricMissingValues(missingValues *MetricMissingValues) *alerts.MetricMissingValues {
	if missingValues == nil {
		return nil
	} else if missingValues.ReplaceWithZero {
		return &alerts.MetricMissingValues{
			ReplaceWithZero: alerts.PtrBool(true),
		}
	} else if missingValues.MinNonNullValuesPct != nil {
		return &alerts.MetricMissingValues{
			MinNonNullValuesPct: missingValues.MinNonNullValuesPct,
		}
	}

	return nil
}

func expandLogsImmediate(immediate *LogsImmediate) *alerts.LogsImmediateType {
	return &alerts.LogsImmediateType{
		LogsFilter:                expandLogsFilter(immediate.LogsFilter),
		NotificationPayloadFilter: immediate.NotificationPayloadFilter,
	}
}

func expandLogsThreshold(logsThreshold *LogsThreshold, priority alerts.AlertDefPriority) *alerts.LogsThresholdType {
	return &alerts.LogsThresholdType{
		LogsFilter:                 expandLogsFilter(logsThreshold.LogsFilter),
		UndetectedValuesManagement: expandUndetectedValuesManagement(logsThreshold.UndetectedValuesManagement),
		NoDataPolicy:               expandNoDataPolicy(logsThreshold.NoDataPolicy),
		EvaluationDelayMs:          logsThreshold.EvaluationDelayMs,
		Rules:                      expandLogsThresholdRules(logsThreshold.Rules, priority),
		NotificationPayloadFilter:  logsThreshold.NotificationPayloadFilter,
	}
}

func expandLogsRatioThreshold(logsRatioThreshold *LogsRatioThreshold, priority alerts.AlertDefPriority) *alerts.LogsRatioThresholdType {
	if logsRatioThreshold == nil {
		return nil
	}

	thresholdType := &alerts.LogsRatioThresholdType{
		NumeratorAlias:             alerts.PtrString(logsRatioThreshold.NumeratorAlias),
		DenominatorAlias:           alerts.PtrString(logsRatioThreshold.DenominatorAlias),
		EvaluationDelayMs:          logsRatioThreshold.EvaluationDelayMs,
		Rules:                      expandLogsRatioThresholdRules(logsRatioThreshold.Rules, priority),
		IgnoreInfinity:             alerts.PtrBool(logsRatioThreshold.IgnoreInfinity),
		NotificationPayloadFilter:  logsRatioThreshold.NotificationPayloadFilter,
		UndetectedValuesManagement: expandUndetectedValuesManagement(logsRatioThreshold.UndetectedValuesManagement),
	}

	if logsRatioThreshold.GroupByFor != nil {
		thresholdType.GroupByFor = LogsRatioGroupByForToOpenAPI[*logsRatioThreshold.GroupByFor].Ptr()
	}

	Numerator := expandLogsFilter(&logsRatioThreshold.Numerator)
	if Numerator != nil {
		thresholdType.Numerator = Numerator
	}

	Denominator := expandLogsFilter(&logsRatioThreshold.Denominator)
	if Denominator != nil {
		thresholdType.Denominator = Denominator
	}

	return thresholdType
}

func expandLogsTimeRelativeThreshold(threshold *LogsTimeRelativeThreshold, priority alerts.AlertDefPriority) *alerts.LogsTimeRelativeThresholdType {
	return &alerts.LogsTimeRelativeThresholdType{
		LogsFilter:                 expandLogsFilter(&threshold.LogsFilter),
		Rules:                      expandLogsTimeRelativeRules(threshold.Rules, priority),
		IgnoreInfinity:             alerts.PtrBool(threshold.IgnoreInfinity),
		NotificationPayloadFilter:  threshold.NotificationPayloadFilter,
		UndetectedValuesManagement: expandUndetectedValuesManagement(threshold.UndetectedValuesManagement),
		EvaluationDelayMs:          threshold.EvaluationDelayMs,
	}
}

func expandLogsTimeRelativeRules(rules []LogsTimeRelativeRule, priority alerts.AlertDefPriority) []alerts.LogsTimeRelativeRule {
	result := make([]alerts.LogsTimeRelativeRule, len(rules))
	for i := range rules {
		result[i] = *expandLogsTimeRelativeRule(rules[i], priority)
	}

	return result
}

func expandLogsTimeRelativeRule(rule LogsTimeRelativeRule, priority alerts.AlertDefPriority) *alerts.LogsTimeRelativeRule {
	return &alerts.LogsTimeRelativeRule{
		Condition: expandLogsTimeRelativeCondition(rule.Condition),
		Override:  expandAlertOverride(rule.Override, priority),
	}
}

func expandLogsTimeRelativeCondition(condition LogsTimeRelativeCondition) *alerts.LogsTimeRelativeCondition {
	return &alerts.LogsTimeRelativeCondition{
		Threshold:     alerts.PtrFloat64(condition.Threshold.AsApproximateFloat64()),
		ComparedTo:    LogsTimeRelativeComparedToOpenAPI[condition.ComparedTo].Ptr(),
		ConditionType: LogsTimeRelativeConditionTypeToOpenAPI[condition.ConditionType].Ptr(),
	}
}

func expandLogsRatioThresholdRules(rules []LogsRatioThresholdRule, priority alerts.AlertDefPriority) []alerts.LogsRatioRules {
	result := make([]alerts.LogsRatioRules, len(rules))
	for i := range rules {
		result[i] = *expandLogsRatioThresholdRule(rules[i], priority)
	}
	return result
}

func expandLogsRatioThresholdRule(rule LogsRatioThresholdRule, priority alerts.AlertDefPriority) *alerts.LogsRatioRules {
	return &alerts.LogsRatioRules{
		Condition: expandLogsRatioCondition(rule.Condition),
		Override:  expandAlertOverride(rule.Override, priority),
	}
}

func expandLogsRatioCondition(condition LogsRatioCondition) *alerts.LogsRatioCondition {
	return &alerts.LogsRatioCondition{
		Threshold:     alerts.PtrFloat64(condition.Threshold.AsApproximateFloat64()),
		TimeWindow:    expandLogsRatioTimeWindow(condition.TimeWindow),
		ConditionType: LogsRatioConditionTypeToOpenAPI[condition.ConditionType].Ptr(),
	}
}

func expandLogsRatioTimeWindow(timeWindow LogsRatioTimeWindow) *alerts.LogsRatioTimeWindow {
	return &alerts.LogsRatioTimeWindow{
		LogsRatioTimeWindowSpecificValue: LogsRatioTimeWindowToOpenAPI[timeWindow.SpecificValue].Ptr(),
	}
}

func expandAlertOverride(override *AlertOverride, priority alerts.AlertDefPriority) *alerts.AlertDefOverride {
	if override == nil {
		return &alerts.AlertDefOverride{
			Priority: priority.Ptr(),
		}
	}

	return &alerts.AlertDefOverride{
		Priority: AlertPriorityToOpenAPIPriority[override.Priority].Ptr(),
	}
}

func expandLogsFilter(filter *LogsFilter) *alerts.V3LogsFilter {
	if filter == nil {
		return nil
	}

	return &alerts.V3LogsFilter{
		SimpleFilter: expandSimpleFilter(filter.SimpleFilter),
	}
}

func expandSimpleFilter(filter LogsSimpleFilter) *alerts.LogsSimpleFilter {
	return &alerts.LogsSimpleFilter{
		LuceneQuery:  filter.LuceneQuery,
		LabelFilters: expandLabelFilters(filter.LabelFilters),
	}
}

func expandLabelFilters(filters *LabelFilters) *alerts.LabelFilters {
	if filters == nil {
		return nil
	}

	return &alerts.LabelFilters{
		ApplicationName: expandLabelFilterTypes(filters.ApplicationName),
		SubsystemName:   expandLabelFilterTypes(filters.SubsystemName),
		Severities:      expandLogSeverities(filters.Severity),
	}
}

func expandLogSeverities(severity []LogSeverity) []alerts.LogSeverity {
	result := make([]alerts.LogSeverity, len(severity))
	for i, s := range severity {
		result[i] = LogSeverityToOpenAPISeverity[s]
	}

	return result
}

func expandLabelFilterTypes(name []LabelFilterType) []alerts.LabelFilterType {
	result := make([]alerts.LabelFilterType, len(name))
	for i, n := range name {
		result[i] = alerts.LabelFilterType{
			Value:     alerts.PtrString(n.Value),
			Operation: LogsFiltersOperationToOpenAPIOperation[n.Operation].Ptr(),
		}
	}

	return result
}

func expandUndetectedValuesManagement(management *UndetectedValuesManagement) *alerts.V3UndetectedValuesManagement {
	if management == nil {
		return nil
	}
	autoRetireTimeframe := AutoRetireTimeframeToOpenAPIAutoRetireTimeframe[management.AutoRetireTimeframe]
	return &alerts.V3UndetectedValuesManagement{
		TriggerUndetectedValues: alerts.PtrBool(management.TriggerUndetectedValues),
		AutoRetireTimeframe:     &autoRetireTimeframe,
	}
}

func expandNoDataPolicy(policy *NoDataPolicy) *alerts.NoDataPolicy {
	if policy == nil {
		return nil
	}
	state := NoDataPolicyStateToOpenAPI[policy.State]
	noDataPolicy := &alerts.NoDataPolicy{
		State:             &state,
		AutoRetireSeconds: policy.AutoRetireSeconds,
	}
	return noDataPolicy
}

func expandLogsThresholdRules(rules []LogsThresholdRule, priority alerts.AlertDefPriority) []alerts.LogsThresholdRule {
	result := make([]alerts.LogsThresholdRule, len(rules))
	for i := range rules {
		result[i] = *expandLogsThresholdRule(rules[i], priority)
	}

	return result
}

func expandLogsThresholdRule(rule LogsThresholdRule, priority alerts.AlertDefPriority) *alerts.LogsThresholdRule {
	return &alerts.LogsThresholdRule{
		Condition: expandLogsThresholdRuleCondition(rule.Condition),
		Override:  expandAlertOverride(rule.Override, priority),
	}
}

func expandLogsThresholdRuleCondition(condition LogsThresholdRuleCondition) *alerts.LogsThresholdCondition {
	return &alerts.LogsThresholdCondition{
		Threshold:     alerts.PtrFloat64(condition.Threshold.AsApproximateFloat64()),
		TimeWindow:    expandLogsTimeWindow(condition.TimeWindow),
		ConditionType: LogsThresholdConditionTypeToOpenAPI[condition.LogsThresholdConditionType].Ptr(),
	}
}

func expandLogsTimeWindow(timeWindow LogsTimeWindow) *alerts.LogsTimeWindow {
	return &alerts.LogsTimeWindow{
		LogsTimeWindowSpecificValue: LogsTimeWindowToOpenAPI[timeWindow.SpecificValue].Ptr(),
	}
}

// +k8s:deepcopy-gen=false
type GetResourceRefProperties struct {
	Ctx             context.Context
	Log             logr.Logger
	AlertNameToId   map[string]string
	WebhookNameToId map[string]int64
	ClientSet       *oapicxsdk.ClientSet
	Namespace       string
}

func convertCRNameToIntegrationID(name string, properties *GetResourceRefProperties) (*int64, error) {
	ctx, namespace := properties.Ctx, properties.Namespace

	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(schema.GroupVersionKind{
		Group:   utils.CoralogixAPIGroup,
		Kind:    "OutboundWebhook",
		Version: utils.V1alpha1APIVersion,
	})

	if err := config.GetClient().Get(ctx, client.ObjectKey{Name: name, Namespace: namespace}, u); err != nil {
		return nil, fmt.Errorf("failed to get webhook, name: %s, namespace: %s, error: %w", name, namespace, err)
	}

	if !config.GetConfig().Selector.Matches(u.GetLabels(), u.GetNamespace()) {
		return nil, fmt.Errorf("outbound webhook %s does not match selector", u.GetName())
	}

	externalID, found, err := unstructured.NestedString(u.Object, "status", "externalId")
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("status.externalID not found")
	}

	externalIDInt, err := strconv.Atoi(externalID)
	if err != nil {
		return nil, fmt.Errorf("failed to convert externalID to int, externalID: %s, error: %w", externalID, err)
	}

	return ptr.To(int64(externalIDInt)), nil
}
