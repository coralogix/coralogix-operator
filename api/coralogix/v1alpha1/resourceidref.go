// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v1alpha1

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/coralogix/coralogix-operator/v2/internal/config"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

// ResourceIDRef refers to another Coralogix resource: by its id, or by the custom resource that
// manages it. Generated kinds use it for a field that a ref line of the operator generator names.
// +kubebuilder:validation:XValidation:rule="has(self.backendRef) != has(self.resourceRef)",message="Exactly one of backendRef or resourceRef must be set"
// +kubebuilder:validation:XValidation:rule="!has(self.backendRef) || size(self.backendRef.id) > 0",message="backendRef.id must not be empty"
// +kubebuilder:validation:XValidation:rule="!has(self.resourceRef) || size(self.resourceRef.name) > 0",message="resourceRef.name must not be empty"
// +kubebuilder:validation:XValidation:rule="!has(self.resourceRef) || !has(self.resourceRef.__namespace__) || size(self.resourceRef.__namespace__) > 0",message="resourceRef.namespace must not be empty when it is set"
type ResourceIDRef struct {
	// BackendRef is the id of the resource in Coralogix.
	// +optional
	BackendRef *NCBackendRef `json:"backendRef,omitempty"`

	// ResourceRef is the custom resource that manages the resource.
	// +optional
	ResourceRef *ResourceRef `json:"resourceRef,omitempty"`
}

// ResolveResourceID returns the Coralogix id that ref names. A backendRef id is sent as is.
// A resourceRef names a custom resource of kind. Its namespace defaults to namespace, the
// namespace of the referring resource. It must match the selector of the operator, and its status
// id is sent. Until it has an id, the error makes the reconcile retry.
func ResolveResourceID(ctx context.Context, namespace string, ref ResourceIDRef, kind string) (string, error) {
	return ResolveResourceIDVersion(ctx, namespace, ref, kind, GroupVersion.Version)
}

// ResolveResourceIDVersion resolves a reference to a custom resource in the given API version.
func ResolveResourceIDVersion(ctx context.Context, namespace string, ref ResourceIDRef, kind, version string) (string, error) {
	if ref.BackendRef != nil {
		return ref.BackendRef.ID, nil
	}
	if ref.ResourceRef == nil {
		return "", fmt.Errorf("the reference to a %s sets neither backendRef nor resourceRef", kind)
	}
	return ResolveStatusField(ctx, namespace, ref.ResourceRef, kind, version, "id")
}

// ResolveStatusField returns the string that status.<field> of the custom resource that ref names
// holds. A namespace of the ref replaces namespace. The resource must match the selector of the
// operator. Until the field is populated, the error makes the reconcile retry.
func ResolveStatusField(ctx context.Context, namespace string, ref *ResourceRef, kind, version, field string) (string, error) {
	if ref.Namespace != nil {
		namespace = *ref.Namespace
	}
	obj := &unstructured.Unstructured{}
	obj.SetGroupVersionKind(schema.GroupVersionKind{Group: GroupVersion.Group, Version: version, Kind: kind})
	if err := config.GetClient().Get(ctx, client.ObjectKey{Name: ref.Name, Namespace: namespace}, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return "", utils.NewReferenceNotReady(kind, ref.Name, true, err)
		}
		return "", err
	}
	if !config.GetConfig().Selector.Matches(obj.GetLabels(), obj.GetNamespace()) {
		return "", fmt.Errorf("%s %s does not match selector", kind, obj.GetName())
	}
	value, _, err := unstructured.NestedString(obj.Object, "status", field)
	if err != nil || value == "" {
		if field == "id" {
			return "", utils.NewReferenceNotReady(kind, obj.GetName(), false, fmt.Errorf("ID is not populated for %s %s", kind, obj.GetName()))
		}
		return "", utils.NewReferenceNotReady(kind, obj.GetName(), false, fmt.Errorf("status.%s is not populated for %s %s", field, kind, obj.GetName()))
	}
	return value, nil
}
