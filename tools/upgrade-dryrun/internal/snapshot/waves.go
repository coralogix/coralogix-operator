package snapshot

import (
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// Waves splits the objects into load waves. An object goes into a later wave than each object of
// the list that it names in a "resourceRef" ({name, namespace}; the namespace of the object when
// it names none). The dry run loads a wave when the operator handled the waves before it.
//
// A real apply creates every object at once, and an operator can then read a referenced CR before
// it has a status id. What it sends then depends on timing (v2.11.0 sent an empty flow item), so
// two runs would differ. In waves, every referenced object is synced first, and each run sends the
// same requests.
//
// The walk does not depend on the CRD schema. A reference names no kind, so an object depends on
// every other object of the name, of any kind: an Alert "x" that refers to the SLO "x" waits for
// it. A wrong guess only adds a wave. An object in a reference cycle goes into the last wave.
func Waves(objects []*unstructured.Unstructured) [][]*unstructured.Unstructured {
	// A reference names no kind, so it depends on every other object of that name.
	index := map[string][]int{}
	for i, obj := range objects {
		key := obj.GetNamespace() + "/" + obj.GetName()
		index[key] = append(index[key], i)
	}
	deps := make([][]int, len(objects))
	for i, obj := range objects {
		collectResourceRefs(obj.Object["spec"], false, func(namespace, name string) {
			if namespace == "" {
				namespace = obj.GetNamespace()
			}
			for _, j := range index[namespace+"/"+name] {
				if j != i {
					deps[i] = append(deps[i], j)
				}
			}
		})
	}

	// depth is 0 for an object with no reference in the list, and 1 more than its deepest
	// reference otherwise. An object in a cycle, or that depends on one, has no depth (-1) and goes
	// into the last wave.
	const visiting, cyclic = -2, -1
	depth := make([]int, len(objects))
	done := make([]bool, len(objects))
	var depthOf func(i int) int
	depthOf = func(i int) int {
		if done[i] {
			return depth[i]
		}
		if depth[i] == visiting {
			return cyclic
		}
		depth[i] = visiting
		d := 0
		for _, j := range deps[i] {
			dj := depthOf(j)
			if dj == cyclic {
				d = cyclic
				break
			}
			d = max(d, dj+1)
		}
		depth[i], done[i] = d, true
		return d
	}
	last := 0
	for i := range objects {
		last = max(last, depthOf(i))
	}
	for i := range depth {
		if depth[i] == cyclic {
			depth[i] = last + 1
		}
	}
	last++
	var waves [][]*unstructured.Unstructured
	compact := map[int]int{} // depth -> wave, without empty waves
	for d := 0; d <= last; d++ {
		for i, obj := range objects {
			if depth[i] != d {
				continue
			}
			w, ok := compact[d]
			if !ok {
				w = len(waves)
				compact[d] = w
				waves = append(waves, nil)
			}
			waves[w] = append(waves[w], obj)
		}
	}
	return waves
}

// Blocker holds back the objects that refer to a blocked object, such as one that the CRD
// rejected: such an object fails in every phase for a reason that the run left out on purpose.
type Blocker struct{ keys map[string]bool }

// NewBlocker returns a blocker with no blocked object.
func NewBlocker() *Blocker { return &Blocker{keys: map[string]bool{}} }

// Block blocks the object of the namespace and name, of any kind.
func (b *Blocker) Block(namespace, name string) { b.keys[namespace+"/"+name] = true }

// Holds tells whether the object refers to a blocked object, and then blocks it too, so that the
// objects that refer to it are held as well. Waves load referenced objects first, so one pass over
// the waves holds every object that depends on a blocked one.
func (b *Blocker) Holds(obj *unstructured.Unstructured) bool {
	held := false
	collectResourceRefs(obj.Object["spec"], false, func(namespace, name string) {
		if namespace == "" {
			namespace = obj.GetNamespace()
		}
		// A blocked name of another kind counts too: an Alert "x" that refers to the rejected
		// webhook "x" is held. Holds never sees a blocked object itself, which never loaded.
		if b.keys[namespace+"/"+name] {
			held = true
		}
	})
	if held {
		b.Block(obj.GetNamespace(), obj.GetName())
	}
	return held
}

func collectResourceRefs(value any, inRef bool, add func(namespace, name string)) {
	switch v := value.(type) {
	case map[string]any:
		if inRef {
			if name, ok := v["name"].(string); ok && name != "" {
				namespace, _ := v["namespace"].(string)
				add(namespace, name)
			}
		}
		for key, child := range v {
			collectResourceRefs(child, key == "resourceRef", add)
		}
	case []any:
		for _, child := range v {
			collectResourceRefs(child, false, add)
		}
	}
}
