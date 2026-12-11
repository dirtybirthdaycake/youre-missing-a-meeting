package updater

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The fuzz targets in this file use nothing from the package's other test
// files: ClusterFuzzLite builds each one with the package's own code alone.

// fuzz_archive is a .tar.gz holding entries, each a name and a type flag
// with "content" as the body of a regular file.
func fuzz_archive(entries ...tar.Header) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, hdr := range entries {
		body := []byte("content")
		if hdr.Typeflag != tar.TypeReg {
			body = nil
		}
		hdr.Size = int64(len(body))
		hdr.Mode = 0o644
		if err := tw.WriteHeader(&hdr); err != nil {
			panic(err)
		}
		if _, err := tw.Write(body); err != nil {
			panic(err)
		}
	}
	if err := tw.Close(); err != nil {
		panic(err)
	}
	if err := gz.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// An update archive, whatever it holds, writes nothing outside the folder
// it is unpacked into. The archive is checked against a signed checksum
// first, so this is the line of defence behind the signature.
func FuzzExtractTarGz(f *testing.F) {
	f.Add(fuzz_archive(tar.Header{Name: "ymm", Typeflag: tar.TypeReg}, tar.Header{Name: "dir/", Typeflag: tar.TypeDir}))
	f.Add(fuzz_archive(tar.Header{Name: "../escape", Typeflag: tar.TypeReg}))
	f.Add(fuzz_archive(tar.Header{Name: "/abs/escape", Typeflag: tar.TypeReg}))
	f.Add(fuzz_archive(tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "../../outside"}, tar.Header{Name: "link/x", Typeflag: tar.TypeReg}))
	f.Add(fuzz_archive(tar.Header{Name: "hard", Typeflag: tar.TypeLink, Linkname: "/etc/passwd"}))
	f.Add([]byte("not gzip"))
	f.Fuzz(func(t *testing.T, data []byte) {
		base, err := os.MkdirTemp("", "fuzz-extract-")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(base)
		archive := filepath.Join(base, "update.tar.gz")
		if err = os.WriteFile(archive, data, 0o600); err != nil {
			t.Fatal(err)
		}
		dest := filepath.Join(base, "dest")
		if err = os.Mkdir(dest, 0o700); err != nil {
			t.Fatal(err)
		}
		_ = extract_tar_gz(archive, dest)
		entries, err := os.ReadDir(base)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Name() != "update.tar.gz" && e.Name() != "dest" {
				t.Fatalf("the archive wrote %q outside the folder it was unpacked into", e.Name())
			}
		}
		err = filepath.WalkDir(dest, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.Type()&os.ModeSymlink != 0 || (!d.Type().IsRegular() && !d.IsDir()) {
				t.Fatalf("the archive made %q, which is neither a file nor a folder", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}

// inside never returns a path outside root, whatever the entry's name.
func FuzzInside(f *testing.F) {
	for _, seed := range []string{"ymm", "a/b", "../x", "a/../../x", "/etc/passwd", "", ".", "a/./b/", "..", "\x00"} {
		f.Add(seed)
	}
	root := filepath.Join(os.TempDir(), "fuzz-root")
	f.Fuzz(func(t *testing.T, name string) {
		target, err := inside(root, name)
		if err != nil {
			return
		}
		if target != root && !strings.HasPrefix(target, root+string(filepath.Separator)) {
			t.Fatalf("%q resolves to %q, outside %q", name, target, root)
		}
	})
}

// A checksum is taken from a manifest only for the asset named, and only
// as 64 hex digits.
func FuzzFindChecksum(f *testing.F) {
	sum := strings.Repeat("ab", 32)
	f.Add([]byte(sum+"  ymm_1.0.0_linux_amd64.tar.gz\n"), "ymm_1.0.0_linux_amd64.tar.gz")
	f.Add([]byte(sum+" *ymm.exe\r\n"+strings.Repeat("0", 64)+"  other\n"), "ymm.exe")
	f.Add([]byte("zz  ymm\n"+sum+"  ymm extra\n"), "ymm")
	f.Fuzz(func(t *testing.T, body []byte, name string) {
		got, ok := find_checksum(body, name)
		if !ok {
			return
		}
		if len(got) != 64 || strings.Trim(got, "0123456789abcdef") != "" {
			t.Fatalf("checksum %q", got)
		}
		found := false
		for _, line := range strings.Split(string(body), "\n") {
			fields := strings.Fields(line)
			if len(fields) == 2 && strings.EqualFold(fields[0], got) && strings.TrimPrefix(fields[1], "*") == name {
				found = true
			}
		}
		if !found {
			t.Fatalf("checksum %q is not listed for %q", got, name)
		}
	})
}
