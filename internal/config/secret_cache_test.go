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
	"context"
	"slices"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
)

// The Secret watch of a controller is a metadata watch. With the mode namespaces it must list only the
// namespaces of the secret access: a Role in each of them grants the list, and a cluster wide list
// would be denied. Without the limit it sees every namespace.
func TestSecretWatchListsOnlyTheAllowedNamespaces(t *testing.T) {
	env := &envtest.Environment{}
	restConfig, err := env.Start()
	if err != nil {
		t.Fatalf("start envtest: %v", err)
	}
	t.Cleanup(func() { _ = env.Stop() })

	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	direct, err := client.New(restConfig, client.Options{Scheme: scheme})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, ns := range []string{"ops", "apps"} {
		if err := direct.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}}); err != nil {
			t.Fatal(err)
		}
		if err := direct.Create(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "credentials", Namespace: ns}}); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name   string
		access SecretAccess
		want   []string
	}{
		{name: "all", access: SecretAccess{Mode: SecretAccessAll}, want: []string{"apps", "ops"}},
		{name: "namespaces", access: SecretAccess{Mode: SecretAccessNamespaces, Namespaces: []string{"ops"}}, want: []string{"ops"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c, err := cache.New(restConfig, cache.Options{Scheme: scheme, ByObject: test.access.CacheByObject()})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel)
			go func() { _ = c.Start(ctx) }()

			// The same call as WatchesMetadata: a metadata informer of Secrets.
			secret := &metav1.PartialObjectMetadata{}
			secret.SetGroupVersionKind(corev1.SchemeGroupVersion.WithKind("Secret"))
			if _, err := c.GetInformer(ctx, secret); err != nil {
				t.Fatal(err)
			}
			if !c.WaitForCacheSync(ctx) {
				t.Fatal("the cache did not sync")
			}

			list := &metav1.PartialObjectMetadataList{}
			list.SetGroupVersionKind(corev1.SchemeGroupVersion.WithKind("SecretList"))
			var got []string
			deadline := time.Now().Add(10 * time.Second)
			for time.Now().Before(deadline) {
				if err := c.List(ctx, list); err != nil {
					t.Fatal(err)
				}
				got = got[:0]
				for _, item := range list.Items {
					if item.Name == "credentials" {
						got = append(got, item.Namespace)
					}
				}
				slices.Sort(got)
				if slices.Equal(got, test.want) {
					return
				}
				time.Sleep(100 * time.Millisecond)
			}
			t.Fatalf("the watch saw the Secrets of %v, want %v", got, test.want)
		})
	}
}
