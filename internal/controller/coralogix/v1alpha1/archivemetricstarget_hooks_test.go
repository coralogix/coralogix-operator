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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	metricsdataarchiveservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/metrics_data_archive_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
)

type archiveMetricsRequest struct{ method, path, body string }

// archiveMetricsHookServer answers each request with status and an empty object, and records the
// requests.
func archiveMetricsHookServer(t *testing.T, status *int, requests *[]archiveMetricsRequest) *metricsdataarchiveservice.MetricsDataArchiveServiceAPIService {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		*requests = append(*requests, archiveMetricsRequest{r.Method, r.URL.Path, strings.TrimSpace(string(body))})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(*status)
		answer := `{}`
		if *status != http.StatusOK {
			answer = `{"code":500,"message":"Internal Server Error: internal server error"}`
		}
		_, err = w.Write([]byte(answer))
		require.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	cfg := metricsdataarchiveservice.NewConfiguration()
	cfg.Servers = metricsdataarchiveservice.ServerConfigurations{{URL: server.URL}}
	return metricsdataarchiveservice.NewAPIClient(cfg).MetricsDataArchiveServiceAPI
}

func archiveMetricsTestCR(days *int64) *coralogixv1alpha1.ArchiveMetricsTarget {
	cr := &coralogixv1alpha1.ArchiveMetricsTarget{Spec: coralogixv1alpha1.ArchiveMetricsTargetSpec{
		S3Target: &coralogixv1alpha1.ArchiveMetricsTargetS3Config{Region: ptr.To("r"), BucketName: ptr.To("b")},
	}}
	if days != nil {
		cr.Spec.RetentionDays = ptr.To(coralogixv1alpha1.ArchiveMetricsRetentionDays(*days))
	}
	return cr
}

// validate accepts a CR with exactly one storage target (S3, IBM COS, or GCS), and rejects one with
// none or two.
func TestArchiveMetricsTargetValidate(t *testing.T) {
	r := &ArchiveMetricsTargetReconciler{}
	ctx := context.Background()
	require.NoError(t, r.validate(ctx, logr.Discard(), archiveMetricsTestCR(nil)))
	ibm := &coralogixv1alpha1.ArchiveMetricsTarget{Spec: coralogixv1alpha1.ArchiveMetricsTargetSpec{
		IbmTarget: &coralogixv1alpha1.ArchiveMetricsTargetIbmConfigV2{Crn: ptr.To("crn"), Endpoint: ptr.To("endpoint"), ServiceCrn: ptr.To("service")},
	}}
	require.NoError(t, r.validate(ctx, logr.Discard(), ibm))
	gcs := &coralogixv1alpha1.ArchiveMetricsTarget{Spec: coralogixv1alpha1.ArchiveMetricsTargetSpec{
		GcsTarget: &coralogixv1alpha1.ArchiveMetricsTargetGcsConfig{BucketName: ptr.To("bucket")},
	}}
	require.NoError(t, r.validate(ctx, logr.Discard(), gcs))
	require.ErrorContains(t, r.validate(ctx, logr.Discard(), &coralogixv1alpha1.ArchiveMetricsTarget{}), "exactly one of")
	both := archiveMetricsTestCR(nil)
	both.Spec.GcsTarget = gcs.Spec.GcsTarget
	require.ErrorContains(t, r.validate(ctx, logr.Discard(), both), "exactly one of")
}

// The Configure request carries the IBM COS and GCS targets of the CR.
func TestArchiveMetricsTargetCreateRequestSendsEveryTarget(t *testing.T) {
	ctx := context.Background()
	gcs := &coralogixv1alpha1.ArchiveMetricsTarget{Spec: coralogixv1alpha1.ArchiveMetricsTargetSpec{
		GcsTarget: &coralogixv1alpha1.ArchiveMetricsTargetGcsConfig{BucketName: ptr.To("bucket")},
	}}
	body, err := gcs.CreateRequest(ctx)
	require.NoError(t, err)
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	require.JSONEq(t, `{"gcs":{"bucket":"bucket"}}`, string(raw))

	ibm := &coralogixv1alpha1.ArchiveMetricsTarget{Spec: coralogixv1alpha1.ArchiveMetricsTargetSpec{
		IbmTarget: &coralogixv1alpha1.ArchiveMetricsTargetIbmConfigV2{Crn: ptr.To("crn"), Endpoint: ptr.To("endpoint"), ServiceCrn: ptr.To("service")},
	}}
	update, err := ibm.UpdateRequest(ctx)
	require.NoError(t, err)
	raw, err = json.Marshal(update)
	require.NoError(t, err)
	require.JSONEq(t, `{"ibm":{"crn":"crn","endpoint":"endpoint","serviceCrn":"service"}}`, string(raw))
}

// beforeUpdate sets the whole field: a second run, and a body that already has a value, give the
// same body.
func TestArchiveMetricsTargetBeforeUpdateIsSafeToRepeat(t *testing.T) {
	r := &ArchiveMetricsTargetReconciler{}
	for name, tc := range map[string]struct {
		days *int64
		want *int64
	}{"retention days": {ptr.To(int64(2)), ptr.To(int64(2))}, "zero days": {ptr.To(int64(0)), ptr.To(int64(0))}, "no days": {nil, nil}} {
		t.Run(name, func(t *testing.T) {
			cr := archiveMetricsTestCR(tc.days)
			body, err := cr.UpdateRequest(context.Background())
			require.NoError(t, err)
			body.RetentionDays = ptr.To(int64(99)) // a stale value is replaced, not kept
			require.NoError(t, r.beforeUpdate(context.Background(), logr.Discard(), cr, body))
			require.Equal(t, tc.want, body.RetentionDays)
			require.NoError(t, r.beforeUpdate(context.Background(), logr.Discard(), cr, body), "a second run")
			require.Equal(t, tc.want, body.RetentionDays)
		})
	}
}

// afterCreate sends the Update that the released Create sent, and only when the CR has retention
// days. A second run sends the same request.
func TestArchiveMetricsTargetAfterCreateIsSafeToRepeat(t *testing.T) {
	status := http.StatusOK
	var requests []archiveMetricsRequest
	r := &ArchiveMetricsTargetReconciler{Client: archiveMetricsHookServer(t, &status, &requests)}

	require.NoError(t, r.afterCreate(context.Background(), logr.Discard(), archiveMetricsTestCR(nil), map[string]interface{}{}))
	require.Empty(t, requests, "a CR without retention days needs no Update")

	cr := archiveMetricsTestCR(ptr.To(int64(2)))
	want := archiveMetricsRequest{http.MethodPut, "/metrics/data-setup/v1", `{"retentionDays":2,"s3":{"bucket":"b","region":"r"}}`}
	require.NoError(t, r.afterCreate(context.Background(), logr.Discard(), cr, map[string]interface{}{}))
	require.Equal(t, []archiveMetricsRequest{want}, requests)
	require.NoError(t, r.afterCreate(context.Background(), logr.Discard(), cr, map[string]interface{}{}), "a second run")
	require.Equal(t, []archiveMetricsRequest{want, want}, requests)

	status = http.StatusInternalServerError
	require.ErrorContains(t, r.afterCreate(context.Background(), logr.Discard(), cr, map[string]interface{}{}), "setting the retention days")
}
