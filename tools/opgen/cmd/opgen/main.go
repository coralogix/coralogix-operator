// Command opgen generates operator kinds from the API contract.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/generator"
	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/version"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		printUsage()
		return 2
	}
	switch args[0] {
	case "version", "--version":
		fmt.Println(version.Current)
		return 0
	case "generate":
		return runGenerate(args[1:])
	case "check":
		return runCheck(args[1:])
	case "check-schema":
		return runCheckSchema(args[1:])
	}
	printUsage()
	return 2
}

func runCheckSchema(args []string) int {
	set := flag.NewFlagSet("opgen check-schema", flag.ContinueOnError)
	base := set.String("base", "", "base commit of the proposed CRD change")
	if err := set.Parse(args); err != nil {
		return 2
	}
	if set.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "opgen: unexpected arguments: %v\n", set.Args())
		return 2
	}
	cwd, err := os.Getwd()
	var landed []string
	if err == nil {
		landed, err = generator.CheckReleasedSchema(cwd, *base)
	}
	for _, approval := range landed {
		fmt.Printf("opgen: the base already holds this schema approval; remove it: %s\n", approval)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "opgen: %s\n", err)
		return 1
	}
	return 0
}

func runGenerate(args []string) int {
	set := flag.NewFlagSet("opgen generate", flag.ContinueOnError)
	if err := set.Parse(args); err != nil {
		return 2
	}
	if set.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "opgen: unexpected arguments: %v\n", set.Args())
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "opgen: find the current directory: %s\n", err)
		return 1
	}
	if err := generator.Generate(cwd); err != nil {
		fmt.Fprintf(os.Stderr, "opgen: %s\n", err)
		return 1
	}
	return 0
}

func runCheck(args []string) int {
	set := flag.NewFlagSet("opgen check", flag.ContinueOnError)
	resource := set.String("resource", "", "OpenAPI component name of the resource")
	kind := set.String("kind", "", "custom resource kind (default: the resource name)")
	openAPI := set.String("openapi", "", "local candidate OpenAPI file")
	e2e := set.String("e2e", "", "e2e.yaml file of the kind")
	overridesFile := set.String("overrides", "", "behavior-overrides.yaml file of the kind")
	resourceList := set.String("resource-list", "", "file with one component name per line: check each on its own, with no kind files")
	out := set.String("out", "", "with --resource-list: the directory for one report per component")
	if err := set.Parse(args); err != nil {
		return 2
	}
	if set.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "opgen: unexpected arguments: %v\n", set.Args())
		return 2
	}
	if *resourceList != "" {
		if *resource != "" || *kind != "" || *e2e != "" || *overridesFile != "" {
			fmt.Fprintln(os.Stderr, "opgen: --resource-list checks each component with no kind files: it cannot go with --resource, --kind, --e2e, or --overrides")
			return 2
		}
		return runCheckEach(*resourceList, *openAPI, *out)
	}
	if *out != "" {
		fmt.Fprintln(os.Stderr, "opgen: --out needs --resource-list")
		return 2
	}
	if err := generator.Check(generator.CheckOptions{Kind: *kind, Resource: *resource, OpenAPIPath: *openAPI, E2EPath: *e2e, OverridesPath: *overridesFile}); err != nil {
		fmt.Fprintf(os.Stderr, "opgen: %s\n", err)
		return 1
	}
	return 0
}

// runCheckEach checks each component of the list. It writes <out>/<component>.txt, with "/" as "_",
// holding what `opgen check --resource <component>` prints and "exit 1" when that check fails, so a
// report matches one that a shell writes for a single check.
func runCheckEach(listPath, openAPI, out string) int {
	if openAPI == "" || out == "" {
		fmt.Fprintln(os.Stderr, "opgen: --resource-list needs --openapi and --out")
		return 2
	}
	data, err := os.ReadFile(listPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "opgen: %s\n", err)
		return 1
	}
	var resources []string
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			resources = append(resources, line)
		}
	}
	var writeErr error
	err = generator.CheckEach(openAPI, resources, func(resource string, err error) {
		text := ""
		if err != nil {
			text = fmt.Sprintf("opgen: %s\nexit 1\n", err)
		}
		file := filepath.Join(out, strings.ReplaceAll(resource, "/", "_")+".txt")
		if werr := os.WriteFile(file, []byte(text), 0o644); werr != nil && writeErr == nil {
			writeErr = werr
		}
	})
	if err == nil {
		err = writeErr
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "opgen: %s\n", err)
		return 1
	}
	return 0
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: opgen generate")
	fmt.Fprintln(os.Stderr, "       opgen check --resource <component> --openapi <candidate_openapi_file> [--kind <kind>] [--e2e <file>] [--overrides <file>]")
	fmt.Fprintln(os.Stderr, "       opgen check --resource-list <file> --openapi <candidate_openapi_file> --out <dir>")
	fmt.Fprintln(os.Stderr, "       opgen version")
	fmt.Fprintln(os.Stderr, "       opgen check-schema --base <commit>")
}
