package snapshot

import (
	"reflect"
	"testing"
)

func TestWaves(t *testing.T) {
	snap, err := Parse([]byte(`
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: flow}
spec:
  alertType:
    flow:
      stages:
        - alerts:
            - alertRef: {resourceRef: {name: threshold}}
            - alertRef: {resourceRef: {name: other, namespace: team-b}}
---
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: threshold}
spec:
  notificationGroup:
    webhooks:
      - integration: {integrationRef: {resourceRef: {name: hook}}}
---
apiVersion: coralogix.com/v1alpha1
kind: OutboundWebhook
metadata: {name: hook}
spec: {name: hook}
---
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: other, namespace: team-b}
spec: {name: other}
---
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: same}
spec: {sloRef: {resourceRef: {name: same}}}
---
apiVersion: coralogix.com/v1alpha1
kind: SLO
metadata: {name: same}
spec: {name: same}
---
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: a}
spec: {x: {resourceRef: {name: b}}}
---
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: b}
spec: {x: {resourceRef: {name: a}}}
`))
	if err != nil {
		t.Fatal(err)
	}
	var got [][]string
	for _, wave := range Waves(snap.Objects) {
		var names []string
		for _, obj := range wave {
			names = append(names, obj.GetNamespace()+"/"+obj.GetName())
		}
		got = append(got, names)
	}
	want := [][]string{
		{"default/hook", "default/same", "team-b/other"}, // the SLO "same"
		{"default/threshold", "default/same"},            // the Alert "same" waits for the SLO
		{"default/flow"},
		{"default/a", "default/b"}, // a cycle goes last
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("waves = %v, want %v", got, want)
	}
}

func TestBlocker(t *testing.T) {
	snap, err := Parse([]byte(`
apiVersion: coralogix.com/v1alpha1
kind: OutboundWebhook
metadata: {name: hook}
spec: {name: hook}
---
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: uses-hook}
spec: {x: {resourceRef: {name: hook}}}
---
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: flow}
spec: {x: {resourceRef: {name: uses-hook}}}
---
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: free}
spec: {name: free}
`))
	if err != nil {
		t.Fatal(err)
	}
	b := NewBlocker()
	b.Block("default", "hook")
	var held []string
	for _, wave := range Waves(snap.Objects) {
		for _, obj := range wave {
			if b.Holds(obj) {
				held = append(held, obj.GetName())
			}
		}
	}
	if !reflect.DeepEqual(held, []string{"uses-hook", "flow"}) {
		t.Errorf("held %v, want every object that depends on the blocked one", held)
	}
}

func TestBlockerHoldsAnObjectNamedAfterTheBlockedOne(t *testing.T) {
	snap, err := Parse([]byte(`
apiVersion: coralogix.com/v1beta1
kind: Alert
metadata: {name: x}
spec: {integration: {resourceRef: {name: x}}}
`))
	if err != nil {
		t.Fatal(err)
	}
	b := NewBlocker()
	b.Block("default", "x") // the rejected webhook "x"
	if !b.Holds(snap.Objects[0]) {
		t.Error("the Alert x refers to the rejected webhook x, so it is held")
	}
}
