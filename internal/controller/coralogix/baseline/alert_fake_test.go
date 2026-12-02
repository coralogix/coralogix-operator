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

package baseline

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
)

const (
	alertV3Path     = "/alerts/alerts/v3"
	webhooksPath    = "/integrations/webhooks/v1"
	alertSLOsPath   = "/slo/slos/v1"
	alertFakeTime   = "2026-01-02T03:04:05.000Z"
	alertFakeStatus = "ALERT_DEF_STATUS_UNSPECIFIED"
)

// alertRecord is a stored alert definition: the properties as the request sent them, and the
// access policy of the alert. The API gives every new alert the default policy, which grants every
// permission, unless the request names one.
type alertRecord struct {
	props        map[string]any
	accessPolicy *string
	// version is the id of the stored version, which is new on every write.
	version string
}

// alertDefaultPolicy is the policy that the API writes when a create has none.
const alertDefaultPolicy = `{"default":{"permissions":{"alerts:LogsReadConfig":"grant","alerts:LogsUpdateConfig":"grant","alerts:MetricsReadConfig":"grant","alerts:MetricsUpdateConfig":"grant","alerts:ReadAccessPolicy":"grant","alerts:ReadConfig":"grant","alerts:SloMgmtReadConfig":"grant","alerts:SloMgmtUpdateConfig":"grant","alerts:SnowbitCreateSecurityAlert":"grant","alerts:SnowbitRead":"grant","alerts:SpansReadConfig":"grant","alerts:SpansUpdateConfig":"grant","alerts:UpdateAccessPolicy":"grant","alerts:UpdateConfig":"grant"}}}`

// alertTypeOfArm maps the arm of alertDefProperties that holds the type to its AlertDefType.
var alertTypeOfArm = map[string]string{
	"logsImmediate":             "ALERT_DEF_TYPE_LOGS_IMMEDIATE_OR_UNSPECIFIED",
	"logsThreshold":             "ALERT_DEF_TYPE_LOGS_THRESHOLD",
	"logsAnomaly":               "ALERT_DEF_TYPE_LOGS_ANOMALY",
	"logsRatioThreshold":        "ALERT_DEF_TYPE_LOGS_RATIO_THRESHOLD",
	"logsNewValue":              "ALERT_DEF_TYPE_LOGS_NEW_VALUE",
	"logsUniqueCount":           "ALERT_DEF_TYPE_LOGS_UNIQUE_COUNT",
	"logsTimeRelativeThreshold": "ALERT_DEF_TYPE_LOGS_TIME_RELATIVE_THRESHOLD",
	"metricThreshold":           "ALERT_DEF_TYPE_METRIC_THRESHOLD",
	"metricAnomaly":             "ALERT_DEF_TYPE_METRIC_ANOMALY",
	"tracingImmediate":          "ALERT_DEF_TYPE_TRACING_IMMEDIATE",
	"tracingThreshold":          "ALERT_DEF_TYPE_TRACING_THRESHOLD",
	"flow":                      "ALERT_DEF_TYPE_FLOW",
	"sloThreshold":              "ALERT_DEF_TYPE_SLO_THRESHOLD",
	"analyticsResultCount":      "ALERT_DEF_TYPE_ANALYTICS_RESULT_COUNT",
	"analyticsThreshold":        "ALERT_DEF_TYPE_ANALYTICS_THRESHOLD",
}

var alertPriorities = map[string]bool{
	"ALERT_DEF_PRIORITY_P5_OR_UNSPECIFIED": true, "ALERT_DEF_PRIORITY_P4": true, "ALERT_DEF_PRIORITY_P3": true,
	"ALERT_DEF_PRIORITY_P2": true, "ALERT_DEF_PRIORITY_P1": true,
}

// alertFake is the alert definitions API, written from the SDK's openapi.yaml and the backend
// (eng-svc-alerts-api, AlertDefsService).
//
//	POST   /alerts/alerts/v3        {alertDefProperties, accessPolicy}      -> {alertDef}
//	PUT    /alerts/alerts/v3        {id, alertDefProperties, accessPolicy}  -> {alertDef}
//	GET    /alerts/alerts/v3        -> {alertDefs}
//	GET    /alerts/alerts/v3/{id}   -> {alertDef, access}
//	DELETE /alerts/alerts/v3/{id}   -> {}
//
// It also answers the two lists that the operator reads to turn a name into an id: the outbound
// webhooks and the SLOs.
//
// The status codes and the validation follow fidelity/recorded.json, which the real API answered.
type alertFake struct {
	mu       sync.Mutex
	alerts   map[string]*alertRecord
	webhooks map[string]int64
	slos     map[string]string
	forced   map[string]forcedAnswer
	// order keeps the creation order of the ids, for the list answers.
	order []string
}

func newAlertFake() apiFake {
	return &alertFake{
		alerts: map[string]*alertRecord{}, webhooks: map[string]int64{}, slos: map[string]string{},
		forced: map[string]forcedAnswer{},
	}
}

// answerNext makes the next request with the method get this answer instead of the fake's own.
func (f *alertFake) answerNext(method string, status int, body any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.forced[method] = forcedAnswer{status: status, body: body}
}

// forget deletes an alert without a request, as if it was deleted outside the operator.
func (f *alertFake) forget(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.alerts, id)
}

// put stores an alert without a request, as if another client created it.
func (f *alertFake) put(id string, props map[string]any, accessPolicy *string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.alerts[id] = &alertRecord{props: props, accessPolicy: accessPolicy, version: newUUID()}
	f.order = append(f.order, id)
}

// addWebhook makes a deployed outbound webhook that the operator can find by name.
func (f *alertFake) addWebhook(name string, id int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.webhooks[name] = id
}

// addSLO makes an SLO that the operator can find by name.
func (f *alertFake) addSLO(name, id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.slos[name] = id
}

// snapshot returns every stored alert, by id.
func (f *alertFake) snapshot() map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]any, len(f.alerts))
	for id, record := range f.alerts {
		entry := map[string]any{"alertDefProperties": record.props}
		if record.accessPolicy != nil {
			entry["accessPolicy"] = *record.accessPolicy
		}
		out[id] = entry
	}
	return out
}

func (f *alertFake) handle(method, path string, query url.Values, body any) (int, any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if path == webhooksPath || path == alertSLOsPath {
		return f.lookup(path, method)
	}
	if forced, ok := f.forced[method]; ok {
		delete(f.forced, method)
		return forced.status, forced.body
	}
	in, _ := body.(map[string]any)

	if path == alertV3Path {
		switch method {
		case http.MethodPost:
			props, policy, status, errBody := alertFromRequest(in, false)
			if status != 0 {
				return status, errBody
			}
			id := newUUID()
			if policy == nil {
				def := alertDefaultPolicy
				policy = &def
			}
			record := &alertRecord{props: props, accessPolicy: alertCompletePolicy(policy), version: newUUID()}
			f.alerts[id] = record
			f.order = append(f.order, id)
			return http.StatusOK, map[string]any{"alertDef": record.answer(id)}
		case http.MethodPut:
			props, _, status, errBody := alertFromRequest(in, true)
			if status != 0 {
				return status, errBody
			}
			id, _ := in["id"].(string)
			record, exists := f.alerts[id]
			if !exists {
				return alertNotFound(id)
			}
			var policy *string
			if action, ok := in["accessPolicy"].(map[string]any); ok {
				if upsert, ok := action["upsert"].(string); ok {
					if status, body := alertPolicyProblem(upsert); status != 0 {
						return status, body
					}
					policy = &upsert
				}
				if _, ok := action["delete"]; ok {
					record.accessPolicy = nil
				}
			}
			record.props = props
			record.version = newUUID()
			if policy != nil {
				record.accessPolicy = alertCompletePolicy(policy)
			}
			return http.StatusOK, map[string]any{"alertDef": record.answer(id)}
		case http.MethodGet:
			list := make([]any, 0, len(f.alerts))
			ids := append([]string(nil), f.order...)
			sort.Strings(ids)
			for _, id := range ids {
				if record, ok := f.alerts[id]; ok {
					list = append(list, record.answer(id))
				}
			}
			return http.StatusOK, map[string]any{"alertDefs": list}
		}
		return routeNotFound()
	}

	id, ok := strings.CutPrefix(path, alertV3Path+"/")
	if !ok || id == "" || strings.Contains(id, "/") {
		return routeNotFound()
	}
	record, exists := f.alerts[id]
	switch method {
	case http.MethodGet:
		if !exists {
			return alertNotFound(id)
		}
		out := map[string]any{"alertDef": record.answer(id)}
		if query.Get("include_access_permissions") == "true" {
			access := map[string]any{"permissions": map[string]any{
				"canManage": true, "canRead": true, "canReadAccessPolicy": true, "canUpdateAccessPolicy": true,
			}}
			if record.accessPolicy != nil {
				access["accessPolicy"] = *record.accessPolicy
			}
			out["access"] = access
		}
		return http.StatusOK, out
	case http.MethodDelete:
		if !exists {
			return alertNotFound(id)
		}
		delete(f.alerts, id)
		return http.StatusOK, map[string]any{}
	}
	return routeNotFound()
}

func (f *alertFake) lookup(path, method string) (int, any) {
	if method != http.MethodGet {
		return routeNotFound()
	}
	if path == webhooksPath {
		deployed := make([]any, 0, len(f.webhooks))
		names := make([]string, 0, len(f.webhooks))
		for name := range f.webhooks {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			deployed = append(deployed, map[string]any{
				"externalId": f.webhooks[name], "id": "webhook-" + name, "name": name, "type": "SLACK",
				"createdAt": alertFakeTime, "updatedAt": alertFakeTime,
			})
		}
		return http.StatusOK, map[string]any{"deployed": deployed}
	}
	list := make([]any, 0, len(f.slos))
	names := make([]string, 0, len(f.slos))
	for name := range f.slos {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		list = append(list, map[string]any{"id": f.slos[name], "name": name, "sloTimeFrame": "SLO_TIME_FRAME_7_DAYS"})
	}
	return http.StatusOK, map[string]any{"slos": list}
}

func alertNotFound(_ string) (int, any) {
	return apiError(http.StatusNotFound, "The requested Alert was not found")
}

func alertBadRequest(issues []zodIssue) (int, any) {
	return aiEvalZodFail(issues)
}

// alertFromRequest reads a create or replace body, in the order that the real API checks it: the
// gateway parses the JSON as the protobuf message, the service validates the request, and the
// backend checks the access policy. A non-zero status is an error answer. The stored properties are
// what the API returns: the request with the server defaults.
func alertFromRequest(in map[string]any, replace bool) (map[string]any, *string, int, any) {
	fail := func(status int, body any) (map[string]any, *string, int, any) { return nil, nil, status, body }
	props, hasProps := in["alertDefProperties"].(map[string]any)

	// 1. The gateway reads the JSON as the protobuf message.
	if priority, ok := props["priority"].(string); ok && !alertPriorities[priority] {
		return fail(apiError(http.StatusBadRequest, fmt.Sprintf("proto: (line 1:1): invalid value for enum field priority: %q", priority)))
	}
	var arms []string
	for arm := range alertTypeOfArm {
		if _, ok := props[arm].(map[string]any); ok {
			arms = append(arms, arm)
		}
	}
	sort.Strings(arms)
	if len(arms) > 1 {
		return fail(apiError(http.StatusBadRequest, fmt.Sprintf(`proto: (line 1:1): error parsing %q, oneof com.coralogixapis.alerts.v3.AlertDefProperties.type_definition is already set`, arms[1])))
	}

	// 2. The service validates the request and reports every problem at once.
	var issues []zodIssue
	if replace {
		if _, ok := in["id"].(string); !ok {
			issues = append(issues, zodRequired("string", "id"))
		}
	}
	switch {
	case !hasProps:
		issues = append(issues, zodRequired("object", "alertDefProperties"))
	default:
		name, hasName := props["name"].(string)
		switch {
		case !hasName:
			issues = append(issues, zodRequired("string", "alertDefProperties", "name"))
		case name == "":
			issues = append(issues, zodTooSmall("string", "String must contain at least 1 character(s)", "alertDefProperties", "name"))
		}
		if len(arms) == 0 {
			issues = append(issues, zodRequired("object", "alertDefProperties", "typeDefinition"))
		}
	}
	if len(issues) != 0 {
		return fail(alertBadRequest(issues))
	}
	if declared, ok := props["type"].(string); ok && len(arms) == 1 && declared != alertTypeOfArm[arms[0]] {
		return fail(alertBadRequest([]zodIssue{zodCustom("alertDefType is not aligned with alert def properties payload", "alertDefProperties")}))
	}
	notify := "NOTIFY_ON_TRIGGERED_ONLY_UNSPECIFIED"
	if settings, ok := props["incidentsSettings"].(map[string]any); ok {
		if value, ok := settings["notifyOn"].(string); ok {
			notify = value
		}
	}
	if group, ok := props["notificationGroup"].(map[string]any); ok {
		if router, ok := group["router"].(map[string]any); ok {
			if value, ok := router["notifyOn"].(string); ok && value != notify {
				return fail(alertBadRequest([]zodIssue{zodCustom("notificationGroup.router.notifyOn must match incidentsSettings.notifyOn (omit it to inherit incidentsSettings.notifyOn)", "alertDefProperties")}))
			}
		}
	}

	// 3. The backend checks the access policy of a create.
	var policy *string
	if raw, ok := in["accessPolicy"].(string); ok {
		if status, body := alertPolicyProblem(raw); status != 0 {
			return fail(status, body)
		}
		policy = &raw
	}

	stored := map[string]any{
		"deleted": false, "description": "", "enabled": true, "entityLabels": map[string]any{}, "groupByKeys": []any{},
		"dataSources": []any{}, "phantomMode": false, "priority": "ALERT_DEF_PRIORITY_P5_OR_UNSPECIFIED",
		"incidentsSettings": map[string]any{"minutes": float64(10), "notifyOn": "NOTIFY_ON_TRIGGERED_ONLY_UNSPECIFIED"},
		"type":              alertTypeOfArm[arms[0]],
	}
	for key, value := range props {
		if value != nil {
			stored[key] = value
		}
	}
	if settings, ok := stored["incidentsSettings"].(map[string]any); ok {
		merged := map[string]any{"minutes": float64(10), "notifyOn": "NOTIFY_ON_TRIGGERED_ONLY_UNSPECIFIED"}
		for key, value := range settings {
			merged[key] = value
		}
		stored["incidentsSettings"] = merged
	}
	return stored, policy, 0, nil
}

// alertCompletePolicy denies each permission that a policy leaves out, as the API stores it.
func alertCompletePolicy(policy *string) *string {
	if policy == nil {
		return nil
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(*policy), &parsed); err != nil {
		return policy
	}
	var universe struct {
		Default struct {
			Permissions map[string]string `json:"permissions"`
		} `json:"default"`
	}
	_ = json.Unmarshal([]byte(alertDefaultPolicy), &universe)
	def, _ := parsed["default"].(map[string]any)
	if def == nil {
		def = map[string]any{}
		parsed["default"] = def
	}
	permissions, _ := def["permissions"].(map[string]any)
	if permissions == nil {
		permissions = map[string]any{}
		def["permissions"] = permissions
	}
	for name := range universe.Default.Permissions {
		if _, ok := permissions[name]; !ok {
			permissions[name] = "deny"
		}
	}
	out, err := json.Marshal(parsed)
	if err != nil {
		return policy
	}
	text := string(out)
	return &text
}

// alertPolicyProblem checks a raw access policy: it must be JSON with a version.
func alertPolicyProblem(raw string) (int, any) {
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return apiError(http.StatusBadRequest, "Access policy rejected: Invalid argument: Provided access_policy_raw_json is not a valid JSON: expected ident at line 1 column 2")
	}
	if _, ok := parsed["version"]; !ok {
		return apiError(http.StatusBadRequest, `Access policy rejected: Invalid argument: JSON Schema validation error: "version" is a required property`)
	}
	return 0, nil
}

func (r *alertRecord) answer(id string) map[string]any {
	return map[string]any{
		"id":                 id,
		"alertVersionId":     r.version,
		"status":             alertFakeStatus,
		"createdTime":        alertFakeTime,
		"updatedTime":        alertFakeTime,
		"alertDefProperties": r.props,
	}
}
