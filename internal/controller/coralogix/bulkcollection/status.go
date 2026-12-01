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

package bulkcollection

import (
	"errors"
	"fmt"
	"sort"
)

// statusMap indexes the status entries by key. An entry with an empty id has none.
func statusMap(statuses []Item) (map[string]Item, error) {
	result := make(map[string]Item, len(statuses))
	var resultErrs []error
	for _, status := range statuses {
		if _, duplicate := result[status.Key]; duplicate {
			resultErrs = append(resultErrs, fmt.Errorf("duplicate status key %q", status.Key))
			continue
		}
		result[status.Key] = status
	}
	return result, errors.Join(resultErrs...)
}

func sortedKeys(keys []string) []string {
	result := append([]string(nil), keys...)
	sort.Strings(result)
	return result
}

func sortedStatuses(statuses map[string]Item) []Item {
	keys := make([]string, 0, len(statuses))
	for key := range statuses {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]Item, 0, len(keys))
	for _, key := range keys {
		result = append(result, statuses[key])
	}
	return result
}

// keysWithIDs returns the keys that have a remote id. It drops the entries that have none: they
// name no remote object.
func keysWithIDs(statuses map[string]Item) []string {
	keys := make([]string, 0, len(statuses))
	for key, status := range statuses {
		if status.hasID() {
			keys = append(keys, key)
		} else {
			delete(statuses, key)
		}
	}
	sort.Strings(keys)
	return keys
}
