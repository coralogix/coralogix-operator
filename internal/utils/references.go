// Copyright 2024 Coralogix Ltd.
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

package utils

import "errors"

// ReferenceNotReadyError is the error of a reference to a custom resource that does not exist yet,
// or that has no remote id yet. The reconcile retries until the referenced resource has its id. The
// validation webhook cannot build the write yet: it allows the write with a warning that names the
// reference. Its text is the text of the wrapped error.
type ReferenceNotReadyError struct {
	// Kind and Name name the referenced custom resource.
	Kind, Name string
	// Missing is true when the referenced resource does not exist, and false when it has no id yet.
	Missing bool
	err     error
}

// NewReferenceNotReady returns a *ReferenceNotReadyError that wraps err.
func NewReferenceNotReady(kind, name string, missing bool, err error) error {
	return &ReferenceNotReadyError{Kind: kind, Name: name, Missing: missing, err: err}
}

func (e *ReferenceNotReadyError) Error() string {
	return e.err.Error()
}

func (e *ReferenceNotReadyError) Unwrap() error {
	return e.err
}

// AsReferenceNotReady returns the *ReferenceNotReadyError in the chain of err, or nil.
func AsReferenceNotReady(err error) *ReferenceNotReadyError {
	var notReady *ReferenceNotReadyError
	if errors.As(err, &notReady) {
		return notReady
	}
	return nil
}
