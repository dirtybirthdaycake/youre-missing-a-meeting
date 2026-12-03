//go:build !windows

package singleinstance

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// A symlink planted at the lock path must not be followed.
func TestAcquire_RefusesSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "victim")
	if err := os.Symlink(target, filepath.Join(dir, lock_file_name)); err != nil {
		t.Fatal(err)
	}
	release, err := Acquire(dir)
	if err == nil {
		release()
		t.Fatal("Acquire followed a symlink at the lock path")
	}
	if _, stat_err := os.Stat(target); !os.IsNotExist(stat_err) {
		t.Error("symlink target was created")
	}
}

func TestAcquire_EmptyDir(t *testing.T) {
	if _, err := Acquire(""); err == nil {
		t.Fatal("Acquire(\"\") should fail")
	}
}

func TestAcquire_MissingDir(t *testing.T) {
	_, err := Acquire(filepath.Join(t.TempDir(), "does-not-exist"))
	if err == nil || errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("err = %v, want a setup error", err)
	}
}

// A directory at the lock path is not a lock file.
func TestAcquire_RefusesDirectoryAtLockPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, lock_file_name), 0o700); err != nil {
		t.Fatal(err)
	}
	release, err := Acquire(dir)
	if err == nil {
		release()
		t.Fatal("Acquire used a directory as its lock file")
	}
}

func TestOwnedByCurrentUser_NoStat(t *testing.T) {
	if owned_by_current_user(fake_info{}) {
		t.Fatal("info without a Stat_t must not count as owned")
	}
}

type fake_info struct{ os.FileInfo }

func (fake_info) Sys() any { return nil }

// A lock file owned by someone else may be planted to hold the lock or to
// trick ymm into writing through it.
func TestAcquire_RefusesForeignOwner(t *testing.T) {
	old := is_owner
	is_owner = func(os.FileInfo) bool { return false }
	t.Cleanup(func() { is_owner = old })
	release, err := Acquire(t.TempDir())
	if err == nil {
		release()
		t.Fatal("Acquire accepted a lock file owned by another user")
	}
}
