//go:build !windows

package autostart

import (
	"os"
	"runtime"
	"testing"
)

// setConfigDir redirects the platform path functions via env vars.
func setConfigDir(t *testing.T, dir string) {
	t.Helper()
	switch runtime.GOOS {
	case "darwin":
		t.Setenv("HOME", dir)
	default: // linux and others
		t.Setenv("XDG_CONFIG_HOME", dir)
		t.Setenv("HOME", dir)
	}
}

func TestSet_Enable_Disable(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)

	if err := Set(true, "/usr/bin/ymm"); err != nil {
		t.Fatalf("Set(true) failed: %v", err)
	}
	if !IsEnabled() {
		t.Error("IsEnabled() should be true after Set(true)")
	}

	if err := Set(false, ""); err != nil {
		t.Fatalf("Set(false) failed: %v", err)
	}
	if IsEnabled() {
		t.Error("IsEnabled() should be false after Set(false)")
	}
}

func TestSet_DisableWhenNotEnabled(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)

	if err := Set(false, ""); err != nil {
		t.Errorf("Set(false) on missing file should not error, got: %v", err)
	}
}

func TestIsEnabled_False(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)

	if IsEnabled() {
		t.Error("IsEnabled() should be false in a fresh temp dir")
	}
}

func TestSet_Enable_ContainsContent(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)

	if err := Set(true, "/opt/ymm"); err != nil {
		t.Fatalf("Set(true) failed: %v", err)
	}

	path := autostart_file_path()
	if path == "" {
		t.Skip("autostart_file_path not supported on this platform")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("could not read autostart file: %v", err)
	}
	if len(data) == 0 {
		t.Error("autostart file should not be empty")
	}
}

func TestDesktopPath_FallsBackToHome(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux-only test for XDG_CONFIG_HOME fallback")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", dir)

	path := autostart_file_path()
	if path == "" {
		t.Skip("autostart_file_path not available")
	}
	// Should use HOME/.config/autostart/ymm.desktop fallback.
	if path == dir {
		t.Error("path should include subdirectory under HOME")
	}
}

func TestEntryExecPath_RoundTrips(t *testing.T) {
	if autostart_file_path() == "" {
		t.Skip("no autostart entry on this platform")
	}
	for _, p := range []string{
		"/usr/bin/ymm",
		`/home/me/My Apps/R&D "x" $HOME 100%/back\slash/` + "`tick`/ymm",
	} {
		dir := t.TempDir()
		setConfigDir(t, dir)
		if err := Set(true, p); err != nil {
			t.Fatalf("Set(true, %q) failed: %v", p, err)
		}
		got, ok := entry_exec_path()
		if !ok || got != p {
			t.Errorf("entry_exec_path() = (%q, %v), want (%q, true)", got, ok, p)
		}
	}
}

func TestEntryExecPath_NoEntry(t *testing.T) {
	setConfigDir(t, t.TempDir())
	if got, ok := entry_exec_path(); ok {
		t.Errorf("entry_exec_path() = (%q, true) with no entry, want false", got)
	}
}

func TestRefresh_RepairsMovedApp(t *testing.T) {
	if autostart_file_path() == "" {
		t.Skip("no autostart entry on this platform")
	}
	setConfigDir(t, t.TempDir())
	if err := Set(true, "/old/place/ymm"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	changed, err := Refresh("/new/place/ymm")
	if err != nil || !changed {
		t.Fatalf("Refresh = (%v, %v), want (true, nil)", changed, err)
	}
	if got, _ := entry_exec_path(); got != "/new/place/ymm" {
		t.Errorf("entry points at %q, want /new/place/ymm", got)
	}
	changed, err = Refresh("/new/place/ymm")
	if err != nil || changed {
		t.Errorf("second Refresh = (%v, %v), want (false, nil)", changed, err)
	}
}
