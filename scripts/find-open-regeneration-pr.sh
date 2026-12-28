#!/usr/bin/env bash
# Print URLs of open regeneration PRs, including the legacy fixed branch. Fail closed if the
# GitHub query or its JSON cannot be read. Called from a checkout of the target repository.
set -euo pipefail

pull_requests=$(gh pr list --state open --limit 1000 --json headRefName,url)
jq -r 'if type != "array" then error("expected a PR list") else . end |
  [.[] | select(.headRefName == "auto/sdk-regenerate" or
    (.headRefName | startswith("auto/sdk-regenerate-"))) | .url] | join("\n")' <<<"$pull_requests"
