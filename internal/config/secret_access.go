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
	"fmt"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// SecretAccessMode says where the operator may read and write Secrets.
type SecretAccessMode string

const (
	// SecretAccessAll lets the operator use Secrets of every namespace. It is the default, and the
	// access that the Helm chart grants with a ClusterRole.
	SecretAccessAll SecretAccessMode = "all"
	// SecretAccessNamespaces limits the operator to the Secrets of the listed namespaces. The Secret
	// watch lists only those namespaces, so a Role in each of them is enough.
	SecretAccessNamespaces SecretAccessMode = "namespaces"
	// SecretAccessNone gives the operator no Secret access: it starts no Secret watch, and a resource
	// that reads or writes a Secret fails with an error that says so.
	SecretAccessNone SecretAccessMode = "none"
)

// SecretAccess is the part of the configuration that limits what the operator does with Secrets. The
// zero value is SecretAccessAll.
//
// The limit is the operator's own: it checks it before a read or a write, so a resource outside it
// fails with a clear error and no half-done remote change. RBAC must grant the same access, as the
// Helm chart does for each mode. An API server that denies a read answers with a 403 that would
// reach the condition of the resource as a bare status code.
type SecretAccess struct {
	Mode       SecretAccessMode
	Namespaces []string
}

// ParseSecretAccess reads the mode and the comma separated namespaces of the flags. An empty mode is
// SecretAccessAll. Namespaces belong to the mode namespaces only, and the mode needs at least one.
func ParseSecretAccess(mode, namespaces string) (SecretAccess, error) {
	var list []string
	for _, ns := range strings.Split(namespaces, ",") {
		if ns = strings.TrimSpace(ns); ns != "" && !slices.Contains(list, ns) {
			list = append(list, ns)
		}
	}
	access := SecretAccess{Mode: SecretAccessMode(strings.ToLower(strings.TrimSpace(mode)))}
	switch access.Mode {
	case "":
		access.Mode = SecretAccessAll
		fallthrough
	case SecretAccessAll, SecretAccessNone:
		if len(list) > 0 {
			return SecretAccess{}, fmt.Errorf("secret namespaces are set, but the secret access is %q: use %q", access.Mode, SecretAccessNamespaces)
		}
	case SecretAccessNamespaces:
		if len(list) == 0 {
			return SecretAccess{}, fmt.Errorf("secret access %q needs at least one namespace", SecretAccessNamespaces)
		}
		for _, ns := range list {
			if errs := validation.IsDNS1123Label(ns); len(errs) > 0 {
				return SecretAccess{}, fmt.Errorf("invalid secret namespace %q: %s", ns, strings.Join(errs, "; "))
			}
		}
		access.Namespaces = list
	default:
		return SecretAccess{}, fmt.Errorf("invalid secret access %q: must be one of %q, %q, %q",
			access.Mode, SecretAccessAll, SecretAccessNamespaces, SecretAccessNone)
	}
	return access, nil
}

// SecretAccessError is the error of a Secret use that the secret access does not allow. A condition
// shows only fixed diagnostics, so the shared reconciler recognizes this type and shows the mode (see
// SafeReconcileError). The message keeps the namespaces for the operator log of the caller.
type SecretAccessError struct {
	Mode       SecretAccessMode
	Namespace  string
	Namespaces []string
}

func (e *SecretAccessError) Error() string {
	if e.Mode == SecretAccessNone {
		return fmt.Sprintf("secret access is disabled (-secret-access=%s), so the operator cannot use the Secrets of namespace %q", SecretAccessNone, e.Namespace)
	}
	return fmt.Sprintf("secret access is limited to the namespaces %q, and %q is not one of them", e.Namespaces, e.Namespace)
}

// Allows returns nil when the operator may use Secrets of namespace, and a *SecretAccessError that
// names the limit otherwise. A resource calls it before it reads or writes a Secret.
func (s SecretAccess) Allows(namespace string) error {
	switch s.Mode {
	case SecretAccessNone:
		return &SecretAccessError{Mode: s.Mode, Namespace: namespace}
	case SecretAccessNamespaces:
		if !slices.Contains(s.Namespaces, namespace) {
			return &SecretAccessError{Mode: s.Mode, Namespace: namespace, Namespaces: s.Namespaces}
		}
	case SecretAccessAll:
	}
	return nil
}

// Watches reports whether a controller may watch Secrets. Without Secret access the watch would only
// fail to list them.
func (s SecretAccess) Watches() bool {
	return s.Mode != SecretAccessNone
}

// CacheByObject returns the cache options that limit the Secret watch to the namespaces of the
// secret access, for the manager. It is nil when the watch lists every namespace. The cache applies
// the limit to a metadata watch as well, which is the one that the controllers use.
func (s SecretAccess) CacheByObject() map[client.Object]cache.ByObject {
	if s.Mode != SecretAccessNamespaces {
		return nil
	}
	namespaces := make(map[string]cache.Config, len(s.Namespaces))
	for _, ns := range s.Namespaces {
		namespaces[ns] = cache.Config{}
	}
	return map[client.Object]cache.ByObject{&corev1.Secret{}: {Namespaces: namespaces}}
}
