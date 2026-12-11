package main

import (
	"errors"
	"reflect"
	"testing"
)

// An update attempt that did not happen must not leave the user with a quit
// app: the current version is started again (#188).
func TestRunUpdateRelaunch_FallsBackWhenInstallFails(t *testing.T) {
	var restarted bool
	err := run_update_relaunch(
		func() error { return errors.New("ShellExecuteExW: canceled by the user") },
		func() error { restarted = true; return nil },
	)
	if err != nil {
		t.Fatalf("fallback restart failed: %v", err)
	}
	if !restarted {
		t.Error("the current version was not started again")
	}
}

// A successful install hands over to the installer, which starts the new
// version; the current version must not be started on top of it.
func TestRunUpdateRelaunch_SuccessDoesNotRestart(t *testing.T) {
	restarted := false
	err := run_update_relaunch(
		func() error { return nil },
		func() error { restarted = true; return nil },
	)
	if err != nil {
		t.Fatalf("run_update_relaunch: %v", err)
	}
	if restarted {
		t.Error("the current version was started although the installer succeeded")
	}
}

// If even the fallback restart fails, the error must surface so the log
// records why nothing is running.
func TestRunUpdateRelaunch_RestartErrorSurfaces(t *testing.T) {
	want := errors.New("exec: already started")
	err := run_update_relaunch(
		func() error { return errors.New("uac declined") },
		func() error { return want },
	)
	if !errors.Is(err, want) {
		t.Errorf("err = %v, want the restart error", err)
	}
}

// The fallback restart keeps the arguments of this run: started with --env,
// the app must come back reading the same settings file.
func TestRelaunchCommand_KeepsArguments(t *testing.T) {
	cmd := relaunch_command("/opt/ymm/ymm", []string{"ymm", "--env", "/home/me/work.env"})
	want := []string{"/opt/ymm/ymm", "--env", "/home/me/work.env"}
	if !reflect.DeepEqual(cmd.Args, want) {
		t.Errorf("args = %q, want %q", cmd.Args, want)
	}
}

func TestRelaunchCommand_NoArguments(t *testing.T) {
	for _, argv := range [][]string{nil, {"ymm"}} {
		cmd := relaunch_command("/opt/ymm/ymm", argv)
		if want := []string{"/opt/ymm/ymm"}; !reflect.DeepEqual(cmd.Args, want) {
			t.Errorf("argv %q: args = %q, want %q", argv, cmd.Args, want)
		}
	}
}
