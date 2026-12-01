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
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/yaml"

	openapicxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"

	"github.com/coralogix/coralogix-operator/v2/internal/config"
	v1beta1controllers "github.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/v1beta1"
)

func init() {
	register(kind{
		name:     "alert",
		crdFile:  "coralogix.com_alerts.yaml",
		resource: "alerts",
		newFake:  newAlertFake,
		newReconciler: func(cs *openapicxsdk.ClientSet) reconcile.Reconciler {
			return &v1beta1controllers.AlertReconciler{ClientSet: cs, Interval: reconcileInterval}
		},
		scenarios: alertScenarios(),
		admission: alertAdmission(),
		fidelity: fidelityConfig{
			captureField: "alertDef.id",
			deletePath:   func(id string) string { return alertV3Path + "/" + id },
			normalize:    normalizeAlertAnswer,
		},
	})
}

// alertMinimalSpec is the smallest alert: an immediate logs alert.
const alertMinimalSpec = `  name: baseline-alert
  priority: p3
  alertType:
    logsImmediate:
      logsFilter:
        simpleFilter:
          luceneQuery: "level:error"
`

// alertThresholdSpec is a logs threshold alert with the fields that most alerts set.
const alertThresholdSpec = `  name: baseline-alert
  description: Baseline alert
  priority: p2
  groupByKeys: [coralogix.metadata.applicationName]
  entityLabels:
    alert_type: security
  alertType:
    logsThreshold:
      logsFilter:
        simpleFilter:
          luceneQuery: "level:error"
          labelFilters:
            applicationName:
              - {value: shop, operation: is}
            severity: [error, critical]
      rules:
        - condition:
            threshold: "10"
            timeWindow: {specificValue: 10m}
            logsThresholdConditionType: moreThan
`

// alertAllFieldsSpec sets every field of the alert, except the access policy and the references.
const alertAllFieldsSpec = `  name: baseline-alert
  description: Baseline alert
  priority: p1
  enabled: false
  groupByKeys: [coralogix.metadata.applicationName, coralogix.metadata.subsystemName, coralogix.metadata.severity]
  dataSources:
    - {dataSpace: default, dataSet: logs}
  incidentsSettings:
    notifyOn: triggeredAndResolved
    retriggeringPeriod: {minutes: 30}
  notificationGroup:
    groupByKeys: [coralogix.metadata.subsystemName]
    webhooks:
      - notifyOn: triggeredAndResolved
        retriggeringPeriod: {minutes: 15}
        integration:
          recipients: [oncall@example.com]
  notificationGroupExcess:
    - groupByKeys: [coralogix.metadata.severity]
      webhooks:
        - notifyOn: triggeredOnly
          retriggeringPeriod: {minutes: 5}
          integration:
            recipients: [other@example.com]
  entityLabels:
    alert_type: security
    security_severity: high
  schedule:
    timeZone: UTC+02
    activeOn:
      dayOfWeek: [monday, friday]
      startTime: "08:30"
      endTime: "20:30"
  alertType:
    logsThreshold:
      logsFilter:
        simpleFilter:
          luceneQuery: "level:error"
          labelFilters:
            applicationName:
              - {value: shop, operation: is}
              - {value: web, operation: startsWith}
            subsystemName:
              - {value: payments, operation: endsWith}
              - {value: checkout, operation: includes}
            severity: [debug, info, warning, error, critical, verbose]
      notificationPayloadFilter: [coralogix.metadata.sdkId]
      evaluationDelayMs: 30000
      noDataPolicy: {state: alerting, autoRetireSeconds: 1800}
      undetectedValuesManagement:
        triggerUndetectedValues: true
        autoRetireTimeframe: 1h
      rules:
        - condition:
            threshold: "10"
            timeWindow: {specificValue: 10m}
            logsThresholdConditionType: lessThan
          override: {priority: p3}
`

// alertTestPolicy is an access policy that the API accepts: it has a version.
const alertTestPolicy = `{"version":"2025-01-01","default":{"permissions":{"alerts:ReadConfig":"grant","alerts:UpdateConfig":"grant","alerts:LogsReadConfig":"grant","alerts:LogsUpdateConfig":"grant","alerts:ReadAccessPolicy":"grant","alerts:UpdateAccessPolicy":"grant"}},"rules":[]}`

func alertManifest(spec string) string {
	return "apiVersion: coralogix.com/v1beta1\nkind: Alert\nmetadata:\n  name: alert\nspec:\n" + spec
}

func alerts(h *harness) *alertFake {
	h.t.Helper()
	f, ok := h.API().(*alertFake)
	if !ok {
		h.t.Fatal("expected *alertFake")
	}
	return f
}

func alertSpecMap(h *harness, spec string) map[string]any {
	h.t.Helper()
	var out map[string]any
	if err := yaml.Unmarshal([]byte(spec), &out); err != nil {
		h.t.Fatal(err)
	}
	return out
}

func setAlertStatusID(h *harness, id string) {
	h.t.Helper()
	obj := h.get()
	if err := unstructured.SetNestedField(obj.Object, id, "status", "id"); err != nil {
		h.t.Fatal(err)
	}
	if err := h.client.Status().Update(context.Background(), obj); err != nil {
		h.t.Fatal(err)
	}
}

// seedCR creates another custom resource that the alert refers to, with the status that its
// operator would have written. It runs no reconcile and records no step.
func seedCR(h *harness, manifest string, status map[string]any) {
	h.t.Helper()
	obj := &unstructured.Unstructured{}
	if err := yaml.Unmarshal([]byte(manifest), &obj.Object); err != nil {
		h.t.Fatal(err)
	}
	obj.SetNamespace(h.namespace)
	if err := h.client.Create(context.Background(), obj); err != nil {
		h.t.Fatalf("create %s %s: %v", obj.GetKind(), obj.GetName(), err)
	}
	obj.Object["status"] = status
	if err := h.client.Status().Update(context.Background(), obj); err != nil {
		h.t.Fatalf("write the status of %s %s: %v", obj.GetKind(), obj.GetName(), err)
	}
}

// sampleDocs reads the YAML documents of a released sample.
func sampleDocs(file string) []map[string]any {
	raw, err := os.ReadFile(filepath.Join(repoRoot, file))
	if err != nil {
		panic(err)
	}
	var docs []map[string]any
	for _, doc := range strings.Split(string(raw), "\n---\n") {
		var parsed map[string]any
		if err := yaml.Unmarshal([]byte(doc), &parsed); err != nil {
			panic(file + ": " + err.Error())
		}
		if parsed != nil {
			docs = append(docs, parsed)
		}
	}
	return docs
}

func docName(doc map[string]any) string {
	meta, _ := doc["metadata"].(map[string]any)
	name, _ := meta["name"].(string)
	return name
}

// seedID is the id that a seeded custom resource has in its status.
func seedID(n int) string {
	return fixedIDPrefix + strings.Repeat("0", 11) + string(rune('0'+n))
}

// seedSample creates a released sample as a referenced resource, with an id in its status.
func seedSample(h *harness, doc map[string]any, n int) {
	h.t.Helper()
	raw, err := yaml.Marshal(doc)
	if err != nil {
		h.t.Fatal(err)
	}
	status := map[string]any{"id": seedID(n)}
	if doc["kind"] == "OutboundWebhook" {
		status["externalId"] = "1001"
	}
	seedCR(h, string(raw), status)
}

// alertSampleNeeds are the samples whose resources another sample refers to by resourceRef.
var alertSampleNeeds = map[string][]string{
	"flow.yaml": {"logs_new_value.yaml", "metric_threshold.yaml", "logs_threshold.yaml"},
}

// alertSampleScenarios makes one scenario for each Alert of each released sample: create it, then
// resync, which sends the whole alert again with the id in the body. Other kinds in the sample,
// and the samples that it needs, are created first with an id in their status.
func alertSampleScenarios() map[string]func(h *harness) {
	files, err := filepath.Glob(filepath.Join(repoRoot, "config", "samples", "v1beta1", "alerts", "*.yaml"))
	if err != nil || len(files) == 0 {
		panic("the Alert samples are missing")
	}
	sort.Strings(files)
	out := map[string]func(h *harness){}
	for _, file := range files {
		relative := filepath.ToSlash(strings.TrimPrefix(file, repoRoot+string(filepath.Separator)))
		base := filepath.Base(file)
		docs := sampleDocs(relative)
		var alertDocs []map[string]any
		for _, doc := range docs {
			if doc["kind"] == "Alert" {
				alertDocs = append(alertDocs, doc)
			}
		}
		for _, alertDoc := range alertDocs {
			name := "sample-" + strings.ReplaceAll(strings.TrimSuffix(base, ".yaml"), "_", "-")
			if len(alertDocs) > 1 {
				name += "-" + docName(alertDoc)
			}
			doc := alertDoc
			out[name] = func(h *harness) {
				n := 1
				for _, other := range docs {
					if other["kind"] != "Alert" {
						seedSample(h, other, n)
						n++
					}
				}
				if base == "slo_threshold.yaml" {
					for _, file := range []string{"request-based.yaml", "window-based.yaml"} {
						for _, slo := range sampleDocs("config/samples/v1alpha1/slos/" + file) {
							seedSample(h, slo, n)
							n++
						}
					}
				}
				for _, need := range alertSampleNeeds[base] {
					for _, needed := range sampleDocs("config/samples/v1beta1/alerts/" + need) {
						if needed["kind"] == "Alert" {
							seedSample(h, needed, n)
							n++
						}
					}
				}
				raw, err := yaml.Marshal(withMatchingIncidentsNotifyOn(doc))
				if err != nil {
					h.t.Fatal(err)
				}
				h.Create("create the released sample", string(raw))
				h.Reconcile("resync: update sends the whole alert")
				h.Delete("delete")
			}
		}
	}
	return out
}

// withMatchingIncidentsNotifyOn returns a copy of a sample whose incidentsSettings.notifyOn is the
// notifyOn of its router. The API rejects a router whose notifyOn differs from the one of the
// incident settings, and the released samples leave the incident settings out, so without this each
// sample records only a rejected create and never the update and the delete.
func withMatchingIncidentsNotifyOn(doc map[string]any) map[string]any {
	out := make(map[string]any, len(doc))
	for k, v := range doc {
		out[k] = v
	}
	spec, _ := doc["spec"].(map[string]any)
	group, _ := spec["notificationGroup"].(map[string]any)
	router, _ := group["router"].(map[string]any)
	notify, ok := router["notifyOn"].(string)
	if !ok {
		return out
	}
	newSpec := make(map[string]any, len(spec)+1)
	for k, v := range spec {
		newSpec[k] = v
	}
	settings := map[string]any{}
	if existing, ok := spec["incidentsSettings"].(map[string]any); ok {
		for k, v := range existing {
			settings[k] = v
		}
	}
	if _, set := settings["notifyOn"]; !set {
		settings["notifyOn"] = notify
	}
	newSpec["incidentsSettings"] = settings
	out["spec"] = newSpec
	return out
}

// alertSampleManifests returns the Alert of each released sample, by sample and alert name.
func alertSampleManifests() map[string]string {
	files, err := filepath.Glob(filepath.Join(repoRoot, "config", "samples", "v1beta1", "alerts", "*.yaml"))
	if err != nil || len(files) == 0 {
		panic("the Alert samples are missing")
	}
	out := map[string]string{}
	for _, file := range files {
		for _, doc := range sampleDocs(filepath.ToSlash(strings.TrimPrefix(file, repoRoot+string(filepath.Separator)))) {
			if doc["kind"] != "Alert" {
				continue
			}
			raw, err := yaml.Marshal(doc)
			if err != nil {
				panic(err)
			}
			out[docName(doc)] = string(raw)
		}
	}
	return out
}

func alertScenarios() map[string]func(h *harness) {
	scenarios := map[string]func(h *harness){
		"create-minimal": func(h *harness) {
			h.Create("create with the required fields only", alertManifest(alertMinimalSpec))
			h.Reconcile("resync")
			h.Reconcile("resync again")
		},
		"create-all-fields": func(h *harness) {
			h.Create("create with every alert field", alertManifest(alertAllFieldsSpec))
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"create-threshold": func(h *harness) {
			h.Create("create a threshold alert", alertManifest(alertThresholdSpec))
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"create-phantom": func(h *harness) {
			h.Create("create a phantom alert", alertManifest(alertMinimalSpec+"  phantomMode: true\n"))
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"create-empty-name": func(h *harness) {
			h.Create("admission accepts an empty name", alertManifest(strings.Replace(alertMinimalSpec, "name: baseline-alert", `name: ""`, 1)))
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"create-without-spec": func(h *harness) {
			h.Create("create without a spec", "apiVersion: coralogix.com/v1beta1\nkind: Alert\nmetadata:\n  name: alert\n")
			h.Reconcile("retry")
			h.Delete("delete")
		},
		"create-rejected": func(h *harness) {
			alerts(h).answerNext(http.MethodPost, http.StatusInternalServerError, map[string]any{"code": 500, "message": "Internal Server Error: rejected"})
			h.Create("create returns an API error", alertManifest(alertMinimalSpec))
			h.Reconcile("retry creates the alert")
		},
		"create-bad-request": func(h *harness) {
			alerts(h).answerNext(http.MethodPost, http.StatusBadRequest, map[string]any{"code": 400, "message": "Bad Request: invalid alert"})
			h.Create("create returns a 400", alertManifest(alertMinimalSpec))
			h.Reconcile("retry creates the alert")
		},
		"create-empty-id": func(h *harness) {
			alerts(h).answerNext(http.MethodPost, http.StatusOK, map[string]any{"alertDef": map[string]any{}})
			h.Create("create succeeds with no id", alertManifest(alertMinimalSpec))
			h.Reconcile("retry")
		},
		"update-fields": func(h *harness) {
			h.Create("create", alertManifest(alertThresholdSpec))
			h.SetSpec("change every field of the alert", alertSpecMap(h, `name: renamed-alert
description: Changed
priority: p4
enabled: false
groupByKeys: [coralogix.metadata.subsystemName]
entityLabels: {security_severity: low}
alertType:
  logsThreshold:
    logsFilter:
      simpleFilter:
        luceneQuery: "level:warn"
    rules:
      - condition:
          threshold: "20"
          timeWindow: {specificValue: 1h}
          logsThresholdConditionType: lessThan
`))
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		// The API replaces the alert, so each field that the update omits takes its default.
		"update-clear-optional-fields": func(h *harness) {
			h.Create("create with every optional field", alertManifest(alertAllFieldsSpec))
			h.SetSpec("remove the optional fields", alertSpecMap(h, `name: baseline-alert
priority: p3
alertType:
  logsThreshold:
    logsFilter:
      simpleFilter:
        luceneQuery: "level:error"
    rules:
      - condition:
          threshold: "10"
          timeWindow: {specificValue: 10m}
          logsThresholdConditionType: moreThan
`))
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"update-change-type": func(h *harness) {
			h.Create("create an immediate alert", alertManifest(alertMinimalSpec))
			h.SetSpec("change it to a threshold alert", alertSpecMap(h, strings.TrimPrefix(alertThresholdSpec, "")))
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"update-rejected": func(h *harness) {
			h.Create("create", alertManifest(alertMinimalSpec))
			alerts(h).answerNext(http.MethodPut, http.StatusBadRequest, map[string]any{"code": 400, "message": "Bad Request: invalid alert"})
			h.SetSpec("update returns a 400", alertSpecMap(h, "name: renamed\npriority: p3\nalertType:\n  logsImmediate:\n    logsFilter:\n      simpleFilter: {luceneQuery: \"a\"}\n"))
			h.Reconcile("retry")
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"update-when-gone": func(h *harness) {
			h.Create("create", alertManifest(alertMinimalSpec))
			alerts(h).forget(h.StatusID())
			h.SetSpec("update after remote deletion: the 404 removes status.id", alertSpecMap(h, strings.ReplaceAll(strings.TrimPrefix(alertMinimalSpec, ""), "baseline-alert", "renamed-alert")))
			h.Reconcile("recreate")
		},
		// The update 404 removes status.id. A delete before the retry finds a CR with a finalizer
		// and no status id: the shared reconciler removes the finalizer with no API call.
		"delete-after-update-gone": func(h *harness) {
			h.Create("create", alertManifest(alertMinimalSpec))
			alerts(h).forget(h.StatusID())
			h.SetSpec("update after remote deletion: the 404 removes status.id", alertSpecMap(h, strings.ReplaceAll(alertMinimalSpec, "baseline-alert", "renamed-alert")))
			h.Delete("delete a CR that has a finalizer and no status id: no alert is created")
			h.RecordRemote("no remote alert exists", alerts(h).snapshot())
		},
		"bad-status-id": func(h *harness) {
			h.Create("create", alertManifest(alertMinimalSpec))
			setAlertStatusID(h, "not-a-uuid")
			h.Reconcile("update of an unknown id is a 404")
			h.Reconcile("recreate")
			h.Delete("delete")
		},
		// A chart upgrade: the released operator created the alert and wrote status.id and its
		// finalizer. The operator updates that alert, creates none, and deletes it on delete.
		"upgrade-from-released": func(h *harness) {
			const id = "22222222-2222-4222-8222-222222222222"
			alerts(h).put(id, map[string]any{
				"name": "baseline-alert", "priority": "ALERT_DEF_PRIORITY_P3",
				"type": "ALERT_DEF_TYPE_LOGS_IMMEDIATE_OR_UNSPECIFIED",
			}, nil)
			h.CreateReleased("the released operator made the alert: reconcile the CR", alertManifest(alertMinimalSpec),
				[]string{"alert.coralogix.com/finalizer"}, map[string]any{"id": id, "printableStatus": "RemoteSynced"})
			if got := h.StatusID(); got != id {
				h.t.Fatalf("status.id changed from %s to %s", id, got)
			}
			h.Reconcile("reconcile again")
			h.Delete("delete: the alert is deleted by its released id")
			h.RecordRemote("no alert remains", alerts(h).snapshot())
		},
		"delete": func(h *harness) {
			h.Create("create", alertManifest(alertMinimalSpec))
			h.Delete("delete")
			h.Reconcile("delete again")
		},
		"delete-when-gone": func(h *harness) {
			h.Create("create", alertManifest(alertMinimalSpec))
			alerts(h).forget(h.StatusID())
			h.Delete("delete after remote deletion: the API answers 404")
		},
		"delete-rejected": func(h *harness) {
			h.Create("create", alertManifest(alertMinimalSpec))
			alerts(h).answerNext(http.MethodDelete, http.StatusInternalServerError, map[string]any{"code": 500, "message": "Internal Server Error: rejected"})
			h.Delete("delete returns an API error")
			h.Reconcile("retry deletes the alert")
		},
		"selector-mismatch": func(h *harness) {
			h.SetSelector(config.Selector{LabelSelector: labels.SelectorFromSet(labels.Set{"team": "other"})})
			h.Create("create: a direct reconcile does not run the event predicate", alertManifest(alertMinimalSpec))
			h.Reconcile("the selector does not match: delete the remote alert and clear the status")
			h.Delete("delete")
		},

		// The access policy: nil leaves the policy alone, "" removes it, and a value sets it.
		"access-policy-create-set": func(h *harness) {
			h.Create("create with a policy", alertManifest(alertMinimalSpec+"  accessPolicy: '"+alertTestPolicy+"'\n"))
			h.Reconcile("resync: update upserts the policy again")
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"access-policy-create-empty": func(h *harness) {
			h.Create("create with an empty policy: create sends none", alertManifest(alertMinimalSpec+"  accessPolicy: ''\n"))
			h.Reconcile("resync: update deletes the policy")
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"access-policy-update": func(h *harness) {
			h.Create("create without a policy", alertManifest(alertMinimalSpec))
			h.SetSpec("set a policy", alertSpecMap(h, strings.ReplaceAll(alertMinimalSpec, "\n  priority", "\n  accessPolicy: '"+alertTestPolicy+"'\n  priority")))
			h.SetSpec("remove the field: the policy is left unchanged", alertSpecMap(h, alertMinimalSpec))
			h.RecordRemote("the policy stays", alerts(h).snapshot())
			h.SetSpec("set the policy to an empty string: the policy is deleted", alertSpecMap(h, strings.ReplaceAll(alertMinimalSpec, "\n  priority", "\n  accessPolicy: ''\n  priority")))
			h.RecordRemote("the policy is gone", alerts(h).snapshot())
		},

		// References that the operator turns into ids.
		"webhook-by-name": func(h *harness) {
			alerts(h).addWebhook("slack-webhook", 1001)
			alerts(h).addWebhook("pager-webhook", 1002)
			h.Create("create with two webhooks by name: one list", alertManifest(alertMinimalSpec+`  notificationGroup:
    webhooks:
      - notifyOn: triggeredAndResolved
        retriggeringPeriod: {minutes: 10}
        integration:
          integrationRef: {backendRef: {name: slack-webhook}}
      - notifyOn: triggeredOnly
        retriggeringPeriod: {minutes: 20}
        integration:
          integrationRef: {backendRef: {id: 1002}}
`))
			h.Reconcile("resync")
		},
		"webhook-by-name-missing": func(h *harness) {
			h.Create("create with a webhook that does not exist", alertManifest(alertMinimalSpec+`  notificationGroup:
    webhooks:
      - notifyOn: triggeredOnly
        retriggeringPeriod: {minutes: 10}
        integration:
          integrationRef: {backendRef: {name: missing-webhook}}
`))
			h.Reconcile("retry")
		},
		"webhook-by-resource": func(h *harness) {
			seedCR(h, "apiVersion: coralogix.com/v1alpha1\nkind: OutboundWebhook\nmetadata:\n  name: slack\nspec:\n  name: slack\n  outboundWebhookType:\n    slack:\n      url: https://hooks.example.com/slack\n",
				map[string]any{"id": seedID(1), "externalId": "1001"})
			h.Create("create with a webhook resource", alertManifest(alertMinimalSpec+`  notificationGroup:
    webhooks:
      - notifyOn: triggeredOnly
        retriggeringPeriod: {minutes: 10}
        integration:
          integrationRef: {resourceRef: {name: slack}}
`))
		},
		"webhook-resource-without-id": func(h *harness) {
			h.Create("create with a webhook resource that does not exist", alertManifest(alertMinimalSpec+`  notificationGroup:
    webhooks:
      - notifyOn: triggeredOnly
        retriggeringPeriod: {minutes: 10}
        integration:
          integrationRef: {resourceRef: {name: absent}}
`))
			h.Reconcile("retry")
		},
		// The API needs the router notifyOn to match incidentsSettings.notifyOn, which is triggeredOnly
		// when omitted.
		"router-modes": func(h *harness) {
			h.Create("create with the default router", alertManifest(alertMinimalSpec+"  incidentsSettings: {notifyOn: triggeredAndResolved}\n  notificationGroup:\n    router: {notifyOn: triggeredAndResolved}\n"))
			h.SetSpec("route by labels", alertSpecMap(h, alertMinimalSpec+"  entityLabels: {alert_type: security}\n  notificationGroup:\n    router: {notifyOn: triggeredOnly, mode: routingLabels}\n"))
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"destinations": func(h *harness) {
			h.Create("create with a deprecated destination", alertManifest(alertMinimalSpec+`  notificationGroup:
    destinations:
      - connector: {backendRef: {id: connector-1}}
        preset: {backendRef: {id: preset-1}}
        notifyOn: triggeredAndResolved
        retriggeringPeriodMinutes: 5
        triggeredRoutingOverrides:
          configOverrides:
            payloadType: generic_https_default
            messageConfigFields: [{fieldName: title, template: "{{alert.name}}"}]
            connectorConfigFields: [{fieldName: channel, template: general}]
        resolvedRoutingOverrides:
          configOverrides: {payloadType: generic_https_default}
`))
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"case-settings": func(h *harness) {
			h.Create("create with case settings", alertManifest(alertMinimalSpec+`  caseSettings:
    autoResolveMode: disabled
    enrichmentQueries:
      - {query: "source logs | limit 10", type: dataprime}
    destinations:
      - connector: {backendRef: {id: connector-1}}
        preset: {backendRef: {id: preset-1}}
        condition: "true"
        connectorConfigOverrides: [{fieldName: channel, template: cases}]
    overrides:
      kpi:
        thresholds:
          - {type: timeToAcknowledge, priority: p3, threshold: 300s, enabled: true}
          - {type: timeToResolve, priority: p3, threshold: 3600s}
      priorityEscalation:
        enabled: true
        rules:
          - {fromPriority: p3, toPriority: p2, period: 600s}
`))
			h.SetSpec("remove the case settings: the update sends none", alertSpecMap(h, alertMinimalSpec))
			h.RecordRemote("the remote alert", alerts(h).snapshot())
		},
		"slo-by-name": func(h *harness) {
			alerts(h).addSLO("checkout-slo", seedID(5))
			h.Create("create with an SLO by name", alertManifest(`  name: baseline-alert
  priority: p3
  alertType:
    sloThreshold:
      sloDefinition:
        sloRef: {backendRef: {name: checkout-slo}}
      errorBudget:
        rules:
          - condition: {threshold: "0.5"}
`))
		},
		"slo-by-name-missing": func(h *harness) {
			h.Create("create with an SLO that does not exist", alertManifest(`  name: baseline-alert
  priority: p3
  alertType:
    sloThreshold:
      sloDefinition:
        sloRef: {backendRef: {name: missing-slo}}
      errorBudget:
        rules:
          - condition: {threshold: "0.5"}
`))
			h.Reconcile("retry")
		},
		"flow-alert-by-name": func(h *harness) {
			alerts(h).put("00000000-0000-4000-8000-0000000000a1", map[string]any{"name": "first-alert"}, nil)
			alerts(h).put("00000000-0000-4000-8000-0000000000a2", map[string]any{"name": "second-alert"}, nil)
			h.Create("create a flow with alerts by name and by id: one list", alertManifest(`  name: baseline-flow
  priority: p3
  alertType:
    flow:
      stages:
        - timeframeMs: 1000
          timeframeType: upTo
          flowStagesType:
            groups:
              - alertDefs:
                  - alertRef: {backendRef: {name: first-alert}}
                  - alertRef: {backendRef: {name: second-alert}}
                    not: true
                  - alertRef: {backendRef: {id: 00000000-0000-4000-8000-0000000000a3}}
                nextOp: or
                alertsOp: and
      enforceSuppression: true
`))
			h.RecordRemote("the remote alerts", alerts(h).snapshot())
		},
		"flow-alert-by-name-missing": func(h *harness) {
			h.Create("create a flow with an alert that does not exist", alertManifest(`  name: baseline-flow
  priority: p3
  alertType:
    flow:
      stages:
        - timeframeMs: 1000
          timeframeType: upTo
          flowStagesType:
            groups:
              - alertDefs:
                  - alertRef: {backendRef: {name: missing-alert}}
                nextOp: and
                alertsOp: or
`))
			h.Reconcile("retry")
		},
	}
	for name, scenario := range alertSampleScenarios() {
		scenarios[name] = scenario
	}
	return scenarios
}

// alertProjected are the fields of alertDefProperties that every alert type has. The operator
// never reads the properties of an answer, and the type definitions hold defaults that the fake
// does not repeat, so a comparison keeps these fields only. groupByKeys is not one of them: the
// API derives it for some types, such as the keypath of a new-value alert.
var alertProjected = []string{
	"name", "description", "enabled", "priority", "type", "phantomMode", "entityLabels",
	"incidentsSettings", "deleted",
}

// normalizeAlertAnswer keeps what the operator can depend on: the status codes, the error texts, the
// id, and the common fields of the alert. It writes the access policy as granting everything or
// not, and hides the position in the request text that a protobuf parse error names.
func normalizeAlertAnswer(resp any) any {
	answer, ok := resp.(map[string]any)
	if !ok {
		return resp
	}
	if message, ok := answer["message"].(string); ok {
		answer["message"] = protoPosition.ReplaceAllString(message, "(line N:N)")
	}
	if def, ok := answer["alertDef"].(map[string]any); ok {
		if props, ok := def["alertDefProperties"].(map[string]any); ok {
			kept := map[string]any{}
			for _, key := range alertProjected {
				if value, ok := props[key]; ok {
					kept[key] = value
				}
			}
			def["alertDefProperties"] = kept
		}
	}
	if access, ok := answer["access"].(map[string]any); ok {
		if policy, ok := access["accessPolicy"].(string); ok {
			access["accessPolicy"] = describeAlertPolicy(policy)
		}
	}
	return answer
}

// describeAlertPolicy says whether a policy grants every permission by default or restricts some.
func describeAlertPolicy(policy string) string {
	var parsed struct {
		Default struct {
			Permissions map[string]string `json:"permissions"`
		} `json:"default"`
	}
	if err := json.Unmarshal([]byte(policy), &parsed); err != nil {
		return "<unreadable policy>"
	}
	for _, value := range parsed.Default.Permissions {
		if value != "grant" {
			return "<restricted policy>"
		}
	}
	return "<grants everything>"
}

// TestAlertCreateWithoutAlertDef records a bug of the handwritten controller: it reads the id from
// createResponse.AlertDef without a nil check, so a Create answer without alertDef panics the
// reconcile. controller-runtime recovers the panic and retries. A scenario cannot show it, because
// a panic ends the step before the golden has it.
func TestAlertCreateWithoutAlertDef(t *testing.T) {
	h := newHarness(t, kinds["alert"], "create-without-alert-def")
	alerts(h).answerNext(http.MethodPost, http.StatusOK, map[string]any{})
	recovered := func() (value any) {
		defer func() { value = recover() }()
		h.Create("create answers without the alertDef", alertManifest(alertMinimalSpec))
		return nil
	}()
	if recovered == nil {
		t.Fatal("the reconcile did not panic: the controller now handles a Create answer without alertDef. Record the new behavior in a scenario.")
	}
}
