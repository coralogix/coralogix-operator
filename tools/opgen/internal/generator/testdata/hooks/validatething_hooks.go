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
	"errors"

	"github.com/go-logr/logr"
	"k8s.io/utils/ptr"

	validatethingsservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/validate_things_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	"github.com/coralogix/coralogix-operator/v2/internal/validateonly"
)

// These are the handwritten hooks of the synthetic ValidateThing kind. The generator tests copy this
// file into the controller package of a copy of the operator and build it there. The hooks write
// into the body whether they run in a validate-only check, so a test can read it from the request.

// forbiddenName is a name that the validate hook rejects.
const forbiddenName = "forbidden"

func (r *ValidateThingReconciler) validate(_ context.Context, _ logr.Logger, cr *coralogixv1alpha1.ValidateThing) error {
	if cr.Spec.Name == forbiddenName {
		return errors.New("the name is forbidden")
	}
	return nil
}

func (r *ValidateThingReconciler) beforeCreate(ctx context.Context, _ logr.Logger, _ *coralogixv1alpha1.ValidateThing, body *validatethingsservice.CreateValidateThingRequest) error {
	body.Description = ptr.To(hookMark(ctx))
	return nil
}

func (r *ValidateThingReconciler) beforeUpdate(ctx context.Context, _ logr.Logger, _ *coralogixv1alpha1.ValidateThing, body *validatethingsservice.UpdateValidateThingRequest) error {
	body.Description = ptr.To(hookMark(ctx))
	return nil
}

// hookMark says whether a hook runs in a validate-only check.
func hookMark(ctx context.Context) string {
	if validateonly.PlanCheck(ctx) {
		return "plan-check"
	}
	return "reconcile"
}
