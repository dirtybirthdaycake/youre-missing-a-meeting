package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A release that says its download is larger than the cap is refused
// before anything is written.
func TestDownload_RefusesOversizedAsset(t *testing.T) {
	payload := []byte("small")
	name := "ymm_1.2.3_linux_amd64.tar.gz"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".sha256") {
			_, _ = w.Write([]byte(sha(payload)))
			return
		}
		// Flushing first makes the response chunked, with no Content-Length,
		// so the asset's advertised size is what counts.
		w.(http.Flusher).Flush()
		_, _ = w.Write(payload)
	}))
	defer srv.Close()
	asset := Asset{Name: name, URL: srv.URL + "/" + name, Size: max_download_bytes + 1}
	rel := Release{Tag: "v1.2.3", Assets: []Asset{asset, {Name: name + ".sha256", URL: srv.URL + "/" + name + ".sha256"}}}
	_, err := Download(context.Background(), rel, asset, t.TempDir(), nil)
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("err = %v, want a size error", err)
	}
}

func TestFindChecksum_SkipsMalformedLines(t *testing.T) {
	sum := sha([]byte("x"))
	body := []byte("garbage line with many fields\n" + sum + "  *ymm.tar.gz\n")
	got, ok := find_checksum(body, "ymm.tar.gz")
	if !ok || got != sum {
		t.Fatalf("got %q, %v", got, ok)
	}
}

func TestReplaceBinary_BadArchives(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "ymm")
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	junk := filepath.Join(t.TempDir(), "junk.tar.gz")
	_ = os.WriteFile(junk, []byte("not an archive"), 0o600)
	if err := replace_binary(junk, exe); err == nil {
		t.Error("a corrupt archive should fail")
	}
	if err := replace_binary(tar_gz(t, map[string]string{"README": "x"}), exe); err == nil {
		t.Error("an archive without ymm should fail")
	}
	if err := replace_binary(tar_gz(t, map[string]string{"ymm/": ""}), exe); err == nil {
		t.Error("a directory named ymm is not a binary")
	}
	if got, _ := os.ReadFile(exe); string(got) != "old" {
		t.Errorf("a failed update changed the binary: %q", got)
	}
}

func TestReplaceBundle_CorruptArchive(t *testing.T) {
	dir := t.TempDir()
	bundle := filepath.Join(dir, "Ymm.app")
	_ = os.MkdirAll(bundle, 0o755)
	junk := filepath.Join(t.TempDir(), "junk.tar.gz")
	_ = os.WriteFile(junk, []byte("not an archive"), 0o600)
	if err := replace_bundle(junk, bundle); err == nil {
		t.Error("a corrupt archive should fail")
	}
	if _, err := os.Stat(bundle); err != nil {
		t.Errorf("a failed update removed the app: %v", err)
	}
}

// A regular file inside the stage, where a later entry expects a
// directory, stops extraction instead of being overwritten.
func TestExtract_FileWhereDirectoryExpected(t *testing.T) {
	archive := tar_gz_ordered(t, [][2]string{{"a", "file"}, {"a/b", "x"}})
	if err := extract_tar_gz(archive, t.TempDir()); err == nil {
		t.Fatal("want an error when a file blocks a directory")
	}
}
