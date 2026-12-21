package generator

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/coralogix/coralogix-management-sdk/iac/manifest"
	"go.yaml.in/yaml/v4"
)

// filterContract gives ThingItem a read-only flag, such as a rule that the service owns.
func filterContract(t *testing.T) (func(string) string, func(string) string) {
	editAPI := func(s string) string {
		return replaceOnce(t, s, "        weight: {type: integer, format: int32, minimum: 1}\n    PatchThing:",
			"        weight: {type: integer, format: int32, minimum: 1}\n        managed: {type: boolean, readOnly: true}\n    PatchThing:")
	}
	editSDK := func(s string) string {
		return replaceOnce(t, s, "type ThingItem struct {\n", "type ThingItem struct {\n\tManaged *bool `json:\"managed,omitempty\"`\n")
	}
	return editAPI, editSDK
}

func readManifest(t *testing.T, root, kind string) *manifest.Manifest {
	t.Helper()
	m, err := manifest.Read([]byte(readGenerated(t, root, manifestPath(kind))))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func entryOf(t *testing.T, m *manifest.Manifest, path string) manifest.Field {
	t.Helper()
	i := slices.IndexFunc(m.Fields, func(f manifest.Field) bool { return f.Path == path })
	if i < 0 {
		t.Fatalf("the manifest has no entry for %s", path)
	}
	return m.Fields[i]
}

// A dropItemWhen line states that the item that holds a read-only field is not configuration. The
// manifest says so with a filter entry. Without the line the field is only computed.
func TestManifestFilterComesFromTheLine(t *testing.T) {
	t.Parallel()
	editAPI, editSDK := filterContract(t)
	root, input := skipRoot(t, editAPI, editSDK)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	if got := entryOf(t, readManifest(t, root, "Thing"), "items[].managed"); got.Omit != manifest.OmitComputed || got.DropItemWhen != nil {
		t.Fatalf("without a line the field is computed, got %+v", got)
	}

	root, input = skipRoot(t, editAPI, editSDK)
	writeThingOverrides(t, root, "types:\n  ThingItem:\n    fields:\n      managed: {dropItemWhen: true}\n")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	got := entryOf(t, readManifest(t, root, "Thing"), "items[].managed")
	if got.Omit != manifest.OmitFilter || string(got.DropItemWhen) != "true" {
		t.Fatalf("want a filter on true, got %+v", got)
	}
}

// A dropItemWhen line on a field that the CR holds cannot drop an item: the CR sets the value.
func TestManifestFilterLineNeedsAFieldThatTheCRLeavesOut(t *testing.T) {
	t.Parallel()
	root, input := skipRoot(t, nil, nil)
	writeThingOverrides(t, root, "types:\n  ThingItem:\n    fields:\n      weight: {dropItemWhen: 3}\n")
	err := generateFromInput(input, root, root)
	if err == nil || !strings.Contains(err.Error(), "dropItemWhen") {
		t.Fatalf("want an error about dropItemWhen, got %v", err)
	}
}

func TestManifestFilterLineSetsNoOtherKey(t *testing.T) {
	t.Parallel()
	editAPI, editSDK := filterContract(t)
	root, input := skipRoot(t, editAPI, editSDK)
	writeThingOverrides(t, root, "types:\n  ThingItem:\n    fields:\n      managed: {dropItemWhen: true, skip: true}\n")
	if err := generateFromInput(input, root, root); err == nil || !strings.Contains(err.Error(), "another key") {
		t.Fatalf("want an error about the other key, got %v", err)
	}
}

// The generator owns every JSON file of the manifests directory, and no Go file. A kind that is no
// longer listed loses its manifest.
func TestPublishRemovesManifestsOfRemovedKinds(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, manifestPath("Thing"))); err != nil {
		t.Fatalf("the kind has no manifest: %v", err)
	}
	handwritten := filepath.Join(root, manifestsDir, "manifests.go")
	if err := os.WriteFile(handwritten, []byte("package manifests\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, kindsFile), []byte("kinds:\n  - {kind: PatchThing, resource: PatchThing}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"thing", "refthing", "bodyidthing", "wrappedthing", "hookthing", "hookdeletething", "thingpolicies", "thingtags", "contentthing", "maskthing", "itemthing", "settingthing", "batchthing", "listthing", "keything", "armthing", "secretthing", "ownpaththing", "disablething", "queryidthing", "bulkthing", "memberthing", "validatething", "bodyflagthing", "querykeything", "mixedthing", "querypatchthing"} {
		if err := os.RemoveAll(filepath.Join(root, kindsDir, dir)); err != nil {
			t.Fatal(err)
		}
	}
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, manifestPath("Thing"))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the manifest of the removed kind is still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, manifestPath("PatchThing"))); err != nil {
		t.Errorf("the listed kind lost its manifest: %v", err)
	}
	if _, err := os.Stat(handwritten); err != nil {
		t.Errorf("the handwritten Go file is gone: %v", err)
	}
}

// A kind that the format cannot hold gets no manifest, and the run still succeeds. A manifest of an
// earlier run goes away, so no stale manifest describes the old shape.
func TestKindWithAShapeThatTheFormatCannotHoldGetsNoManifest(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"RefThing", "ContentThing", "KeyThing", "QueryIDThing"} {
		if _, err := os.Stat(filepath.Join(root, manifestPath(kind))); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s has a manifest: %v", kind, err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, manifestPath("RefThing")), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, manifestPath("RefThing"))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a stale manifest of a kind without one is still there: %v", err)
	}
}

// operatorRootDir is the root of the operator module: this package is tools/opgen/internal/generator.
func operatorRootDir(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// A node of the CRD schema, as far as the self-check reads it.
type crdSchema struct {
	Type       string               `yaml:"type"`
	Properties map[string]crdSchema `yaml:"properties"`
	Items      *crdSchema           `yaml:"items"`
	AddProps   *crdSchema           `yaml:"additionalProperties"`
	Enum       []string             `yaml:"enum"`
}

type crdFile struct {
	Spec struct {
		Versions []struct {
			Name   string `yaml:"name"`
			Schema struct {
				OpenAPIV3Schema crdSchema `yaml:"openAPIV3Schema"` //nolint:tagliatelle // the key of a CRD
			} `yaml:"schema"`
		} `yaml:"versions"`
	} `yaml:"spec"`
}

// find follows a manifest target path below the spec of the CRD. It returns nil when a step is missing.
func (s crdSchema) find(path string) (*crdSchema, error) {
	segments, err := manifest.ParsePath(path)
	if err != nil {
		return nil, err
	}
	node := &s
	for _, seg := range segments {
		next, ok := node.Properties[seg.Name]
		if !ok {
			return nil, nil
		}
		node = &next
		switch seg.Elem {
		case manifest.ElemNone:
		case manifest.ElemItem:
			if node.Items == nil {
				return nil, nil
			}
			node = node.Items
		case manifest.ElemValue:
			if node.AddProps == nil {
				return nil, nil
			}
			node = node.AddProps
		}
	}
	return node, nil
}

// The manifests are generated from the same data as the CRDs, but a second reader checks the result:
// every target path of a manifest is a field of the CRD of its kind, and every enum spelling that a
// manifest shows is a value that the CRD accepts.
func TestManifestsMatchTheCRDs(t *testing.T) {
	t.Parallel()
	root := operatorRootDir(t)
	files, err := filepath.Glob(filepath.Join(root, manifestsDir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("the repository has no manifest")
	}
	for _, file := range files {
		kind := strings.TrimSuffix(filepath.Base(file), ".json")
		t.Run(kind, func(t *testing.T) {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			m, err := manifest.Read(data)
			if err != nil {
				t.Fatal(err)
			}
			if m.Target.Type != manifest.TargetObject || m.Target.Kind != kind || m.Target.APIVersion != apiGroupVersion {
				t.Fatalf("the target is %+v", m.Target)
			}
			crdData, err := os.ReadFile(filepath.Join(root, "config", "crd", "bases", "coralogix.com_"+plural(kind)+".yaml"))
			if err != nil {
				t.Fatal(err)
			}
			var crd crdFile
			if err := yaml.Unmarshal(crdData, &crd); err != nil {
				t.Fatal(err)
			}
			var spec crdSchema
			for _, version := range crd.Spec.Versions {
				if version.Name == strings.TrimPrefix(apiGroupVersion, "coralogix.com/") {
					spec = version.Schema.OpenAPIV3Schema.Properties["spec"]
				}
			}
			for _, entry := range m.Fields {
				if entry.Target == "" {
					continue
				}
				node, err := spec.find(entry.Target)
				if err != nil || node == nil {
					t.Errorf("%s: the CRD has no field %s below spec (%v)", entry.Path, entry.Target, err)
					continue
				}
				for api, spelling := range entry.Enum {
					if spelling != nil && !slices.Contains(enumOf(node), *spelling) {
						t.Errorf("%s: the manifest shows %s as %q, which the CRD does not accept", entry.Path, api, *spelling)
					}
				}
				if entry.Secret != nil {
					if ref, err := spec.find(entry.Secret.Target); err != nil || ref == nil {
						t.Errorf("%s: the CRD has no secret field %s (%v)", entry.Path, entry.Secret.Target, err)
					}
				}
			}
		})
	}
}

// enumOf returns the enum of a field, or of the items of a list of enum values.
func enumOf(node *crdSchema) []string {
	if node.Items != nil {
		return node.Items.Enum
	}
	if node.AddProps != nil {
		return node.AddProps.Enum
	}
	return node.Enum
}

// QuotaAllocationRuleSet is the first kind that a renderer uses. Its manifest holds the decisions
// that the format takes from the generator: an enum alias shows as the value that it sends, a number
// is a quoted decimal, and a rule that Coralogix owns is not configuration.
func TestQuotaAllocationRuleSetManifest(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join(operatorRootDir(t), manifestPath("QuotaAllocationRuleSet")))
	if err != nil {
		t.Fatal(err)
	}
	m, err := manifest.Read(data)
	if err != nil {
		t.Fatal(err)
	}
	kind := entryOf(t, m, "rules[].allocationType")
	for api, want := range map[string]string{
		"QUOTA_ALLOCATION_TYPE_UNSPECIFIED":  "percentage", // the alias of the spelling "unspecified"
		"QUOTA_ALLOCATION_TYPE_PERCENTAGE":   "percentage",
		"QUOTA_ALLOCATION_TYPE_LOCKED_UNITS": "lockedUnits",
	} {
		if got := kind.Enum[api]; got == nil || *got != want {
			t.Errorf("%s: want %q, got %v", api, want, got)
		}
	}
	if got := entryOf(t, m, "rules[].allocation"); got.Number != manifest.NumberFloat32 || !got.Quoted || got.Absent != manifest.AbsentZero {
		t.Errorf("allocation: %+v", got)
	}
	if got := entryOf(t, m, "rules[].cxManaged"); got.Omit != manifest.OmitFilter || string(got.DropItemWhen) != "true" {
		t.Errorf("cxManaged: %+v", got)
	}
	if got := entryOf(t, m, "rules"); got.Collection != manifest.CollectionList || got.Absent != manifest.AbsentZero {
		t.Errorf("rules: %+v", got)
	}
	if got := entryOf(t, m, "id"); got.Omit != manifest.OmitIdentity {
		t.Errorf("id: %+v", got)
	}
}
