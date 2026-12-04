package compare

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/fake"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/kube"
)

// The status of one Alert in the result.
const (
	StatusSame       = "same"        // the old and the new version send the same Update
	StatusChanged    = "changed"     // the Updates differ
	StatusFailed     = "failed"      // RemoteSynced is False in the phase
	StatusNotHandled = "not handled" // the operator set no condition in the phase
	StatusNoWrite    = "no write"    // synced, but no Update reached the API in the phase
	StatusNotStable  = "not stable"  // different Updates for one Alert in one phase
	StatusExpected   = "expected"    // the Updates differ only in expected changes
	StatusFixed      = "fixed"       // the old version failed on the Alert, and the new one syncs it
)

// Alert is the result of one Alert.
type Alert struct {
	Namespace string   `json:"namespace"`
	Name      string   `json:"name"`
	Status    string   `json:"status"`
	Phase     string   `json:"phase,omitempty"`  // the phase of a problem status
	Reason    string   `json:"reason,omitempty"` // the condition reason of a failed Alert
	Request   string   `json:"request,omitempty"`
	Changes   []Change `json:"changes,omitempty"`
	// ID is the remote id that the new version gives a fixed Alert.
	ID string `json:"id,omitempty"`
}

// Problem tells whether the status is a problem of the Alert in a phase.
func (a Alert) Problem() bool {
	switch a.Status {
	case StatusFailed, StatusNotHandled, StatusNoWrite, StatusNotStable:
		return true
	}
	return false
}

// phaseAlert is what one Alert did in one phase.
type phaseAlert struct {
	kube.ObjectState
	writes   int
	distinct int         // writes with different bodies
	last     fake.Record // the last write
}

// Alerts compares, for each Alert, its last Update of the "before" phase with its last Update of
// the "after" phase. A problem in a phase is reported instead of a diff. When afterIsNew is true,
// the after phase runs the new version: an Alert that failed in the before phase and that the new
// version syncs is fixed.
//
// An object can get the same write more than once in a phase: the status that the operator writes
// after an Update starts one more reconcile, which sends the same Update again. Only writes with
// different bodies mean that the operator is not stable.
func Alerts(before, after []kube.ObjectState, records []fake.Record, beforePhase, afterPhase string, afterIsNew bool) ([]Alert, error) {
	old := byPhase(before, records, beforePhase)
	updated := byPhase(after, records, afterPhase)

	keys := make([]string, 0, len(old))
	for key := range old {
		keys = append(keys, key)
	}
	for key := range updated {
		if _, found := old[key]; !found {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	out := make([]Alert, 0, len(keys))
	for _, key := range keys {
		a, b := old[key], updated[key]
		namespace, name, _ := strings.Cut(key, "/")
		result := Alert{Namespace: namespace, Name: name}
		if problem(&result, a, beforePhase) {
			if afterIsNew {
				fixed(&result, b, afterPhase)
			}
			out = append(out, result)
			continue
		}
		if problem(&result, b, afterPhase) {
			out = append(out, result)
			continue
		}
		result.Request = requestLine(b.last)
		changes, err := RequestDiff(a.last.Body, b.last.Body)
		if err != nil {
			return nil, err
		}
		result.Changes = append(requestChanges(a.last, b.last), changes...)
		result.Status = StatusSame
		if len(result.Changes) > 0 {
			result.Status = StatusChanged
		}
		out = append(out, result)
	}
	return out, nil
}

// problem sets the status of an Alert that has no usable write in the phase, and tells whether it
// did. A nil state means that the Alert is not in the phase.
func problem(result *Alert, state *phaseAlert, phase string) bool {
	status := ""
	switch {
	case state == nil:
		status = StatusNotHandled
	case state.State == kube.StateNotHandled:
		status = StatusNotHandled
		result.Reason = state.Reason // a panic, when the log shows one
	case state.State == kube.StateFailed:
		status = StatusFailed
		result.Reason = state.Reason
	case state.writes == 0:
		status = StatusNoWrite
	case state.distinct > 1:
		status = StatusNotStable
	default:
		return false
	}
	result.Status = status
	result.Phase = phase
	return true
}

// fixed marks an Alert that has a problem with the old version as fixed when the new version syncs
// it: it writes the object, and the same body each time. A missing write is no problem that a new
// version fixes, so it stays.
func fixed(result *Alert, state *phaseAlert, phase string) {
	if result.Status == StatusNoWrite {
		return
	}
	var check Alert
	if problem(&check, state, phase) {
		return
	}
	result.Status = StatusFixed
	result.Request = requestLine(state.last)
	result.ID = state.ID
}

// byPhase pairs each Alert with the writes of the phase to its remote object. The id of the object
// is in the status of the Alert, and in the body or the path of each write.
func byPhase(states []kube.ObjectState, records []fake.Record, phase string) map[string]*phaseAlert {
	type writes struct {
		count  int
		bodies map[string]bool
		last   fake.Record
		create string // the body key of a POST that is the first write of the phase
	}
	byID := map[string]*writes{}
	for _, rec := range records {
		if rec.Phase != phase || !rec.IsWrite() {
			continue
		}
		id := ObjectID(rec)
		w := byID[id]
		key := requestKey(rec) + " " + Canonical(rec.Body)
		if w == nil {
			w = &writes{bodies: map[string]bool{}}
			byID[id] = w
			if rec.Method == http.MethodPost {
				w.create = key
			}
		}
		w.count++
		w.bodies[key] = true
		w.last = rec
	}
	// An object that the phase creates gets its Create, and then the Update that the status write
	// starts. The two differ, but the object is stable: compare the Updates only.
	for _, w := range byID {
		if w.create != "" && w.count > 1 && w.last.Method != http.MethodPost {
			delete(w.bodies, w.create)
			w.count--
		}
	}

	out := map[string]*phaseAlert{}
	for _, state := range states {
		a := &phaseAlert{ObjectState: state}
		if w := byID[state.ID]; state.ID != "" && w != nil {
			a.writes, a.distinct, a.last = w.count, len(w.bodies), w.last
		}
		out[state.Namespace+"/"+state.Name] = a
	}
	return out
}

// ObjectID is the id of the remote object of a write. The fake finds it in the path, the body, or
// the response. A record without one, such as one that an older fake wrote, falls back to the
// "id" of the body, or else the last segment of the path.
func ObjectID(rec fake.Record) string {
	if rec.ID != "" {
		return rec.ID
	}
	var body struct {
		ID string `json:"id"`
	}
	if len(rec.Body) > 0 && json.Unmarshal(rec.Body, &body) == nil && body.ID != "" {
		return body.ID
	}
	return rec.Path[strings.LastIndex(rec.Path, "/")+1:]
}

// The paths of the changes of a request that are not in its body.
const (
	AuthPath        = "(header) Authorization"
	ContentTypePath = "(header) Content-Type"
)

// requestLine is the method, the path, and the query of a request, for the report.
func requestLine(rec fake.Record) string {
	line := rec.Method + " " + rec.Path
	if rec.Query != "" {
		line += "?" + rec.Query
	}
	return line
}

// requestKey is what must stay equal for two requests to reach the same API in the same way: the
// method, the route, the query, the form of the key, and the content type. The prefix
// "/mgmt/openapi/<n>" changes with the SDK, and every value of it reaches the same API, so it is
// not part of the key; the report shows it as a note.
func requestKey(rec fake.Record) string {
	return rec.Method + " " + fake.RoutePath(rec.Path) + "?" + rec.Query + " " + rec.Auth + " " + rec.ContentType
}

// requestChanges are the changes of a request outside its body.
func requestChanges(a, b fake.Record) []Change {
	var out []Change
	if a.Method+" "+fake.RoutePath(a.Path)+"?"+a.Query != b.Method+" "+fake.RoutePath(b.Path)+"?"+b.Query {
		out = append(out, Change{Path: RequestPath, Kind: KindChanged,
			Before: encode(requestLine(a)), After: encode(requestLine(b))})
	}
	if a.Auth != b.Auth {
		out = append(out, Change{Path: AuthPath, Kind: KindChanged, Before: encode(a.Auth), After: encode(b.Auth)})
	}
	if a.ContentType != b.ContentType {
		out = append(out, Change{Path: ContentTypePath, Kind: KindChanged,
			Before: encode(a.ContentType), After: encode(b.ContentType)})
	}
	return out
}
