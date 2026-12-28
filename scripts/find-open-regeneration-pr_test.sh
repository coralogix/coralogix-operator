#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export PATH="$tmp:$PATH" PR_FIXTURE="$tmp/prs.json"
cat > "$tmp/gh" <<'EOF'
#!/usr/bin/env bash
[[ ${GH_FAIL:-false} != true ]] || exit 1
cat "$PR_FIXTURE"
EOF
chmod +x "$tmp/gh"

printf '%s\n' '[{"headRefName":"feature/other","url":"https://example.test/other"}]' > "$PR_FIXTURE"
[[ -z $(bash "$root/scripts/find-open-regeneration-pr.sh") ]]

printf '%s\n' '[{"headRefName":"auto/sdk-regenerate","url":"https://example.test/legacy"},{"headRefName":"auto/sdk-regenerate-123-1","url":"https://example.test/new"}]' > "$PR_FIXTURE"
actual=$(bash "$root/scripts/find-open-regeneration-pr.sh")
[[ "$actual" == $'https://example.test/legacy\nhttps://example.test/new' ]]

if GH_FAIL=true bash "$root/scripts/find-open-regeneration-pr.sh" > /dev/null 2>&1; then
  echo 'GitHub failure must block publication' >&2
  exit 1
fi
printf '%s\n' 'not JSON' > "$PR_FIXTURE"
if bash "$root/scripts/find-open-regeneration-pr.sh" > /dev/null 2>&1; then
  echo 'Invalid JSON must block publication' >&2
  exit 1
fi
echo 'regeneration PR guard tests passed'
