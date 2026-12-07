package generator

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"text/template"

	"go.yaml.in/yaml/v4"
	"golang.org/x/tools/go/ast/astutil"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/version"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

var templates = template.Must(template.New("").Funcs(template.FuncMap{"lowerFirst": lowerFirst, "maskPaths": maskPaths, "goName": goName, "step": step}).ParseFS(templateFS, "templates/*.tmpl"))

// Paths of the generated files, relative to the operator root. The directories that hold a kind
// depend on its API version.
const (
	apiDir      = "api/coralogix/" + defaultAPIVersion
	kindsGoFile = "internal/utils/generated_kinds.go"
	e2eDir      = "tests/e2e"
)

func apiDirOf(apiVersion string) string        { return "api/coralogix/" + apiVersion }
func controllerDirOf(apiVersion string) string { return "internal/controller/coralogix/" + apiVersion }
func registryFileOf(apiVersion string) string {
	return controllerDirOf(apiVersion) + "/generated_registry.go"
}
func samplesDirOf(apiVersion string) string { return "config/samples/" + apiVersion + "/generated" }

// Handwritten files with a block of generated lines, relative to the operator root.
const (
	projectFile      = "PROJECT"
	crdKustomization = "config/crd/kustomization.yaml"
	helmClusterRole  = "charts/coralogix-operator/templates/cluster_role.yaml"
	// helmValidationWebhook holds the rules of the ValidatingWebhookConfiguration: the kinds that
	// the validation webhook checks.
	helmValidationWebhook = "charts/coralogix-operator/templates/validation_webhook.yaml"
)

// renderKind returns the files of one kind by path.
func renderKind(d *kindData, full *omap) (map[string][]byte, error) {
	d.Header = version.GoHeader
	files := map[string][]byte{}
	e2eTemplate := "e2e_test.go.tmpl"
	switch {
	case d.Overwrite && d.ServerOwned != nil:
		e2eTemplate = "e2e_fixedlist_test.go.tmpl"
	case d.Overwrite:
		e2eTemplate = "e2e_overwrite_test.go.tmpl"
	case d.Singleton:
		e2eTemplate = "e2e_singleton_test.go.tmpl"
	}
	apiVersion := d.APIVersion()
	for _, f := range []struct{ path, tmpl string }{
		{apiDirOf(apiVersion) + "/" + d.Lower + "_types.go", "types.go.tmpl"},
		{apiDirOf(apiVersion) + "/" + d.Lower + "_convert.go", "convert.go.tmpl"},
		{controllerDirOf(apiVersion) + "/" + d.Lower + "_controller.go", "controller.go.tmpl"},
		{e2eDir + "/" + d.Lower + "_generated_test.go", e2eTemplate},
		{controllerDirOf(apiVersion) + "/" + d.Lower + "_coverage_test.go", "coverage_test.go.tmpl"},
	} {
		src, err := execute(f.tmpl, d)
		if err != nil {
			return nil, err
		}
		files[f.path] = src
	}
	sample, err := renderSample(d, full)
	if err != nil {
		return nil, err
	}
	files[samplesDirOf(apiVersion)+"/"+d.Lower+".yaml"] = sample
	if d.E2E.Upgrade != nil {
		script, err := renderUpgradeScript(d)
		if err != nil {
			return nil, err
		}
		files["scripts/upgrade-check-"+d.Lower+".sh"] = script
	}
	return files, nil
}

func renderUpgradeScript(d *kindData) ([]byte, error) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "upgrade_test.sh.tmpl", d); err != nil {
		return nil, fmt.Errorf("upgrade_test.sh.tmpl: %w", err)
	}
	return buf.Bytes(), nil
}

// sharedData is the data of the files that list every kind.
type sharedData struct {
	Header    string
	Module    string
	CxsdkPath string
	// Version is the API version of the kinds that the file lists.
	Version string
	Kinds   []*kindData
}

// ChecksWrites is true when the validation webhook checks a write of a listed kind.
func (s *sharedData) ChecksWrites() bool {
	return slices.ContainsFunc(s.Kinds, (*kindData).ChecksWrites)
}

// renderShared returns the files and the blocks that list every kind.
func renderShared(module, cxsdk string, kinds []*kindData) (output, error) {
	data := &sharedData{Header: version.GoHeader, Module: module, CxsdkPath: cxsdk, Version: defaultAPIVersion, Kinds: kinds}
	out := output{files: map[string][]byte{}, blocks: map[string]string{}, entries: map[string][]string{}}
	src, err := execute("kinds.go.tmpl", data)
	if err != nil {
		return output{}, err
	}
	out.files[kindsGoFile] = src
	// Each API version has its own registry in the controller package of that version. The
	// default version always has one, so a run with no kind of it still writes the file that
	// cmd/main.go calls.
	versions := []string{defaultAPIVersion}
	for _, k := range kinds {
		if !slices.Contains(versions, k.APIVersion()) {
			versions = append(versions, k.APIVersion())
		}
	}
	for _, apiVersion := range versions {
		registry := *data
		registry.Version = apiVersion
		registry.Kinds = nil
		for _, k := range kinds {
			if k.APIVersion() == apiVersion {
				registry.Kinds = append(registry.Kinds, k)
			}
		}
		src, err := execute("registry.go.tmpl", &registry)
		if err != nil {
			return output{}, err
		}
		out.files[registryFileOf(apiVersion)] = src
	}
	var project, kustomization strings.Builder
	var resources []string
	for _, k := range kinds {
		fmt.Fprintf(&project, `- api:
    crdVersion: v1
    namespaced: true
  controller: true
  domain: coralogix.com
  group: coralogix
  kind: %s
  path: %s/api/coralogix/%s
  version: %s
`, k.Kind, module, k.APIVersion(), k.APIVersion())
		fmt.Fprintf(&kustomization, "  - bases/coralogix.com_%s.yaml\n", k.Plural)
		resources = append(resources, k.Plural)
		out.entries[projectFile] = append(out.entries[projectFile], "kind: "+k.Kind)
		out.entries[crdKustomization] = append(out.entries[crdKustomization], "- bases/coralogix.com_"+k.Plural+".yaml")
		for _, suffix := range []string{"", "/finalizers", "/status"} {
			out.entries[helmClusterRole] = append(out.entries[helmClusterRole], "- "+k.Plural+suffix)
		}
	}
	out.files[version.VersionsFile] = renderVersions(kinds)
	shards, err := renderShards(kinds)
	if err != nil {
		return output{}, err
	}
	out.files[shardsFile] = shards
	out.blocks[projectFile] = project.String()
	out.blocks[crdKustomization] = kustomization.String()
	out.blocks[helmClusterRole] = clusterRoleRules(resources)
	out.blocks[helmValidationWebhook] = validateOnlyRules(kinds)
	return out, nil
}

// renderVersions returns versions.yaml: the generator version of each kind. Every run generates
// every kind, so each kind has the current version, and a kind that is no longer listed drops out.
func renderVersions(kinds []*kindData) []byte {
	var b strings.Builder
	b.WriteString(version.YAMLHeaderLine + "\n# The generator version of each generated kind.\n")
	names := make([]string, len(kinds))
	for i, k := range kinds {
		names[i] = k.Kind
	}
	slices.Sort(names)
	for _, name := range names {
		fmt.Fprintf(&b, "%s: %s\n", name, version.Current)
	}
	return []byte(b.String())
}

// clusterRoleRules are the rules of the Helm cluster role for the generated kinds, as the
// kubebuilder RBAC markers of the controllers state them.
func clusterRoleRules(resources []string) string {
	if len(resources) == 0 {
		return ""
	}
	var b strings.Builder
	for _, rule := range []struct {
		suffix string
		verbs  []string
	}{
		{"", []string{"create", "delete", "get", "list", "patch", "update", "watch"}},
		{"/finalizers", []string{"update"}},
		{"/status", []string{"get", "patch", "update"}},
	} {
		b.WriteString("  - apiGroups:\n      - coralogix.com\n    resources:\n")
		for _, r := range resources {
			b.WriteString("      - " + r + rule.suffix + "\n")
		}
		b.WriteString("    verbs:\n")
		for _, v := range rule.verbs {
			b.WriteString("      - " + v + "\n")
		}
	}
	return b.String()
}

// renderSample writes the sample custom resource with every field.
func renderSample(d *kindData, full *omap) ([]byte, error) {
	spec, err := yamlNode(full)
	if err != nil {
		return nil, err
	}
	root := &yaml.Node{Kind: yaml.MappingNode}
	add := func(key string, value *yaml.Node) {
		root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: key}, value)
	}
	scalar := func(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: v} }
	add("apiVersion", scalar("coralogix.com/"+d.APIVersion()))
	add("kind", scalar(d.Kind))
	add("metadata", &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{scalar("name"), scalar(kebab(d.Kind) + "-sample")}})
	add("spec", spec)
	var buf bytes.Buffer
	buf.WriteString(version.YAMLHeader + "\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func execute(name string, data any) ([]byte, error) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return formatSource(name, buf.Bytes())
}

// formatSource removes the unused imports and formats the file. A template lists every import
// that the file can use.
func formatSource(name string, src []byte) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse generated %s: %w\n%s", name, err, src)
	}
	type namedImport struct{ name, path string }
	var unused []namedImport
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return nil, err
		}
		name := ""
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if name != "." && !astutil.UsesImport(f, p) {
			unused = append(unused, namedImport{name, p})
		}
	}
	for _, imp := range unused {
		astutil.DeleteNamedImport(fset, f, imp.name, imp.path)
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, f); err != nil {
		return nil, fmt.Errorf("format generated %s: %w", name, err)
	}
	return buf.Bytes(), nil
}

// maskPaths splits an update mask into its paths. An empty mask has none.
func maskPaths(mask string) []string {
	if mask == "" {
		return nil
	}
	return strings.Split(mask, ",")
}

// GoneCall is the Get request of a check that waits until the resource is gone. A List that marks a
// removed item (e2e.yaml removedWhen) reads such an item as missing only here: every other read
// returns the item, so a spec that is accepted with the removed value still counts as created.
func (d *kindData) GoneCall(id string) string {
	call := d.GetCall(id)
	if d.GetFromList && d.GetList != nil && d.GetList.RemovedField != "" {
		return strings.TrimSuffix(call, "}") + ", removedAsGone: true}"
	}
	return call
}

// GoneCheck is the Go expression that reads the answer of a Get as a missing resource.
func (d *kindData) GoneCheck() string {
	if d.GoneStatus != 0 {
		return lowerFirst(d.Kind) + "Gone(httpResp, err)"
	}
	return "cxsdk.IsNotFound(cxsdk.NewAPIError(httpResp, err))"
}

// ControllerGoneCheck is the Go expression that reads the API error named apiErr as a missing
// resource in the generated controller.
func (d *kindData) ControllerGoneCheck(apiErr string) string {
	if d.GoneStatus != 0 {
		return lowerFirst(d.Kind) + "Gone(" + apiErr + ")"
	}
	return "cxsdk.IsNotFound(" + apiErr + ")"
}

// GetCall is the Go expression that builds the Get request of the resource with the id. A batch
// Get (api.getByIDs) has no id in its path: it sends the id as the one item of its id list. A Get
// that is the List (api.getFromList) is the helper of the e2e test that selects the item.
// ProbeID is the Go expression of an id that no resource has, for the check of access.
func (d *kindData) ProbeID() string {
	if d.IDBits != 0 {
		return d.IDGoType + "(1)"
	}
	return `"1"`
}

func (d *kindData) GetCall(id string) string {
	switch {
	case d.GetFromList:
		return fmt.Sprintf("%sGetFromList{ctx: ctx, apiClient: apiClient, id: %s}", lowerFirst(d.Kind), id)
	case len(d.GetClearExprs) != 0:
		return fmt.Sprintf("%sGetKept{ctx: ctx, apiClient: apiClient, id: %s}", lowerFirst(d.Kind), id)
	case d.GetByIDs != "":
		return fmt.Sprintf("apiClient.%s(ctx).%s([]string{%s})", d.GetMethod, d.GetByIDs, id)
	case d.IDQuerySetter != "":
		return fmt.Sprintf("apiClient.%s(ctx).%s(%s)", d.GetMethod, d.IDQuerySetter, id)
	}
	return fmt.Sprintf("apiClient.%s(ctx, %s)", d.GetMethod, id)
}

// GetItem is the Go expression of the resource in a Get response named got: the field that wraps
// it, or the one item of the list of a batch Get (api.getByIDs).
func (d *kindData) GetItem() string {
	switch {
	case d.GetByIDs != "":
		return "got." + d.GetResponseField + "[0]"
	case d.GetResponseField != "":
		return "got." + d.GetResponseField
	}
	return "got"
}

// DeleteCall is the Go expression that builds the Delete request of the resource with the id on the
// client expression. With api.idInQuery the method takes only the context, and the id goes in the
// query setter of the builder.
func (d *kindData) DeleteCall(client, id string) string {
	if d.DeleteIDs != nil {
		var body strings.Builder
		fmt.Fprintf(&body, "%s.%s{%s: []string{%s}", d.SDKAlias, d.DeleteIDs.Body, d.DeleteIDs.IDsField, id)
		for _, v := range d.DeleteIDs.Values {
			expr := v.Expr
			if v.Pointer {
				expr = "ptr.To(" + expr + ")"
			}
			fmt.Fprintf(&body, ", %s: %s", v.Field, expr)
		}
		body.WriteString("}")
		return fmt.Sprintf("%s.%s(ctx).%s(%s)", client, d.DeleteMethod, d.DeleteIDs.Setter, body.String())
	}
	if d.IDQuerySetter != "" {
		return fmt.Sprintf("%s.%s(ctx).%s(%s)", client, d.DeleteMethod, d.IDQuerySetter, id)
	}
	return fmt.Sprintf("%s.%s(ctx, %s)", client, d.DeleteMethod, id)
}
