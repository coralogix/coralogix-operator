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
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
)

// The live tests skip the IBM COS and GCS targets (e2e.yaml skipChoices): CI has no such bucket.
// The generated coverage specs follow the live sweep, so these specs check the two arms offline:
// each passes the admission of the CRD, and its Create request holds the target.
var _ = Describe("ArchiveMetricsTarget targets that the live tests skip", func() {
	for _, tc := range []struct {
		name   string
		spec   coralogixv1alpha1.ArchiveMetricsTargetSpec
		expect string
	}{
		{
			name: "IBM COS",
			spec: coralogixv1alpha1.ArchiveMetricsTargetSpec{IbmTarget: &coralogixv1alpha1.ArchiveMetricsTargetIbmConfigV2{
				Crn: ptr.To("crn:v1:bluemix:public:cloud-object-storage:global:a/0:0:bucket:example"), Endpoint: ptr.To("https://s3.example.cloud-object-storage.appdomain.cloud"),
				ServiceCrn: ptr.To("crn:v1:bluemix:public:cloud-object-storage:global:a/0:0::"),
			}},
			expect: `"ibm":`,
		},
		{
			name:   "GCS",
			spec:   coralogixv1alpha1.ArchiveMetricsTargetSpec{GcsTarget: &coralogixv1alpha1.ArchiveMetricsTargetGcsConfig{BucketName: ptr.To("example-bucket")}},
			expect: `"gcs":`,
		},
	} {
		It(tc.name, func(ctx context.Context) {
			cr := &coralogixv1alpha1.ArchiveMetricsTarget{ObjectMeta: metav1.ObjectMeta{Name: "targets-archivemetricstarget", Namespace: "default"}, Spec: tc.spec}
			Expect(k8sClient.Create(ctx, cr.DeepCopy(), client.DryRunAll)).To(Succeed())
			body, err := cr.CreateRequest(ctx)
			Expect(err).NotTo(HaveOccurred())
			sent, err := json.Marshal(body)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(sent)).To(ContainSubstring(tc.expect))
		})
	}

	It("rejects two targets", func(ctx context.Context) {
		cr := &coralogixv1alpha1.ArchiveMetricsTarget{
			ObjectMeta: metav1.ObjectMeta{Name: "targets-archivemetricstarget", Namespace: "default"},
			Spec: coralogixv1alpha1.ArchiveMetricsTargetSpec{
				GcsTarget: &coralogixv1alpha1.ArchiveMetricsTargetGcsConfig{BucketName: ptr.To("example-bucket")},
				S3Target:  &coralogixv1alpha1.ArchiveMetricsTargetS3Config{BucketName: ptr.To("example-bucket"), Region: ptr.To("eu-west-1")},
			},
		}
		err := k8sClient.Create(ctx, cr, client.DryRunAll)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("At most one of ibmTarget, s3Target, gcsTarget can be set"))
	})
})
