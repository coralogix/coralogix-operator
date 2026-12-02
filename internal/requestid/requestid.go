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

// Package requestid derives the idempotency key that a Create request sends (AIP-155).
//
// The key is the same on every Create attempt of one custom resource. When the operator loses the
// id that Create returned, for example because the status write failed, the next Create sends the
// same key. The API then answers with the remote object that it already created, and makes no
// second one.
//
// The key is a UUIDv5 of the UID of the custom resource. Kubernetes sets a unique UID on each
// object, so two custom resources never share a key, also not in two clusters.
package requestid

import (
	"errors"

	"github.com/google/uuid"
	"k8s.io/apimachinery/pkg/types"
)

// namespace is the UUID namespace of the keys. Never change it: each custom resource would get a new
// key, and a Create that the operator repeats across the change would make a second remote object.
var namespace = uuid.MustParse("07885c1d-edcd-4a52-a5f7-2379d51ae077")

var errNoUID = errors.New("the custom resource has no UID, which the idempotency key of Create needs")

// ForObject returns the key of the Create of the custom resource with the UID.
func ForObject(uid types.UID) (string, error) {
	if uid == "" {
		return "", errNoUID
	}
	return uuid.NewSHA1(namespace, []byte(uid)).String(), nil
}

// ForItem returns the key of the Create of one item of a collection custom resource. The item key
// is unique in the custom resource, so the items of one bulk Create never share a key.
func ForItem(uid types.UID, itemKey string) (string, error) {
	if uid == "" {
		return "", errNoUID
	}
	if itemKey == "" {
		return "", errors.New("the item has no key, which the idempotency key of Create needs")
	}
	// A UID has no slash, so no other pair of UID and item key gives the same name.
	return uuid.NewSHA1(namespace, []byte(string(uid)+"/"+itemKey)).String(), nil
}
