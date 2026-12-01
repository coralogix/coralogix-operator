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
	"net/http"
	"strconv"
	"strings"

	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	openapicxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"

	"github.com/coralogix/coralogix-operator/v2/internal/config"
	v1alpha1controllers "github.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/v1alpha1"
)

func init() {
	register(kind{
		name:     "alertset",
		crdFile:  "coralogix.com_alertsets.yaml",
		resource: "alertsets",
		newFake:  newAlertSetFake,
		newReconciler: func(cs *openapicxsdk.ClientSet) reconcile.Reconciler {
			return alertSetReconcilerProbe{&v1alpha1controllers.AlertSetReconciler{ClientSet: cs, Interval: reconcileInterval}}
		},
		scenarios: alertSetScenarios,
		admission: alertSetAdmission(),
		fidelity: fidelityConfig{
			captureFieldsAreIDs: true,
			deletePath:          func(id string) string { return alertDefsPath + "/" + id },
			normalize:           normalizeAlertSetAnswer,
		},
	})
}

// releasedAlertSetFinalizer is the finalizer that the released operator adds. The handwritten
// reconciler does not export it, so the probe reports it for the finalizer golden. The scenario
// goldens show the finalizer that the reconciler really adds.
const releasedAlertSetFinalizer = "alertset.coralogix.com/finalizer"

// alertSetReconcilerProbe gives the handwritten reconciler the FinalizerName method that the
// shared reconciler has, so the finalizer golden can name it, without a change to the controller.
type alertSetReconcilerProbe struct {
	*v1alpha1controllers.AlertSetReconciler
}

func (alertSetReconcilerProbe) FinalizerName() string { return releasedAlertSetFinalizer }

// alertSetItemYAML is one alert of an AlertSet manifest: a logs immediate alert that filters one
// application.
func alertSetItemYAML(key, name string) string {
	return "    - key: " + key + "\n      spec:\n        name: " + name + "\n        alertType:\n          logsImmediate:\n            logsFilter:\n              simpleFilter:\n                luceneQuery: applicationName:" + key + "\n"
}

func alertSetManifest(items ...string) string {
	return "apiVersion: coralogix.com/v1alpha1\nkind: AlertSet\nmetadata:\n  name: alerts\nspec:\n  alerts:\n" + strings.Join(items, "")
}

// alertSetTwo is the AlertSet that most scenarios start with.
var alertSetTwo = alertSetManifest(alertSetItemYAML("first", "baseline first"), alertSetItemYAML("second", "baseline second"))

func alertSetItem(key, name string) map[string]any {
	return map[string]any{
		"key": key,
		"spec": map[string]any{
			"name": name,
			"alertType": map[string]any{"logsImmediate": map[string]any{"logsFilter": map[string]any{
				"simpleFilter": map[string]any{"luceneQuery": "applicationName:" + key},
			}}},
		},
	}
}

func alertSetSpecMap(items ...any) map[string]any {
	return map[string]any{"alerts": items}
}

// alertSetItemWith returns an alert item and lets the caller change its spec.
func alertSetItemWith(key, name string, change func(spec map[string]any)) map[string]any {
	item := alertSetItem(key, name)
	change(item["spec"].(map[string]any))
	return item
}

// missingConnector makes the API refuse the alert: no connector has this id.
func missingConnector(spec map[string]any) {
	spec["notificationGroup"] = map[string]any{"destinations": []any{map[string]any{
		"connector":                 map[string]any{"backendRef": map[string]any{"id": "baseline-missing-connector"}},
		"notifyOn":                  "triggeredOnly",
		"triggeredRoutingOverrides": map[string]any{},
	}}}
}

// unresolvableConnector gives the alert a connector reference to a Connector CR that does not
// exist: the operator cannot convert the alert, so it sends none.
func unresolvableConnector(spec map[string]any) {
	spec["notificationGroup"] = map[string]any{"destinations": []any{map[string]any{
		"connector":                 map[string]any{"resourceRef": map[string]any{"name": "no-such-connector"}},
		"notifyOn":                  "triggeredOnly",
		"triggeredRoutingOverrides": map[string]any{},
	}}}
}

// createSynced creates the CR. The first reconcile only adds the finalizer, so a second one makes
// the alerts.
func createSynced(h *harness, manifest string) {
	h.t.Helper()
	h.Create("create: the first run adds the finalizer", manifest)
	h.Reconcile("the second run creates the alerts")
}

// alertSetItemYAMLWith is alertSetItemYAML with more spec lines, such as a notification group.
func alertSetItemYAMLWith(key, name, more string) string {
	return alertSetItemYAML(key, name) + more
}

// missingConnectorYAML is a notification group whose connector does not exist: the API refuses the
// alert.
const missingConnectorYAML = "        notificationGroup:\n          destinations:\n            - connector:\n                backendRef:\n                  id: baseline-missing-connector\n              notifyOn: triggeredOnly\n              triggeredRoutingOverrides: {}\n"

func alertSets(h *harness) *alertSetFake {
	h.t.Helper()
	f, ok := h.API().(*alertSetFake)
	if !ok {
		h.t.Fatal("expected *alertSetFake")
	}
	return f
}

var apiRejected = map[string]any{"code": 500, "message": "Internal Server Error: rejected"}

var alertSetScenarios = map[string]func(h *harness){
	"create-sample": func(h *harness) {
		h.CreateFromFile("create the released sample: the first run adds the finalizer", "config/samples/v1alpha1/alertsets/metric_threshold.yaml")
		h.Reconcile("the second run creates the alerts")
		h.Reconcile("resync: replace sends every alert")
	},
	"create-access-policy-sample": func(h *harness) {
		h.CreateFromFile("create the released sample with access policies: the first run adds the finalizer", "config/samples/v1alpha1/alertsets/access_policy.yaml")
		h.Reconcile("the second run creates the alerts: the policy is part of the create request")
		h.Reconcile("resync: replace sends the policy action")
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"create-minimal": func(h *harness) {
		createSynced(h, alertSetTwo)
		h.Reconcile("resync")
		h.Reconcile("resync again")
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"create-single-alert": func(h *harness) {
		createSynced(h, alertSetManifest(alertSetItemYAML("only", "baseline only")))
		h.Reconcile("resync")
	},
	"create-partial-failure": func(h *harness) {
		h.Create("create: the first run adds the finalizer",
			alertSetManifest(alertSetItemYAML("first", "baseline first"), alertSetItemYAMLWith("second", "baseline second", missingConnectorYAML)))
		h.Reconcile("the API creates the first alert and refuses the second: the bulk create answers 200 with a failed index")
		h.Reconcile("retry: the first alert is replaced and the second create fails again")
		h.SetSpec("give the second alert a connector that exists: not possible without a connector, so remove the second alert",
			alertSetSpecMap(alertSetItem("first", "baseline first")))
		h.SetSpec("add the second alert without the connector", alertSetSpecMap(alertSetItem("first", "baseline first"), alertSetItem("second", "baseline second")))
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"create-all-rejected-by-item": func(h *harness) {
		h.Create("create: the first run adds the finalizer",
			alertSetManifest(alertSetItemYAMLWith("first", "baseline first", missingConnectorYAML), alertSetItemYAMLWith("second", "baseline second", missingConnectorYAML)))
		h.Reconcile("the API refuses both alerts")
		h.Delete("delete: no alert has an id, so no request is sent")
	},
	"create-rejected": func(h *harness) {
		alertSets(h).answerNext("create", http.StatusInternalServerError, apiRejected)
		h.Create("create: the first run adds the finalizer", alertSetTwo)
		h.Reconcile("create returns an API error")
		h.Reconcile("retry creates the alerts")
	},
	"create-empty-response": func(h *harness) {
		alertSets(h).answerNext("create", http.StatusOK, map[string]any{})
		h.Create("create: the first run adds the finalizer", alertSetTwo)
		h.Reconcile("create answers 200 with no alerts and no failures")
		h.Reconcile("retry creates the alerts")
	},
	"create-extra-results": func(h *harness) {
		alertSets(h).answerNext("create", http.StatusOK, map[string]any{"alertDefs": []any{
			map[string]any{"id": "00000000-0000-4000-8000-000000000001"},
			map[string]any{"id": "00000000-0000-4000-8000-000000000002"},
			map[string]any{"id": "00000000-0000-4000-8000-000000000003"},
		}})
		h.Create("create: the first run adds the finalizer", alertSetTwo)
		h.Reconcile("create answers with one result more than the request")
		h.Reconcile("retry: the fake creates what the status lacks")
	},
	"create-result-without-id": func(h *harness) {
		alertSets(h).answerNext("create", http.StatusOK, map[string]any{"alertDefs": []any{map[string]any{}, map[string]any{}}})
		h.Create("create: the first run adds the finalizer", alertSetTwo)
		h.Reconcile("create answers with results that have no id")
		h.Reconcile("retry creates the alerts")
	},
	"create-failed-index-out-of-range": func(h *harness) {
		alertSets(h).answerNext("create", http.StatusOK, map[string]any{
			"alertDefs":               []any{map[string]any{"id": "00000000-0000-4000-8000-000000000001"}},
			"failedToCreateAlertDefs": []any{map[string]any{"index": 5, "reason": "bad"}},
		})
		h.Create("create: the first run adds the finalizer", alertSetTwo)
		h.Reconcile("create answers with a failed index that no alert has")
	},
	"create-unresolvable-reference": func(h *harness) {
		h.Create("create: the first run adds the finalizer",
			alertSetManifest(alertSetItemYAML("first", "baseline first"), "    - key: second\n      spec:\n        name: baseline second\n        alertType:\n          logsImmediate:\n            logsFilter:\n              simpleFilter:\n                luceneQuery: applicationName:second\n        notificationGroup:\n          destinations:\n            - connector:\n                resourceRef:\n                  name: no-such-connector\n              notifyOn: triggeredOnly\n              triggeredRoutingOverrides: {}\n"))
		h.Reconcile("one alert references a Connector that does not exist: only the other alert is created")
		h.Reconcile("retry")
	},
	"create-empty-name": func(h *harness) {
		h.Create("create: the first run adds the finalizer",
			alertSetManifest(alertSetItemYAML("first", "baseline first"), alertSetItemYAML("second", "\"\"")))
		h.Reconcile("an alert with an empty name: the CRD accepts it and the API answers 400 for the whole request")
		h.Reconcile("retry")
		h.Delete("delete")
	},
	"update-items": func(h *harness) {
		createSynced(h, alertSetTwo)
		h.SetSpec("rename the first alert and put the items in the other order",
			alertSetSpecMap(alertSetItem("second", "baseline second"), alertSetItem("first", "baseline first renamed")))
		h.SetSpec("add a third alert", alertSetSpecMap(
			alertSetItem("first", "baseline first renamed"), alertSetItem("second", "baseline second"), alertSetItem("third", "baseline third")))
		h.SetSpec("remove the first alert: the API deletes it", alertSetSpecMap(
			alertSetItem("second", "baseline second"), alertSetItem("third", "baseline third")))
		h.RecordRemote("the remote alerts after the updates", alertSets(h).snapshot())
	},
	"update-rename-key": func(h *harness) {
		createSynced(h, alertSetTwo)
		h.SetSpec("change the key of the second alert: the old alert is deleted and a new one is created",
			alertSetSpecMap(alertSetItem("first", "baseline first"), alertSetItem("renamed", "baseline second")))
		h.RecordRemote("the remote alerts after the rename", alertSets(h).snapshot())
	},
	"update-remove-optional-fields": func(h *harness) {
		createSynced(h, alertSetManifest(
			"    - key: first\n      spec:\n        name: baseline first\n        description: described\n        entityLabels:\n          team: baseline\n        alertType:\n          logsImmediate:\n            logsFilter:\n              simpleFilter:\n                luceneQuery: applicationName:first\n"))
		h.SetSpec("remove the description and the labels", alertSetSpecMap(alertSetItem("first", "baseline first")))
	},
	"update-access-policy": func(h *harness) {
		policy := func(value any) func(map[string]any) {
			return func(spec map[string]any) { spec["accessPolicy"] = value }
		}
		createSynced(h, alertSetManifest(alertSetItemYAML("first", "baseline first")))
		h.SetSpec("set a policy: replace upserts it", alertSetSpecMap(alertSetItemWith("first", "baseline first", policy(`{"version":"2025-01-01"}`))))
		h.SetSpec("set the policy to the empty string: replace deletes it", alertSetSpecMap(alertSetItemWith("first", "baseline first", policy(""))))
		h.SetSpec("omit the policy: replace leaves it", alertSetSpecMap(alertSetItem("first", "baseline first")))
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"update-rejected": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).answerNext("replace", http.StatusInternalServerError, apiRejected)
		h.SetSpec("replace returns an API error", alertSetSpecMap(alertSetItem("first", "baseline first changed"), alertSetItem("second", "baseline second")))
		h.Reconcile("retry")
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"update-item-failed": func(h *harness) {
		createSynced(h, alertSetTwo)
		h.SetSpec("the API fails to replace one alert and gives no reason",
			alertSetSpecMap(alertSetItem("first", "baseline first changed"), alertSetItemWith("second", "baseline second", missingConnector)))
		h.SetSpec("fix it", alertSetSpecMap(alertSetItem("first", "baseline first changed"), alertSetItem("second", "baseline second changed")))
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"update-unresolvable-reference": func(h *harness) {
		createSynced(h, alertSetTwo)
		h.SetSpec("change both alerts, and let the second one reference a Connector that does not exist: only the first alert is replaced and the second one is marked Failed",
			alertSetSpecMap(alertSetItem("first", "baseline first changed"), alertSetItemWith("second", "baseline second changed", unresolvableConnector)))
		h.Reconcile("retry: the second alert still cannot be converted")
		h.SetSpec("fix the reference: the second alert is replaced", alertSetSpecMap(alertSetItem("first", "baseline first changed"), alertSetItem("second", "baseline second changed")))
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"update-when-gone": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).remove(alertSets(h).idOf("baseline second"))
		h.Reconcile("replace answers not found for the second alert: its status id is cleared")
		h.Reconcile("the next run creates it again")
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"update-all-gone": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).remove(alertSets(h).idOf("baseline first"))
		alertSets(h).remove(alertSets(h).idOf("baseline second"))
		h.Reconcile("replace answers not found for both alerts")
		h.Reconcile("the next run creates both")
	},
	"update-empty-response": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).answerNext("replace", http.StatusOK, map[string]any{})
		h.Reconcile("replace answers 200 and names no alert")
		h.Reconcile("retry")
	},
	"update-skipped": func(h *harness) {
		createSynced(h, alertSetTwo)
		first := alertSets(h).idOf("baseline first")
		second := alertSets(h).idOf("baseline second")
		alertSets(h).answerNext("replace", http.StatusOK, map[string]any{"skippedIds": []any{first, second}})
		h.Reconcile("replace skips both alerts: no change was detected")
	},
	"update-unknown-id-in-response": func(h *harness) {
		createSynced(h, alertSetTwo)
		first := alertSets(h).idOf("baseline first")
		alertSets(h).answerNext("replace", http.StatusOK, map[string]any{
			"alertDefs":   []any{map[string]any{"id": first}},
			"notFoundIds": []any{"00000000-0000-4000-8000-000000000009"},
		})
		h.Reconcile("replace answers with an id that no alert has, and omits the second alert")
	},
	"upgrade-from-released": func(h *harness) {
		first := alertSets(h).seed("baseline first")
		second := alertSets(h).seed("baseline second")
		h.CreateReleased("the released operator made the alerts: reconcile the CR", alertSetTwo,
			[]string{releasedAlertSetFinalizer}, map[string]any{"alerts": []any{
				map[string]any{"key": "first", "id": first, "state": "Synced"},
				map[string]any{"key": "second", "id": second, "state": "Synced"},
			}})
		h.Reconcile("resync")
		h.Delete("delete")
	},
	"upgrade-released-status-extra-fields": func(h *harness) {
		first := alertSets(h).seed("baseline first")
		h.CreateReleased("a status of operator 2.17.0 with accessPolicyManaged, and a key that the spec no longer has", alertSetTwo,
			[]string{releasedAlertSetFinalizer}, map[string]any{"alerts": []any{
				map[string]any{"key": "first", "id": first, "state": "Synced", "accessPolicyManaged": true},
				map[string]any{"key": "removed", "id": alertSets(h).seed("baseline removed"), "state": "Synced"},
			}})
		h.Reconcile("resync")
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"delete": func(h *harness) {
		createSynced(h, alertSetTwo)
		h.Delete("delete: one bulk delete")
		h.Reconcile("delete again")
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"delete-when-gone": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).remove(alertSets(h).idOf("baseline second"))
		h.Delete("delete after one remote deletion: the API lists an id that is gone neither as deleted nor as not found")
		h.Reconcile("retry")
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"delete-all-gone": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).remove(alertSets(h).idOf("baseline first"))
		alertSets(h).remove(alertSets(h).idOf("baseline second"))
		h.Delete("delete after the remote deletion of both alerts")
		h.Reconcile("retry")
	},
	"delete-not-found-reported": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).answerNext("delete", http.StatusOK, map[string]any{
			"deletedIds":  []any{alertSets(h).idOf("baseline first")},
			"notFoundIds": []any{alertSets(h).idOf("baseline second")},
		})
		h.Delete("delete: the API reports an id as not found")
	},
	"delete-rejected": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).answerNext("delete", http.StatusInternalServerError, apiRejected)
		h.Delete("bulk delete returns an API error")
		h.Reconcile("retry deletes the alerts")
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"delete-bad-request-falls-back": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).answerNext("delete", http.StatusBadRequest, map[string]any{"code": 400, "message": "Bad Request: rejected"})
		h.Delete("bulk delete answers 400: each alert is deleted on its own")
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"delete-fallback-with-gone-alert": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).remove(alertSets(h).idOf("baseline first"))
		alertSets(h).answerNext("delete", http.StatusBadRequest, map[string]any{"code": 400, "message": "Bad Request: rejected"})
		h.Delete("bulk delete answers 400 and one alert is gone: the single delete of a missing alert is success")
	},
	"delete-fallback-rejected": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).answerNext("delete", http.StatusBadRequest, map[string]any{"code": 400, "message": "Bad Request: rejected"})
		alertSets(h).answerNext("deleteOne", http.StatusInternalServerError, apiRejected)
		h.Delete("the single delete of one alert fails")
		h.Reconcile("retry")
	},
	"delete-empty-response": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).answerNext("delete", http.StatusOK, map[string]any{})
		h.Delete("bulk delete answers 200 and names no alert")
		h.Reconcile("retry")
	},
	"delete-unknown-id-in-response": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).answerNext("delete", http.StatusOK, map[string]any{
			"deletedIds": []any{alertSets(h).idOf("baseline first"), alertSets(h).idOf("baseline second"), "00000000-0000-4000-8000-000000000009"},
		})
		h.Delete("bulk delete lists an id that the status does not have")
	},
	"remove-item-delete-rejected": func(h *harness) {
		createSynced(h, alertSetTwo)
		alertSets(h).answerNext("delete", http.StatusInternalServerError, apiRejected)
		h.SetSpec("remove the second alert and the bulk delete fails", alertSetSpecMap(alertSetItem("first", "baseline first")))
		h.Reconcile("retry deletes the second alert")
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"selector-mismatch": func(h *harness) {
		createSynced(h, alertSetTwo)
		h.SetSelector(config.Selector{LabelSelector: labels.SelectorFromSet(labels.Set{"team": "other"})})
		h.Reconcile("the CR no longer matches: the alerts are deleted, status and finalizer are removed")
		h.RecordRemote("the remote alerts", alertSets(h).snapshot())
	},
	"selector-mismatch-before-create": func(h *harness) {
		h.SetSelector(config.Selector{LabelSelector: labels.SelectorFromSet(labels.Set{"team": "other"})})
		h.Create("selector does not match", alertSetTwo)
		h.Reconcile("no remote call")
		h.Delete("delete")
	},
}

func alertSetAdmission() map[string]string {
	header := "apiVersion: coralogix.com/v1alpha1\nkind: AlertSet\nmetadata:\n  name: alerts\nspec:\n"
	item := alertSetItemYAML("first", "baseline first")
	return map[string]string{
		"sample":                         alertSetTwo,
		"without spec":                   "apiVersion: coralogix.com/v1alpha1\nkind: AlertSet\nmetadata:\n  name: alerts\n",
		"empty spec":                     header + "  {}\n",
		"alerts empty":                   header + "  alerts: []\n",
		"alerts null":                    header + "  alerts: null\n",
		"key empty":                      alertSetManifest(strings.Replace(item, "key: first", "key: \"\"", 1)),
		"key without value":              header + "  alerts:\n    - spec:\n        name: x\n        alertType:\n          logsImmediate:\n            logsFilter:\n              simpleFilter:\n                luceneQuery: a:b\n",
		"key uppercase":                  alertSetManifest(strings.Replace(item, "key: first", "key: First", 1)),
		"key with underscore":            alertSetManifest(strings.Replace(item, "key: first", "key: first_alert", 1)),
		"key starts with dash":           alertSetManifest(strings.Replace(item, "key: first", "key: -first", 1)),
		"key ends with dash":             alertSetManifest(strings.Replace(item, "key: first", "key: first-", 1)),
		"key of 63 characters":           alertSetManifest(strings.Replace(item, "key: first", "key: "+strings.Repeat("a", 63), 1)),
		"key of 64 characters":           alertSetManifest(strings.Replace(item, "key: first", "key: "+strings.Repeat("a", 64), 1)),
		"duplicate keys":                 alertSetManifest(item, item),
		"item without spec":              header + "  alerts:\n    - key: first\n",
		"spec without name":              header + "  alerts:\n    - key: first\n      spec:\n        alertType:\n          logsImmediate:\n            logsFilter:\n              simpleFilter:\n                luceneQuery: a:b\n",
		"spec without alert type":        header + "  alerts:\n    - key: first\n      spec:\n        name: x\n",
		"spec with empty type":           header + "  alerts:\n    - key: first\n      spec:\n        name: x\n        alertType: {}\n",
		"unknown field of item":          alertSetManifest(item + "      unknown: true\n"),
		"unknown field of spec":          header + "  alerts:\n    - key: first\n      spec:\n        name: x\n        unknown: true\n        alertType:\n          logsImmediate:\n            logsFilter:\n              simpleFilter:\n                luceneQuery: a:b\n",
		"unknown field of AlertSet spec": alertSetTwo + "  name: set\n",
		"one hundred alerts":             alertSetManifest(alertSetItems(100)...),
		"one hundred and one alerts":     alertSetManifest(alertSetItems(101)...),
	}
}

// alertSetItems returns n alert items with the keys alert-0 to alert-(n-1).
func alertSetItems(n int) []string {
	items := make([]string, 0, n)
	for i := 0; i < n; i++ {
		key := "alert-" + strconv.Itoa(i)
		items = append(items, alertSetItemYAML(key, "baseline "+key))
	}
	return items
}
