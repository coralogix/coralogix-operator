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

package v1beta1

import (
	"context"

	"github.com/go-logr/logr"

	alerts "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"

	coralogixv1beta1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1"
	"github.com/coralogix/coralogix-operator/v2/internal/validateonly"
)

// The hooks of the Alert cover what the API contract cannot state. The functions are in the API
// package, because AlertSet converts its items with them too. Each hook sets the same value each time.

// validate rejects a notification router that sets both id and mode, and records a Warning event
// for a setting that the API accepts and that can miss data.
func (r *AlertReconciler) validate(ctx context.Context, _ logr.Logger, cr *coralogixv1beta1.Alert) error {
	if err := coralogixv1beta1.RouterConflict(&cr.Spec); err != nil {
		return err
	}
	if validateonly.PlanCheck(ctx) {
		// An event is a Kubernetes write: the check of a spec that Kubernetes may never admit
		// records none. The reconcile records it.
		return nil
	}
	r.warnEvaluationPeriod(cr)
	return nil
}

//nolint:unparam // the generated lifecycle fixes the signature of a hook
func (r *AlertReconciler) beforeCreate(_ context.Context, _ logr.Logger, cr *coralogixv1beta1.Alert, body *alerts.CreateAlertDefinitionRequest) error {
	coralogixv1beta1.SetAlertDefProperties(&cr.Spec, body.AlertDefProperties)
	body.AccessPolicy = cr.Spec.ExtractCreateAccessPolicy()
	return nil
}

//nolint:unparam // the generated lifecycle fixes the signature of a hook
func (r *AlertReconciler) beforeUpdate(_ context.Context, _ logr.Logger, cr *coralogixv1beta1.Alert, body *alerts.ReplaceAlertDefinitionRequest) error {
	coralogixv1beta1.SetAlertDefProperties(&cr.Spec, body.AlertDefProperties)
	body.AccessPolicy = cr.Spec.ExtractAccessPolicyAction()
	return nil
}
