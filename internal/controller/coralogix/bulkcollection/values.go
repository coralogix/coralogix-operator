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

// Str returns the string of an SDK field that holds a string or a pointer to one. A nil pointer
// is the empty string. The generated normalization of an answer uses it, so it does not depend on
// whether the SDK writes a field as a value or a pointer.
func Str[T string | *string](v T) string {
	switch x := any(v).(type) {
	case string:
		return x
	case *string:
		if x != nil {
			return *x
		}
	}
	return ""
}

// Int returns the number of an SDK field that holds an integer or a pointer to one. A nil pointer
// is zero.
func Int[T int | int32 | int64 | *int | *int32 | *int64](v T) int {
	switch x := any(v).(type) {
	case int:
		return x
	case int32:
		return int(x)
	case int64:
		return int(x)
	case *int:
		if x != nil {
			return *x
		}
	case *int32:
		if x != nil {
			return int(*x)
		}
	case *int64:
		if x != nil {
			return int(*x)
		}
	}
	return 0
}
