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

package baseline

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"sync"
)

// The team of the fake. Its region is the region of the Coralogix cluster. archiveMetricsBucket
// exists in the region; the other bucket does too.
const (
	archiveMetricsTeamRegion  = "eu-north-1"
	archiveMetricsBucket      = "cxo-fidelity-metrics"
	archiveMetricsOtherBucket = "cxo-fidelity-metrics-2"
)

// archiveMetricsTargetFake is the metrics archive API, written from the SDK's openapi.yaml.
//
//	GET  /metrics/data-setup/v1          -> {tenantConfig: {s3, retentionPolicy, disabled, ...}}
//	POST /metrics/data-setup/v1          {s3, retentionPolicy} -> {}        (ConfigureTenant)
//	PUT  /metrics/data-setup/v1          {s3, retentionDays}   -> {}        (Update)
//	POST /metrics/data-setup/v1/disable  -> {}
//
// The team has one configuration. It starts as the team of the recording: an S3 bucket, a
// retention policy of 7 days for each resolution, and a disabled archive. The status codes, error
// texts, and stored values follow fidelity/recorded.json. Each rule names the recorded case that
// shows it.
type archiveMetricsTargetFake struct {
	mu      sync.Mutex
	buckets map[string]bool
	bucket  string
	region  string
	// policy is nil when the team has no retention policy.
	policy   *archiveMetricsPolicy
	disabled bool
	// next holds one forced answer per method and path. The next request to it gets the answer,
	// and the fake does not run the request.
	next map[string]forcedAnswer
}

type archiveMetricsPolicy struct{ raw, fiveMinutes, oneHour int64 }

func newArchiveMetricsTargetFake() apiFake {
	return &archiveMetricsTargetFake{
		buckets:  map[string]bool{archiveMetricsBucket: true, archiveMetricsOtherBucket: true},
		bucket:   archiveMetricsBucket,
		region:   archiveMetricsTeamRegion,
		policy:   &archiveMetricsPolicy{raw: 7, fiveMinutes: 7, oneHour: 7},
		disabled: true,
		next:     map[string]forcedAnswer{},
	}
}

func archiveMetrics(h *harness) *archiveMetricsTargetFake {
	h.t.Helper()
	f, ok := h.API().(*archiveMetricsTargetFake)
	if !ok {
		h.t.Fatal("expected *archiveMetricsTargetFake")
	}
	return f
}

// answerNext makes the next request with the method to the path get this answer.
func (f *archiveMetricsTargetFake) answerNext(method, path string, status int, body any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next[method+" "+path] = forcedAnswer{status: status, body: body}
}

// answerNextError makes the next request with the method to the path get an error answer.
func (f *archiveMetricsTargetFake) answerNextError(method, path string, status int, reason string) {
	st, body := apiError(status, reason)
	f.answerNext(method, path, st, body)
}

// answerNextRouteNotFound makes the next request get the answer for a route that the API does
// not have.
func (f *archiveMetricsTargetFake) answerNextRouteNotFound(method, path string) {
	st, body := routeNotFound()
	f.answerNext(method, path, st, body)
}

func (f *archiveMetricsTargetFake) handle(method, path string, _ url.Values, body any) (int, any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if forced, ok := f.next[method+" "+path]; ok {
		delete(f.next, method+" "+path)
		return forced.status, forced.body
	}
	in, _ := body.(map[string]any)
	switch {
	case method == http.MethodGet && path == archiveMetricsPath:
		return http.StatusOK, f.answer()
	case method == http.MethodPost && path == archiveMetricsPath:
		return f.configure(in)
	case method == http.MethodPut && path == archiveMetricsPath:
		return f.update(in)
	case method == http.MethodPost && path == archiveMetricsDisablePath:
		// Cases "configure and disable twice" and "an update does not enable the archive": a
		// second disable answers the same, and the configuration stays.
		f.disabled = true
		return http.StatusOK, map[string]any{}
	}
	return routeNotFound()
}

// configure follows the cases "configure, update, and disable as the operator does", "configure
// and disable twice", "a configure without a retention policy, with a partial one, and with
// zeros", "a configure without a region, and with another region", and "rejected buckets and
// storage configs".
func (f *archiveMetricsTargetFake) configure(in map[string]any) (int, any) {
	if status, resp := f.checkKeys(in, "s3", "ibm", "gcs", "retentionPolicy"); resp != nil {
		return status, resp
	}
	s3, ok := in["s3"].(map[string]any)
	if !ok {
		return apiError(http.StatusBadRequest, "missing storage config")
	}
	if status, resp := f.checkBucket(s3); resp != nil {
		return status, resp
	}
	// The API cannot place a bucket without the region of the cluster.
	region, _ := s3["region"].(string)
	if region != archiveMetricsTeamRegion {
		return apiError(http.StatusInternalServerError, "internal server error")
	}
	f.bucket, f.region = s3["bucket"].(string), region
	// A request without a retention policy removes the policy. A policy without a resolution sets
	// it to 0.
	f.policy = nil
	if policy, ok := in["retentionPolicy"].(map[string]any); ok {
		f.policy = &archiveMetricsPolicy{
			raw:         archiveMetricsNumber(policy["rawResolution"]),
			fiveMinutes: archiveMetricsNumber(policy["fiveMinutesResolution"]),
			oneHour:     archiveMetricsNumber(policy["oneHourResolution"]),
		}
	}
	f.disabled = false
	return http.StatusOK, map[string]any{}
}

// update follows the cases "configure, update, and disable as the operator does", "retention days:
// zero, absent, negative", "an update with another region, and without a region", and "an update
// does not enable the archive".
func (f *archiveMetricsTargetFake) update(in map[string]any) (int, any) {
	if status, resp := f.checkKeys(in, "s3", "ibm", "gcs", "retentionDays"); resp != nil {
		return status, resp
	}
	if _, ok := in["ibm"]; ok {
		return apiError(http.StatusBadRequest, "invalid storage config")
	}
	days, hasDays := in["retentionDays"].(float64)
	if raw, ok := in["retentionDays"]; ok && !hasDays {
		return apiError(http.StatusBadRequest, fmt.Sprintf("proto: (line 1:2): invalid value for uint32 field retentionDays: %v", raw))
	}
	if hasDays && days < 0 {
		return apiError(http.StatusBadRequest, fmt.Sprintf("proto: (line 1:2): invalid value for uint32 field retentionDays: %d", int64(days)))
	}
	if s3, ok := in["s3"].(map[string]any); ok {
		if status, resp := f.checkBucket(s3); resp != nil {
			return status, resp
		}
		// An update takes the region as it is, and replaces it with "" when the request has none.
		f.bucket = s3["bucket"].(string)
		f.region, _ = s3["region"].(string)
	}
	if hasDays {
		// Zero removes the retention policy. Another value sets every resolution.
		f.policy = nil
		if days > 0 {
			n := int64(days)
			f.policy = &archiveMetricsPolicy{raw: n, fiveMinutes: n, oneHour: n}
		}
	}
	return http.StatusOK, map[string]any{}
}

// checkKeys rejects a field that the request does not have, as the decoder of the gateway does.
func (f *archiveMetricsTargetFake) checkKeys(in map[string]any, allowed ...string) (int, any) {
	known := map[string]bool{}
	for _, key := range allowed {
		known[key] = true
	}
	keys := make([]string, 0, len(in))
	for key := range in {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if !known[key] {
			return apiError(http.StatusBadRequest, fmt.Sprintf("proto: (line 1:2): unknown field %q", key))
		}
	}
	return 0, nil
}

// checkBucket answers 400 for a missing bucket, and for a bucket that the API cannot write to.
func (f *archiveMetricsTargetFake) checkBucket(s3 map[string]any) (int, any) {
	bucket, _ := s3["bucket"].(string)
	if bucket == "" {
		return apiError(http.StatusBadRequest, "the bucket name must not be empty")
	}
	if !f.buckets[bucket] {
		return apiError(http.StatusBadRequest, "Invalid bucket: Cannot write file")
	}
	return 0, nil
}

func archiveMetricsNumber(v any) int64 {
	n, _ := v.(float64)
	return int64(n)
}

func (f *archiveMetricsTargetFake) answer() map[string]any {
	cfg := map[string]any{
		"tenantId":              100000,
		"s3":                    map[string]any{"bucket": f.bucket, "region": f.region},
		"prefix":                "cxo-fidelity",
		"disabled":              f.disabled,
		"managedBy":             "MANAGED_BY_CUSTOMER",
		"managedRetentionClass": "MANAGED_RETENTION_CLASS_UNSPECIFIED",
	}
	if f.policy != nil {
		cfg["retentionPolicy"] = map[string]any{
			"rawResolution":         f.policy.raw,
			"fiveMinutesResolution": f.policy.fiveMinutes,
			"oneHourResolution":     f.policy.oneHour,
		}
	}
	return map[string]any{"tenantConfig": cfg}
}
