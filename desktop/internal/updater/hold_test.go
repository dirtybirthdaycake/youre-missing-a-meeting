package updater

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// fake_hold stands in for hold_file and records what happens to the hold.
type fake_hold struct {
	held, released int
	err            error
	// during runs while the hold is taken, before Install checks the file.
	during func()
}

func (h *fake_hold) install(t *testing.T) {
	t.Helper()
	saved := hold_for_install
	hold_for_install = func(string) (func(), error) {
		if h.err != nil {
			return nil, h.err
		}
		h.held++
		if h.during != nil {
			h.during()
		}
		return func() { h.released++ }, nil
	}
	t.Cleanup(func() { hold_for_install = saved })
}

// ready_service is a service with a verified update waiting to install.
func ready_service(t *testing.T, b *fake_backend) *Service {
	t.Helper()
	s := new_test_service(t, b, true)
	s.Check(context.Background())
	if got := s.Snapshot().State; got != StateReady {
		t.Fatalf("state %v, want StateReady", got)
	}
	return s
}

// The download is held from before it is checked until the installer has
// run: a change made once the hold is taken is still caught, and the hold
// is let go only after the relaunch, which runs the installer.
func TestService_InstallHoldsTheFileUntilTheInstallerRan(t *testing.T) {
	b := &fake_backend{rel: newer_release()}
	s := ready_service(t, b)
	h := &fake_hold{}
	h.install(t)

	relaunch, err := s.Install()
	if err != nil {
		t.Fatal(err)
	}
	if h.held != 1 || h.released != 0 {
		t.Fatalf("after Install: held %d, released %d; want 1 and 0", h.held, h.released)
	}
	if err = relaunch(); err != nil || !b.relaunched {
		t.Fatalf("relaunch: %v, ran %v", err, b.relaunched)
	}
	if h.released != 1 {
		t.Errorf("after the relaunch: released %d, want 1", h.released)
	}
}

func TestService_InstallChecksTheFileOnceHeld(t *testing.T) {
	b := &fake_backend{rel: newer_release()}
	s := ready_service(t, b)
	h := &fake_hold{during: func() { _ = append_to(b.path) }}
	h.install(t)

	if _, err := s.Install(); !errors.Is(err, ErrFileChanged) {
		t.Fatalf("Install err = %v, want ErrFileChanged", err)
	}
	if b.installed != "" {
		t.Errorf("the changed file was handed to Install")
	}
	if h.released != 1 {
		t.Errorf("released %d, want 1: the hold must be let go before the file is thrown away", h.released)
	}
	if _, err := os.Stat(b.path); !os.IsNotExist(err) {
		t.Errorf("the changed file is still on disk (stat err: %v)", err)
	}
}

// A file that cannot be held (another program has it open for writing) is
// treated as changed.
func TestService_InstallRefusesAFileItCannotHold(t *testing.T) {
	b := &fake_backend{rel: newer_release()}
	s := ready_service(t, b)
	h := &fake_hold{err: errors.New("sharing violation")}
	h.install(t)

	if _, err := s.Install(); !errors.Is(err, ErrFileChanged) {
		t.Fatalf("Install err = %v, want ErrFileChanged", err)
	}
	if b.installed != "" {
		t.Errorf("a file that could not be held was handed to Install")
	}
}

func TestService_InstallLetsGoWhenInstallFails(t *testing.T) {
	b := &fake_backend{rel: newer_release(), inst_err: errors.New("not an installer")}
	s := ready_service(t, b)
	h := &fake_hold{}
	h.install(t)

	if _, err := s.Install(); err == nil {
		t.Fatal("Install succeeded")
	}
	if h.held != 1 || h.released != 1 {
		t.Errorf("held %d, released %d; want 1 and 1", h.held, h.released)
	}
}

// The real hold, on every platform: a held file still reads, and once let
// go it can be removed (on Windows the hold blocks removal until then).
func TestHoldFile_LetsGo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "setup.exe")
	if err := os.WriteFile(path, []byte("installer"), 0o600); err != nil {
		t.Fatal(err)
	}
	release, err := hold_file(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "installer" {
		t.Errorf("read while held: %q, %v", got, err)
	}
	release()
	if err = os.Remove(path); err != nil {
		t.Errorf("remove after release: %v", err)
	}
}
