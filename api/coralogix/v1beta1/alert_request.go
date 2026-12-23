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

package v1beta1

import (
	"context"
	"errors"

	"github.com/go-logr/logr"
	"k8s.io/utils/ptr"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	alerts "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"
)

// The generated conversion of an Alert covers the contract. These functions cover what it cannot
// state: the type that the arm of the spec selects, the schedule in UTC, the access policy, and the
// router id. The Alert controller calls them from its hooks, and so does the conversion that AlertSet
// uses for its items.

// SetAlertDefProperties sets the properties of the request that the generated conversion leaves to
// the handwritten code. It sets the same value each time.
func SetAlertDefProperties(spec *AlertSpec, props *alerts.AlertDefProperties) {
	if props == nil {
		return
	}
	props.Type = alertDefType(&spec.AlertType).Ptr()
	props.ActiveOn = ExpandAlertSchedule(spec.Schedule)
	setRuleOverrides(props)
	setReleasedRequestShape(props)
	setRouterID(spec.NotificationGroup, props.NotificationGroup)
	setResolvedRouteOverrides(props.NotificationGroup)
	for i := range spec.NotificationGroupExcess {
		if i < len(props.NotificationGroupExcess) {
			setRouterID(&spec.NotificationGroupExcess[i], &props.NotificationGroupExcess[i])
		}
	}
	for i := range props.NotificationGroupExcess {
		setResolvedRouteOverrides(&props.NotificationGroupExcess[i])
	}
}

// setReleasedRequestShape keeps what the released operator sent for two fields whose stored values
// the generated conversion would pass on as they are:
//   - Missing values of a metric alert: the old CRD defaulted replaceWithZero to false, so a stored
//     object can hold both strategies. replaceWithZero true wins, then minNonNullValuesPct; the API
//     rejects a request that sets both, and the released operator sent no object for neither.
//   - The deprecated useRowsAsPermutations of an analytics threshold is never sent: the API derives
//     it from the query and rejects a value that disagrees.
func setReleasedRequestShape(props *alerts.AlertDefProperties) {
	if t := props.MetricThreshold; t != nil && t.MissingValues != nil {
		mv := t.MissingValues
		switch {
		case mv.ReplaceWithZero != nil && *mv.ReplaceWithZero:
			t.MissingValues = &alerts.MetricMissingValues{ReplaceWithZero: alerts.PtrBool(true)}
		case mv.MinNonNullValuesPct != nil:
			t.MissingValues = &alerts.MetricMissingValues{MinNonNullValuesPct: mv.MinNonNullValuesPct}
		default:
			t.MissingValues = nil
		}
	}
	if t := props.AnalyticsThreshold; t != nil { //nolint:staticcheck // deprecated on purpose: the operator still sends the released analytics alert types
		t.UseRowsAsPermutations = nil //nolint:staticcheck // deprecated on purpose: the request never sends it
	}
}

// setResolvedRouteOverrides sends an empty resolvedRouteOverrides object for a destination that has
// none, as the released operator always did. The generated conversion leaves the field out.
func setResolvedRouteOverrides(group *alerts.AlertDefNotificationGroup) {
	if group == nil {
		return
	}
	for i := range group.Destinations {
		if group.Destinations[i].ResolvedRouteOverrides == nil {
			group.Destinations[i].ResolvedRouteOverrides = &alerts.NotificationRouting{}
		}
	}
}

// ExtractCreateAccessPolicy returns the access policy that Create sends: an empty policy is no policy.
func (in *AlertSpec) ExtractCreateAccessPolicy() *string {
	if policy := ptr.Deref(in.AccessPolicy, ""); policy != "" {
		return ptr.To(string(policy))
	}
	return nil
}

// ExtractAccessPolicyAction returns the access policy change that Update sends: nil leaves the
// remote policy unchanged, "" deletes it, and a value replaces it.
func (in *AlertSpec) ExtractAccessPolicyAction() *alerts.AccessPolicyAction {
	switch policy := in.AccessPolicy; {
	case policy == nil:
		return nil
	case *policy == "":
		return &alerts.AccessPolicyAction{Delete: map[string]interface{}{}}
	default:
		return &alerts.AccessPolicyAction{Upsert: ptr.To(string(*policy))}
	}
}

// GetResourceRefProperties is what the conversion of an alert spec needs to resolve its references.
// +kubebuilder:object:generate=false
type GetResourceRefProperties struct {
	Ctx       context.Context
	Log       logr.Logger
	ClientSet *cxsdk.ClientSet
	Namespace string
}

// ExtractAlertDefProperties returns the properties of the API for the alert spec, with its
// references resolved in the namespace of the properties.
func (in *AlertSpec) ExtractAlertDefProperties(properties *GetResourceRefProperties) (*alerts.AlertDefProperties, error) {
	alert := &Alert{Spec: *in}
	alert.Namespace = properties.Namespace
	request, err := alert.CreateRequest(properties.Ctx, properties.ClientSet)
	if err != nil {
		return nil, err
	}
	SetAlertDefProperties(in, request.AlertDefProperties)
	return request.AlertDefProperties, nil
}

// routerModeRoutingLabels is the router mode that matches Global Routers by routing labels.
const routerModeRoutingLabels = "routingLabels"

// setRouterID sets the id of the router of a notification group. A router id of the spec is sent as
// the generated conversion set it: notifications go to that one Global Router. Without it, `default`
// sends notifications to the default router, and `routingLabels` sends an empty id, which tells the
// API to match the Global Routers by the routing labels of the alert. The id is sent only for a
// router, not for destinations.
func setRouterID(group *AlertDefNotificationGroup, out *alerts.AlertDefNotificationGroup) {
	if group == nil || out == nil || group.Destinations != nil || group.Router == nil || out.Router == nil {
		return
	}
	if group.Router.Id != nil {
		return
	}
	id := "router_default"
	if group.Router.Mode == routerModeRoutingLabels {
		id = ""
	}
	out.Router.Id = ptr.To(id)
}

// RouterConflict rejects a router that sets both id and mode: the two choose the router in
// different ways, and the request can send only one id.
func RouterConflict(spec *AlertSpec) error {
	groups := spec.NotificationGroupExcess
	if spec.NotificationGroup != nil {
		groups = append([]AlertDefNotificationGroup{*spec.NotificationGroup}, groups...)
	}
	for _, group := range groups {
		if router := group.Router; router != nil && router.Id != nil && router.Mode != "" {
			return errors.New("a notification router sets both id and mode: set only one")
		}
	}
	return nil
}

// alertDefType returns the API type of the alert type that the spec sets.
func alertDefType(t *AlertSpecAlertType) alerts.AlertDefType {
	switch {
	case t.LogsThreshold != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_THRESHOLD
	case t.LogsRatioThreshold != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_RATIO_THRESHOLD
	case t.LogsTimeRelativeThreshold != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_TIME_RELATIVE_THRESHOLD
	case t.MetricThreshold != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_METRIC_THRESHOLD
	case t.TracingThreshold != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_TRACING_THRESHOLD
	case t.TracingImmediate != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_TRACING_IMMEDIATE
	case t.Flow != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_FLOW
	case t.LogsAnomaly != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_ANOMALY
	case t.MetricAnomaly != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_METRIC_ANOMALY
	case t.LogsNewValue != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_NEW_VALUE
	case t.LogsUniqueCount != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_UNIQUE_COUNT
	case t.SloThreshold != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_SLO_THRESHOLD
	case t.OllyWatcher != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_OLLY_WATCHER
	case t.AnalyticsResultCount != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_ANALYTICS_RESULT_COUNT
	case t.AnalyticsThreshold != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_ANALYTICS_THRESHOLD
	case t.DataprimeResultCount != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_DATAPRIME_RESULT_COUNT
	case t.DataprimeThreshold != nil:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_DATAPRIME_THRESHOLD
	default:
		return alerts.ALERTDEFTYPE_ALERT_DEF_TYPE_LOGS_IMMEDIATE_OR_UNSPECIFIED
	}
}

// setRuleOverrides gives each rule that sets no override one with the priority of the alert. A rule
// of an SLO alert that sets none gets p1. The API needs the override of every rule that has one.
func setRuleOverrides(props *alerts.AlertDefProperties) {
	priority := props.Priority
	if priority == nil {
		priority = alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P5_OR_UNSPECIFIED.Ptr()
	}
	fill := func(override **alerts.AlertDefOverride, priority *alerts.AlertDefPriority) {
		if *override == nil {
			*override = &alerts.AlertDefOverride{Priority: priority}
		}
	}
	if t := props.LogsThreshold; t != nil {
		for i := range t.Rules {
			fill(&t.Rules[i].Override, priority)
		}
	}
	if t := props.LogsRatioThreshold; t != nil {
		for i := range t.Rules {
			fill(&t.Rules[i].Override, priority)
		}
	}
	if t := props.LogsTimeRelativeThreshold; t != nil {
		for i := range t.Rules {
			fill(&t.Rules[i].Override, priority)
		}
	}
	if t := props.MetricThreshold; t != nil {
		for i := range t.Rules {
			fill(&t.Rules[i].Override, priority)
		}
	}
	if t := props.AnalyticsThreshold; t != nil { //nolint:staticcheck // deprecated on purpose: the operator still sends the released analytics alert types
		for i := range t.Rules {
			fill(&t.Rules[i].Override, priority)
		}
	}
	if t := props.AnalyticsResultCount; t != nil { //nolint:staticcheck // deprecated on purpose: the operator still sends the released analytics alert types
		for i := range t.Rules {
			if t.Rules[i].Override.Priority == nil {
				t.Rules[i].Override.Priority = priority
			}
		}
	}
	if t := props.DataprimeThreshold; t != nil {
		for i := range t.Rules {
			fill(&t.Rules[i].Override, priority)
		}
	}
	if t := props.DataprimeResultCount; t != nil {
		for i := range t.Rules {
			if t.Rules[i].Override.Priority == nil {
				t.Rules[i].Override.Priority = priority
			}
		}
	}
	if t := props.SloThreshold; t != nil {
		p1 := alerts.ALERTDEFPRIORITY_ALERT_DEF_PRIORITY_P1.Ptr()
		if t.ErrorBudget != nil {
			for i := range t.ErrorBudget.Rules {
				fill(&t.ErrorBudget.Rules[i].Override, p1)
			}
		}
		if t.BurnRate != nil {
			for i := range t.BurnRate.Rules {
				fill(&t.BurnRate.Rules[i].Override, p1)
			}
		}
	}
}
