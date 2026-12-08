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

// Package celflake retries a write that the API server fails with a CEL internal error.
//
// The Kubernetes 1.25 API server of the live CI cluster can fail a valid object with
// "internal error: runtime error: index out of range ... evaluating rule". It happens at random,
// under concurrent requests, on a rule that adds conditions, such as the exactly-one rule of a
// oneOf: (has(self.a) ? 1 : 0) + (has(self.b) ? 1 : 0) == 1. The same object passes when it is
// sent again. A rule that the object breaks never fails with an internal error, so a retry hides
// no real validation error. Each generated kind has such a rule, so a test that writes a custom
// resource uses a client from Wrap.
package celflake

import (
	"context"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

// Attempts is the number of times a write is sent before its CEL internal error is returned.
const Attempts = 5

const internalError = "internal error: runtime error:"

// Wrap returns a client that sends Create, Update, and Patch again when the API server fails
// them with a CEL internal error. Every other error returns at once.
func Wrap(c client.WithWatch) client.WithWatch {
	return interceptor.NewClient(c, interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			return retry(ctx, func() error { return c.Create(ctx, obj, opts...) })
		},
		Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
			return retry(ctx, func() error { return c.Update(ctx, obj, opts...) })
		},
		Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
			return retry(ctx, func() error { return c.Patch(ctx, obj, patch, opts...) })
		},
	})
}

// IsCELInternalError reports an error that the API server returns when the evaluation of a CEL
// rule fails, and not the rule itself.
func IsCELInternalError(err error) bool {
	return apierrors.IsInvalid(err) && strings.Contains(err.Error(), internalError)
}

func retry(ctx context.Context, write func() error) error {
	delay := 100 * time.Millisecond
	for attempt := 1; ; attempt++ {
		err := write()
		if !IsCELInternalError(err) || attempt == Attempts {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(delay):
		}
		delay *= 2
	}
}
