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
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"
)

// Settings that the Coralogix UI offers and that the CRDs now accept. Each spec starts from the
// generated sample of its kind, so it also checks that a released object stays valid.
var _ = Describe("Settings that the UI offers", func() {
	sample := func(kind, name string) *unstructured.Unstructured {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "config", "samples", "v1alpha1", "generated", kind+".yaml"))
		Expect(err).NotTo(HaveOccurred())
		obj := &unstructured.Unstructured{}
		Expect(yaml.Unmarshal(data, &obj.Object)).To(Succeed())
		obj.SetName(name)
		obj.SetNamespace("default")
		return obj
	}
	set := func(obj *unstructured.Unstructured, value interface{}, path ...string) {
		Expect(unstructured.SetNestedField(obj.Object, value, path...)).To(Succeed())
	}
	expectInvalid := func(err error, message string) {
		Expect(err).To(HaveOccurred())
		Expect(apierrors.IsInvalid(err)).To(BeTrue(), err.Error())
		Expect(err.Error()).To(ContainSubstring(message))
	}

	It("keeps the parent role of a CustomRole: Update never sends it", func(ctx context.Context) {
		role := sample("customrole", "ui-parent-role")
		Expect(k8sClient.Create(ctx, role)).To(Succeed())
		DeferCleanup(func(ctx context.Context) { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, role))).To(Succeed()) })

		// A change of another field still passes.
		set(role, "changed description", "spec", "description")
		Expect(k8sClient.Update(ctx, role)).To(Succeed())

		set(role, "Read Only User", "spec", "parentRoleName")
		expectInvalid(k8sClient.Update(ctx, role), "spec.parentRoleName is immutable")
	})

	It("accepts an AlertScheduler filter of every alert, and rejects two lists", func(ctx context.Context) {
		all := sample("alertscheduler", "ui-every-alert")
		unstructured.RemoveNestedField(all.Object, "spec", "filter", "metaLabels")
		Expect(k8sClient.Create(ctx, all, client.DryRunAll)).To(Succeed())

		both := sample("alertscheduler", "ui-two-lists")
		set(both, []interface{}{map[string]interface{}{"resourceRef": map[string]interface{}{"name": "example-alert"}}}, "spec", "filter", "alerts")
		expectInvalid(k8sClient.Create(ctx, both, client.DryRunAll), "At most one of metaLabels or alerts can be set")
	})

	It("accepts plain UTC and IANA time zones in an AlertScheduler", func(ctx context.Context) {
		for _, zone := range []string{"UTC+0", "UTC-5", "UTC", "Europe/Berlin", "America/Argentina/Buenos_Aires"} {
			scheduler := sample("alertscheduler", "ui-time-zone")
			set(scheduler, zone, "spec", "schedule", "oneTime", "timezone")
			Expect(k8sClient.Create(ctx, scheduler, client.DryRunAll)).To(Succeed(), zone)
		}
		empty := sample("alertscheduler", "ui-time-zone")
		set(empty, "", "spec", "schedule", "oneTime", "timezone")
		Expect(k8sClient.Create(ctx, empty, client.DryRunAll)).NotTo(Succeed())
	})

	It("accepts a View without filters", func(ctx context.Context) {
		view := sample("view", "ui-no-filters")
		unstructured.RemoveNestedField(view.Object, "spec", "filters")
		Expect(k8sClient.Create(ctx, view, client.DryRunAll)).To(Succeed())
	})

	It("accepts a Send Log OutboundWebhook without a URL", func(ctx context.Context) {
		webhook := sample("outboundwebhook", "ui-send-log")
		set(webhook, map[string]interface{}{"sendLog": map[string]interface{}{"payload": `{"text": "example"}`}}, "spec", "outboundWebhookType")
		Expect(k8sClient.Create(ctx, webhook, client.DryRunAll)).To(Succeed())
	})

	It("accepts a ServiceNow Preset", func(ctx context.Context) {
		preset := sample("preset", "ui-service-now")
		set(preset, "serviceNow", "spec", "connectorType")
		Expect(k8sClient.Create(ctx, preset, client.DryRunAll)).To(Succeed())
	})
})
