// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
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
	"k8s.io/utils/ptr"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
)

// A View without filters sends none in Create and Update, as the UI does for a view with no filter.
func TestViewWithoutFiltersSendsNone(t *testing.T) {
	view := &coralogixv1alpha1.View{Spec: coralogixv1alpha1.ViewSpec{
		Name:          "example",
		TimeSelection: coralogixv1alpha1.ViewTimeSelection{QuickSelection: &coralogixv1alpha1.ViewQuickTimeSelection{Seconds: 900}},
	}}
	create, err := view.CreateRequest(context.Background())
	require.NoError(t, err)
	body, err := json.Marshal(create)
	require.NoError(t, err)
	require.NotContains(t, string(body), "filters")

	update, err := view.UpdateRequest(context.Background())
	require.NoError(t, err)
	body, err = json.Marshal(update)
	require.NoError(t, err)
	require.NotContains(t, string(body), "filters")
}

// A JSON extract rule to the log text sends the destination field TEXT and its path.
func TestRuleGroupJsonExtractToText(t *testing.T) {
	group := &coralogixv1alpha1.RuleGroup{Spec: coralogixv1alpha1.RuleGroupSpec{
		Name: "example",
		Subgroups: []coralogixv1alpha1.RuleGroupRuleSubgroup{{Rules: []coralogixv1alpha1.RuleGroupRulesV1Rule{{
			Name: "to-text",
			JsonExtract: &coralogixv1alpha1.RuleGroupJsonExtractParameters{
				JsonKey:              "worker",
				DestinationField:     "destinationFieldText",
				DestinationFieldText: ptr.To("text.worker"),
			},
		}}}},
	}}
	create, err := group.CreateRequest(context.Background())
	require.NoError(t, err)
	body, err := json.Marshal(create)
	require.NoError(t, err)
	require.Contains(t, string(body), `"destinationFieldType":"DESTINATION_FIELD_TEXT"`)
	require.Contains(t, string(body), `"destinationFieldText":"text.worker"`)
}
