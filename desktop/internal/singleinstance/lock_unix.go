//go:build !windows

package singleinstance

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

const lock_file_name = "ymm.lock"
const supervisor_lock_file_name = "ymm-supervisor.lock"

func lock_file(kind lock_kind) string {
	if kind == supervisor_lock {
		return supervisor_lock_file_name
	}
	return lock_file_name
}

func acquire(dir string, kind lock_kind) (func(), error) {
	if dir == "" {
		return nil, errors.New("no lock directory")
	}
	// O_NOFOLLOW: never open (or create) through a symlink planted at the path.
	f, err := os.OpenFile(filepath.Join(dir, lock_file(kind)), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, err
	}
	// Belt and braces: the file must be a regular file owned by this user.
	if info, stat_err := f.Stat(); stat_err != nil || !info.Mode().IsRegular() || !owned_by_current_user(info) {
		f.Close()
		return nil, errors.New("lock file is not a regular file owned by the current user")
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrAlreadyRunning
		}
		return nil, err
	}
	// The file is left in place: removing it would race with another
	// instance that has it open and is about to lock it.
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}

func owned_by_current_user(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Getuid()
}
