---
name: fix-api-pr-iac-gap
description: "Use when you are given an API PR (a PR URL from the management API repo) that fails opgen, or that needs operator work before the operator can generate it: make it pass opgen check, generate, build, unit tests, and the kind's e2e locally, open the operator PR, then post one gap-fix marker comment on the API PR. Do NOT use when the fix belongs in the API proto (the backend owns that), when no operator kind uses the changed API, or for an SDK bump that needs no code change."
---

# Fix an IaC gap for an API PR

**Trigger:** someone gives you an API PR URL. Its change fails `opgen` (`check`, generate, build, unit tests, or e2e), or a field cannot reach the CRD without operator work. API PRs have no operator preview comment. The failure comes from the user's report or from your own run.

**Input:** the API PR URL. Take the repository and the number only from that URL. Never write the URL, the PR number, a Jira key, or a DEV field name into this repository: no code, comment, test fixture, commit message, PR title, or PR body. The release notes are built from the PRs. This repository is public, and the API repository is private.

## Steps

1. **Read the failure.** Use the user's report. If there is none, find the kind and run `check` (step 3). `gh pr diff <API PR URL>` shows the changed API. The `resource` of `tools/opgen/kinds.yaml` maps the OpenAPI component to the kind. One component can back several kinds (the TCO policies). Note the kind, the failing stage, and the issue codes (`RENDERER_SHAPE_UNSUPPORTED`, `OPERATOR_UPDATE_ONLY_FIELD`, `E2E_COVERAGE_MISSING`, ...). A stage that prints no code gets its stage name: `GENERATE_FAILED`, `BUILD_FAILED`, `UNIT_TESTS_FAILED`, or `E2E_FAILED`. If no kind uses the component, stop and ask the user: a new kind is not a gap fix.
2. **Decide who owns the fix.** Each issue prints a code, a location, and a remediation line.
	- The API proto is wrong or missing a fact. The remediation says to correct the source OpenAPI contract (for example `ENUM_ZERO_INVALID`), and the proto is the cause: **stop.** The backend fixes it in the proto. Tell the user which code and field, and post nothing.
	- Our pipeline in the API repository is wrong (OpenAPI generator, lint, preview script): **stop here too,** and tell the user. That fix happens in the API repository, and it posts its own marker there (`where: api-mechanism`).
	- The fix belongs in the shared `iac` module of the SDK repository: **stop** and ask the user. These marker rules do not cover it.
	- `SDK_SYMBOL_MISSING` or `SDK_SOURCE_MISMATCH` on the pinned SDK is no gap. The SDK has not synced the change yet.
	- The operator is wrong or lacks support (generator, `behavior-overrides.yaml`, `e2e.yaml`, a hook, controller or API code): continue.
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
4. **Fix it in the operator.** Prefer a generator change that works for every kind over a line for one kind. Follow "Operator Generator (opgen)" in `AGENTS.md`, and the `write-opgen-hook` skill for a hook. Test a new generator shape with the synthetic contract in `tools/opgen/internal/generator/testdata`, with generic names. A per-kind line that names a DEV field cannot land yet. It would put the DEV name in this repository, and on the pinned SDK opgen rejects a line that names nothing (`OVERRIDE_UNUSED`, `E2E_VALUE_UNUSED`). Keep that line for the SDK bump PR after the API publishes the field.
5. **Prove it passes locally.** All of these must pass:
	- `opgen check` on the candidate spec.
	- `GOMODCACHE=<private> make codegen`, then the build and `make unit-tests` with the same cache.
	- When the generator changed: `make opgen-test`; `cd tools/opgen && go test ./internal/generator -update`, and review the golden diff; a new `-beta.N` in `tools/opgen/internal/version/version.go`; `tools/opgen/scripts/check-version-change.sh <base>` and `cd tools/opgen && go run ./cmd/opgen check-schema --base <base>`, with `<base>` from `git merge-base origin/main HEAD`.
	- Back on the pinned SDK (no private cache): `make codegen`, `make lint`, and `make unit-tests`. Commit only what the pinned SDK generates. Nothing from the candidate goes in.
	- `scripts/run-generated-e2e.sh all <Kind>` on the pinned SDK. The e2e image builds in Docker from `go.mod`, so it cannot use the candidate SDK. This run proves that the kind still works. The live test of the new field runs after the SDK bump. Record test names and pass/fail only.
6. **Open the operator PR.** Ask the user before you push. Open it against `main` with a conventional title (`fix(opgen): ...`). The title and body describe the operator change in operator words, with nothing from the API PR (see **Input**).
7. **Post one marker comment on the API PR.** See **Marker**. Show the comment to the user and wait for approval before you post it.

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
