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

package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// An enabled webhook needs its name and the namespace of the operator. A disabled one needs nothing.
func TestValidationWebhookValidate(t *testing.T) {
	require.NoError(t, ValidationWebhook{}.validate())
	require.NoError(t, ValidationWebhook{Enabled: true, Name: "hook", Namespace: "ops"}.validate())
	require.EqualError(t, ValidationWebhook{Enabled: true, Namespace: "ops"}.validate(), "-validation-webhook needs -validation-webhook-name")
	require.EqualError(t, ValidationWebhook{Enabled: true, Name: "hook"}.validate(), "-validation-webhook needs the POD_NAMESPACE environment variable")
}

// The flag turns the webhook on only when it is available.
func TestValidationWebhookAvailable(t *testing.T) {
	require.False(t, ValidationWebhookAvailable)
	require.False(t, ValidationWebhook{Enabled: true, Name: "hook"}.available(false).Enabled)
	require.True(t, ValidationWebhook{Enabled: true, Name: "hook"}.available(true).Enabled)
	require.False(t, ValidationWebhook{}.available(true).Enabled)
}
