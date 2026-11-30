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

// Package manifests holds the manifest of each generated kind. A manifest says how each field of
// the API shows in a custom resource of the kind: its name, its shape, its enum spellings, and why
// a field is left out. A tool that renders configuration from API data reads it, so it never
// derives a name on its own.
//
// The generator (tools/opgen) writes every <Kind>.json file in this directory. Do not edit them.
// A kind whose shape the manifest format cannot hold has no file.
//
// The package imports nothing, so a consumer compiles nothing from the operator.
package manifests

import "embed"

//go:embed *.json
var files embed.FS

// Get returns the manifest of a kind, for example Get("QuotaAllocationRuleSet"). It returns false
// when the kind has no manifest.
func Get(kind string) ([]byte, bool) {
	data, err := files.ReadFile(kind + ".json")
	if err != nil {
		return nil, false
	}
	return data, true
}
