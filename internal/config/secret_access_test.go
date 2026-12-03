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
	"slices"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestParseSecretAccess(t *testing.T) {
	tests := []struct {
		name       string
		mode       string
		namespaces string
		want       SecretAccess
		wantErr    string
	}{
		{name: "empty is all", want: SecretAccess{Mode: SecretAccessAll}},
		{name: "all", mode: "all", want: SecretAccess{Mode: SecretAccessAll}},
		{name: "none", mode: "none", want: SecretAccess{Mode: SecretAccessNone}},
		{name: "mode is case and space insensitive", mode: " None ", want: SecretAccess{Mode: SecretAccessNone}},
		{
			name: "namespaces", mode: "namespaces", namespaces: "ops, apps,ops,",
			want: SecretAccess{Mode: SecretAccessNamespaces, Namespaces: []string{"ops", "apps"}},
		},
		{name: "namespaces need a namespace", mode: "namespaces", wantErr: "needs at least one namespace"},
		{name: "blank namespaces are none", mode: "namespaces", namespaces: " , ", wantErr: "needs at least one namespace"},
		{name: "invalid namespace", mode: "namespaces", namespaces: "Not_A_Namespace", wantErr: "invalid secret namespace"},
		{name: "namespaces without the mode", namespaces: "ops", wantErr: "use \"namespaces\""},
		{name: "namespaces with none", mode: "none", namespaces: "ops", wantErr: "use \"namespaces\""},
		{name: "unknown mode", mode: "some", wantErr: "invalid secret access"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseSecretAccess(test.mode, test.namespaces)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("error = %v, want one that contains %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Mode != test.want.Mode || !slices.Equal(got.Namespaces, test.want.Namespaces) {
				t.Fatalf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestSecretAccessAllows(t *testing.T) {
	tests := []struct {
		name      string
		access    SecretAccess
		namespace string
		wantErr   string
	}{
		{name: "the zero value allows every namespace", namespace: "any"},
		{name: "all", access: SecretAccess{Mode: SecretAccessAll}, namespace: "any"},
		{name: "none", access: SecretAccess{Mode: SecretAccessNone}, namespace: "any", wantErr: "secret access is disabled"},
		{name: "listed namespace", access: SecretAccess{Mode: SecretAccessNamespaces, Namespaces: []string{"ops"}}, namespace: "ops"},
		{
			name: "namespace that is not listed", access: SecretAccess{Mode: SecretAccessNamespaces, Namespaces: []string{"ops"}},
			namespace: "apps", wantErr: `"apps" is not one of them`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.access.Allows(test.namespace)
			if test.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("error = %v, want one that contains %q", err, test.wantErr)
			}
		})
	}
}

func TestSecretAccessWatchAndCache(t *testing.T) {
	if !(SecretAccess{}).Watches() || (SecretAccess{}).CacheByObject() != nil {
		t.Error("the zero value must watch every namespace")
	}
	none := SecretAccess{Mode: SecretAccessNone}
	if none.Watches() {
		t.Error("with no secret access nothing may watch Secrets")
	}
	namespaces := SecretAccess{Mode: SecretAccessNamespaces, Namespaces: []string{"ops", "apps"}}
	if !namespaces.Watches() {
		t.Error("the mode namespaces must watch Secrets")
	}
	byObject := namespaces.CacheByObject()
	if len(byObject) != 1 {
		t.Fatalf("cache options = %v, want one", byObject)
	}
	for obj, opts := range byObject {
		if _, ok := obj.(*corev1.Secret); !ok {
			t.Errorf("cache options are for %T, want a Secret", obj)
		}
		if _, ok := opts.Namespaces["ops"]; !ok || len(opts.Namespaces) != 2 {
			t.Errorf("cache namespaces = %v, want ops and apps", opts.Namespaces)
		}
	}
}
