---
name: fix-api-pr-iac-gap
description: "Use when you are given an API PR (a PR URL from the management API repo) that fails opgen, or that needs operator work before the operator can generate it: first decide if the API contract is the problem, then make one general generator fix that passes opgen check, generate, build, unit tests, and the kind's e2e locally, open the operator PR, and post one gap-fix marker comment on the API PR. Also use it to review a gap-fix PR. Do NOT use when the fix belongs in the API proto (the backend owns that), when no operator kind uses the changed API, or for an SDK bump that needs no code change."
---

# Fix an IaC gap for an API PR

**Trigger:** someone gives you an API PR URL. Its change fails `opgen` (`check`, generate, build, unit tests, or e2e), or a field cannot reach the CRD without operator work. API PRs have no operator preview comment. The failure comes from the user's report or from your own run.

**Input:** the API PR URL. Take the repository and the number only from that URL. Never write the URL, the PR number, a Jira key, or a DEV field name into this repository: no code, comment, test fixture, commit message, PR title, or PR body. The release notes are built from the PRs. This repository is public, and the API repository is private.

**Two hard rules.** A gap fix that breaks one of them is wrong, even when every test passes.

1. **The API goes first.** When a new API does not reach the operator, the contract is usually the problem. Fix the API, not the generator. Step 2 decides.
2. **One fix for the shape, not for the resource.** The next API with the same shape must reach the operator with no work here. Step 4 says how.

**Scope.** The rules hold for every change that makes an API reach the operator: an API PR, a backend change with no PR, or a published API that a new PR exposes. With no API PR, follow the same steps and skip the marker. A migration of a released resource from handwritten to generated code is different. Step 2 still asks if the API should change. When the API is stable or deprecated and cannot, an override line or hook may state the released behavior: the "no new override line" rule of step 4 is for new surface. The migration follows its own rules, as "Operator Generator (opgen)" in `AGENTS.md` describes. In an incident on a released resource, tell the user the API fix and a workaround. A stopgap here is the user's call.

## Steps

1. **Read the failure.** Use the user's report. If there is none, find the kind and run `check` (step 3). `gh pr diff <API PR URL>` shows the changed API. The `resource` of `tools/opgen/kinds.yaml` maps the OpenAPI component to the kind. One component can back several kinds (the TCO policies). Note the kind, the failing stage, and the issue codes (`RENDERER_SHAPE_UNSUPPORTED`, `OPERATOR_UPDATE_ONLY_FIELD`, `E2E_COVERAGE_MISSING`, ...). A stage that prints no code gets its stage name: `GENERATE_FAILED`, `BUILD_FAILED`, `UNIT_TESTS_FAILED`, or `E2E_FAILED`. If no kind uses the component, stop and ask the user: a new kind is not a gap fix.
2. **Decide who owns the fix. Check the API first.** Each issue prints a code, a location, and a remediation line. Answer these questions in order. The first "yes" means the API owns the fix.
	- **Does the generator refuse the shape on purpose?** A code whose remediation names the contract is a rule, not a gap. Examples: `ENUM_ZERO_INVALID`, `RESPONSE_WRAPPER_UNSUPPORTED`, `ID_QUERY_UNSUPPORTED`, `RESPONSE_MAP_UNSUPPORTED`, `FIELD_SERVER_DEFAULT_UNDECLARED`, `SERVER_OWNED_FIELD_UNDECLARED`, `OPERATOR_UPDATE_ONLY_FIELD`. Never relax, skip, or add an exception to such a check for one API. A remediation that only says the shape is unsupported ("Use a resource shape that the renderer supports") names no rule: go on to the next questions.
	- **Does an API rule name the shape?** Read these sections of `CLAUDE.md` in the API repository: "IaC contract", "Server-chosen value", "Update contract", "Required presence", "Required value", and "Field contract". The shape is still an API shape when it passes the API lint only through a baseline line. Typical shapes:
		- Create or Update returns `{"widgetId": "..."}` or a wrapper, not the Get resource.
		- The id is in the body or the query, not in the path of Get.
		- Update takes a field (often a list item `id`) that Create does not take.
		- A request field has another name or shape in the response.
		- The server picks a value that the contract does not declare (Terraform shows it as `was null, but now "X"`).
		- A "not found" read answers with another status than 404.
	- **Does the e2e fail because the API returns another value than the CR sent?** A value that the server picks or normalizes is an API failure, even when operator code could hide it.
	- **Does the fix need a fact that only the backend knows?** Examples: a valid test value, a default, how the server matches list items, how it normalizes a value. The API states it in the contract, or in `iac/knobs.yaml` of the API repository. A new override key that a person must set for one kind (`matchBy`, `gone`, `idInQuery`) is this case.
	- **Do you know that the same API needs a fix in more than one IaC repository** (Terraform provider, operator, MCP, View as Code)? Then the contract is the problem.

	Three more facts for this step:

	- Read the rules of the API repository's current `master`, not of the API PR's branch. A rule can be newer than the PR.
	- Support in the generator does not make a shape valid. The generator can support a shape from before the API rule existed. For new surface, the API rule wins.
	- A fact can have nowhere to go: no contract field, extension, or knob can state it yet. Then the fix is a new knob in the API repository (our pipeline). Stop and tell the user.

	**Exception: the API fix would break a published API.** A DEV element can change freely, and a new field or a new API is DEV. So the API fix of new surface is never breaking. A stable shape cannot change in a way that breaks clients (`oasdiff breaking` fails it in the API repository): remove or rename a field, add a wrapper, move an id, make a client field `OUTPUT_ONLY`. A preview shape has no compatibility guarantee, but it changes only in an API PR of its own: ask the user. Look for a non-breaking API fix first. Example: keep the field, and add a read-only `effective<Name>` field for the value that the server picks. Only when no such fix exists does the operator take the shape. The fix is still general (step 4), and the PR body names the stable path and the break.

	- Breaking means anything that a client of the stable API can see: a removed, renamed, or retyped field, a moved property, a new required field, another status code or error.
	- A deprecated API (an operation with `deprecated: true`, or a `DEPRECATED` restriction) never changes. Treat it as stable.
	- A new path next to a deprecated old one is a new API, not a fix. Ask the user.
	- When the API PR already breaks the same stable path, ask the user to put the API fix into that break.
	- When the exception applies but the fix needs a per-resource fact, stop and ask the user.

	When the API owns the fix: **stop.** Tell the user the code, the JSON path, the rule that the shape breaks, and the API fix. Post nothing. Example:

	```text
	RESPONSE_WRAPPER_UNSUPPORTED: Create returns {"widgetId": "..."}, Get returns the widget.
	Rule: write-resource (Create and Update return the component that Get returns).
	API fix: response_body: "widget" on the Create binding. No operator change.
	```

	- Our pipeline in the API repository is wrong (OpenAPI generator, lint, preview script): **stop here too,** and tell the user. That fix happens in the API repository, and it posts its own marker there (`where: api-mechanism`).
	- The fix belongs in the shared `iac` module of the SDK repository: **stop** and ask the user. These marker rules do not cover it.
	- `SDK_SYMBOL_MISSING` or `SDK_SOURCE_MISMATCH` on the pinned SDK is no gap. The SDK has not synced the change yet.
	- The operator is wrong or lacks support for a valid contract: continue. Example: a closed list in an overrides file (`groups`, `requestValueBy`) that a new oneOf arm or enum value outgrows (step 4).
3. **Reproduce locally.** Build the candidate spec of the API PR head as the API repository's Terraform preview does (its `Build candidate OpenAPI` step: promote the selected DEV source, then keep the facade `openapi.yaml`). Run `check` first, from `tools/opgen`:

	```bash
	go run ./cmd/opgen check --resource <component> --kind <Kind> --openapi <candidate openapi.yaml> \
	  --e2e kinds/<kind>/e2e.yaml --overrides kinds/<kind>/behavior-overrides.yaml
	```

	Pass `--e2e` and `--overrides` when the kind has these files. Without them, a released kind reports problems that its files settle. A collection kind (`collection: true`) has no `check`. Start it at generate. Then reproduce the failure at the stage that failed. It must fail the same way:
	- `check`: the command above fails.
	- Generate: `GOMODCACHE=<private> make codegen` fails. `opgen generate` reads `openapi.yaml` and the SDK packages of the version that the root `go.mod` pins, from the module cache. A `replace` or a `go.work` fails with `SDK_SOURCE_MISMATCH`. Build a private cache that holds the candidate SDK with steps 1 to 5 of the `tfgen-generate-against-candidate-sdk` skill of the Terraform provider repository.
	- Build: `GOMODCACHE=<private> GOPROXY=off go build ./... && go vet ./...` fails after generation.
	- Unit tests: `GOMODCACHE=<private> make unit-tests` fails. It runs the kind's offline coverage test (`<kind>_coverage_test.go`) in envtest.
	- E2E: `scripts/run-generated-e2e.sh all <Kind>` fails. It asks for the API key with a hidden prompt.

	A later stage can fail while `check` passes. That is expected: `check` does not load the SDK.
4. **Fix the shape in the generator.** Follow "Operator Generator (opgen)" in `AGENTS.md`.
	- **Name the shape first.** Write one sentence in contract words, with no resource name. Good: "an optional nested object that the response lists in `required`". Bad: "the `spec.schedule` of the Alert kind".
	- **Key the code on the contract.** Decide from what the spec says: types, `required`, `readOnly`, `default`, the oneOf form, an `x-` extension. Never decide from a resource, component, operationId, path, or field name. No name heuristic such as `strings.Contains(name, "label")`. A name convention that the contract documents is part of the contract: `updateMask`, `requestId`, an enum value named after its oneOf arm. Guessing a meaning from part of a name is the heuristic.
	- **Cover every placement.** The shape can sit at the top level, in a nested object, in a list item, in a map value, and in a oneOf arm. Each placement generates right, or stops with a code. Nothing generates wrong in silence.
	- **One rule, every reader.** `check` and `generate` use the same model code. A rule that the shared `iac` model owns is changed there (step 2), not copied into opgen.
	- **No new override line, override key, or hook.** A gap fix adds no line to `tools/opgen/kinds/<kind>/behavior-overrides.yaml`, no new override key, and no `<kind>_hooks.go` step. A line states released behavior only, and a new kind has no such file. A new key that a person must set per kind is a fact that the API must state (step 2). A line in `e2e.yaml` is only for an e2e value that the contract cannot state (a prerequisite object). A per-kind line that names a DEV field cannot land anyway: it would put the DEV name in this repository, and on the pinned SDK opgen rejects a line that names nothing (`OVERRIDE_UNUSED`, `E2E_VALUE_UNUSED`). Adding an item to an existing line counts as a new line. A closed list in an overrides file (`groups`, `requestValueBy`) that a new oneOf arm or enum value outgrows is a generator gap: the generator completes the list from the contract. If you still think that you need one of these, stop and ask the user.
	- **Test with a made-up contract.** Use the synthetic contract in `tools/opgen/internal/generator/testdata`, with generic names. Do not copy the real resource.
	- **Sweep the other kinds.** Search the full spec of the API repository (`apidocs.swagger.json`, every tier) for other components with the same shape. Run `opgen check` for each kind in `tools/opgen/kinds.yaml` that has it, and for each component with the shape that has no kind yet (`--resource <component> --kind <Name>`). Each one passes, or fails for another reason that you state.
5. **Prove it passes locally.** All of these must pass:
	- `opgen check` on the candidate spec.
	- `GOMODCACHE=<private> make codegen`, then the build and `make unit-tests` with the same cache.
	- When the generator changed: `make opgen-test`; `cd tools/opgen && go test ./internal/generator -update`, and review the golden diff; a new `-beta.N` in `tools/opgen/internal/version/version.go`; `tools/opgen/scripts/check-version-change.sh <base>` and `cd tools/opgen && go run ./cmd/opgen check-schema --base <base>`, with `<base>` from `git merge-base origin/main HEAD`.
	- Back on the pinned SDK (no private cache): `make codegen`, `make lint`, and `make unit-tests`. Commit only what the pinned SDK generates. Nothing from the candidate goes in.
	- `scripts/run-generated-e2e.sh all <Kind>` on the pinned SDK. The e2e image builds in Docker from `go.mod`, so it cannot use the candidate SDK. This run proves that the kind still works. The live test of the new field runs after the SDK bump. Record test names and pass/fail only.
	- The sweep of step 4.
	- No resource-specific name in the generator code: `git diff origin/main -- tools/opgen ':!**/testdata/**' ':!**/*_test.go'` holds no resource, component, or field name of the API change.
6. **Open the operator PR.** Ask the user before you push. Open it against `main` with a conventional title (`fix(opgen): ...`). The title and body describe the operator change in operator words, with nothing from the API PR (see **Input**). It has this section:

	```markdown
	## Generality
	- Shape: <one sentence in contract words>
	- Placements: top level, nested object, list item, map value, oneOf arm (each generates right or refused with a code)
	- Other resources with the shape: <public resource names, and the result of each>
	- Why not the API: <the step 2 question that pointed here, or the stable path that the API fix would break>
	```

7. **Post one marker comment on the API PR.** See **Marker**. Show the comment to the user and wait for approval before you post it. When step 2 gave part of the change to the API, post the marker for the part that you fixed here, and tell the user about the rest.

## Review a gap-fix PR

Ask the questions in this order. The first "no" is a finding.

1. **Is this repository the right owner?** Apply the step 2 questions to the shape. If one says "API" and the API fix does not break a stable API, request the API fix instead. A passing build does not change this.
2. **Is the shape named?** The PR body has the **Generality** section, and the shape sentence names no resource.
3. **Is the code keyed on the contract?** No resource, component, operationId, path, or field name in the generator code, and no name heuristic.
4. **Is every placement covered?** Each one generates right or stops with a code.
5. **No new override line, override key, or hook?**
6. **Is there a test with generic names, and a sweep result?**

## Marker

Pick `where` from the files that the operator PR changes. If more than one applies, use the first one in this list:

| `where` | Files |
| --- | --- |
| `generator` | `tools/opgen/**`, except `internal/generator/testdata/` (golden output included), docs, `versions.yaml`, and the per-kind input of the next row |
| `overrides` | Per-kind input (`tools/opgen/kinds.yaml`, `tools/opgen/kinds/<kind>/`: `behavior-overrides.yaml`, `e2e.yaml`, `collection.yaml`), a hook (`<kind>_hooks.go`), or other handwritten code under `api/` or `internal/` |

A PR that changes only generated files, `go.mod`, `go.sum`, or docs gets no marker. That delivery needed no code change by us. Generated files are:

- Files with the opgen header `Code generated by coralogix-operator-codegen. DO NOT EDIT.` (types, conversions, controllers, coverage tests, samples, e2e tests, `versions.yaml`, `coverage-shards.yaml`).
- The other output of `make codegen`: `zz_generated.deepcopy.go` (`Code generated by controller-gen. DO NOT EDIT.`), `config/crd/bases/`, `config/rbac/role.yaml`, `docs/api.md`, `manifests/*.json`, the Helm chart CRDs, and the `# BEGIN generated kinds` blocks.

Post exactly this shape, with `gh pr comment <API PR URL> --body-file <file>`:

```markdown
<!-- iac-gap-fix:v1 {"tool":"operator","pr":842,"where":"generator","codes":["RENDERER_SHAPE_UNSUPPORTED"]} -->
IaC follow-up: coralogix-operator#842 changes the generator so this change generates (RENDERER_SHAPE_UNSUPPORTED).
```

- One comment per operator PR. A second operator PR for the same API PR gets its own comment. The tracking counts all markers of one API PR and tool as one delivery, and takes the biggest `where` (`generator` before `overrides`).
- Post it when the operator PR opens. The merge time is read from GitHub later.
- No `@` mentions.

**Why:** the team tracks which API changes reached the operator with no operator work, and which needed a generator or override change. Only the person who fixed the gap knows the cause for sure. The marker records it on the API PR, so this public repository holds nothing from that PR.
