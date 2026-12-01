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

package v1beta1

import (
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/coralogix/coralogix-operator/v2/internal/config"
)

// The generated coverage test of a v1beta1 kind resolves every reference through
// resolveEveryReference, so it can build the Create request with no cluster objects.
func TestResolveEveryReferenceGivesEachObjectAStatusIDAndRestoresTheClient(t *testing.T) {
	original := fake.NewClientBuilder().Build()
	config.InitClient(original)
	t.Cleanup(func() { config.InitClient(original) })

	restore := resolveEveryReference()
	target := &unstructured.Unstructured{}
	target.SetAPIVersion("coralogix.com/v1alpha1")
	target.SetKind("Connector")
	require.NoError(t, config.GetClient().Get(t.Context(), client.ObjectKey{Namespace: "ns", Name: "referenced"}, target))
	id, found, err := unstructured.NestedString(target.Object, "status", "id")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "id-referenced", id)

	restore()
	require.Same(t, original, config.GetClient())
}
