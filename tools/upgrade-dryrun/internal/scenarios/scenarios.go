// Package scenarios builds a snapshot of every Alert scenario from the generated e2e test of the
// operator (tests/e2e/alert_generated_test.go).
//
// opgen writes that file from the API contract: a full spec, a minimal spec, and coverage steps
// that send every enum value and oneOf arm, with the fixtures that they refer to. When the
// contract gains a field, opgen changes the file, so the dry run tests the new field with no
// change here.
package scenarios

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"strconv"
	"strings"

	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	"sigs.k8s.io/yaml"
)

// run is the value of "@{run}" in the names of the fixtures.
const run = "scenarios"

// Scenario is one Alert spec of the e2e test.
type Scenario struct {
	Namespace string // the namespace of the Alert CR; "" is the default namespace
	Name      string // the name of the Alert CR
	Spec      string // the JSON of the spec
	// SpecName, when set, replaces spec.name, as newAlertGenerated of the e2e test does.
	SpecName string
}

// Fixture is a CR that a scenario refers to, such as a webhook.
type Fixture struct {
	APIVersion string
	Kind       string
	Name       string
	Spec       string
}

// Set is every scenario of the file and the fixtures that they share.
type Set struct {
	Scenarios []Scenario
	Fixtures  []Fixture
	// Extra are other YAML documents of the snapshot, such as the fixtures of a testdata file.
	Extra []string
	// replacements are the substitutions of newAlertGenerated, which every spec of opgen takes.
	replacements [][2]string
}

// Parse reads the generated e2e test of the Alert.
func Parse(source []byte) (*Set, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "alert_generated_test.go", source, 0)
	if err != nil {
		return nil, fmt.Errorf("parse the e2e test: %w", err)
	}
	strs := map[string]string{}
	var steps [][]string
	var replacements [][2]string
	var fixtures []Fixture
	var walkErr error
	ast.Inspect(file, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.ValueSpec:
			for i, name := range v.Names {
				if i >= len(v.Values) {
					continue
				}
				switch value := v.Values[i].(type) {
				case *ast.BasicLit:
					if s, ok := literal(value); ok {
						strs[name.Name] = s
					}
				case *ast.CompositeLit:
					if name.Name == "alertCoverageSteps" {
						steps, walkErr = stepsOf(value)
					}
				}
			}
		case *ast.FuncDecl:
			if v.Name.Name == "newAlertGenerated" {
				replacements = replacementsOf(v)
			}
		case *ast.BlockStmt:
			if f, ok := fixtureOf(v); ok {
				fixtures = append(fixtures, f)
			}
		}
		return true
	})
	if walkErr != nil {
		return nil, walkErr
	}
	full, minimal := strs["alertFullSpec"], strs["alertMinimalSpec"]
	if full == "" || minimal == "" || len(steps) == 0 {
		return nil, errors.New("the e2e test has no alertFullSpec, alertMinimalSpec, or alertCoverageSteps")
	}

	set := &Set{Fixtures: dedupe(fixtures), replacements: replacements}
	set.add("scenario-full", full)
	set.add("scenario-minimal", minimal)
	for i, step := range steps {
		for j, spec := range step {
			set.add(fmt.Sprintf("scenario-%d-%d", i+1, j+1), spec)
		}
	}
	return set, nil
}

// add appends a scenario of a spec that opgen wrote, with the substitutions of the e2e test.
func (s *Set) add(name, spec string) {
	for _, r := range s.replacements {
		spec = strings.ReplaceAll(spec, r[0], strings.ReplaceAll(r[1], "@{run}", run))
	}
	s.Scenarios = append(s.Scenarios, Scenario{Name: name, Spec: spec, SpecName: name})
}

// AddOffline adds the offline copies of the generated offline coverage test of the Alert
// (internal/controller/coralogix/v1beta1/alert_coverage_test.go). opgen writes them for the values
// and arms that e2e.yaml skips in the live tests, such as a deprecated alert type: the live API does
// not take them, but released CRs still set them, so the dry run sends them. A source without
// offline copies, such as one of an older version, adds nothing.
func (s *Set) AddOffline(source []byte) error {
	file, err := parser.ParseFile(token.NewFileSet(), "alert_coverage_test.go", source, 0)
	if err != nil {
		return fmt.Errorf("parse the offline coverage test: %w", err)
	}
	n := 0
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Names[0].Name != "alertCoverageSpecs" || len(spec.Values) != 1 {
			return true
		}
		list, ok := spec.Values[0].(*ast.CompositeLit)
		if !ok {
			return false
		}
		for _, elt := range list.Elts {
			fields := keyedStrings(elt)
			if strings.HasPrefix(fields["name"], "offline copy") && fields["spec"] != "" {
				n++
				s.add(fmt.Sprintf("scenario-offline-%d", n), fields["spec"])
			}
		}
		return false
	})
	return nil
}

// keyedStrings reads the string fields of a composite literal {name: "...", spec: `...`}.
func keyedStrings(expr ast.Expr) map[string]string {
	out := map[string]string{}
	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		return out
	}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, okKey := kv.Key.(*ast.Ident)
		value, okValue := kv.Value.(*ast.BasicLit)
		if !okKey || !okValue {
			continue
		}
		if text, ok := literal(value); ok {
			out[key.Name] = text
		}
	}
	return out
}

// YAML returns the set as YAML documents: the fixtures first, then the Alerts.
func (s *Set) YAML() ([]byte, error) {
	var docs []string
	for _, f := range s.Fixtures {
		doc, err := document(f.APIVersion, f.Kind, f.Name, f.Spec, "")
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	docs = append(docs, s.Extra...)
	for _, sc := range s.Scenarios {
		doc, err := alertDocument(sc)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return []byte(strings.Join(docs, "---\n")), nil
}

func alertDocument(sc Scenario) (string, error) {
	var spec map[string]any
	if err := yaml.Unmarshal([]byte(sc.Spec), &spec); err != nil {
		return "", fmt.Errorf("decode the spec of Alert %s: %w", sc.Name, err)
	}
	if sc.SpecName != "" {
		spec["name"] = sc.SpecName
	}
	metadata := map[string]any{"name": sc.Name}
	if sc.Namespace != "" {
		metadata["namespace"] = sc.Namespace
	}
	data, err := yaml.Marshal(map[string]any{
		"apiVersion": "coralogix.com/v1beta1",
		"kind":       "Alert",
		"metadata":   metadata,
		"spec":       spec,
	})
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// AddSnapshot adds the Alerts of a snapshot file as scenarios, with their namespaces, and keeps
// every other document as it is.
func (s *Set) AddSnapshot(data []byte) error {
	reader := utilyaml.NewYAMLReader(bufio.NewReader(bytes.NewReader(data)))
	for {
		doc, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read a snapshot document: %w", err)
		}
		var object struct {
			Kind     string `json:"kind"`
			Metadata struct {
				Name      string `json:"name"`
				Namespace string `json:"namespace"`
			} `json:"metadata"`
			Spec map[string]any `json:"spec"`
		}
		if err := yaml.Unmarshal(doc, &object); err != nil {
			return fmt.Errorf("decode a snapshot document: %w", err)
		}
		if object.Kind == "" {
			continue // an empty document
		}
		if object.Kind != "Alert" {
			s.Extra = append(s.Extra, strings.TrimPrefix(string(doc), "---\n"))
			continue
		}
		spec, err := json.Marshal(object.Spec)
		if err != nil {
			return fmt.Errorf("encode the spec of Alert %s: %w", object.Metadata.Name, err)
		}
		s.Scenarios = append(s.Scenarios, Scenario{Namespace: object.Metadata.Namespace,
			Name: object.Metadata.Name, Spec: string(spec)})
	}
}

func document(apiVersion, kind, name, specJSON, specName string) (string, error) {
	var spec map[string]any
	if err := yaml.Unmarshal([]byte(specJSON), &spec); err != nil {
		return "", fmt.Errorf("decode the spec of %s %s: %w", kind, name, err)
	}
	if specName != "" {
		spec["name"] = specName // as newAlertGenerated does
	}
	data, err := yaml.Marshal(map[string]any{
		"apiVersion": apiVersion,
		"kind":       kind,
		"metadata":   map[string]any{"name": name},
		"spec":       spec,
	})
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func literal(lit *ast.BasicLit) (string, bool) {
	if lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

// stepsOf reads [][]string{{`...`, `...`}, ...}.
func stepsOf(lit *ast.CompositeLit) ([][]string, error) {
	var out [][]string
	for _, elt := range lit.Elts {
		inner, ok := elt.(*ast.CompositeLit)
		if !ok {
			return nil, errors.New("alertCoverageSteps: a step is not a list")
		}
		var step []string
		for _, e := range inner.Elts {
			b, ok := e.(*ast.BasicLit)
			s, isString := literal(b)
			if !ok || !isString {
				return nil, errors.New("alertCoverageSteps: a spec is not a string")
			}
			step = append(step, s)
		}
		out = append(out, step)
	}
	return out, nil
}

// replacementsOf reads the lines
// spec = strings.ReplaceAll(spec, "<sample>", strings.ReplaceAll("<pattern>", "@{run}", name)).
func replacementsOf(fn *ast.FuncDecl) [][2]string {
	var out [][2]string
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !isReplaceAll(call) || len(call.Args) != 3 {
			return true
		}
		sample, okSample := stringArg(call.Args[1])
		inner, okInner := call.Args[2].(*ast.CallExpr)
		if !okSample || !okInner || !isReplaceAll(inner) || len(inner.Args) != 3 {
			return true
		}
		pattern, okPattern := stringArg(inner.Args[0])
		if okPattern {
			out = append(out, [2]string{sample, pattern})
		}
		return false
	})
	return out
}

// fixtureOf reads a block that makes one fixture:
//
//	fixture := &coralogixv1alpha1.Connector{ObjectMeta: metav1.ObjectMeta{Name: name + "-connector", ...}}
//	decoder := json.NewDecoder(strings.NewReader(strings.ReplaceAll(`{...}`, "@{run}", name)))
func fixtureOf(block *ast.BlockStmt) (Fixture, bool) {
	var f Fixture
	for _, stmt := range block.List {
		assign, ok := stmt.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			continue
		}
		id, _ := assign.Lhs[0].(*ast.Ident)
		if id == nil {
			continue
		}
		switch id.Name {
		case "fixture":
			unary, ok := assign.Rhs[0].(*ast.UnaryExpr)
			if !ok {
				continue
			}
			lit, ok := unary.X.(*ast.CompositeLit)
			if !ok {
				continue
			}
			sel, ok := lit.Type.(*ast.SelectorExpr)
			if !ok {
				continue
			}
			pkg, _ := sel.X.(*ast.Ident)
			if pkg == nil || !strings.HasPrefix(pkg.Name, "coralogix") {
				continue
			}
			f.APIVersion = "coralogix.com/" + strings.TrimPrefix(pkg.Name, "coralogix")
			f.Kind = sel.Sel.Name
		case "decoder":
			ast.Inspect(assign.Rhs[0], func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if ok && isReplaceAll(call) && len(call.Args) == 3 {
					if spec, ok := stringArg(call.Args[0]); ok {
						f.Spec = strings.ReplaceAll(spec, "@{run}", run)
						return false
					}
				}
				return true
			})
		}
	}
	if f.Kind == "" || f.Spec == "" {
		return Fixture{}, false
	}
	var spec struct {
		Name string `json:"name"`
	}
	if err := yaml.Unmarshal([]byte(f.Spec), &spec); err != nil || spec.Name == "" {
		return Fixture{}, false
	}
	f.Name = spec.Name
	return f, true
}

func isReplaceAll(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "ReplaceAll" {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "strings"
}

func stringArg(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok {
		return "", false
	}
	return literal(lit)
}

func dedupe(fixtures []Fixture) []Fixture {
	seen := map[string]bool{}
	var out []Fixture
	for _, f := range fixtures {
		key := f.Kind + "/" + f.Name
		if !seen[key] {
			seen[key] = true
			out = append(out, f)
		}
	}
	return out
}
