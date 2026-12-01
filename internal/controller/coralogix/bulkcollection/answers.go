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
)

// CreateAnswer is the answer of a bulk Create in normalized form. The API answers with the created
// objects in request order, without the ones that failed, and names each failure by the index of
// its item in the request.
type CreateAnswer struct {
	// Created holds the id of each created object, in request order. An empty id is a missing id.
	Created []string
	// Failed holds the items that the API refused.
	Failed []CreateFailure
}

// CreateFailure is one item of the request that the API refused.
type CreateFailure struct {
	Index  int
	Reason string
}

// ReplaceAnswer is the answer of a bulk Replace in normalized form. Every id of the request must
// be in exactly one list.
type ReplaceAnswer struct {
	// Replaced holds the ids of the objects that the API replaced. An empty id is a missing id.
	Replaced []string
	// Skipped holds the ids that the API left as they were, because nothing changed.
	Skipped []string
	// Failed holds the objects that the API refused to replace.
	Failed []ReplaceFailure
	// NotFound holds the ids that the API does not know.
	NotFound []string
}

// ReplaceFailure is one object that the API refused to replace. An empty ID is a missing id, and an
// empty Reason a missing reason.
type ReplaceFailure struct {
	ID     string
	Reason string
}

// DeleteAnswer is the answer of a bulk Delete in normalized form.
type DeleteAnswer struct {
	Deleted  []string
	NotFound []string
}

// applyCreateAnswer writes the result of a bulk Create into the statuses and returns the errors
// of the keys. requestKeys are the keys of the request items, in order.
func (r *Reconciler[T, C, R]) applyCreateAnswer(
	requestKeys []string,
	answer *CreateAnswer,
	statusByKey map[string]Item,
	createdKeys map[string]struct{},
) []error {
	if answer == nil {
		return []error{errors.New("bulk create response is empty")}
	}
	failedByIndex := make(map[int]string, len(answer.Failed))
	var resultErrs []error
	for _, failure := range answer.Failed {
		index := failure.Index
		if index < 0 || index >= len(requestKeys) {
			resultErrs = append(resultErrs, fmt.Errorf("bulk create response returned invalid failed index %d", index))
			continue
		}
		if _, duplicate := failedByIndex[index]; duplicate {
			resultErrs = append(resultErrs, fmt.Errorf("bulk create response returned failed index %d more than once", index))
			continue
		}
		failedByIndex[index] = failure.Reason
	}

	successIndex := 0
	for requestIndex, key := range requestKeys {
		if reason, failed := failedByIndex[requestIndex]; failed {
			r.setFailure(statusByKey, key)
			resultErrs = append(resultErrs, fmt.Errorf("create %s %q: %s", r.cfg.Noun, key, reason))
			continue
		}
		if successIndex >= len(answer.Created) {
			r.setFailure(statusByKey, key)
			resultErrs = append(resultErrs, fmt.Errorf("bulk create response omitted result for %s %q", r.cfg.Noun, key))
			continue
		}
		id := answer.Created[successIndex]
		successIndex++
		if id == "" {
			r.setFailure(statusByKey, key)
			resultErrs = append(resultErrs, fmt.Errorf("bulk create response returned no ID for %s %q", r.cfg.Noun, key))
			continue
		}
		statusByKey[key] = Item{Key: key, ID: id, State: StateSynced}
		createdKeys[key] = struct{}{}
	}
	if successIndex < len(answer.Created) {
		resultErrs = append(resultErrs, fmt.Errorf(
			"bulk create response returned %d unexpected successful results",
			len(answer.Created)-successIndex,
		))
	}
	return resultErrs
}

// applyReplaceAnswer writes the result of a bulk Replace into the statuses and returns the errors
// of the keys. requestIDs maps the id of each request item to its key.
func (r *Reconciler[T, C, R]) applyReplaceAnswer(
	requestIDs map[string]string,
	answer *ReplaceAnswer,
	statusByKey map[string]Item,
) []error {
	if answer == nil {
		return []error{errors.New("bulk replace response is empty")}
	}
	seen := make(map[string]struct{}, len(requestIDs))
	var resultErrs []error
	// claim marks the id as answered. It returns the key, or false when the id is unknown or was
	// answered before; it records the error.
	claim := func(id, result string) (string, bool) {
		key, found := requestIDs[id]
		if !found {
			resultErrs = append(resultErrs, fmt.Errorf("bulk replace %s result returned unknown ID %q", result, id))
			return "", false
		}
		if _, duplicate := seen[id]; duplicate {
			resultErrs = append(resultErrs, fmt.Errorf("bulk replace response returned ID %q more than once", id))
			return "", false
		}
		seen[id] = struct{}{}
		return key, true
	}
	markSynced := func(id, result string) {
		key, ok := claim(id, result)
		if !ok {
			return
		}
		status := statusByKey[key]
		status.State = StateSynced
		status.Message = ""
		statusByKey[key] = status
	}
	for _, id := range answer.Replaced {
		if id == "" {
			resultErrs = append(resultErrs, errors.New("bulk replace response returned a successful result without an ID"))
			continue
		}
		markSynced(id, "successful")
	}
	for _, id := range answer.Skipped {
		markSynced(id, "skipped")
	}
	for _, failure := range answer.Failed {
		if failure.ID == "" {
			resultErrs = append(resultErrs, errors.New("bulk replace response returned a failure without an ID"))
			continue
		}
		key, ok := claim(failure.ID, "failure")
		if !ok {
			continue
		}
		reason := failure.Reason
		if reason == "" {
			reason = "no reason returned"
		}
		r.setFailure(statusByKey, key)
		resultErrs = append(resultErrs, fmt.Errorf("replace %s %q: %s", r.cfg.Noun, key, reason))
	}
	for _, id := range answer.NotFound {
		key, ok := claim(id, "not-found")
		if !ok {
			continue
		}
		// The remote object is gone: the next reconcile creates it again.
		statusByKey[key] = Item{Key: key, State: StatePending, Message: r.noun() + " reconciliation failed"}
		resultErrs = append(resultErrs, fmt.Errorf("remote %s %q with ID %q was not found", r.cfg.Noun, key, id))
	}
	for id, key := range requestIDs {
		if _, found := seen[id]; found {
			continue
		}
		r.setFailure(statusByKey, key)
		resultErrs = append(resultErrs, fmt.Errorf("bulk replace response omitted %s %q with ID %q", r.cfg.Noun, key, id))
	}
	return resultErrs
}
