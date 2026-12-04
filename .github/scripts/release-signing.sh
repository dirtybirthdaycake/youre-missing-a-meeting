#!/usr/bin/env bash
# Signs a release's checksum manifest for the in-app updater
# (desktop/internal/updater/signature.go). See docs/releasing.md,
# "Release signing key".
#
# The private key (PEM, Ed25519) comes from $RELEASE_SIGNING_KEY; the public
# keys the app trusts are the PEM blocks in $RELEASE_PUBLIC_KEYS (default
# desktop/internal/updater/release_signing_key.pem).
#
#   release-signing.sh check
#       Fails unless the private key is set and its public half is one of the
#       trusted keys. release.yml runs this before anything is published.
#
#   release-signing.sh sign <tag> <assets-dir> <out-dir>
#       Writes <out-dir>/ymm_<tag>_SHA256SUMS (sha256sum of every file in
#       <assets-dir>, except earlier manifests) and its base64 Ed25519
#       signature <out-dir>/ymm_<tag>_SHA256SUMS.sig, then verifies the
#       signature against the trusted keys.
set -euo pipefail

public_keys="${RELEASE_PUBLIC_KEYS:-$(dirname "$0")/../../desktop/internal/updater/release_signing_key.pem}"

die() {
  echo "release-signing: $*" >&2
  exit 1
}

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# Writes the private key to a file only this user can read.
load_key() {
  [[ -n "${RELEASE_SIGNING_KEY:-}" ]] ||
    die "the RELEASE_SIGNING_KEY secret is not set (see docs/releasing.md)"
  (umask 077 && printf '%s\n' "$RELEASE_SIGNING_KEY" > "$work/key.pem")
  openssl pkey -in "$work/key.pem" -noout 2>/dev/null ||
    die "RELEASE_SIGNING_KEY is not a PEM private key"
  [[ "$(openssl pkey -in "$work/key.pem" -noout -text 2>/dev/null | head -n 1)" == ED25519* ]] ||
    die "RELEASE_SIGNING_KEY is not an Ed25519 key"
}

# Fails unless the key's public half is one of the trusted keys.
check_trusted() {
  [[ -f "$public_keys" ]] || die "$public_keys does not exist"
  local pub
  pub="$(openssl pkey -in "$work/key.pem" -pubout | sed -n 2p)"
  grep -qxF "$pub" "$public_keys" ||
    die "the public half of RELEASE_SIGNING_KEY is not in $public_keys; the app would refuse the release"
}

cmd="${1:-}"
case "$cmd" in
  check)
    load_key
    check_trusted
    echo "release-signing: key is set and trusted by the app"
    ;;
  sign)
    tag="${2:?usage: release-signing.sh sign <tag> <assets-dir> <out-dir>}"
    assets="${3:?usage: release-signing.sh sign <tag> <assets-dir> <out-dir>}"
    out="${4:?usage: release-signing.sh sign <tag> <assets-dir> <out-dir>}"
    load_key
    check_trusted
    manifest="$out/ymm_${tag}_SHA256SUMS"
    mkdir -p "$out"
    files=()
    while IFS= read -r f; do
      case "$f" in
        *_SHA256SUMS | *_SHA256SUMS.sig) ;;
        *) files+=("$f") ;;
      esac
    done < <(cd "$assets" && find . -maxdepth 1 -type f -printf '%f\n' | LC_ALL=C sort)
    [[ ${#files[@]} -gt 0 ]] || die "no files in $assets"
    (cd "$assets" && sha256sum -- "${files[@]}") > "$manifest"
    openssl pkeyutl -sign -inkey "$work/key.pem" -rawin -in "$manifest" -out "$work/sig"
    openssl base64 -A -in "$work/sig" > "$manifest.sig"
    echo >> "$manifest.sig"
    # Check the result the way the app will: against the trusted keys.
    openssl base64 -d -A -in "$manifest.sig" -out "$work/sig.check"
    openssl pkey -in "$work/key.pem" -pubout -out "$work/pub.pem"
    openssl pkeyutl -verify -pubin -inkey "$work/pub.pem" -rawin \
      -in "$manifest" -sigfile "$work/sig.check" >/dev/null ||
      die "the signature does not verify"
    echo "release-signing: signed ${#files[@]} files in $(basename "$manifest")"
    ;;
  *)
    die "usage: release-signing.sh check | sign <tag> <assets-dir> <out-dir>"
    ;;
esac
