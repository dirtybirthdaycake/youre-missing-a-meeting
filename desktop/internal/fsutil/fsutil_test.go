package fsutil

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWritePrivateFile_CreatesAndReplaces(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := WritePrivateFile(path, []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := WritePrivateFile(path, []byte("two")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "two" {
		t.Fatalf("got %q, %v", got, err)
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(path)
		if info.Mode().Perm() != 0o600 {
			t.Errorf("mode = %v, want 0600", info.Mode().Perm())
		}
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("temporary files left behind: %v", entries)
	}
}

func TestWritePrivateFile_MissingDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "state.json")
	if err := WritePrivateFile(path, []byte("x")); err == nil {
		t.Fatal("want an error for a missing directory")
	}
}

// A directory in the way makes the final rename fail; the temporary file
// must not be left behind.
func TestWritePrivateFile_RenameFails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "keep"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WritePrivateFile(path, []byte("x")); err == nil {
		t.Fatal("want an error when a non-empty directory is in the way")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("temporary files left behind: %v", entries)
	}
}
