package snapshot

import (
	"reflect"
	"testing"
)

const listYAML = `
apiVersion: v1
kind: List
items:
  - apiVersion: coralogix.com/v1beta1
    kind: Alert
    metadata:
      name: cpu
      namespace: team-a
      uid: 1234
      resourceVersion: "99"
      generation: 3
      finalizers: [alert.coralogix.com/finalizer]
      annotations:
        kubectl.kubernetes.io/last-applied-configuration: "{}"
        keep: "yes"
    spec:
      name: cpu
      notificationGroup:
        webhooks:
          - integration:
              integrationRef:
                backendRef:
                  name: pager
    status:
      id: abc
  - apiVersion: coralogix.com/v1alpha1
    kind: OutboundWebhook
    metadata:
      name: hook
    spec:
      name: hook
  - apiVersion: v1
    kind: Secret
    metadata:
      name: ignored
`

func TestParseList(t *testing.T) {
	snap, err := Parse([]byte(listYAML))
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Objects) != 2 {
		t.Fatalf("objects: %d, want 2 (the Secret is not loaded)", len(snap.Objects))
	}
	if snap.Objects[0].GetKind() != "OutboundWebhook" {
		t.Errorf("referenced kinds load first, got %s", snap.Objects[0].GetKind())
	}

	alert := snap.Objects[1]
	if _, found := alert.Object["status"]; found {
		t.Error("status was not removed")
	}
	if alert.GetUID() != "" || alert.GetResourceVersion() != "" || alert.GetGeneration() != 0 || len(alert.GetFinalizers()) != 0 {
		t.Errorf("server-owned metadata was not removed: %v", alert.Object["metadata"])
	}
	if got := alert.GetAnnotations(); !reflect.DeepEqual(got, map[string]string{"keep": "yes"}) {
		t.Errorf("annotations: %v", got)
	}
	if ns := snap.Objects[0].GetNamespace(); ns != DefaultNamespace {
		t.Errorf("an object without a namespace goes to %q, got %q", DefaultNamespace, ns)
	}

	if got := snap.Namespaces(); !reflect.DeepEqual(got, []string{"default", "team-a"}) {
		t.Errorf("namespaces: %v", got)
	}
	if got := snap.BackendNames(); !reflect.DeepEqual(got, []string{"pager"}) {
		t.Errorf("backend names: %v", got)
	}
	if got := snap.Kinds(); !reflect.DeepEqual(got, []string{"Alert", "OutboundWebhook"}) {
		t.Errorf("kinds: %v", got)
	}
	if snap.Count(CheckedKind) != 1 {
		t.Errorf("count: %d", snap.Count(CheckedKind))
	}
}

func TestParseDocuments(t *testing.T) {
	snap, err := Parse([]byte(`
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: a}
spec: {name: a}
---
---
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: b}
spec: {name: b}
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Objects) != 2 {
		t.Fatalf("objects: %d, want 2", len(snap.Objects))
	}
}

func TestParseNoObjects(t *testing.T) {
	if _, err := Parse([]byte("apiVersion: v1\nkind: Namespace\nmetadata: {name: x}\n")); err == nil {
		t.Fatal("a snapshot without coralogix.com objects must fail")
	}
}

func TestBackendNamesIgnoreOtherNames(t *testing.T) {
	snap, err := Parse([]byte(`
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: a}
spec:
  name: not-a-reference
  refs:
    - resourceRef: {name: a-custom-resource}
    - backendRef: {id: 7}
    - backendRef: {name: backend-one}
`))
	if err != nil {
		t.Fatal(err)
	}
	if got := snap.BackendNames(); !reflect.DeepEqual(got, []string{"backend-one"}) {
		t.Errorf("backend names: %v", got)
	}
}

func TestSecretRefs(t *testing.T) {
	snap, err := Parse([]byte(`
apiVersion: v1
kind: Secret
metadata: {name: real, namespace: hooks}
stringData: {url: not-loaded}
---
apiVersion: coralogix.com/v1alpha1
kind: OutboundWebhook
metadata: {name: w, namespace: hooks}
spec:
  outboundWebhookType:
    genericWebhook:
      urlSecretKeyRef: {name: creds, key: url}
      headersFromSecret:
        Authorization: {name: creds, key: authorization}
      headers: {name: not-a-secret, key: x}
---
apiVersion: coralogix.com/v1alpha1
kind: Connector
metadata: {name: c}
spec:
  parametersFromSecret:
    - {name: other, key: token}
`))
	if err != nil {
		t.Fatal(err)
	}
	want := []SecretRef{
		{Namespace: DefaultNamespace, Name: "other", Keys: []string{"token"}},
		{Namespace: "hooks", Name: "creds", Keys: []string{"authorization", "url"}},
	}
	if got := snap.SecretRefs(); !reflect.DeepEqual(got, want) {
		t.Errorf("secret refs:\n got %+v\nwant %+v", got, want)
	}
	if snap.Count("Secret") != 0 {
		t.Error("the snapshot never loads a Secret")
	}
}
