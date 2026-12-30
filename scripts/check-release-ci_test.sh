#!/usr/bin/env bash
set -euo pipefail

check=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/check-release-ci.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# Stands in for gh: applies the script's own --jq filter to the test's API responses.
mkdir "$work/bin"
cat > "$work/bin/gh" <<'GH'
#!/usr/bin/env bash
set -euo pipefail
file=$WORK/checks.json
filter=""
while (($#)); do
  case "$1" in
    */actions/runs\?*) file=$WORK/runs.json ;;
    --jq) filter=$2; shift ;;
  esac
  shift
done
jq -r "$filter" "$file"
GH
chmod +x "$work/bin/gh"
export WORK=$work GH_REPO=owner/repo PATH="$work/bin:$PATH"

run() {
  jq -nc --arg name "$1" --arg path "$2" --arg status "$3" --arg conclusion "$4" \
    '{name: $name, path: $path, created_at: "2026-01-01T00:00:00Z", status: $status,
      conclusion: (if $conclusion == "" then null else $conclusion end)}'
}
passed() {
  local name
  for name in Container crd-validation helm-sync-check live-tests sanity unit-tests "Version Bump"; do
    if [[ "$name" != "${1:-}" ]]; then run "$name" ".github/workflows/$name.yaml" completed success; fi
  done
}
# expect <case> <exit code> [external check conclusion], with the workflow runs on stdin.
expect() {
  local got=0
  jq -s '{workflow_runs: .}' > "$work/runs.json"
  jq -n --arg conclusion "${3:-success}" '{check_runs: [
    {name: "CodeQL", app: {slug: "github-advanced-security"}, status: "completed", conclusion: $conclusion}
  ]}' > "$work/checks.json"
  "$check" abc > "$work/output" || got=$?
  if [[ "$got" != "$2" ]]; then
    printf 'FAIL: %s: exit %s, want %s: %s\n' "$1" "$got" "$2" "$(cat "$work/output")" >&2
    exit 1
  fi
}

doc=.github/workflows/tw-doc-review-caller.yml
passed | expect 'all passed' 0
{ passed; run "$doc" "$doc" completed failure; } | expect 'doc review failed to start' 0
{ passed; run 'TW doc review' "$doc" completed failure; } | expect 'doc review failed' 0
{ passed; run 'TW doc review' "$doc" in_progress ''; } | expect 'doc review running' 0
{ passed; run other .github/workflows/other.yaml completed failure; } | expect 'another workflow failed' 1
{ passed live-tests; run live-tests .github/workflows/live-tests.yaml completed failure; } |
  expect 'live tests failed' 1
{ passed live-tests; run live-tests .github/workflows/live-tests.yaml in_progress ''; } |
  expect 'live tests running' 2
passed live-tests | expect 'live tests not started' 2
passed | expect 'external check failed' 1 failure

printf '%s\n' 'check-release-ci tests passed'
