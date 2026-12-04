package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"
)

// TestCIMatrixHoldsEveryTest: CI runs each slow test (build tag dryrun) in its own job of a matrix.
// A test, or a version of TestSameVersion, that no job of the matrix selects would never run.
func TestCIMatrixHoldsEveryTest(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/upgrade-dryrun.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			Strategy struct {
				Matrix struct {
					Include []struct{ Test, Run string }
				}
			}
		}
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	var patterns []string
	for _, item := range workflow.Jobs["run-tests"].Strategy.Matrix.Include {
		patterns = append(patterns, item.Run)
	}
	if len(patterns) == 0 {
		t.Fatal("the job run-tests has no matrix")
	}
	selected := func(name string) bool {
		levels := strings.Split(name, "/")
		for _, pattern := range patterns {
			parts := strings.Split(pattern, "/")
			if len(parts) > len(levels) {
				continue
			}
			all := true
			for i, part := range parts {
				all = all && regexp.MustCompile(part).MatchString(levels[i])
			}
			if all {
				return true
			}
		}
		return false
	}

	var names []string
	funcs := regexp.MustCompile(`(?m)^func (Test\w+)\(t \*testing\.T\)`)
	for _, file := range []string{"run_test.go", "internal/kube/cluster_test.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range funcs.FindAllStringSubmatch(string(src), -1) {
			if m[1] != "TestSameVersion" { // its versions are checked below
				names = append(names, m[1])
			}
		}
		if file == "run_test.go" {
			// A job runs one version of TestSameVersion, so each version needs its own job.
			versions := regexp.MustCompile(`(?s)func TestSameVersion.*?range \[\]string\{([^}]*)\}`).FindStringSubmatch(string(src))
			if versions == nil {
				t.Fatal("the versions of TestSameVersion are not found")
			}
			for _, v := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(versions[1], -1) {
				names = append(names, "TestSameVersion/"+v[1])
			}
		}
	}
	for _, name := range names {
		if !selected(name) {
			t.Errorf("no job of the matrix of run-tests in .github/workflows/upgrade-dryrun.yaml runs %s", name)
		}
	}
}
