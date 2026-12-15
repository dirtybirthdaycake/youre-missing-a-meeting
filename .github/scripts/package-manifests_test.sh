#!/usr/bin/env bash
# Tests for package-manifests.sh. Run: .github/scripts/package-manifests_test.sh
set -euo pipefail

script="$(cd "$(dirname "$0")" && pwd)/package-manifests.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0

fail() {
  echo "FAIL $1"
  failures=$((failures + 1))
}

a=$(printf 'a%.0s' {1..64})
b=$(printf 'b%.0s' {1..64})
c=$(printf 'c%.0s' {1..64})
d=$(printf 'd%.0s' {1..64})
cat > "$tmp/sums" <<SUMS
$a  ymm_v1.2.3_darwin_arm64.tar.gz
$b  ymm_v1.2.3_darwin_amd64.tar.gz
$c  ymm_1.2.3_windows_amd64.zip
$d  ymm_v1.2.3_windows_amd64_installer.exe
SUMS

"$script" v1.2.3 "$tmp/sums" "$tmp/out" o/r >/dev/null
cask="$tmp/out/Casks/youre-missing-a-meeting.rb"
scoop="$tmp/out/bucket/youre-missing-a-meeting.json"

grep -q 'version "1.2.3"' "$cask" || fail "cask version"
grep -q "arm:   \"$a\"" "$cask" || fail "cask arm64 sha256"
grep -q "intel: \"$b\"" "$cask" || fail "cask intel sha256"
grep -qF 'url "https://github.com/o/r/releases/download/v#{version}/ymm_v#{version}_darwin_#{arch}.tar.gz"' "$cask" || fail "cask url"
grep -q 'app "YoureMissingAMeeting.app"' "$cask" || fail "cask app"
grep -qF '"~/Library/Preferences/fyne/com.dirtybirthdaycake.ymm"' "$cask" || fail "cask zaps Fyne preferences"

if command -v jq >/dev/null; then
  [[ "$(jq -r .version "$scoop")" == "1.2.3" ]] || fail "scoop version"
  [[ "$(jq -r '.architecture."64bit".hash' "$scoop")" == "$c" ]] || fail "scoop hash"
  [[ "$(jq -r '.architecture."64bit".url' "$scoop")" == "https://github.com/o/r/releases/download/v1.2.3/ymm_1.2.3_windows_amd64.zip" ]] || fail "scoop url"
  [[ "$(jq -r '.autoupdate.architecture."64bit".url' "$scoop")" == 'https://github.com/o/r/releases/download/v$version/ymm_$version_windows_amd64.zip' ]] || fail "scoop autoupdate url"
else
  fail "jq is needed to check the Scoop manifest"
fi

# A pre-release, a tag without v and a release missing a file are refused.
for tag in v1.2.3-rc.1 1.2.3; do
  if "$script" "$tag" "$tmp/sums" "$tmp/bad" >/dev/null 2>&1; then
    fail "accepted $tag"
  fi
done
grep -v darwin_amd64 "$tmp/sums" > "$tmp/partial"
if "$script" v1.2.3 "$tmp/partial" "$tmp/bad" >/dev/null 2>&1; then
  fail "accepted a release without the Intel macOS archive"
fi

if [[ $failures -gt 0 ]]; then
  echo "$failures failure(s)"
  exit 1
fi
echo "ok   package-manifests.sh"
