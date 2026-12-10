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

package v1alpha1

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

// The released TCO policies kinds show the API in a shape of their own: a rule name is a list in the
// CR and one comma separated string in the API, the CR holds "disabled" where the API reads
// "enabled" on a read, the rule type has other spellings than the API enum, and a policy wrapper and
// a rules object (logRules, spanRules, rumRules) surround the fields that the CR shows flat. These
// tests pin how the existing CR fields map to the request that each kind sends, so that a change of
// the generator, of the contract, or of the manifest that renders these kinds cannot change what
// users already send. A new optional field, enum value, or oneOf arm in the contract leaves these
// bodies unchanged, because the fixtures do not set it. A change that alters a body (a field that
// becomes required on Create, a renamed field, another spelling) changes what users send, so a
// person decides whether to update the expected body.

const tcoPoliciesNamespace = "ns"

func tcoPoliciesRequestJSON(t *testing.T, crYAML string, kind string) string {
	t.Helper()
	ctx := context.Background()
	var request any
	var err error
	switch kind {
	case "logs":
		var cr TCOLogsPolicies
		require.NoError(t, yaml.UnmarshalStrict([]byte(crYAML), &cr))
		cr.Namespace = tcoPoliciesNamespace
		request, err = cr.CreateRequest(ctx, nil)
	case "traces":
		var cr TCOTracesPolicies
		require.NoError(t, yaml.UnmarshalStrict([]byte(crYAML), &cr))
		cr.Namespace = tcoPoliciesNamespace
		request, err = cr.CreateRequest(ctx, nil)
	case "rum":
		var cr TCORumPolicies
		require.NoError(t, yaml.UnmarshalStrict([]byte(crYAML), &cr))
		cr.Namespace = tcoPoliciesNamespace
		request, err = cr.CreateRequest(ctx, nil)
	default:
		t.Fatalf("unknown kind %s", kind)
	}
	require.NoError(t, err)
	data, err := json.Marshal(request)
	require.NoError(t, err)
	return string(data)
}

func TestTCOLogsPoliciesRequestIsFrozen(t *testing.T) {
	cr := `
apiVersion: coralogix.com/v1alpha1
kind: TCOLogsPolicies
metadata: {name: logs}
spec:
  policies:
  - name: shown
    priority: medium
    severities: [info, error]
    applications: {names: ["a", "b"], ruleType: start_with}
    subsystems: {names: ["s"], ruleType: is_not}
    archiveRetention: {backendRef: {id: 11111111-2222-3333-4444-555555555555}}
    disabled: true
    description: text
    priorityOverride:
      quotaBased:
        usageTiers:
        - {dailyQuotaPercentage: "30.5", priority: high}
  - name: routed
    dpxlExpression: "$l.applicationname == 'a'"
    targets:
    - {dataset: logs, dataspace: default, priority: low, archiveRetention: {backendRef: {id: 11111111-2222-3333-4444-555555555555}}}
`
	require.JSONEq(t, `{"policies": [
	  {"logRules": {"severities": ["SEVERITY_INFO", "SEVERITY_ERROR"]},
	   "policy": {
	     "applicationRule": {"name": "a,b", "ruleTypeId": "RULE_TYPE_ID_START_WITH"},
	     "subsystemRule": {"name": "s", "ruleTypeId": "RULE_TYPE_ID_IS_NOT"},
	     "archiveRetention": {"id": "11111111-2222-3333-4444-555555555555"},
	     "description": "text",
	     "disabled": true,
	     "name": "shown",
	     "priority": "PRIORITY_TYPE_MEDIUM",
	     "priorityOverride": {"quotaBased": {"usageTiers": [{"dailyQuotaPercentage": 30.5, "priority": "PRIORITY_TYPE_HIGH"}]}}}},
	  {"logRules": {"dpxlExpression": "$l.applicationname == 'a'"},
	   "policy": {
	     "description": "",
	     "name": "routed",
	     "targets": [{"dataset": "logs", "dataspace": "default", "priority": "PRIORITY_TYPE_LOW",
	                  "archiveRetention": {"id": "11111111-2222-3333-4444-555555555555"}}]}}
	]}`, tcoPoliciesRequestJSON(t, cr, "logs"))
}

func TestTCOLogsPoliciesRuleTypeSpellings(t *testing.T) {
	for spelling, api := range map[string]string{
		"is":         "RULE_TYPE_ID_IS",
		"is_not":     "RULE_TYPE_ID_IS_NOT",
		"start_with": "RULE_TYPE_ID_START_WITH",
		"includes":   "RULE_TYPE_ID_INCLUDES",
	} {
		cr := `
apiVersion: coralogix.com/v1alpha1
kind: TCOLogsPolicies
metadata: {name: logs}
spec:
  policies:
  - {name: p, priority: low, severities: [info], applications: {names: ["a"], ruleType: ` + spelling + `}}
`
		require.JSONEq(t, `{"policies": [{"logRules": {"severities": ["SEVERITY_INFO"]},
		  "policy": {"applicationRule": {"name": "a", "ruleTypeId": "`+api+`"}, "description": "", "name": "p", "priority": "PRIORITY_TYPE_LOW"}}]}`,
			tcoPoliciesRequestJSON(t, cr, "logs"), spelling)
	}
}

func TestTCOLogsPoliciesSeverityAndPrioritySpellings(t *testing.T) {
	cr := `
apiVersion: coralogix.com/v1alpha1
kind: TCOLogsPolicies
metadata: {name: logs}
spec:
  policies:
  - {name: a, priority: block, severities: [debug, verbose, info, warning, error, critical]}
  - {name: b, priority: low, severities: [info]}
  - {name: c, priority: medium, severities: [info]}
  - {name: d, priority: high, severities: [info]}
`
	require.JSONEq(t, `{"policies": [
	  {"logRules": {"severities": ["SEVERITY_DEBUG", "SEVERITY_VERBOSE", "SEVERITY_INFO", "SEVERITY_WARNING", "SEVERITY_ERROR", "SEVERITY_CRITICAL"]},
	   "policy": {"description": "", "name": "a", "priority": "PRIORITY_TYPE_BLOCK"}},
	  {"logRules": {"severities": ["SEVERITY_INFO"]}, "policy": {"description": "", "name": "b", "priority": "PRIORITY_TYPE_LOW"}},
	  {"logRules": {"severities": ["SEVERITY_INFO"]}, "policy": {"description": "", "name": "c", "priority": "PRIORITY_TYPE_MEDIUM"}},
	  {"logRules": {"severities": ["SEVERITY_INFO"]}, "policy": {"description": "", "name": "d", "priority": "PRIORITY_TYPE_HIGH"}}
	]}`, tcoPoliciesRequestJSON(t, cr, "logs"))
}

func TestTCOLogsPoliciesDisabledIsSentAsTheCRHoldsIt(t *testing.T) {
	// An unset disabled sends nothing. An explicit false is sent: the API default is not guessed.
	cr := `
apiVersion: coralogix.com/v1alpha1
kind: TCOLogsPolicies
metadata: {name: logs}
spec:
  policies:
  - {name: unset, priority: low, severities: [info]}
  - {name: enabled-explicit, priority: low, severities: [info], disabled: false}
  - {name: disabled-explicit, priority: low, severities: [info], disabled: true}
`
	require.JSONEq(t, `{"policies": [
	  {"logRules": {"severities": ["SEVERITY_INFO"]}, "policy": {"description": "", "name": "unset", "priority": "PRIORITY_TYPE_LOW"}},
	  {"logRules": {"severities": ["SEVERITY_INFO"]}, "policy": {"description": "", "disabled": false, "name": "enabled-explicit", "priority": "PRIORITY_TYPE_LOW"}},
	  {"logRules": {"severities": ["SEVERITY_INFO"]}, "policy": {"description": "", "disabled": true, "name": "disabled-explicit", "priority": "PRIORITY_TYPE_LOW"}}
	]}`, tcoPoliciesRequestJSON(t, cr, "logs"))
}

func TestTCOLogsPoliciesEmptyListClearsEveryPolicy(t *testing.T) {
	cr := `
apiVersion: coralogix.com/v1alpha1
kind: TCOLogsPolicies
metadata: {name: logs}
spec:
  policies: []
`
	require.JSONEq(t, `{"policies": []}`, tcoPoliciesRequestJSON(t, cr, "logs"))
}

func TestTCOTracesPoliciesRequestIsFrozen(t *testing.T) {
	cr := `
apiVersion: coralogix.com/v1alpha1
kind: TCOTracesPolicies
metadata: {name: traces}
spec:
  policies:
  - name: shown
    priority: medium
    applications: {names: ["a", "b"], ruleType: start_with}
    subsystems: {names: ["s"], ruleType: is_not}
    services: {names: ["svc"], ruleType: includes}
    actions: {names: ["x", "z"], ruleType: is}
    tags:
    - {name: tags.env, values: ["prod", "stage"], ruleType: is}
    archiveRetention: {backendRef: {id: 11111111-2222-3333-4444-555555555555}}
    disabled: true
  - name: routed
    priority: low
    dpxlExpression: "$d.serviceName == 'a'"
`
	require.JSONEq(t, `{"policies": [
	  {"spanRules": {
	     "serviceRule": {"name": "svc", "ruleTypeId": "RULE_TYPE_ID_INCLUDES"},
	     "actionRule": {"name": "x,z", "ruleTypeId": "RULE_TYPE_ID_IS"},
	     "tagRules": [{"tagName": "tags.env", "tagValue": "prod,stage", "ruleTypeId": "RULE_TYPE_ID_IS"}]},
	   "policy": {
	     "applicationRule": {"name": "a,b", "ruleTypeId": "RULE_TYPE_ID_START_WITH"},
	     "subsystemRule": {"name": "s", "ruleTypeId": "RULE_TYPE_ID_IS_NOT"},
	     "archiveRetention": {"id": "11111111-2222-3333-4444-555555555555"},
	     "description": "",
	     "disabled": true,
	     "name": "shown",
	     "priority": "PRIORITY_TYPE_MEDIUM"}},
	  {"spanRules": {"dpxlExpression": "$d.serviceName == 'a'"},
	   "policy": {"description": "", "name": "routed", "priority": "PRIORITY_TYPE_LOW"}}
	]}`, tcoPoliciesRequestJSON(t, cr, "traces"))
}

func TestTCORumPoliciesRequestIsFrozen(t *testing.T) {
	cr := `
apiVersion: coralogix.com/v1alpha1
kind: TCORumPolicies
metadata: {name: rum}
spec:
  policies:
  - name: shown
    priority: medium
    severities: [info, critical]
    applications: {names: ["a"], ruleType: is}
    subsystems: {names: ["s", "t"], ruleType: includes}
    disabled: false
    description: text
  - name: routed
    priority: block
    dpxlExpression: "$d.x == 1"
`
	require.JSONEq(t, `{"policies": [
	  {"rumRules": {"severities": ["SEVERITY_INFO", "SEVERITY_CRITICAL"]},
	   "policy": {
	     "applicationRule": {"name": "a", "ruleTypeId": "RULE_TYPE_ID_IS"},
	     "subsystemRule": {"name": "s,t", "ruleTypeId": "RULE_TYPE_ID_INCLUDES"},
	     "description": "text",
	     "disabled": false,
	     "name": "shown",
	     "priority": "PRIORITY_TYPE_MEDIUM"}},
	  {"rumRules": {"dpxlExpression": "$d.x == 1"},
	   "policy": {"description": "", "name": "routed", "priority": "PRIORITY_TYPE_BLOCK"}}
	]}`, tcoPoliciesRequestJSON(t, cr, "rum"))
}
