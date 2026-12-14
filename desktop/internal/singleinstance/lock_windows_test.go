//go:build windows

package singleinstance

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// The installer looks for a running copy by this mutex, so the names must
// stay in step.
func TestInstallerUsesInstanceMutex(t *testing.T) {
	script, err := os.ReadFile("../../cmd/ymm/installer.nsi")
	if err != nil {
		t.Fatal(err)
	}
	want := `!define INSTANCE_MUTEX "` + instance_mutex_name + `"`
	if !strings.Contains(string(script), want) {
		t.Errorf("installer.nsi should contain %s", want)
	}
}

// ymmd with a --state-dir of its own and the tray app guard different state,
// so neither may keep the other from starting.
func TestAcquire_DifferentDirsDoNotExclude(t *testing.T) {
	first, err := Acquire(t.TempDir())
	if err != nil {
		t.Fatalf("first Acquire: %v", err)
	}
	defer first()
	second, err := Acquire(t.TempDir())
	if err != nil {
		t.Fatalf("Acquire on another directory: %v, want the lock", err)
	}
	second()
}

// Two spellings of one folder are one lock: Windows paths ignore case.
func TestAcquire_SameDirAnySpellingExcludes(t *testing.T) {
	dir := t.TempDir()
	release, err := Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if _, err = Acquire(strings.ToUpper(dir) + `\.`); !errors.Is(err, ErrAlreadyRunning) {
		t.Errorf("Acquire on %s respelled = %v, want ErrAlreadyRunning", dir, err)
	}
}

// The default state directory, and no directory at all, keep the plain name
// the installer opens; any other directory gets its own.
func TestMutexNameFor(t *testing.T) {
	def := t.TempDir()
	saved := default_state_dir
	default_state_dir = func() (string, error) { return def, nil }
	t.Cleanup(func() { default_state_dir = saved })

	if got := mutex_name_for(def); got != mutex_name {
		t.Errorf("default dir: %q, want %q", got, mutex_name)
	}
	if got := mutex_name_for(""); got != mutex_name {
		t.Errorf("no dir: %q, want %q", got, mutex_name)
	}
	other := mutex_name_for(t.TempDir())
	if other == mutex_name || !strings.HasPrefix(other, mutex_name+".") {
		t.Errorf("other dir: %q, want %q plus a suffix", other, mutex_name)
	}
	if strings.Contains(strings.TrimPrefix(other, `Local\`), `\`) {
		t.Errorf("%q has a backslash past the namespace", other)
	}

	default_state_dir = func() (string, error) { return "", errors.New("no home") }
	if got := mutex_name_for(def); got == mutex_name {
		t.Errorf("unknown default: %q, want a name of its own", got)
	}
}
