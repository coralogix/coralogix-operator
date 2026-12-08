package generator

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

const schemaApprovalsFile = "tools/opgen/approved-schema-changes.yaml"

type schemaApproval struct {
	Kind   string `yaml:"kind"`
	Path   string `yaml:"path"`
	Before string `yaml:"before"`
	After  string `yaml:"after"`
	Reason string `yaml:"reason"`
}

type schemaApprovals struct {
	Changes []schemaApproval `yaml:"changes"`
}

type schemaChange struct {
	Kind, Path, Before, After string
}

// CheckReleasedSchema compares rules on existing CRD paths with the PR base. New paths are free.
// It returns the approvals that the base already holds (see matchApprovals), which a PR may remove.
func CheckReleasedSchema(start, base string) ([]string, error) {
	root, err := operatorRoot(start)
	if err != nil {
		return nil, err
	}
	if base == "" {
		return nil, fmt.Errorf("the base commit is required")
	}
	verify := exec.Command("git", "rev-parse", "--verify", base+"^{commit}")
	verify.Dir = root
	if output, err := verify.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("verify base commit: %w: %s", err, strings.TrimSpace(string(output)))
	}
	kinds, err := readKinds(root)
	if err != nil {
		return nil, err
	}
	approvals, err := readSchemaApprovals(filepath.Join(root, schemaApprovalsFile))
	if err != nil {
		return nil, err
	}
	var changes []schemaChange
	baseHashes := map[string]string{}
	for _, kind := range kinds {
		path := "config/crd/bases/coralogix.com_" + plural(kind.Kind) + ".yaml"
		old, err := gitFile(root, base, path)
		if err != nil {
			return nil, err
		}
		if old == nil {
			continue // a new CRD has no released fields
		}
		current, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		before, err := crdVersions(old)
		if err != nil {
			return nil, fmt.Errorf("base %s: %w", path, err)
		}
		after, err := crdVersions(current)
		if err != nil {
			return nil, fmt.Errorf("current %s: %w", path, err)
		}
		for version, oldSpec := range before {
			newSpec := after[version]
			specPath := "spec.versions." + version + ".schema.openAPIV3Schema.properties.spec"
			if err := compareSchema(kind.Kind, specPath, oldSpec, newSpec, &changes); err != nil {
				return nil, fmt.Errorf("compare %s: %w", path, err)
			}
			if err := collectRuleHashes(kind.Kind, specPath, oldSpec, baseHashes); err != nil {
				return nil, fmt.Errorf("base %s: %w", path, err)
			}
		}
	}
	rejected, landed := matchApprovals(changes, approvals.Changes, baseHashes)
	if len(rejected) != 0 {
		return landed, fmt.Errorf("released CRD rules changed; review each change and add its hashes and reason to %s:\n%s", schemaApprovalsFile, strings.Join(rejected, "\n"))
	}
	return landed, nil
}

// matchApprovals checks each change against the approvals. It returns the changes that no approval
// allows and the approvals that are not used, and, apart, the approvals that have landed.
//
// An approval has landed when no change uses it and the base already holds its after state: the PR
// that needed it is merged. A landed approval is no error, so a merged approval never fails the
// check of a later PR, such as the PR of the SDK regeneration, before someone removes it. An
// approval that the base does not hold is still an error: its hashes no longer match the change.
func matchApprovals(changes []schemaChange, approvals []schemaApproval, baseHashes map[string]string) (rejected, landed []string) {
	used := map[int]bool{}
	for _, change := range changes {
		allowed := false
		for i, approval := range approvals {
			if approval.Kind == change.Kind && approval.Path == change.Path && approval.Before == change.Before && approval.After == change.After && approval.Reason != "" {
				used[i], allowed = true, true
				break
			}
		}
		if !allowed {
			rejected = append(rejected, fmt.Sprintf("%s %s: %s -> %s", change.Kind, change.Path, change.Before, change.After))
		}
	}
	for i, approval := range approvals {
		if used[i] {
			continue
		}
		if baseHash(baseHashes, approval.Kind, approval.Path) == approval.After && approval.After != approval.Before {
			landed = append(landed, fmt.Sprintf("%s %s", approval.Kind, approval.Path))
			continue
		}
		rejected = append(rejected, fmt.Sprintf("unused schema approval for %s %s", approval.Kind, approval.Path))
	}
	slices.Sort(rejected)
	slices.Sort(landed)
	return rejected, landed
}

// collectRuleHashes records the rule hash of each node of a base schema, by the paths that
// compareSchema reports.
func collectRuleHashes(kind, path string, schema map[string]any, hashes map[string]string) error {
	if schema == nil {
		return nil
	}
	hash, err := ruleHash(schema)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	hashes[kind+" "+path] = hash
	for name, child := range nestedMap(schema, "properties") {
		childSchema, _ := child.(map[string]any)
		if err := collectRuleHashes(kind, path+".properties."+name, childSchema, hashes); err != nil {
			return err
		}
	}
	for _, part := range []struct{ key, suffix string }{{"items", "[]"}, {"additionalProperties", "{}"}} {
		if child, ok := schema[part.key].(map[string]any); ok {
			if err := collectRuleHashes(kind, path+part.suffix, child, hashes); err != nil {
				return err
			}
		}
	}
	return nil
}

// baseHash returns the rule hash of a base node, or "missing" when the base has no such node.
func baseHash(hashes map[string]string, kind, path string) string {
	if hash, ok := hashes[kind+" "+path]; ok {
		return hash
	}
	return "missing"
}

func operatorRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "tools/opgen/kinds.yaml")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("cannot find the operator root from %s", start)
		}
		dir = parent
	}
}

func gitFile(root, base, path string) ([]byte, error) {
	check := exec.Command("git", "ls-tree", "--name-only", base, "--", path)
	check.Dir = root
	listed, err := check.Output()
	if err != nil {
		return nil, fmt.Errorf("list base %s: %w", path, err)
	}
	if strings.TrimSpace(string(listed)) == "" {
		return nil, nil
	}
	read := exec.Command("git", "show", base+":"+path)
	read.Dir = root
	data, err := read.Output()
	if err != nil {
		return nil, fmt.Errorf("read base %s: %w", path, err)
	}
	return data, nil
}

func readSchemaApprovals(path string) (schemaApprovals, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return schemaApprovals{}, nil
	}
	if err != nil {
		return schemaApprovals{}, err
	}
	var approvals schemaApprovals
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&approvals); err != nil {
		return schemaApprovals{}, fmt.Errorf("read schema approvals: %w", err)
	}
	return approvals, nil
}

func crdVersions(data []byte) (map[string]map[string]any, error) {
	var doc map[string]any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	versions, ok := nestedMap(doc, "spec")["versions"].([]any)
	if !ok {
		return nil, fmt.Errorf("CRD has no versions")
	}
	out := map[string]map[string]any{}
	for _, raw := range versions {
		version, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("invalid CRD version")
		}
		name, ok := version["name"].(string)
		if !ok {
			return nil, fmt.Errorf("CRD version has no name")
		}
		out[name] = nestedMap(nestedMap(nestedMap(nestedMap(version, "schema"), "openAPIV3Schema"), "properties"), "spec")
		if out[name] == nil {
			return nil, fmt.Errorf("CRD version %s has no spec schema", name)
		}
	}
	return out, nil
}

func nestedMap(parent map[string]any, key string) map[string]any {
	child, _ := parent[key].(map[string]any)
	return child
}

func compareSchema(kind, path string, old, current map[string]any, changes *[]schemaChange) error {
	if old == nil && current == nil {
		return nil
	}
	before, err := ruleHash(old)
	if err != nil {
		return fmt.Errorf("%s before: %w", path, err)
	}
	after, err := ruleHash(current)
	if err != nil {
		return fmt.Errorf("%s after: %w", path, err)
	}
	if old == nil || current == nil {
		*changes = append(*changes, schemaChange{Kind: kind, Path: path, Before: before, After: after})
		return nil
	}
	if before != after && !onlyAddsEnumValues(old, current) {
		*changes = append(*changes, schemaChange{Kind: kind, Path: path, Before: before, After: after})
	}
	for name, oldChild := range nestedMap(old, "properties") {
		child, _ := oldChild.(map[string]any)
		currentChild, _ := nestedMap(current, "properties")[name].(map[string]any)
		if err := compareSchema(kind, path+".properties."+name, child, currentChild, changes); err != nil {
			return err
		}
	}
	for _, part := range []struct{ key, suffix string }{{"items", "[]"}, {"additionalProperties", "{}"}} {
		if oldChild, ok := old[part.key].(map[string]any); ok {
			if err := compareSchema(kind, path+part.suffix, oldChild, nestedMap(current, part.key), changes); err != nil {
				return err
			}
		}
	}
	return nil
}

// onlyAddsEnumValues reports a rule change that is no tightening: the enum of the old schema is
// a subset of the new enum, and every other rule is the same. A new API value then reaches a
// released field without an approval. The order of the values does not matter.
func onlyAddsEnumValues(old, current map[string]any) bool {
	oldValues, ok := old["enum"].([]any)
	if !ok {
		return false
	}
	currentValues, ok := current["enum"].([]any)
	if !ok {
		return false
	}
	have := map[string]bool{}
	for _, value := range currentValues {
		data, err := json.Marshal(value)
		if err != nil {
			return false
		}
		have[string(data)] = true
	}
	for _, value := range oldValues {
		data, err := json.Marshal(value)
		if err != nil || !have[string(data)] {
			return false
		}
	}
	before, err := rulesJSON(old, false)
	if err != nil {
		return false
	}
	after, err := rulesJSON(current, false)
	return err == nil && bytes.Equal(before, after)
}

func ruleHash(schema map[string]any) (string, error) {
	if schema == nil {
		return "missing", nil
	}
	data, err := rulesJSON(schema, true)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8]), nil
}

// rulesJSON encodes the rules of a schema node that a user can see: it leaves out children and text.
func rulesJSON(schema map[string]any, withEnum bool) ([]byte, error) {
	rules := map[string]any{}
	for key, value := range schema {
		switch key {
		case "properties", "items", "description", "title", "example", "examples", "externalDocs":
			continue
		case "enum":
			if !withEnum {
				continue
			}
		case "additionalProperties":
			if _, ok := value.(map[string]any); ok {
				continue
			}
		}
		rules[key] = value
	}
	data, err := json.Marshal(rules)
	if err != nil {
		return nil, fmt.Errorf("encode schema rules: %w", err)
	}
	return data, nil
}
