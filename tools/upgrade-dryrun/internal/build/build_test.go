package build

import (
	"os"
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
