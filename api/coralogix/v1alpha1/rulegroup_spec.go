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

package v1alpha1

import (
	rulegroups "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/rule_groups_service"
)

// The matchers of a rule group are three flat lists in the released CR (applications, subsystems and
// severities), while the API takes one list of matchers. The generated kind cannot express that, so
// the spec holds them as handwritten fields and the hooks of the kind build the matchers.

var rulesSchemaSeverityToOpenAPISeverity = map[RuleSeverity]rulegroups.Value{
	RuleSeverityDebug:    rulegroups.VALUE_VALUE_DEBUG_OR_UNSPECIFIED,
	RuleSeverityVerbose:  rulegroups.VALUE_VALUE_VERBOSE,
	RuleSeverityInfo:     rulegroups.VALUE_VALUE_INFO,
	RuleSeverityWarning:  rulegroups.VALUE_VALUE_WARNING,
	RuleSeverityError:    rulegroups.VALUE_VALUE_ERROR,
	RuleSeverityCritical: rulegroups.VALUE_VALUE_CRITICAL,
}

// +kubebuilder:validation:Enum=Debug;Verbose;Info;Warning;Error;Critical
// Severity to match to.
type RuleSeverity string

const (
	RuleSeverityDebug    RuleSeverity = "Debug"
	RuleSeverityVerbose  RuleSeverity = "Verbose"
	RuleSeverityInfo     RuleSeverity = "Info"
	RuleSeverityWarning  RuleSeverity = "Warning"
	RuleSeverityError    RuleSeverity = "Error"
	RuleSeverityCritical RuleSeverity = "Critical"
)

// ExpandRuleMatchers builds the rule matchers of the request from the applications, subsystems and
// severities of the spec: one matcher for each value, in that order.
func (in *RuleGroupSpec) ExpandRuleMatchers() []rulegroups.RuleMatcher {
	ruleMatchers := make([]rulegroups.RuleMatcher, 0, len(in.Applications)+len(in.Subsystems)+len(in.Severities))

	for _, app := range in.Applications {
		constraintStr := rulegroups.PtrString(app)
		applicationNameConstraint := rulegroups.ApplicationNameConstraint{Value: constraintStr}
		ruleMatchers = append(ruleMatchers, rulegroups.RuleMatcher{ApplicationName: &applicationNameConstraint})
	}

	for _, subSys := range in.Subsystems {
		constraintStr := rulegroups.PtrString(subSys)
		subsystemNameConstraint := rulegroups.SubsystemNameConstraint{Value: constraintStr}
		ruleMatchers = append(ruleMatchers, rulegroups.RuleMatcher{SubsystemName: &subsystemNameConstraint})
	}

	for _, sev := range in.Severities {
		constraintEnum := rulesSchemaSeverityToOpenAPISeverity[sev]
		severityConstraint := rulegroups.SeverityConstraint{Value: constraintEnum.Ptr()}
		ruleMatchers = append(ruleMatchers, rulegroups.RuleMatcher{Severity: &severityConstraint})
	}

	return ruleMatchers
}
