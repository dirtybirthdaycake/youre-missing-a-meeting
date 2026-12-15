//go:build windows

package updater

import (
	"errors"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The struct is handed to ShellExecuteExW as raw memory: its size and field
// layout must mirror SHELLEXECUTEINFOW exactly (112 bytes on amd64, with
// hProcess as the last pointer-sized member).
func TestShellExecuteInfoLayout(t *testing.T) {
	var info shell_execute_info
	const want_size = 112
	if got := unsafe.Sizeof(info); got != want_size {
		t.Fatalf("size = %d, want %d", got, want_size)
	}
	info.cbSize = uint32(unsafe.Sizeof(info))
	// Walk the offsets the C side reads: lpVerb at 16, nShow at 48,
	// hProcess at the very end.
	if got := unsafe.Offsetof(info.lpVerb); got != 16 {
		t.Errorf("lpVerb offset = %d, want 16", got)
	}
	if got := unsafe.Offsetof(info.nShow); got != 48 {
		t.Errorf("nShow offset = %d, want 48", got)
	}
	if got := unsafe.Offsetof(info.hProcess); got != unsafe.Sizeof(info)-unsafe.Sizeof(info.hProcess) {
		t.Errorf("hProcess is not the last member")
	}
}

// The shell refusing to start the installer (a declined UAC prompt among
// them), a failed wait, and a non-zero exit are all "the update did not
// happen"; only a clean exit counts as success.
func TestInstallerResult(t *testing.T) {
	cases := []struct {
		name      string
		shell_err error
		exit_code uint32
		wait_err  error
		want_err  bool
	}{
		{"installed", nil, 0, nil, false},
		{"uac declined", errors.New("ShellExecuteExW: canceled by the user"), 0, nil, true},
		{"installer aborted", nil, 2, nil, true},
		{"wait failed", nil, 0, errors.New("wait for installer: pipe has been ended"), true},
		{"shell first", errors.New("no file"), 0, errors.New("wait for installer"), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := installer_result(tc.shell_err, tc.exit_code, tc.wait_err)
			if tc.want_err && err == nil {
				t.Error("want an error")
			}
			if !tc.want_err && err != nil {
				t.Errorf("want success, got %v", err)
			}
		})
	}
}

// LazyProc.Call reports GetLastError as a non-nil error even when the call
// succeeded, so success must be read from the BOOL result. Treating that
// error as a failure reported every in-app update as failed and started the
// old version beside the running installer.
func TestShellExecuteResult(t *testing.T) {
	if err := shell_execute_result(1, windows.ERROR_SUCCESS); err != nil {
		t.Errorf("TRUE with ERROR_SUCCESS: want success, got %v", err)
	}
	if err := shell_execute_result(1, windows.ERROR_FILE_NOT_FOUND); err != nil {
		t.Errorf("TRUE with a stale last error: want success, got %v", err)
	}
	if err := shell_execute_result(0, windows.ERROR_CANCELLED); !errors.Is(err, windows.ERROR_CANCELLED) {
		t.Errorf("FALSE with ERROR_CANCELLED: want ERROR_CANCELLED, got %v", err)
	}
	if err := shell_execute_result(0, windows.ERROR_SUCCESS); err == nil {
		t.Error("FALSE with no last error: want an error")
	}
}

func TestInstall_RejectsNonInstaller(t *testing.T) {
	if _, err := Install("ymm_1.2.0_linux_amd64.tar.gz"); err == nil {
		t.Error("a non-installer download must be rejected")
	}
}

// The installer waits for ymm.exe to be free unless told this is an in-app
// update, and this process keeps running ymm.exe until the installer ends.
func TestInstallerParamsMarkAnUpdate(t *testing.T) {
	if installer_params != "/S /UPDATE" {
		t.Errorf("installer_params = %q, want silent update mode", installer_params)
	}
}
