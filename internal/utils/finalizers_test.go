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

package utils

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

const testFinalizer = "thing.coralogix.com/finalizer"

func storedObject(t *testing.T, finalizers ...string) (client.Client, *corev1.ConfigMap) {
	t.Helper()
	stored := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "n", Finalizers: finalizers},
		Data:       map[string]string{"known": "1", "newField": "2"},
	}
	c := fake.NewClientBuilder().WithObjects(stored).Build()
	read := &corev1.ConfigMap{}
	require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(stored), read))
	return c, read
}

// An operator whose Go type lacks a field holds the object without it. The finalizer write must
// not remove the stored field: a full Update would.
func TestAddFinalizerKeepsFieldsThatTheGoTypeDoesNotHold(t *testing.T) {
	c, read := storedObject(t)
	delete(read.Data, "newField") // as an older Go type reads the object

	require.NoError(t, AddFinalizer(context.Background(), c, read, testFinalizer))

	got := &corev1.ConfigMap{}
	require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(read), got))
	require.Equal(t, []string{testFinalizer}, got.Finalizers)
	require.Equal(t, "2", got.Data["newField"])
}

func TestRemoveFinalizerKeepsOtherFinalizersAndFields(t *testing.T) {
	c, read := storedObject(t, "other.example.com/finalizer", testFinalizer)
	delete(read.Data, "newField")

	require.NoError(t, RemoveFinalizer(context.Background(), c, read, testFinalizer))

	got := &corev1.ConfigMap{}
	require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(read), got))
	require.Equal(t, []string{"other.example.com/finalizer"}, got.Finalizers)
	require.Equal(t, "2", got.Data["newField"])
}

// A write from a stale read fails with a conflict, as an Update does, so a finalizer that another
// controller added in between is never lost.
func TestAddFinalizerConflictsOnAStaleObject(t *testing.T) {
	c, read := storedObject(t)
	stale := read.DeepCopy()
	require.NoError(t, AddFinalizer(context.Background(), c, read, "other.example.com/finalizer"))

	err := AddFinalizer(context.Background(), c, stale, testFinalizer)
	require.True(t, apierrors.IsConflict(err), "want a conflict, got %v", err)
}
