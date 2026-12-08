// Copyright 2024 Coralogix Ltd.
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

package e2e

import (
	"context"
	"fmt"
	"strconv"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/grpc/codes"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	cxsdk "github.com/coralogix/coralogix-management-sdk/go"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

var _ = Describe("CustomRole", Ordered, func() {
	var (
		crClient       client.Client
		rolesClient    *cxsdk.RolesClient
		customRoleID   uint32
		customRole     *coralogixv1alpha1.CustomRole
		customRoleName = uniqueName("custom-role-sample")
	)

	BeforeEach(func() {
		crClient = ClientsInstance.GetControllerRuntimeClient()
		rolesClient = ClientsInstance.GetCoralogixClientSet().Roles()
		customRole = getSampleCustomRole(customRoleName, testNamespace)
	})

	It("Should be created successfully", func(ctx context.Context) {
		By("Creating CustomRole")
		Expect(crClient.Create(ctx, customRole)).To(Succeed())

		By("Fetching the CustomRole ID")
		fetchedCustomRole := &coralogixv1alpha1.CustomRole{}
		Eventually(func(g Gomega) error {
			g.Expect(crClient.Get(ctx, types.NamespacedName{Name: customRoleName, Namespace: testNamespace}, fetchedCustomRole)).To(Succeed())
			g.Expect(meta.IsStatusConditionTrue(fetchedCustomRole.Status.Conditions, utils.ConditionTypeRemoteSynced)).To(BeTrue())
			g.Expect(fetchedCustomRole.Status.PrintableStatus).To(Equal("RemoteSynced"))
			if fetchedCustomRole.Status.ID != nil {
				id, err := strconv.Atoi(*fetchedCustomRole.Status.ID)
				Expect(err).ToNot(HaveOccurred())
				customRoleID = uint32(id)
				return nil
			}
			return fmt.Errorf("CustomRole ID is not set")
		}, time.Minute, time.Second).Should(Succeed())

		By("Verifying CustomRole exists in Coralogix backend")
		Eventually(func() error {
			_, err := rolesClient.Get(ctx, &cxsdk.GetCustomRoleRequest{RoleId: customRoleID})
			return err
		}, time.Minute, time.Second).Should(Succeed())
	})

	It("Should be updated successfully", func(ctx context.Context) {
		By("Patching the CustomRole")
		newCustomRoleName := uniqueName("custom-role-updated")
		modifiedCustomRole := customRole.DeepCopy()
		modifiedCustomRole.Spec.Name = newCustomRoleName
		Expect(crClient.Patch(ctx, modifiedCustomRole, client.MergeFrom(customRole))).To(Succeed())

		By("Verifying CustomRole is updated in Coralogix backend")
		Eventually(func() string {
			getCustomRoleRes, err := rolesClient.Get(ctx, &cxsdk.GetCustomRoleRequest{RoleId: customRoleID})
			Expect(err).ToNot(HaveOccurred())
			return getCustomRoleRes.Role.Name
		}, time.Minute, time.Second).Should(Equal(newCustomRoleName))
	})

	It("Should clear permissions and restore them", func(ctx context.Context) {
		beforeRoleRes, err := rolesClient.Get(ctx, &cxsdk.GetCustomRoleRequest{RoleId: customRoleID})
		Expect(err).ToNot(HaveOccurred())
		Expect(beforeRoleRes.Role).ToNot(BeNil())
		Expect(beforeRoleRes.Role.Permissions).ToNot(BeEmpty())
		parentRoleID := beforeRoleRes.Role.ParentRoleId
		parentRoleName := beforeRoleRes.Role.ParentRoleName

		By("Patching permissions to an empty list")
		current := &coralogixv1alpha1.CustomRole{}
		Expect(crClient.Get(ctx, types.NamespacedName{Name: customRoleName, Namespace: testNamespace}, current)).To(Succeed())
		modifiedCustomRole := current.DeepCopy()
		// Use []string{} instead of nil: Spec.Permissions has no omitempty, so nil marshals to JSON null
		// and MergeFrom turns it into a key-deleting merge patch that admission rejects.
		modifiedCustomRole.Spec.Permissions = []string{}
		Expect(crClient.Patch(ctx, modifiedCustomRole, client.MergeFrom(current))).To(Succeed())

		By("Verifying the same remote CustomRole has zero directly-owned permissions and the same parent role")
		Eventually(func(g Gomega) {
			fetched := &coralogixv1alpha1.CustomRole{}
			g.Expect(crClient.Get(ctx, types.NamespacedName{Name: customRoleName, Namespace: testNamespace}, fetched)).To(Succeed())
			g.Expect(meta.IsStatusConditionTrue(fetched.Status.Conditions, utils.ConditionTypeRemoteSynced)).To(BeTrue())
			g.Expect(fetched.Status.ID).ToNot(BeNil())
			g.Expect(*fetched.Status.ID).To(Equal(strconv.FormatUint(uint64(customRoleID), 10)))

			getCustomRoleRes, err := rolesClient.Get(ctx, &cxsdk.GetCustomRoleRequest{RoleId: customRoleID})
			g.Expect(err).ToNot(HaveOccurred())
			g.Expect(getCustomRoleRes.Role).ToNot(BeNil())
			g.Expect(getCustomRoleRes.Role.RoleId).To(Equal(customRoleID))
			g.Expect(getCustomRoleRes.Role.Permissions).To(BeEmpty())
			g.Expect(getCustomRoleRes.Role.ParentRoleId).To(Equal(parentRoleID))
			g.Expect(getCustomRoleRes.Role.ParentRoleName).To(Equal(parentRoleName))
		}, time.Minute, time.Second).Should(Succeed())

		By("Restoring a nonempty permissions list")
		current = &coralogixv1alpha1.CustomRole{}
		Expect(crClient.Get(ctx, types.NamespacedName{Name: customRoleName, Namespace: testNamespace}, current)).To(Succeed())
		restoredCustomRole := current.DeepCopy()
		restoredCustomRole.Spec.Permissions = []string{"team-actions:UpdateConfig"}
		Expect(crClient.Patch(ctx, restoredCustomRole, client.MergeFrom(current))).To(Succeed())

		By("Verifying permissions are restored on the same remote CustomRole")
		Eventually(func(g Gomega) {
			getCustomRoleRes, err := rolesClient.Get(ctx, &cxsdk.GetCustomRoleRequest{RoleId: customRoleID})
			g.Expect(err).ToNot(HaveOccurred())
			g.Expect(getCustomRoleRes.Role).ToNot(BeNil())
			g.Expect(getCustomRoleRes.Role.RoleId).To(Equal(customRoleID))
			g.Expect(getCustomRoleRes.Role.Permissions).To(ConsistOf("team-actions:UpdateConfig"))
			g.Expect(getCustomRoleRes.Role.ParentRoleId).To(Equal(parentRoleID))
			g.Expect(getCustomRoleRes.Role.ParentRoleName).To(Equal(parentRoleName))
		}, time.Minute, time.Second).Should(Succeed())
	})

	It("Should be deleted successfully", func(ctx context.Context) {
		By("Deleting the CustomRole")
		Expect(crClient.Delete(ctx, customRole)).To(Succeed())

		By("Verifying CustomRole is deleted from Coralogix backend")
		Eventually(func() codes.Code {
			_, err := rolesClient.Get(ctx, &cxsdk.GetCustomRoleRequest{RoleId: customRoleID})
			return cxsdk.Code(err)
		}).Should(Equal(codes.NotFound))
	})
})

var _ = Describe("CustomRole with empty permissions", Ordered, func() {
	var (
		crClient      client.Client
		rolesClient   *cxsdk.RolesClient
		emptyRoleID   uint32
		emptyRoleName string
	)

	BeforeAll(func() {
		crClient = ClientsInstance.GetControllerRuntimeClient()
		rolesClient = ClientsInstance.GetCoralogixClientSet().Roles()
		emptyRoleName = uniqueName("custom-role-empty")
		DeferCleanup(func(ctx context.Context) {
			_ = crClient.Delete(ctx, &coralogixv1alpha1.CustomRole{
				ObjectMeta: metav1.ObjectMeta{Name: emptyRoleName, Namespace: testNamespace},
			})
		})
	})

	It("Should be created from scratch with empty permissions", func(ctx context.Context) {
		By("Creating CustomRole with an empty permissions list")
		emptyRole := &coralogixv1alpha1.CustomRole{
			ObjectMeta: metav1.ObjectMeta{
				Name:      emptyRoleName,
				Namespace: testNamespace,
			},
			Spec: coralogixv1alpha1.CustomRoleSpec{
				Name:           emptyRoleName,
				Description:    "This is a sample custom role with no extra permissions",
				ParentRoleName: "Standard User",
				Permissions:    []string{},
			},
		}
		Expect(crClient.Create(ctx, emptyRole)).To(Succeed())

		By("Fetching the CustomRole ID")
		Eventually(func(g Gomega) {
			fetched := &coralogixv1alpha1.CustomRole{}
			g.Expect(crClient.Get(ctx, types.NamespacedName{Name: emptyRoleName, Namespace: testNamespace}, fetched)).To(Succeed())
			g.Expect(meta.IsStatusConditionTrue(fetched.Status.Conditions, utils.ConditionTypeRemoteSynced)).To(BeTrue())
			g.Expect(fetched.Status.PrintableStatus).To(Equal("RemoteSynced"))
			g.Expect(fetched.Status.ID).ToNot(BeNil())
			id, err := strconv.ParseUint(*fetched.Status.ID, 10, 32)
			g.Expect(err).ToNot(HaveOccurred())
			emptyRoleID = uint32(id)
		}, time.Minute, time.Second).Should(Succeed())

		By("Verifying CustomRole exists in Coralogix backend with zero directly-owned permissions")
		Eventually(func(g Gomega) {
			getCustomRoleRes, err := rolesClient.Get(ctx, &cxsdk.GetCustomRoleRequest{RoleId: emptyRoleID})
			g.Expect(err).ToNot(HaveOccurred())
			g.Expect(getCustomRoleRes.Role).ToNot(BeNil())
			g.Expect(getCustomRoleRes.Role.RoleId).To(Equal(emptyRoleID))
			g.Expect(getCustomRoleRes.Role.Name).To(Equal(emptyRoleName))
			g.Expect(getCustomRoleRes.Role.Permissions).To(BeEmpty())
			g.Expect(getCustomRoleRes.Role.ParentRoleName).To(Equal("Standard User"))
		}, time.Minute, time.Second).Should(Succeed())
	})

	It("Should be deleted successfully", func(ctx context.Context) {
		By("Deleting the CustomRole")
		Expect(crClient.Delete(ctx, &coralogixv1alpha1.CustomRole{
			ObjectMeta: metav1.ObjectMeta{Name: emptyRoleName, Namespace: testNamespace},
		})).To(Succeed())

		By("Verifying CustomRole is deleted from Coralogix backend")
		Eventually(func() codes.Code {
			_, err := rolesClient.Get(ctx, &cxsdk.GetCustomRoleRequest{RoleId: emptyRoleID})
			return cxsdk.Code(err)
		}, time.Minute, time.Second).Should(Equal(codes.NotFound))
	})
})

func getSampleCustomRole(name, namespace string) *coralogixv1alpha1.CustomRole {
	return &coralogixv1alpha1.CustomRole{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
		Spec: coralogixv1alpha1.CustomRoleSpec{
			Name:           name,
			Description:    "This is a sample custom role",
			ParentRoleName: "Standard User",
			Permissions: []string{
				"team-actions:UpdateConfig",
				"TEAM-CUSTOM-API-KEYS:READCONFIG",
			},
		},
	}
}
