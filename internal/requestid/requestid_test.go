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

package requestid

import (
	"regexp"
	"testing"

	"k8s.io/apimachinery/pkg/types"
)

// uuidPattern is the pattern that the API applies to a request id.
var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

const uid = types.UID("0b6c2f3e-8a51-4f7e-9d2a-3c1e5b7a9f00")

// The key is fixed for a UID: a retried Create sends the same key. A change of the namespace or of
// the name fails this test, and would make a second remote object after an upgrade.
func TestForObjectIsStable(t *testing.T) {
	got, err := ForObject(uid)
	if err != nil {
		t.Fatal(err)
	}
	if want := "b1ead4f5-03f6-5162-8dc3-6b2b09c4110d"; got != want {
		t.Errorf("ForObject(%s) = %s, want %s", uid, got, want)
	}
	if !uuidPattern.MatchString(got) {
		t.Errorf("ForObject(%s) = %s, not a UUID", uid, got)
	}
}

func TestForItemIsStableAndDistinct(t *testing.T) {
	first, err := ForItem(uid, "first-alert")
	if err != nil {
		t.Fatal(err)
	}
	if want := "13a3fc39-8d73-535d-b050-e9c973328ccb"; first != want {
		t.Errorf("ForItem(%s, first-alert) = %s, want %s", uid, first, want)
	}
	second, _ := ForItem(uid, "second-alert")
	object, _ := ForObject(uid)
	if first == second || first == object || second == object {
		t.Errorf("keys repeat: first %s, second %s, object %s", first, second, object)
	}
	if !uuidPattern.MatchString(first) {
		t.Errorf("ForItem = %s, not a UUID", first)
	}
}

func TestNoKeyWithoutIdentity(t *testing.T) {
	if _, err := ForObject(""); err == nil {
		t.Error("ForObject accepts an empty UID")
	}
	if _, err := ForItem("", "key"); err == nil {
		t.Error("ForItem accepts an empty UID")
	}
	if _, err := ForItem(uid, ""); err == nil {
		t.Error("ForItem accepts an empty item key")
	}
}
