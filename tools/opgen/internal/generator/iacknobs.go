package generator

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// The test knobs of the API contract (x-coralogix-iac) are facts that the API author states for the
// generated tests. The e2e specs read two of them, in one pass, as the Terraform generator does:
//
//   - examples: a field takes examples[0];
//   - requiredByApi: the minimal spec sets the field.
//
// A line of e2e.yaml wins over a knob: field() reads the file first.

// takesExample says that the field takes its first example: the knob has one, the field is a scalar
// or a list of scalars, it is not an enum (the sweep sets enum values), and the CR holds it as the API
// does.
func takesExample(f *crField) bool {
	if f.iac == nil || len(f.iac.Examples) == 0 || f.enum != nil || f.object != nil || f.typ == nil {
		return false
	}
	if f.ref != "" || f.joinedBy != "" || f.numericString || f.fold != nil || f.secret != nil || f.secretOf != nil || f.synthetic || f.group {
		return false
	}
	t := f.typ
	if t.Kind == model.List || t.Kind == model.Set {
		t = t.Elem
	}
	return t != nil && isScalar(t.Kind)
}

func isScalar(k model.Kind) bool {
	switch k {
	case model.String, model.Bool, model.Integer, model.Number:
		return true
	case model.Enum, model.Object, model.OneOf, model.List, model.Set, model.Map:
	}
	return false
}

// exampleValue returns the first example of a field in the CR form. It fails with E2E_INVALID when
// the example breaks a limit of the field: the CRD would refuse the spec.
func exampleValue(f *crField, path string) (any, error) {
	example := f.iac.Examples[0]
	value, problem := crExample(f, f.typ, example)
	if problem != "" {
		return nil, &shapeError{code: codeE2EInvalid, path: e2eFileName + ":values." + path,
			msg: fmt.Sprintf("the x-coralogix-iac example %v %s; fix the example in the API contract, or set the value in %s", example, problem, e2eFileName)}
	}
	return value, nil
}

// crExample turns an example into the CR value of type t. It returns the problem when the value
// breaks a limit of t.
func crExample(f *crField, t *model.Type, example any) (any, string) {
	switch t.Kind {
	case model.List, model.Set:
		items, ok := example.([]any)
		if !ok {
			return nil, "is not a list"
		}
		if t.MinItems != nil && int64(len(items)) < *t.MinItems {
			return nil, fmt.Sprintf("has fewer than %d items", *t.MinItems)
		}
		if t.MaxItems != nil && int64(len(items)) > *t.MaxItems {
			return nil, fmt.Sprintf("has more than %d items", *t.MaxItems)
		}
		out := make([]any, 0, len(items))
		seen := map[string]bool{}
		for _, item := range items {
			value, problem := crExample(f, t.Elem, item)
			if problem != "" {
				return nil, fmt.Sprintf("has an item %v that %s", item, problem)
			}
			key := fmt.Sprint(value)
			if t.Kind == model.Set && seen[key] {
				return nil, fmt.Sprintf("has the item %v twice in a set", item)
			}
			seen[key] = true
			out = append(out, value)
		}
		return out, ""
	case model.String:
		return stringExample(t, example)
	case model.Bool:
		if _, ok := example.(bool); !ok {
			return nil, "is not a bool"
		}
		return example, ""
	case model.Integer:
		return integerExample(f, t, example)
	case model.Number:
		return numberExample(t, example)
	case model.Enum, model.Object, model.OneOf, model.Map:
	}
	return nil, "is not a scalar"
}

func stringExample(t *model.Type, example any) (any, string) {
	s, ok := example.(string)
	if !ok {
		return nil, "is not a string"
	}
	n := int64(utf8.RuneCountInString(s))
	switch {
	case t.MinLength != nil && n < *t.MinLength:
		return nil, fmt.Sprintf("is shorter than %d characters", *t.MinLength)
	case t.MaxLength != nil && n > *t.MaxLength:
		return nil, fmt.Sprintf("is longer than %d characters", *t.MaxLength)
	}
	if t.Pattern != "" {
		if re, err := regexp.Compile(t.Pattern); err == nil && !re.MatchString(s) {
			return nil, "does not match the pattern " + t.Pattern
		}
	}
	if t.Format == "date-time" {
		if _, err := time.Parse(time.RFC3339, s); err != nil {
			return nil, "is not a date-time (RFC 3339)"
		}
	}
	return s, ""
}

// integerExample keeps a whole number exact as an int64: a float64 would change one above 2^53.
func integerExample(f *crField, t *model.Type, example any) (any, string) {
	n, ok := exactInt(example)
	if !ok {
		return nil, "is not an integer that fits 64 bits"
	}
	if problem := numericBounds(t, float64(n)); problem != "" {
		return nil, problem
	}
	switch {
	case t.Format == "int32" && (n < math.MinInt32 || n > math.MaxInt32):
		return nil, "does not fit int32"
	case (t.Format == "uint32" || t.Format == "uint64") && n < 0:
		return nil, "is negative"
	case t.Format == "uint32" && n > math.MaxUint32:
		return nil, "does not fit uint32"
	}
	if f.intNames != nil {
		// The CR names each integer (integerNames): the example takes the name of its number.
		for _, v := range f.intNames.Values {
			if v.API == strconv.FormatInt(n, 10) {
				return v.Name, ""
			}
		}
		return nil, "has no name in the integerNames line"
	}
	return n, ""
}

// numberExample spells a number as a resource.Quantity admits it: a whole number stays an exact
// int64, and a fraction becomes a decimal string, such as 0.5 as "0.5".
func numberExample(t *model.Type, example any) (any, string) {
	if n, ok := exactInt(example); ok {
		if problem := numericBounds(t, float64(n)); problem != "" {
			return nil, problem
		}
		return n, ""
	}
	n, ok := example.(float64)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
		return nil, "is not a number"
	}
	if problem := numericBounds(t, n); problem != "" {
		return nil, problem
	}
	return quantityValue(n), ""
}

// exactInt returns a whole number of an example as an int64. YAML gives an int, or a uint64 above
// the int64 range. A float64 counts only when it holds a whole number that it stores exactly.
func exactInt(example any) (int64, bool) {
	switch n := example.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	case uint64:
		if n <= math.MaxInt64 {
			return int64(n), true
		}
	case float64:
		if n == math.Trunc(n) && math.Abs(n) <= 1<<53 {
			return int64(n), true
		}
	}
	return 0, false
}

func numericBounds(t *model.Type, n float64) string {
	switch {
	case t.Minimum != nil && n < *t.Minimum:
		return fmt.Sprintf("is below the minimum %v", *t.Minimum)
	case t.Maximum != nil && n > *t.Maximum:
		return fmt.Sprintf("is above the maximum %v", *t.Maximum)
	}
	return ""
}

// requiredByAPI says that the API refuses a create without the field, so the minimal spec sets it.
func requiredByAPI(f *crField) bool { return f.iac != nil && f.iac.RequiredByAPI }

// requiredArm returns the first arm of a group that a requiredByApi knob marks, "" for none.
func requiredArm(t *crType, g model.OneOfGroup) string {
	for _, f := range t.Fields {
		if slices.Contains(g.Arms, f.API) && requiredByAPI(f) {
			return f.API
		}
	}
	return ""
}
