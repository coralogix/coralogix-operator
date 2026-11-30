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

package manifests

import (
	"encoding/json"
	"testing"
)

func TestGetReturnsTheManifestOfAKind(t *testing.T) {
	data, ok := Get("QuotaAllocationRuleSet")
	if !ok {
		t.Fatal("QuotaAllocationRuleSet has no manifest")
	}
	var m struct {
		Component string `json:"component"`
		Target    struct {
			Kind string `json:"kind"`
		} `json:"target"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	if m.Target.Kind != "QuotaAllocationRuleSet" || m.Component == "" {
		t.Fatalf("unexpected manifest: %+v", m)
	}
}

func TestGetReportsAKindWithoutAManifest(t *testing.T) {
	if _, ok := Get("NoSuchKind"); ok {
		t.Fatal("a kind that does not exist has a manifest")
	}
}
