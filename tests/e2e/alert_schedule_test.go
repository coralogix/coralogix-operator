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
	"fmt"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oapicxsdk "github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
	alerts "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/alert_definitions_service"

	coralogixv1beta1 "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1"
	"github.com/coralogix/coralogix-operator/v2/internal/utils"
)

var _ = Describe("Alert schedule time zone", Ordered, func() {
	It("Should set, change and clear the time zone of the schedule", func(ctx context.Context) {
		crClient := ClientsInstance.GetControllerRuntimeClient()
		openAPIAlerts := newOpenAPIClientSet().Alerts()

		By("Creating an Alert with a schedule in an IANA time zone")
		alertName := uniqueName("schedule-time-zone-alert")
		scheduleAlert := &coralogixv1beta1.Alert{
			ObjectMeta: metav1.ObjectMeta{Name: alertName, Namespace: testNamespace},
			Spec: coralogixv1beta1.AlertSpec{
				Name:     alertName,
				Priority: "p3",
				Schedule: &coralogixv1beta1.AlertSchedule{
					TimeZone: "UTC+02",
					ActiveOn: &coralogixv1beta1.ActiveOn{
						DayOfWeek: []coralogixv1beta1.DayOfWeek{coralogixv1beta1.DayOfWeekMonday},
						StartTime: ptr.To(coralogixv1beta1.TimeOfDay("01:30")),
						EndTime:   ptr.To(coralogixv1beta1.TimeOfDay("20:30")),
						TimeZone:  ptr.To(coralogixv1beta1.IANATimeZone("Europe/Berlin")),
					},
				},
				AlertType: coralogixv1beta1.AlertSpecAlertType{
					LogsImmediate: &coralogixv1beta1.AlertLogsImmediateType{
						LogsFilter: &coralogixv1beta1.AlertV3LogsFilter{
							SimpleFilter: &coralogixv1beta1.AlertLogsSimpleFilter{LuceneQuery: ptr.To("schedule-time-zone-query")},
						},
					},
				},
			},
		}
		Expect(crClient.Create(ctx, scheduleAlert)).To(Succeed())

		By("Fetching the Alert ID")
		var scheduleAlertID string
		fetchedAlert := &coralogixv1beta1.Alert{}
		Eventually(func(g Gomega) {
			g.Expect(crClient.Get(ctx, types.NamespacedName{Name: alertName, Namespace: testNamespace}, fetchedAlert)).To(Succeed())
			g.Expect(meta.IsStatusConditionTrue(fetchedAlert.Status.Conditions, utils.ConditionTypeRemoteSynced)).To(BeTrue())
			g.Expect(fetchedAlert.Status.ID).ToNot(BeNil())
			scheduleAlertID = *fetchedAlert.Status.ID
		}, time.Minute, time.Second).Should(Succeed())

		// activeSchedule returns the zone, the days, and the start and end times that the API stores.
		activeSchedule := func(g Gomega) string {
			resp, _, err := openAPIAlerts.AlertDefsServiceGetAlertDef(ctx, scheduleAlertID).Execute()
			g.Expect(err).ToNot(HaveOccurred())
			activeOn := resp.GetAlertDef().AlertDefProperties.GetActiveOn()
			return fmt.Sprintf("%s|%v|%02d:%02d|%02d:%02d", activeOn.GetTimeZone(), activeOn.GetDayOfWeek(),
				activeOn.StartTime.GetHours(), activeOn.StartTime.GetMinutes(), activeOn.EndTime.GetHours(), activeOn.EndTime.GetMinutes())
		}

		By("Verifying the API stores the zone and the local window")
		Eventually(activeSchedule, time.Minute, time.Second).Should(Equal(
			fmt.Sprintf("Europe/Berlin|%v|01:30|20:30", []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED})))

		By("Changing the time zone")
		modifiedAlert := fetchedAlert.DeepCopy()
		modifiedAlert.Spec.Schedule.ActiveOn.TimeZone = ptr.To(coralogixv1beta1.IANATimeZone("America/New_York"))
		Expect(crClient.Patch(ctx, modifiedAlert, client.MergeFrom(fetchedAlert))).To(Succeed())
		Eventually(activeSchedule, time.Minute, time.Second).Should(Equal(
			fmt.Sprintf("America/New_York|%v|01:30|20:30", []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_MONDAY_OR_UNSPECIFIED})))

		By("Removing the time zone, so the window moves from the UTC offset to UTC, and to the previous day")
		Expect(crClient.Get(ctx, types.NamespacedName{Name: alertName, Namespace: testNamespace}, fetchedAlert)).To(Succeed())
		modifiedAlert = fetchedAlert.DeepCopy()
		modifiedAlert.Spec.Schedule.ActiveOn.TimeZone = nil
		Expect(crClient.Patch(ctx, modifiedAlert, client.MergeFrom(fetchedAlert))).To(Succeed())
		Eventually(activeSchedule, time.Minute, time.Second).Should(Equal(
			fmt.Sprintf("|%v|23:30|18:30", []alerts.DayOfWeek{alerts.DAYOFWEEK_DAY_OF_WEEK_SUNDAY})))

		By("Deleting the Alert")
		Expect(crClient.Delete(ctx, scheduleAlert)).To(Succeed())
		Eventually(func() bool {
			_, httpResp, err := openAPIAlerts.AlertDefsServiceGetAlertDef(ctx, scheduleAlertID).Execute()
			return oapicxsdk.IsNotFound(oapicxsdk.NewAPIError(httpResp, err))
		}, time.Minute, time.Second).Should(BeTrue())
	})
})
