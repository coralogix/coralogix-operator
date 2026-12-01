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

	"github.com/go-logr/logr"

	"sigs.k8s.io/controller-runtime/pkg/log"

	alerts "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	coralogixv1beta1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1"
)

// The hooks of the AlertSet convert one item of the spec to an item of a bulk request. The item is
// the spec of an Alert, so the conversion is the one that the Alert controller uses. Each hook sets
// the same value each time.

// createItem converts the item for the bulk Create. An empty access policy is no policy.
func (r *AlertSetReconciler) createItem(ctx context.Context, _ logr.Logger, cr *coralogixv1alpha1.AlertSet, item *coralogixv1alpha1.AlertSetItem) (alerts.AlertDefToCreate, error) {
	props, err := r.alertProperties(ctx, cr, item)
	if err != nil {
		return alerts.AlertDefToCreate{}, err
	}
	return alerts.AlertDefToCreate{AlertDefProperties: *props, AccessPolicy: item.Spec.ExtractCreateAccessPolicy()}, nil
}

// replaceItem converts the item for the bulk Replace of the alert with the id. The access policy
// action leaves the remote policy as it is when the spec sets none.
func (r *AlertSetReconciler) replaceItem(ctx context.Context, _ logr.Logger, cr *coralogixv1alpha1.AlertSet, item *coralogixv1alpha1.AlertSetItem, id string) (alerts.AlertDefToReplace, error) {
	props, err := r.alertProperties(ctx, cr, item)
	if err != nil {
		return alerts.AlertDefToReplace{}, err
	}
	return alerts.AlertDefToReplace{Id: &id, AlertDefProperties: props, AccessPolicy: item.Spec.ExtractAccessPolicyAction()}, nil
}

func (r *AlertSetReconciler) alertProperties(ctx context.Context, cr *coralogixv1alpha1.AlertSet, item *coralogixv1alpha1.AlertSetItem) (*alerts.AlertDefProperties, error) {
	return item.Spec.ExtractAlertDefProperties(&coralogixv1beta1.GetResourceRefProperties{
		Ctx:       ctx,
		Log:       log.FromContext(ctx),
		ClientSet: r.ClientSet,
		Namespace: cr.Namespace,
	})
}
