#!/usr/bin/env bash
# Checks that release-please and GoReleaser write to the same GitHub release.
# Run: .github/scripts/release-config_test.sh   (needs jq and yq v4)
#
# release-please creates the draft release named "vX.Y.Z" and its tag.
# GoReleaser can only find a draft by listing drafts and matching the release
# NAME (use_existing_draft), because "get release by tag" skips drafts. If any
# of these settings drift, GoReleaser creates a second release and the assets
# are split across the two (v0.3.3).
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
rp="$root/release-please-config.json"
gr="$root/.goreleaser.yml"
failures=0

check() {
  local what="$1" want="$2" got="$3"
  if [[ "$got" != "$want" ]]; then
    echo "FAIL $what: want $want, got $got"
    failures=$((failures + 1))
  else
    echo "ok   $what"
  fi
}

check "release-please creates the GitHub release (skip-github-release unset or false)" \
  false "$(jq -r '."skip-github-release" // false' "$rp")"
check "release-please release is a draft" \
  true "$(jq -r '.draft // false' "$rp")"
check "release-please creates the tag for the draft" \
  true "$(jq -r '."force-tag-creation" // false' "$rp")"
check "release-please names the release after the tag (include-v-in-release-name)" \
  true "$(jq -r '."include-v-in-release-name" // true' "$rp")"
check "release-please packages have no component in the release name" \
  "" "$(jq -r '[.packages[] | .component // empty] | join(",")' "$rp")"

check "GoReleaser reuses the existing draft" \
  true "$(yq -r '.release.use_existing_draft // false' "$gr")"
check "GoReleaser release name matches release-please's" \
  '{{.Tag}}' "$(yq -r '.release.name_template' "$gr")"
check "GoReleaser keeps release-please's notes" \
  keep-existing "$(yq -r '.release.mode' "$gr")"
check "GoReleaser does not delete existing drafts" \
  false "$(yq -r '.release.replace_existing_draft // false' "$gr")"

if [[ "$failures" -gt 0 ]]; then
  echo "$failures check(s) failed"
  exit 1
fi
