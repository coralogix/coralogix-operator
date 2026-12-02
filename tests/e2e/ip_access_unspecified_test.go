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
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	ipaccessservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/ip_access_service"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
)

// The generated coverage test never sends the accepted zero value, `unspecified`: the generator
// sends a business value of a field first. IPAccess keeps `unspecified` for the settings that users
// already have, so this test sends it to the real API and reads it back. It runs alone, like the
// generated tests, because the team has one set of IP access settings.
var _ = Describe("IPAccess with an unspecified support access", Ordered, Serial, func() {
	var (
		crClient  client.Client
		apiClient *ipaccessservice.IPAccessServiceAPIService
		name      string
		id        string
		cr        *coralogixv1alpha1.IPAccess
	)

	BeforeAll(func(ctx context.Context) {
		crClient = ClientsInstance.GetControllerRuntimeClient()
		apiClient = newOpenAPIClientSet().IPAccess()
		name = uniqueName("e2e-ipaccess-unspec")
		// The API keeps the settings of the team, so settings that an earlier run left would make a create fail.
		clearIPAccessGenerated(ctx, apiClient)
		DeferCleanup(func(ctx context.Context) {
			_ = crClient.Delete(ctx, &coralogixv1alpha1.IPAccess{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: testNamespace}})
			if id != "" {
				removeIPAccessGenerated(ctx, apiClient, id)
			}
		})
	})

	It("creates the IPAccess, and the API accepts the unspecified value", func(ctx context.Context) {
		// The entry is disabled and uses a documentation range of RFC 5737: an enabled entry could lock
		// the CI account out.
		cr = newIPAccessGenerated(name, `{
  "enableCoralogixCustomerSupportAccess": "unspecified",
  "ipAccess": [
    {
      "enabled": false,
      "ipRange": "198.51.100.0/24",
      "name": "Office"
    }
  ]
}`)
		Expect(crClient.Create(ctx, cr)).To(Succeed())
		id = waitForIPAccessGenerated(ctx, crClient, name)

		By("Reading the support access from the API")
		Eventually(func(g Gomega) {
			got, httpResp, err := iPAccessGetKept{ctx: ctx, apiClient: apiClient, id: id}.Execute()
			g.Expect(cxsdk.NewAPIError(httpResp, err)).To(Succeed())
			g.Expect(got.Settings).NotTo(BeNil())
			g.Expect(got.Settings.EnableCoralogixCustomerSupportAccess).NotTo(BeNil())
			g.Expect(*got.Settings.EnableCoralogixCustomerSupportAccess).To(Equal(
				ipaccessservice.CORALOGIXCUSTOMERSUPPORTACCESS_CORALOGIX_CUSTOMER_SUPPORT_ACCESS_UNSPECIFIED))
		}, accountWideBackendTimeout, time.Second).Should(Succeed())
	})

	It("deletes the IPAccess", func(ctx context.Context) {
		Expect(crClient.Delete(ctx, cr)).To(Succeed())

		By("Waiting until the API no longer finds the settings")
		Eventually(func() bool {
			_, httpResp, err := iPAccessGetKept{ctx: ctx, apiClient: apiClient, id: id}.Execute()
			return cxsdk.IsNotFound(cxsdk.NewAPIError(httpResp, err))
		}, time.Minute, time.Second).Should(BeTrue())
	})
})
