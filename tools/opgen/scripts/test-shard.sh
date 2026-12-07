#!/usr/bin/env bash
# Runs one shard of the generator tests, so CI can spread them over runners. A shard runs every
# top-level test of internal/generator whose index in the sorted list, modulo the shard count, is the
# shard number. Shard 0 also runs the tests of the other packages. Extra arguments go to go test.
#
# usage: test-shard.sh <shard> <count> [go test flags]
set -euo pipefail

shard=${1:?usage: test-shard.sh <shard> <count> [go test flags]}
count=${2:?usage: test-shard.sh <shard> <count> [go test flags]}
shift 2
cd "$(dirname "${BASH_SOURCE[0]}")/.."

pkg=./internal/generator
pattern=""
i=0
while read -r name; do
  if (( i % count == shard )); then
    pattern+="${pattern:+|}$name"
  fi
  i=$((i + 1))
done < <(go test -list '.*' "$pkg" | grep '^Test' | sort)

if [[ -z "$pattern" ]]; then
  echo "shard $shard of $count has no tests" >&2
  exit 1
fi
go test "$@" -run "^(${pattern})\$" "$pkg"
if (( shard == 0 )); then
  # shellcheck disable=SC2046 # one argument per package
  go test "$@" $(go list ./... | grep -v '/internal/generator$')
fi
