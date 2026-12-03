#!/usr/bin/env bash
# Derives the release metadata release.yml needs from a tag such as v1.2.3 or
# v1.0.0-rc.1, and prints it as key=value lines for $GITHUB_OUTPUT.
#
#   version         1.0.0-rc.1   tag without the leading v
#   bundle_version  1.0.0        numeric, for CFBundle(Short)Version(String)
#   prerelease      true|false   true when the tag has a -pre-release part
#   container_tags  comma-separated GHCR tags: :<version> plus :latest for a
#                   stable release, or :rc for a release candidate (never both)
#
# Usage: release-version.sh <tag> [image]
set -euo pipefail

tag="${1:?usage: release-version.sh <tag> [image]}"
image="${2:-ghcr.io/dirtybirthdaycake/ymmd}"

version="${tag#v}"
without_build="${version%%+*}"
core="${without_build%%-*}"

if ! [[ "$core" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo "release-version: '${tag}' is not a vMAJOR.MINOR.PATCH[-pre] tag" >&2
  exit 1
fi

prerelease=false
if [[ "$without_build" == *-* ]]; then
  prerelease=true
fi

# Container tags may not contain '+'.
image_version="${version//+/-}"
if [[ "$prerelease" == true ]]; then
  container_tags="${image}:${image_version},${image}:rc"
else
  container_tags="${image}:${image_version},${image}:latest"
fi

echo "version=${version}"
echo "bundle_version=${core}"
echo "prerelease=${prerelease}"
echo "container_tags=${container_tags}"
