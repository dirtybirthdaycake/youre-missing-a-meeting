package logfile

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func open(t *testing.T, path string, max int64) *Writer {
	t.Helper()
	w, err := Open(path, max)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = w.Close() })
	return w
}

func write(t *testing.T, w *Writer, s string) {
	t.Helper()
	n, err := w.Write([]byte(s))
	if err != nil || n != len(s) {
		t.Fatalf("Write(%q) = %d, %v", s, n, err)
	}
}

func TestWriter_AppendsUnderLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ymm.log")
	if err := os.WriteFile(path, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	w := open(t, path, 100)
	write(t, w, "one\n")
	write(t, w, "two\n")
	if got := read(t, path); got != "old\none\ntwo\n" {
		t.Errorf("log = %q", got)
	}
	if _, err := os.Stat(path + ".old"); !os.IsNotExist(err) {
		t.Errorf(".old should not exist, stat err = %v", err)
	}
}

func TestWriter_RotatesDuringRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ymm.log")
	w := open(t, path, 10)
	write(t, w, "aaaaaa\n") // 7 bytes
	write(t, w, "bbbbbb\n") // would make 14: rotate first
	if got := read(t, path+".old"); got != "aaaaaa\n" {
		t.Errorf(".old = %q", got)
	}
	if got := read(t, path); got != "bbbbbb\n" {
		t.Errorf("log = %q", got)
	}

	write(t, w, "cccccc\n") // rotate again, replacing the previous .old
	if got := read(t, path+".old"); got != "bbbbbb\n" {
		t.Errorf(".old after second rotation = %q", got)
	}
	if got := read(t, path); got != "cccccc\n" {
		t.Errorf("log after second rotation = %q", got)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Errorf("want only ymm.log and ymm.log.old, got %d entries", len(entries))
	}
}

func TestWriter_RotatesOversizedFileFromEarlierRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ymm.log")
	big := bytes.Repeat([]byte("x"), 50)
	if err := os.WriteFile(path, big, 0o600); err != nil {
		t.Fatal(err)
	}
	w := open(t, path, 20)
	write(t, w, "new\n")
	if got := read(t, path+".old"); got != string(big) {
		t.Errorf(".old has %d bytes, want %d", len(got), len(big))
	}
	if got := read(t, path); got != "new\n" {
		t.Errorf("log = %q", got)
	}
}

func TestWriter_OversizedSingleWriteGoesToFreshFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ymm.log")
	w := open(t, path, 5)
	write(t, w, "0123456789") // empty file: written as is, no rotation
	if _, err := os.Stat(path + ".old"); !os.IsNotExist(err) {
		t.Errorf(".old should not exist, stat err = %v", err)
	}
	write(t, w, "ab")
	if got := read(t, path+".old"); got != "0123456789" {
		t.Errorf(".old = %q", got)
	}
	if got := read(t, path); got != "ab" {
		t.Errorf("log = %q", got)
	}
}

func TestWriter_FailedRenameTruncates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ymm.log")
	w := open(t, path, 10)
	w.rename = func(string, string) error { return errors.New("locked") }
	write(t, w, "aaaaaa\n")
	write(t, w, "bbbbbb\n")
	if got := read(t, path); got != "bbbbbb\n" {
		t.Errorf("log = %q, want truncated to the latest write", got)
	}
	if _, err := os.Stat(path + ".old"); !os.IsNotExist(err) {
		t.Errorf(".old should not exist, stat err = %v", err)
	}
	write(t, w, "c\n")
	if got := read(t, path); got != "bbbbbb\nc\n" {
		t.Errorf("log = %q", got)
	}
}

func TestWriter_ReopensAfterFileLost(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ymm.log")
	w := open(t, path, 10)
	// Rename succeeds but the directory is gone, so reopening fails and the
	// write is dropped without an error.
	w.rename = func(string, string) error { return os.RemoveAll(dir) }
	write(t, w, "aaaaaa\n")
	write(t, w, "bbbbbb\n")
	if w.f != nil {
		t.Fatal("file should be closed after failed reopen")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, w, "c\n")
	if got := read(t, path); got != "c\n" {
		t.Errorf("log = %q", got)
	}
}

func TestWriter_WriteErrorDropsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ymm.log")
	w := open(t, path, 100)
	_ = w.f.Close() // makes the next write fail
	write(t, w, "lost\n")
	if w.f != nil {
		t.Fatal("file should be dropped after a write error")
	}
	write(t, w, "kept\n")
	if got := read(t, path); got != "kept\n" {
		t.Errorf("log = %q", got)
	}
}

func TestOpen_Error(t *testing.T) {
	if _, err := Open(filepath.Join(t.TempDir(), "missing", "ymm.log"), 10); err == nil {
		t.Error("Open in a missing directory should fail")
	}
}

func TestWriter_CloseTwice(t *testing.T) {
	w := open(t, filepath.Join(t.TempDir(), "ymm.log"), 10)
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
}
