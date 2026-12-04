package compare

import (
	"encoding/json"
	"sort"
	"strings"

	"k8s.io/apimachinery/pkg/api/resource"
)

// SpecRewrite is a spec that changed in the API server during a phase, while nobody but the
// operator wrote to it. An operator that rewrites a spec loses what the user wrote: for example,
// a Go type that drops a false bool on write-back, after which the API server applies the CRD
// default.
type SpecRewrite struct {
	Kind      string `json:"kind"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Phase     string `json:"phase"`
	Version   string `json:"version"`
	// Changes are the rewrites. A spec with only normalized changes has none.
	Changes []Change `json:"changes,omitempty"`
	// Normalized are changes after which the operator reads the same value: an equal quantity in
	// another form, or a CRD default that the API server adds. They are no finding, but the report
	// lists them.
	Normalized []Change `json:"normalized,omitempty"`
}

// SpecRewrites compares the specs before and after a phase. Both maps are keyed by
// "namespace/name". An object that is missing after the phase is not reported here. specSchema is
// the schema of the spec that the API server serves after the phase; a field that it adds as a
// default is no rewrite.
func SpecRewrites(kind string, before, after map[string][]byte, phase, version string, specSchema map[string]any) ([]SpecRewrite, error) {
	keys := make([]string, 0, len(before))
	for key := range before {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var out []SpecRewrite
	for _, key := range keys {
		updated, found := after[key]
		if !found {
			continue
		}
		changes, err := Diff(before[key], updated)
		if err != nil {
			return nil, err
		}
		if len(changes) == 0 {
			continue
		}
		rewrite := SpecRewrite{Kind: kind, Phase: phase, Version: version}
		rewrite.Namespace, rewrite.Name, _ = strings.Cut(key, "/")
		for _, c := range changes {
			if normalized(c, specSchema) {
				rewrite.Normalized = append(rewrite.Normalized, c)
			} else {
				rewrite.Changes = append(rewrite.Changes, c)
			}
		}
		out = append(out, rewrite)
	}
	return out, nil
}

// normalized tells whether the operator reads the same value after the change:
//
//   - An equal quantity in another form, such as "100.4" -> "100400m", in a field that the schema
//     marks int-or-string (a Quantity). The operator writes a Quantity back in the canonical form
//     of Kubernetes.
//   - A field that the API server adds with its CRD default, such as a default of a new CRD.
//
// A removed value is always a rewrite, even an empty one such as "" or false. A version can read
// an absent field and an empty one differently: Alert spec.accessPolicy "" deletes the policy,
// and an absent one leaves it alone. The CRD schema cannot tell such a field (a Go pointer) from
// one that reads both the same. A change that a CRD default fills again is "changed", such as
// false -> true, and stays a rewrite too.
func normalized(c Change, specSchema map[string]any) bool {
	node := schemaAt(specSchema, c.Path)
	switch {
	case c.Kind == KindChanged && isTrue(node["x-kubernetes-int-or-string"]):
		return sameQuantity(c.Before, c.After)
	case c.Kind == KindAdded:
		return specSchema != nil && isDefault(specSchema, c.Path, c.After)
	}
	return false
}

func sameQuantity(before, after json.RawMessage) bool {
	a, okA := quantity(before)
	b, okB := quantity(after)
	return okA && okB && a.Cmp(b) == 0
}

// quantity parses a JSON string or number as a Quantity.
func quantity(value json.RawMessage) (resource.Quantity, bool) {
	if value == nil {
		return resource.Quantity{}, false
	}
	var text string
	if err := json.Unmarshal(value, &text); err != nil {
		text = string(value)
	}
	q, err := resource.ParseQuantity(text)
	return q, err == nil
}

// isTrue reports whether a schema keyword is the boolean true.
func isTrue(v any) bool {
	b, ok := v.(bool)
	return ok && b
}
