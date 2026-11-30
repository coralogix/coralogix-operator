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

// The generated coverage test never sends the accepted zero value, `unspecified`: the generator sends
// an open value of a field first. The API stores an unspecified type as the open one, and this test
// sends the value to the real API to prove it.
var _ = Describe("Group with an unspecified type", Ordered, func() {
	var (
		crClient client.Client
		group    *coralogixv1alpha1.Group
		groupKey types.NamespacedName
		groupID  int64
	)

	BeforeAll(func() {
		crClient = ClientsInstance.GetControllerRuntimeClient()
		name := uniqueName("group-unspecified")
		groupKey = types.NamespacedName{Name: name, Namespace: testNamespace}
		group = &coralogixv1alpha1.Group{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: testNamespace},
			Spec: coralogixv1alpha1.GroupSpec{
				Name:      name,
				GroupType: ptr.To("unspecified"),
			},
		}
	})

	It("Should create the Group, and the API stores it as open", func(ctx context.Context) {
		Expect(crClient.Create(ctx, group)).To(Succeed())
		fetched := waitForGroupRemoteSynced(ctx, crClient, groupKey)
		groupID = parseGroupID(*fetched.Status.ID)

		Eventually(func(g Gomega) {
			resp, httpResp, err := newOpenAPIClientSet().Groups().GroupsMgmtServiceGetTeamGroup(ctx, groupID).Execute()
			g.Expect(oapicxsdk.NewAPIError(httpResp, err)).ToNot(HaveOccurred())
			g.Expect(resp.Group).ToNot(BeNil())
			g.Expect(resp.Group.GetGroupType()).To(Equal(teamgroupsmanagementservice.GROUPTYPE_GROUP_TYPE_OPEN))
		}).Should(Succeed())
	})

	It("Should be deleted successfully", func(ctx context.Context) {
		Expect(crClient.Delete(ctx, group)).To(Succeed())
		expectRemoteGroupGone(ctx, groupID)
	})
})
