package updater

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"testing"
)

// test_release_key makes a key pair, makes the updater trust only its public
// half for the rest of the test and returns the private half.
func test_release_key(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	release_keys = []ed25519.PublicKey{pub}
	t.Cleanup(func() { release_keys = parse_release_keys(embedded_release_keys) })
	return priv
}

// sign returns the base64 signature the release workflow would publish.
func sign(key ed25519.PrivateKey, manifest []byte) []byte {
	return []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(key, manifest)) + "\n")
}

// An Ed25519 public key and a signature made by
// `openssl pkeyutl -sign -rawin` with its private half, as release.yml does.
const openssl_pub = `-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEAUe4AwlGlYpyI0IbxSBCjZA1kgRyJbwsnZn3ZiMZ97mk=
-----END PUBLIC KEY-----
`

const openssl_manifest = "abc  ymm_v1.2.3_darwin_arm64.tar.gz\n"

const openssl_sig = "sqb1422XJNI5XF1qnl4GNmsI9FafvUOdPe1Pd2pgoPQdRwbnfzfq4109SKB6laIIFusb/JABbrkElhPaHA89BQ==\n"

func TestVerifyManifest_OpenSSLSignature(t *testing.T) {
	keys := parse_release_keys([]byte(openssl_pub))
	if len(keys) != 1 {
		t.Fatalf("parsed %d keys", len(keys))
	}
	if err := verify_manifest([]byte(openssl_manifest), []byte(openssl_sig), keys); err != nil {
		t.Errorf("openssl signature: %v", err)
	}
	if err := verify_manifest([]byte(openssl_manifest+"x"), []byte(openssl_sig), keys); !errors.Is(err, ErrBadSignature) {
		t.Errorf("changed manifest: err = %v", err)
	}
	if err := verify_manifest([]byte(openssl_manifest), []byte(openssl_sig), nil); !errors.Is(err, ErrNoReleaseKey) {
		t.Errorf("no keys: err = %v", err)
	}
}

func TestParseReleaseKeys(t *testing.T) {
	p256 := `-----BEGIN PUBLIC KEY-----
MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAE4R698Sd+bcZhcU6vYbmg2NUBYu1O
clWvFXvrnv4zxZDitlRUBMve3x+zKPuimtEmpFyl2LQ1Gcbo+2YsgLKvSg==
-----END PUBLIC KEY-----
`
	broken := "-----BEGIN PUBLIC KEY-----\nAAAA\n-----END PUBLIC KEY-----\n"
	other := "-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----\n"
	cases := map[string]struct {
		data string
		want int
	}{
		"empty":                {"", 0},
		"comment only":         {"no key here\n", 0},
		"one key":              {"Current key:\n" + openssl_pub, 1},
		"two keys":             {openssl_pub + openssl_pub, 2},
		"skips other material": {p256 + broken + other + openssl_pub, 1},
	}
	for label, c := range cases {
		if got := parse_release_keys([]byte(c.data)); len(got) != c.want {
			t.Errorf("%s: %d keys, want %d", label, len(got), c.want)
		}
	}
}

// The committed key file must be empty or hold only Ed25519 public keys, so
// a typo in it is caught here rather than by an update that fails to verify.
func TestEmbeddedReleaseKeys(t *testing.T) {
	keys := parse_release_keys(embedded_release_keys)
	blocks := 0
	for block, rest := pem.Decode(embedded_release_keys); block != nil; block, rest = pem.Decode(rest) {
		blocks++
	}
	if len(keys) != blocks {
		t.Errorf("release_signing_key.pem has %d PEM blocks but %d Ed25519 public keys", blocks, len(keys))
	}
}
