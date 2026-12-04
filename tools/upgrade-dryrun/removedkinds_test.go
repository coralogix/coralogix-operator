package main

import (
	"reflect"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/build"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/kube"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/snapshot"
)

// TestRemovedKindsLeaveLaterLoads: after the new version removes a CRD, no later load, such as
// the fresh stage or the late objects of --skip-rejected, has an object of that kind. The API
// server has no CRD for it, and the load would stop the run.
func TestRemovedKindsLeaveLaterLoads(t *testing.T) {
	object := func(kind, name string) *unstructured.Unstructured {
		obj := &unstructured.Unstructured{}
		obj.SetKind(kind)
		obj.SetNamespace("ns")
		obj.SetName(name)
		return obj
	}
	widget := schema.GroupVersionKind{Group: "coralogix.com", Version: "v1alpha1", Kind: "Widget"}
	d := &dryRun{
		newVersion: &build.Version{Ref: "v2"},
		snap: &snapshot.Snapshot{Objects: []*unstructured.Unstructured{
			object("Alert", "a"), object("Widget", "w"), object("Alert", "late"), object("Widget", "late-w"),
		}},
		references: []schema.GroupVersionKind{widget},
		skipped:    []kube.LoadError{{Kind: "Alert", Namespace: "ns", Name: "late"}, {Kind: "Widget", Namespace: "ns", Name: "late-w"}},
	}
	names := func(objects []*unstructured.Unstructured) (out []string) {
		for _, obj := range objects {
			out = append(out, obj.GetKind()+"/"+obj.GetName())
		}
		return out
	}
	if got := names(d.loadable()); !reflect.DeepEqual(got, []string{"Alert/a", "Widget/w"}) {
		t.Fatalf("before the removal: %v", got)
	}

	findings := d.removeKinds(&stage{}, []kube.RemovedCRD{{Name: "widgets.coralogix.com", Kind: "Widget", Objects: 2}})
	if len(findings) != 1 || len(d.references) != 0 {
		t.Errorf("the removal is a finding, and the kind is no longer checked: %v %v", findings, d.references)
	}
	if got := names(d.loadable()); !reflect.DeepEqual(got, []string{"Alert/a"}) {
		t.Errorf("the fresh stage loads: %v", got)
	}
	if got := names(d.skippedObjects()); !reflect.DeepEqual(got, []string{"Alert/late"}) {
		t.Errorf("the late objects: %v", got)
	}
}

// TestHandledKinds: a phase waits only for the kinds that the running version reconciles, so an
// old version is never blamed for a kind that only a newer version has.
func TestHandledKinds(t *testing.T) {
	alert := schema.GroupVersionKind{Group: "coralogix.com", Version: "v1beta1", Kind: "Alert"}
	webhook := schema.GroupVersionKind{Group: "coralogix.com", Version: "v1alpha1", Kind: "OutboundWebhook"}
	action := schema.GroupVersionKind{Group: "coralogix.com", Version: "v1alpha1", Kind: "Action"}
	r := phaseRunner{gvk: alert, references: []schema.GroupVersionKind{webhook, action}}

	old := &build.Version{Kinds: map[string]bool{"Alert": true, "OutboundWebhook": true}}
	if got := r.handled(old); !reflect.DeepEqual(got, []schema.GroupVersionKind{alert, webhook}) {
		t.Errorf("the old version: %v", got)
	}
	if got := r.handled(&build.Version{}); len(got) != 3 {
		t.Errorf("a version with unknown kinds handles every kind: %v", got)
	}
}
