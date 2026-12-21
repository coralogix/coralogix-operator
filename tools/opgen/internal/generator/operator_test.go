package generator

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/coralogix/coralogix-management-sdk/iac/source"
)

// The synthetic kinds, generated into a copy of the operator, compile with the real operator code
// and pass controller-gen (make generate manifests). The CRDs that controller-gen writes are the
// golden CRDs that the envtest test of the operator installs. The validate-only check of ValidateThing
// runs there against a fake API.
//
// The test needs controller-gen (make controller-gen, or CONTROLLER_GEN) and the modules of the
// operator in the module cache. It is skipped in short mode.
func TestGeneratedKindsBuildInTheOperator(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds the operator")
	}
	root, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	controllerGen := os.Getenv("CONTROLLER_GEN")
	if controllerGen == "" {
		controllerGen = filepath.Join(root, "bin", "controller-gen")
	}
	if _, err := os.Stat(controllerGen); err != nil {
		t.Skipf("controller-gen not found at %s; run make controller-gen in the operator root", controllerGen)
	}
	pinned, err := source.Resolve(root)
	if err != nil {
		t.Fatal(err)
	}
	sandbox, sdk := t.TempDir(), t.TempDir()
	for _, path := range []string{"go.mod", "go.sum", "PROJECT", "hack", "api", "internal", "cmd", "tests",
		"config/crd/kustomization.yaml", "charts/coralogix-operator/templates/cluster_role.yaml",
		"charts/coralogix-operator/templates/validation_webhook.yaml"} {
		if err := copyPath(filepath.Join(root, path), filepath.Join(sandbox, path)); err != nil {
			t.Fatal(err)
		}
	}
	// The run generates the real kinds of the operator next to the synthetic ones, as make codegen
	// does, so it keeps the generated files of the real kinds.
	for _, dir := range []string{filepath.Join(root, toolDir), filepath.Join("testdata", "root", toolDir)} {
		if err := copyTree(filepath.Join(dir, "kinds"), filepath.Join(sandbox, kindsDir)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
	}
	writeKinds(t, filepath.Join(sandbox, kindsFile), filepath.Join(root, kindsFile), filepath.Join("testdata", "root", kindsFile), filepath.Join("testdata", "beta", "kinds.yaml"))
	overlaySDK(t, pinned.SDKDir, sdk)
	// The handwritten hooks of the synthetic kinds with hooks. The generator never writes them.
	for _, name := range []string{"hookthing_hooks.go", "hookdeletething_hooks.go", "contentthing_hooks.go", "disablething_hooks.go", "bulkthing_hooks.go", "validatething_hooks.go", "validatething_check_test.go", "requestfields_check_test.go"} {
		if err := copyPath(filepath.Join("testdata", "hooks", name), filepath.Join(sandbox, controllerDir, name)); err != nil {
			t.Fatal(err)
		}
	}
	// The handwritten type of the spec key of ContentThing.
	if err := copyPath(filepath.Join("testdata", "handwritten", "contentthing_place.go"), filepath.Join(sandbox, "api", "coralogix", "v1alpha1", "contentthing_place.go")); err != nil {
		t.Fatal(err)
	}
	goMod := filepath.Join(sandbox, "go.mod")
	appendFile(t, goMod, fmt.Sprintf("\nreplace %s => %s\n", source.SDKModule, sdk))

	openAPI := mergeOpenAPI(t, pinned.OpenAPI, filepath.Join("testdata", "openapi.yaml"))
	input := source.Input{ModuleRoot: sandbox, Module: operatorModule, SDKDir: sdk, SDKModule: source.SDKModule, OpenAPI: openAPI}
	if err := generateFromInput(input, sandbox, sandbox); err != nil {
		t.Fatal(err)
	}
	run(t, sandbox, controllerGen, `object:headerFile=hack/boilerplate.go.txt`, `paths=./...`)
	run(t, sandbox, controllerGen, `rbac:roleName=manager-role`, `crd`, `paths=./...`, `output:crd:artifacts:config=config/crd/bases`)
	run(t, sandbox, "go", "build", "./...")
	run(t, sandbox, "go", "vet", "./api/...", "./internal/controller/...", "./internal/utils/...", "./cmd/...", "./tests/e2e/")
	// The validate-only check of ValidateThing against a fake API (testdata/hooks/validatething_check_test.go).
	// The request-level fields of BodyFlagThing and QueryKeyThing against a fake API
	// (testdata/hooks/requestfields_check_test.go).
	run(t, sandbox, "go", "test", "-count=1", "-run", "^(TestValidateThing|TestBodyFlagThing|TestQueryKeyThing)", "./internal/controller/coralogix/v1alpha1/")

	golden := filepath.Join("testdata", "crd")
	for _, name := range []string{"coralogix.com_things.yaml", "coralogix.com_patchthings.yaml", "coralogix.com_refthings.yaml", "coralogix.com_bodyidthings.yaml", "coralogix.com_wrappedthings.yaml", "coralogix.com_hookthings.yaml", "coralogix.com_hookdeletethings.yaml", "coralogix.com_thingpolicies.yaml", "coralogix.com_thingtags.yaml", "coralogix.com_contentthings.yaml", "coralogix.com_maskthings.yaml", "coralogix.com_itemthings.yaml", "coralogix.com_settingthings.yaml", "coralogix.com_batchthings.yaml", "coralogix.com_listthings.yaml", "coralogix.com_keythings.yaml", "coralogix.com_armthings.yaml", "coralogix.com_secretthings.yaml", "coralogix.com_ownpaththings.yaml", "coralogix.com_betathings.yaml", "coralogix.com_disablethings.yaml", "coralogix.com_queryidthings.yaml", "coralogix.com_bulkthings.yaml", "coralogix.com_memberthings.yaml", "coralogix.com_validatethings.yaml", "coralogix.com_bodyflagthings.yaml", "coralogix.com_querykeythings.yaml", "coralogix.com_querypatchthings.yaml", "coralogix.com_mixedthings.yaml"} {
		got, err := os.ReadFile(filepath.Join(sandbox, "config", "crd", "bases", name))
		if err != nil {
			t.Fatal(err)
		}
		if *updateGolden {
			if err := os.MkdirAll(golden, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(golden, name), got, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(filepath.Join(golden, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(want, got) {
			t.Errorf("golden CRD %s differs; run go test ./internal/generator -run TestGeneratedKindsBuildInTheOperator -update:\n%s", name, firstDifference(string(want), string(got)))
		}
	}
	role, err := os.ReadFile(filepath.Join(sandbox, "config", "rbac", "role.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, resource := range []string{"things", "things/finalizers", "things/status", "patchthings"} {
		if !bytes.Contains(role, []byte("- "+resource+"\n")) {
			t.Errorf("the role that controller-gen writes has no %s", resource)
		}
	}
}

// writeKinds writes the kinds of every listed kinds file to path.
func writeKinds(t *testing.T, path string, files ...string) {
	t.Helper()
	var all kindList
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var list kindList
		if err := yaml.Unmarshal(data, &list); err != nil {
			t.Fatal(err)
		}
		all.Kinds = append(all.Kinds, list.Kinds...)
	}
	data, err := yaml.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// mergeOpenAPI adds the paths and the component schemas of the synthetic contract to the OpenAPI
// of the pinned SDK. It keeps the order of every key, as the order of oneOf arms is output.
func mergeOpenAPI(t *testing.T, pinned []byte, synthetic string) []byte {
	t.Helper()
	extra, err := os.ReadFile(synthetic)
	if err != nil {
		t.Fatal(err)
	}
	var base, add yaml.Node
	if err := yaml.Unmarshal(pinned, &base); err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(extra, &add); err != nil {
		t.Fatal(err)
	}
	for _, path := range [][]string{{"paths"}, {"components", "schemas"}} {
		into, from := mappingAt(t, base.Content[0], path), mappingAt(t, add.Content[0], path)
		into.Content = append(into.Content, from.Content...)
	}
	data, err := yaml.Marshal(&base)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// mappingAt returns the mapping node at the key path.
func mappingAt(t *testing.T, n *yaml.Node, path []string) *yaml.Node {
	t.Helper()
	for _, key := range path {
		found := false
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == key {
				n, found = n.Content[i+1], true
				break
			}
		}
		if !found || n.Kind != yaml.MappingNode {
			t.Fatalf("the OpenAPI has no mapping %v", path)
		}
	}
	return n
}

// overlaySDK builds a copy of the pinned SDK at dir from symbolic links, with the stand-in packages of
// the synthetic contracts and their client set accessors added.
func overlaySDK(t *testing.T, pinned, dir string) {
	t.Helper()
	linkExcept(t, pinned, dir, "go")
	linkExcept(t, filepath.Join(pinned, "go"), filepath.Join(dir, "go"), "openapi")
	openapi := filepath.Join("go", "openapi")
	linkExcept(t, filepath.Join(pinned, openapi), filepath.Join(dir, openapi), "gen", "cxsdk")
	linkExcept(t, filepath.Join(pinned, openapi, "gen"), filepath.Join(dir, openapi, "gen"))
	linkExcept(t, filepath.Join(pinned, openapi, "cxsdk"), filepath.Join(dir, openapi, "cxsdk"))
	for _, pkg := range []string{"things_service", "patch_things_service", "ref_things_service", "body_id_things_service", "wrapped_things_service", "hook_things_service", "hook_delete_things_service", "thing_policies_service", "thing_tags_service", "content_things_service", "mask_things_service", "item_things_service", "setting_things_service", "batch_things_service", "list_things_service", "key_things_service", "arm_things_service", "secret_things_service", "own_path_things_service", "disable_things_service", "query_id_things_service", "bulk_things_service", "member_things_service", "validate_things_service", "body_flag_things_service", "query_key_things_service", "query_patch_things_service", "mixed_things_service"} {
		if err := copyTree(filepath.Join("testdata", "sdk", openapi, "gen", pkg), filepath.Join(dir, openapi, "gen", pkg)); err != nil {
			t.Fatal(err)
		}
	}
	// The decoder of the content of ContentThing.
	if err := copyTree(filepath.Join("testdata", "sdk", openapi, "contentthingjson"), filepath.Join(dir, openapi, "contentthingjson")); err != nil {
		t.Fatal(err)
	}
	accessors := `package cxsdk

import (
	armthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/arm_things_service"
	disablethings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/disable_things_service"
	ownpaththings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/own_path_things_service"
	queryidthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/query_id_things_service"
	querykeythings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/query_key_things_service"
	querypatchthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/query_patch_things_service"
	batchthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/batch_things_service"
	bulkthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/bulk_things_service"
	listthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/list_things_service"
	memberthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/member_things_service"
	mixedthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/mixed_things_service"
	bodyflagthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/body_flag_things_service"
	bodyidthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/body_id_things_service"
	contentthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/content_things_service"
	hookdeletethings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/hook_delete_things_service"
	hookthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/hook_things_service"
	itemthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/item_things_service"
	keythings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/key_things_service"
	maskthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/mask_things_service"
	patchthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/patch_things_service"
	refthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/ref_things_service"
	settingthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/setting_things_service"
	secretthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/secret_things_service"
	thingpolicies "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/thing_policies_service"
	thingtags "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/thing_tags_service"
	things "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/things_service"
	validatethings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/validate_things_service"
	wrappedthings "github.com/coralogix/coralogix-management-sdk/go/openapi/gen/wrapped_things_service"
)

func (c *ClientSet) Things() *things.ThingsServiceAPIService { return things.NewThingsServiceAPIService() }

func (c *ClientSet) ArmThings() *armthings.ArmThingsServiceAPIService {
	return armthings.NewArmThingsServiceAPIService()
}

func (c *ClientSet) PatchThings() *patchthings.PatchThingsServiceAPIService {
	return patchthings.NewPatchThingsServiceAPIService()
}

func (c *ClientSet) ValidateThings() *validatethings.ValidateThingsServiceAPIService {
	return validatethings.NewValidateThingsServiceAPIService()
}

func (c *ClientSet) BodyFlagThings() *bodyflagthings.BodyFlagThingsServiceAPIService {
	return bodyflagthings.NewBodyFlagThingsServiceAPIService()
}

func (c *ClientSet) QueryKeyThings() *querykeythings.QueryKeyThingsServiceAPIService {
	return querykeythings.NewQueryKeyThingsServiceAPIService()
}

func (c *ClientSet) QueryPatchThings() *querypatchthings.QueryPatchThingsServiceAPIService {
	return querypatchthings.NewQueryPatchThingsServiceAPIService()
}

func (c *ClientSet) ItemThings() *itemthings.ItemThingsServiceAPIService {
	return itemthings.NewItemThingsServiceAPIService()
}

func (c *ClientSet) MaskThings() *maskthings.MaskThingsServiceAPIService {
	return maskthings.NewMaskThingsServiceAPIService()
}

func (c *ClientSet) RefThings() *refthings.RefThingsServiceAPIService {
	return refthings.NewRefThingsServiceAPIService()
}

func (c *ClientSet) SettingThings() *settingthings.SettingThingsServiceAPIService {
	return settingthings.NewSettingThingsServiceAPIService()
}

func (c *ClientSet) OwnPathThings() *ownpaththings.OwnPathThingsServiceAPIService {
	return ownpaththings.NewOwnPathThingsServiceAPIService()
}

func (c *ClientSet) QueryIdThings() *queryidthings.QueryIdThingsServiceAPIService {
	return queryidthings.NewQueryIdThingsServiceAPIService()
}

func (c *ClientSet) DisableThings() *disablethings.DisableThingsServiceAPIService {
	return disablethings.NewDisableThingsServiceAPIService()
}

func (c *ClientSet) BatchThings() *batchthings.BatchThingsServiceAPIService {
	return batchthings.NewBatchThingsServiceAPIService()
}

func (c *ClientSet) BulkThings() *bulkthings.BulkThingsServiceAPIService {
	return bulkthings.NewBulkThingsServiceAPIService()
}

func (c *ClientSet) ListThings() *listthings.ListThingsServiceAPIService {
	return listthings.NewListThingsServiceAPIService()
}

func (c *ClientSet) MemberThings() *memberthings.MemberThingsServiceAPIService {
	return memberthings.NewMemberThingsServiceAPIService()
}

func (c *ClientSet) MixedThings() *mixedthings.MixedThingsServiceAPIService {
	return mixedthings.NewMixedThingsServiceAPIService()
}

func (c *ClientSet) BodyIDThings() *bodyidthings.BodyIDThingsServiceAPIService {
	return bodyidthings.NewBodyIDThingsServiceAPIService()
}

func (c *ClientSet) KeyThings() *keythings.KeyThingsServiceAPIService {
	return keythings.NewKeyThingsServiceAPIService()
}

func (c *ClientSet) ThingPolicies() *thingpolicies.ThingPoliciesServiceAPIService {
	return thingpolicies.NewThingPoliciesServiceAPIService()
}

func (c *ClientSet) ThingTags() *thingtags.ThingTagsServiceAPIService {
	return thingtags.NewThingTagsServiceAPIService()
}

func (c *ClientSet) WrappedThings() *wrappedthings.WrappedThingsServiceAPIService {
	return wrappedthings.NewWrappedThingsServiceAPIService()
}

func (c *ClientSet) ContentThings() *contentthings.ContentThingsServiceAPIService {
	return contentthings.NewContentThingsServiceAPIService()
}

func (c *ClientSet) SecretThings() *secretthings.SecretThingsServiceAPIService {
	return secretthings.NewSecretThingsServiceAPIService()
}

func (c *ClientSet) HookThings() *hookthings.HookThingsServiceAPIService {
	return hookthings.NewHookThingsServiceAPIService()
}

func (c *ClientSet) HookDeleteThings() *hookdeletethings.HookDeleteThingsServiceAPIService {
	return hookdeletethings.NewHookDeleteThingsServiceAPIService()
}
`
	if err := os.WriteFile(filepath.Join(dir, openapi, "cxsdk", "opgen_synthetic.go"), []byte(accessors), 0o644); err != nil {
		t.Fatal(err)
	}
}

// linkExcept creates dir with a symbolic link to each entry of pinned, except the named ones.
func linkExcept(t *testing.T, pinned, dir string, except ...string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(pinned)
	if err != nil {
		t.Fatal(err)
	}
	skip := map[string]bool{}
	for _, name := range except {
		skip[name] = true
	}
	for _, e := range entries {
		if skip[e.Name()] {
			continue
		}
		if err := os.Symlink(filepath.Join(pinned, e.Name()), filepath.Join(dir, e.Name())); err != nil {
			t.Fatal(err)
		}
	}
}

func copyPath(from, to string) error {
	info, err := os.Stat(from)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return copyTree(from, to)
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}

func appendFile(t *testing.T, path, text string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOPROXY=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}
