#!/usr/bin/env bash
# Pin the Management SDK at a ref and regenerate every kind of tools/opgen/kinds.yaml from its
# API contract, with the CRDs, API docs, and Helm chart that follow from them.
# Usage: regenerate-from-sdk.sh <SDK ref: commit SHA, tag, or branch>
# Prints the name of each generated kind whose generated files changed, one per line, and
# nothing when the generated code is unchanged. Progress goes to stderr.
# There is no list of kinds to keep: the generator reads kinds.yaml, so a new kind is
# regenerated with no edit here. `opgen generate` writes nothing when one kind fails, so a
# failure stops the run.
set -euo pipefail

if [[ $# -ne 1 || -z $1 ]]; then
  printf '%s\n' 'usage: regenerate-from-sdk.sh <SDK ref>' >&2
  exit 2
fi
ref=$1
sdk=github.com/coralogix/coralogix-management-sdk

root=$(git rev-parse --show-toplevel)
cd "$root"

go get "$sdk@$ref" >&2
go mod tidy >&2
# The generator reads openapi.yaml of the pinned SDK from the module cache.
go mod download >&2
make codegen helm-sync-docs >&2

# A kind changed when one of its generated files did: the types, conversions, controller,
# coverage test, sample, e2e test, or manifest. Each is named after the kind in lower case,
# and a name ends there ("view" is not "viewfolder").
kinds=$(sed -nE 's/^[[:space:]]*-[[:space:]]+kind:[[:space:]]*([A-Za-z0-9]+)[[:space:]]*$/\1/p' tools/opgen/kinds.yaml)
git status --porcelain --untracked-files=all -- api internal/controller config/samples tests/e2e manifests |
  sed -nE 's#^.{3}(.*)$#\1#p' |
  while read -r path; do
    base=$(basename "$path")
    base=$(printf '%s' "${base%%.*}" | tr '[:upper:]' '[:lower:]')
    while read -r kind; do
      lower=$(printf '%s' "$kind" | tr '[:upper:]' '[:lower:]')
      if [[ $base == "$lower" || $base == "${lower}_"* ]]; then
        printf '%s\n' "$kind"
      fi
    done <<<"$kinds"
  done | sort -u
