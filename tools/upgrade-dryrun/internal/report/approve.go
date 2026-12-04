package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"sigs.k8s.io/yaml"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
)

// ApprovedPrefix starts the Expected text of a change that an approval matches.
const ApprovedPrefix = "approved: "

// The places of a change that an approval can name.
const (
	InRequest  = "request"  // a request of the checked kind: an Update, a Create, or a bridge Update
	InRemote   = "remote"   // a stored remote object
	InSpec     = "spec"     // a spec that the operator rewrote
	InMetadata = "metadata" // the finalizers, labels, or annotations of an object
)

// Approvals is the file of the changes that a reviewer approved for one upgrade.
//
//	approvals:
//	  - in: request
//	    path: alertDefProperties.enabled
//	    before: true
//	    after: false
//	    reason: the new version fixes the default of enabled
//
// It is for an intended change of behavior only. A field that the API contracts explain, such as
// a field that is new in the API, is expected without an approval.
type Approvals struct {
	Approvals []Approval `json:"approvals"`
}

// Approval matches each change with its path, and with each other key that it gives. Before and
// After are values: an approval without one matches any value, and null matches an explicit null.
// Kind "added" matches a field that only the new version has, so Before is absent.
type Approval struct {
	In     string          `json:"in,omitempty"`   // request, remote, spec, or metadata; empty matches each
	Path   string          `json:"path"`           // the path of the change, as the report shows it; [*] is any index
	Kind   string          `json:"kind,omitempty"` // changed, added, removed, or order; empty matches each
	Before json.RawMessage `json:"before,omitempty"`
	After  json.RawMessage `json:"after,omitempty"`
	Reason string          `json:"reason"` // why the change is intended; the release notes show it
}

// LoadApprovals reads an approvals file. An empty path is no approval.
func LoadApprovals(path string) ([]Approval, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the approvals: %w", err)
	}
	var file Approvals
	if err := yaml.UnmarshalStrict(data, &file); err != nil {
		return nil, fmt.Errorf("decode the approvals %s: %w", path, err)
	}
	for i, a := range file.Approvals {
		if err := a.check(); err != nil {
			return nil, fmt.Errorf("approval %d of %s: %w", i+1, path, err)
		}
	}
	return file.Approvals, nil
}

func (a Approval) check() error {
	if a.Path == "" {
		return fmt.Errorf("no path")
	}
	if strings.TrimSpace(a.Reason) == "" {
		return fmt.Errorf("%s: no reason", a.Path)
	}
	switch a.In {
	case "", InRequest, InRemote, InSpec, InMetadata:
	default:
		return fmt.Errorf("%s: in is %q; use %s, %s, %s, or %s", a.Path, a.In, InRequest, InRemote, InSpec, InMetadata)
	}
	switch a.Kind {
	case "", compare.KindChanged, compare.KindAdded, compare.KindRemoved, compare.KindOrder:
	default:
		return fmt.Errorf("%s: kind is %q; use %s, %s, %s, or %s", a.Path, a.Kind,
			compare.KindChanged, compare.KindAdded, compare.KindRemoved, compare.KindOrder)
	}
	if a.Kind == compare.KindAdded && a.Before != nil || a.Kind == compare.KindRemoved && a.After != nil {
		return fmt.Errorf("%s: kind %s has no value on that side", a.Path, a.Kind)
	}
	return nil
}

// matches tells whether the approval names the change at the place.
func (a Approval) matches(in string, c compare.Change) bool {
	return (a.In == "" || a.In == in) && pathMatches(a.Path, c.Path) && (a.Kind == "" || a.Kind == c.Kind) &&
		sameValue(a.Before, c.Before) && sameValue(a.After, c.After)
}

// pathMatches tells whether a path of a change matches the path of an approval, in which [*] is
// any list index: groups[*].id matches groups[0].id.
func pathMatches(pattern, path string) bool {
	if !strings.Contains(pattern, anyIndex) {
		return pattern == path
	}
	for i, part := range strings.Split(pattern, anyIndex) {
		if i > 0 {
			// An index: digits up to "]".
			end := strings.IndexByte(path, ']')
			if !strings.HasPrefix(path, "[") || end < 2 || strings.Trim(path[1:end], "0123456789") != "" {
				return false
			}
			path = path[end+1:]
		}
		if !strings.HasPrefix(path, part) {
			return false
		}
		path = path[len(part):]
	}
	return path == ""
}

// anyIndex in the path of an approval matches each list index.
const anyIndex = "[*]"

// sameValue compares a value of an approval with a value of a change as JSON values. An approval
// without the value matches any.
func sameValue(approved, actual json.RawMessage) bool {
	if approved == nil {
		return true
	}
	if actual == nil {
		return false
	}
	var x, y any
	if json.Unmarshal(approved, &x) != nil || json.Unmarshal(actual, &y) != nil {
		return bytes.Equal(approved, actual)
	}
	return reflect.DeepEqual(x, y)
}

// Approve marks each unexpected change that an approval matches as expected, with the reason of
// the approval, and counts the Alerts again. An Alert whose every change is expected is expected.
// A change of an earlier Approve with the same reason counts as a match, so a saved report takes
// the same file again. An approval that matches no change gets a note: the file may be stale.
func (r *Report) Approve(approvals []Approval) {
	if len(approvals) == 0 {
		return
	}
	used := make([]bool, len(approvals))
	apply := func(in string, changes []compare.Change) {
		for i := range changes {
			c := &changes[i]
			for j, a := range approvals {
				reason := ApprovedPrefix + a.Reason
				if (c.Expected == "" || c.Expected == reason) && a.matches(in, *c) {
					c.Expected = reason
					used[j] = true
					break
				}
			}
		}
	}
	for _, group := range [][]compare.Alert{r.Alerts, r.Creates, r.Bridge} {
		for i := range group {
			a := &group[i]
			apply(InRequest, a.Changes)
			if a.Status == compare.StatusChanged && !unexpectedChanges(a.Changes) {
				a.Status = compare.StatusExpected
			}
		}
	}
	for i := range r.RemoteChanges {
		apply(InRemote, r.RemoteChanges[i].Changes)
	}
	for i := range r.SpecRewrites {
		apply(InSpec, r.SpecRewrites[i].Changes)
	}
	for i := range r.MetadataChanges {
		apply(InMetadata, r.MetadataChanges[i].Changes)
	}
	r.count()
	for j, a := range approvals {
		if used[j] {
			continue
		}
		note := fmt.Sprintf("The approval of %s matches no change; remove it if the upgrade no longer has the change.", a.Path)
		if !slices.Contains(r.Notes, note) {
			r.Notes = append(r.Notes, note)
		}
	}
}
