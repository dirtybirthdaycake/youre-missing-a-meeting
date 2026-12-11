#!/usr/bin/env bash
# Fails unless exactly one GitHub release (draft or published) exists for the
# tag, and it holds GoReleaser's Windows archive. Two releases for one tag
# split the assets: the macOS, Windows installer and signing jobs pick one of
# them by tag, and publish-release publishes that one (v0.3.1 to v0.3.3
# shipped with only the macOS files this way).
#
# Usage: check-single-release.sh <tag> <owner/repo>   (needs gh and GH_TOKEN)
set -euo pipefail

tag="$1"
repo="$2"

# Drafts are only visible through the list endpoint, not "get by tag".
releases="$(
  gh api "repos/${repo}/releases?per_page=100" --paginate \
    --jq ".[] | select(.tag_name == \"${tag}\") | [.id, .draft, .name, ([.assets[].name] | join(\" \"))] | @tsv"
)"

count=0
if [[ -n "$releases" ]]; then
  count="$(printf '%s\n' "$releases" | wc -l)"
fi

if [[ "$count" -ne 1 ]]; then
  echo "::error::expected exactly one release for ${tag}, found ${count}"
  if [[ "$count" -gt 1 ]]; then
    printf '%s\n' "$releases" | cut -f1-3
    echo "Delete the stray release (keep the one release-please created) and re-run this workflow."
  fi
  exit 1
fi

name="$(printf '%s\n' "$releases" | cut -f3)"
assets="$(printf '%s\n' "$releases" | cut -f4)"
if ! grep -Eq "(^| )ymm_[^ ]*_windows_amd64\.zip( |$)" <<<"$assets"; then
  echo "::error::release ${name} for ${tag} has no GoReleaser Windows archive"
  echo "assets: ${assets:-none}"
  exit 1
fi

echo "one release for ${tag}: ${name}"
