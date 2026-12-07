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

// Package validateonly is the validating admission webhook of the operator. Before Kubernetes stores
// a custom resource, it sends the write that the next reconcile would send, with the AIP-163
// validate_only query parameter set to true. The API runs every check of the real call and stores
// nothing. A rejected write fails the kubectl apply.
//
// The webhook is off by default (-validation-webhook). See docs/validation-webhook.md.
package validateonly

import (
	"context"
	"net/http"

	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	cxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
)

// Kind is a generated kind whose API takes validate_only. The generated registry of each API version
// lists them (GeneratedValidateOnlyKinds).
type Kind struct {
	// Object returns a new empty object of the kind.
	Object func() client.Object
	// Check sends the write that the next reconcile of obj would send, with validate_only=true. It
	// returns nil when the API accepts the write or when it sends nothing, an *AnswerError when the
	// API does not accept it, and any other error when it cannot build the write.
	Check func(ctx context.Context, log logr.Logger, obj client.Object) error
}

// planCheckKey marks the context of a validate-only check.
type planCheckKey struct{}

// WithPlanCheck marks ctx as the context of a validate-only check.
func WithPlanCheck(ctx context.Context) context.Context {
	return context.WithValue(ctx, planCheckKey{}, true)
}

// PlanCheck reports whether ctx belongs to a validate-only check. The validate, beforeCreate,
// adopt, and beforeUpdate hooks run there too, on the body of the check. A hook with a side effect,
// such as a remote write or a Kubernetes write, skips that side effect when PlanCheck is true.
func PlanCheck(ctx context.Context) bool {
	check, _ := ctx.Value(planCheckKey{}).(bool)
	return check
}

// AnswerError is the answer of the API to a write sent with validate_only=true, when the API did
// not accept it. It wraps the *cxsdk.APIError of the answer. Its text is fixed, so a log never shows
// the body of the answer.
type AnswerError struct {
	err error
}

// Answer returns nil when err is nil, and the *AnswerError of the API answer otherwise. A 2xx answer
// whose body the SDK cannot decode is an accepted write: the check does not read the body.
func Answer(httpResp *http.Response, err error) error {
	if err == nil {
		return nil
	}
	apiErr := cxsdk.NewAPIError(httpResp, err)
	if cxsdk.IsDeserializationError(apiErr) {
		return nil
	}
	return &AnswerError{err: apiErr}
}

func (e *AnswerError) Error() string {
	return "the API did not accept the validate-only request"
}

func (e *AnswerError) Unwrap() error {
	return e.err
}
