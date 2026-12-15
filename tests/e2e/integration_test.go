package e2e

import (
	"context"
	"fmt"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/wrapperspb"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	cxsdk "github.com/coralogix/coralogix-management-sdk/go"
	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

// integrationExternalID returns the ExternalId of aws-metrics-collector 1.1.0. The API requires the
// form <secret>@<companyId>, where the company is the CI account. The secret is a fake value.
func integrationExternalID() string {
	return fmt.Sprintf("cxo-e2e-fake-external-id@%d", teamIDFromEnv())
}

var _ = Describe("Integration", Ordered, func() {
	var (
		crClient           client.Client
		integrationsClient *cxsdk.IntegrationsClient
		integrationID      string
		integration        *coralogixv1alpha1.Integration
		integrationName    = "aws-metrics-collector-integration"
	)

	BeforeEach(func() {
		crClient = ClientsInstance.GetControllerRuntimeClient()
		integrationsClient = ClientsInstance.GetCoralogixClientSet().Integrations()
		integration = &coralogixv1alpha1.Integration{
			ObjectMeta: metav1.ObjectMeta{
				Name:      integrationName,
				Namespace: testNamespace,
			},
			Spec: coralogixv1alpha1.IntegrationSpec{
				IntegrationKey: "aws-metrics-collector",
				Version:        "1.1.0",
				Parameters: coralogixv1alpha1.IntegrationParameters{RawExtension: runtime.RawExtension{
					Raw: []byte(fmt.Sprintf(`{
						"ApplicationName": "cxo",
						"SubsystemName": "aws-metrics-collector",
						"MetricNamespaces": [
							"AWS/S3"
						],
						"AwsRoleArn": "arn:aws:iam::123456789012:role/example-role",
						"IntegrationName": "cxo-integration-setup",
						"AwsRegions": ["eu-north-1"],
						"Statistics": ["Average"],
						"ExternalId": "%s",
						"DiscoverNamespaces": false,
						"IncludeLinkedAccounts": false,
						"WithAggregations": false,
						"EnrichWithTags": true
					}`, integrationExternalID())),
				}},
			},
		}
	})

	It("Should be created successfully", func(ctx context.Context) {
		By("Creating the Integration")
		Expect(crClient.Create(ctx, integration)).To(Succeed())

		By("Fetching the Integration ID")
		fetchedIntegration := &coralogixv1alpha1.Integration{}
		Eventually(func(g Gomega) error {
			g.Expect(crClient.Get(ctx, types.NamespacedName{Name: integrationName, Namespace: testNamespace}, fetchedIntegration)).To(Succeed())
			g.Expect(meta.IsStatusConditionTrue(fetchedIntegration.Status.Conditions, utils.ConditionTypeRemoteSynced)).To(BeTrue())
			g.Expect(fetchedIntegration.Status.PrintableStatus).To(Equal("RemoteSynced"))
			if fetchedIntegration.Status.ID != nil {
				integrationID = *fetchedIntegration.Status.ID
				return nil
			}
			return fmt.Errorf("integration ID is not set")
		}, time.Minute, time.Second).Should(Succeed())

		By("Verifying Integration exists in Coralogix backend")
		Eventually(func() error {
			_, err := integrationsClient.Get(ctx, &cxsdk.GetDeployedIntegrationRequest{
				IntegrationId: wrapperspb.String(integrationID),
			})
			return err
		}, time.Minute, time.Second).Should(Succeed())
	})

	It("Should be updated successfully", func(ctx context.Context) {
		By("Patching the Integration")
		modifiedIntegration := integration.DeepCopy()
		modifiedIntegration.Spec.Parameters = coralogixv1alpha1.IntegrationParameters{RawExtension: runtime.RawExtension{
			Raw: []byte(fmt.Sprintf(`{
						"ApplicationName": "cxo-updated",
						"SubsystemName": "aws-metrics-collector",
						"MetricNamespaces": [
							"AWS/S3"
						],
						"AwsRoleArn": "arn:aws:iam::123456789012:role/example-role",
						"IntegrationName": "cxo-integration-setup",
						"AwsRegions": ["eu-north-1"],
						"Statistics": ["Average"],
						"ExternalId": "%s",
						"DiscoverNamespaces": false,
						"IncludeLinkedAccounts": false,
						"WithAggregations": false,
						"EnrichWithTags": true
					}`, integrationExternalID())),
		}}
		Expect(crClient.Patch(ctx, modifiedIntegration, client.MergeFrom(integration))).To(Succeed())

		By("Verifying Integration is updated in Coralogix backend")
		Eventually(func() string {
			getIntegrationRes, err := integrationsClient.Get(ctx, &cxsdk.GetDeployedIntegrationRequest{
				IntegrationId: wrapperspb.String(integrationID),
			})
			Expect(err).ToNot(HaveOccurred())
			parameters := getIntegrationRes.Integration.GetParameters()
			for _, parameter := range parameters {
				if parameter.Key == "ApplicationName" {
					return parameter.Value.(*cxsdk.IntegrationParameterStringValue).StringValue.Value
				}
			}
			return ""
		}, time.Minute, time.Second).Should(Equal("cxo-updated"))
	})

	It("Should be deleted successfully", func(ctx context.Context) {
		By("Deleting the Integration")
		Expect(crClient.Delete(ctx, integration)).To(Succeed())

		By("Verifying Integration is deleted from Coralogix backend")
		Eventually(func() codes.Code {
			_, err := integrationsClient.Get(ctx, &cxsdk.GetDeployedIntegrationRequest{
				IntegrationId: wrapperspb.String(integrationID),
			})
			return cxsdk.Code(err)
		}, time.Minute, time.Second).Should(Equal(codes.NotFound))
	})
})

var _ = Describe("Integration with ParametersFromSecret", Ordered, func() {
	var (
		crClient           client.Client
		integrationsClient *cxsdk.IntegrationsClient
		integrationID      string
		integration        *coralogixv1alpha1.Integration
		secret             *corev1.Secret
		integrationName    string
		secretName         string
	)

	BeforeAll(func() {
		crClient = ClientsInstance.GetControllerRuntimeClient()
		integrationsClient = ClientsInstance.GetCoralogixClientSet().Integrations()
	})

	It("Should create integration with secret-sourced parameter", func(ctx context.Context) {
		By("Creating a Secret with the AwsRoleArn")
		secretName = uniqueName("aws-metrics-collector-secret")
		secret = createTestSecret(secretName, testNamespace, "role-arn", "arn:aws:iam::123456789012:role/example-role")
		Expect(crClient.Create(ctx, secret)).To(Succeed())

		By("Creating Integration with parametersFromSecret")
		integrationName = uniqueName("aws-metrics-collector-with-secret")
		integration = &coralogixv1alpha1.Integration{
			ObjectMeta: metav1.ObjectMeta{
				Name:      integrationName,
				Namespace: testNamespace,
			},
			Spec: coralogixv1alpha1.IntegrationSpec{
				IntegrationKey: "aws-metrics-collector",
				Version:        "1.1.0",
				Parameters: coralogixv1alpha1.IntegrationParameters{RawExtension: runtime.RawExtension{
					Raw: []byte(fmt.Sprintf(`{
						"ApplicationName": "cxo",
						"SubsystemName": "aws-metrics-collector",
						"MetricNamespaces": ["AWS/S3"],
						"IntegrationName": "cxo-integration-with-secret",
						"AwsRegions": ["eu-north-1"],
						"Statistics": ["Average"],
						"ExternalId": "%s",
						"DiscoverNamespaces": false,
						"IncludeLinkedAccounts": false,
						"WithAggregations": false,
						"EnrichWithTags": true
					}`, integrationExternalID())),
				}},
				ParametersFromSecret: map[string]corev1.SecretKeySelector{
					"AwsRoleArn": {
						LocalObjectReference: corev1.LocalObjectReference{Name: secretName},
						Key:                  "role-arn",
					},
				},
			},
		}
		Expect(crClient.Create(ctx, integration)).To(Succeed())

		By("Fetching the Integration ID")
		fetchedIntegration := &coralogixv1alpha1.Integration{}
		Eventually(func(g Gomega) error {
			g.Expect(crClient.Get(ctx, types.NamespacedName{Name: integrationName, Namespace: testNamespace}, fetchedIntegration)).To(Succeed())
			g.Expect(meta.IsStatusConditionTrue(fetchedIntegration.Status.Conditions, utils.ConditionTypeRemoteSynced)).To(BeTrue())
			g.Expect(fetchedIntegration.Status.PrintableStatus).To(Equal("RemoteSynced"))
			if fetchedIntegration.Status.ID != nil {
				integrationID = *fetchedIntegration.Status.ID
				return nil
			}
			return fmt.Errorf("integration ID is not set")
		}, time.Minute, time.Second).Should(Succeed())

		By("Verifying Integration was created in Coralogix backend with the secret-sourced parameter")
		Eventually(func() string {
			res, err := integrationsClient.Get(ctx, &cxsdk.GetDeployedIntegrationRequest{
				IntegrationId: wrapperspb.String(integrationID),
			})
			Expect(err).ToNot(HaveOccurred())
			for _, p := range res.Integration.GetParameters() {
				if p.Key == "AwsRoleArn" {
					return p.Value.(*cxsdk.IntegrationParameterStringValue).StringValue.Value
				}
			}
			return ""
		}, time.Minute, time.Second).Should(Equal("arn:aws:iam::123456789012:role/example-role"))
	})

	It("Should be deleted successfully", func(ctx context.Context) {
		By("Deleting the Integration")
		Expect(crClient.Delete(ctx, integration)).To(Succeed())

		By("Verifying Integration is deleted from Coralogix backend")
		Eventually(func() codes.Code {
			_, err := integrationsClient.Get(ctx, &cxsdk.GetDeployedIntegrationRequest{
				IntegrationId: wrapperspb.String(integrationID),
			})
			return cxsdk.Code(err)
		}, time.Minute, time.Second).Should(Equal(codes.NotFound))

		By("Deleting the Secret")
		Expect(crClient.Delete(ctx, secret)).To(Succeed())
	})
})
