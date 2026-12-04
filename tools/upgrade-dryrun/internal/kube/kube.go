// Package kube runs the private Kubernetes API of a dry run.
//
// It is an envtest kube-apiserver with its own etcd: no nodes, no pods, and no link to any real
// cluster. It starts empty, and Stop deletes it.
package kube

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/build"
	"github.com/coralogix/coralogix-operator/v2/tools/upgrade-dryrun/internal/snapshot"
)

// Cluster is a running private API server.
type Cluster struct {
	env     *envtest.Environment
	config  *rest.Config
	workDir string
	// Warnings are what the API server did not do in time, such as serving a new schema. The run
	// goes on, and the report notes them.
	Warnings []string
}

// Start starts the API server with the envtest binaries of assetsDir. The kubeconfigs of the
// operator go into workDir.
func Start(assetsDir, workDir string) (*Cluster, error) {
	if assetsDir == "" {
		return nil, errors.New("no envtest binaries: set KUBEBUILDER_ASSETS or --envtest-assets")
	}
	useExistingCluster := false // envtest reads USE_EXISTING_CLUSTER; never use a real cluster
	env := &envtest.Environment{BinaryAssetsDirectory: assetsDir, UseExistingCluster: &useExistingCluster}
	// With ratcheting, the API server accepts an update of an object that the new CRD rejects, when
	// the update leaves the invalid field as it is. Clusters before Kubernetes 1.30 do not ratchet,
	// so the tool checks without it: an object that the new CRD rejects is a finding. A later
	// Kubernetes locks this gate on, and its API server does not start with the flag: keep the
	// envtest version of the tool (UPGRADE_DRYRUN_K8S_VERSION) below that, or check stored objects with a
	// dry-run Create, which never ratchets.
	env.ControlPlane.GetAPIServer().Configure().Append("feature-gates", "CRDValidationRatcheting=false")
	config, err := env.Start()
	if err != nil {
		_ = env.Stop() // a half-started control plane can leave etcd running
		return nil, fmt.Errorf("start the private API server: %w", err)
	}
	return &Cluster{env: env, config: config, workDir: workDir}, nil
}

// OperatorKubeconfig returns a kubeconfig for an operator that has only the ClusterRoles of the
// role file, as a Helm install gives it. The name tells the users apart, such as "old" and "new".
// The operator is never a cluster admin, so a missing rule shows as a denied call. A namespaced
// Role of the file is not applied: the tool runs the operator without leader election, which is
// what it is for.
func (c *Cluster) OperatorKubeconfig(ctx context.Context, name, roleFile string) (string, error) {
	user := envtest.User{Name: "operator-" + name}
	if roleFile == "" {
		return "", fmt.Errorf("the operator %s has no RBAC role", name)
	}
	if err := c.bindRoles(ctx, user.Name, roleFile); err != nil {
		return "", err
	}
	added, err := c.env.AddUser(user, nil)
	if err != nil {
		return "", fmt.Errorf("add the operator user %s: %w", user.Name, err)
	}
	kubeconfig, err := added.KubeConfig()
	if err != nil {
		return "", fmt.Errorf("make the kubeconfig of %s: %w", user.Name, err)
	}
	path := filepath.Join(c.workDir, "kubeconfig-"+name)
	if err := os.WriteFile(path, kubeconfig, 0o600); err != nil {
		return "", fmt.Errorf("write the kubeconfig of %s: %w", user.Name, err)
	}
	return path, nil
}

// bindRoles creates each ClusterRole of the file under a name of the user, and binds it to the user.
func (c *Cluster) bindRoles(ctx context.Context, user, roleFile string) error {
	raw, err := os.ReadFile(roleFile)
	if err != nil {
		return fmt.Errorf("read the RBAC role: %w", err)
	}
	// The chart ClusterRole has a templated name; its rules are plain YAML.
	plain, err := build.PlainRole(string(raw))
	if err != nil {
		return fmt.Errorf("read the RBAC role %s: %w", roleFile, err)
	}
	data := []byte(plain)
	cl, err := c.client()
	if err != nil {
		return err
	}
	decoder := utilyaml.NewYAMLOrJSONDecoder(bytes.NewReader(data), 4096)
	bound := 0
	for {
		var role rbacv1.ClusterRole
		if err := decoder.Decode(&role); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return fmt.Errorf("decode the RBAC role %s: %w", roleFile, err)
		}
		if role.Kind != "ClusterRole" {
			continue
		}
		role.ObjectMeta = metav1.ObjectMeta{Name: user + "-" + role.Name}
		if err := cl.Create(ctx, &role); err != nil {
			return fmt.Errorf("create the ClusterRole %s: %w", role.Name, err)
		}
		binding := &rbacv1.ClusterRoleBinding{
			ObjectMeta: metav1.ObjectMeta{Name: role.Name},
			RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: role.Name},
			Subjects:   []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: user}},
		}
		if err := cl.Create(ctx, binding); err != nil {
			return fmt.Errorf("bind the ClusterRole %s: %w", role.Name, err)
		}
		bound++
	}
	if bound == 0 {
		return fmt.Errorf("the RBAC file %s has no ClusterRole", roleFile)
	}
	return nil
}

// Stop stops the API server and deletes its data.
func (c *Cluster) Stop() error {
	return c.env.Stop()
}

// InstallCRDs creates or updates every CRD of the directory, and waits until each one serves.
// When a CRD changes, it also waits until the API server serves the new schema: a CRD can be
// established while the API server still validates and defaults with the old schema.
func (c *Cluster) InstallCRDs(ctx context.Context, dir string) error {
	before, err := c.crdSpecs(ctx)
	if err != nil {
		return err
	}
	hashes, err := c.schemaHashes()
	if err != nil {
		return err
	}
	if _, err := envtest.InstallCRDs(c.config, envtest.CRDInstallOptions{
		Paths:              []string{dir},
		ErrorIfPathMissing: true,
	}); err != nil {
		if apierrors.IsInvalid(err) || apierrors.IsBadRequest(err) || apierrors.IsForbidden(err) {
			return &CRDRejected{Err: err}
		}
		return fmt.Errorf("install the CRDs of %s: %w", dir, err)
	}
	after, err := c.crdSpecs(ctx)
	if err != nil {
		return err
	}
	// Only a new schema changes what the API server serves. A new printer column or short name
	// leaves the OpenAPI document as it is, so the wait would never end.
	var changed []string // the group versions whose schema changed and that served before
	for name, spec := range after {
		old, found := before[name]
		if !found {
			continue
		}
		for version, schema := range spec.schemas {
			if old.schemas[version] == schema {
				continue
			}
			if path := "apis/" + spec.group + "/" + version; hashes[path] != "" {
				changed = append(changed, path)
			}
		}
	}
	sort.Strings(changed)
	if err := c.waitForSchemas(changed, hashes); err != nil {
		// The CRDs are in. The API server can still validate with a cached schema for a moment,
		// so the run goes on, and the report says so.
		c.Warnings = append(c.Warnings, err.Error())
	}
	return nil
}

// RemovedCRD is a CRD of the cluster that a new CRD directory does not have.
type RemovedCRD struct {
	Name    string
	Kind    string
	Objects int // the objects of the kind in the cluster
}

// RemovedCRDs returns the CRDs of the cluster that the directory does not have, with the number
// of objects of each. Helm deletes a CRD that leaves the chart, and with it every object of the
// kind: the operator then deletes their remote objects.
// CRDKinds returns the kinds of the CRDs of a directory.
func CRDKinds(dir string) (map[string]bool, error) {
	options := &envtest.CRDInstallOptions{Paths: []string{dir}, ErrorIfPathMissing: true}
	if err := envtest.ReadCRDFiles(options); err != nil {
		return nil, fmt.Errorf("read the CRDs of %s: %w", dir, err)
	}
	kinds := map[string]bool{}
	for _, crd := range options.CRDs {
		kinds[crd.Spec.Names.Kind] = true
	}
	return kinds, nil
}

func (c *Cluster) RemovedCRDs(ctx context.Context, dir string) ([]RemovedCRD, error) {
	options := &envtest.CRDInstallOptions{Paths: []string{dir}, ErrorIfPathMissing: true}
	if err := envtest.ReadCRDFiles(options); err != nil {
		return nil, fmt.Errorf("read the CRDs of %s: %w", dir, err)
	}
	keep := map[string]bool{}
	for _, crd := range options.CRDs {
		keep[crd.Name] = true
	}
	cl, err := c.client()
	if err != nil {
		return nil, err
	}
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(crdListGVK)
	if err := cl.List(ctx, list); err != nil {
		return nil, fmt.Errorf("list the CRDs: %w", err)
	}
	var out []RemovedCRD
	for _, crd := range list.Items {
		if keep[crd.GetName()] {
			continue
		}
		group, _, _ := unstructured.NestedString(crd.Object, "spec", "group")
		kind, _, _ := unstructured.NestedString(crd.Object, "spec", "names", "kind")
		versions, _, _ := unstructured.NestedSlice(crd.Object, "spec", "versions")
		count := 0
		for _, v := range versions {
			version, _ := v.(map[string]any)
			if storage, _ := version["storage"].(bool); !storage {
				continue
			}
			name, _ := version["name"].(string)
			objects, err := c.list(ctx, cl, schema.GroupVersionKind{Group: group, Version: name, Kind: kind})
			if err != nil {
				return nil, err
			}
			count = len(objects.Items)
		}
		out = append(out, RemovedCRD{Name: crd.GetName(), Kind: kind, Objects: count})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// CRDRejected is a CRD upgrade that the API server refuses, such as a CRD that drops a version
// that objects are stored in. Helm then fails, and the cluster keeps the old CRDs. It is a finding
// of the dry run, not a failure of the tool.
type CRDRejected struct{ Err error }

func (e *CRDRejected) Error() string {
	return "the API server refuses the CRD upgrade: " + e.Err.Error()
}
func (e *CRDRejected) Unwrap() error { return e.Err }

// SeedStoredVersions marks the storage version and every version that is no longer served as
// stored. A fresh API server stores objects only in the storage version of today, but a cluster
// that ran older releases can still hold objects in a version that a CRD stopped serving: the
// usual step before a version is removed. The API server refuses a CRD that drops a stored
// version. A served version that is not the storage version is left out, so a rollback that drops
// a version that only the new release added is not refused.
func (c *Cluster) SeedStoredVersions(ctx context.Context) error {
	cl, err := c.client()
	if err != nil {
		return err
	}
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(crdListGVK)
	if err := cl.List(ctx, list); err != nil {
		return fmt.Errorf("list the CRDs: %w", err)
	}
	for i := range list.Items {
		if err := c.seedStoredVersions(ctx, cl, list.Items[i].GetName()); err != nil {
			return err
		}
	}
	return nil
}

func (c *Cluster) seedStoredVersions(ctx context.Context, cl client.Client, name string) error {
	return retry.RetryOnConflict(retry.DefaultBackoff, func() error {
		obj := &unstructured.Unstructured{}
		obj.SetGroupVersionKind(schema.GroupVersionKind{Group: "apiextensions.k8s.io", Version: "v1", Kind: "CustomResourceDefinition"})
		if err := cl.Get(ctx, client.ObjectKey{Name: name}, obj); err != nil {
			return fmt.Errorf("read the CRD %s: %w", name, err)
		}
		versions, _, _ := unstructured.NestedSlice(obj.Object, "spec", "versions")
		var names []any
		for _, v := range versions {
			version, ok := v.(map[string]any)
			if !ok {
				continue
			}
			served, _ := version["served"].(bool)
			storage, _ := version["storage"].(bool)
			if storage || !served {
				names = append(names, version["name"])
			}
		}
		if err := unstructured.SetNestedSlice(obj.Object, names, "status", "storedVersions"); err != nil {
			return fmt.Errorf("set the stored versions of %s: %w", obj.GetName(), err)
		}
		// The error stays as it is, so RetryOnConflict sees a conflict.
		return cl.Status().Update(ctx, obj)
	})
}

// crd is what InstallCRDs compares of a CRD.
type crd struct {
	group   string
	schemas map[string]string // the JSON of the schema of each version
}

func (c *Cluster) crdSpecs(ctx context.Context) (map[string]crd, error) {
	cl, err := c.client()
	if err != nil {
		return nil, err
	}
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(crdListGVK)
	if err := cl.List(ctx, list); err != nil {
		return nil, fmt.Errorf("list the CRDs: %w", err)
	}
	out := map[string]crd{}
	for _, item := range list.Items {
		group, _, _ := unstructured.NestedString(item.Object, "spec", "group")
		versions, _, _ := unstructured.NestedSlice(item.Object, "spec", "versions")
		entry := crd{group: group, schemas: map[string]string{}}
		for _, v := range versions {
			if version, ok := v.(map[string]any); ok {
				name, _ := version["name"].(string)
				schema, err := json.Marshal(version["schema"])
				if err != nil {
					return nil, fmt.Errorf("encode the CRD %s: %w", item.GetName(), err)
				}
				entry.schemas[name] = string(schema)
			}
		}
		out[item.GetName()] = entry
	}
	return out, nil
}

// schemaHashes returns the URL of the OpenAPI v3 schema of each group version, such as
// "apis/coralogix.com/v1beta1". The URL holds a hash of the schema.
func (c *Cluster) schemaHashes() (map[string]string, error) {
	dc, err := discovery.NewDiscoveryClientForConfig(c.config)
	if err != nil {
		return nil, fmt.Errorf("make a discovery client: %w", err)
	}
	paths, err := dc.OpenAPIV3().Paths()
	if err != nil {
		return nil, fmt.Errorf("read the OpenAPI paths: %w", err)
	}
	out := map[string]string{}
	for path, gv := range paths {
		out[path] = gv.ServerRelativeURL()
	}
	return out, nil
}

// schemaWait is how long InstallCRDs waits for the API server to serve a new schema.
const schemaWait = time.Minute

func (c *Cluster) waitForSchemas(paths []string, old map[string]string) error {
	deadline := time.Now().Add(schemaWait)
	for len(paths) > 0 {
		current, err := c.schemaHashes()
		if err != nil {
			return err
		}
		var waiting []string
		for _, path := range paths {
			if current[path] == old[path] {
				waiting = append(waiting, path)
			}
		}
		paths = waiting
		if len(paths) == 0 {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the API server does not serve the new schema of %v after %s", paths, schemaWait)
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

var crdListGVK = schema.GroupVersionKind{Group: "apiextensions.k8s.io", Version: "v1", Kind: "CustomResourceDefinitionList"}

// client returns a new client. A new client finds kinds that a CRD installed after the last one.
func (c *Cluster) client() (client.Client, error) {
	cl, err := client.New(c.config, client.Options{})
	if err != nil {
		return nil, fmt.Errorf("make a client: %w", err)
	}
	return cl, nil
}

// LoadError is an object that the API server rejected, such as a field that the CRD does not
// allow. It is a finding of the dry run, not a failure of the tool.
type LoadError struct {
	Kind, Namespace, Name string
	Err                   error
}

// Load creates the namespaces and the objects. It returns the objects as the API server stored
// them, with the defaults of the CRD, and the objects that it rejected.
func (c *Cluster) Load(ctx context.Context, namespaces []string, objects []*unstructured.Unstructured) ([]*unstructured.Unstructured, []LoadError, error) {
	cl, err := c.client()
	if err != nil {
		return nil, nil, err
	}
	for _, ns := range namespaces {
		err := cl.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})
		if err != nil && !apierrors.IsAlreadyExists(err) {
			return nil, nil, fmt.Errorf("create namespace %s: %w", ns, err)
		}
	}
	var stored []*unstructured.Unstructured
	var rejected []LoadError
	for _, obj := range objects {
		obj := obj.DeepCopy()
		// Strict: a field that the CRD does not know is an error, not a field that the API server
		// drops without a word.
		if err := cl.Create(ctx, obj, strict); err != nil {
			if apierrors.IsInvalid(err) || apierrors.IsBadRequest(err) {
				rejected = append(rejected, LoadError{obj.GetKind(), obj.GetNamespace(), obj.GetName(), err})
				continue
			}
			// A kind that the CRDs do not serve, such as a kind that only a newer version has: the
			// CRDs reject the object as much as a field that they do not know.
			if meta.IsNoMatchError(err) {
				rejected = append(rejected, LoadError{obj.GetKind(), obj.GetNamespace(), obj.GetName(),
					fmt.Errorf("the CRDs serve no kind %s", obj.GroupVersionKind())})
				continue
			}
			return nil, nil, fmt.Errorf("create %s %s/%s: %w", obj.GetKind(), obj.GetNamespace(), obj.GetName(), err)
		}
		stored = append(stored, obj) // Create wrote the stored object into obj
	}
	return stored, rejected, nil
}

// strict makes the API server reject a field that the CRD does not know. (controller-runtime
// overwrites Raw.FieldValidation, so set it with this option.)
const strict = client.FieldValidation(metav1.FieldValidationStrict)

// CheckObjects sends a server-side dry-run Update of every object of the kinds, as it is stored.
// It returns the objects that the CRDs, as the API server serves them now, reject. After a CRD
// upgrade, such an object cannot be written: the operator cannot add a finalizer or a status, and
// a user cannot edit it without a fix.
func (c *Cluster) CheckObjects(ctx context.Context, gvks []schema.GroupVersionKind) ([]LoadError, error) {
	cl, err := c.client()
	if err != nil {
		return nil, err
	}
	var rejected []LoadError
	for _, gvk := range gvks {
		list, err := c.list(ctx, cl, gvk)
		if err != nil {
			return nil, err
		}
		for i := range list.Items {
			obj := &list.Items[i]
			err := cl.Update(ctx, obj, client.DryRunAll, strict)
			if err == nil {
				continue
			}
			if apierrors.IsInvalid(err) || apierrors.IsBadRequest(err) {
				rejected = append(rejected, LoadError{gvk.Kind, obj.GetNamespace(), obj.GetName(), err})
				continue
			}
			return nil, fmt.Errorf("check %s %s: %w", gvk.Kind, key(obj), err)
		}
	}
	return rejected, nil
}

// PlaceholderValue is the value of one key of a placeholder Secret: a URL that holds a hash of the
// namespace, the Secret, and the key. Each key has its own value, so a version that reads another
// key or another Secret sends another value, and the comparison shows it. The value is the same in
// every run and every version.
func PlaceholderValue(namespace, name, key string) string {
	sum := sha256.Sum256([]byte(namespace + "/" + name + "/" + key))
	return "https://upgrade-dryrun.invalid/" + hex.EncodeToString(sum[:6])
}

// CreateSecrets creates a placeholder Secret for each Secret that a CR reads. A snapshot holds no
// Secret, and the tool never loads one, so no real credential reaches the run.
func (c *Cluster) CreateSecrets(ctx context.Context, refs []snapshot.SecretRef) error {
	cl, err := c.client()
	if err != nil {
		return err
	}
	for _, ref := range refs {
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Namespace: ref.Namespace, Name: ref.Name},
			StringData: map[string]string{},
		}
		for _, key := range ref.Keys {
			secret.StringData[key] = PlaceholderValue(ref.Namespace, ref.Name, key)
		}
		if err := cl.Create(ctx, secret); err != nil {
			return fmt.Errorf("create the placeholder Secret %s/%s: %w", ref.Namespace, ref.Name, err)
		}
	}
	return nil
}

// ResetConditions deletes status.conditions of every object of the kinds, and keeps the other
// status fields, such as status.id. The operator then writes the conditions again, which shows
// that it handled the object in this phase. It returns the objects whose status the CRDs, as the
// API server serves them now, reject: the operator cannot write their status either.
func (c *Cluster) ResetConditions(ctx context.Context, gvks []schema.GroupVersionKind) ([]LoadError, error) {
	cl, err := c.client()
	if err != nil {
		return nil, err
	}
	var rejected []LoadError
	for _, gvk := range gvks {
		found, err := c.resetConditions(ctx, cl, gvk)
		if err != nil {
			return nil, err
		}
		rejected = append(rejected, found...)
	}
	return rejected, nil
}

func (c *Cluster) resetConditions(ctx context.Context, cl client.Client, gvk schema.GroupVersionKind) ([]LoadError, error) {
	list, err := c.list(ctx, cl, gvk)
	if err != nil {
		return nil, err
	}
	var rejected []LoadError
	for i := range list.Items {
		obj := &list.Items[i]
		if _, found, _ := unstructured.NestedFieldNoCopy(obj.Object, "status", "conditions"); !found {
			continue
		}
		unstructured.RemoveNestedField(obj.Object, "status", "conditions")
		if err := cl.Status().Update(ctx, obj); err != nil {
			if apierrors.IsInvalid(err) || apierrors.IsBadRequest(err) {
				rejected = append(rejected, LoadError{gvk.Kind, obj.GetNamespace(), obj.GetName(), fmt.Errorf("status: %w", err)})
				continue
			}
			return nil, fmt.Errorf("reset the conditions of %s %s/%s: %w", gvk.Kind, obj.GetNamespace(), obj.GetName(), err)
		}
	}
	return rejected, nil
}

// Specs returns the JSON of the spec of every object of the kind, by "namespace/name".
func (c *Cluster) Specs(ctx context.Context, gvk schema.GroupVersionKind) (map[string][]byte, error) {
	cl, err := c.client()
	if err != nil {
		return nil, err
	}
	list, err := c.list(ctx, cl, gvk)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for i := range list.Items {
		spec, err := json.Marshal(list.Items[i].Object["spec"])
		if err != nil {
			return nil, fmt.Errorf("encode the spec of %s: %w", key(&list.Items[i]), err)
		}
		out[key(&list.Items[i])] = spec
	}
	return out, nil
}

// SpecSchema returns the OpenAPI schema of the spec of the kind, as the API server serves it now.
// It returns nil when no CRD serves the kind.
func (c *Cluster) SpecSchema(ctx context.Context, gvk schema.GroupVersionKind) (map[string]any, error) {
	cl, err := c.client()
	if err != nil {
		return nil, err
	}
	crds := &unstructured.UnstructuredList{}
	crds.SetGroupVersionKind(crdListGVK)
	if err := cl.List(ctx, crds); err != nil {
		return nil, fmt.Errorf("list the CRDs: %w", err)
	}
	for _, crd := range crds.Items {
		group, _, _ := unstructured.NestedString(crd.Object, "spec", "group")
		kind, _, _ := unstructured.NestedString(crd.Object, "spec", "names", "kind")
		if group != gvk.Group || kind != gvk.Kind {
			continue
		}
		versions, _, _ := unstructured.NestedSlice(crd.Object, "spec", "versions")
		for _, v := range versions {
			version, _ := v.(map[string]any)
			if version["name"] != gvk.Version {
				continue
			}
			spec, found, _ := unstructured.NestedMap(version, "schema", "openAPIV3Schema", "properties", "spec")
			if !found {
				return nil, fmt.Errorf("the CRD of %s has no spec schema", gvk.Kind)
			}
			return spec, nil
		}
	}
	// No CRD serves the kind, such as a kind of the snapshot that only the new version has, before
	// the CRD upgrade. The kind has no objects, so no spec to compare.
	return nil, nil
}

func (c *Cluster) list(ctx context.Context, cl client.Client, gvk schema.GroupVersionKind) (*unstructured.UnstructuredList, error) {
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(gvk.GroupVersion().WithKind(gvk.Kind + "List"))
	if err := cl.List(ctx, list); err != nil {
		// A kind without a CRD has no objects, such as a kind of the snapshot that only the new
		// version serves, before the CRD upgrade.
		if meta.IsNoMatchError(err) {
			return list, nil
		}
		return nil, fmt.Errorf("list %s: %w", gvk.Kind, err)
	}
	sort.Slice(list.Items, func(i, j int) bool {
		return key(&list.Items[i]) < key(&list.Items[j])
	})
	return list, nil
}

func key(obj *unstructured.Unstructured) string {
	return obj.GetNamespace() + "/" + obj.GetName()
}

// The state of one object at the end of a phase.
const (
	StateSynced     = "synced"      // RemoteSynced is True for the current generation
	StateFailed     = "failed"      // RemoteSynced is False for the current generation
	StateNotHandled = "not handled" // no RemoteSynced condition for the current generation
)

// conditionRemoteSynced is the condition that the operator sets after each remote write.
const conditionRemoteSynced = "RemoteSynced"

// ObjectState is the state of one object at the end of a phase.
type ObjectState struct {
	Namespace, Name string
	State           string
	Reason          string // the reason of the condition; never its message, which can hold API text
	ID              string // status.id
}

// WaitOptions sets how long a phase can take.
type WaitOptions struct {
	Timeout time.Duration // the longest time of a phase
	// Deadline, when set, ends the wait instead of Timeout: a phase that waits more than once
	// shares one deadline.
	Deadline time.Time
	Settle   time.Duration // a phase with a failed object ends when no state changed for this time
	Poll     time.Duration
	// Abort, when set, is called at each poll. An error ends the wait, such as an operator that
	// stopped by itself.
	Abort func() error
	// Panicked, when set, tells whether the reconcile of an object panicked. Such an object never
	// gets a condition, so it counts as handled: the phase ends without its full timeout.
	Panicked func(kind, namespace, name string) (bool, error)
}

// WaitForPhase waits until the operator handled every object of the kinds, and returns the state
// of each object by kind. A phase ends when every object is synced, or when every object has a
// condition and no state changed for Settle (a failed object can still recover on a retry), or at
// Timeout.
func (c *Cluster) WaitForPhase(ctx context.Context, gvks []schema.GroupVersionKind, opts WaitOptions) (map[schema.GroupVersionKind][]ObjectState, error) {
	cl, err := c.client()
	if err != nil {
		return nil, err
	}
	deadline := opts.Deadline
	if deadline.IsZero() {
		deadline = time.Now().Add(opts.Timeout)
	}
	var last []ObjectState
	lastChange := time.Now()
	for {
		if opts.Abort != nil {
			if err := opts.Abort(); err != nil {
				return nil, err
			}
		}
		byKind := map[schema.GroupVersionKind][]ObjectState{}
		var states []ObjectState
		for _, gvk := range gvks {
			kindStates, err := c.states(ctx, cl, gvk)
			if err != nil {
				return nil, err
			}
			byKind[gvk] = kindStates
			states = append(states, kindStates...)
		}
		if !sameStates(states, last) {
			last = states
			lastChange = time.Now()
		}
		synced, handled := count(states)
		if handled < len(states) && opts.Panicked != nil {
			panicked, err := countPanicked(byKind, opts.Panicked)
			if err != nil {
				return nil, err
			}
			handled += panicked
		}
		if synced == len(states) ||
			(handled == len(states) && time.Since(lastChange) >= opts.Settle) ||
			time.Now().After(deadline) {
			return byKind, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(opts.Poll):
		}
	}
}

// States returns the state of every object of the kind.
func (c *Cluster) States(ctx context.Context, gvk schema.GroupVersionKind) ([]ObjectState, error) {
	cl, err := c.client()
	if err != nil {
		return nil, err
	}
	return c.states(ctx, cl, gvk)
}

func (c *Cluster) states(ctx context.Context, cl client.Client, gvk schema.GroupVersionKind) ([]ObjectState, error) {
	list, err := c.list(ctx, cl, gvk)
	if err != nil {
		return nil, err
	}
	states := make([]ObjectState, 0, len(list.Items))
	for i := range list.Items {
		states = append(states, stateOf(&list.Items[i]))
	}
	return states, nil
}

func stateOf(obj *unstructured.Unstructured) ObjectState {
	state := ObjectState{Namespace: obj.GetNamespace(), Name: obj.GetName(), State: StateNotHandled}
	state.ID, _, _ = unstructured.NestedString(obj.Object, "status", "id")
	conditions, _, _ := unstructured.NestedSlice(obj.Object, "status", "conditions")
	for _, item := range conditions {
		condition, ok := item.(map[string]any)
		if !ok || condition["type"] != conditionRemoteSynced {
			continue
		}
		observed, _, _ := unstructured.NestedInt64(condition, "observedGeneration")
		if observed != obj.GetGeneration() {
			continue
		}
		state.Reason, _ = condition["reason"].(string)
		switch condition["status"] {
		case string(metav1.ConditionTrue):
			state.State = StateSynced
		case string(metav1.ConditionFalse):
			state.State = StateFailed
		}
	}
	return state
}

// countPanicked counts the objects without a condition whose reconcile panicked.
func countPanicked(byKind map[schema.GroupVersionKind][]ObjectState, panicked func(kind, namespace, name string) (bool, error)) (int, error) {
	n := 0
	for gvk, states := range byKind {
		for _, s := range states {
			if s.State != StateNotHandled {
				continue
			}
			found, err := panicked(gvk.Kind, s.Namespace, s.Name)
			if err != nil {
				return 0, err
			}
			if found {
				n++
			}
		}
	}
	return n, nil
}

func count(states []ObjectState) (synced, handled int) {
	for _, s := range states {
		if s.State == StateSynced {
			synced++
		}
		if s.State != StateNotHandled {
			handled++
		}
	}
	return synced, handled
}

func sameStates(a, b []ObjectState) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Metadata returns the finalizers, labels, and annotations of every object of the kinds, as JSON,
// by "Kind/namespace/name". The operator owns its finalizer: a new version that renames it leaves
// the old one on each object, and a delete then waits forever.
func (c *Cluster) Metadata(ctx context.Context, gvks []schema.GroupVersionKind) (map[string][]byte, error) {
	cl, err := c.client()
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, gvk := range gvks {
		list, err := c.list(ctx, cl, gvk)
		if err != nil {
			return nil, err
		}
		for i := range list.Items {
			obj := &list.Items[i]
			data, err := json.Marshal(map[string]any{
				"finalizers":  obj.GetFinalizers(),
				"labels":      obj.GetLabels(),
				"annotations": obj.GetAnnotations(),
			})
			if err != nil {
				return nil, fmt.Errorf("encode the metadata of %s: %w", key(obj), err)
			}
			out[gvk.Kind+"/"+key(obj)] = data
		}
	}
	return out, nil
}

// Leftover is an object that is still there after the tool deleted it.
type Leftover struct {
	Kind, Namespace, Name string
	Finalizers            []string
}

// DeleteAll deletes every object of the kinds, and waits until they are gone, or until no object
// went away for Settle, or until Timeout. It returns the objects that are still there.
func (c *Cluster) DeleteAll(ctx context.Context, gvks []schema.GroupVersionKind, opts WaitOptions) ([]Leftover, error) {
	cl, err := c.client()
	if err != nil {
		return nil, err
	}
	for _, gvk := range gvks {
		list, err := c.list(ctx, cl, gvk)
		if err != nil {
			return nil, err
		}
		for i := range list.Items {
			if err := cl.Delete(ctx, &list.Items[i]); err != nil && !apierrors.IsNotFound(err) {
				return nil, fmt.Errorf("delete %s %s: %w", gvk.Kind, key(&list.Items[i]), err)
			}
		}
	}
	deadline := time.Now().Add(opts.Timeout)
	lastCount, lastChange := -1, time.Now()
	for {
		if opts.Abort != nil {
			if err := opts.Abort(); err != nil {
				return nil, err
			}
		}
		var left []Leftover
		for _, gvk := range gvks {
			list, err := c.list(ctx, cl, gvk)
			if err != nil {
				return nil, err
			}
			for i := range list.Items {
				obj := &list.Items[i]
				left = append(left, Leftover{gvk.Kind, obj.GetNamespace(), obj.GetName(), obj.GetFinalizers()})
			}
		}
		if len(left) != lastCount {
			lastCount, lastChange = len(left), time.Now()
		}
		if len(left) == 0 || time.Since(lastChange) >= opts.Settle || time.Now().After(deadline) {
			return left, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(opts.Poll):
		}
	}
}
