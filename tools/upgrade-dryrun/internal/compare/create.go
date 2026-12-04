package compare

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/fake"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/kube"
)

// Creates compares, for each Alert, the Create that the old version sent when it created the
// object with the Create that the new version sent when it created the same object in a fresh
// cluster. The Update comparison cannot show a change that only a Create sends.
//
// The idempotency key (requestId) comes from the UID of the CR, which differs in each cluster, so
// only its presence counts.
func Creates(old, updated []kube.ObjectState, oldRecords, newRecords []fake.Record, phase string) ([]Alert, error) {
	a := creates(old, oldRecords, phase)
	b := creates(updated, newRecords, phase)
	keys := make([]string, 0, len(a))
	for key := range a {
		keys = append(keys, key)
	}
	for key := range b {
		if _, found := a[key]; !found {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	out := make([]Alert, 0, len(keys))
	for _, key := range keys {
		x, y := a[key], b[key]
		namespace, name, _ := strings.Cut(key, "/")
		result := Alert{Namespace: namespace, Name: name}
		if problem(&result, x, phase) {
			fixed(&result, y, phase) // the new version creates the object in the fresh cluster
			out = append(out, result)
			continue
		}
		if problem(&result, y, phase) {
			out = append(out, result)
			continue
		}
		result.Request = requestLine(y.last)
		changes, err := RequestDiff(maskRequestIDs(x.last.Body), maskRequestIDs(y.last.Body))
		if err != nil {
			return nil, err
		}
		result.Changes = append(requestChanges(x.last, y.last), changes...)
		result.Status = StatusSame
		if len(result.Changes) > 0 {
			result.Status = StatusChanged
		}
		out = append(out, result)
	}
	return out, nil
}

// creates pairs each Alert with the POST that created its remote object in the phase.
func creates(states []kube.ObjectState, records []fake.Record, phase string) map[string]*phaseAlert {
	posts := map[string]fake.Record{}
	for _, rec := range records {
		if rec.Phase == phase && rec.Method == "POST" && rec.ID != "" {
			if _, found := posts[rec.ID]; !found {
				posts[rec.ID] = rec
			}
		}
	}
	out := map[string]*phaseAlert{}
	for _, state := range states {
		a := &phaseAlert{ObjectState: state}
		if post, found := posts[state.ID]; state.ID != "" && found {
			a.writes, a.distinct, a.last = 1, 1, post
		}
		out[state.Namespace+"/"+state.Name] = a
	}
	return out
}

// maskRequestIDs replaces the value of every requestId field with one text.
func maskRequestIDs(body json.RawMessage) json.RawMessage {
	var value any
	if len(body) == 0 || decode(body, &value) != nil {
		return body
	}
	return encode(mask(value))
}

func mask(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			if key == "requestId" || key == "request_id" {
				v[key] = "<requestId>"
			} else {
				v[key] = mask(item)
			}
		}
	case []any:
		for i, item := range v {
			v[i] = mask(item)
		}
	}
	return value
}

// MetadataChange is an object whose finalizers, labels, or annotations differ between the end of
// two phases.
type MetadataChange struct {
	Kind      string   `json:"kind"`
	Namespace string   `json:"namespace"`
	Name      string   `json:"name"`
	Changes   []Change `json:"changes"`
}

// Metadata compares two reads of kube.Cluster.Metadata. An object that is missing on one side is
// not reported here.
func Metadata(before, after map[string][]byte) ([]MetadataChange, error) {
	keys := make([]string, 0, len(before))
	for key := range before {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var out []MetadataChange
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
		parts := strings.SplitN(key, "/", 3)
		out = append(out, MetadataChange{Kind: parts[0], Namespace: parts[1], Name: parts[2], Changes: changes})
	}
	return out, nil
}
