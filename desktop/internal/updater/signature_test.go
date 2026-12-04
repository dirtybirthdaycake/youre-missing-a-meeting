package updater

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/sigstore/sigstore-go/pkg/root"
	"github.com/sigstore/sigstore-go/pkg/testing/ca"
	"github.com/sigstore/sigstore-go/pkg/tlog"
	"github.com/sigstore/sigstore-go/pkg/verify"
)

// test_sigstore makes a virtual Sigstore (Fulcio, Rekor, CT log and
// timestamp authority) and makes the updater trust only it for the rest of
// the test.
func test_sigstore(t *testing.T) *ca.VirtualSigstore {
	t.Helper()
	vs, err := ca.NewVirtualSigstore()
	if err != nil {
		t.Fatal(err)
	}
	load_trust_root = func(context.Context) (root.TrustedMaterial, func(), error) {
		return vs, func() {}, nil
	}
	parse_bundle = parse_test_bundle
	t.Cleanup(func() {
		load_trust_root = default_load_trust_root
		parse_bundle = parse_bundle_json
	})
	return vs
}

// sign_manifest returns the bundle the release workflow would publish for
// manifest, signed as identity by issuer. sigstore-go's virtual Sigstore
// does not expose everything a serialized bundle needs (the Rekor signed
// entry timestamp), so the "bundle" is an opaque token that the test
// parser, installed by test_sigstore, maps back to the signed entity.
func sign_manifest(t *testing.T, vs *ca.VirtualSigstore, identity, issuer string, manifest []byte) []byte {
	t.Helper()
	entity, err := vs.Sign(identity, issuer, manifest)
	if err != nil {
		t.Fatal(err)
	}
	token := []byte(fmt.Sprintf("test-bundle-%d", len(test_entities)))
	test_entities[string(token)] = entity
	return token
}

// test_entities are the entities sign_manifest made, by token.
var test_entities = map[string]verify.SignedEntity{}

func parse_test_bundle(data []byte) (verify.SignedEntity, error) {
	if entity, ok := test_entities[string(data)]; ok {
		return entity, nil
	}
	return parse_bundle_json(data)
}

func TestReleaseIdentity(t *testing.T) {
	want := "https://github.com/dirtybirthdaycake/youre-missing-a-meeting/.github/workflows/release.yml@refs/tags/v1.2.3"
	if got := release_identity("v1.2.3"); got != want {
		t.Errorf("release_identity = %q, want %q", got, want)
	}
	if release_oidc_issuer != "https://token.actions.githubusercontent.com" {
		t.Errorf("issuer = %q", release_oidc_issuer)
	}
}

func TestVerifyManifest(t *testing.T) {
	vs := test_sigstore(t)
	manifest := []byte("abc  ymm_v1.2.3_darwin_arm64.tar.gz\n")
	good_identity := release_identity("v1.2.3")
	good := sign_manifest(t, vs, good_identity, release_oidc_issuer, manifest)
	trust, stop, err := load_trust_root(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()

	if err = verify_manifest(manifest, good, "v1.2.3", trust); err != nil {
		t.Fatalf("valid bundle: %v", err)
	}

	cases := map[string]struct {
		manifest []byte
		bundle   []byte
		tag      string
	}{
		"tampered manifest": {append([]byte("x"), manifest...), good, "v1.2.3"},
		"different tag":     {manifest, good, "v1.2.4"},
		"wrong workflow": {manifest, sign_manifest(t, vs,
			"https://github.com/dirtybirthdaycake/youre-missing-a-meeting/.github/workflows/ci.yml@refs/tags/v1.2.3",
			release_oidc_issuer, manifest), "v1.2.3"},
		"wrong repository": {manifest, sign_manifest(t, vs,
			"https://github.com/someone-else/youre-missing-a-meeting/.github/workflows/release.yml@refs/tags/v1.2.3",
			release_oidc_issuer, manifest), "v1.2.3"},
		"branch ref": {manifest, sign_manifest(t, vs,
			"https://github.com/dirtybirthdaycake/youre-missing-a-meeting/.github/workflows/release.yml@refs/heads/main",
			release_oidc_issuer, manifest), "v1.2.3"},
		"wrong issuer": {manifest, sign_manifest(t, vs, good_identity, "https://accounts.example.com", manifest), "v1.2.3"},
		"not a bundle": {manifest, []byte("not json"), "v1.2.3"},
		"empty bundle": {manifest, []byte("{}"), "v1.2.3"},
	}
	for label, c := range cases {
		if err := verify_manifest(c.manifest, c.bundle, c.tag, trust); !errors.Is(err, ErrBadSignature) {
			t.Errorf("%s: err = %v, want ErrBadSignature", label, err)
		}
	}

	// Signed by a different Sigstore than the one trusted.
	other := test_sigstore(t)
	if err = verify_manifest(manifest, sign_manifest(t, other, good_identity, release_oidc_issuer, manifest), "v1.2.3", trust); !errors.Is(err, ErrBadSignature) {
		t.Errorf("untrusted Sigstore: err = %v", err)
	}
}

func TestDefaultLoadTrustRoot_Fails(t *testing.T) {
	// No cache directory.
	user_cache_dir = func() (string, error) { return "", errors.New("no cache dir") }
	t.Cleanup(func() { user_cache_dir = os.UserCacheDir })
	if _, _, err := default_load_trust_root(context.Background()); err == nil {
		t.Error("expected an error without a cache dir")
	}

	// TUF repository unreachable.
	dir := t.TempDir()
	user_cache_dir = func() (string, error) { return dir, nil }
	tuf_fetcher = failing_fetcher{}
	t.Cleanup(func() { tuf_fetcher = nil })
	if _, _, err := default_load_trust_root(context.Background()); err == nil {
		t.Error("expected an error with an unreachable TUF repository")
	}
}

type failing_fetcher struct{}

func (failing_fetcher) DownloadFile(string, int64, time.Duration) ([]byte, error) {
	return nil, errors.New("offline")
}

// without_log is an entity with its transparency log entries removed.
type without_log struct{ *ca.TestEntity }

func (without_log) TlogEntries() ([]*tlog.Entry, error) { return nil, nil }

func (without_log) HasInclusionPromise() bool { return false }

func TestVerifyManifest_NeedsTransparencyLog(t *testing.T) {
	vs := test_sigstore(t)
	manifest := []byte("abc  file\n")
	entity, err := vs.Sign(release_identity("v1.2.3"), release_oidc_issuer, manifest)
	if err != nil {
		t.Fatal(err)
	}
	test_entities["no-log"] = without_log{entity}
	trust, stop, _ := load_trust_root(context.Background())
	defer stop()
	if err = verify_manifest(manifest, []byte("no-log"), "v1.2.3", trust); !errors.Is(err, ErrBadSignature) {
		t.Errorf("entity without a log entry: err = %v", err)
	}
}
