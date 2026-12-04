package build

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	rbacv1 "k8s.io/api/rbac/v1"
	"sigs.k8s.io/yaml"
)

// TestChartRole reads the chart ClusterRole of this checkout as the tool does.
func TestChartRole(t *testing.T) {
	data, err := os.ReadFile("../../../../" + chartRolePath)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := PlainRole(string(data))
	if err != nil {
		t.Fatal(err)
	}
	var role rbacv1.ClusterRole
	if err := yaml.UnmarshalStrict([]byte(strings.TrimPrefix(plain, "---\n")), &role); err != nil {
		t.Fatalf("decode: %v\n%s", err, plain)
	}
	if role.Kind != "ClusterRole" || role.Name != "coralogix-operator" || len(role.Rules) == 0 {
		t.Fatalf("role: kind %q, name %q, %d rules", role.Kind, role.Name, len(role.Rules))
	}
	// The chart default for Secret access is "all", so the role holds the Secret rule.
	if !slices.ContainsFunc(role.Rules, func(r rbacv1.PolicyRule) bool { return slices.Contains(r.Resources, "secrets") }) {
		t.Fatalf("the role has no Secret rule:\n%s", plain)
	}
}

// A known condition keeps its rule when it holds under the chart defaults, and drops it otherwise.
func TestChartRoleKnownCondition(t *testing.T) {
	const condition = `{{- if eq (include "coralogixOperator.secretAccess" .) "all" }}`
	role := "metadata:\n  name: {{ x }}\nrules:\n  - verbs: [list]\n" + condition + "\n  - verbs: [get]\n{{- end }}\n"
	plain, err := PlainRole(role)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plain, "verbs: [get]") || strings.Contains(plain, "{{") {
		t.Fatalf("plain role:\n%s", plain)
	}

	chartDefaultConditions[condition] = false
	defer func() { chartDefaultConditions[condition] = true }()
	plain, err = PlainRole(role)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain, "verbs: [get]") || !strings.Contains(plain, "verbs: [list]") {
		t.Fatalf("plain role:\n%s", plain)
	}
}

func TestChartRoleRejectsAnOpenCondition(t *testing.T) {
	_, err := PlainRole("rules:\n{{- if eq (include \"coralogixOperator.secretAccess\" .) \"all\" }}\n  - verbs: [get]\n")
	if err == nil {
		t.Fatal("a condition without an end must be an error")
	}
}

func TestChartRoleRejectsATemplatedRule(t *testing.T) {
	_, err := PlainRole("metadata:\n  name: {{ x }}\nrules:\n{{- if .Values.x }}\n  - verbs: [get]\n{{- end }}\n")
	if err == nil {
		t.Fatal("a templated rule must be an error")
	}
}

// The operator runs in a directory of its phase, so a relative binary path must become absolute.
func TestFromFilesMakesPathsAbsolute(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(filepath.Join("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("bin", "manager"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	crds := filepath.Join("config", "crd", "bases")
	if err := os.MkdirAll(crds, 0o755); err != nil {
		t.Fatal(err)
	}
	role := filepath.Join("config", "rbac", "role.yaml")
	if err := os.MkdirAll(filepath.Dir(role), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(role, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	v, err := FromFiles("bin/manager", crds, "")
	if err != nil {
		t.Fatal(err)
	}
	if v.Ref != "bin/manager" {
		t.Errorf("Ref = %q, want the path as given", v.Ref)
	}
	for name, path := range map[string]string{"Binary": v.Binary, "CRDsDir": v.CRDsDir, "Role": v.Role} {
		if !filepath.IsAbs(path) {
			t.Errorf("%s = %q, want an absolute path", name, path)
		}
	}
}

// A binary whose ClusterRole the tool cannot find is an error: the operator never runs as a
// cluster admin. A role file that the user names is used.
func TestFromFilesNeedsARole(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, dir := range []string{"bin", "crds"} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join("bin", "manager"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := FromFiles("bin/manager", "crds", ""); err == nil {
		t.Fatal("a binary without a role must be an error")
	}
	if _, err := FromFiles("bin/manager", "crds", "missing.yaml"); err == nil {
		t.Fatal("a role file that does not exist must be an error")
	}
	if err := os.WriteFile("role.yaml", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	v, err := FromFiles("bin/manager", "crds", "role.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(v.Role) || filepath.Base(v.Role) != "role.yaml" {
		t.Errorf("Role = %q, want the absolute path of role.yaml", v.Role)
	}
}
