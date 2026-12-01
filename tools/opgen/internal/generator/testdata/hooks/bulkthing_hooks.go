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

	bulkthingsservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/bulk_things_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
)

// These are the handwritten hooks of the synthetic BulkThing kind. The generator tests copy this
// file into the controller package of a copy of the operator and build it there. A hook missing
// from this file, or a hook with a wrong signature, fails that build. Each hook sets the same value
// each time.

//nolint:unparam // the generated controller fixes the signature of a hook
func (r *BulkThingReconciler) createItem(_ context.Context, _ logr.Logger, _ *coralogixv1alpha1.BulkThing, item *coralogixv1alpha1.BulkThingItem) (bulkthingsservice.ThingToCreate, error) {
	return bulkthingsservice.ThingToCreate{Name: item.Spec.Name, Kind: item.Spec.Kind}, nil
}

//nolint:unparam // the generated controller fixes the signature of a hook
func (r *BulkThingReconciler) replaceItem(_ context.Context, _ logr.Logger, _ *coralogixv1alpha1.BulkThing, item *coralogixv1alpha1.BulkThingItem, id string) (bulkthingsservice.ThingToReplace, error) {
	return bulkthingsservice.ThingToReplace{Id: &id, Name: item.Spec.Name, Kind: item.Spec.Kind}, nil
}
