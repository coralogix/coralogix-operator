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

package e2e

import (
	"context"
	"net/http"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"

	coralogixv1alpha1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1alpha1"
	coralogixv1beta1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1"
)

// These specs cover settings of objects made in the Coralogix UI that a custom resource can now
// express: an alert of an alert scheduler named by backend id, an alert routed to one chosen
// Global Router, and the lock of a dashboard.

// newBackendRefTestAlert returns a minimal Alert in the test namespace.
func newBackendRefTestAlert(name string) *coralogixv1beta1.Alert {
	return &coralogixv1beta1.Alert{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: testNamespace},
		Spec: coralogixv1beta1.AlertSpec{
			Name:     name,
			Priority: "p3",
			AlertType: coralogixv1beta1.AlertSpecAlertType{
				LogsImmediate: &coralogixv1beta1.AlertLogsImmediateType{},
			},
		},
	}
}

// waitForStatusID waits until the custom resource has a status id and returns it.
func waitForStatusID(ctx context.Context, crClient client.Client, obj client.Object, id func() *string) string {
	var value string
	Eventually(func(g Gomega) {
		g.Expect(crClient.Get(ctx, client.ObjectKeyFromObject(obj), obj)).To(Succeed())
		g.Expect(id()).NotTo(BeNil())
		value = *id()
	}, 2*time.Minute, time.Second).Should(Succeed())
	return value
}

var _ = Describe("AlertScheduler with an alert named by backend id", Ordered, func() {
	var (
		crClient  client.Client
		alert     *coralogixv1beta1.Alert
		scheduler *coralogixv1alpha1.AlertScheduler
		alertID   string
	)

	BeforeAll(func(ctx context.Context) {
		crClient = ClientsInstance.GetControllerRuntimeClient()
		alert = newBackendRefTestAlert(uniqueName("e2e-scheduler-target"))
		Expect(crClient.Create(ctx, alert)).To(Succeed())
		DeferCleanup(func(ctx context.Context) {
			Expect(client.IgnoreNotFound(crClient.Delete(ctx, alert))).To(Succeed())
		})
		alertID = waitForStatusID(ctx, crClient, alert, func() *string { return alert.Status.ID })
	})

	It("Should mute the alert that it names by backend id", func(ctx context.Context) {
		scheduler = getSampleAlertScheduler(uniqueName("e2e-scheduler-by-id"), testNamespace)
		scheduler.Spec.Filter.MetaLabels = nil
		scheduler.Spec.Filter.Alerts = []coralogixv1alpha1.NCRef{{BackendRef: &coralogixv1alpha1.NCBackendRef{ID: alertID}}}
		Expect(crClient.Create(ctx, scheduler)).To(Succeed())
		DeferCleanup(func(ctx context.Context) {
			Expect(client.IgnoreNotFound(crClient.Delete(ctx, scheduler))).To(Succeed())
		})
		schedulerID := waitForStatusID(ctx, crClient, scheduler, func() *string { return scheduler.Status.ID })

		By("Verifying the remote rule filters by that alert")
		apiClient := newOpenAPIClientSet().AlertScheduler()
		Eventually(func(g Gomega) {
			response, httpResp, err := apiClient.AlertSchedulerRuleServiceGetAlertSchedulerRule(ctx, schedulerID).Execute()
			g.Expect(cxsdk.NewAPIError(httpResp, err)).To(Succeed())
			g.Expect(response.AlertSchedulerRule.Filter.GetAlertUniqueIds().Value).To(ConsistOf(alertID))
		}, time.Minute, time.Second).Should(Succeed())
	})
})

var _ = Describe("Alert routed to a chosen Global Router", Ordered, Serial, func() {
	var (
		crClient  client.Client
		connector *coralogixv1alpha1.Connector
		router    *coralogixv1alpha1.GlobalRouter
		routerID  string
	)

	BeforeAll(func(ctx context.Context) {
		crClient = ClientsInstance.GetControllerRuntimeClient()
		connector = getSampleGenericHttpsConnectorForRouterGaps(uniqueName("e2e-alert-router-conn"), testNamespace)
		Expect(crClient.Create(ctx, connector)).To(Succeed())
		DeferCleanup(func(ctx context.Context) {
			Expect(client.IgnoreNotFound(crClient.Delete(ctx, connector))).To(Succeed())
		})
		waitForStatusID(ctx, crClient, connector, func() *string { return connector.Status.ID })

		router = getSampleGlobalRouterWithGapFields(uniqueName("e2e-alert-router"), testNamespace, connector.Name)
		Expect(crClient.Create(ctx, router)).To(Succeed())
		DeferCleanup(func(ctx context.Context) {
			Expect(client.IgnoreNotFound(crClient.Delete(ctx, router))).To(Succeed())
		})
		routerID = waitForStatusID(ctx, crClient, router, func() *string { return router.Status.ID })
	})

	expectRemoteRouter := func(ctx context.Context, alert *coralogixv1beta1.Alert, want string) {
		alertID := waitForStatusID(ctx, crClient, alert, func() *string { return alert.Status.ID })
		Eventually(func(g Gomega) {
			response, httpResp, err := newOpenAPIClientSet().Alerts().AlertDefsServiceGetAlertDef(ctx, alertID).Execute()
			g.Expect(cxsdk.NewAPIError(httpResp, err)).To(Succeed())
			alertDef := response.GetAlertDef()
			properties := alertDef.GetAlertDefProperties()
			notificationGroup := properties.GetNotificationGroup()
			router := notificationGroup.GetRouter()
			g.Expect(router.GetId()).To(Equal(want))
		}, time.Minute, time.Second).Should(Succeed())
	}

	It("Should send the id of a GlobalRouter custom resource", func(ctx context.Context) {
		alert := newBackendRefTestAlert(uniqueName("e2e-alert-router-cr"))
		alert.Spec.NotificationGroup = &coralogixv1beta1.AlertDefNotificationGroup{
			Router: &coralogixv1beta1.AlertNotificationRouter{
				NotifyOn:     "triggeredOnly",
				GlobalRouter: &coralogixv1beta1.NCRef{ResourceRef: &coralogixv1beta1.ResourceRef{Name: router.Name}},
			},
		}
		Expect(crClient.Create(ctx, alert)).To(Succeed())
		DeferCleanup(func(ctx context.Context) {
			Expect(client.IgnoreNotFound(crClient.Delete(ctx, alert))).To(Succeed())
		})
		expectRemoteRouter(ctx, alert, routerID)
	})

	It("Should send a router id as it is, as for a router made in the UI", func(ctx context.Context) {
		alert := newBackendRefTestAlert(uniqueName("e2e-alert-router-id"))
		alert.Spec.NotificationGroup = &coralogixv1beta1.AlertDefNotificationGroup{
			Router: &coralogixv1beta1.AlertNotificationRouter{
				NotifyOn:     "triggeredOnly",
				GlobalRouter: &coralogixv1beta1.NCRef{BackendRef: &coralogixv1beta1.NCBackendRef{ID: routerID}},
			},
		}
		Expect(crClient.Create(ctx, alert)).To(Succeed())
		DeferCleanup(func(ctx context.Context) {
			Expect(client.IgnoreNotFound(crClient.Delete(ctx, alert))).To(Succeed())
		})
		expectRemoteRouter(ctx, alert, routerID)
	})

	It("Should reject a router that sets both globalRouter and mode", func(ctx context.Context) {
		alert := newBackendRefTestAlert(uniqueName("e2e-alert-router-both"))
		alert.Spec.NotificationGroup = &coralogixv1beta1.AlertDefNotificationGroup{
			Router: &coralogixv1beta1.AlertNotificationRouter{
				NotifyOn:     "triggeredOnly",
				Mode:         "default",
				GlobalRouter: &coralogixv1beta1.NCRef{BackendRef: &coralogixv1beta1.NCBackendRef{ID: routerID}},
			},
		}
		err := crClient.Create(ctx, alert)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("At most one of globalRouter or mode can be set."))
	})
})

var _ = Describe("Dashboard lock", Ordered, func() {
	var (
		crClient    client.Client
		dashboard   *coralogixv1alpha1.Dashboard
		dashboardID string
	)

	remoteLocked := func(ctx context.Context, g Gomega) bool {
		response, httpResp, err := newOpenAPIClientSet().Dashboards().DashboardsServiceGetDashboard(ctx, dashboardID).Execute()
		g.Expect(cxsdk.NewAPIError(httpResp, err)).To(Succeed())
		return response.GetIsLocked()
	}

	patchLocked := func(ctx context.Context, locked *bool) {
		current := &coralogixv1alpha1.Dashboard{}
		Expect(crClient.Get(ctx, client.ObjectKeyFromObject(dashboard), current)).To(Succeed())
		modified := current.DeepCopy()
		modified.Spec.Locked = nil
		if locked != nil {
			modified.Spec.Locked = ptr.To(coralogixv1alpha1.DashboardLocked(*locked))
		}
		// The name changes too, so the spec change is visible in the remote dashboard.
		modified.Spec.Json = ptr.To(getDashboardJson(uniqueName("Locked Dashboard")))
		Expect(crClient.Patch(ctx, modified, client.MergeFrom(current))).To(Succeed())
		waitForGenerationSynced(ctx, crClient, modified)
	}

	// The dashboard lives for the whole Ordered container: a DeferCleanup inside an It
	// would delete it before the next spec runs.
	BeforeAll(func(ctx context.Context) {
		crClient = ClientsInstance.GetControllerRuntimeClient()
		dashboard = &coralogixv1alpha1.Dashboard{
			ObjectMeta: metav1.ObjectMeta{Name: uniqueName("e2e-dashboard-lock"), Namespace: testNamespace},
			Spec: coralogixv1alpha1.DashboardSpec{
				Json:   ptr.To(getDashboardJson("Locked Dashboard")),
				Locked: ptr.To(coralogixv1alpha1.DashboardLocked(true)),
			},
		}
		Expect(crClient.Create(ctx, dashboard)).To(Succeed())
		DeferCleanup(func(ctx context.Context) {
			Expect(client.IgnoreNotFound(crClient.Delete(ctx, dashboard))).To(Succeed())
			Eventually(func() int {
				_, httpResp, err := newOpenAPIClientSet().Dashboards().DashboardsServiceGetDashboard(ctx, dashboardID).Execute()
				return cxsdk.Code(cxsdk.NewAPIError(httpResp, err))
			}, time.Minute, time.Second).Should(Equal(http.StatusNotFound))
		})
		dashboardID = waitForStatusID(ctx, crClient, dashboard, func() *string { return dashboard.Status.ID })
	})

	It("Should create a locked dashboard", func(ctx context.Context) {
		Eventually(func(g Gomega) bool { return remoteLocked(ctx, g) }, time.Minute, time.Second).Should(BeTrue())
	})

	It("Should keep the lock when the CR stops setting it", func(ctx context.Context) {
		patchLocked(ctx, nil)
		Consistently(func(g Gomega) bool { return remoteLocked(ctx, g) }, 10*time.Second, time.Second).Should(BeTrue())
	})

	It("Should unlock the dashboard when the CR says so", func(ctx context.Context) {
		patchLocked(ctx, ptr.To(false))
		Eventually(func(g Gomega) bool { return remoteLocked(ctx, g) }, time.Minute, time.Second).Should(BeFalse())
	})
})

// waitForGenerationSynced waits until the operator has synced the current generation of a
// Dashboard.
func waitForGenerationSynced(ctx context.Context, crClient client.Client, dashboard *coralogixv1alpha1.Dashboard) {
	Eventually(func(g Gomega) {
		fetched := &coralogixv1alpha1.Dashboard{}
		g.Expect(crClient.Get(ctx, client.ObjectKeyFromObject(dashboard), fetched)).To(Succeed())
		var synced bool
		for _, condition := range fetched.Status.Conditions {
			if condition.Type == "RemoteSynced" && condition.Status == metav1.ConditionTrue && condition.ObservedGeneration == fetched.Generation {
				synced = true
			}
		}
		g.Expect(synced).To(BeTrue())
	}, time.Minute, time.Second).Should(Succeed())
}
