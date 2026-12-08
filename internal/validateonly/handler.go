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

package validateonly

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"time"

	"github.com/go-logr/logr"
	admissionv1 "k8s.io/api/admission/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	cxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"

	coralogixreconciler "github.com/coralogix/coralogix-operator/v2/internal/controller/coralogix/coralogix-reconciler"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

// Path is the URL path of the webhook. The ValidatingWebhookConfiguration of the chart names it.
const Path = "/validate-only"

// DefaultTimeout bounds one check. The chart gives the API server a timeout of 10 seconds, so the
// webhook answers first: a check that takes too long allows the write with a warning.
const DefaultTimeout = 8 * time.Second

// Selector is the label and namespace selector of the operator (config.Selector).
type Selector interface {
	Matches(labels map[string]string, namespace string) bool
}

// Handler is the admission handler of the webhook. It allows every request that it does not deny:
// only an API that rejects the write denies it.
type Handler struct {
	kinds    map[schema.GroupVersionKind]Kind
	decoder  admission.Decoder
	selector Selector
	timeout  time.Duration
	log      logr.Logger
	// details adds the message field of an API error to a denial (-api-error-details). Off by
	// default: the message can repeat a value of the request, such as a value read from a Secret.
	details bool
}

// NewHandler returns the handler of the kinds. The scheme must hold every kind.
func NewHandler(scheme *runtime.Scheme, selector Selector, timeout time.Duration, log logr.Logger, kinds []Kind) (*Handler, error) {
	h := &Handler{kinds: map[schema.GroupVersionKind]Kind{}, decoder: admission.NewDecoder(scheme), selector: selector, timeout: timeout, log: log}
	for _, kind := range kinds {
		gvk, err := apiutil.GVKForObject(kind.Object(), scheme)
		if err != nil {
			return nil, fmt.Errorf("the scheme has no kind of a validate-only check: %w", err)
		}
		h.kinds[gvk] = kind
	}
	return h, nil
}

// Handle checks a CREATE or UPDATE of a custom resource of a listed kind. It skips (allows) a
// resource outside the selectors of the operator, a resource that is being deleted, an UPDATE that
// does not change the spec, and a write that cannot be built: the reconcile reports that one.
func (h *Handler) Handle(ctx context.Context, req admission.Request) (resp admission.Response) {
	// A panic would answer 500, which Kubernetes reads as a denial: failurePolicy Ignore covers only a
	// webhook that does not answer. The check is optional, so a panic allows the write.
	defer func() {
		if recover() != nil {
			h.log.Error(nil, "Recovered from a panic in the validate-only check", "kind", req.Kind.Kind)
			resp = admission.Allowed("").WithWarnings(fmt.Sprintf(
				"the operator could not check this %s; the operator reports any error in the status of the resource", req.Kind.Kind))
		}
	}()
	if req.Operation != admissionv1.Create && req.Operation != admissionv1.Update {
		return admission.Allowed("")
	}
	gvk := schema.GroupVersionKind{Group: req.Kind.Group, Version: req.Kind.Version, Kind: req.Kind.Kind}
	kind, ok := h.kinds[gvk]
	if !ok {
		return admission.Allowed("")
	}
	log := h.log.WithValues("kind", gvk.Kind, "namespace", req.Namespace, "name", req.Name)
	obj := kind.Object()
	if err := h.decoder.DecodeRaw(req.Object, obj); err != nil {
		log.V(1).Info("Skipped the validate-only check: the object cannot be decoded")
		return admission.Allowed("")
	}
	if !obj.GetDeletionTimestamp().IsZero() {
		return admission.Allowed("")
	}
	if !h.selector.Matches(obj.GetLabels(), obj.GetNamespace()) {
		return admission.Allowed("")
	}
	if req.Operation == admissionv1.Update && sameSpec(req.OldObject.Raw, req.Object.Raw) {
		return admission.Allowed("")
	}
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()
	return h.decide(log, gvk.Kind, kind.Check(ctx, log, obj))
}

// decide turns the result of a check into the admission answer. The answer holds only fixed text,
// the HTTP status, and the bounded message field of an API error: never the body or a raw error.
func (h *Handler) decide(log logr.Logger, kind string, err error) admission.Response {
	if err == nil {
		return admission.Allowed("")
	}
	var answer *AnswerError
	if !errors.As(err, &answer) {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			// The time ran out before the write was sent, such as in a lookup of a reference.
			return h.allowUnchecked(log, kind, 0)
		}
		if ref := utils.AsReferenceNotReady(err); ref != nil {
			// The referenced resource is created in the same apply, or later. Kubernetes admits this
			// resource only once, so it is never checked: the warning says so.
			return h.allowReferenceNotReady(log, kind, ref)
		}
		// A missing Secret, a failed hook: the reconcile reports it.
		log.V(1).Info("Skipped the validate-only check: the write cannot be built")
		return admission.Allowed("")
	}
	code := cxsdk.Code(answer)
	switch code {
	case http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity:
		message := fmt.Sprintf("the Coralogix API rejected this %s (HTTP %d)", kind, code)
		if detail := coralogixreconciler.APIErrorMessage(answer); h.details && detail != "" {
			message += ": " + detail
		}
		log.Info("Denied a write that the API rejected", "status", code)
		return admission.Denied(message)
	}
	return h.allowUnchecked(log, kind, code)
}

// allowUnchecked allows a write that the API did not check, with a warning. code is the HTTP status
// of the answer, or 0 when there was no answer.
func (h *Handler) allowUnchecked(log logr.Logger, kind string, code int) admission.Response {
	status := "no answer"
	if code != 0 {
		status = fmt.Sprintf("HTTP %d", code)
	}
	log.Info("Allowed a write that the API could not check", "status", code)
	return admission.Allowed("").WithWarnings(fmt.Sprintf(
		"the Coralogix API could not check this %s (%s); the operator reports any error in the status of the resource", kind, status))
}

// allowReferenceNotReady allows a write whose reference has no remote id yet, with a warning that
// names the reference. The names are of the user's own resources: the warning holds no API answer.
func (h *Handler) allowReferenceNotReady(log logr.Logger, kind string, ref *utils.ReferenceNotReadyError) admission.Response {
	state := "has no id yet"
	if ref.Missing {
		state = "does not exist yet"
	}
	log.Info("Allowed a write that the API could not check: a reference is not ready", "reference", ref.Kind)
	return admission.Allowed("").WithWarnings(fmt.Sprintf(
		"the Coralogix API did not check this %s: %s %q %s; the operator reports any error in the status of the resource", kind, ref.Kind, ref.Name, state))
}

// sameSpec reports whether two objects have the same spec. An object that cannot be read counts as
// changed, so the check runs.
func sameSpec(oldRaw, newRaw []byte) bool {
	var oldObj, newObj struct {
		Spec any `json:"spec"`
	}
	if json.Unmarshal(oldRaw, &oldObj) != nil || json.Unmarshal(newRaw, &newObj) != nil {
		return false
	}
	return reflect.DeepEqual(oldObj.Spec, newObj.Spec)
}
