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

package e2e

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oapicxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	teamgroupsmanagementservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/team_groups_management_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
)

// anyTeamUserID returns the id of a user that the team already has. The spec only needs one member
// to add out of band, so it creates no fixture user.
func anyTeamUserID(ctx context.Context) string {
	resp, httpResp, err := newOpenAPIClientSet().Users().
		UsersMgmtServiceSearchUsers(ctx).
		PageSize(1).
		Execute()
	Expect(oapicxsdk.NewAPIError(httpResp, err)).ToNot(HaveOccurred())
	Expect(resp).ToNot(BeNil())
	Expect(resp.GetUsers()).ToNot(BeEmpty())
	return resp.GetUsers()[0].GetUserId()
}

// A Group with membersPolicy unmanaged leaves the remote members alone: a member that another tool
// adds stays through every reconcile, where a managed Group would replace it with spec.members.
var _ = Describe("Group with unmanaged members", Ordered, func() {
	var (
		crClient client.Client
		groupKey types.NamespacedName
		groupID  int64
	)

	BeforeAll(func(ctx context.Context) {
		crClient = ClientsInstance.GetControllerRuntimeClient()
		name := uniqueName("group-unmanaged")
		groupKey = types.NamespacedName{Name: name, Namespace: testNamespace}
	})

	It("Should create the Group with no members", func(ctx context.Context) {
		group := &coralogixv1alpha1.Group{
			ObjectMeta: metav1.ObjectMeta{Name: groupKey.Name, Namespace: groupKey.Namespace},
			Spec: coralogixv1alpha1.GroupSpec{
				Name:          groupKey.Name,
				MembersPolicy: ptr.To(coralogixv1alpha1.GroupMembersUnmanaged),
			},
		}
		Expect(crClient.Create(ctx, group)).To(Succeed())
		fetched := waitForGroupRemoteSynced(ctx, crClient, groupKey)
		groupID = parseGroupID(*fetched.Status.ID)
	})

	It("Should keep a member that another tool adds, through an update", func(ctx context.Context) {
		userID := anyTeamUserID(ctx)
		_, httpResp, err := newOpenAPIClientSet().Groups().
			GroupsMgmtServiceUpdateTeamGroup(ctx, groupID).
			UpdateTeamGroupRequest(teamgroupsmanagementservice.UpdateTeamGroupRequest{
				Name: ptr.To(groupKey.Name),
				UserUpdates: &teamgroupsmanagementservice.UserUpdates{
					Operation: &teamgroupsmanagementservice.UserUpdatesOperation{
						OperationType: "add",
						Add:           &teamgroupsmanagementservice.UserIdList{UserIds: []string{userID}},
					},
				},
			}).
			Execute()
		Expect(oapicxsdk.NewAPIError(httpResp, err)).ToNot(HaveOccurred())

		fetched := &coralogixv1alpha1.Group{}
		Expect(crClient.Get(ctx, groupKey, fetched)).To(Succeed())
		fetched.Spec.Description = ptr.To("updated while members are unmanaged")
		Expect(crClient.Update(ctx, fetched)).To(Succeed())

		Eventually(func(g Gomega) {
			resp, httpResp, err := newOpenAPIClientSet().Groups().GroupsMgmtServiceGetTeamGroup(ctx, groupID).Execute()
			g.Expect(oapicxsdk.NewAPIError(httpResp, err)).ToNot(HaveOccurred())
			g.Expect(resp.Group).ToNot(BeNil())
			g.Expect(resp.Group.GetDescription()).To(Equal("updated while members are unmanaged"))
		}, time.Minute, time.Second).Should(Succeed())

		Consistently(func(g Gomega) {
			g.Expect(remoteGroupUserIDs(ctx, g, groupID)).To(ConsistOf(userID))
		}, 10*time.Second, time.Second).Should(Succeed())
	})

	It("Should be deleted successfully", func(ctx context.Context) {
		group := &coralogixv1alpha1.Group{ObjectMeta: metav1.ObjectMeta{Name: groupKey.Name, Namespace: groupKey.Namespace}}
		Expect(crClient.Delete(ctx, group)).To(Succeed())
		expectRemoteGroupGone(ctx, groupID)
	})
})
