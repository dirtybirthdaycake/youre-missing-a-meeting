#!/usr/bin/env bash
# Tests for release-signing.sh. Run: .github/scripts/release-signing_test.sh
set -euo pipefail

script="$(cd "$(dirname "$0")" && pwd)/release-signing.sh"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
failures=0

ok() { echo "ok   $1"; }
fail() {
  echo "FAIL $1"
  failures=$((failures + 1))
}

openssl genpkey -algorithm ed25519 -out "$tmp/key.pem"
openssl genpkey -algorithm ed25519 -out "$tmp/other.pem"
openssl genpkey -algorithm ec -pkeyopt ec_paramgen_curve:P-256 -out "$tmp/p256.pem" 2>/dev/null
{
  echo "Trusted keys:"
  openssl pkey -in "$tmp/other.pem" -pubout
  openssl pkey -in "$tmp/key.pem" -pubout
} > "$tmp/trusted.pem"
openssl pkey -in "$tmp/other.pem" -pubout > "$tmp/only-other.pem"
export RELEASE_PUBLIC_KEYS="$tmp/trusted.pem"
key="$(cat "$tmp/key.pem")"

# check
if RELEASE_SIGNING_KEY="$key" "$script" check >/dev/null; then ok "check: trusted key"; else fail "check: trusted key"; fi
for label in missing untrusted not-pem not-ed25519 no-public-keys; do
  case "$label" in
    missing) env=(RELEASE_SIGNING_KEY=) ;;
    untrusted) env=(RELEASE_SIGNING_KEY="$key" RELEASE_PUBLIC_KEYS="$tmp/only-other.pem") ;;
    not-pem) env=(RELEASE_SIGNING_KEY="junk") ;;
    not-ed25519) env=(RELEASE_SIGNING_KEY="$(cat "$tmp/p256.pem")") ;;
    no-public-keys) env=(RELEASE_SIGNING_KEY="$key" RELEASE_PUBLIC_KEYS="$tmp/nonexistent") ;;
  esac
  if env "${env[@]}" "$script" check >/dev/null 2>&1; then fail "check: $label accepted"; else ok "check: $label rejected"; fi
done

# sign
mkdir -p "$tmp/assets"
printf 'mac' > "$tmp/assets/ymm_v1.2.3_darwin_arm64.tar.gz"
printf 'linux' > "$tmp/assets/ymm_1.2.3_linux_amd64.tar.gz"
printf 'stale' > "$tmp/assets/ymm_v1.2.3_SHA256SUMS"
printf 'stale' > "$tmp/assets/ymm_v1.2.3_SHA256SUMS.sig"
if RELEASE_SIGNING_KEY="$key" "$script" sign v1.2.3 "$tmp/assets" "$tmp/out" >/dev/null; then ok "sign"; else fail "sign"; fi
manifest="$tmp/out/ymm_v1.2.3_SHA256SUMS"
want="$(cd "$tmp/assets" && sha256sum ymm_1.2.3_linux_amd64.tar.gz ymm_v1.2.3_darwin_arm64.tar.gz)"
if [[ "$(cat "$manifest")" == "$want" ]]; then ok "sign: manifest lists the assets, not old manifests"; else
  fail "sign: manifest"
  diff <(echo "$want") "$manifest" || true
fi
openssl base64 -d -A -in "$manifest.sig" -out "$tmp/sig.bin"
openssl pkey -in "$tmp/key.pem" -pubout -out "$tmp/pub.pem"
if openssl pkeyutl -verify -pubin -inkey "$tmp/pub.pem" -rawin -in "$manifest" -sigfile "$tmp/sig.bin" >/dev/null; then
  ok "sign: signature verifies"
else
  fail "sign: signature verifies"
fi
if [[ "$(wc -c < "$tmp/sig.bin")" -eq 64 ]]; then ok "sign: 64-byte Ed25519 signature"; else fail "sign: signature size"; fi
mkdir -p "$tmp/empty"
if RELEASE_SIGNING_KEY="$key" "$script" sign v1.2.3 "$tmp/empty" "$tmp/out2" >/dev/null 2>&1; then fail "sign: empty dir accepted"; else ok "sign: empty dir rejected"; fi
if RELEASE_SIGNING_KEY="$key" RELEASE_PUBLIC_KEYS="$tmp/only-other.pem" "$script" sign v1.2.3 "$tmp/assets" "$tmp/out3" >/dev/null 2>&1; then
  fail "sign: untrusted key accepted"
else
  ok "sign: untrusted key rejected"
fi

if [[ $failures -gt 0 ]]; then
  echo "$failures failure(s)"
  exit 1
fi
echo "all passed"
