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

// alertAdmission lists the CRs whose admission the baseline records: each one is accepted or
// rejected by the API server, and a rejection records the reason.
func alertAdmission() map[string]string {
	const typeLogsImmediate = "  alertType:\n    logsImmediate:\n      logsFilter:\n        simpleFilter: {luceneQuery: \"a\"}\n"
	head := func(extra string) string {
		return alertManifest("  name: g\n  priority: p3\n" + extra + typeLogsImmediate)
	}
	withType := func(alertType string) string {
		return alertManifest("  name: g\n  priority: p3\n  alertType:\n" + alertType)
	}
	threshold := func(condition string) string {
		return withType("    logsThreshold:\n      logsFilter:\n        simpleFilter: {luceneQuery: \"a\"}\n      rules:\n        - condition:\n" + condition)
	}
	out := map[string]string{
		"sample":                          alertManifest(alertMinimalSpec),
		"without spec":                    "apiVersion: coralogix.com/v1beta1\nkind: Alert\nmetadata:\n  name: alert\n",
		"empty spec":                      alertManifest("  {}\n"),
		"name absent":                     alertManifest("  priority: p3\n" + typeLogsImmediate),
		"name empty":                      alertManifest("  name: \"\"\n  priority: p3\n" + typeLogsImmediate),
		"priority absent":                 alertManifest("  name: g\n" + typeLogsImmediate),
		"priority p1":                     alertManifest("  name: g\n  priority: p1\n" + typeLogsImmediate),
		"priority p5":                     alertManifest("  name: g\n  priority: p5\n" + typeLogsImmediate),
		"priority unknown":                alertManifest("  name: g\n  priority: p6\n" + typeLogsImmediate),
		"priority upper case":             alertManifest("  name: g\n  priority: P1\n" + typeLogsImmediate),
		"description empty":               head("  description: \"\"\n"),
		"enabled false":                   head("  enabled: false\n"),
		"enabled null":                    head("  enabled: null\n"),
		"phantom mode":                    head("  phantomMode: true\n"),
		"phantom with notification group": head("  phantomMode: true\n  notificationGroup:\n    router: {notifyOn: triggeredOnly}\n"),
		"group by keys":                   head("  groupByKeys: [a, b]\n"),
		"group by keys empty":             head("  groupByKeys: []\n"),
		"group by with immediate":         alertManifest("  name: g\n  priority: p3\n  groupByKeys: [a]\n" + typeLogsImmediate),
		"entity labels":                   head("  entityLabels: {a: b}\n"),
		"entity label empty":              head("  entityLabels: {a: \"\"}\n"),
		"data sources":                    head("  dataSources: [{dataSpace: default, dataSet: logs}]\n"),
		"data source no set":              head("  dataSources: [{dataSpace: default}]\n"),
		"data source empty":               head("  dataSources: [{dataSpace: \"\", dataSet: logs}]\n"),
		"incidents settings":              head("  incidentsSettings: {notifyOn: triggeredAndResolved, retriggeringPeriod: {minutes: 10}}\n"),
		"incidents empty":                 head("  incidentsSettings: {}\n"),
		"incidents notify unknown":        head("  incidentsSettings: {notifyOn: always}\n"),
		"access policy":                   head("  accessPolicy: '{}'\n"),
		"access policy empty":             head("  accessPolicy: ''\n"),

		"schedule":                       head("  schedule: {timeZone: UTC+02}\n"),
		"schedule no zone":               head("  schedule: {}\n"),
		"schedule bad zone":              head("  schedule: {timeZone: Europe/Paris}\n"),
		"schedule zone 1 digit":          head("  schedule: {timeZone: UTC+2}\n"),
		"schedule active on":             head("  schedule:\n    timeZone: UTC+00\n    activeOn: {dayOfWeek: [monday], startTime: \"08:00\", endTime: \"18:00\"}\n"),
		"schedule no days":               head("  schedule:\n    timeZone: UTC+00\n    activeOn: {startTime: \"08:00\"}\n"),
		"schedule empty days":            head("  schedule:\n    timeZone: UTC+00\n    activeOn: {dayOfWeek: []}\n"),
		"schedule unknown day":           head("  schedule:\n    timeZone: UTC+00\n    activeOn: {dayOfWeek: [funday]}\n"),
		"schedule bad time":              head("  schedule:\n    timeZone: UTC+00\n    activeOn: {dayOfWeek: [monday], startTime: \"8:00\"}\n"),
		"schedule time 24":               head("  schedule:\n    timeZone: UTC+00\n    activeOn: {dayOfWeek: [monday], endTime: \"24:00\"}\n"),
		"notification no keys":           head("  notificationGroup: {}\n"),
		"notification router":            head("  notificationGroup:\n    router: {notifyOn: triggeredOnly}\n"),
		"notification router mode":       head("  notificationGroup:\n    router: {notifyOn: triggeredOnly, mode: routingLabels}\n"),
		"notification router bad":        head("  notificationGroup:\n    router: {notifyOn: triggeredOnly, mode: other}\n"),
		"router and destinations":        head("  notificationGroup:\n    router: {notifyOn: triggeredOnly}\n    destinations:\n      - connector: {backendRef: {id: c}}\n        triggeredRoutingOverrides: {}\n"),
		"destination":                    head("  notificationGroup:\n    destinations:\n      - connector: {backendRef: {id: c}}\n        triggeredRoutingOverrides: {}\n"),
		"destination no connector":       head("  notificationGroup:\n    destinations:\n      - triggeredRoutingOverrides: {}\n"),
		"destination both refs":          head("  notificationGroup:\n    destinations:\n      - connector: {backendRef: {id: c}, resourceRef: {name: c}}\n        triggeredRoutingOverrides: {}\n"),
		"destination empty ref":          head("  notificationGroup:\n    destinations:\n      - connector: {}\n        triggeredRoutingOverrides: {}\n"),
		"destination negative retrigger": head("  notificationGroup:\n    destinations:\n      - connector: {backendRef: {id: c}}\n        retriggeringPeriodMinutes: -1\n        triggeredRoutingOverrides: {}\n"),
		"destination no overrides":       head("  notificationGroup:\n    destinations:\n      - connector: {backendRef: {id: c}}\n"),
		"webhook recipients":             head("  notificationGroup:\n    webhooks:\n      - retriggeringPeriod: {}\n        notifyOn: triggeredOnly\n        integration: {recipients: [a@example.com]}\n"),
		"webhook by id":                  head("  notificationGroup:\n    webhooks:\n      - retriggeringPeriod: {minutes: 5}\n        notifyOn: triggeredOnly\n        integration: {integrationRef: {backendRef: {id: 1}}}\n"),
		"webhook by id and name":         head("  notificationGroup:\n    webhooks:\n      - retriggeringPeriod: {}\n        notifyOn: triggeredOnly\n        integration: {integrationRef: {backendRef: {id: 1, name: a}}}\n"),
		"webhook ref empty":              head("  notificationGroup:\n    webhooks:\n      - retriggeringPeriod: {}\n        notifyOn: triggeredOnly\n        integration: {integrationRef: {}}\n"),
		"webhook no integration":         head("  notificationGroup:\n    webhooks:\n      - retriggeringPeriod: {}\n        notifyOn: triggeredOnly\n        integration: {}\n"),
		"webhook no retrigger":           head("  notificationGroup:\n    webhooks:\n      - notifyOn: triggeredOnly\n        integration: {recipients: [a]}\n"),
		"webhook notify default":         head("  notificationGroup:\n    webhooks:\n      - retriggeringPeriod: {}\n        integration: {recipients: [a]}\n"),
		"webhook notify unknown":         head("  notificationGroup:\n    webhooks:\n      - retriggeringPeriod: {}\n        notifyOn: sometimes\n        integration: {recipients: [a]}\n"),
		"excess group":                   head("  notificationGroupExcess:\n    - groupByKeys: [a]\n"),
		"case settings":                  head("  caseSettings: {autoResolveMode: enabled}\n"),
		"case auto resolve bad":          head("  caseSettings: {autoResolveMode: sometimes}\n"),
		"case two enrichments":           head("  caseSettings:\n    enrichmentQueries: [{query: a}, {query: b}]\n"),
		"case enrichment empty":          head("  caseSettings:\n    enrichmentQueries: [{query: \"\"}]\n"),
		"case enrichment type bad":       head("  caseSettings:\n    enrichmentQueries: [{query: a, type: sql}]\n"),
		"case destination":               head("  caseSettings:\n    destinations: [{connector: {backendRef: {id: c}}, condition: \"true\"}]\n"),
		"case destination no cond":       head("  caseSettings:\n    destinations: [{connector: {backendRef: {id: c}}}]\n"),
		"case destination empty cond":    head("  caseSettings:\n    destinations: [{connector: {backendRef: {id: c}}, condition: \"\"}]\n"),
		"case kpi":                       head("  caseSettings:\n    overrides:\n      kpi:\n        thresholds: [{type: timeToResolve, priority: p3, threshold: 60s}]\n"),
		"case kpi bad type":              head("  caseSettings:\n    overrides:\n      kpi:\n        thresholds: [{type: other, priority: p3, threshold: 60s}]\n"),
		"case kpi bad threshold":         head("  caseSettings:\n    overrides:\n      kpi:\n        thresholds: [{type: timeToResolve, priority: p3, threshold: 60}]\n"),
		"case kpi zero threshold":        head("  caseSettings:\n    overrides:\n      kpi:\n        thresholds: [{type: timeToResolve, priority: p3, threshold: 0s}]\n"),
		"case escalation":                head("  caseSettings:\n    overrides:\n      priorityEscalation: {enabled: true, rules: [{fromPriority: p3, toPriority: p2, period: 60s}]}\n"),
		"case escalation no enabled":     head("  caseSettings:\n    overrides:\n      priorityEscalation: {rules: []}\n"),

		"no type":                     alertManifest("  name: g\n  priority: p3\n  alertType: {}\n"),
		"two types":                   withType("    logsImmediate:\n      logsFilter:\n        simpleFilter: {luceneQuery: a}\n    tracingImmediate:\n      tracingFilter:\n        simpleFilter: {tracingLabelFilters: {}}\n"),
		"logs immediate":              withType("    logsImmediate:\n      logsFilter:\n        simpleFilter: {luceneQuery: a}\n"),
		"logs immediate empty":        withType("    logsImmediate: {}\n"),
		"logs immediate filter":       withType("    logsImmediate:\n      logsFilter: {}\n"),
		"logs immediate payload":      withType("    logsImmediate:\n      logsFilter:\n        simpleFilter: {luceneQuery: a}\n      notificationPayloadFilter: [a]\n"),
		"label op unknown":            withType("    logsImmediate:\n      logsFilter:\n        simpleFilter:\n          labelFilters:\n            applicationName: [{value: a, operation: matches}]\n"),
		"label op default":            withType("    logsImmediate:\n      logsFilter:\n        simpleFilter:\n          labelFilters:\n            applicationName: [{value: a}]\n"),
		"label severity bad":          withType("    logsImmediate:\n      logsFilter:\n        simpleFilter:\n          labelFilters:\n            severity: [fatal]\n"),
		"threshold":                   threshold("            threshold: \"1\"\n            timeWindow: {specificValue: 5m}\n            logsThresholdConditionType: moreThan\n"),
		"threshold equals":            threshold("            threshold: \"1\"\n            timeWindow: {specificValue: 5m}\n            logsThresholdConditionType: equals\n"),
		"threshold not equals":        threshold("            threshold: \"1\"\n            timeWindow: {specificValue: 5m}\n            logsThresholdConditionType: notEquals\n"),
		"threshold bad type":          threshold("            threshold: \"1\"\n            timeWindow: {specificValue: 5m}\n            logsThresholdConditionType: between\n"),
		"threshold bad window":        threshold("            threshold: \"1\"\n            timeWindow: {specificValue: 7m}\n            logsThresholdConditionType: moreThan\n"),
		"threshold no window":         threshold("            threshold: \"1\"\n            logsThresholdConditionType: moreThan\n"),
		"threshold number":            threshold("            threshold: 1\n            timeWindow: {specificValue: 5m}\n            logsThresholdConditionType: moreThan\n"),
		"threshold decimal":           threshold("            threshold: \"1.5\"\n            timeWindow: {specificValue: 5m}\n            logsThresholdConditionType: moreThan\n"),
		"threshold no rules":          withType("    logsThreshold:\n      logsFilter:\n        simpleFilter: {luceneQuery: a}\n"),
		"threshold empty rules":       withType("    logsThreshold:\n      logsFilter:\n        simpleFilter: {luceneQuery: a}\n      rules: []\n"),
		"threshold eval delay":        withType("    logsThreshold:\n      logsFilter:\n        simpleFilter: {luceneQuery: a}\n      evaluationDelayMs: -1\n      rules:\n        - condition: {threshold: \"1\", timeWindow: {specificValue: 5m}, logsThresholdConditionType: moreThan}\n"),
		"threshold no data":           withType("    logsThreshold:\n      logsFilter:\n        simpleFilter: {luceneQuery: a}\n      noDataPolicy: {state: noData}\n      rules:\n        - condition: {threshold: \"1\", timeWindow: {specificValue: 5m}, logsThresholdConditionType: moreThan}\n"),
		"threshold no data bad state": withType("    logsThreshold:\n      logsFilter:\n        simpleFilter: {luceneQuery: a}\n      noDataPolicy: {state: missing}\n      rules:\n        - condition: {threshold: \"1\", timeWindow: {specificValue: 5m}, logsThresholdConditionType: moreThan}\n"),
		"threshold no data retire":    withType("    logsThreshold:\n      logsFilter:\n        simpleFilter: {luceneQuery: a}\n      noDataPolicy: {state: ok, autoRetireSeconds: 90}\n      rules:\n        - condition: {threshold: \"1\", timeWindow: {specificValue: 5m}, logsThresholdConditionType: moreThan}\n"),
		"threshold override":          threshold("            threshold: \"1\"\n            timeWindow: {specificValue: 5m}\n            logsThresholdConditionType: moreThan\n          override: {priority: p1}\n"),
		"threshold override bad":      threshold("            threshold: \"1\"\n            timeWindow: {specificValue: 5m}\n            logsThresholdConditionType: moreThan\n          override: {priority: p9}\n"),
		"sloThreshold":                withType("    sloThreshold:\n      sloDefinition: {sloRef: {backendRef: {id: s}}}\n      errorBudget:\n        rules:\n          - condition: {threshold: \"1\"}\n"),
		"slo no arm":                  withType("    sloThreshold:\n      sloDefinition: {sloRef: {backendRef: {id: s}}}\n"),
		"flow":                        withType("    flow:\n      stages:\n        - timeframeMs: 1000\n          timeframeType: upTo\n          flowStagesType:\n            groups:\n              - alertDefs: [{alertRef: {backendRef: {id: a}}}]\n                nextOp: and\n                alertsOp: or\n"),
		"flow no stages":              withType("    flow: {}\n"),
		"flow bad op":                 withType("    flow:\n      stages:\n        - timeframeMs: 1000\n          timeframeType: upTo\n          flowStagesType:\n            groups:\n              - alertDefs: [{alertRef: {backendRef: {id: a}}}]\n                nextOp: xor\n                alertsOp: or\n"),
		"flow both refs":              withType("    flow:\n      stages:\n        - timeframeMs: 1000\n          timeframeType: upTo\n          flowStagesType:\n            groups:\n              - alertDefs: [{alertRef: {backendRef: {id: a}, resourceRef: {name: a}}}]\n                nextOp: and\n                alertsOp: or\n"),
	}
	// Each released sample is accepted: they cover every alert type.
	for name, manifest := range alertSampleManifests() {
		out["released sample "+name] = manifest
	}
	return out
}
