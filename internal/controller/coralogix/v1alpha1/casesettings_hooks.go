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
	"fmt"

	"github.com/go-logr/logr"
	"k8s.io/utils/ptr"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	casesettingsservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/case_settings_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	coralogixreconciler "github.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/coralogix-reconciler"
)

// beforeUpdate keeps the server ids of the custom resolution codes and the label overrides.
//
// The API mints a new id for each item that an Update sends without one, and keeps the id of an item
// that echoes it. The CR holds no ids, and the operator updates the configuration on every reconcile
// interval, so without this hook every interval would replace every id, and cases that refer to a
// resolution code or an override would lose it. The hook reads the stored configuration once and
// writes the stored id into each item that has none: a custom code is matched by its label, and an
// override by its label key and value, which the API keeps unique. An item that the API does not know
// yet keeps no id and gets a new one. Running the hook again on the same input gives the same body.
func (r *CaseSettingsReconciler) beforeUpdate(ctx context.Context, _ logr.Logger, cr *coralogixv1alpha1.CaseSettings, body *casesettingsservice.UpdateCaseSettingsRequest) error {
	codes := body.CaseLifecycle != nil && body.CaseLifecycle.ResolutionCodes != nil && len(body.CaseLifecycle.ResolutionCodes.CustomCodes) > 0
	overrides := body.LabelOverrides != nil && len(body.LabelOverrides.Items) > 0
	if !codes && !overrides {
		return nil
	}
	id := ptr.Deref(cr.Status.ID, "")
	resp, httpResp, err := r.Client.CaseSettingsServiceGetCaseSettings(ctx, id).Execute()
	if err != nil {
		apiErr := cxsdk.NewAPIError(httpResp, err)
		if cxsdk.IsNotFound(apiErr) {
			return fmt.Errorf("the remote CaseSettings %s no longer exists: %w", id, coralogixreconciler.ErrRemoteResourceGone)
		}
		return fmt.Errorf("error on reading remote CaseSettings %s: %w", id, apiErr)
	}
	if resp == nil {
		return fmt.Errorf("the get response of CaseSettings %s has no resource", id)
	}
	stored := resp.CaseSettings

	if codes {
		ids := map[string][]string{}
		if stored.CaseLifecycle.ResolutionCodes != nil {
			for _, c := range stored.CaseLifecycle.ResolutionCodes.CustomCodes {
				if c.Id != nil && *c.Id != "" {
					ids[c.Label] = append(ids[c.Label], *c.Id)
				}
			}
		}
		items := body.CaseLifecycle.ResolutionCodes.CustomCodes
		// An item that names its id takes that id out of the pool first, so another item never gets it.
		for _, c := range items {
			if c.Id != nil && *c.Id != "" {
				ids[c.Label] = removeString(ids[c.Label], *c.Id)
			}
		}
		for i := range items {
			if items[i].Id != nil && *items[i].Id != "" {
				continue
			}
			if pool := ids[items[i].Label]; len(pool) > 0 {
				items[i].Id = ptr.To(pool[0])
				ids[items[i].Label] = pool[1:]
			}
		}
	}

	if overrides {
		ids := map[[2]string]string{}
		if stored.LabelOverrides != nil {
			for _, o := range stored.LabelOverrides.Items {
				ids[[2]string{o.Label.Key, o.Label.Value}] = o.Id
			}
		}
		items := body.LabelOverrides.Items
		for i := range items {
			if items[i].Id != nil && *items[i].Id != "" {
				continue
			}
			if stored, ok := ids[[2]string{items[i].Label.Key, items[i].Label.Value}]; ok && stored != "" {
				items[i].Id = ptr.To(stored)
			}
		}
	}
	return nil
}

func removeString(list []string, value string) []string {
	out := make([]string, 0, len(list))
	for _, s := range list {
		if s != value {
			out = append(out, s)
		}
	}
	return out
}
