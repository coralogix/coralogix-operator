#!/usr/bin/env bash
set -euo pipefail

checker=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/check-version-change.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# fake_opgen writes a fake generator. Its output depends on what it is given, and on $1, so two
# fakes with different text produce different output.
fake_opgen() {
  local path=$1 text=$2
  cat >"$path" <<EOF
#!/usr/bin/env bash
case "\$1" in
  generate) printf '%s %s\n' "$text" "\$(cat tools/opgen/kinds.yaml)" >api/generated.go ;;
  check) printf 'check %s %s\n' "$text" "\$3" ;;
esac
EOF
  chmod +x "$path"
}
fake_opgen "$work/opgen-a" a
fake_opgen "$work/opgen-b" b

# fake_opgen_list writes a fake generator whose check has --resource-list: one run writes the
# report of each component, the same text that a check of one component prints. Its help exits 2,
# as the help of a Go flag set does. A check of one component prints other text, so a checker that
# misses the flag and checks one component per run reports different output.
fake_opgen_list() {
  local path=$1 text=$2
  cat >"$path" <<EOF
#!/usr/bin/env bash
case "\$1" in
  generate) printf '%s %s\n' "$text" "\$(cat tools/opgen/kinds.yaml)" >api/generated.go ;;
  check)
    if [[ "\$2" == -h ]]; then echo '  -resource-list string'; exit 2; fi
    if [[ "\$2" == --resource ]]; then echo 'one component per run'; exit 0; fi
    while read -r name; do printf 'check %s %s\n' "$text" "\$name" >"\$7/\$name.txt"; done <"\$3"
    ;;
esac
EOF
  chmod +x "$path"
}
fake_opgen_list "$work/opgen-list-a" a
fake_opgen_list "$work/opgen-list-b" b
printf 'openapi: 3.1.0\ncomponents:\n  schemas:\n    Thing:\n      type: object\n    Other:\n      type: object\n' >"$work/spec.yaml"
export SPEC=$work/spec.yaml

new_repo() {
  local repo=$1
  mkdir -p "$repo/tools/opgen/internal/version" "$repo/tools/opgen/internal/generator/testdata/golden" "$repo/api"
  git -C "$repo" init -q
  git -C "$repo" config user.email test@example.com
  git -C "$repo" config user.name Test
  git -C "$repo" config commit.gpgsign false
  printf 'kinds: []\n' >"$repo/tools/opgen/kinds.yaml"
  printf 'golden\n' >"$repo/tools/opgen/internal/generator/testdata/golden/thing.go"
  printf 'package generator\n' >"$repo/tools/opgen/internal/generator/generator.go"
  printf 'package api\n' >"$repo/api/doc.go"
  write_version "$repo" v0.1.0-beta.1
  commit_all "$repo" base
}

write_version() {
  printf 'package version\n\nconst Current = "%s"\n' "$2" >"$1/tools/opgen/internal/version/version.go"
}

commit_all() {
  git -C "$1" add .
  git -C "$1" commit -qm "$2"
}

passes() {
  local name=$1 repo=$2 base=$3 old=$4 new=$5
  if ! (cd "$repo" && OPGEN_OLD=$old OPGEN_NEW=$new "$checker" "$base") >"$work/out.txt" 2>&1; then
    printf '%s failed unexpectedly:\n' "$name" >&2
    cat "$work/out.txt" >&2
    exit 1
  fi
}

fails() {
  local name=$1 repo=$2 base=$3 old=$4 new=$5 reason=$6
  if (cd "$repo" && OPGEN_OLD=$old OPGEN_NEW=$new "$checker" "$base") >"$work/out.txt" 2>&1; then
    printf '%s passed unexpectedly\n' "$name" >&2
    exit 1
  fi
  if ! grep -qF "$reason" "$work/out.txt"; then
    printf '%s failed without "%s":\n' "$name" "$reason" >&2
    cat "$work/out.txt" >&2
    exit 1
  fi
}

# A change of code with the same output needs no new version.
repo="$work/same-output"
new_repo "$repo"
base=$(git -C "$repo" rev-parse HEAD)
printf 'package generator\n\n// refactor\n' >"$repo/tools/opgen/internal/generator/generator.go"
commit_all "$repo" refactor
passes "same output" "$repo" "$base" "$work/opgen-a" "$work/opgen-a"

# A change of output needs a new version.
fails "changed output" "$repo" "$base" "$work/opgen-a" "$work/opgen-b" "produce different output"
write_version "$repo" v0.1.0-beta.2
commit_all "$repo" new-version
passes "changed output with a new version" "$repo" "$base" "$work/opgen-a" "$work/opgen-b"

# A binary with --resource-list checks every component in one run, and its reports match those of an
# older binary that checks one component per run.
repo="$work/resource-list"
new_repo "$repo"
base=$(git -C "$repo" rev-parse HEAD)
printf 'package generator\n\n// one run checks every component\n' >"$repo/tools/opgen/internal/generator/generator.go"
commit_all "$repo" resource-list
passes "same output, old binary without --resource-list" "$repo" "$base" "$work/opgen-a" "$work/opgen-list-a"
passes "same output, both with --resource-list" "$repo" "$base" "$work/opgen-list-a" "$work/opgen-list-a"
fails "changed output with --resource-list" "$repo" "$base" "$work/opgen-list-a" "$work/opgen-list-b" "produce different output"

# A comment next to the version is not a new version.
repo="$work/comment-only"
new_repo "$repo"
base=$(git -C "$repo" rev-parse HEAD)
printf '// comment only\n' >>"$repo/tools/opgen/internal/version/version.go"
commit_all "$repo" comment
fails "comment-only version edit" "$repo" "$base" "$work/opgen-a" "$work/opgen-b" "is still v0.1.0-beta.1"

# The version must stay readable.
repo="$work/missing-version"
new_repo "$repo"
base=$(git -C "$repo" rev-parse HEAD)
printf 'package version\n' >"$repo/tools/opgen/internal/version/version.go"
commit_all "$repo" no-version
fails "missing version" "$repo" "$base" "$work/opgen-a" "$work/opgen-a" "missing or invalid"

# A golden file of the generator tests is output of the generator.
repo="$work/golden"
new_repo "$repo"
base=$(git -C "$repo" rev-parse HEAD)
printf 'new golden\n' >"$repo/tools/opgen/internal/generator/testdata/golden/thing.go"
commit_all "$repo" golden
fails "changed golden file" "$repo" "$base" "$work/opgen-a" "$work/opgen-a" "golden files changed"

# A change outside the generator, in its scripts, in the kinds it generates, or in versions.yaml runs
# nothing.
repo="$work/outside"
new_repo "$repo"
base=$(git -C "$repo" rev-parse HEAD)
printf 'readme\n' >"$repo/README.md"
mkdir -p "$repo/tools/opgen/scripts" "$repo/tools/opgen/kinds/thing"
printf '# script\n' >"$repo/tools/opgen/scripts/x.sh"
printf 'kinds:\n  - kind: Thing\n    resource: Thing\n' >"$repo/tools/opgen/kinds.yaml"
printf 'resource: Thing\n' >"$repo/tools/opgen/kinds/thing/behavior-overrides.yaml"
printf 'Thing: v0.1.0-beta.1\n' >"$repo/tools/opgen/versions.yaml"
commit_all "$repo" outside
passes "change outside the generator" "$repo" "$base" "$work/opgen-a" "$work/opgen-b"

# A new generator has no base to compare.
repo="$work/new-generator"
mkdir -p "$repo"
git -C "$repo" init -q
git -C "$repo" config user.email test@example.com
git -C "$repo" config user.name Test
git -C "$repo" config commit.gpgsign false
printf 'base\n' >"$repo/README.md"
commit_all "$repo" base
base=$(git -C "$repo" rev-parse HEAD)
mkdir -p "$repo/tools/opgen/internal/version"
write_version "$repo" v0.1.0-beta.1
commit_all "$repo" add-generator
passes "new generator" "$repo" "$base" "$work/opgen-a" "$work/opgen-b"
