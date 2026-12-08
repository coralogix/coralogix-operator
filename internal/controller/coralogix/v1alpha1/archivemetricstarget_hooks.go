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
	"fmt"

	"github.com/go-logr/logr"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	metricsdataarchiveservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/metrics_data_archive_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
)

// validate rejects a CR without a storage target before any call, as the released kind did for a
// CR without an S3 target: the API needs a storage config, and a Configure without one is a 400.
// The CRD allows at most one target; the check keeps that rule for objects that skip admission.
func (r *ArchiveMetricsTargetReconciler) validate(_ context.Context, _ logr.Logger, cr *coralogixv1alpha1.ArchiveMetricsTarget) error {
	targets := 0
	for _, set := range []bool{cr.Spec.S3Target != nil, cr.Spec.IbmTarget != nil, cr.Spec.GcsTarget != nil} {
		if set {
			targets++
		}
	}
	if targets != 1 {
		return errors.New("archive metrics target must set exactly one of s3Target, ibmTarget, or gcsTarget")
	}
	return nil
}

// beforeUpdate sets the retention days of the Update body from spec.retentionDays. Only Update takes
// it. The API applies it to every resolution, and a body without it keeps the stored retention.
// The hook sets the whole field, so running it again leaves the same body.
func (r *ArchiveMetricsTargetReconciler) beforeUpdate(_ context.Context, _ logr.Logger, cr *coralogixv1alpha1.ArchiveMetricsTarget, body *metricsdataarchiveservice.UpdateTenantRequest) error {
	body.RetentionDays = nil
	if cr.Spec.RetentionDays != nil {
		days := int64(*cr.Spec.RetentionDays)
		body.RetentionDays = &days
	}
	return nil
}

// afterCreate sends the Update that the released Create sent after the Configure: the Configure
// takes the resolutions and cannot take the retention days. A CR without retention days needs no
// Update. The Update is a PUT of the same values, so running it again changes nothing.
func (r *ArchiveMetricsTargetReconciler) afterCreate(ctx context.Context, log logr.Logger, cr *coralogixv1alpha1.ArchiveMetricsTarget, _ map[string]interface{}) error {
	if cr.Spec.RetentionDays == nil {
		return nil
	}
	body, err := cr.UpdateRequest(ctx)
	if err != nil {
		return fmt.Errorf("building the update request of the retention days: %w", err)
	}
	if err := r.beforeUpdate(ctx, log, cr, body); err != nil {
		return err
	}
	log.Info("Setting the retention days of the remote ArchiveMetricsTarget")
	_, httpResp, err := r.Client.MetricsConfiguratorPublicServiceUpdate(ctx).UpdateTenantRequest(*body).Execute()
	if err != nil {
		return fmt.Errorf("setting the retention days: %w", cxsdk.NewAPIError(httpResp, err))
	}
	return nil
}

// afterUpdate has nothing to repair: every Update sends the retention days, so the Update that the
// next run makes after a failed afterCreate sets them. The hook exists because opgen requires it
// with afterCreate.
func (r *ArchiveMetricsTargetReconciler) afterUpdate(_ context.Context, _ logr.Logger, _ *coralogixv1alpha1.ArchiveMetricsTarget, _ map[string]interface{}) error {
	return nil
}
