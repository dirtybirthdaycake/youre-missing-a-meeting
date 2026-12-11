//go:build windows

package updater

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// copy_file copies src to dst.
func copy_file(t *testing.T, src, dst string) {
	t.Helper()
	in, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
	if err = out.Close(); err != nil {
		t.Fatal(err)
	}
}

// While held, the installer can be read and run, but not written, renamed
// or deleted, nor its folder renamed; once let go, it can.
func TestHoldFile_BlocksChangesButNotRunning(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "updates")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "installer.exe")
	copy_file(t, filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe"), exe)

	release, err := hold_file(exe)
	if err != nil {
		t.Fatal(err)
	}
	if f, open_err := os.OpenFile(exe, os.O_WRONLY, 0); open_err == nil {
		f.Close()
		t.Error("the held file was opened for writing")
	}
	if err = os.Rename(exe, exe+".old"); err == nil {
		t.Error("the held file was renamed")
	}
	if err = os.Remove(exe); err == nil {
		t.Error("the held file was deleted")
	}
	if err = os.Rename(dir, dir+".old"); err == nil {
		t.Error("the folder of the held file was renamed")
	}
	if _, err = os.ReadFile(exe); err != nil {
		t.Errorf("the held file cannot be read: %v", err)
	}
	if out, run_err := exec.Command(exe, "/c", "exit 0").CombinedOutput(); run_err != nil {
		t.Errorf("the held file cannot be run: %v %s", run_err, out)
	}
	if got, sum_err := file_sha256(exe); sum_err != nil || got == "" {
		t.Errorf("the held file cannot be checked: %v", sum_err)
	}

	release()
	if err = os.Remove(exe); err != nil {
		t.Errorf("after release the file cannot be deleted: %v", err)
	}
}
