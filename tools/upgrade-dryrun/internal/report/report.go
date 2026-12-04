// Package report writes the result of a dry run as text or JSON.
//
// The report shows the values of changed fields, because a reader needs them to judge a change. A
// value can come from a private snapshot, so keep the report as private as the snapshot.
package report

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
)

// valueLimit is the longest value that the text report prints.
const valueLimit = 100

// Report is the result of a dry run.
type Report struct {
	From    string          `json:"from"`
	To      string          `json:"to"`
	Kind    string          `json:"kind"`
	Summary Summary         `json:"summary"`
	Alerts  []compare.Alert `json:"alerts"`
	// SpecRewrites are specs that the operator changed in the API server. They are findings
	// of their own: a phase can rewrite a spec and still send the same Update in both versions.
	SpecRewrites []compare.SpecRewrite `json:"specRewrites,omitempty"`
	// NormalizedSpecs are specs that changed only in a way after which the operator reads the
	// same value, such as a CRD default that the API server adds. No finding.
	NormalizedSpecs []compare.SpecRewrite `json:"normalizedSpecs,omitempty"`
	Rejected        []Rejected            `json:"rejected,omitempty"`
	Unsupported     []string              `json:"unsupported,omitempty"`
	// FailedReferences are referenced objects, such as webhooks, that the operator failed to
	// sync. The Alerts that refer to them fail too; this names the cause.
	FailedReferences []FailedReference `json:"failedReferences,omitempty"`
	// RemoteChanges are remote objects of any kind that the new version created, deleted, or
	// changed. The field changes of Alerts are in Alerts.
	RemoteChanges []compare.RemoteChange `json:"remoteChanges,omitempty"`
	// Bridge are the Alerts whose Update differs, or that have a problem, while the old operator
	// runs with the new CRDs: a Helm upgrade applies the CRDs first, and the old pod can stay leader
	// for some time. Same Alerts are left out.
	Bridge []compare.Alert `json:"bridge,omitempty"`
	// Creates are the Alerts whose Create differs: the old version creates each object in the first
	// cluster, and the new version creates the same objects in a fresh cluster. Same Alerts are
	// left out.
	Creates []compare.Alert `json:"creates,omitempty"`
	// MetadataChanges are objects whose finalizers, labels, or annotations the upgrade changed.
	MetadataChanges []compare.MetadataChange `json:"metadataChanges,omitempty"`
	// NotDeleted are objects that are still there after the new version deleted every CR: a CR
	// that keeps a finalizer, or a remote object that got no Delete.
	NotDeleted []NotDeleted `json:"notDeleted,omitempty"`
	// OperatorStops are phases in which the operator stopped by itself, such as on a panic.
	OperatorStops []OperatorStop `json:"operatorStops,omitempty"`
	// RBACDenials are calls of the operator that its ClusterRole does not allow.
	RBACDenials []RBACDenial `json:"rbacDenials,omitempty"`
	// CRDUpgradeRefused is why the API server refused the CRDs of the new version, such as a CRD
	// that drops a stored version. Helm fails, and no later step runs.
	CRDUpgradeRefused string `json:"crdUpgradeRefused,omitempty"`
	// CRDsRemoved are CRDs of the old version that the new version does not have, with the number
	// of objects of each. Helm deletes them, with every object of the kind.
	CRDsRemoved []string `json:"crdsRemoved,omitempty"`
	// Orphans are remote objects that no CR names in its status: a duplicate Create.
	Orphans []string `json:"orphans,omitempty"`
	// APIHostChange is a new host of the Coralogix API, such as "localhost -> api.localhost". An
	// egress allowlist or a proxy rule for the old host stops the operator.
	APIHostChange string `json:"apiHostChange,omitempty"`
	// Notes are differences that change no request, such as a new API base path. No finding.
	Notes []string `json:"notes,omitempty"`
}

// RBACDenial lists the calls that RBAC denied to a version in a phase, such as "list secrets".
type RBACDenial struct {
	Phase   string   `json:"phase"`
	Version string   `json:"version"`
	Calls   []string `json:"calls"`
}

// NotDeleted is a CR, or a remote object, that is still there after the delete phase.
type NotDeleted struct {
	Kind       string   `json:"kind"` // the CR kind, or the kind of the fake store for a remote object
	Namespace  string   `json:"namespace,omitempty"`
	Name       string   `json:"name,omitempty"`
	ID         string   `json:"id,omitempty"` // the remote id; set only for a remote object
	Finalizers []string `json:"finalizers,omitempty"`
}

// OperatorStop is an operator that stopped by itself during a phase.
type OperatorStop struct {
	Phase   string `json:"phase"`
	Version string `json:"version"`
	Reason  string `json:"reason"`
}

// FailedReference is a referenced object that is not synced at the end of a phase.
type FailedReference struct {
	Kind      string `json:"kind"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Phase     string `json:"phase"`
	State     string `json:"state"` // "failed" or "not handled"
	Reason    string `json:"reason,omitempty"`
}

// Summary counts the Alerts by status.
type Summary struct {
	Checked    int `json:"checked"`
	Same       int `json:"same"`
	Changed    int `json:"changed"`
	Failed     int `json:"failed"`
	NotHandled int `json:"notHandled"`
	NoWrite    int `json:"noWrite"`
	NotStable  int `json:"notStable"`
}

// Rejected is an object that the API server rejected when the tool loaded the snapshot.
type Rejected struct {
	Kind      string `json:"kind"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	// By is the version whose CRD rejected the object: the old one when the tool loaded the
	// snapshot, or the new one when the tool checked every stored object after the CRD upgrade.
	By string `json:"by"`
	// Reason is the validation message of the API server. It can hold a value of the snapshot.
	Reason string `json:"reason,omitempty"`
}

// New builds a report and counts the statuses.
func New(from, to, kind string, alerts []compare.Alert, rewrites []compare.SpecRewrite, rejected []Rejected,
	unsupported []string) *Report {
	r := &Report{From: from, To: to, Kind: kind, Alerts: alerts, Rejected: rejected, Unsupported: unsupported}
	for _, w := range rewrites {
		if len(w.Changes) > 0 {
			r.SpecRewrites = append(r.SpecRewrites, w)
		} else {
			r.NormalizedSpecs = append(r.NormalizedSpecs, w)
		}
	}
	for _, a := range alerts {
		r.Summary.Checked++
		switch a.Status {
		case compare.StatusSame:
			r.Summary.Same++
		case compare.StatusChanged:
			r.Summary.Changed++
		case compare.StatusFailed:
			r.Summary.Failed++
		case compare.StatusNotHandled:
			r.Summary.NotHandled++
		case compare.StatusNoWrite:
			r.Summary.NoWrite++
		case compare.StatusNotStable:
			r.Summary.NotStable++
		}
	}
	return r
}

// Clean tells whether every Alert sends the same Update and the run had no other finding.
func (r *Report) Clean() bool {
	return r.Summary.Same == r.Summary.Checked && len(r.SpecRewrites) == 0 && len(r.Rejected) == 0 &&
		len(r.Unsupported) == 0 && len(r.FailedReferences) == 0 && len(r.RemoteChanges) == 0 &&
		len(r.Bridge) == 0 && len(r.OperatorStops) == 0 && len(r.RBACDenials) == 0 && len(r.Creates) == 0 &&
		len(r.MetadataChanges) == 0 && len(r.NotDeleted) == 0 && r.CRDUpgradeRefused == "" && r.APIHostChange == "" &&
		len(r.CRDsRemoved) == 0 && len(r.Orphans) == 0
}

// JSON returns the report as indented JSON.
func (r *Report) JSON() ([]byte, error) {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode the report: %w", err)
	}
	return append(data, '\n'), nil
}

// Text returns the report for a reader.
//
//	Operator v2.0.3 -> v2.0.4
//
//	Alert  2 checked   1 same   1 changed   0 failed   0 not handled   0 no write   0 not stable
//
//	Changes by field:
//	  1 Alert   alertDefProperties.enabled   true -> false
//
//	CHANGED      Alert default/disabled   PUT /mgmt/openapi/3/alerts/alerts-general/v3
//	  alertDefProperties.enabled   true -> false
func (r *Report) Text() string {
	s := r.Summary
	lines := []string{
		fmt.Sprintf("Operator %s -> %s", r.From, r.To),
		"",
		fmt.Sprintf("%s  %d checked   %d same   %d changed   %d failed   %d not handled   %d no write   %d not stable",
			r.Kind, s.Checked, s.Same, s.Changed, s.Failed, s.NotHandled, s.NoWrite, s.NotStable),
	}
	if len(r.SpecRewrites) > 0 {
		lines = append(lines, fmt.Sprintf("%d spec rewrites by the operator", len(r.SpecRewrites)))
	}

	if groups := r.changesByField(); len(groups) > 0 {
		lines = append(lines, "", "Changes by field:")
		lines = append(lines, groups...)
	}

	var details []string
	if r.CRDUpgradeRefused != "" {
		details = append(details, "CRD UPGRADE REFUSED  the API server refuses the CRDs of "+r.To+
			"; Helm fails, and no later step ran\n  "+r.CRDUpgradeRefused)
	}
	for _, crd := range r.CRDsRemoved {
		details = append(details, "CRD REMOVED  "+crd+
			": Helm deletes the CRD and every object of its kind, and the operator deletes their remote objects")
	}
	for _, orphan := range r.Orphans {
		details = append(details, "ORPHAN       "+orphan+": no CR names it in its status (a duplicate Create)")
	}
	if r.APIHostChange != "" {
		details = append(details, "API HOST CHANGED  "+r.APIHostChange+
			": an egress allowlist or a proxy rule for the old host stops the operator")
	}
	details = append(details, r.alertLines(r.Alerts, "")...)
	details = append(details, r.alertLines(r.Bridge, "BRIDGE ")...)
	details = append(details, r.alertLines(r.Creates, "CREATE ")...)
	for _, m := range r.MetadataChanges {
		details = append(details, fmt.Sprintf("METADATA     %s %s/%s", m.Kind, m.Namespace, m.Name))
		for _, c := range m.Changes {
			details = append(details, "  metadata."+changeText(c))
		}
	}
	for _, n := range r.NotDeleted {
		if n.ID != "" {
			line := fmt.Sprintf("NOT DELETED  remote %s %s", n.Kind, n.ID)
			if n.Name != "" {
				line += " (" + n.Name + ")"
			}
			details = append(details, line+": no Delete reached the API")
			continue
		}
		details = append(details, fmt.Sprintf("NOT DELETED  %s %s/%s: the CR is still there, finalizers %v",
			n.Kind, n.Namespace, n.Name, n.Finalizers))
	}
	for _, d := range r.RBACDenials {
		details = append(details, fmt.Sprintf("RBAC DENIED  %s in phase %s: %s", d.Version, d.Phase, strings.Join(d.Calls, ", ")))
	}
	for _, stop := range r.OperatorStops {
		details = append(details, fmt.Sprintf("OPERATOR STOPPED  %s in phase %s (%s)", stop.Version, stop.Phase, stop.Reason))
	}
	for _, w := range r.SpecRewrites {
		details = append(details, fmt.Sprintf("SPEC REWRITTEN %s %s/%s (in phase %s, by %s)", w.Kind, w.Namespace, w.Name, w.Phase, w.Version))
		for _, c := range w.Changes {
			details = append(details, "  spec."+changeText(c))
		}
	}
	for _, x := range r.Rejected {
		line := fmt.Sprintf("REJECTED     %s %s/%s by the CRD of %s", x.Kind, x.Namespace, x.Name, x.By)
		if x.Reason != "" {
			line += "\n  " + x.Reason
		}
		details = append(details, line)
	}
	for _, f := range r.FailedReferences {
		line := fmt.Sprintf("REF %-9s %s %s/%s (in phase %s", strings.ToUpper(f.State), f.Kind, f.Namespace, f.Name, f.Phase)
		if f.Reason != "" {
			line += ", reason " + f.Reason
		}
		details = append(details, line+")")
	}
	for _, c := range r.RemoteChanges {
		line := fmt.Sprintf("REMOTE %-7s %s %s", strings.ToUpper(c.Status), c.Kind, c.ID)
		if c.Name != "" {
			line += fmt.Sprintf(" (%s)", c.Name)
		}
		details = append(details, line)
		for _, change := range c.Changes {
			details = append(details, "  "+changeText(change))
		}
	}
	for _, endpoint := range r.Unsupported {
		details = append(details, "UNSUPPORTED  "+endpoint+" (the fake does not answer it)")
	}
	if len(details) > 0 {
		lines = append(lines, "")
		lines = append(lines, details...)
	}
	if normalized := r.normalizedByField(); len(normalized) > 0 {
		lines = append(lines, "", "Normalized spec fields (the operator reads the same value; no finding):")
		lines = append(lines, normalized...)
	}
	for _, note := range r.Notes {
		lines = append(lines, "", "NOTE  "+note)
	}
	return strings.Join(lines, "\n") + "\n"
}

// alertLines are the lines of the Alerts that are not the same, with a prefix before each status.
func (r *Report) alertLines(alerts []compare.Alert, prefix string) []string {
	var lines []string
	for _, a := range alerts {
		name := fmt.Sprintf("%s %s/%s", r.Kind, a.Namespace, a.Name)
		switch a.Status {
		case compare.StatusSame:
			continue
		case compare.StatusChanged:
			lines = append(lines, fmt.Sprintf("%-12s %s   %s", prefix+"CHANGED", name, a.Request))
			for _, c := range a.Changes {
				lines = append(lines, "  "+changeText(c))
			}
		default:
			line := fmt.Sprintf("%-12s %s (in phase %s", prefix+strings.ToUpper(a.Status), name, a.Phase)
			if a.Reason != "" {
				line += ", reason " + a.Reason
			}
			lines = append(lines, line+")")
		}
	}
	return lines
}

// normalizedByField groups the normalized spec changes of every spec, with the phase.
func (r *Report) normalizedByField() []string {
	counts := map[string]int{}
	for _, w := range append(append([]compare.SpecRewrite(nil), r.SpecRewrites...), r.NormalizedSpecs...) {
		seen := map[string]bool{}
		for _, c := range w.Normalized {
			text := w.Kind + " in phase " + w.Phase + "   spec." + changeText(c)
			if !seen[text] {
				seen[text] = true
				counts[text]++
			}
		}
	}
	return countLines(counts, "spec")
}

// changesByField groups equal changes and counts the Alerts of each, most first.
func (r *Report) changesByField() []string {
	counts := map[string]int{}
	for _, a := range r.Alerts {
		seen := map[string]bool{}
		for _, c := range a.Changes {
			text := changeText(c)
			if !seen[text] {
				seen[text] = true
				counts[text]++
			}
		}
	}
	return countLines(counts, r.Kind)
}

// countLines writes each text with its count, most first.
func countLines(counts map[string]int, kind string) []string {
	texts := make([]string, 0, len(counts))
	for text := range counts {
		texts = append(texts, text)
	}
	sort.Slice(texts, func(i, j int) bool {
		if counts[texts[i]] != counts[texts[j]] {
			return counts[texts[i]] > counts[texts[j]]
		}
		return texts[i] < texts[j]
	})
	out := make([]string, 0, len(texts))
	for _, text := range texts {
		noun := kind
		if counts[text] != 1 {
			noun += "s"
		}
		out = append(out, fmt.Sprintf("  %d %-7s %s", counts[text], noun, text))
	}
	return out
}

func changeText(c compare.Change) string {
	if c.Kind == compare.KindOrder {
		return c.Path + "   order changed"
	}
	return fmt.Sprintf("%s   %s -> %s", c.Path, compare.Format(c.Before, valueLimit), compare.Format(c.After, valueLimit))
}
