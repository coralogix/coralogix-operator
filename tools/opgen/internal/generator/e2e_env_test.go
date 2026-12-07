package generator

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeThingE2E(t *testing.T, root, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, kindsDir, "thing", e2eFileName), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A value of the account that the public repository cannot hold comes from the environment. The
// live tests expand it before they decode a spec, skip without it, and fail without it in CI. The
// upgrade check requires it and expands it with sed.
func TestE2EEnvValues(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	writeThingE2E(t, root, "env: [THING_DESCRIPTION]\nvalues:\n  destinations: [https://example.com]\n  description: e2e-description\n"+
		"substitutions:\n  e2e-description: '@{env.THING_DESCRIPTION}'\n"+
		"upgrade:\n  from: '1.0'\n  spec: {name: '@{run}', description: '@{env.THING_DESCRIPTION}'}\n  field: description\n  value: updated\n")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	test := readGenerated(t, root, "tests/e2e/thing_generated_test.go")
	for _, want := range []string{
		"\t\"os\"\n",
		"func requireThingEnv() {",
		`[]string{"THING_DESCRIPTION"}`,
		`quoted, err := json.Marshal(os.Getenv(name))`,
		`spec = strings.ReplaceAll(spec, "@{env."+name+"}", string(quoted[1:len(quoted)-1]))`,
		"spec = expandThingEnv(spec)",
		`strings.ReplaceAll(spec, "e2e-description", strings.ReplaceAll("@{env.THING_DESCRIPTION}", "@{run}", name))`,
	} {
		if !strings.Contains(test, want) {
			t.Errorf("the e2e test has no %q", want)
		}
	}
	if n := strings.Count(test, "\t\trequireThingEnv()\n"); n == 0 {
		t.Error("BeforeAll does not check the variables")
	}
	script := readGenerated(t, root, "scripts/upgrade-check-thing.sh")
	for _, want := range []string{`: "${THING_DESCRIPTION:?THING_DESCRIPTION is required}"`, `jq --arg value "${THING_DESCRIPTION}" 'walk(if type == "string" then gsub("@\\{env\\.THING_DESCRIPTION\\}"; $value) else . end)'`} {
		if !strings.Contains(script, want) {
			t.Errorf("the upgrade check has no %q", want)
		}
	}
	if strings.Contains(readGenerated(t, root, "config/samples/v1alpha1/generated/thing.yaml"), "@{env") {
		t.Error("the sample names an environment variable")
	}
	// The offline coverage test reads no environment: the value keeps the sample, which stays
	// valid JSON also where the variable would hold a number.
	coverage := readGenerated(t, root, "internal/controller/coralogix/v1alpha1/thing_coverage_test.go")
	if strings.Contains(coverage, "@{env.") || !strings.Contains(coverage, `// "e2e-description" keeps the sample value: the test reads no environment.`) {
		t.Errorf("the coverage test applies the variable:\n%s", coverage)
	}
}

// The upgrade value can name a variable too, as the account value that the check patches in.
func TestE2EEnvInTheUpgradeValue(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	writeThingE2E(t, root, "env: [THING_DESCRIPTION]\nvalues:\n  destinations: [https://example.com]\n"+
		"upgrade:\n  from: '1.0'\n  spec: {name: '@{run}', description: old}\n  field: description\n  value: '@{env.THING_DESCRIPTION}'\n")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	script := readGenerated(t, root, "scripts/upgrade-check-thing.sh")
	for _, want := range []string{
		`: "${THING_DESCRIPTION:?THING_DESCRIPTION is required}"`,
		`value="$(jq -rn --arg value "${THING_DESCRIPTION}" --arg text "$value" '$text | gsub("@\\{env\\.THING_DESCRIPTION\\}"; $value)')"`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("the upgrade check has no %q:\n%s", want, script)
		}
	}
	// A variable that only the upgrade value names is still used.
	root, input = syntheticRoot(t)
	writeThingE2E(t, root, "env: [THING_DESCRIPTION, OTHER]\nvalues:\n  destinations: [https://example.com]\n"+
		"upgrade:\n  from: '1.0'\n  spec: {name: '@{run}', description: old}\n  field: description\n  value: '@{env.THING_DESCRIPTION}'\n")
	wantCode(t, generateFromInput(input, root, root), codeE2EUnused)
}

func TestE2EEnvRejectsWrongNames(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ e2e, code string }{
		"an unlisted variable": {"values:\n  destinations: [https://example.com]\nsubstitutions:\n  sample-description: '@{env.OTHER}'\n", codeE2EInvalid},
		"a value":              {"env: [A]\nvalues:\n  destinations: [https://example.com]\n  description: '@{env.A}'\n", codeE2EInvalid},
		"an unused variable":   {"env: [THING_DESCRIPTION]\nvalues:\n  destinations: [https://example.com]\n", codeE2EUnused},
		"a lower-case name":    {"env: [thing]\nvalues:\n  destinations: [https://example.com]\nsubstitutions:\n  sample-description: '@{env.thing}'\n", codeE2EInvalid},
		"a name listed twice":  {"env: [A, A]\nvalues:\n  destinations: [https://example.com]\nsubstitutions:\n  sample-description: '@{env.A}'\n", codeE2EInvalid},
	} {
		t.Run(name, func(t *testing.T) {
			root, input := syntheticRoot(t)
			writeThingE2E(t, root, tc.e2e)
			wantCode(t, generateFromInput(input, root, root), tc.code)
		})
	}
}

// The upgrade check writes a variable into a string. A value that is exactly one variable and that
// an integer field holds becomes a number, since the CRD rejects a string there. A Quantity takes a
// string, and a string field keeps it.
func TestE2EEnvValueOfAnIntegerField(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	writeThingE2E(t, root, "env: [THING_NUMBER]\nvalues:\n  destinations: [https://example.com]\n"+
		"upgrade:\n  from: '1.0'\n  spec:\n    name: '@{run}'\n    quota: '@{env.THING_NUMBER}'\n    ratio: '@{env.THING_NUMBER}'\n"+
		"    description: 'n-@{env.THING_NUMBER}'\n    settings: {mode: fast, retries: '@{env.THING_NUMBER}'}\n  field: description\n  value: updated\n")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	script := readGenerated(t, root, "scripts/upgrade-check-thing.sh")
	var paths []string
	for _, line := range strings.Split(script, "\n") {
		if _, rest, ok := strings.Cut(line, "--argjson path '"); ok {
			path, _, _ := strings.Cut(rest, "'")
			paths = append(paths, path)
		}
	}
	if want := []string{`["quota"]`, `["settings","retries"]`}; strings.Join(paths, " ") != strings.Join(want, " ") {
		t.Fatalf("number paths = %v, want %v", paths, want)
	}
	if !strings.Contains(script, `'setpath($path; getpath($path) | tonumber)'`) {
		t.Error("the upgrade check does not turn the values into numbers")
	}
}

// The offline coverage test skips a substitution that names a variable of the environment, also when
// the substitution names @{uuid} too. It imports the uuid package only when it calls it, or the
// generated test does not compile. The live test applies every substitution and imports it then.
// The template lists the import only when a substitution needs it, and formatSource removes an
// unused import too; the test holds for both.
func TestE2EEnvAndUUIDImports(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		to             string
		coverage, live bool
	}{
		"a variable and a UUID": {"'@{env.THING_DESCRIPTION}-@{uuid}'", false, true},
		"a UUID":                {"'d-@{uuid}'", true, true},
		"a variable":            {"'@{env.THING_DESCRIPTION}'", false, false},
	} {
		t.Run(name, func(t *testing.T) {
			root, input := syntheticRoot(t)
			env := ""
			if strings.Contains(tc.to, "@{env.") {
				env = "env: [THING_DESCRIPTION]\n"
			}
			writeThingE2E(t, root, env+"values:\n  destinations: [https://example.com]\n  description: e2e-description\n"+
				"substitutions:\n  e2e-description: "+tc.to+"\n")
			if err := generateFromInput(input, root, root); err != nil {
				t.Fatal(err)
			}
			for path, want := range map[string]bool{
				"internal/controller/coralogix/v1alpha1/thing_coverage_test.go": tc.coverage,
				"tests/e2e/thing_generated_test.go":                             tc.live,
			} {
				imports, calls := uuidUse(t, path, readGenerated(t, root, path))
				if imports != want || calls != want {
					t.Errorf("%s: imports uuid = %v, calls uuid = %v, want %v", path, imports, calls, want)
				}
			}
		})
	}
}

// uuidUse reports whether a Go file imports the uuid package and whether it calls it.
func uuidUse(t *testing.T, name, src string) (imports, calls bool) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range file.Imports {
		if spec.Path.Value == `"github.com/google/uuid"` {
			imports = true
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "uuid" {
				calls = true
			}
		}
		return true
	})
	return imports, calls
}

// An update value can name @{run}, the name of the CR, for a value that the API keeps unique, such
// as the name of a team. The step replaces it, so each run sends another value.
func TestE2EUpdateValueExpandsTheRunName(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	writeThingE2E(t, root, "values:\n  destinations: [https://example.com]\nupdate:\n  field: description\n  value: '@{run}-updated'\n")
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	test := readGenerated(t, root, "tests/e2e/thing_generated_test.go")
	want := `strings.ReplaceAll("@{run}-updated", "@{run}", fullName)`
	if n := strings.Count(test, want); n < 2 {
		t.Errorf("the update step must set and compare the expanded value, found %d times %q", n, want)
	}
	if strings.Contains(test, `= "@{run}-updated"`) {
		t.Error("the update step sends the placeholder as it is")
	}
}
