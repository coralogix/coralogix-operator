package main

import (
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/build"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/compare"
)

// TestExistingRewrites: only a rewrite by the old version in its own phases, before the upgrade,
// is one that the clusters have already.
func TestExistingRewrites(t *testing.T) {
	d := &dryRun{oldVersion: &build.Version{Ref: "v1"}, newVersion: &build.Version{Ref: "v2"}}
	rewrites := []compare.SpecRewrite{
		{Name: "create", Phase: phaseCreate, Version: "v1"},
		{Name: "before", Phase: phaseBefore, Version: "v1"},
		{Name: "repeat", Phase: phaseRepeat, Version: "v1"},
		{Name: "bridge", Phase: phaseBridge, Version: "v1"},
		{Name: "after", Phase: phaseAfter, Version: "v2"},
		{Name: "crds", Phase: phaseCRDs, Version: "the CRDs of v2"},
		{Name: "fresh", Phase: stageLabel(&stage{name: stageFresh}, phaseCreate), Version: "v2"},
	}
	findings, existing := d.existingRewrites(rewrites)
	names := func(list []compare.SpecRewrite) (out []string) {
		for _, w := range list {
			out = append(out, w.Name)
		}
		return out
	}
	if got := names(existing); len(got) != 3 || got[0] != "create" || got[2] != "repeat" {
		t.Errorf("existing: %v", got)
	}
	if got := names(findings); len(got) != 4 {
		t.Errorf("findings: %v", got)
	}
}
