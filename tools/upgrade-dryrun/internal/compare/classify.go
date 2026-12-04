package compare

import (
	"encoding/json"
	"strings"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/contract"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/fake"
)

// ReasonUnsetEmpty explains an empty value that one version sends and the other leaves out, of a
// field without presence. The API reads both the same, so release notes leave it out.
const ReasonUnsetEmpty = "an empty value without presence: the API reads it as unset"

// Classifier marks the request changes that are no finding. It reads the API contracts of the two
// versions, so it needs no hand-written list: a regenerated kind that gains a field passes with no
// edit. A change that it cannot explain stays unexpected.
type Classifier struct {
	Old, New *contract.Contract // nil when the version is not a commit of this repository
	To       string             // the new version, for the reasons
}

// Classify sets Expected on each change that it explains, and the status expected on an Alert
// whose every change is explained.
func (c Classifier) Classify(alerts []Alert) {
	if c.Old == nil || c.New == nil {
		return
	}
	for i := range alerts {
		a := &alerts[i]
		if a.Status != StatusChanged {
			continue
		}
		newMethod, newRoute := splitRequest(a.Request)
		oldMethod, oldRoute := newMethod, newRoute
		for _, change := range a.Changes {
			var line string
			if change.Path == RequestPath && json.Unmarshal(change.Before, &line) == nil {
				oldMethod, oldRoute = splitRequest(line)
			}
		}
		explained := true
		for j := range a.Changes {
			change := &a.Changes[j]
			change.Expected = c.reason(*change, oldMethod, oldRoute, newMethod, newRoute)
			explained = explained && change.Expected != ""
		}
		if explained {
			a.Status = StatusExpected
		}
	}
}

// reason explains one change, or returns "":
//
//   - A field that the new contract has and the old one does not, added by the new version: the
//     old version could not send it.
//   - A field that the old contract has and the new one does not, removed by the new version.
//   - An empty scalar ("", 0, false) that one side sends and the other leaves out, when the
//     contract of the new version marks presence and the field has none: the API reads both the
//     same. The new contract describes the API that both versions call.
func (c Classifier) reason(change Change, oldMethod, oldRoute, newMethod, newRoute string) string {
	if strings.HasPrefix(change.Path, "(") { // the request line or a header
		return ""
	}
	newField, newKnown := c.New.Field(newMethod, newRoute, change.Path)
	oldField, oldKnown := c.Old.Field(oldMethod, oldRoute, change.Path)
	switch change.Kind {
	case KindAdded:
		if newKnown && oldKnown && newField != nil && oldField == nil {
			return "new in the API of " + c.To
		}
		if isZero(change.After) && c.New.HasNoPresence(newField) {
			return ReasonUnsetEmpty
		}
	case KindRemoved:
		if newKnown && oldKnown && oldField != nil && newField == nil {
			return "no longer in the API of " + c.To
		}
		if isZero(change.Before) && c.New.HasNoPresence(newField) {
			return ReasonUnsetEmpty
		}
	}
	return ""
}

// splitRequest splits a request line, such as "PUT /mgmt/openapi/5/alerts/alerts/v3?x=1", into the
// method and the route without the API base path.
func splitRequest(line string) (string, string) {
	method, path, _ := strings.Cut(line, " ")
	path, _, _ = strings.Cut(path, "?")
	return method, fake.RoutePath(path)
}

// isZero tells whether a JSON value is "", 0, or false.
func isZero(value json.RawMessage) bool {
	var v any
	if json.Unmarshal(value, &v) != nil {
		return false
	}
	switch x := v.(type) {
	case string:
		return x == ""
	case float64:
		return x == 0
	case bool:
		return !x
	}
	return false
}
