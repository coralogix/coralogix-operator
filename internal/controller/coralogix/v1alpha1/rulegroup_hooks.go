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
	"context"
	"fmt"

	"github.com/go-logr/logr"

	rulegroups "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/rule_groups_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
)

// The generated conversion builds the subgroups and the rules from the spec. The API takes some values
// in another form than the custom resource shows them, so the hooks set these from the spec:
//
//   - the rule matchers, which the spec holds as applications, subsystems, and severities;
//   - the order of each subgroup and each rule, which is its position in the list;
//   - the source field of a JSON extract rule and of a remove fields rule, which read the text;
//   - the opposite values: the API deletes the source field where the CR keeps it, and overrides the
//     destination field where the CR keeps it;
//   - the escaped value of a JSON parse rule, which the released controller always set;
//   - the block rule: the API has a block and an allow type, and blockingAllMatchingBlocks picks one.
//
// Each run sets every one of these from the spec, not from the body, so a hook that runs again on
// the same body leaves the same result.

func (r *RuleGroupReconciler) beforeCreate(_ context.Context, _ logr.Logger, cr *coralogixv1alpha1.RuleGroup, body *rulegroups.RuleGroupsServiceCreateRuleGroupRequest) error {
	return setRuleGroupParts(cr, body)
}

func (r *RuleGroupReconciler) beforeUpdate(_ context.Context, _ logr.Logger, cr *coralogixv1alpha1.RuleGroup, body *rulegroups.RuleGroupsServiceCreateRuleGroupRequest) error {
	return setRuleGroupParts(cr, body)
}

func setRuleGroupParts(cr *coralogixv1alpha1.RuleGroup, body *rulegroups.RuleGroupsServiceCreateRuleGroupRequest) error {
	body.RuleMatchers = cr.Spec.ExpandRuleMatchers()
	if len(body.RuleSubgroups) != len(cr.Spec.Subgroups) {
		return fmt.Errorf("the request has %d subgroups for the %d of the spec", len(body.RuleSubgroups), len(cr.Spec.Subgroups))
	}
	for i := range cr.Spec.Subgroups {
		specRules, subgroup := cr.Spec.Subgroups[i].Rules, &body.RuleSubgroups[i]
		if len(subgroup.Rules) != len(specRules) {
			return fmt.Errorf("the request has %d rules in subgroup %d for the %d of the spec", len(subgroup.Rules), i+1, len(specRules))
		}
		subgroup.Order = int64(i + 1)
		if subgroup.Rules == nil {
			// The released controller sent no rules as [], never as null.
			subgroup.Rules = []rulegroups.CreateRuleGroupRequestCreateRuleSubgroupCreateRule{}
		}
		for j := range specRules {
			setRuleParts(&specRules[j], &subgroup.Rules[j])
			subgroup.Rules[j].Order = int64(j + 1)
		}
	}
	return nil
}

func setRuleParts(spec *coralogixv1alpha1.RuleGroupRulesV1Rule, rule *rulegroups.CreateRuleGroupRequestCreateRuleSubgroupCreateRule) {
	parameters := &rule.Parameters
	switch {
	case spec.JsonExtract != nil, spec.RemoveFields != nil:
		rule.SourceField = "text"
	case spec.ParseJsonField != nil:
		parameters.JsonParseParameters.DeleteSource = !spec.ParseJsonField.KeepSourceField
		parameters.JsonParseParameters.OverrideDest = !spec.ParseJsonField.KeepDestinationField
		parameters.JsonParseParameters.EscapedValue = rulegroups.PtrBool(true)
	case spec.JsonStringify != nil:
		parameters.JsonStringifyParameters.DeleteSource = spec.JsonStringify.KeepSourceField == nil || !*spec.JsonStringify.KeepSourceField
	case spec.Block != nil && spec.Block.BlockingAllMatchingBlocks != nil && !*spec.Block.BlockingAllMatchingBlocks:
		parameters.BlockParameters = nil
		parameters.AllowParameters = &rulegroups.AllowParameters{
			KeepBlockedLogs: spec.Block.KeepBlockedLogs != nil && *spec.Block.KeepBlockedLogs,
			Rule:            spec.Block.Regex,
		}
	}
}
