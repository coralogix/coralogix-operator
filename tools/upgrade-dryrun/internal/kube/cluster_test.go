package kube

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// These tests start a private API server. They need the envtest binaries in KUBEBUILDER_ASSETS
// (make upgrade-dryrun-run-tests sets it) and skip without them.

var widgetGVK = schema.GroupVersionKind{Group: "test.example.com", Version: "v1", Kind: "Widget"}

// widgetCRD is a CRD whose spec.size has the given maximum.
func widgetCRD(t *testing.T, maximum string) string {
	t.Helper()
	dir := t.TempDir()
	crd := `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: widgets.test.example.com
spec:
  group: test.example.com
  names: {kind: Widget, listKind: WidgetList, plural: widgets, singular: widget}
  scope: Namespaced
  versions:
  - name: v1
    served: true
    storage: true
    subresources: {status: {}}
    schema:
      openAPIV3Schema:
        type: object
        properties:
          spec:
            type: object
            properties:
              size: {type: integer, maximum: MAX}
          status:
            type: object
            x-kubernetes-preserve-unknown-fields: true
`
	if err := os.WriteFile(filepath.Join(dir, "widgets.yaml"), []byte(strings.ReplaceAll(crd, "MAX", maximum)), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func widget(name string, size int64, extra map[string]any) *unstructured.Unstructured {
	spec := map[string]any{"size": size}
	for k, v := range extra {
		spec[k] = v
	}
	obj := &unstructured.Unstructured{Object: map[string]any{"spec": spec}}
	obj.SetGroupVersionKind(widgetGVK)
	obj.SetNamespace("ns")
	obj.SetName(name)
	return obj
}

func startCluster(t *testing.T) *Cluster {
	t.Helper()
	assets := os.Getenv("KUBEBUILDER_ASSETS")
	if assets == "" {
		t.Skip("set KUBEBUILDER_ASSETS to run the API server tests")
	}
	c, err := Start(assets, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Stop() })
	return c
}

func TestCluster(t *testing.T) {
	c := startCluster(t)
	ctx := context.Background()
	if err := c.InstallCRDs(ctx, widgetCRD(t, "10")); err != nil {
		t.Fatal(err)
	}

	// Strict load: an unknown field is a rejected object, not a field that the server drops.
	_, rejected, err := c.Load(ctx, []string{"ns"}, []*unstructured.Unstructured{
		widget("ok", 8, nil),
		widget("unknown-field", 1, map[string]any{"color": "red"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rejected) != 1 || rejected[0].Name != "unknown-field" {
		t.Fatalf("rejected: %+v", rejected)
	}

	// A kind that the CRDs do not serve, in a known group and in an unknown one: the object is
	// rejected, not a failure of the load, and the kind lists no objects.
	gadget := widget("gadget", 1, nil)
	gadget.SetKind("Gadget")
	other := widget("other", 1, nil)
	other.SetAPIVersion("other.example.com/v1")
	_, rejected, err = c.Load(ctx, []string{"ns"}, []*unstructured.Unstructured{gadget, other})
	if err != nil {
		t.Fatalf("a kind without a CRD fails the load: %v", err)
	}
	if len(rejected) != 2 || !strings.Contains(rejected[0].Err.Error(), "serve no kind") {
		t.Fatalf("rejected: %+v", rejected)
	}
	for _, gvk := range []schema.GroupVersionKind{gadget.GroupVersionKind(), other.GroupVersionKind()} {
		if specs, err := c.Specs(ctx, gvk); err != nil || len(specs) != 0 {
			t.Errorf("%s lists %v, %v; want no objects", gvk.Kind, specs, err)
		}
	}

	// A new CRD that rejects a stored object: the check finds it, with ratcheting off.
	if err := c.InstallCRDs(ctx, widgetCRD(t, "5")); err != nil {
		t.Fatal(err)
	}
	rejected, err = c.CheckObjects(ctx, []schema.GroupVersionKind{widgetGVK})
	if err != nil {
		t.Fatal(err)
	}
	if len(rejected) != 1 || rejected[0].Name != "ok" {
		t.Fatalf("after the new CRD: %+v", rejected)
	}

	// An operator user gets only its role: a call that the role lacks is denied.
	role := filepath.Join(t.TempDir(), "role.yaml")
	if err := os.WriteFile(role, []byte(`apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: manager-role
rules:
- apiGroups: [test.example.com]
  resources: [widgets]
  verbs: [get, list]
`), 0o600); err != nil {
		t.Fatal(err)
	}
	kubeconfig, err := c.OperatorKubeconfig(ctx, "old", role)
	if err != nil {
		t.Fatal(err)
	}
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		t.Fatal(err)
	}
	operatorClient, err := client.New(config, client.Options{})
	if err != nil {
		t.Fatal(err)
	}
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(widgetGVK.GroupVersion().WithKind("WidgetList"))
	if err := operatorClient.List(ctx, list); err != nil {
		t.Errorf("the role allows list: %v", err)
	}
	if err := operatorClient.Delete(ctx, widget("ok", 0, nil)); !apierrors.IsForbidden(err) {
		t.Errorf("the role does not allow delete: %v", err)
	}

	// Delete: an object with a finalizer that nobody removes is left.
	cl, err := c.client()
	if err != nil {
		t.Fatal(err)
	}
	stuck := widget("stuck", 1, nil)
	stuck.SetFinalizers([]string{"old.example.com/finalizer"})
	if err := cl.Create(ctx, stuck); err != nil {
		t.Fatal(err)
	}
	left, err := c.DeleteAll(ctx, []schema.GroupVersionKind{widgetGVK},
		WaitOptions{Timeout: time.Minute, Settle: 2 * time.Second, Poll: 200 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 1 || left[0].Name != "stuck" || left[0].Finalizers[0] != "old.example.com/finalizer" {
		t.Errorf("left: %+v", left)
	}
}
