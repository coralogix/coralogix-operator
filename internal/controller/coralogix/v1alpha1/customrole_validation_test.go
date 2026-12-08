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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
)

var _ = Describe("CustomRole permissions validation", func() {
	newCustomRole := func(name string, permissions []string) *coralogixv1alpha1.CustomRole {
		return &coralogixv1alpha1.CustomRole{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
			Spec: coralogixv1alpha1.CustomRoleSpec{
				Name:           name,
				Description:    "example custom role",
				ParentRoleName: "Standard User",
				Permissions:    permissions,
			},
		}
	}

	newUnstructuredCustomRole := func(name string, spec map[string]any) *unstructured.Unstructured {
		return &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": "coralogix.com/v1alpha1",
			"kind":       "CustomRole",
			"metadata":   map[string]any{"name": name, "namespace": "default"},
			"spec":       spec,
		}}
	}

	It("accepts an empty permissions list", func(ctx context.Context) {
		cr := newCustomRole("customrole-empty-permissions", []string{})
		Expect(k8sClient.Create(ctx, cr, client.DryRunAll)).To(Succeed())

		unstructuredEmpty := newUnstructuredCustomRole("customrole-empty-permissions-unstructured", map[string]any{
			"name":           "customrole-empty-permissions-unstructured",
			"description":    "example custom role",
			"parentRoleName": "Standard User",
			"permissions":    []any{},
		})
		Expect(k8sClient.Create(ctx, unstructuredEmpty)).To(Succeed())

		// A stored empty list must stay a non-nil empty slice on typed round-trip so updates keep passing admission.
		typed := &coralogixv1alpha1.CustomRole{}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(unstructuredEmpty), typed)).To(Succeed())
		Expect(typed.Spec.Permissions).NotTo(BeNil())
		Expect(typed.Spec.Permissions).To(BeEmpty())
		controllerutil.AddFinalizer(typed, "custom-role.coralogix.com/finalizer")
		Expect(k8sClient.Update(ctx, typed)).To(Succeed())
		controllerutil.RemoveFinalizer(typed, "custom-role.coralogix.com/finalizer")
		Expect(k8sClient.Update(ctx, typed)).To(Succeed())

		Expect(k8sClient.Delete(ctx, typed)).To(Succeed())
		err := k8sClient.Get(ctx, client.ObjectKeyFromObject(unstructuredEmpty), &coralogixv1alpha1.CustomRole{})
		Expect(apierrors.IsNotFound(err)).To(BeTrue())
	})

	It("rejects a missing permissions key", func(ctx context.Context) {
		missing := newUnstructuredCustomRole("customrole-missing-permissions", map[string]any{
			"name":           "customrole-missing-permissions",
			"description":    "example custom role",
			"parentRoleName": "Standard User",
		})
		err := k8sClient.Create(ctx, missing, client.DryRunAll)
		Expect(err).To(HaveOccurred())
		Expect(apierrors.IsInvalid(err)).To(BeTrue())
		Expect(err.Error()).To(ContainSubstring("spec.permissions: Required value"))
	})

	It("rejects a null permissions value", func(ctx context.Context) {
		nullUnstructured := newUnstructuredCustomRole("customrole-null-permissions-unstructured", map[string]any{
			"name":           "customrole-null-permissions-unstructured",
			"description":    "example custom role",
			"parentRoleName": "Standard User",
			"permissions":    nil,
		})
		err := k8sClient.Create(ctx, nullUnstructured, client.DryRunAll)
		Expect(err).To(HaveOccurred())
		Expect(apierrors.IsInvalid(err)).To(BeTrue())
		Expect(err.Error()).To(ContainSubstring("spec.permissions"))

		// Without omitempty on Spec.Permissions, a nil Go slice marshals to JSON null.
		nullTyped := newCustomRole("customrole-null-permissions-typed", nil)
		err = k8sClient.Create(ctx, nullTyped, client.DryRunAll)
		Expect(err).To(HaveOccurred())
		Expect(apierrors.IsInvalid(err)).To(BeTrue())
		Expect(err.Error()).To(ContainSubstring("spec.permissions"))
	})
})
