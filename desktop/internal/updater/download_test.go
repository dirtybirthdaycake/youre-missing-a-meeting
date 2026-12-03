package updater

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

func sha(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// release_server serves files by name and returns a release listing them.
func release_server(t *testing.T, tag string, files map[string][]byte) Release {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	rel := Release{Tag: tag, URL: srv.URL + "/release"}
	for name, body := range files {
		rel.Assets = append(rel.Assets, Asset{Name: name, URL: srv.URL + "/" + name, Size: int64(len(body))})
	}
	return rel
}

func TestPickAsset(t *testing.T) {
	rel := Release{Tag: "v1.2.3", Assets: []Asset{
		{Name: "ymm_1.2.3_linux_amd64.tar.gz"},
		{Name: "ymm_1.2.3_windows_amd64.zip"},
		{Name: "ymm_v1.2.3_windows_amd64_installer.exe"},
		{Name: "ymm_v1.2.3_darwin_arm64.tar.gz"},
		{Name: "ymm_1.2.3_checksums.txt"},
	}}
	cases := []struct{ goos, goarch, want string }{
		{"linux", "amd64", "ymm_1.2.3_linux_amd64.tar.gz"},
		{"windows", "amd64", "ymm_v1.2.3_windows_amd64_installer.exe"},
		{"darwin", "arm64", "ymm_v1.2.3_darwin_arm64.tar.gz"},
		{"darwin", "amd64", ""},
		{"freebsd", "amd64", ""},
	}
	for _, c := range cases {
		a, ok := PickAsset(rel, c.goos, c.goarch)
		if ok != (c.want != "") || a.Name != c.want {
			t.Errorf("PickAsset(%s/%s) = %q, %v; want %q", c.goos, c.goarch, a.Name, ok, c.want)
		}
	}
}

func TestDownload_VerifiesAgainstChecksumsFile(t *testing.T) {
	payload := []byte("new ymm")
	rel := release_server(t, "v1.2.3", map[string][]byte{
		"ymm_1.2.3_linux_amd64.tar.gz": payload,
		"ymm_1.2.3_checksums.txt": []byte(sha([]byte("other")) + "  ymm_1.2.3_windows_amd64.zip\n" +
			"junk line\n" + sha(payload) + "  ymm_1.2.3_linux_amd64.tar.gz\n"),
	})
	asset, _ := PickAsset(rel, "linux", "amd64")
	dir := filepath.Join(t.TempDir(), "updates")
	var last int64
	path, err := Download(context.Background(), rel, asset, dir, func(done, total int64) { last = done })
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, payload) || last != int64(len(payload)) {
		t.Errorf("downloaded %q, progress %d", got, last)
	}
	if filepath.Dir(path) != dir {
		t.Errorf("saved to %s", path)
	}
}

func TestDownload_VerifiesAgainstSidecar(t *testing.T) {
	payload := []byte("installer")
	name := "ymm_v1.2.3_windows_amd64_installer.exe"
	rel := release_server(t, "v1.2.3", map[string][]byte{
		name:             payload,
		name + ".sha256": []byte(strings.ToUpper(sha(payload)) + "  " + name + "\n"),
	})
	asset, _ := PickAsset(rel, "windows", "amd64")
	if _, err := Download(context.Background(), rel, asset, t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}
}

func TestDownload_Rejects(t *testing.T) {
	payload := []byte("tampered")
	name := "ymm_1.2.3_linux_amd64.tar.gz"
	cases := map[string]struct {
		files map[string][]byte
		want  error
	}{
		"mismatch": {map[string][]byte{name: payload, name + ".sha256": []byte(sha([]byte("original")))}, ErrChecksumMismatch},
		"none":     {map[string][]byte{name: payload}, ErrNoChecksum},
		"not in list": {map[string][]byte{name: payload,
			"ymm_1.2.3_checksums.txt": []byte(sha(payload) + "  something_else\n")}, ErrNoChecksum},
	}
	for label, c := range cases {
		rel := release_server(t, "v1.2.3", c.files)
		asset, _ := PickAsset(rel, "linux", "amd64")
		dir := t.TempDir()
		_, err := Download(context.Background(), rel, asset, dir, nil)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", label, err, c.want)
		}
		entries, _ := os.ReadDir(dir)
		if label == "mismatch" && len(entries) != 0 {
			t.Errorf("%s: a rejected download must not be kept", label)
		}
	}

	// A bad sidecar, a missing asset and a missing checksum file all fail.
	rel := release_server(t, "v1.2.3", map[string][]byte{name: payload, name + ".sha256": []byte("nonsense")})
	if _, err := Download(context.Background(), rel, rel.Assets[0], t.TempDir(), nil); err == nil {
		t.Error("bad sidecar should fail")
	}
	rel = release_server(t, "v1.2.3", map[string][]byte{name + ".sha256": []byte(sha(payload))})
	if _, err := Download(context.Background(), rel, Asset{Name: name, URL: rel.URL + "/missing"}, t.TempDir(), nil); err == nil {
		t.Error("missing download should fail")
	}
	rel = release_server(t, "v1.2.3", map[string][]byte{name: payload})
	rel.Assets = append(rel.Assets, Asset{Name: "ymm_1.2.3_checksums.txt", URL: rel.URL + "/gone"})
	if _, err := Download(context.Background(), rel, Asset{Name: name, URL: rel.URL + "/" + name}, t.TempDir(), nil); err == nil {
		t.Error("unreachable checksums file should fail")
	}
	rel = release_server(t, "v1.2.3", map[string][]byte{"..": payload, "..sha256": []byte(sha(payload))})
	bad := Asset{Name: "..", URL: rel.URL + "/.."}
	rel.Assets = append(rel.Assets, Asset{Name: "...sha256", URL: rel.URL + "/..sha256"})
	if _, err := Download(context.Background(), rel, bad, t.TempDir(), nil); err == nil {
		t.Error("asset name .. must be refused")
	}
}

// tar_gz builds an archive from entries; a value starting with "->" is a
// symlink to the rest of it.
func tar_gz(t *testing.T, entries map[string]string) string {
	t.Helper()
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names)
	pairs := make([][2]string, len(names))
	for i, name := range names {
		pairs[i] = [2]string{name, entries[name]}
	}
	return tar_gz_ordered(t, pairs)
}

// tar_gz_ordered is tar_gz with the entries written in the order given.
func tar_gz_ordered(t *testing.T, entries [][2]string) string {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, entry := range entries {
		name, body := entry[0], entry[1]
		switch {
		case strings.HasSuffix(name, "/"):
			_ = tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeDir, Mode: 0o755})
		case strings.HasPrefix(body, "->"):
			_ = tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeSymlink, Linkname: body[2:]})
		default:
			_ = tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(body))})
			_, _ = tw.Write([]byte(body))
		}
	}
	_ = tw.Close()
	_ = gz.Close()
	path := filepath.Join(t.TempDir(), "a.tar.gz")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExtract_RefusesEscapes(t *testing.T) {
	for _, entries := range []map[string]string{
		{"../evil": "x"},
		{"link": "->/etc/passwd"},
		{"link": `->\Windows\System32`},
		{"link": "->../../outside"},
	} {
		if err := extract_tar_gz(tar_gz(t, entries), t.TempDir()); err == nil {
			t.Errorf("%v should be refused", entries)
		}
	}
	if err := extract_tar_gz(tar_gz(t, map[string]string{"a/": "", "a/b": "x", "a/l": "->b"}), t.TempDir()); err != nil {
		t.Errorf("safe archive: %v", err)
	}
	junk := filepath.Join(t.TempDir(), "junk")
	_ = os.WriteFile(junk, []byte("not gzip"), 0o600)
	if err := extract_tar_gz(junk, t.TempDir()); err == nil {
		t.Error("non-gzip should fail")
	}
	if err := extract_tar_gz(filepath.Join(t.TempDir(), "missing"), t.TempDir()); err == nil {
		t.Error("missing archive should fail")
	}
}

func TestReplaceBinary(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "ymm")
	_ = os.WriteFile(exe, []byte("old"), 0o755)
	if err := replace_binary(tar_gz(t, map[string]string{"ymm": "new"}), exe); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(exe)
	info, _ := os.Stat(exe)
	// Windows has no execute bit to check.
	if string(got) != "new" || (runtime.GOOS != "windows" && info.Mode().Perm()&0o100 == 0) {
		t.Errorf("binary = %q mode %v", got, info.Mode())
	}
	leftovers, _ := filepath.Glob(filepath.Join(dir, ".ymm-update-*"))
	if len(leftovers) != 0 {
		t.Errorf("staging left behind: %v", leftovers)
	}
	if err := replace_binary(tar_gz(t, map[string]string{"README": "x"}), exe); err == nil {
		t.Error("archive without ymm should fail")
	}
	if err := replace_binary(tar_gz(t, map[string]string{"ymm": "x"}), filepath.Join(dir, "missing-dir", "ymm")); err == nil {
		t.Error("missing directory should fail")
	}
}

func TestReplaceBinary_NotWritable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not enforced on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root can write anywhere")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "ymm")
	_ = os.WriteFile(exe, []byte("old"), 0o755)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if err := replace_binary(tar_gz(t, map[string]string{"ymm": "new"}), exe); !errors.Is(err, ErrNotWritable) {
		t.Errorf("err = %v", err)
	}
}

func TestBundleOf(t *testing.T) {
	exe := filepath.FromSlash("/Applications/Ymm.app/Contents/MacOS/ymm")
	if got := bundle_of(exe); got != filepath.FromSlash("/Applications/Ymm.app") {
		t.Errorf("bundle_of = %q", got)
	}
	if got := bundle_of(filepath.FromSlash("/usr/local/bin/ymm")); got != "" {
		t.Errorf("bundle_of = %q", got)
	}
}

func TestReplaceBundle(t *testing.T) {
	dir := t.TempDir()
	bundle := filepath.Join(dir, "Ymm.app")
	_ = os.MkdirAll(filepath.Join(bundle, "Contents", "MacOS"), 0o755)
	_ = os.WriteFile(filepath.Join(bundle, "Contents", "MacOS", "ymm"), []byte("old"), 0o755)

	archive := tar_gz(t, map[string]string{
		"New.app/":                    "",
		"New.app/Contents/MacOS/ymm":  "new",
		"New.app/Contents/Info.plist": "plist",
	})
	if err := replace_bundle(archive, bundle); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(bundle, "Contents", "MacOS", "ymm"))
	if string(got) != "new" {
		t.Errorf("bundle binary = %q", got)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("leftovers next to the bundle: %v", entries)
	}

	if err := replace_bundle(tar_gz(t, map[string]string{"ymm": "x"}), bundle); err == nil {
		t.Error("archive without a bundle should fail")
	}
	if err := replace_bundle(archive, filepath.Join(dir, "Missing.app")); err == nil {
		t.Error("missing bundle should fail")
	}
	if err := replace_bundle(archive, filepath.Join(dir, "nowhere", "X.app")); err == nil {
		t.Error("missing parent should fail")
	}
}

// Each link stays inside the archive on paper, but a/b points at the root,
// so a/b/c points above it and a file under a/b/c would land outside.
func TestExtract_RefusesWritesThroughLinkChain(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks needs privileges on Windows")
	}
	parent := t.TempDir()
	dest := filepath.Join(parent, "stage")
	archive := tar_gz_ordered(t, [][2]string{
		{"a/", ""},
		{"a/b", "->.."},
		{"a/b/c", "->.."},
		{"a/b/c/escaped", "pwned"},
	})
	if err := extract_tar_gz(archive, dest); err == nil {
		t.Fatal("a write through a symlink chain should be refused")
	}
	if _, err := os.Stat(filepath.Join(parent, "escaped")); err == nil {
		t.Fatal("file escaped the staging directory")
	}
}
