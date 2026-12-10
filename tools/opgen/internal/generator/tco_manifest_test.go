package generator

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
)

func readKindManifest(t *testing.T, kind string) *manifest.Manifest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(operatorRootDir(t), manifestPath(kind)))
	if err != nil {
		t.Fatalf("%s has no manifest: %v", kind, err)
	}
	m, err := manifest.Read(data)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// The TCO policies kinds show the API in a shape of their own, and a renderer that writes them from
// API data needs each of these facts: the three files hold the component of one API (a list of every
// policy of the team), so the manifest also holds the facts that rebuild the model of that
// resource. The request that each CR sends is frozen by the tests of the API package.
func TestTCOPoliciesManifests(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		kind, source, write, rules string
	}{
		{"TCOLogsPolicies", "SOURCE_TYPE_LOGS", "PoliciesService_AtomicOverwriteLogPolicies", "logRules"},
		{"TCOTracesPolicies", "SOURCE_TYPE_SPANS", "PoliciesService_AtomicOverwriteSpanPolicies", "spanRules"},
		{"TCORumPolicies", "SOURCE_TYPE_RUM", "PoliciesService_AtomicOverwriteRumPolicies", "rumRules"},
	} {
		t.Run(c.kind, func(t *testing.T) {
			m := readKindManifest(t, c.kind)
			if m.FormatVersion != 2 || m.Component != "GetCompanyPoliciesResponse" {
				t.Fatalf("version %d, component %s", m.FormatVersion, m.Component)
			}
			api := m.API
			if api == nil || api.Overwrite == nil || api.Overwrite.GetQuery["source_type"] != c.source ||
				api.Operations == nil || api.Operations.Update != c.write || api.Operations.Create != c.write || api.Operations.Delete != c.write ||
				api.RequestWrappers["Policy"] != "policy" || api.RequestNames["Policy.enabled"] != "disabled" ||
				len(api.RequestNegated) != 1 || api.RequestNegated[0] != "Policy.enabled" || len(api.Unwrap) != 1 || api.Unwrap[0] != "ArchiveRetention" {
				t.Fatalf("the api block: %+v", api)
			}
			if got := entryOf(t, m, "policies[].enabled"); got.Target != "policies[].disabled" || !got.Negate {
				t.Errorf("a policy is disabled in the CR where the API says enabled: %+v", got)
			}
			if got := entryOf(t, m, "policies[].applicationRule.name"); got.Target != "policies[].applications.names" || got.JoinedBy != "," || got.Collection != manifest.CollectionList {
				t.Errorf("the application names are one API string: %+v", got)
			}
			if got := entryOf(t, m, "policies[].subsystemRule.name"); got.Target != "policies[].subsystems.names" || got.JoinedBy != "," {
				t.Errorf("the subsystem names are one API string: %+v", got)
			}
			if got := entryOf(t, m, "policies[].applicationRule.ruleTypeId"); got.Enum["RULE_TYPE_ID_START_WITH"] == nil || *got.Enum["RULE_TYPE_ID_START_WITH"] != "start_with" {
				t.Errorf("the CR spells starts with start_with: %+v", got.Enum)
			}
			if got := entryOf(t, m, "policies[].archiveRetention.id"); got.Target != "policies[].archiveRetention.backendRef.id" {
				t.Errorf("the retention id is in backendRef: %+v", got)
			}
			if got := entryOf(t, m, "policies[]."+c.rules); !got.Inline {
				t.Errorf("the rules object has no place of its own in the CR: %+v", got)
			}
			if got := entryOf(t, m, "policies[]."+c.rules+".dpxlExpression"); got.Target != "policies[].dpxlExpression" {
				t.Errorf("the expression is a field of the policy: %+v", got)
			}
			if got := entryOf(t, m, "policies[].id"); got.Omit != manifest.OmitComputed {
				t.Errorf("the id is the server's: %+v", got)
			}
			// The rules of the other source types are not this kind's: the server owns them here.
			for _, other := range []string{"logRules", "spanRules", "rumRules"} {
				if other == c.rules {
					continue
				}
				if got := entryOf(t, m, "policies[]."+other); got.Omit != manifest.OmitComputed {
					t.Errorf("%s: %+v", other, got)
				}
			}
		})
	}
}

func TestTCOLogsPoliciesManifestKeepsItsTargets(t *testing.T) {
	t.Parallel()
	m := readKindManifest(t, "TCOLogsPolicies")
	if got := entryOf(t, m, "policies[].targets"); got.Target != "policies[].targets" || got.Collection != manifest.CollectionList {
		t.Errorf("a logs policy can route to targets: %+v", got)
	}
	// The service adds a target of its own to a policy that has a priority or an override. A read
	// of the targets is then not what the user wrote, so a renderer reads them as missing.
	if got := entryOf(t, m, "policies[].targets"); !slices.Equal(got.AbsentWhenSet, []string{"policies[].priority", "policies[].priorityOverride"}) {
		t.Errorf("targets are missing when the policy has a priority or an override: %+v", got)
	}
	if got := entryOf(t, m, "policies[].targets[].archiveRetention.id"); got.Target != "policies[].targets[].archiveRetention.backendRef.id" {
		t.Errorf("a target holds its own retention: %+v", got)
	}
	tier := entryOf(t, m, "policies[].priorityOverride.quotaBased.usageTiers[].dailyQuotaPercentage")
	if tier.Number != manifest.NumberFloat64 || !tier.Quoted {
		t.Errorf("a tier percentage is a quoted decimal in the CR: %+v", tier)
	}
	if got := entryOf(t, m, "policies[].logRules.severities"); got.Target != "policies[].severities" || got.Collection != manifest.CollectionList {
		t.Errorf("the severities: %+v", got)
	}
}

func TestTCOTracesAndRumPoliciesHaveNoTargets(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"TCOTracesPolicies", "TCORumPolicies"} {
		if got := entryOf(t, readKindManifest(t, kind), "policies[].targets"); got.Omit != manifest.OmitSkipped || got.AbsentWhenSet != nil {
			t.Errorf("%s: the released CR has no targets: %+v", kind, got)
		}
	}
	traces := readKindManifest(t, "TCOTracesPolicies")
	if got := entryOf(t, traces, "policies[].spanRules.tagRules[].tagValue"); got.Target != "policies[].tags[].values" || got.JoinedBy != "," {
		t.Errorf("the values of a tag rule are one API string: %+v", got)
	}
	if got := entryOf(t, traces, "policies[].spanRules.tagRules"); got.Target != "policies[].tags" || got.Collection != manifest.CollectionList {
		t.Errorf("the CR shows the tag rules as a list: %+v", got)
	}
}
