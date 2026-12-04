package kube

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func alert(generation int64, conditions ...map[string]any) *unstructured.Unstructured {
	obj := &unstructured.Unstructured{Object: map[string]any{
		"metadata": map[string]any{"name": "a", "namespace": "n", "generation": generation},
		"status":   map[string]any{"id": "abc"},
	}}
	items := make([]any, 0, len(conditions))
	for _, c := range conditions {
		items = append(items, c)
	}
	if len(items) > 0 {
		obj.Object["status"].(map[string]any)["conditions"] = items
	}
	return obj
}

func synced(status string, observed int64) map[string]any {
	return map[string]any{"type": "RemoteSynced", "status": status, "reason": "Reason" + status, "observedGeneration": observed}
}

func TestStateOf(t *testing.T) {
	cases := []struct {
		name string
		obj  *unstructured.Unstructured
		want string
	}{
		{"no condition", alert(2), StateNotHandled},
		{"synced", alert(2, synced("True", 2)), StateSynced},
		{"failed", alert(2, synced("False", 2)), StateFailed},
		{"older generation", alert(3, synced("True", 2)), StateNotHandled},
		{"other condition", alert(2, map[string]any{"type": "Ready", "status": "True", "observedGeneration": int64(2)}), StateNotHandled},
	}
	for _, c := range cases {
		got := stateOf(c.obj)
		if got.State != c.want {
			t.Errorf("%s: state %q, want %q", c.name, got.State, c.want)
		}
		if got.ID != "abc" {
			t.Errorf("%s: id %q", c.name, got.ID)
		}
	}
}

func TestCount(t *testing.T) {
	synced, handled := count([]ObjectState{{State: StateSynced}, {State: StateFailed}, {State: StateNotHandled}})
	if synced != 1 || handled != 2 {
		t.Errorf("synced %d handled %d", synced, handled)
	}
}

// Only an object without a condition counts as panicked, and the kind is part of the match.
func TestCountPanicked(t *testing.T) {
	alerts := schema.GroupVersionKind{Kind: "Alert"}
	hooks := schema.GroupVersionKind{Kind: "OutboundWebhook"}
	byKind := map[schema.GroupVersionKind][]ObjectState{
		alerts: {
			{Namespace: "n", Name: "a", State: StateNotHandled},
			{Namespace: "n", Name: "b", State: StateFailed},
			{Namespace: "n", Name: "c", State: StateNotHandled},
		},
		hooks: {{Namespace: "n", Name: "a", State: StateNotHandled}},
	}
	panicked := func(kind, namespace, name string) (bool, error) {
		return kind == "Alert" && (name == "a" || name == "b"), nil
	}
	if n, err := countPanicked(byKind, panicked); err != nil || n != 1 {
		t.Errorf("panicked %d, %v; want 1", n, err)
	}
}
