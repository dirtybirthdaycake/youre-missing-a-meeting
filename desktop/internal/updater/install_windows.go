//go:build windows

package updater

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	// seeMaskNoCloseProcess asks ShellExecuteExW for a handle to the started
	// process, so the caller can wait for it and read its exit code.
	seeMaskNoCloseProcess = 0x00000040
	swShowNormal          = 1
)

// shell_execute_info mirrors SHELLEXECUTEINFOW. Field order, types and
// natural alignment must match the C structure exactly, because it is passed
// to ShellExecuteExW as a block of memory.
type shell_execute_info struct {
	cbSize       uint32
	fMask        uint32
	hwnd         windows.HWND
	lpVerb       *uint16
	lpFile       *uint16
	lpParameters *uint16
	lpDirectory  *uint16
	nShow        int32
	hInstApp     uintptr
	lpIDList     uintptr
	lpClass      *uint16
	hkeyClass    windows.Handle
	dwHotKey     uint32
	// hIcon is the union DUMMYUNIONNAME member (hIcon or hMonitor).
	hIcon    uintptr
	hProcess windows.Handle
}

var shellExecuteExW = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

// Install checks the downloaded installer. The returned func runs it
// silently once the app has quit, so it can replace ymm.exe: the installer
// puts the new files in place and starts the new version (see
// installer.nsi). The app is installed per user, so this needs no
// administrator approval; only the one-time removal of a copy an earlier
// release put under Program Files asks for it, and declining that does not
// fail the install. A declined prompt from an older installer, or an
// installer that fails, is reported so the caller can put the old version
// back in front of the user (#188).
func Install(path string) (RelaunchFunc, error) {
	if !strings.EqualFold(filepath.Ext(path), ".exe") {
		return nil, errors.New("the download is not an installer")
	}
	return func() error {
		return run_installer(path)
	}, nil
}

// check_writable always passes: the installer puts the new files in place
// and asks Windows for permission when the location needs it, so the
// running user need not be able to write where the app is (#210).
func check_writable() error { return nil }

// installer_params are the installer's arguments for an in-app update: /S
// runs it silently, and /UPDATE tells it that this process is still
// running ymm.exe while it waits for the install to finish. Without
// /UPDATE the installer waited for ymm.exe to be free, which never happens
// while this process waits for it, and then gave up without installing.
const installer_params = "/S /UPDATE"

// run_installer runs path with installer_params, waits for it to finish,
// and reports how it ended. There is no wizard to watch: the installer runs
// head-down and the new version is started by the installer itself.
func run_installer(path string) error {
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	dir, err := windows.UTF16PtrFromString(filepath.Dir(path))
	if err != nil {
		return err
	}
	params, err := windows.UTF16PtrFromString(installer_params)
	if err != nil {
		return err
	}
	var info shell_execute_info
	info.cbSize = uint32(unsafe.Sizeof(info))
	info.fMask = seeMaskNoCloseProcess
	info.lpVerb = verb
	info.lpFile = file
	info.lpParameters = params
	info.lpDirectory = dir
	info.nShow = swShowNormal

	shell_err := shellExecuteExW.Find()
	if shell_err == nil {
		ok, _, last_err := shellExecuteExW.Call(uintptr(unsafe.Pointer(&info))) //nolint:gosec // G103: the Win32 call takes a pointer to info
		shell_err = shell_execute_result(ok, last_err)
	}
	wait_err := error(nil)
	var exit_code uint32
	if shell_err == nil {
		if info.hProcess == 0 {
			return errors.New("the installer did not start")
		}
		defer func() { _ = windows.CloseHandle(info.hProcess) }()
		if _, wait_err = windows.WaitForSingleObject(info.hProcess, windows.INFINITE); wait_err != nil {
			wait_err = fmt.Errorf("wait for installer: %w", wait_err)
		} else if err = windows.GetExitCodeProcess(info.hProcess, &exit_code); err != nil {
			wait_err = fmt.Errorf("installer exit code: %w", err)
		}
	}
	return installer_result(shell_err, exit_code, wait_err)
}

// shell_execute_result turns what ShellExecuteExW returned into an error.
// LazyProc.Call always returns a non-nil error built from GetLastError, even
// on success, so only the BOOL result says whether the call failed; the last
// error is consulted only then. The user declining the UAC prompt arrives as
// a FALSE result with ERROR_CANCELLED.
func shell_execute_result(ok uintptr, last_err error) error {
	if ok != 0 {
		return nil
	}
	if last_err == nil || errors.Is(last_err, windows.ERROR_SUCCESS) {
		return errors.New("ShellExecuteExW failed")
	}
	return fmt.Errorf("ShellExecuteExW: %w", last_err)
}

// installer_result decides whether the silent install happened: an error
// from the shell (a declined UAC prompt among them), a wait that failed, or
// a non-zero exit (NSIS aborts with 2) means it did not.
func installer_result(shell_err error, exit_code uint32, wait_err error) error {
	if shell_err != nil {
		return shell_err
	}
	if wait_err != nil {
		return wait_err
	}
	if exit_code != 0 {
		return fmt.Errorf("installer failed with exit code %d", exit_code)
	}
	return nil
}
