#!/usr/bin/env bash
# Tests for release-version.sh. Run: .github/scripts/release-version_test.sh
set -euo pipefail

script="$(dirname "$0")/release-version.sh"
img="ghcr.io/o/ymmd"
failures=0

expect() {
  local tag="$1" want="$2" got
  got="$("$script" "$tag" "$img" | tr '\n' ' ')"
  if [[ "$got" != "$want" ]]; then
    echo "FAIL $tag"
    echo "  want: $want"
    echo "  got:  $got"
    failures=$((failures + 1))
  else
    echo "ok   $tag"
  fi
}

expect_error() {
  local tag="$1"
  if "$script" "$tag" "$img" >/dev/null 2>&1; then
    echo "FAIL $tag: expected an error"
    failures=$((failures + 1))
  else
    echo "ok   $tag (rejected)"
  fi
}

expect v1.2.3 "version=1.2.3 bundle_version=1.2.3 prerelease=false container_tags=$img:1.2.3,$img:latest "
expect v1.0.0-rc.1 "version=1.0.0-rc.1 bundle_version=1.0.0 prerelease=true container_tags=$img:1.0.0-rc.1,$img:rc "
expect v0.0.0-rc.1 "version=0.0.0-rc.1 bundle_version=0.0.0 prerelease=true container_tags=$img:0.0.0-rc.1,$img:rc "
expect v0.1.0-rc1 "version=0.1.0-rc1 bundle_version=0.1.0 prerelease=true container_tags=$img:0.1.0-rc1,$img:rc "
expect v10.20.30 "version=10.20.30 bundle_version=10.20.30 prerelease=false container_tags=$img:10.20.30,$img:latest "
expect v1.2.3+build.5 "version=1.2.3+build.5 bundle_version=1.2.3 prerelease=false container_tags=$img:1.2.3-build.5,$img:latest "
expect v1.2.3-rc.1+build.5 "version=1.2.3-rc.1+build.5 bundle_version=1.2.3 prerelease=true container_tags=$img:1.2.3-rc.1-build.5,$img:rc "

expect_error main
expect_error v1.2
expect_error v1.2.x
expect_error v01.2.3
expect_error vv1.2.3

if (( failures > 0 )); then
  echo "$failures failure(s)"
  exit 1
fi
echo "all passed"
