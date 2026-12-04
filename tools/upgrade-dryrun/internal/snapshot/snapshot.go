// Package snapshot reads the custom resources that a dry run loads.
//
// A snapshot is the YAML of `kubectl get <kinds> -A -o yaml` (a List), or YAML documents separated
// by "---". The package keeps only what a user writes: it removes the status and the fields that
// the API server owns, so the operator under test starts from the spec alone.
package snapshot

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	"sigs.k8s.io/yaml"
)

// Group is the API group of the Coralogix custom resources.
const Group = "coralogix.com"

// CheckedKind is the kind whose requests the dry run compares.
const CheckedKind = "Alert"

// DefaultNamespace is the namespace of an object that names none.
const DefaultNamespace = "default"

// Snapshot holds the objects to load, in load order.
type Snapshot struct {
	Objects []*unstructured.Unstructured
}

// Read reads and cleans a snapshot file.
func Read(path string) (*Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read snapshot: %w", err)
	}
	return Parse(data)
}

// Parse reads and cleans snapshot YAML.
func Parse(data []byte) (*Snapshot, error) {
	reader := utilyaml.NewYAMLReader(bufio.NewReader(bytes.NewReader(data)))
	var objects []*unstructured.Unstructured
	for {
		doc, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read snapshot document: %w", err)
		}
		docObjects, err := parseDocument(doc)
		if err != nil {
			return nil, err
		}
		objects = append(objects, docObjects...)
	}

	snap := &Snapshot{}
	for _, obj := range objects {
		if obj.GroupVersionKind().Group != Group {
			continue // a Namespace, a Secret, and other objects are not loaded
		}
		clean(obj)
		snap.Objects = append(snap.Objects, obj)
	}
	if len(snap.Objects) == 0 {
		return nil, errors.New("the snapshot has no coralogix.com objects")
	}
	// Referenced kinds first, so that an Alert finds them; the order is stable.
	sort.SliceStable(snap.Objects, func(i, j int) bool {
		return snap.Objects[i].GetKind() != CheckedKind && snap.Objects[j].GetKind() == CheckedKind
	})
	return snap, nil
}

func parseDocument(doc []byte) ([]*unstructured.Unstructured, error) {
	var content map[string]any
	if err := yaml.Unmarshal(doc, &content); err != nil {
		return nil, fmt.Errorf("decode snapshot document: %w", err)
	}
	if len(content) == 0 {
		return nil, nil
	}
	obj := &unstructured.Unstructured{Object: content}
	if !obj.IsList() {
		return []*unstructured.Unstructured{obj}, nil
	}
	list, err := obj.ToList()
	if err != nil {
		return nil, fmt.Errorf("decode snapshot list: %w", err)
	}
	out := make([]*unstructured.Unstructured, 0, len(list.Items))
	for i := range list.Items {
		out = append(out, &list.Items[i])
	}
	return out, nil
}

// serverOwnedMetadata are the metadata fields that the API server writes.
var serverOwnedMetadata = []string{
	"uid", "resourceVersion", "generation", "creationTimestamp", "deletionTimestamp",
	"deletionGracePeriodSeconds", "managedFields", "ownerReferences", "finalizers", "selfLink",
}

const lastAppliedAnnotation = "kubectl.kubernetes.io/last-applied-configuration"

func clean(obj *unstructured.Unstructured) {
	unstructured.RemoveNestedField(obj.Object, "status")
	for _, field := range serverOwnedMetadata {
		unstructured.RemoveNestedField(obj.Object, "metadata", field)
	}
	if annotations := obj.GetAnnotations(); annotations != nil {
		delete(annotations, lastAppliedAnnotation)
		if len(annotations) == 0 {
			annotations = nil
		}
		obj.SetAnnotations(annotations)
	}
	if obj.GetNamespace() == "" {
		obj.SetNamespace(DefaultNamespace)
	}
}

// Namespaces returns the namespaces of the objects, sorted.
func (s *Snapshot) Namespaces() []string {
	seen := map[string]bool{}
	for _, obj := range s.Objects {
		seen[obj.GetNamespace()] = true
	}
	out := make([]string, 0, len(seen))
	for ns := range seen {
		out = append(out, ns)
	}
	sort.Strings(out)
	return out
}

// Kinds returns the kinds of the objects, sorted.
func (s *Snapshot) Kinds() []string {
	seen := map[string]bool{}
	for _, obj := range s.Objects {
		seen[obj.GetKind()] = true
	}
	out := make([]string, 0, len(seen))
	for kind := range seen {
		out = append(out, kind)
	}
	sort.Strings(out)
	return out
}

// Count returns the number of objects of the kind.
func (s *Snapshot) Count(kind string) int {
	n := 0
	for _, obj := range s.Objects {
		if obj.GetKind() == kind {
			n++
		}
	}
	return n
}

// BackendNames returns every name under a "backendRef" object of any spec, sorted. A CR uses such
// a name to point at an object of the backend that no CR creates, such as a webhook. The fake
// answers name lookups with these names. The walk does not depend on the CRD schema, so a new
// reference field of a new version needs no change here.
func (s *Snapshot) BackendNames() []string {
	seen := map[string]bool{}
	for _, obj := range s.Objects {
		collectBackendNames(obj.Object["spec"], false, seen)
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func collectBackendNames(value any, inBackendRef bool, seen map[string]bool) {
	switch v := value.(type) {
	case map[string]any:
		if inBackendRef {
			if name, ok := v["name"].(string); ok && name != "" {
				seen[name] = true
			}
		}
		for key, child := range v {
			collectBackendNames(child, key == "backendRef", seen)
		}
	case []any:
		for _, child := range v {
			collectBackendNames(child, false, seen)
		}
	}
}

// SecretRef names a Secret that a CR reads, and the keys that it reads.
type SecretRef struct {
	Namespace string
	Name      string
	Keys      []string
}

// SecretRefs returns every Secret key that a spec names, sorted. A reference is an object with a
// string "name" and "key", below a field whose name holds "secret", such as urlSecretKeyRef or
// headersFromSecret. The walk does not depend on the CRD schema, so a new Secret field of a new
// version needs no change here. A Secret is read in the namespace of its CR.
func (s *Snapshot) SecretRefs() []SecretRef {
	keys := map[[2]string]map[string]bool{}
	for _, obj := range s.Objects {
		collectSecretRefs(obj.Object["spec"], false, func(name, key string) {
			id := [2]string{obj.GetNamespace(), name}
			if keys[id] == nil {
				keys[id] = map[string]bool{}
			}
			keys[id][key] = true
		})
	}
	out := make([]SecretRef, 0, len(keys))
	for id, set := range keys {
		ref := SecretRef{Namespace: id[0], Name: id[1]}
		for key := range set {
			ref.Keys = append(ref.Keys, key)
		}
		sort.Strings(ref.Keys)
		out = append(out, ref)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Namespace != out[j].Namespace {
			return out[i].Namespace < out[j].Namespace
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func collectSecretRefs(value any, inSecret bool, add func(name, key string)) {
	switch v := value.(type) {
	case map[string]any:
		if inSecret {
			name, okName := v["name"].(string)
			key, okKey := v["key"].(string)
			if okName && okKey && name != "" && key != "" {
				add(name, key)
				return
			}
		}
		for field, child := range v {
			collectSecretRefs(child, inSecret || strings.Contains(strings.ToLower(field), "secret"), add)
		}
	case []any:
		for _, child := range v {
			collectSecretRefs(child, inSecret, add)
		}
	}
}
