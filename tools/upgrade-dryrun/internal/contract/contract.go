// Package contract reads the API contract (openapi.yaml) of the Management SDK that an operator
// version pins. The dry run uses it to classify a request change with no hand-written list: a field
// that only the new contract has is new, and an empty scalar without presence is the same as an
// absent one.
package contract

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"sigs.k8s.io/yaml"
)

// sdkModule is the Go module of the Management SDK. It ships its contract as openapi.yaml.
const sdkModule = "github.com/coralogix/coralogix-management-sdk"

// presenceKey marks a field whose unset and empty values differ (a protobuf optional field).
const presenceKey = "x-coralogix-presence"

// Contract is an OpenAPI document.
type Contract struct {
	paths   []operationPath
	schemas map[string]any
	// presence tells whether the contract marks presence at all. Older contracts do not, and then
	// no field is known to have no presence.
	presence bool
}

type operationPath struct {
	pattern    *regexp.Regexp
	operations map[string]any // lower-case method -> operation
}

// ForCommit reads the contract of the SDK that the go.mod of the commit pins.
func ForCommit(ctx context.Context, repo, commit string) (*Contract, error) {
	goMod, err := run(ctx, repo, "git", "show", commit+":go.mod")
	if err != nil {
		return nil, err
	}
	version := ""
	for _, line := range strings.Split(goMod, "\n") {
		if fields := strings.Fields(line); len(fields) >= 2 && fields[0] == sdkModule {
			version = fields[1]
		} else if len(fields) >= 3 && fields[0] == "require" && fields[1] == sdkModule {
			version = fields[2]
		}
	}
	if version == "" {
		return nil, fmt.Errorf("the go.mod of %s pins no %s", commit, sdkModule)
	}
	out, err := run(ctx, repo, "go", "mod", "download", "-json", sdkModule+"@"+version)
	if err != nil {
		return nil, err
	}
	var module struct{ Dir string }
	if err := json.Unmarshal([]byte(out), &module); err != nil {
		return nil, fmt.Errorf("find the directory of %s@%s: %w", sdkModule, version, err)
	}
	if module.Dir == "" {
		return nil, fmt.Errorf("find the directory of %s@%s: go mod download names none", sdkModule, version)
	}
	return Load(filepath.Join(module.Dir, "openapi.yaml"))
}

// Load reads a contract file.
func Load(path string) (*Contract, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the API contract: %w", err)
	}
	return Parse(data)
}

// Parse reads a contract.
func Parse(data []byte) (*Contract, error) {
	var doc struct {
		Paths      map[string]map[string]any `json:"paths"`
		Components struct {
			Schemas map[string]any `json:"schemas"`
		} `json:"components"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("decode the API contract: %w", err)
	}
	c := &Contract{schemas: doc.Components.Schemas, presence: strings.Contains(string(data), presenceKey)}
	for path, operations := range doc.Paths {
		pattern := "^" + regexp.MustCompile(`\\\{[^}]*\\\}`).ReplaceAllString(regexp.QuoteMeta(path), "[^/]+") + "$"
		c.paths = append(c.paths, operationPath{pattern: regexp.MustCompile(pattern), operations: operations})
	}
	return c, nil
}

// Field returns the schema of a field of the JSON body of a request, such as
// "alertDefProperties.rules[0].condition", and whether the operation is in the contract. route is
// the path without the API base path, such as "/alerts/alerts/v3". A nil schema with true means
// that the operation does not have the field.
func (c *Contract) Field(method, route, path string) (map[string]any, bool) {
	body := c.requestBody(strings.ToLower(method), route)
	if body == nil {
		return nil, false
	}
	node := body
	for _, part := range splitPath(path) {
		node = c.child(node, part)
		if node == nil {
			return nil, true
		}
	}
	return node, true
}

// HasNoPresence tells whether a field is a scalar whose empty value ("", 0, false) the API reads as
// unset. Only a contract that marks presence can say so.
func (c *Contract) HasNoPresence(field map[string]any) bool {
	if !c.presence || field == nil || isTrue(field[presenceKey]) {
		return false
	}
	resolved := c.resolve(field)
	if isTrue(resolved[presenceKey]) {
		return false
	}
	switch typeOf(resolved) {
	case "string", "integer", "number", "boolean":
		return true
	}
	return false
}

func (c *Contract) requestBody(method, route string) map[string]any {
	for _, p := range c.paths {
		if !p.pattern.MatchString(route) {
			continue
		}
		op, _ := p.operations[method].(map[string]any)
		body, _ := op["requestBody"].(map[string]any)
		content, _ := body["content"].(map[string]any)
		media, _ := content["application/json"].(map[string]any)
		if schema, ok := media["schema"].(map[string]any); ok {
			return schema
		}
	}
	return nil
}

// child is the schema of one path part below a schema: a property, a list item ("[]"), or the
// value of a map key.
func (c *Contract) child(node map[string]any, part string) map[string]any {
	node = c.resolve(node)
	if part == "[]" {
		items, _ := node["items"].(map[string]any)
		return items
	}
	if prop := c.property(node, part, 0); prop != nil {
		return prop
	}
	if values, ok := node["additionalProperties"].(map[string]any); ok {
		return values
	}
	return nil
}

// property finds a property in the schema and in each schema that it combines.
func (c *Contract) property(node map[string]any, name string, depth int) map[string]any {
	if depth > 20 {
		return nil
	}
	node = c.resolve(node)
	if props, ok := node["properties"].(map[string]any); ok {
		if prop, ok := props[name].(map[string]any); ok {
			return prop
		}
	}
	for _, key := range []string{"allOf", "oneOf", "anyOf"} {
		list, _ := node[key].([]any)
		for _, item := range list {
			if sub, ok := item.(map[string]any); ok {
				if prop := c.property(sub, name, depth+1); prop != nil {
					return prop
				}
			}
		}
	}
	return nil
}

// resolve follows a $ref, and a one-item allOf that only wraps a $ref with a description.
func (c *Contract) resolve(node map[string]any) map[string]any {
	for range 20 {
		if ref, ok := node["$ref"].(string); ok {
			target, _ := c.schemas[strings.TrimPrefix(ref, "#/components/schemas/")].(map[string]any)
			if target == nil {
				return node
			}
			node = target
			continue
		}
		if list, ok := node["allOf"].([]any); ok && len(list) == 1 && node["properties"] == nil {
			if sub, ok := list[0].(map[string]any); ok {
				node = sub
				continue
			}
		}
		return node
	}
	return node
}

// splitPath splits "a.b[0].c" into a, b, [], c. A list index matches any item.
func splitPath(path string) []string {
	var parts []string
	for _, segment := range strings.Split(path, ".") {
		name, rest, _ := strings.Cut(segment, "[")
		if name != "" {
			parts = append(parts, name)
		}
		for ; rest != ""; _, rest, _ = strings.Cut(rest, "[") {
			parts = append(parts, "[]")
		}
	}
	return parts
}

// typeOf is the type of a schema; OpenAPI 3.1 can list the type with "null".
func typeOf(node map[string]any) string {
	switch t := node["type"].(type) {
	case string:
		return t
	case []any:
		for _, item := range t {
			if s, ok := item.(string); ok && s != "null" {
				return s
			}
		}
	}
	return ""
}

func isTrue(v any) bool {
	b, ok := v.(bool)
	return ok && b
}

func run(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}
