//go:build windows

package singleinstance

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// Local\ scopes the mutex to the login session, so two users on one machine
// can each run their own copy.
const instance_mutex_name = `Local\com.dirtybirthdaycake.ymm.instance`

const supervisor_mutex_name_default = `Local\com.dirtybirthdaycake.ymm.supervisor`

// mutex_name is the instance mutex for the default state directory, the one
// the installer looks for, and supervisor_mutex_name the one
// AcquireSupervisor uses; tests give them names of their own.
var mutex_name = instance_mutex_name
var supervisor_mutex_name = supervisor_mutex_name_default

// default_state_dir is the state directory the desktop app always uses. A
// variable so tests can point it elsewhere.
var default_state_dir = config.StateDir

// mutex_for is the mutex a lock of kind takes for dir. The instance lock
// follows the state directory; the supervisor lock is one per session.
func mutex_for(dir string, kind lock_kind) string {
	if kind == supervisor_lock {
		return supervisor_mutex_name
	}
	return mutex_name_for(dir)
}

func acquire(dir string, kind lock_kind) (func(), error) {
	name, err := windows.UTF16PtrFromString(mutex_for(dir, kind))
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		// CreateMutex still hands back a handle to the existing mutex.
		if handle != 0 {
			_ = windows.CloseHandle(handle)
		}
		return nil, ErrAlreadyRunning
	}
	if err != nil {
		return nil, err
	}
	return func() { _ = windows.CloseHandle(handle) }, nil
}

// mutex_name_for names the mutex that guards dir. The default state
// directory keeps the plain name the installer checks for. Any other
// directory, such as ymmd's --state-dir, gets a name of its own, so a
// headless instance with its own state does not stop the tray app from
// starting, nor the other way round, while two instances that share a
// directory (and would each send every reminder) still exclude each other.
func mutex_name_for(dir string) string {
	key := dir_key(dir)
	if key == "" {
		return mutex_name
	}
	if def, err := default_state_dir(); err == nil && dir_key(def) == key {
		return mutex_name
	}
	sum := sha256.Sum256([]byte(key))
	// A mutex name may not hold a backslash past the Local\ prefix, so the
	// directory goes in as a hash.
	return mutex_name + "." + hex.EncodeToString(sum[:8])
}

// dir_key is dir in the form two spellings of the same folder share:
// absolute, cleaned and, as Windows paths ignore case, lower case.
func dir_key(dir string) string {
	if dir == "" {
		return ""
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	return strings.ToLower(filepath.Clean(dir))
}
