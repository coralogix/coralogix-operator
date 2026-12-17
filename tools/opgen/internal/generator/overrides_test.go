package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// checkRefThing runs opgen check on RefThing with the overrides file that edit makes from the
// file of the seed root.
func checkRefThing(t *testing.T, edit func(string) string) error {
	t.Helper()
	dir := filepath.Join("testdata", "root", "tools", "opgen", "kinds", "refthing")
	data, err := os.ReadFile(filepath.Join(dir, "behavior-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	temp := t.TempDir()
	path := filepath.Join(temp, "behavior-overrides.yaml")
	changed := edit(string(data))
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	e2ePath := filepath.Join(dir, "e2e.yaml")
	if strings.Contains(changed, "mode: new") {
		data, err := os.ReadFile(e2ePath)
		if err != nil {
			t.Fatal(err)
		}
		e2ePath = filepath.Join(temp, "e2e.yaml")
		if err := os.WriteFile(e2ePath, []byte(strings.Replace(string(data), "  thing:", "  thingRef:", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return Check(CheckOptions{Resource: "RefThing", OpenAPIPath: filepath.Join("testdata", "openapi.yaml"),
		E2EPath: e2ePath, OverridesPath: path})
}

func TestOverridesFile(t *testing.T) {
	t.Parallel()
	if err := checkRefThing(t, func(s string) string { return s }); err != nil {
		t.Fatalf("the seed file: %v", err)
	}
	// A new kind can use ref too. It keeps the contract checks of a new resource.
	if err := checkRefThing(t, func(s string) string {
		s = replaceOnce(t, s, "validators:\n  inferred: true\n", "")
		s = replaceOnce(t, s, "name: thing\n        ref: {kind: Thing, type: NCRef}", "ref: {kind: Thing}")
		return replaceOnce(t, s, "mode: existing", "mode: new")
	}); err != nil {
		t.Fatalf("mode new: %v", err)
	}
	// A new kind keeps the contract limits by default. inferred: false drops them, for an API whose
	// server does not apply them, and inferred: true states the default. A section without the key
	// says nothing.
	for validators, wantErr := range map[string]bool{
		"validators:\n  inferred: false\n": false,
		"validators:\n  inferred: true\n":  false,
		"validators: null\n":               true,
		"validators: {}\n":                 true,
	} {
		err := checkRefThing(t, func(s string) string {
			s = replaceOnce(t, s, "validators:\n  inferred: true\n", validators)
			s = replaceOnce(t, s, "name: thing\n        ref: {kind: Thing, type: NCRef}", "ref: {kind: Thing}")
			return replaceOnce(t, s, "mode: existing", "mode: new")
		})
		if wantErr {
			wantCode(t, err, codeOverrideInvalid)
		} else if err != nil {
			t.Errorf("mode new with %q: %v", validators, err)
		}
	}
	// An api key may state its default, false, in either mode. A new kind sets no key to another
	// value. RefThing has its id in the Replace path, so it needs no api key.
	for _, tt := range []struct {
		mode, api string
		wantErr   bool
	}{
		{mode: "existing", api: "api:\n  clientSetID: false\n"},
		{mode: "new", api: "api:\n  clientSetID: false\n"},
		{mode: "new", api: "api:\n", wantErr: true},
	} {
		err := checkRefThing(t, func(s string) string {
			if tt.mode == "new" {
				s = replaceOnce(t, replaceOnce(t, s, "validators:\n  inferred: true\n", ""), "mode: existing", "mode: new")
				s = replaceOnce(t, s, "name: thing\n        ref: {kind: Thing, type: NCRef}", "ref: {kind: Thing}")
			}
			return s + tt.api
		})
		if tt.wantErr {
			wantCode(t, err, codeOverrideInvalid)
		} else if err != nil {
			t.Errorf("mode %s with %q: %v", tt.mode, tt.api, err)
		}
	}
	tests := []struct {
		name string
		edit func(t *testing.T, s string) string
		code string
	}{
		{
			name: "an unknown key",
			edit: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "ref: {kind: Thing}\n", "ref: {kind: Thing}\n        alias: thing\n")
			},
			code: codeOverrideInvalid,
		},
		{
			name: "a name that repeats the default reference name",
			edit: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "ref: {kind: Thing}\n", "name: parentRef\n        ref: {kind: Thing}\n")
			},
			code: codeOverrideUnused,
		},
		{
			name: "an unsupported reference type",
			edit: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "ref: {kind: Thing}\n", "ref: {kind: Thing, type: OtherRef}\n")
			},
			code: codeOverrideInvalid,
		},
		{
			name: "the default reference type does not need a key",
			edit: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "ref: {kind: Thing}\n", "ref: {kind: Thing, type: ResourceIDRef}\n")
			},
			code: codeOverrideInvalid,
		},
		{
			name: "a line for a field that the contract does not have",
			edit: func(t *testing.T, s string) string { return replaceOnce(t, s, "parentId:", "ownerId:") },
			code: codeOverrideUnused,
		},
		{
			name: "a line for a component that the resource does not use",
			edit: func(t *testing.T, s string) string {
				return s + "  ThingItem:\n    fields:\n      name:\n        ref: {kind: Thing}\n"
			},
			code: codeOverrideUnused,
		},
		{
			name: "a file of another resource",
			edit: func(t *testing.T, s string) string { return replaceOnce(t, s, "resource: RefThing", "resource: Thing") },
			code: "OVERRIDE_RESOURCE_MISMATCH",
		},
		{
			name: "a wrong mode",
			edit: func(t *testing.T, s string) string { return replaceOnce(t, s, "mode: existing", "mode: released") },
			code: codeOverrideInvalid,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantCode(t, checkRefThing(t, func(s string) string { return tt.edit(t, s) }), tt.code)
		})
	}
}

// A ref line on a field that is not a string id is an error.
func TestRefNeedsAStringID(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	overridesPath := filepath.Join(dir, "behavior-overrides.yaml")
	file := "resource: Thing\nmode: new\ntypes:\n  Thing:\n    fields:\n      enabled:\n        ref: {kind: Thing}\n"
	if err := os.WriteFile(overridesPath, []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Check(CheckOptions{Resource: "Thing", OpenAPIPath: filepath.Join("testdata", "openapi.yaml"), OverridesPath: overridesPath,
		E2EPath: filepath.Join("testdata", "root", "tools", "opgen", "kinds", "thing", "e2e.yaml")})
	wantCode(t, err, codeOverrideInvalid)
}

// A ref line names a kind of the operator.
func TestRefKindMustExist(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	path := filepath.Join(root, kindsDir, "refthing", "behavior-overrides.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(replaceOnce(t, string(data), "ref: {kind: Thing, type: NCRef}", "ref: {kind: Thingy, type: NCRef}")), 0o644); err != nil {
		t.Fatal(err)
	}
	wantCode(t, generateFromInput(input, root, root), codeOverrideInvalid)
}

// A released kind can use the one-rule NCRef for an optional field. An absent field must not
// write a zero id to the API request.
func TestOptionalReleasedReference(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	path := filepath.Join(root, kindsDir, "refthing", "behavior-overrides.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := replaceOnce(t, string(data), "parentId:\n        ref: {kind: Thing}", "parentId:\n        ref: {kind: Thing, type: NCRef}")
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	types, err := os.ReadFile(filepath.Join(root, apiDir, "refthing_types.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(types), "ParentRef *NCRef `json:\"parentRef,omitempty\"`") {
		t.Fatal("the optional reference lost its pointer or CR name")
	}
	conversion, err := os.ReadFile(filepath.Join(root, apiDir, "refthing_convert.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(conversion), "if in.ParentRef != nil {\n\t\tv2, err := ResolveResourceID(ctx, namespace, ResourceIDRef(*in.ParentRef), \"Thing\")") {
		t.Fatal("the optional reference does not guard the API assignment")
	}
}

// checkBodyIDThing runs opgen check on BodyIDThing with the overrides file that edit makes from the
// file of the seed root.
func checkBodyIDThing(t *testing.T, edit func(string) string) error {
	t.Helper()
	dir := filepath.Join("testdata", "root", "tools", "opgen", "kinds", "bodyidthing")
	data, err := os.ReadFile(filepath.Join(dir, "behavior-overrides.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "behavior-overrides.yaml")
	if err := os.WriteFile(path, []byte(edit(string(data))), 0o644); err != nil {
		t.Fatal(err)
	}
	return Check(CheckOptions{Resource: "BodyIDThing", OpenAPIPath: filepath.Join("testdata", "openapi.yaml"), OverridesPath: path})
}

// The validators and api keys of a kind that users already have.
func TestValidatorsAndAPIKeys(t *testing.T) {
	t.Parallel()
	if err := checkBodyIDThing(t, func(s string) string { return s }); err != nil {
		t.Fatalf("the seed file: %v", err)
	}
	tests := []struct {
		name string
		edit func(t *testing.T, s string) string
		code string
	}{
		{
			name: "the contract decides that Replace takes the id in the body",
			edit: func(t *testing.T, s string) string { return s },
			code: "OK",
		},
		{
			name: "an explicit api.updateIDInBody is rejected",
			edit: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "types:\n", "api:\n  updateIDInBody: true\ntypes:\n")
			},
			code: codeOverrideInvalid,
		},
		{
			name: "an explicit api.updateIDInBody false is rejected too",
			edit: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "types:\n", "api:\n  updateIDInBody: false\ntypes:\n")
			},
			code: codeOverrideInvalid,
		},
		{
			name: "an explicit api.updateIDOutsideWrapper is rejected",
			edit: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "types:\n", "api:\n  updateIDOutsideWrapper: true\ntypes:\n")
			},
			code: codeOverrideInvalid,
		},
		{
			name: "clientSetID requires an id in Create",
			edit: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "types:\n", "api:\n  clientSetID: true\ntypes:\n")
			},
			code: "CLIENT_SET_ID_NOT_IN_CREATE",
		},
		{
			name: "clientSetID false states the default",
			edit: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "types:\n", "api:\n  clientSetID: false\ntypes:\n")
			},
			code: "OK",
		},
		{
			name: "an empty api section",
			edit: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "types:\n", "api: {}\ntypes:\n")
			},
			code: codeOverrideInvalid,
		},
		{
			name: "mode existing without validators.inferred",
			edit: func(t *testing.T, s string) string {
				return replaceOnce(t, s, "validators:\n  inferred: false        # the released kind has no length or bound limits\n", "")
			},
			code: codeOverrideInvalid,
		},
		{
			name: "mode new with an api key",
			edit: func(t *testing.T, s string) string {
				s = replaceOnce(t, s, "validators:\n  inferred: false        # the released kind has no length or bound limits\n", "")
				return replaceOnce(t, s, "mode: existing", "mode: new")
			},
			code: codeOverrideInvalid,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkBodyIDThing(t, func(s string) string { return tt.edit(t, s) })
			if tt.code == "OK" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if tt.code == "" {
				if err == nil {
					t.Fatal("want an error")
				}
				return
			}
			wantCode(t, err, tt.code)
		})
	}
}

// validators.inferred: false on a contract without limits changes nothing, so the line is unused.
func TestInferredFalseWithoutLimitsIsUnused(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join("testdata", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	// An optional name without limits: a required string always has minLength 1.
	contract := string(data)
	for old, replacement := range map[string]string{
		"title: CreateBodyIDThingRequest\n              type: object\n              required: [name]": "title: CreateBodyIDThingRequest\n              type: object",
		"title: BodyIDThing\n              type: object\n              required: [id, name]":          "title: BodyIDThing\n              type: object\n              required: [id]",
		"BodyIDThing:\n      type: object\n      required: [id, name]":                                "BodyIDThing:\n      type: object\n      required: [id]",
		"minLength: 1, maxLength: 100, ":                                                              "",
		"minimum: 1, maximum: 10, ":                                                                   "",
	} {
		if !strings.Contains(contract, old) {
			t.Fatalf("the contract has no %q", old)
		}
		contract = strings.ReplaceAll(contract, old, replacement)
	}
	dir := t.TempDir()
	openAPI := filepath.Join(dir, "openapi.yaml")
	if err := os.WriteFile(openAPI, []byte(contract), 0o644); err != nil {
		t.Fatal(err)
	}
	overridesPath := filepath.Join("testdata", "root", "tools", "opgen", "kinds", "bodyidthing", "behavior-overrides.yaml")
	wantCode(t, Check(CheckOptions{Resource: "BodyIDThing", OpenAPIPath: openAPI, OverridesPath: overridesPath}), codeOverrideUnused)
}
