package report

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
)

// listIndex is a list index in a path, such as [0]. The notes group the items of a list.
var listIndex = regexp.MustCompile(`\[[0-9]+\]`)

// noteKey groups equal changes of the release notes.
type noteKey struct {
	place  string // where the change is, such as "the API requests of Alert"
	path   string
	kind   string
	reason string
}

// noteGroups collects changes and the objects that have each.
type noteGroups map[noteKey]map[string]bool

func (g noteGroups) add(key noteKey, object string) {
	if g[key] == nil {
		g[key] = map[string]bool{}
	}
	g[key][object] = true
}

// lines writes one Markdown list item per group, most objects first.
func (g noteGroups) lines() []string {
	keys := make([]noteKey, 0, len(g))
	for key := range g {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if len(g[a]) != len(g[b]) {
			return len(g[a]) > len(g[b])
		}
		return a.place+a.path+a.kind < b.place+b.path+b.kind
	})
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		noun := "object"
		if len(g[key]) != 1 {
			noun += "s"
		}
		out = append(out, fmt.Sprintf("- `%s` %s in %s (%d %s): %s", key.path, kindVerb(key.kind), key.place,
			len(g[key]), noun, key.reason))
	}
	return out
}

func kindVerb(kind string) string {
	switch kind {
	case compare.KindAdded:
		return "added"
	case compare.KindRemoved:
		return "removed"
	case compare.KindOrder:
		return "reordered"
	}
	return "changed"
}

// ReleaseNotes returns the notes of the upgrade for users, in Markdown. It holds only what the
// report proves: the changes that a reviewer approved, the changes that the API contracts explain,
// the Alerts that the new version fixes, and the kinds that the run did not check. An empty value
// without presence changes nothing that the API reads, so the notes leave it out.
//
//	## Operator v2.24.1 -> v2.25.0
//
//	### Behavior changes
//
//	- `alertDefProperties.enabled` changed in the API requests of Alert (3 objects): the new version fixes the default
//
//	### API changes
//
//	- `ignoreInfinity` added in the API requests of Alert (475 objects): new in the API of v2.25.0
func (r *Report) ReleaseNotes() string {
	approved, contract := noteGroups{}, noteGroups{}
	add := func(place, object string, c compare.Change) {
		key := noteKey{place: place, path: listIndex.ReplaceAllString(c.Path, anyIndex), kind: c.Kind}
		switch {
		case strings.HasPrefix(c.Expected, ApprovedPrefix):
			key.reason = strings.TrimPrefix(c.Expected, ApprovedPrefix)
			approved.add(key, object)
		case c.Expected != "" && c.Expected != compare.ReasonUnsetEmpty:
			key.reason = c.Expected
			contract.add(key, object)
		}
	}
	requests := "the API requests of " + r.Kind
	for _, group := range [][]compare.Alert{r.Alerts, r.Creates, r.Bridge} {
		for _, a := range group {
			for _, c := range a.Changes {
				add(requests, a.Namespace+"/"+a.Name, c)
			}
		}
	}
	for _, w := range r.SpecRewrites {
		for _, c := range w.Changes {
			c.Path = "spec." + c.Path
			add("the stored spec of "+w.Kind, w.Namespace+"/"+w.Name, c)
		}
	}
	for _, m := range r.MetadataChanges {
		for _, c := range m.Changes {
			c.Path = "metadata." + c.Path
			add("the metadata of "+m.Kind, m.Namespace+"/"+m.Name, c)
		}
	}
	for _, rc := range r.RemoteChanges {
		for _, c := range rc.Changes {
			add("the remote "+rc.Kind+" objects", rc.ID, c)
		}
	}

	lines := []string{fmt.Sprintf("## Operator %s -> %s", r.From, r.To)}
	if !r.Clean() {
		lines = append(lines, "", "> **Warning:** the dry run has unexpected findings. These notes list only the "+
			"expected changes; the dry-run report lists the rest.")
	}
	sections := 0
	section := func(title string, items []string) {
		if len(items) == 0 {
			return
		}
		sections++
		lines = append(lines, "", "### "+title, "")
		lines = append(lines, items...)
	}
	section("Behavior changes", approved.lines())
	section("API changes", contract.lines())
	var fixed []string
	for _, line := range r.fixedByReason() {
		fixed = append(fixed, "- "+strings.TrimSpace(line)+": the old version failed on them, and the new version syncs them")
	}
	section("Fixed", fixed)
	switch {
	case sections > 0:
	case r.Clean():
		lines = append(lines, "", fmt.Sprintf("No change for users: the API requests of every checked %s are the same.", r.Kind))
	default:
		lines = append(lines, "", "No expected change.")
	}
	var notChecked []string
	for _, k := range r.NotChecked {
		notChecked = append(notChecked, fmt.Sprintf("- %s (%d objects): the dry run does not compare their requests", k.Kind, k.Objects))
	}
	section("Not checked", notChecked)
	return strings.Join(lines, "\n") + "\n"
}
