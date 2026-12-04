package updater

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"strings"
)

// The release workflow publishes, with every release, a manifest of the
// SHA-256 of each of its files ("ymm_<tag>_SHA256SUMS", sha256sum's format)
// and an Ed25519 signature of that manifest ("ymm_<tag>_SHA256SUMS.sig",
// base64). The updater only trusts a checksum from a manifest whose
// signature verifies against a public key built into the app, so someone who
// can upload release assets but does not hold the signing key cannot make
// the app install a file of their choosing. See docs/releasing.md.

// ErrNoSignature means the release has no signed checksum manifest. Releases
// published before signing was added have none; they are refused, not
// installed unverified.
var ErrNoSignature = errors.New("this release is not signed")

// ErrBadSignature means the manifest's signature does not verify against the
// release key built into the app.
var ErrBadSignature = errors.New("the release's signature is not valid")

// ErrNoReleaseKey means this build has no release key to verify against.
var ErrNoReleaseKey = errors.New("this build has no key to verify updates with")

// release_signing_key.pem holds the PEM "PUBLIC KEY" blocks (Ed25519) whose
// signatures the updater accepts. More than one block lets a new key be
// shipped before the release workflow switches to it.
//
//go:embed release_signing_key.pem
var embedded_release_keys []byte

// release_keys are the keys a manifest may be signed with. Tests replace it.
var release_keys = parse_release_keys(embedded_release_keys)

// parse_release_keys returns the Ed25519 public keys in data's PEM blocks,
// skipping anything else.
func parse_release_keys(data []byte) []ed25519.PublicKey {
	var keys []ed25519.PublicKey
	for {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			return keys
		}
		if block.Type != "PUBLIC KEY" {
			continue
		}
		pub, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			continue
		}
		if key, ok := pub.(ed25519.PublicKey); ok {
			keys = append(keys, key)
		}
	}
}

// manifest_name is the signed checksum manifest of the release tagged tag.
func manifest_name(tag string) string {
	return "ymm_" + tag + "_SHA256SUMS"
}

// verify_manifest reports whether sig (base64) is a signature of manifest by
// one of keys.
func verify_manifest(manifest, sig []byte, keys []ed25519.PublicKey) error {
	if len(keys) == 0 {
		return ErrNoReleaseKey
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil || len(raw) != ed25519.SignatureSize {
		return ErrBadSignature
	}
	for _, key := range keys {
		if ed25519.Verify(key, manifest, raw) {
			return nil
		}
	}
	return ErrBadSignature
}

// expected_checksum returns the SHA-256 of asset from the release's signed
// manifest, after checking the manifest's signature. Unsigned checksum files
// in the release (GoReleaser's "*_checksums.txt", "<asset>.sha256") are not
// used: anyone who can upload assets could replace them.
func expected_checksum(ctx context.Context, rel Release, asset Asset) (string, error) {
	if len(release_keys) == 0 {
		return "", ErrNoReleaseKey
	}
	name := manifest_name(rel.Tag)
	manifest_asset, ok := rel.asset_named(name)
	if !ok {
		return "", ErrNoSignature
	}
	sig_asset, ok := rel.asset_named(name + ".sig")
	if !ok {
		return "", ErrNoSignature
	}
	manifest, err := fetch_small(ctx, manifest_asset.URL)
	if err != nil {
		return "", err
	}
	sig, err := fetch_small(ctx, sig_asset.URL)
	if err != nil {
		return "", err
	}
	if err = verify_manifest(manifest, sig, release_keys); err != nil {
		return "", err
	}
	if sum, found := find_checksum(manifest, asset.Name); found {
		return sum, nil
	}
	return "", ErrNoChecksum
}
