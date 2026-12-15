package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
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

// The three kinds send the policy field disabled where the API reads enabled. A kind whose manifest
// is held back with manifest.skip has no manifest to show the negation, so this reads the line of
// each kind: removing the skip later must not give a logs manifest that maps enabled to disabled
// without negating it.
func TestTCOPoliciesKindsNegateEnabled(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"tcologspolicies", "tcotracespolicies", "tcorumpolicies"} {
		file, err := readOverrides(filepath.Join(operatorRootDir(t), "tools", "opgen", "kinds", kind, overrides.FileName))
		if err != nil || file == nil {
			t.Fatalf("%s: %v", kind, err)
		}
		got := file.Types["Policy"].Fields["enabled"]
		if got.Name != "disabled" || got.RequestAs != "disabled" || !got.Negate {
			t.Errorf("%s: the CR holds disabled, so the manifest must negate the read value: %+v", kind, got)
		}
	}
}

// The released CR has no targets. The API adds one spans target to every span policy and reads it
// back, so the manifest of traces says that the server owns the field: a renderer leaves the value
// out, and an export of a real policy is not refused. A RUM policy rejects targets, so a read never
// holds one, and its entry stays skipped.
func TestTCOTracesAndRumPoliciesHaveNoTargets(t *testing.T) {
	t.Parallel()
	for kind, want := range map[string]string{"TCOTracesPolicies": manifest.OmitComputed, "TCORumPolicies": manifest.OmitSkipped} {
		if got := entryOf(t, readKindManifest(t, kind), "policies[].targets"); got.Omit != want || got.AbsentWhenSet != nil {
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
