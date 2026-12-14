//go:build windows

package singleinstance

import (
	"errors"

	"golang.org/x/sys/windows"
)

// Local\ scopes the mutex to the login session, so two users on one machine
// can each run their own copy.
const instance_mutex_name = `Local\com.dirtybirthdaycake.ymm.instance`

const supervisor_mutex_name_default = `Local\com.dirtybirthdaycake.ymm.supervisor`

// mutex_name is the mutex Acquire uses and supervisor_mutex_name the one
// AcquireSupervisor uses; tests give them names of their own.
var mutex_name = instance_mutex_name
var supervisor_mutex_name = supervisor_mutex_name_default

func mutex_for(kind lock_kind) string {
	if kind == supervisor_lock {
		return supervisor_mutex_name
	}
	return mutex_name
}

func acquire(_ string, kind lock_kind) (func(), error) {
	name, err := windows.UTF16PtrFromString(mutex_for(kind))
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
