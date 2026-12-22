// Command crd-size-check fails when a CRD is too large for a client-side apply.
//
// A client-side apply (kubectl apply, make install, or Argo CD without server-side apply) stores
// the whole object as compact JSON in an annotation. The API server rejects an object whose
// annotations hold more than 256 KiB with "metadata.annotations: Too long". The YAML file is much
// larger than that JSON, because of its indentation, so its size says nothing about the limit.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/yaml"
)

// annotationsLimit is the limit of the API server on the keys and values of all annotations.
const annotationsLimit = 256 * 1024

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(dirs []string) error {
	if len(dirs) != 1 {
		return fmt.Errorf("usage: crd-size-check <CRD directory>")
	}
	files, err := filepath.Glob(filepath.Join(dirs[0], "*.yaml"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no CRD files in %s", dirs[0])
	}

	tooLarge := 0
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		size, err := appliedAnnotationsSize(data)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		if size > annotationsLimit {
			fmt.Printf("CRD file %s needs %d bytes of annotations in a client-side apply, more than the limit of %d bytes.\n",
				file, size, annotationsLimit)
			tooLarge++
		}
	}
	if tooLarge > 0 {
		return fmt.Errorf("validation failed with %d error(s): shorten the descriptions of the kind, or split it", tooLarge)
	}
	fmt.Printf("All CRDs fit in the annotation limit of %d bytes.\n", annotationsLimit)
	return nil
}

// appliedAnnotationsSize returns the size of the annotations of the object after a client-side apply.
func appliedAnnotationsSize(data []byte) (int, error) {
	compact, err := yaml.YAMLToJSON(data)
	if err != nil {
		return 0, err
	}
	var object metav1.PartialObjectMetadata
	if err := yaml.Unmarshal(data, &object); err != nil {
		return 0, err
	}
	size := len(corev1.LastAppliedConfigAnnotation) + len(compact)
	for key, value := range object.Annotations {
		size += len(key) + len(value)
	}
	return size, nil
}
