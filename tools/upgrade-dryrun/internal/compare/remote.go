package compare

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/fake"
)

// The status of a remote object whose state changed between two phases.
const (
	RemoteCreated = "created" // the new version created an object that the old one did not have
	RemoteDeleted = "deleted" // the new version deleted an object
	RemoteChanged = "changed" // the stored object differs
)

// RemoteChange is a remote object that differs between the end of the "before" phase and the end
// of the "after" phase. It covers every kind of the fake, so a change of a webhook, a connector,
// or an SLO shows, and so does an extra Create or Delete of any kind.
type RemoteChange struct {
	Kind    string   `json:"kind"` // the kind of the fake store, such as "webhook"
	ID      string   `json:"id"`
	Name    string   `json:"name,omitempty"`
	Status  string   `json:"status"`
	Changes []Change `json:"changes,omitempty"`
	// Expected says why a created or deleted object is no finding, such as the remote object of
	// an Alert that only the new version syncs.
	Expected string `json:"expected,omitempty"`
}

// Store is a copy of the fake store: kind -> id -> JSON of the object.
type Store = map[string]map[string]json.RawMessage

// Volatile returns the fields of the stored objects that differ between two copies of the store
// that one version wrote, by "kind/id" and path. Such a field has a new value on each write, such
// as a random UUID that the operator makes when the CR sets none, so a new value after the
// upgrade is no change.
func Volatile(a, b Store) (map[string]map[string]bool, error) {
	changes, err := RemoteState(a, b, "", nil)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]bool{}
	for _, c := range changes {
		for _, change := range c.Changes {
			key := c.Kind + "/" + c.ID
			if out[key] == nil {
				out[key] = map[string]bool{}
			}
			out[key][change.Path] = true
		}
	}
	return out, nil
}

// VolatileNote names the volatile fields for the report, or returns "" when there are none.
func VolatileNote(volatile map[string]map[string]bool) string {
	seen := map[string]bool{}
	for key, paths := range volatile {
		kind, _, _ := strings.Cut(key, "/")
		for path := range paths {
			seen[kind+" "+path] = true
		}
	}
	if len(seen) == 0 {
		return ""
	}
	fields := make([]string, 0, len(seen))
	for field := range seen {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return "The old version writes a new value on each write, so the comparison of remote objects leaves out: " +
		strings.Join(fields, ", ")
}

// RemoteState compares two copies of the fake store. The field changes of the objects of
// fieldsCompared are left out: the comparison of their Updates shows them. So are the volatile
// fields, by "kind/id" and path.
func RemoteState(before, after Store, fieldsCompared string, volatile map[string]map[string]bool) ([]RemoteChange, error) {
	kinds := map[string]bool{}
	for kind := range before {
		kinds[kind] = true
	}
	for kind := range after {
		kinds[kind] = true
	}
	var out []RemoteChange
	for kind := range kinds {
		ids := map[string]bool{}
		for id := range before[kind] {
			ids[id] = true
		}
		for id := range after[kind] {
			ids[id] = true
		}
		for id := range ids {
			a, inA := before[kind][id]
			b, inB := after[kind][id]
			change := RemoteChange{Kind: kind, ID: id}
			switch {
			case !inA:
				change.Status, change.Name = RemoteCreated, objectName(b)
			case !inB:
				change.Status, change.Name = RemoteDeleted, objectName(a)
			case kind == fieldsCompared:
				continue
			default:
				all, err := RequestDiff(a, b)
				if err != nil {
					return nil, fmt.Errorf("%s %s: %w", kind, id, err)
				}
				var changes []Change
				for _, c := range all {
					if !volatile[kind+"/"+id][c.Path] {
						changes = append(changes, c)
					}
				}
				if len(changes) == 0 {
					continue
				}
				change.Status, change.Name, change.Changes = RemoteChanged, objectName(b), changes
			}
			out = append(out, change)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// objectName is the name of a stored object, to tell objects apart in the report.
func objectName(data json.RawMessage) string {
	var object struct {
		Name       string `json:"name"`
		Properties struct {
			Name string `json:"name"`
		} `json:"alertDefProperties"`
	}
	if json.Unmarshal(data, &object) != nil {
		return ""
	}
	if object.Name != "" {
		return object.Name
	}
	return object.Properties.Name
}

// Notes are differences between the phases that change no request: a new "/mgmt/openapi/<n>"
// prefix. The fake routes each prefix to the same API, so a note is no finding, but a reader of an
// upgrade may want to know.
func Notes(records []fake.Record, beforePhase, afterPhase string) []string {
	prefix := func(rec fake.Record) string { return strings.TrimSuffix(rec.Path, fake.RoutePath(rec.Path)) }
	a, b := distinct(records, beforePhase, prefix), distinct(records, afterPhase, prefix)
	if a == b {
		return nil
	}
	return []string{fmt.Sprintf("The API base path changed: %s -> %s", a, b)}
}

// HostChange returns "old -> new" when the operator calls a host in a later phase that it did not
// call in any of the base phases, or "". A cluster that allows egress only to the old host, or
// routes it through a proxy, stops the operator, so a new host is a finding. A host that is no
// longer called breaks nothing.
//
// known is false when the base phases called no host, such as when every object failed before its
// first request: then nothing shows the old host, and no host is a change.
func HostChange(records []fake.Record, basePhases []string, laterPhases ...string) (change string, known bool) {
	old := map[string]bool{}
	for _, rec := range records {
		if slices.Contains(basePhases, rec.Phase) && !rec.Unsupported {
			old[rec.Host] = true
		}
	}
	if len(old) == 0 {
		return "", false
	}
	seen := map[string]bool{}
	var added []string
	for _, phase := range laterPhases {
		for _, rec := range records {
			if rec.Phase == phase && !rec.Unsupported && !old[rec.Host] && !seen[rec.Host] {
				seen[rec.Host] = true
				added = append(added, rec.Host)
			}
		}
	}
	if len(added) == 0 {
		return "", true
	}
	sort.Strings(added)
	hosts := make([]string, 0, len(old))
	for host := range old {
		hosts = append(hosts, host)
	}
	sort.Strings(hosts)
	return strings.Join(hosts, ", ") + " -> " + strings.Join(added, ", "), true
}

// distinct joins the sorted distinct values of the records of a phase.
func distinct(records []fake.Record, phase string, value func(fake.Record) string) string {
	seen := map[string]bool{}
	for _, rec := range records {
		if rec.Phase == phase && !rec.Unsupported {
			seen[value(rec)] = true
		}
	}
	out := make([]string, 0, len(seen))
	for v := range seen {
		out = append(out, v)
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}
