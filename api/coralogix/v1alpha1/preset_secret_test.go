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
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	presetsservice "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/presets_service"
)

func presetWithMessageFields(fields ...PresetNotificationCenterMessageConfigField) *Preset {
	return &Preset{
		ObjectMeta: metav1.ObjectMeta{Namespace: "test"},
		Spec: PresetSpec{
			Name:          "example",
			Description:   "example",
			ConnectorType: "genericHttps",
			EntityType:    "alerts",
			ConfigOverrides: []PresetConfigOverrides{{
				ConditionType: PresetNotificationCenterConditionType{MatchEntityType: &PresetMatchEntityTypeCondition{}},
				MessageConfig: PresetMessageConfig{Fields: fields},
			}},
		},
	}
}

func TestPresetMessageTemplateReadsSecret(t *testing.T) {
	sentinel := connectorTestSentinel(t)
	connectorTestClient(t, map[string][]byte{"template": []byte(sentinel)})
	preset := presetWithMessageFields(
		PresetNotificationCenterMessageConfigField{FieldName: "headers", TemplateSecretKeyRef: templateSecretRef("template")},
		PresetNotificationCenterMessageConfigField{FieldName: "body", Template: new("example-value")},
	)
	id := "preset-id"
	preset.Status.ID = &id

	// The operator reads the Secret on every create and update.
	create, err := preset.CreateRequest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	update, err := preset.UpdateRequest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, fields := range [][]presetsservice.NotificationCenterMessageConfigField{
		create.Preset.ConfigOverrides[0].MessageConfig.Fields,
		update.Preset.ConfigOverrides[0].MessageConfig.Fields,
	} {
		if len(fields) != 2 || fields[0].GetTemplate() != sentinel || fields[1].GetTemplate() != "example-value" {
			t.Fatalf("message templates do not match the sources")
		}
	}
}

func TestPresetMessageTemplateSecretErrorsHideValues(t *testing.T) {
	sentinel := connectorTestSentinel(t)
	connectorTestClient(t, map[string][]byte{"template": []byte(sentinel)})

	missingKey := presetWithMessageFields(PresetNotificationCenterMessageConfigField{FieldName: "f", TemplateSecretKeyRef: templateSecretRef("absent")})
	_, err := missingKey.CreateRequest(context.Background())
	if err == nil || !strings.Contains(err.Error(), "fields[].template") || !strings.Contains(err.Error(), "absent") || !strings.Contains(err.Error(), "example-credentials") {
		t.Fatalf("missing key error = %v", err)
	}
	if strings.Contains(err.Error(), sentinel) {
		t.Fatal("error contains the secret value")
	}

	missingSecret := presetWithMessageFields(PresetNotificationCenterMessageConfigField{FieldName: "f", TemplateSecretKeyRef: &corev1.SecretKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: "other"}, Key: "template"}})
	if _, err := missingSecret.CreateRequest(context.Background()); err == nil || !strings.Contains(err.Error(), "other") {
		t.Fatalf("missing secret error = %v", err)
	}

	// The reference reads the namespace of the Preset, not another namespace.
	cross := presetWithMessageFields(PresetNotificationCenterMessageConfigField{FieldName: "f", TemplateSecretKeyRef: templateSecretRef("template")})
	cross.Namespace = "another"
	if _, err := cross.CreateRequest(context.Background()); err == nil {
		t.Fatal("a Secret in another namespace must not be read")
	}
}

func TestPresetMessageTemplateRejectsTwoSources(t *testing.T) {
	sentinel := connectorTestSentinel(t)
	connectorTestClient(t, map[string][]byte{"template": []byte(sentinel)})
	preset := presetWithMessageFields(PresetNotificationCenterMessageConfigField{FieldName: "f", Template: new("example-value"), TemplateSecretKeyRef: templateSecretRef("template")})
	_, err := preset.CreateRequest(context.Background())
	if err == nil || strings.Contains(err.Error(), sentinel) {
		t.Fatalf("two sources error = %v", err)
	}
}

// A stored Preset keeps its request body: a literal template, also an empty one, is sent as before.
func TestPresetStoredLiteralTemplatesKeepTheirRequest(t *testing.T) {
	spec := `{"name":"test","description":"description","connectorType":"genericHttps","entityType":"alerts","configOverrides":[{"conditionType":{"matchEntityType":{}},"messageConfig":{"fields":[{"fieldName":"headers","template":""},{"fieldName":"body","template":"{}"}]}}]}`
	want := `{"preset":{"configOverrides":[{"conditionType":{"matchEntityType":{}},"messageConfig":{"fields":[{"fieldName":"headers","template":""},{"fieldName":"body","template":"{}"}]}}],"connectorType":"GENERIC_HTTPS","description":"description","entityType":"ALERTS","name":"test"}}`
	var preset Preset
	if err := json.Unmarshal([]byte(spec), &preset.Spec); err != nil {
		t.Fatal(err)
	}
	create, err := preset.CreateRequest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(create)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("create request = %s, want %s", got, want)
	}
}
