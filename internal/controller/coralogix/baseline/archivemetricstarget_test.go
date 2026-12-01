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
	"context"
	"errors"
	"net/http"
	"regexp"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	openapicxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"

	"github.com/coralogix/coralogix-operator/v2/internal/config"
	v1alpha1controllers "github.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/v1alpha1"
)

const (
	archiveMetricsPath        = "/metrics/data-setup/v1"
	archiveMetricsDisablePath = "/metrics/data-setup/v1/disable"
)

func init() {
	register(kind{
		name:     "archivemetricstarget",
		crdFile:  "coralogix.com_archivemetricstargets.yaml",
		resource: "archivemetricstargets",
		newFake:  newArchiveMetricsTargetFake,
		newReconciler: func(cs *openapicxsdk.ClientSet) reconcile.Reconciler {
			return &v1alpha1controllers.ArchiveMetricsTargetReconciler{
				ArchiveMetricsTargetsClient: cs.ArchiveMetrics(),
				Interval:                    reconcileInterval,
			}
		},
		scenarios: archiveMetricsTargetScenarios,
		admission: archiveMetricsTargetAdmission(),
		fidelity: fidelityConfig{
			// The team has one metrics archive. The cases set it to the bucket that the team has.
			overwritesTeam: true,
			teamState: &teamState{
				readPath:     archiveMetricsPath,
				restore:      restoreArchiveMetrics,
				restoreAfter: restoreArchiveMetricsDisabled,
				require:      requireArchiveMetricsTeam,
			},
			normalize: normalizeArchiveMetrics,
			// The cases name the bucket and the region of the team as {{bucket}} and {{region}}, so
			// the recording holds neither.
			recordVars: recordArchiveMetricsVars,
			fakeVars:   map[string]string{"bucket": archiveMetricsBucket, "region": archiveMetricsTeamRegion},
		},
	})
}

// requireArchiveMetricsTeam checks that the team has a disabled S3 archive with one retention
// for every resolution. The cases enable the archive and set the retention, and restore writes
// back the S3 bucket and one retention in days: a team with another setting would keep the change.
func requireArchiveMetricsTeam(read func(path string) (any, error)) error {
	got, err := read(archiveMetricsPath)
	if err != nil {
		return err
	}
	root, _ := got.(map[string]any)
	cfg, _ := root["tenantConfig"].(map[string]any)
	s3, _ := cfg["s3"].(map[string]any)
	if bucket, _ := s3["bucket"].(string); bucket == "" {
		return errors.New("it has no S3 metrics archive; use a team whose metrics archive is set to an S3 bucket")
	}
	if disabled, _ := cfg["disabled"].(bool); !disabled {
		return errors.New("its metrics archive is enabled, and the cases end with it disabled; disable it first")
	}
	policy, _ := cfg["retentionPolicy"].(map[string]any)
	raw, _ := policy["rawResolution"].(float64)
	five, _ := policy["fiveMinutesResolution"].(float64)
	hour, _ := policy["oneHourResolution"].(float64)
	if raw <= 0 || raw != five || raw != hour {
		return errors.New("its retention is not the same number of days for every resolution; the cases restore one number of days")
	}
	return nil
}

// restoreArchiveMetrics writes back the S3 bucket and the retention that GET returned. An update
// keeps the archive disabled.
func restoreArchiveMetrics(original any) fidelityStep {
	root, _ := original.(map[string]any)
	cfg, _ := root["tenantConfig"].(map[string]any)
	policy, _ := cfg["retentionPolicy"].(map[string]any)
	return fidelityStep{
		Method: http.MethodPut,
		Path:   archiveMetricsPath,
		Body:   map[string]any{"s3": cfg["s3"], "retentionDays": policy["rawResolution"]},
	}
}

// restoreArchiveMetricsDisabled disables the archive again. An update keeps the flag, so a case
// that stopped after its configure call and before its own disable step would leave the archive
// of a disabled team enabled. The team is disabled at the start (requireArchiveMetricsTeam), and
// the call is the same when the archive is already disabled.
func restoreArchiveMetricsDisabled(any) []fidelityStep {
	return []fidelityStep{{Method: http.MethodPost, Path: archiveMetricsDisablePath}}
}

// recordArchiveMetricsVars reads the bucket and the region that the team has.
func recordArchiveMetricsVars(t *testing.T, base, apiKey string) map[string]string {
	t.Helper()
	status, resp, err := sendRecordRequest(base, apiKey, http.MethodGet, archiveMetricsPath, nil)
	if err != nil || !succeeded(status) {
		t.Fatalf("read the metrics archive of the team: GET %s returned %d: %v", archiveMetricsPath, status, err)
	}
	root, _ := resp.(map[string]any)
	cfg, _ := root["tenantConfig"].(map[string]any)
	s3, _ := cfg["s3"].(map[string]any)
	bucket, _ := s3["bucket"].(string)
	region, _ := s3["region"].(string)
	return map[string]string{"bucket": bucket, "region": region}
}

var archiveMetricsLinePattern = regexp.MustCompile(`line 1:\d+`)

// normalizeArchiveMetrics removes what names the account (tenantId and prefix), and the column of
// a decoder error, which depends on the bytes of the request.
func normalizeArchiveMetrics(resp any) any {
	root, _ := resp.(map[string]any)
	if cfg, ok := root["tenantConfig"].(map[string]any); ok {
		delete(cfg, "tenantId")
		delete(cfg, "prefix")
	}
	if msg, ok := root["message"].(string); ok {
		root["message"] = archiveMetricsLinePattern.ReplaceAllString(msg, "line 1:<n>")
	}
	return resp
}

// archiveMetricsTargetManifest returns an ArchiveMetricsTarget CR named "target". spec is YAML,
// indented by two spaces.
func archiveMetricsTargetManifest(spec string) string {
	return "apiVersion: coralogix.com/v1alpha1\nkind: ArchiveMetricsTarget\nmetadata:\n  name: target\nspec:\n" + spec
}

func archiveMetricsS3(region, bucket string) string {
	return "  s3Target:\n    region: " + region + "\n    bucketName: " + bucket + "\n"
}

const archiveMetricsPolicySpec = "  resolutionPolicy:\n    rawResolution: 1\n    fiveMinutesResolution: 1\n    oneHourResolution: 1\n"

var (
	// The handwritten kind needs a resolution policy: a CR without one makes it panic.
	archiveMetricsMinimal = archiveMetricsTargetManifest(archiveMetricsS3(archiveMetricsTeamRegion, archiveMetricsBucket) + archiveMetricsPolicySpec)
	archiveMetricsFull    = archiveMetricsTargetManifest(archiveMetricsS3(archiveMetricsTeamRegion, archiveMetricsBucket) + archiveMetricsPolicySpec + "  retentionDays: 2\n")
)

func archiveMetricsSpec(fields map[string]any) map[string]any {
	spec := map[string]any{
		"s3Target":         map[string]any{"region": archiveMetricsTeamRegion, "bucketName": archiveMetricsBucket},
		"resolutionPolicy": map[string]any{"rawResolution": 1, "fiveMinutesResolution": 1, "oneHourResolution": 1},
	}
	for key, value := range fields {
		spec[key] = value
	}
	return spec
}

var archiveMetricsTargetScenarios = map[string]func(h *harness){
	// The sample has placeholders for the region and the bucket, so the API rejects it.
	"create-sample": func(h *harness) {
		h.CreateFromFile("create the sample", "config/samples/v1alpha1/archivemetricstarget/archive-metrics-target.yaml")
	},

	"create-minimal": func(h *harness) {
		h.Create("create: configure the tenant, then update it", archiveMetricsMinimal)
		h.Reconcile("reconcile again: the resync updates")
		h.Reconcile("reconcile again")
	},

	"create-every-field": func(h *harness) {
		h.Create("create with every field: the update sets the retention days", archiveMetricsFull)
		h.Reconcile("reconcile again")
	},

	// The configure request takes the retention policy, and the update takes only the retention
	// days. A CR that sets both ends with the retention days on every resolution.
	"create-partial-resolution-policy": func(h *harness) {
		h.Create("create with only the raw resolution", archiveMetricsTargetManifest(
			archiveMetricsS3(archiveMetricsTeamRegion, archiveMetricsBucket)+"  resolutionPolicy:\n    rawResolution: 4\n"))
		h.Reconcile("reconcile again")
	},

	"create-zero-retention-days": func(h *harness) {
		h.Create("create with retentionDays 0: the update removes the retention policy",
			archiveMetricsTargetManifest(archiveMetricsS3(archiveMetricsTeamRegion, archiveMetricsBucket)+archiveMetricsPolicySpec+"  retentionDays: 0\n"))
	},

	"create-negative-retention-days": func(h *harness) {
		h.Create("create with retentionDays -1: the API rejects the update",
			archiveMetricsTargetManifest(archiveMetricsS3(archiveMetricsTeamRegion, archiveMetricsBucket)+archiveMetricsPolicySpec+"  retentionDays: -1\n"))
		h.Reconcile("reconcile again")
	},

	// A CR without a resolution policy has no scenario: the operator reads the policy without a nil
	// check, so its reconcile panics before any request. A panic ends the step before the golden has
	// it, so TestArchiveMetricsTargetCreateWithoutResolutionPolicy pins it. The admission case "s3
	// target only" shows that the CRD accepts such a CR.

	"create-without-region": func(h *harness) {
		h.Create("create without a region: the API cannot place the bucket", archiveMetricsTargetManifest("  s3Target:\n    bucketName: "+archiveMetricsBucket+"\n"+archiveMetricsPolicySpec))
		h.Delete("delete")
	},

	"create-without-bucket": func(h *harness) {
		h.Create("create without a bucket", archiveMetricsTargetManifest("  s3Target:\n    region: "+archiveMetricsTeamRegion+"\n"+archiveMetricsPolicySpec))
		h.Delete("delete")
	},

	"create-empty-s3": func(h *harness) {
		h.Create("create with an empty s3Target", archiveMetricsTargetManifest("  s3Target: {}\n"+archiveMetricsPolicySpec))
		h.Delete("delete")
	},

	"create-bucket-missing": func(h *harness) {
		h.Create("create with a bucket that does not exist: the API answers 400", archiveMetricsTargetManifest(archiveMetricsS3(archiveMetricsTeamRegion, "cxo-no-such-bucket")+archiveMetricsPolicySpec))
		h.Reconcile("reconcile again")
		h.Delete("delete")
	},

	"create-other-region": func(h *harness) {
		h.Create("create with a region other than the one of the team: the API answers 500", archiveMetricsTargetManifest(archiveMetricsS3("us-east-1", archiveMetricsBucket)+archiveMetricsPolicySpec))
		h.Delete("delete")
	},

	// The CRD accepts a CR without spec or without s3Target. Reconcile then fails before any
	// request.
	"create-without-spec": func(h *harness) {
		h.Create("create without spec: no request", "apiVersion: coralogix.com/v1alpha1\nkind: ArchiveMetricsTarget\nmetadata:\n  name: target\n")
		h.Reconcile("reconcile again")
		h.Delete("delete")
	},

	"create-without-s3": func(h *harness) {
		h.Create("create without an s3Target: no request", archiveMetricsTargetManifest(archiveMetricsPolicySpec+"  retentionDays: 2\n"))
		h.Delete("delete")
	},

	"create-configure-rejected": func(h *harness) {
		archiveMetrics(h).answerNextError(http.MethodPost, archiveMetricsPath, http.StatusInternalServerError, "try again")
		h.Create("create: the configure answers 500", archiveMetricsMinimal)
		h.Reconcile("reconcile again: the API answers as it should")
	},

	// The tenant is configured when the update fails. The CR gets no status id, so the next
	// reconcile configures again, and updates.
	"create-update-rejected": func(h *harness) {
		archiveMetrics(h).answerNextError(http.MethodPut, archiveMetricsPath, http.StatusInternalServerError, "try again")
		h.Create("create: the update answers 500", archiveMetricsMinimal)
		h.Reconcile("reconcile again: configure and update again")
		h.Reconcile("reconcile again")
	},

	"create-route-not-found": func(h *harness) {
		archiveMetrics(h).answerNextRouteNotFound(http.MethodPost, archiveMetricsPath)
		h.Create("create: the API has no such route", archiveMetricsMinimal)
		h.Reconcile("reconcile again: the API answers as it should")
	},

	"create-malformed-response": func(h *harness) {
		archiveMetrics(h).answerNext(http.MethodPost, archiveMetricsPath, http.StatusOK, "not a result")
		h.Create("create: the answer cannot be decoded", archiveMetricsMinimal)
		h.Reconcile("reconcile again: the API answers as it should")
	},

	"create-empty-response": func(h *harness) {
		archiveMetrics(h).answerNext(http.MethodPost, archiveMetricsPath, http.StatusOK, map[string]any{})
		h.Create("create: the answer is an empty object", archiveMetricsMinimal)
	},

	"update-bucket": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		h.SetSpec("change the bucket", archiveMetricsSpec(map[string]any{"s3Target": map[string]any{"region": archiveMetricsTeamRegion, "bucketName": archiveMetricsOtherBucket}}))
		h.Reconcile("reconcile again")
	},

	"update-retention-days": func(h *harness) {
		h.Create("create", archiveMetricsFull)
		h.SetSpec("change the retention days", archiveMetricsSpec(map[string]any{"retentionDays": 5}))
		h.SetSpec("set the retention days to 0: the policy goes", archiveMetricsSpec(map[string]any{"retentionDays": 0}))
	},

	// The update request has no resolution policy: a changed policy sends the same request.
	"update-resolution-policy": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		h.SetSpec("change the resolution policy: the update sends no policy", archiveMetricsSpec(map[string]any{
			"resolutionPolicy": map[string]any{"rawResolution": 3, "fiveMinutesResolution": 3, "oneHourResolution": 3},
		}))
	},

	"update-remove-retention-days": func(h *harness) {
		h.Create("create", archiveMetricsFull)
		h.SetSpec("remove the retention days: the request leaves the field out, and the API keeps the value", archiveMetricsSpec(nil))
	},

	"update-negative-retention-days": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		h.SetSpec("set retentionDays -1: the API rejects it", archiveMetricsSpec(map[string]any{"retentionDays": -1}))
	},

	"update-remove-region": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		h.SetSpec("remove the region: the request leaves it out, and the API stores an empty region", archiveMetricsSpec(map[string]any{"s3Target": map[string]any{"bucketName": archiveMetricsBucket}}))
	},

	"update-to-no-s3": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		h.SetSpec("remove the s3Target: no request", map[string]any{"retentionDays": 2})
		h.Delete("delete")
	},

	"update-rejected": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		archiveMetrics(h).answerNextError(http.MethodPut, archiveMetricsPath, http.StatusBadRequest, "the API rejects this request")
		h.SetSpec("change the bucket: the API rejects it", archiveMetricsSpec(map[string]any{"s3Target": map[string]any{"region": archiveMetricsTeamRegion, "bucketName": archiveMetricsOtherBucket}}))
		h.Reconcile("reconcile again: the API answers as it should")
	},

	// A 404 that names a resource on update is "not found": the shared reconciler removes the
	// status id, and the next reconcile creates again.
	"update-not-found": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		archiveMetrics(h).answerNextError(http.MethodPut, archiveMetricsPath, http.StatusNotFound, "tenant not found")
		h.Reconcile("resync: the API answers 404")
		h.Reconcile("reconcile again: create")
	},

	"update-malformed-response": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		archiveMetrics(h).answerNext(http.MethodPut, archiveMetricsPath, http.StatusOK, "not a result")
		h.Reconcile("resync: the answer cannot be decoded")
		h.Reconcile("reconcile again")
	},

	"delete": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		h.Delete("delete: disable the archive")
	},

	"delete-rejected": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		archiveMetrics(h).answerNextError(http.MethodPost, archiveMetricsDisablePath, http.StatusInternalServerError, "try again")
		h.Delete("delete: the API answers 500")
		h.Reconcile("reconcile again: the API answers as it should")
	},

	"delete-not-found": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		archiveMetrics(h).answerNextError(http.MethodPost, archiveMetricsDisablePath, http.StatusNotFound, "tenant not found")
		h.Delete("delete: a 404 that names a resource is success")
	},

	"delete-route-not-found": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		archiveMetrics(h).answerNextRouteNotFound(http.MethodPost, archiveMetricsDisablePath)
		h.Delete("delete: the API has no such route")
		h.Reconcile("reconcile again: the API answers as it should")
	},

	// A deleted CR without a status id creates nothing. The team has one metrics archive whatever
	// the status holds, so the delete still disables it.
	"delete-without-id": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		setArchiveMetricsStatusID(h, nil)
		h.Delete("delete a CR that has a finalizer and no status id")
		h.Reconcile("reconcile again")
	},

	// A CR that the released operator made has the finalizer and the status id that it wrote. The
	// migration must keep both: the reconcile updates the archive with the status id it finds, the
	// status id stays, and the delete still disables the archive.
	"upgrade-from-released": func(h *harness) {
		h.CreateReleased("the released operator made the target: reconcile the CR", archiveMetricsFull,
			[]string{"archivemetricstarget.coralogix.com/finalizer"}, map[string]any{"id": "archiveMetricsTarget", "printableStatus": "RemoteSynced"})
		if got := h.StatusID(); got != "archiveMetricsTarget" {
			h.t.Fatalf("status.id changed from archiveMetricsTarget to %s", got)
		}
		h.Reconcile("reconcile again")
		h.Delete("delete: disable the archive")
	},

	// A CR that never synced has no status id: its delete still disables the archive.
	"delete-after-failed-create": func(h *harness) {
		archiveMetrics(h).answerNextError(http.MethodPost, archiveMetricsPath, http.StatusInternalServerError, "try again")
		h.Create("create: the configure answers 500", archiveMetricsMinimal)
		h.Delete("delete a CR that never synced")
	},

	// The status id is a fixed text. The operator never sends it, so another id changes nothing.
	"other-status-id": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		other := "another-id"
		setArchiveMetricsStatusID(h, &other)
		h.Reconcile("update with another status id")
		h.Delete("delete with another status id")
	},

	"selector-mismatch": func(h *harness) {
		h.Create("create", archiveMetricsMinimal)
		h.SetSelector(config.Selector{LabelSelector: labels.SelectorFromSet(labels.Set{"team": "archive"})})
		h.Reconcile("reconcile after the selector stops matching the CR: disable the archive")
		h.Reconcile("reconcile again")
	},
}

// setArchiveMetricsStatusID writes status.id of the CR, or removes it when id is nil, as a user
// who edits the status could.
func setArchiveMetricsStatusID(h *harness, id *string) {
	h.t.Helper()
	obj := h.get()
	if id == nil {
		unstructured.RemoveNestedField(obj.Object, "status", "id")
	} else if err := unstructured.SetNestedField(obj.Object, *id, "status", "id"); err != nil {
		h.t.Fatal(err)
	}
	if err := h.client.Status().Update(context.Background(), obj); err != nil {
		h.t.Fatalf("set ArchiveMetricsTarget status id: %v", err)
	}
}

// archiveMetricsTargetAdmission lists the CRs that TestAdmission creates. Each case has one reason
// that the CRD accepts or rejects it.
func archiveMetricsTargetAdmission() map[string]string {
	spec := archiveMetricsTargetManifest
	return map[string]string{
		"sample shape":                     spec(archiveMetricsS3("r", "b") + archiveMetricsPolicySpec + "  retentionDays: 2\n"),
		"s3 target only":                   spec(archiveMetricsS3("r", "b")),
		"s3 target without a region":       spec("  s3Target:\n    bucketName: b\n"),
		"s3 target without a bucket":       spec("  s3Target:\n    region: r\n"),
		"empty s3 target":                  spec("  s3Target: {}\n"),
		"empty bucket and region":          spec("  s3Target:\n    region: \"\"\n    bucketName: \"\"\n"),
		"resolution policy only":           spec(archiveMetricsPolicySpec),
		"empty resolution policy":          spec("  resolutionPolicy: {}\n"),
		"raw resolution only":              spec("  resolutionPolicy:\n    rawResolution: 1\n"),
		"zero resolutions":                 spec("  resolutionPolicy:\n    rawResolution: 0\n    fiveMinutesResolution: 0\n    oneHourResolution: 0\n"),
		"negative resolution":              spec("  resolutionPolicy:\n    rawResolution: -1\n"),
		"string resolution":                spec("  resolutionPolicy:\n    rawResolution: one\n"),
		"retention days only":              spec("  retentionDays: 2\n"),
		"retention days zero":              spec("  retentionDays: 0\n"),
		"negative retention days":          spec("  retentionDays: -1\n"),
		"retention days above uint32":      spec("  retentionDays: 4294967296\n"),
		"fractional retention days":        spec("  retentionDays: 1.5\n"),
		"string retention days":            spec("  retentionDays: two\n"),
		"empty spec":                       spec(" {}\n"),
		"no spec":                          "apiVersion: coralogix.com/v1alpha1\nkind: ArchiveMetricsTarget\nmetadata:\n  name: target\n",
		"unknown field is not an error":    spec(archiveMetricsS3("r", "b") + "  isActive: true\n"),
		"unknown s3 field is not an error": spec("  s3Target:\n    region: r\n    bucketName: b\n    roleArn: arn\n"),
	}
}

// TestArchiveMetricsTargetCreateWithoutResolutionPolicy records a bug of the handwritten
// controller: it reads the resolution policy without a nil check, so a CR with an s3Target and no
// resolutionPolicy panics the reconcile before any request. controller-runtime recovers the panic
// and retries. A scenario cannot show it, because a panic ends the step before the golden has it.
func TestArchiveMetricsTargetCreateWithoutResolutionPolicy(t *testing.T) {
	h := newHarness(t, kinds["archivemetricstarget"], "create-without-resolution-policy")
	recovered := func() (value any) {
		defer func() { value = recover() }()
		h.Create("create with an s3Target and no resolutionPolicy", archiveMetricsTargetManifest(archiveMetricsS3(archiveMetricsTeamRegion, archiveMetricsBucket)))
		return nil
	}()
	if recovered == nil {
		t.Fatal("the reconcile did not panic: the controller now handles a CR without a resolutionPolicy. Record the new behavior in a scenario.")
	}
	if requests := h.server.takeRequests(); len(requests) != 0 {
		t.Fatalf("the reconcile sent %d requests before it panicked, want none", len(requests))
	}
}
