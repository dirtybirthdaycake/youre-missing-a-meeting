package updater

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sigstore/sigstore-go/pkg/bundle"
	"github.com/sigstore/sigstore-go/pkg/root"
	"github.com/sigstore/sigstore-go/pkg/tuf"
	"github.com/sigstore/sigstore-go/pkg/verify"
	"github.com/theupdateframework/go-tuf/v2/metadata/fetcher"
)

// The release workflow publishes, with every release, a manifest of the
// SHA-256 of each of its files ("ymm_<tag>_SHA256SUMS", sha256sum's format)
// and a Sigstore bundle for it ("ymm_<tag>_SHA256SUMS.sigstore.json"), made
// keyless by cosign from the workflow's GitHub OIDC identity. The updater
// only trusts a checksum from a manifest whose bundle proves that this
// repository's release workflow, running on a tag, signed it and that the
// signature was recorded in the Rekor transparency log. There is no key to
// keep or rotate. See docs/releasing.md.

// These identify the only signer the updater accepts. Change them if the
// repository or the release workflow moves.
const (
	release_repository   = "dirtybirthdaycake/youre-missing-a-meeting"
	release_workflow     = ".github/workflows/release.yml"
	release_oidc_issuer  = "https://token.actions.githubusercontent.com"
	bundle_suffix        = ".sigstore.json"
	tuf_cache_dir_name   = "ymm"
	tuf_cache_sub_folder = "sigstore-tuf"
)

// ErrNoSignature means the release has no signed checksum manifest. Releases
// published before signing was added have none; they are refused, not
// installed unverified.
var ErrNoSignature = errors.New("this release is not signed")

// ErrBadSignature means the manifest's Sigstore bundle does not verify: the
// signature, the signer's identity or the transparency log entry is wrong.
var ErrBadSignature = errors.New("the release's signature is not valid")

// ErrNoTrustRoot means the Sigstore trust root could not be loaded, so
// nothing can be verified.
var ErrNoTrustRoot = errors.New("could not load the Sigstore trust root")

// release_identity returns the certificate SAN the release tagged tag must
// have been signed under.
func release_identity(tag string) string {
	return "https://github.com/" + release_repository + "/" + release_workflow + "@refs/tags/" + tag
}

// manifest_name is the signed checksum manifest of the release tagged tag.
func manifest_name(tag string) string {
	return "ymm_" + tag + "_SHA256SUMS"
}

// user_cache_dir is where the TUF cache lives; tests replace it.
var user_cache_dir = os.UserCacheDir

// tuf_fetcher fetches the TUF metadata; nil means sigstore-go's default
// (HTTPS to the public-good repository). Tests replace it.
var tuf_fetcher fetcher.Fetcher

// load_trust_root returns the Sigstore public-good trust root: TUF metadata
// fetched with the root embedded in sigstore-go as the trust anchor, cached
// on disk. The returned func stops its background refresh.
func default_load_trust_root(ctx context.Context) (root.TrustedMaterial, func(), error) {
	cache, err := user_cache_dir()
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	opts := tuf.DefaultOptions().
		WithContext(ctx).
		WithCachePath(filepath.Join(cache, tuf_cache_dir_name, tuf_cache_sub_folder))
	if tuf_fetcher != nil {
		opts = opts.WithFetcher(tuf_fetcher)
	}
	live, err := root.NewLiveTrustedRoot(opts)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	return live, cancel, nil
}

// load_trust_root is default_load_trust_root; tests replace it.
var load_trust_root = default_load_trust_root

// verify_manifest reports whether bundle_json is a valid Sigstore bundle of
// manifest, signed by the release workflow of the release tagged tag and
// logged in the transparency log.
func verify_manifest(manifest, bundle_json []byte, tag string, trust root.TrustedMaterial) error {
	entity, err := parse_bundle(bundle_json)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrBadSignature, err)
	}
	return verify_entity(entity, manifest, tag, trust)
}

// parse_bundle is parse_bundle_json; tests replace it.
var parse_bundle = parse_bundle_json

func parse_bundle_json(data []byte) (verify.SignedEntity, error) {
	var b bundle.Bundle
	if err := b.UnmarshalJSON(data); err != nil {
		return nil, err
	}
	return &b, nil
}

// sct_threshold is how many signed certificate timestamps the certificate
// that signed a release must carry, each from a certificate transparency
// log in the trust root. Cosign requires one by default; without the check
// a certificate that was never logged is accepted (#203). Tests that sign
// with sigstore-go's virtual Sigstore, whose certificates carry none, set
// it to 0.
var sct_threshold = 1

// verify_entity checks entity (a parsed bundle) against the policy: a valid
// signature over manifest, the release workflow's identity and issuer, a
// transparency log entry with a timestamp inside the certificate's
// validity, and a signed certificate timestamp on the signing certificate.
func verify_entity(entity verify.SignedEntity, manifest []byte, tag string, trust root.TrustedMaterial) error {
	options := []verify.VerifierOption{verify.WithTransparencyLog(1), verify.WithObserverTimestamps(1)}
	if sct_threshold > 0 {
		options = append(options, verify.WithSignedCertificateTimestamps(sct_threshold))
	}
	verifier, err := verify.NewVerifier(trust, options...)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNoTrustRoot, err)
	}
	identity, err := verify.NewShortCertificateIdentity(release_oidc_issuer, "", release_identity(tag), "")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrBadSignature, err)
	}
	policy := verify.NewPolicy(verify.WithArtifact(bytes.NewReader(manifest)),
		verify.WithCertificateIdentity(identity))
	if _, err = verifier.Verify(entity, policy); err != nil {
		return fmt.Errorf("%w: %w", ErrBadSignature, err)
	}
	return nil
}

// expected_checksum returns the SHA-256 of asset from the release's signed
// manifest, after verifying the manifest's Sigstore bundle. Unsigned
// checksum files in the release (GoReleaser's "*_checksums.txt",
// "<asset>.sha256") are not used: anyone who can upload assets could replace
// them. If the trust root cannot be loaded or the bundle does not verify,
// the update is refused.
func expected_checksum(ctx context.Context, rel Release, asset Asset) (string, error) {
	name := manifest_name(rel.Tag)
	manifest_asset, ok := rel.asset_named(name)
	if !ok {
		return "", ErrNoSignature
	}
	bundle_asset, ok := rel.asset_named(name + bundle_suffix)
	if !ok {
		return "", ErrNoSignature
	}
	manifest, err := fetch_small(ctx, manifest_asset.URL)
	if err != nil {
		return "", err
	}
	bundle_json, err := fetch_small(ctx, bundle_asset.URL)
	if err != nil {
		return "", err
	}
	trust, stop, err := load_trust_root(ctx)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrNoTrustRoot, err)
	}
	defer stop()
	if err = verify_manifest(manifest, bundle_json, rel.Tag, trust); err != nil {
		return "", err
	}
	if sum, found := find_checksum(manifest, asset.Name); found {
		return sum, nil
	}
	return "", ErrNoChecksum
}
