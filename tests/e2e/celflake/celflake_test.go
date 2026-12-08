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

package celflake

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

func invalid(message string) error {
	return apierrors.NewInvalid(schema.GroupKind{Group: "coralogix.com", Kind: "Thing"}, "thing",
		field.ErrorList{field.Invalid(field.NewPath("spec", "config"), "object", message)})
}

// failing returns a client whose Create fails with err the first failures times.
func failing(failures int, err error) (client.WithWatch, *int) {
	calls := 0
	base := interceptor.NewClient(fake.NewClientBuilder().Build(), interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			calls++
			if calls <= failures {
				return err
			}
			return c.Create(ctx, obj, opts...)
		},
	})
	return Wrap(base), &calls
}

func object() *corev1.ConfigMap {
	return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "thing", Namespace: "default"}}
}

// The flake of the Kubernetes 1.25 API server, copied from a live run.
const flake = "internal error: runtime error: index out of range [2] with length 1 evaluating rule: Exactly one of the following configs must be set: a, b"

func TestCreateIsSentAgainAfterACELInternalError(t *testing.T) {
	c, calls := failing(2, invalid(flake))
	if err := c.Create(context.Background(), object()); err != nil {
		t.Fatalf("Create failed after the flake: %v", err)
	}
	if *calls != 3 {
		t.Fatalf("calls = %d, want 3", *calls)
	}
}

func TestARuleThatTheObjectBreaksIsNotSentAgain(t *testing.T) {
	c, calls := failing(1, invalid("Exactly one of the following configs must be set: a, b"))
	if err := c.Create(context.Background(), object()); !apierrors.IsInvalid(err) {
		t.Fatalf("err = %v, want the validation error", err)
	}
	if *calls != 1 {
		t.Fatalf("calls = %d, want 1", *calls)
	}
}

func TestAFlakeThatStaysIsReturned(t *testing.T) {
	c, calls := failing(Attempts, invalid(flake))
	if err := c.Create(context.Background(), object()); !IsCELInternalError(err) {
		t.Fatalf("err = %v, want the CEL internal error", err)
	}
	if *calls != Attempts {
		t.Fatalf("calls = %d, want %d", *calls, Attempts)
	}
}
