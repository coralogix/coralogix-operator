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

package coralogixreconciler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	oapisdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/coralogix/coralogix-operator/v2/internal/config"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

func TestSafeReconcileErrorOmitsRawError(t *testing.T) {
	const fakeValue = "fake-sensitive-value"
	for _, test := range []struct {
		name      string
		operation string
		reason    string
		err       error
		want      string
	}{
		{name: "API error", operation: "create", reason: utils.ReasonRemoteCreationFailed, err: &oapisdk.APIError{Err: errors.New(fakeValue), StatusCode: http.StatusBadRequest, Body: []byte(fakeValue)}, want: "RemoteCreationFailed (operation=create, category=remote-api, HTTP 400)"},
		{name: "transport error", operation: "delete", reason: utils.ReasonRemoteDeletionFailed, err: &oapisdk.APIError{Err: errors.New(fakeValue)}, want: "RemoteDeletionFailed (operation=delete, category=transport)"},
		{name: "Kubernetes error", operation: "update-status", reason: utils.ReasonInternalK8sError, err: apierrors.NewNotFound(schema.GroupResource{Resource: "widgets"}, fakeValue), want: "InternalK8sError (operation=update-status, category=kubernetes)"},
		{name: "validation error", operation: "create", reason: utils.ReasonValidationFailed, err: NewValidationError(errors.New(fakeValue)), want: "ValidationFailed (operation=create, category=validation)"},
		{
			name: "secret access disabled", operation: "create", reason: utils.ReasonRemoteCreationFailed,
			err:  fmt.Errorf("failed to read the Secret of spec.url: %w", config.SecretAccess{Mode: config.SecretAccessNone}.Allows(fakeValue)),
			want: "RemoteCreationFailed (operation=create, category=secret-access, secret-access=none)",
		},
		{
			name: "secret access limited, from a validate hook", operation: "create", reason: utils.ReasonValidationFailed,
			err:  NewValidationError(fmt.Errorf("validation failed: %w", config.SecretAccess{Mode: config.SecretAccessNamespaces, Namespaces: []string{"ops"}}.Allows(fakeValue))),
			want: "ValidationFailed (operation=create, category=secret-access, secret-access=namespaces)",
		},
		{name: "other error", operation: "update", reason: utils.ReasonRemoteUpdateFailed, err: errors.New(fakeValue), want: "RemoteUpdateFailed (operation=update, category=unknown)"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := SafeReconcileError(test.operation, test.reason, test.err).Error()
			if got != test.want || strings.Contains(got, fakeValue) {
				t.Fatalf("safe error = %q, want %q", got, test.want)
			}
		})
	}
}

// The api-error-details flag adds the message field of an API error, and nothing else of the error.
func TestSafeReconcileErrorWithAPIErrorDetails(t *testing.T) {
	const fakeValue = "fake-sensitive-value"
	apiError := func(body string) error {
		return &oapisdk.APIError{Err: errors.New(fakeValue), StatusCode: http.StatusBadRequest, Body: []byte(body)}
	}
	const labels = "RemoteUpdateFailed (operation=update, category=remote-api, HTTP 400)"
	long := strings.Repeat("a", maxAPIErrorMessage+10)
	for _, test := range []struct {
		name    string
		enabled bool
		err     error
		want    string
	}{
		{name: "off", err: apiError(`{"code":3,"message":"alert name must not be empty"}`), want: labels},
		{name: "message", enabled: true, err: apiError(`{"code":3,"message":"alert name must not be empty","details":["` + fakeValue + `"]}`), want: labels + ": alert name must not be empty"},
		{name: "wrapped", enabled: true, err: fmt.Errorf("error on updating Alert: %w", apiError(`{"message":"alert name must not be empty"}`)), want: labels + ": alert name must not be empty"},
		{name: "one line", enabled: true, err: apiError(`{"message":"first line\n  second\tline"}`), want: labels + ": first line second line"},
		{name: "bounded", enabled: true, err: apiError(`{"message":"` + long + `"}`), want: labels + ": " + long[:maxAPIErrorMessage] + "..."},
		{name: "not JSON", enabled: true, err: apiError(fakeValue), want: labels},
		{name: "no message", enabled: true, err: apiError(`{"code":3,"details":"` + fakeValue + `"}`), want: labels},
		{name: "transport", enabled: true, err: &oapisdk.APIError{Err: errors.New(fakeValue)}, want: "RemoteUpdateFailed (operation=update, category=transport)"},
	} {
		t.Run(test.name, func(t *testing.T) {
			previous := config.GetConfig().APIErrorDetails
			config.GetConfig().APIErrorDetails = test.enabled
			t.Cleanup(func() { config.GetConfig().APIErrorDetails = previous })

			got := SafeReconcileError("update", utils.ReasonRemoteUpdateFailed, test.err).Error()
			if got != test.want || strings.Contains(got, fakeValue) {
				t.Fatalf("safe error = %q, want %q", got, test.want)
			}
		})
	}
}
