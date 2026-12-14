package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/supervisor"
)

// fake_supervise_env records what maybe_supervise does.
type fake_supervise_env struct {
	vars     map[string]string
	reopen   bool
	dir      string
	dir_err  error
	lock_err error
	locked   bool
	released bool
	ran      bool
}

func (f *fake_supervise_env) env() supervise_env {
	return supervise_env{
		getenv:   func(k string) string { return f.vars[k] },
		unsetenv: func(k string) error { delete(f.vars, k); return nil },
		reopen:   func() bool { return f.reopen },
		state_dir: func() (string, error) {
			return f.dir, f.dir_err
		},
		acquire: func(string) (func(), error) {
			if f.lock_err != nil {
				return nil, f.lock_err
			}
			f.locked = true
			return func() { f.released = true }, nil
		},
		run: func(_ context.Context, opts supervisor.Options) supervisor.Outcome {
			f.ran = true
			if opts.Start == nil || opts.Enabled == nil || opts.Logf == nil {
				panic("options not filled in")
			}
			return supervisor.Quit
		},
		app: func() *exec.Cmd { return exec.Command("unused") },
	}
}

func TestMaybeSupervise_SupervisedChildRunsAsApp(t *testing.T) {
	f := &fake_supervise_env{vars: map[string]string{supervisor.EnvSupervised: "1"}, reopen: true, dir: t.TempDir()}
	if maybe_supervise(f.env()) {
		t.Fatal("a supervised child became a supervisor")
	}
	if _, ok := f.vars[supervisor.EnvSupervised]; ok {
		t.Error("the mark should be cleared so programs the app starts do not inherit it")
	}
	if f.ran {
		t.Error("ran a supervisor")
	}
}

func TestMaybeSupervise_SettingOff(t *testing.T) {
	f := &fake_supervise_env{vars: map[string]string{}, dir: t.TempDir()}
	if maybe_supervise(f.env()) || f.locked {
		t.Fatal("supervised with the setting off")
	}
}

func TestMaybeSupervise_NoStateDir(t *testing.T) {
	f := &fake_supervise_env{vars: map[string]string{}, reopen: true, dir_err: errors.New("no home")}
	if maybe_supervise(f.env()) {
		t.Fatal("supervised without a state directory")
	}
}

func TestMaybeSupervise_AnotherSupervisorRunning(t *testing.T) {
	// An update starts the new version while the old supervisor may still
	// hold its lock; the new copy must still run, as the app.
	f := &fake_supervise_env{vars: map[string]string{}, reopen: true, dir: t.TempDir(), lock_err: errors.New("busy")}
	if maybe_supervise(f.env()) || f.ran {
		t.Fatal("supervised while another supervisor holds the lock")
	}
}

func TestMaybeSupervise_Runs(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	f := &fake_supervise_env{vars: map[string]string{}, reopen: true, dir: dir}
	if !maybe_supervise(f.env()) {
		t.Fatal("did not supervise with the setting on")
	}
	if !f.ran || !f.released {
		t.Errorf("ran=%v released=%v, want both", f.ran, f.released)
	}
	if _, err := os.Stat(filepath.Join(dir, supervisor_log_name)); err != nil {
		t.Errorf("supervisor log not written: %v", err)
	}
}

func TestSupervisedCommand(t *testing.T) {
	environ := []string{"A=1"}
	cmd := supervised_command("/opt/ymm", []string{"ymm", "--env", "/x/.env"}, environ)
	if want := []string{"/opt/ymm", "--env", "/x/.env"}; !slices.Equal(cmd.Args, want) {
		t.Errorf("Args = %q, want %q", cmd.Args, want)
	}
	if want := []string{"A=1", supervisor.EnvSupervised + "=1"}; !slices.Equal(cmd.Env, want) {
		t.Errorf("Env = %q, want %q", cmd.Env, want)
	}
	if len(environ) != 1 {
		t.Error("the caller's environment slice was changed")
	}
}

func TestReopenSetting(t *testing.T) {
	dir := t.TempDir()
	on := filepath.Join(dir, "on.env")
	off := filepath.Join(dir, "off.env")
	if err := os.WriteFile(on, []byte("OUTLOOK_ALERTS_REOPEN_IF_CLOSED=true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(off, []byte("OUTLOOK_ALERTS_START_AT_LOGIN=true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !reopen_setting(on) {
		t.Error("on.env reads as off")
	}
	if reopen_setting(off) {
		t.Error("off.env reads as on")
	}
	if reopen_setting(filepath.Join(dir, "missing.env")) {
		t.Error("a missing file reads as on")
	}
	// A directory cannot be read as a settings file.
	if reopen_setting(dir) {
		t.Error("an unreadable file reads as on")
	}
}

func TestReopenSetting_FoundFile(t *testing.T) {
	// With no --env the settings file is looked up the way the app does.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, "AppData"))
	t.Chdir(t.TempDir())
	if reopen_setting("") {
		t.Error("no settings file reads as on")
	}
}

func TestDefaultSuperviseEnv(t *testing.T) {
	env := default_supervise_env("/nowhere/.env")
	if env.reopen() {
		t.Error("a missing --env file reads as on")
	}
	cmd := env.app()
	if !slices.Contains(cmd.Env, supervisor.EnvSupervised+"=1") {
		t.Errorf("app command not marked as supervised: %q", cmd.Env)
	}
}
