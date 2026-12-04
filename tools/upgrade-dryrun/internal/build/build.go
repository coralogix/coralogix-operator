// Package build makes the operator binary and the CRDs of one version from a git ref.
package build

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Version is one operator version, ready to run.
type Version struct {
	Ref string // the ref that the user gave, such as v2.1.0
	// Repo and Commit name the commit of a version that the tool built from a git ref. They are
	// empty for a version from files.
	Repo, Commit string
	Binary       string // the operator binary
	CRDsDir      string // the directory of the CRD YAML files
	// Role is the file of the ClusterRole that the operator gets: the chart ClusterRole, or
	// config/rbac/role.yaml. Every version has one: the operator never runs as a cluster admin.
	Role string
	// Kinds are the kinds of the CRDs of the version: the kinds that it reconciles. Nil when they
	// are not read yet; then every kind counts.
	Kinds map[string]bool
}

// Handles tells whether the version reconciles the kind.
func (v *Version) Handles(kind string) bool {
	return v.Kinds == nil || v.Kinds[kind]
}

// FromRef builds the operator at a git ref of the repository. It checks the ref out into a
// temporary worktree, so the working tree of the user does not change. It keeps the result in
// cacheDir by commit and Go version, so a second run of the same commit does not build again.
func FromRef(ctx context.Context, repo, ref, cacheDir string) (*Version, error) {
	commit, err := git(ctx, repo, "rev-parse", "--verify", ref+"^{commit}")
	if err != nil {
		return nil, fmt.Errorf("find git ref %q: %w", ref, err)
	}
	goVersion, err := goEnv(ctx, repo, "GOVERSION")
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(cacheDir, commit+"-"+goVersion)
	v := &Version{Ref: ref, Repo: repo, Commit: commit, Binary: filepath.Join(dir, "manager"),
		CRDsDir: filepath.Join(dir, "crds"), Role: filepath.Join(dir, "chart-role.yaml")}
	if exists(v.Binary) && exists(v.CRDsDir) {
		return v, saveRole(ctx, repo, commit, v.Role)
	}

	worktree, err := os.MkdirTemp("", "upgrade-dryrun-src-")
	if err != nil {
		return nil, fmt.Errorf("make a worktree directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(worktree) }()
	// A run that was killed leaves its worktree registered; prune forgets the ones that are gone.
	if _, err := git(ctx, repo, "worktree", "prune"); err != nil {
		return nil, fmt.Errorf("prune git worktrees: %w", err)
	}
	if _, err := git(ctx, repo, "worktree", "add", "--detach", "--force", worktree, commit); err != nil {
		return nil, fmt.Errorf("check out %s: %w", ref, err)
	}
	defer func() { _, _ = git(context.Background(), repo, "worktree", "remove", "--force", worktree) }()

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("make the cache directory: %w", err)
	}
	build := exec.CommandContext(ctx, "go", "build", "-o", v.Binary+".tmp", "./cmd")
	build.Dir = worktree
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if _, set := os.LookupEnv("GOTOOLCHAIN"); !set {
		// A tag can need a newer Go than the local one; auto downloads it.
		build.Env = append(build.Env, "GOTOOLCHAIN=auto")
	}
	if out, err := build.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("build the operator at %s: %w\n%s", ref, err, out)
	}
	// A build that stopped between the two renames below leaves the CRDs without the binary.
	for _, stale := range []string{v.CRDsDir + ".tmp", v.CRDsDir} {
		if err := os.RemoveAll(stale); err != nil {
			return nil, fmt.Errorf("remove the stale CRDs of %s: %w", ref, err)
		}
	}
	if err := copyDir(filepath.Join(worktree, "config", "crd", "bases"), v.CRDsDir+".tmp"); err != nil {
		return nil, fmt.Errorf("copy the CRDs of %s: %w", ref, err)
	}
	// Rename last, so an interrupted build never leaves a half cache entry.
	if err := os.Rename(v.CRDsDir+".tmp", v.CRDsDir); err != nil {
		return nil, fmt.Errorf("save the CRDs of %s: %w", ref, err)
	}
	if err := os.Rename(v.Binary+".tmp", v.Binary); err != nil {
		return nil, fmt.Errorf("save the operator of %s: %w", ref, err)
	}
	return v, saveRole(ctx, repo, commit, v.Role)
}

// The ClusterRole of the operator in the repository. A Helm install gives the operator the role of
// the chart, which is kept apart from the kubebuilder role, so the chart role comes first.
const (
	chartRolePath = "charts/coralogix-operator/templates/cluster_role.yaml"
	rolePath      = "config/rbac/role.yaml"
)

// saveRole writes the ClusterRole of the commit to path, once: the role of the Helm chart, or the
// kubebuilder role when the commit has no chart.
func saveRole(ctx context.Context, repo, commit, path string) error {
	if exists(path) {
		return nil
	}
	role, err := git(ctx, repo, "show", commit+":"+chartRolePath)
	if err != nil {
		role, err = git(ctx, repo, "show", commit+":"+rolePath)
	}
	if err != nil {
		return fmt.Errorf("read the RBAC role of %s: %w", commit, err)
	}
	if err := os.WriteFile(path+".tmp", []byte(role+"\n"), 0o644); err != nil {
		return fmt.Errorf("save the RBAC role: %w", err)
	}
	return os.Rename(path+".tmp", path)
}

// FromFiles uses an operator binary, a CRD directory, and a role file that the user built. With no
// role file, the role is the chart ClusterRole of the checkout whose config/crd/bases is the CRD
// directory, or its config/rbac/role.yaml. A version without a role is an error.
//
// The paths become absolute: the operator runs in a directory of its phase, where a relative path
// would name another file.
func FromFiles(binary, crdsDir, role string) (*Version, error) {
	if !exists(binary) {
		return nil, fmt.Errorf("operator binary %s not found", binary)
	}
	if !exists(crdsDir) {
		return nil, fmt.Errorf("CRD directory %s not found", crdsDir)
	}
	absBinary, err := filepath.Abs(binary)
	if err != nil {
		return nil, fmt.Errorf("operator binary %s: %w", binary, err)
	}
	absCRDs, err := filepath.Abs(crdsDir)
	if err != nil {
		return nil, fmt.Errorf("CRD directory %s: %w", crdsDir, err)
	}
	v := &Version{Ref: binary, Binary: absBinary, CRDsDir: absCRDs}
	if role != "" {
		if !exists(role) {
			return nil, fmt.Errorf("RBAC role %s not found", role)
		}
		if v.Role, err = filepath.Abs(role); err != nil {
			return nil, fmt.Errorf("RBAC role %s: %w", role, err)
		}
		return v, nil
	}
	checkout := filepath.Join(absCRDs, "..", "..", "..")
	for _, candidate := range []string{chartRolePath, rolePath} {
		if path := filepath.Join(checkout, candidate); exists(path) {
			v.Role = path
			return v, nil
		}
	}
	return nil, fmt.Errorf("no ClusterRole for %s: the CRD directory %s is not config/crd/bases of a checkout; "+
		"pass the role file (%s or %s of the same version)", binary, crdsDir, chartRolePath, rolePath)
}

// RepoRoot returns the root of the git repository that holds dir.
func RepoRoot(ctx context.Context, dir string) (string, error) {
	return git(ctx, dir, "rev-parse", "--show-toplevel")
}

func goEnv(ctx context.Context, dir, name string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", "env", name)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go env %s: %w", name, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Git runs git in dir and returns its output.
func Git(ctx context.Context, dir string, args ...string) (string, error) {
	return git(ctx, dir, args...)
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func copyDir(from, to string) error {
	_ = os.RemoveAll(to)
	if err := os.MkdirAll(to, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		return err
	}
	copied := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(from, entry.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(to, entry.Name()), data, 0o644); err != nil {
			return err
		}
		copied++
	}
	if copied == 0 {
		return errors.New("no CRD files")
	}
	return nil
}

// chartDefaultConditions holds each condition of the chart ClusterRole that the tool knows, with
// its value under the chart defaults. The tool runs each operator with its default flags, as a
// Helm install with the default values does.
var chartDefaultConditions = map[string]bool{
	// coralogixOperator.secrets.access defaults to "all": the role holds the Secret rule.
	`{{- if eq (include "coralogixOperator.secretAccess" .) "all" }}`: true,
}

// PlainRole turns the chart ClusterRole into plain YAML. Its metadata is templated (the name and
// the labels), and a rule can sit in a condition of chartDefaultConditions: PlainRole keeps the
// rule when the condition holds under the chart defaults. Any other template is an error, so a
// rule that depends on a chart value is never dropped without a word.
func PlainRole(role string) (string, error) {
	var out []string
	inMetadata := false
	var conditions []bool // the open conditions, innermost last
	for _, line := range strings.Split(role, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "metadata:"):
			inMetadata = true
		case line != "" && !strings.HasPrefix(line, " "):
			inMetadata = false
		}
		if value, known := chartDefaultConditions[trimmed]; known {
			conditions = append(conditions, value)
			continue
		}
		if trimmed == "{{- end }}" && len(conditions) > 0 {
			conditions = conditions[:len(conditions)-1]
			continue
		}
		if !strings.Contains(line, "{{") {
			if !slices.Contains(conditions, false) {
				out = append(out, line)
			}
			continue
		}
		if !inMetadata {
			return "", fmt.Errorf("the chart ClusterRole has a template outside its metadata: %s", trimmed)
		}
		if strings.HasPrefix(trimmed, "name:") {
			out = append(out, "  name: coralogix-operator")
		}
	}
	if len(conditions) > 0 {
		return "", errors.New("the chart ClusterRole has a condition without an end")
	}
	return strings.Join(out, "\n"), nil
}
