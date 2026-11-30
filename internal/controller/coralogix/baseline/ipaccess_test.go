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
	"errors"
	"net/http"
	"sort"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	openapicxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"

	"github.com/coralogix/coralogix-operator/v2/internal/config"
	v1alpha1controllers "github.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/v1alpha1"
)

func init() {
	register(kind{
		name:     "ipaccess",
		crdFile:  "coralogix.com_ipaccesses.yaml",
		resource: "ipaccesses",
		newFake:  newIPAccessFake,
		newReconciler: func(cs *openapicxsdk.ClientSet) reconcile.Reconciler {
			return &v1alpha1controllers.IPAccessReconciler{IPAccesssClient: cs.IPAccess(), Interval: reconcileInterval}
		},
		scenarios: ipAccessScenarios,
		admission: ipAccessAdmission(),
		fidelity: fidelityConfig{
			// A DELETE clears every entry of the team, and the cases write the entries and the
			// support access of the team. The recorder writes the first state back at the end.
			overwritesTeam: true,
			teamState: &teamState{
				readPath: ipAccessPath,
				restore:  restoreIPAccess,
				require:  requireIPAccessTeam,
			},
			prepare:    prepareIPAccessAnswer,
			recordVars: ipAccessRecordVars,
			fakeVars:   map[string]string{"id": ipAccessFakeTeam},
		},
	})
}

// ipAccessRecordVars reads the id of the settings of the team, which the real API derives from
// the API key. The recording shows it as {{id}}.
func ipAccessRecordVars(t *testing.T, base, apiKey string) map[string]string {
	t.Helper()
	status, resp, err := sendRecordRequest(base, apiKey, http.MethodGet, ipAccessPath, nil)
	if err != nil || status != http.StatusOK {
		t.Fatalf("read the IP access settings: %d %v", status, err)
	}
	id := stringAt(resp, "settings.id")
	if id == "" {
		t.Fatal("the IP access settings of the team have no id")
	}
	return map[string]string{"id": id}
}

// requireIPAccessTeam checks that the team holds no entry and a support access that a request can
// write back. A case writes entries, and the recorder writes the first state back at the end, so
// an entry that the team already had would be lost, and an unspecified support access cannot be
// written back.
func requireIPAccessTeam(read func(path string) (any, error)) error {
	resp, err := read(ipAccessPath)
	if err != nil {
		return err
	}
	settings, _ := valueAt(resp, "settings").(map[string]any)
	if entries, _ := settings["ipAccess"].(map[string]any); len(entries) > 0 {
		return errors.New("it already has IP access entries, and the cases replace them; use a team that has none")
	}
	switch settings["enableCoralogixCustomerSupportAccess"] {
	case ipAccessSupportEnabled, ipAccessSupportDisabled:
		return nil
	}
	return errors.New("its customer support access is unspecified, and a request cannot write that back; use a team where it is enabled or disabled")
}

// restoreIPAccess writes back the support access that the team had. The team had no entry.
func restoreIPAccess(original any) fidelityStep {
	settings, _ := valueAt(original, "settings").(map[string]any)
	return fidelityStep{
		Method: http.MethodPut,
		Path:   ipAccessPath,
		Body: map[string]any{
			"id":                                   settings["id"],
			"enableCoralogixCustomerSupportAccess": settings["enableCoralogixCustomerSupportAccess"],
		},
	}
}

// prepareIPAccessAnswer shows the entries of an answer as a list that is sorted by range. The API
// answers them as a map from an id that it makes for each write, so two answers of one state
// differ in the keys, and a placeholder for the id would make two keys equal.
func prepareIPAccessAnswer(resp any) any {
	root, _ := resp.(map[string]any)
	settings, _ := root["settings"].(map[string]any)
	entries, ok := settings["ipAccess"].(map[string]any)
	if !ok {
		return resp
	}
	list := make([]any, 0, len(entries))
	for _, entry := range entries {
		list = append(list, entry)
	}
	sort.Slice(list, func(i, j int) bool {
		a, _ := list[i].(map[string]any)
		b, _ := list[j].(map[string]any)
		if a["ipRange"] != b["ipRange"] {
			return a["ipRange"].(string) < b["ipRange"].(string)
		}
		return a["name"].(string) < b["name"].(string)
	})
	settings["ipAccess"] = list
	return resp
}

// The ranges are from the documentation blocks of RFC 5737, so no real network is named.
const ipAccessSpec = `  enableCoralogixCustomerSupportAccess: disabled
  ipAccess:
    - name: Office
      ipRange: 198.51.100.0/24
      enabled: false
    - name: VPN
      ipRange: 203.0.113.0/24
      enabled: false
`

func ipAccessManifest(spec string) string {
	return "apiVersion: coralogix.com/v1alpha1\nkind: IPAccess\nmetadata:\n  name: ip-access\nspec:\n" + spec
}

func ipAccess(h *harness) *ipAccessFake {
	h.t.Helper()
	f, ok := h.API().(*ipAccessFake)
	if !ok {
		h.t.Fatal("expected *ipAccessFake")
	}
	return f
}

func ipAccessRule(name, ipRange string, enabled any) map[string]any {
	rule := map[string]any{"name": name, "ipRange": ipRange}
	if enabled != nil {
		rule["enabled"] = enabled
	}
	return rule
}

func ipAccessSpecMap(support string, rules ...any) map[string]any {
	spec := map[string]any{"enableCoralogixCustomerSupportAccess": support}
	if len(rules) > 0 {
		spec["ipAccess"] = rules
	}
	return spec
}

func setIPAccessStatusID(h *harness, id string) {
	h.t.Helper()
	obj := h.get()
	if err := unstructured.SetNestedField(obj.Object, id, "status", "id"); err != nil {
		h.t.Fatal(err)
	}
	if err := h.client.Status().Update(context.Background(), obj); err != nil {
		h.t.Fatal(err)
	}
}

var ipAccessScenarios = map[string]func(h *harness){
	"create-sample": func(h *harness) {
		h.CreateFromFile("create the released sample", "config/samples/v1alpha1/ipaccess/ip-access-sample.yaml")
		h.RecordRemote("the entries of the sample", ipAccess(h).snapshot())
		h.Reconcile("resync: replace sends the whole spec and the id")
	},
	"create-minimal": func(h *harness) {
		h.Create("create without entries", ipAccessManifest("  enableCoralogixCustomerSupportAccess: enabled\n"))
		h.RecordRemote("the support access is set", ipAccess(h).snapshot())
		h.Reconcile("resync")
		h.Reconcile("resync again")
	},
	"create-entries": func(h *harness) {
		h.Create("create", ipAccessManifest(ipAccessSpec))
		h.RecordRemote("two entries, and an entry without enabled is disabled", ipAccess(h).snapshot())
		h.Reconcile("resync")
	},
	"create-entry-defaults": func(h *harness) {
		h.Create("create entries without a name or enabled", ipAccessManifest("  enableCoralogixCustomerSupportAccess: disabled\n  ipAccess:\n    - ipRange: 198.51.100.7\n    - ipRange: 203.0.113.0/24\n"))
		h.RecordRemote("the name is empty and the entry is disabled", ipAccess(h).snapshot())
	},
	// An unspecified value sends the API value of unspecified, and the API keeps the stored one.
	"create-unspecified-support": func(h *harness) {
		ipAccess(h).set(ipAccessSupportEnabled)
		h.Create("create with an unspecified support access", ipAccessManifest("  enableCoralogixCustomerSupportAccess: unspecified\n  ipAccess:\n    - name: Office\n      ipRange: 198.51.100.0/24\n"))
		h.RecordRemote("the stored support access is kept", ipAccess(h).snapshot())
	},
	"create-without-spec": func(h *harness) {
		h.Create("create without spec: the support access is not valid", "apiVersion: coralogix.com/v1alpha1\nkind: IPAccess\nmetadata:\n  name: ip-access\n")
		h.Reconcile("retry")
		h.Delete("delete")
	},
	"create-rejected": func(h *harness) {
		ipAccess(h).answerNext(http.MethodPost, http.StatusBadRequest, map[string]any{"code": 400, "message": "Bad Request: rejected"})
		h.Create("create returns an API error", ipAccessManifest(ipAccessSpec))
		h.Reconcile("retry creates the settings")
	},
	"create-invalid-range": func(h *harness) {
		h.Create("create with a range that is not CIDR", ipAccessManifest("  enableCoralogixCustomerSupportAccess: disabled\n  ipAccess:\n    - name: Bad\n      ipRange: not-a-range\n"))
		h.Reconcile("retry")
		h.Delete("delete the CR without a remote id")
	},
	"create-overlapping-ranges": func(h *harness) {
		h.Create("create with two ranges that overlap", ipAccessManifest("  enableCoralogixCustomerSupportAccess: disabled\n  ipAccess:\n    - name: Wide\n      ipRange: 198.51.100.0/24\n    - name: Narrow\n      ipRange: 198.51.100.0/25\n"))
		h.RecordRemote("nothing is written", ipAccess(h).snapshot())
	},
	// The team has entries that no CR made. The API answers 409 for a create, and the operator
	// never reads the settings, so it cannot adopt them: it retries until the entries are gone.
	"create-conflict": func(h *harness) {
		ipAccess(h).set(ipAccessSupportDisabled, ipAccessEntry{name: "Existing", ipRange: "192.0.2.0/24"})
		h.Create("the team already has entries", ipAccessManifest(ipAccessSpec))
		h.Reconcile("retry meets the same answer")
		h.Delete("delete the CR without a remote id: the remote entries stay")
		h.RecordRemote("the entries of the team are untouched", ipAccess(h).snapshot())
	},
	"create-empty-id": func(h *harness) {
		ipAccess(h).answerNext(http.MethodPost, http.StatusOK, map[string]any{"settings": map[string]any{}})
		h.Create("create succeeds without an id", ipAccessManifest(ipAccessSpec))
		h.Reconcile("the answer wrote nothing, so the retry creates the settings")
	},
	"update-fields": func(h *harness) {
		h.Create("create", ipAccessManifest(ipAccessSpec))
		h.SetSpec("rename, enable, add, and drop entries, and enable the support access", ipAccessSpecMap("enabled",
			ipAccessRule("Office renamed", "198.51.100.0/24", true),
			ipAccessRule("Lab", "192.0.2.0/24", false),
		))
		h.RecordRemote("the remote holds the new spec", ipAccess(h).snapshot())
		h.Reconcile("resync")
	},
	"update-clear-entries": func(h *harness) {
		h.Create("create", ipAccessManifest(ipAccessSpec))
		h.SetSpec("remove every entry: the request leaves the list out", ipAccessSpecMap("disabled"))
		h.RecordRemote("the entries are cleared", ipAccess(h).snapshot())
	},
	"update-unspecified-support": func(h *harness) {
		h.Create("create", ipAccessManifest("  enableCoralogixCustomerSupportAccess: enabled\n"))
		h.SetSpec("set the support access to unspecified: the API keeps the stored value", ipAccessSpecMap("unspecified", ipAccessRule("Office", "198.51.100.0/24", false)))
		h.RecordRemote("the support access is still enabled", ipAccess(h).snapshot())
	},
	"update-rejected": func(h *harness) {
		h.Create("create", ipAccessManifest(ipAccessSpec))
		ipAccess(h).answerNext(http.MethodPut, http.StatusBadRequest, map[string]any{"code": 400, "message": "Bad Request: rejected"})
		h.SetSpec("replace returns an API error", ipAccessSpecMap("enabled", ipAccessRule("Office", "198.51.100.0/24", false)))
		h.Reconcile("retry")
	},
	"update-invalid-range": func(h *harness) {
		h.Create("create", ipAccessManifest(ipAccessSpec))
		h.SetSpec("replace with a range that is not CIDR", ipAccessSpecMap("disabled", ipAccessRule("Bad", "300.0.0.0/8", false)))
		h.RecordRemote("the remote keeps the old entries", ipAccess(h).snapshot())
	},
	// The API answers 404 for a missing resource. The shared reconciler drops status.id, and the
	// next reconcile creates the settings again.
	"update-when-gone": func(h *harness) {
		h.Create("create", ipAccessManifest(ipAccessSpec))
		ipAccess(h).set(ipAccessSupportDisabled)
		ipAccess(h).answerNext(http.MethodPut, http.StatusNotFound, map[string]any{"code": 404, "message": "Not Found: settings"})
		h.SetSpec("replace after the settings are gone", ipAccessSpecMap("enabled", ipAccessRule("Office", "198.51.100.0/24", false)))
		h.Reconcile("create again")
	},
	// A change outside the operator: the resync writes the spec again.
	"resync-restores-remote": func(h *harness) {
		h.Create("create", ipAccessManifest(ipAccessSpec))
		ipAccess(h).set(ipAccessSupportEnabled, ipAccessEntry{name: "Added by hand", ipRange: "192.0.2.0/24", enabled: true})
		h.Reconcile("resync replaces what was changed by hand")
		h.RecordRemote("the remote holds the spec", ipAccess(h).snapshot())
	},
	"update-wrong-status-id": func(h *harness) {
		h.Create("create", ipAccessManifest(ipAccessSpec))
		setIPAccessStatusID(h, ipAccessOtherTeam)
		h.Reconcile("replace with the id of another team: the API answers 403")
		h.Delete("delete with the id of another team")
		h.RecordRemote("the remote entries stay", ipAccess(h).snapshot())
	},
	"delete": func(h *harness) {
		h.Create("create", ipAccessManifest("  enableCoralogixCustomerSupportAccess: enabled\n  ipAccess:\n    - name: Office\n      ipRange: 198.51.100.0/24\n"))
		h.Delete("delete: the entries are cleared")
		h.RecordRemote("the support access stays", ipAccess(h).snapshot())
		h.Reconcile("reconcile after the delete")
	},
	"delete-when-gone": func(h *harness) {
		h.Create("create", ipAccessManifest(ipAccessSpec))
		ipAccess(h).answerNext(http.MethodDelete, http.StatusNotFound, map[string]any{"code": 404, "message": "Not Found: settings"})
		h.Delete("delete after the remote settings are gone")
	},
	"delete-rejected": func(h *harness) {
		h.Create("create", ipAccessManifest(ipAccessSpec))
		ipAccess(h).answerNext(http.MethodDelete, http.StatusInternalServerError, map[string]any{"code": 500, "message": "Internal Server Error: rejected"})
		h.Delete("delete returns an API error")
		h.Reconcile("retry deletes")
	},
	"selector-mismatch": func(h *harness) {
		h.SetSelector(config.Selector{LabelSelector: labels.SelectorFromSet(labels.Set{"team": "other"})})
		h.Create("selector does not match", ipAccessManifest(ipAccessSpec))
		h.Reconcile("no remote call")
		h.Delete("delete")
	},
	// The released operator made the settings. The CR keeps its id, and the next reconcile
	// replaces the settings with it.
	"upgrade-from-released": func(h *harness) {
		ipAccess(h).set(ipAccessSupportDisabled, ipAccessEntry{name: "Office", ipRange: "198.51.100.0/24"}, ipAccessEntry{name: "VPN", ipRange: "203.0.113.0/24"})
		h.CreateReleased("the released operator made the settings: reconcile the CR", ipAccessManifest(ipAccessSpec),
			[]string{"ip-access.coralogix.com/finalizer"}, map[string]any{"id": ipAccessFakeTeam, "printableStatus": "RemoteSynced"})
		if got := h.StatusID(); got != ipAccessFakeTeam {
			h.t.Fatalf("status.id changed from %s to %s", ipAccessFakeTeam, got)
		}
		h.Reconcile("reconcile again")
		h.Delete("delete: the settings are deleted by their released id")
		h.RecordRemote("no entry remains", ipAccess(h).snapshot())
	},
}

func ipAccessAdmission() map[string]string {
	rule := func(extra string) string {
		return ipAccessManifest("  enableCoralogixCustomerSupportAccess: disabled\n  ipAccess:\n    - " + extra)
	}
	return map[string]string{
		"sample":              ipAccessManifest(ipAccessSpec),
		"without spec":        "apiVersion: coralogix.com/v1alpha1\nkind: IPAccess\nmetadata:\n  name: ip-access\n",
		"empty spec":          ipAccessManifest("  {}\n"),
		"support absent":      ipAccessManifest("  ipAccess:\n    - ipRange: 198.51.100.0/24\n"),
		"support unspecified": ipAccessManifest("  enableCoralogixCustomerSupportAccess: unspecified\n"),
		"support enabled":     ipAccessManifest("  enableCoralogixCustomerSupportAccess: enabled\n"),
		"support disabled":    ipAccessManifest("  enableCoralogixCustomerSupportAccess: disabled\n"),
		"support upper case":  ipAccessManifest("  enableCoralogixCustomerSupportAccess: ENABLED\n"),
		"support invalid":     ipAccessManifest("  enableCoralogixCustomerSupportAccess: maybe\n"),
		"support empty":       ipAccessManifest("  enableCoralogixCustomerSupportAccess: \"\"\n"),
		"entries empty":       ipAccessManifest("  enableCoralogixCustomerSupportAccess: disabled\n  ipAccess: []\n"),
		"entry range only":    rule("ipRange: 198.51.100.0/24\n"),
		"entry range absent":  rule("name: Office\n"),
		"entry range empty":   rule("ipRange: \"\"\n"),
		"entry range text":    rule("ipRange: not-a-range\n"),
		"entry name empty":    rule("name: \"\"\n      ipRange: 198.51.100.0/24\n"),
		"entry enabled null":  rule("ipRange: 198.51.100.0/24\n      enabled: null\n"),
		"entry unknown field": rule("ipRange: 198.51.100.0/24\n      scopes: []\n"),
		"unknown field":       ipAccessManifest("  enableCoralogixCustomerSupportAccess: disabled\n  allowAll: true\n"),
	}
}
