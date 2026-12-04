package main

import (
	"path/filepath"
	"testing"
)

// Each operator runs in a directory of its phase, so a relative --work-dir must become absolute.
func TestMakeWorkDirIsAbsolute(t *testing.T) {
	t.Chdir(t.TempDir())
	dir, cleanup, err := makeWorkDir(options{workDir: "run"})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if !filepath.IsAbs(dir) || filepath.Base(dir) != "run" {
		t.Errorf("work directory %q, want an absolute path that ends in run", dir)
	}
}
