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
	"regexp"
	"sort"
	"strings"
	"sync"
)

const alertDefsPath = "/alerts/alerts/v3"

// alertDefRecord is one alert definition, as the API stores it. The fake keeps the properties as
// the request sent them: the operator reads only the id, and the real API adds defaults that the
// fake does not make.
type alertDefRecord struct {
	props        map[string]any
	accessPolicy any
}

// alertSetFake keeps the remote state that the AlertSet controller can change. The AlertSet
// controller calls the bulk create, replace, and delete operations of the alert definitions API,
// and the delete of one alert when a bulk delete answers 400.
type alertSetFake struct {
	mu     sync.Mutex
	alerts map[string]alertDefRecord
	// connectors are the ids of the notification connectors that exist. The API refuses a
	// destination with another connector id.
	connectors map[string]bool
	forced     map[string]forcedAnswer
	// order keeps the creation order of the ids, so a snapshot is stable.
	order []string
}

func newAlertSetFake() apiFake {
	return &alertSetFake{alerts: map[string]alertDefRecord{}, connectors: map[string]bool{}, forced: map[string]forcedAnswer{}}
}

// answerNext replaces the answer to the next request of an operation (create, replace, delete,
// deleteOne, get). The request changes nothing in the fake.
func (f *alertSetFake) answerNext(operation string, status int, body any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.forced[operation] = forcedAnswer{status: status, body: body}
}

// seed adds an alert that the operator did not create, and returns its id.
func (f *alertSetFake) seed(name string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := newUUID()
	f.alerts[id] = alertDefRecord{props: map[string]any{"name": name}}
	f.order = append(f.order, id)
	return id
}

func (f *alertSetFake) remove(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.alerts, id)
}

// idOf returns the id of the alert with the name, or "".
func (f *alertSetFake) idOf(name string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, alert := range f.alerts {
		if alert.props["name"] == name {
			return id
		}
	}
	return ""
}

// snapshot returns the name of each alert, and its access policy when it has one, in the order of
// creation.
func (f *alertSetFake) snapshot() []any {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []any{}
	for _, id := range f.order {
		alert, ok := f.alerts[id]
		if !ok {
			continue
		}
		entry := map[string]any{"id": id, "name": alert.props["name"]}
		if alert.accessPolicy != nil {
			entry["accessPolicy"] = alert.accessPolicy
		}
		out = append(out, entry)
	}
	return out
}

func (f *alertSetFake) handle(method, path string, _ url.Values, body any) (int, any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	operation := ""
	switch {
	case method == http.MethodPost && path == alertDefsPath+"/all/create":
		operation = "create"
	case method == http.MethodPut && path == alertDefsPath+"/all/replace":
		operation = "replace"
	case method == http.MethodPost && path == alertDefsPath+"/all/delete":
		operation = "delete"
	case strings.HasPrefix(path, alertDefsPath+"/") && !strings.Contains(strings.TrimPrefix(path, alertDefsPath+"/"), "/"):
		switch method {
		case http.MethodGet:
			operation = "get"
		case http.MethodDelete:
			operation = "deleteOne"
		}
	}
	if operation == "" {
		return routeNotFound()
	}
	if forced, ok := f.forced[operation]; ok {
		delete(f.forced, operation)
		return forced.status, forced.body
	}
	in, _ := body.(map[string]any)
	switch operation {
	case "create":
		return f.create(in)
	case "replace":
		return f.replace(in)
	case "delete":
		return f.bulkDelete(in)
	}
	id := strings.TrimPrefix(path, alertDefsPath+"/")
	alert, ok := f.alerts[id]
	if !ok {
		return apiError(http.StatusNotFound, "The requested Alert was not found")
	}
	if operation == "get" {
		return http.StatusOK, map[string]any{"alertDef": f.answer(id, alert)}
	}
	delete(f.alerts, id)
	return http.StatusOK, map[string]any{}
}

// alertSetIssue is one failed rule of the request schema. The API writes the issues as JSON text into
// the message of a 400.
type alertSetIssue struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Path    []any  `json:"path"`
}

func alertSetIssueError(issues []alertSetIssue) (int, any) {
	raw, err := json.MarshalIndent(issues, "", "  ")
	if err != nil {
		panic(err)
	}
	return apiError(http.StatusBadRequest, string(raw))
}

// propsIssues checks the properties of one entry, and returns them.
func propsIssues(list string, index int, entry map[string]any) (map[string]any, []alertSetIssue) {
	props, ok := entry["alertDefProperties"].(map[string]any)
	if !ok {
		return nil, []alertSetIssue{{Code: "invalid_type", Message: "Required", Path: []any{list, index, "alertDefProperties"}}}
	}
	if name, _ := props["name"].(string); name == "" {
		return props, []alertSetIssue{{Code: "too_small", Message: "String must contain at least 1 character(s)", Path: []any{list, index, "alertDefProperties", "name"}}}
	}
	return props, nil
}

// destinationProblem returns why the API refuses the destinations of an alert, or "".
func (f *alertSetFake) destinationProblem(props map[string]any) string {
	group, _ := props["notificationGroup"].(map[string]any)
	destinations, _ := group["destinations"].([]any)
	for _, item := range destinations {
		destination, _ := item.(map[string]any)
		id, _ := destination["connectorId"].(string)
		if !f.connectors[id] {
			return fmt.Sprintf(`Invalid destinations: {"reason":"Connector not found: %s"}`, id)
		}
	}
	return ""
}

func (f *alertSetFake) create(in map[string]any) (int, any) {
	items, _ := in["alertDefsToCreate"].([]any)
	if len(items) == 0 {
		return alertSetIssueError([]alertSetIssue{{Code: "too_small", Message: "Array must contain at least 1 element(s)", Path: []any{"alertDefsToCreate"}}})
	}
	var issues []alertSetIssue
	entries := make([]map[string]any, len(items))
	for i, item := range items {
		entry, _ := item.(map[string]any)
		props, found := propsIssues("alertDefsToCreate", i, entry)
		issues = append(issues, found...)
		entries[i] = map[string]any{"props": props, "entry": entry}
	}
	if len(issues) > 0 {
		return alertSetIssueError(issues)
	}
	created := []any{}
	failed := []any{}
	for i, e := range entries {
		props := e["props"].(map[string]any)
		if reason := f.destinationProblem(props); reason != "" {
			failed = append(failed, map[string]any{"index": i, "reason": reason})
			continue
		}
		id := newUUID()
		record := alertDefRecord{props: props}
		if policy, ok := e["entry"].(map[string]any)["accessPolicy"]; ok {
			record.accessPolicy = policy
		}
		f.alerts[id] = record
		f.order = append(f.order, id)
		created = append(created, f.answer(id, record))
	}
	return http.StatusOK, map[string]any{"alertDefs": created, "failedToCreateAlertDefs": failed}
}

func (f *alertSetFake) replace(in map[string]any) (int, any) {
	items, _ := in["alertDefsToReplace"].([]any)
	var issues []alertSetIssue
	for i, item := range items {
		entry, _ := item.(map[string]any)
		_, found := propsIssues("alertDefsToReplace", i, entry)
		issues = append(issues, found...)
	}
	if len(issues) > 0 {
		return alertSetIssueError(issues)
	}
	replaced := []any{}
	failed := []any{}
	notFound := []any{}
	seen := map[string]bool{}
	for _, item := range items {
		entry, _ := item.(map[string]any)
		id, _ := entry["id"].(string)
		if seen[id] {
			continue
		}
		seen[id] = true
		record, ok := f.alerts[id]
		if !ok {
			notFound = append(notFound, id)
			continue
		}
		props, _ := entry["alertDefProperties"].(map[string]any)
		if f.destinationProblem(props) != "" {
			// The API gives no reason for a failed replace.
			failed = append(failed, map[string]any{"id": id})
			continue
		}
		record.props = props
		if action, ok := entry["accessPolicy"].(map[string]any); ok {
			if _, remove := action["delete"]; remove {
				record.accessPolicy = nil
			} else if upsert, ok := action["upsert"]; ok {
				record.accessPolicy = upsert
			}
		}
		f.alerts[id] = record
		replaced = append(replaced, f.answer(id, record))
	}
	return http.StatusOK, map[string]any{
		"alertDefs": replaced, "notFoundIds": notFound, "failedToReplaceAlertDefs": failed, "skippedIds": []any{},
	}
}

// bulkDelete deletes the alerts that exist. The API never lists an id that does not exist: not as
// deleted, and not as not found.
func (f *alertSetFake) bulkDelete(in map[string]any) (int, any) {
	ids, _ := in["ids"].([]any)
	if len(ids) == 0 {
		return alertSetIssueError([]alertSetIssue{{Code: "too_small", Message: "Array must contain at least 1 element(s)", Path: []any{"ids"}}})
	}
	deleted := []any{}
	for _, item := range ids {
		id, _ := item.(string)
		if _, ok := f.alerts[id]; ok {
			delete(f.alerts, id)
			deleted = append(deleted, id)
		}
	}
	return http.StatusOK, map[string]any{"deletedIds": deleted, "notFoundIds": []any{}}
}

func (f *alertSetFake) answer(id string, alert alertDefRecord) map[string]any {
	return map[string]any{"id": id, "alertDefProperties": alert.props, "status": "ALERT_DEF_STATUS_UNSPECIFIED"}
}

var alertSetPositionPattern = regexp.MustCompile(`\(line \d+:\d+\)`)

// normalizeAlertSetAnswer drops what the fake cannot make and the operator never reads: the
// defaults that the API adds to a stored alert. It keeps the id and the name of each alert. A
// validation error keeps the failed paths and codes, not the text.
func normalizeAlertSetAnswer(resp any) any {
	m, ok := resp.(map[string]any)
	if !ok {
		return resp
	}
	reduce := func(v any) any {
		alert, ok := v.(map[string]any)
		if !ok {
			return v
		}
		out := map[string]any{"id": alert["id"]}
		if props, ok := alert["alertDefProperties"].(map[string]any); ok {
			out["name"] = props["name"]
		}
		return out
	}
	if alerts, ok := m["alertDefs"].([]any); ok {
		for i := range alerts {
			alerts[i] = reduce(alerts[i])
		}
		// The API does not promise the order of the list, so the comparison does not depend on it.
		sort.SliceStable(alerts, func(i, j int) bool { return alertSetSortKey(alerts[i]) < alertSetSortKey(alerts[j]) })
	}
	for _, field := range []string{"deletedIds", "notFoundIds", "skippedIds"} {
		if ids, ok := m[field].([]any); ok {
			sort.SliceStable(ids, func(i, j int) bool { return fmt.Sprint(ids[i]) < fmt.Sprint(ids[j]) })
		}
	}
	if alert, ok := m["alertDef"]; ok {
		m["alertDef"] = reduce(alert)
	}
	if message, ok := m["message"].(string); ok {
		m["message"] = normalizeAlertSetMessage(message)
	}
	return m
}

// alertSetSortKey orders the alerts of an answer by their unique name.
func alertSetSortKey(v any) string {
	alert, _ := v.(map[string]any)
	return fmt.Sprint(alert["name"])
}

// normalizeAlertSetMessage rewrites the JSON text of a validation error to the list of failed
// paths and codes, and the position of a protobuf JSON error to a fixed text.
func normalizeAlertSetMessage(message string) string {
	text, ok := strings.CutPrefix(message, "Bad Request: ")
	if !ok {
		return message
	}
	text = alertSetPositionPattern.ReplaceAllString(text, "(line N:N)")
	var issues []alertSetIssue
	if err := json.Unmarshal([]byte(text), &issues); err != nil {
		return "Bad Request: " + text
	}
	found := make([]string, 0, len(issues))
	for _, issue := range issues {
		parts := make([]string, len(issue.Path))
		for i, part := range issue.Path {
			parts[i] = fmt.Sprint(part)
		}
		found = append(found, strings.Join(parts, ".")+": "+issue.Code)
	}
	sort.Strings(found)
	return "Bad Request: validation failed: " + strings.Join(found, "; ")
}
