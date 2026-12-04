package updater

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ErrNoAsset means the release has no download for this platform.
var ErrNoAsset = errors.New("this release has no download for your system")

// ErrNoChecksum means the release's signed manifest lists no checksum for
// the asset, so it cannot be verified and is not installed.
var ErrNoChecksum = errors.New("this release has no checksum for its download")

// ErrChecksumMismatch means the downloaded file is not the one published.
var ErrChecksumMismatch = errors.New("the download did not match its checksum")

// max_download_bytes caps a download. Releases are a few tens of MB.
const max_download_bytes = 300 << 20

// asset_names lists the file names a platform's download can have, most
// preferred first. GoReleaser names files after the version without its
// "v"; the macOS and installer jobs use the tag as-is.
func asset_names(tag, goos, goarch string) []string {
	ver := strings.TrimPrefix(tag, "v")
	switch goos {
	case "windows":
		return []string{
			"ymm_" + tag + "_windows_" + goarch + "_installer.exe",
			"ymm_" + ver + "_windows_" + goarch + "_installer.exe",
		}
	case "darwin":
		return []string{
			"ymm_" + tag + "_darwin_" + goarch + ".tar.gz",
			"ymm_" + ver + "_darwin_" + goarch + ".tar.gz",
		}
	case "linux":
		return []string{
			"ymm_" + ver + "_linux_" + goarch + ".tar.gz",
			"ymm_" + tag + "_linux_" + goarch + ".tar.gz",
		}
	}
	return nil
}

// PickAsset returns the release asset to install on goos/goarch.
func PickAsset(rel Release, goos, goarch string) (Asset, bool) {
	for _, name := range asset_names(rel.Tag, goos, goarch) {
		if a, ok := rel.asset_named(name); ok {
			return a, true
		}
	}
	return Asset{}, false
}

// find_checksum reads "<sha256>  <name>" lines (sha256sum's format).
func find_checksum(body []byte, name string) (string, bool) {
	scanner := bufio.NewScanner(bytes.NewReader(body))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 2 {
			continue
		}
		if strings.TrimPrefix(fields[1], "*") == name && is_sha256(fields[0]) {
			return strings.ToLower(fields[0]), true
		}
	}
	return "", false
}

func is_sha256(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

// fetch_small GETs a checksum manifest or signature (at most 1 MB).
func fetch_small(ctx context.Context, url string) ([]byte, error) {
	resp, err := get(ctx, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

func get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ymm-updater")
	resp, err := http_client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("download: HTTP %d", resp.StatusCode)
	}
	return resp, nil
}

// ProgressFunc reports bytes written so far and the expected total (0 when
// unknown).
type ProgressFunc func(done, total int64)

// Download fetches asset into dir, verifies it against the SHA-256 in the
// release's signed manifest (see signature.go) and returns the file's path. dir is emptied first, so
// it only ever holds one download.
func Download(ctx context.Context, rel Release, asset Asset, dir string, progress ProgressFunc) (string, error) {
	want, err := expected_checksum(ctx, rel, asset)
	if err != nil {
		return "", err
	}
	if err = os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	name := filepath.Base(asset.Name)
	if name == "." || name == string(filepath.Separator) || name == ".." {
		return "", fmt.Errorf("bad asset name %q", asset.Name)
	}
	final := filepath.Join(dir, name)
	part := final + ".part"

	resp, err := get(ctx, asset.URL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	total := resp.ContentLength
	if total <= 0 {
		total = asset.Size
	}
	if total > max_download_bytes {
		return "", fmt.Errorf("download is too large (%d bytes)", total)
	}

	f, err := os.OpenFile(part, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	counter := &progress_writer{total: total, report: progress}
	_, copy_err := io.Copy(io.MultiWriter(f, hash, counter), io.LimitReader(resp.Body, max_download_bytes+1))
	close_err := f.Close()
	if copy_err == nil {
		copy_err = close_err
	}
	if copy_err == nil && counter.done > max_download_bytes {
		copy_err = errors.New("download is too large")
	}
	if copy_err != nil {
		os.Remove(part)
		return "", copy_err
	}
	if hex.EncodeToString(hash.Sum(nil)) != want {
		os.Remove(part)
		return "", ErrChecksumMismatch
	}
	if err = os.Rename(part, final); err != nil {
		os.Remove(part)
		return "", err
	}
	return final, nil
}

type progress_writer struct {
	done, total int64
	report      ProgressFunc
}

func (p *progress_writer) Write(b []byte) (int, error) {
	p.done += int64(len(b))
	if p.report != nil {
		p.report(p.done, p.total)
	}
	return len(b), nil
}
