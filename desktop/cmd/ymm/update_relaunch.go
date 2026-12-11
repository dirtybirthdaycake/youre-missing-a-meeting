package main

import (
	"context"
	"log"
	"os"
	"os/exec"
)

// relaunch_current starts the running executable again: the way out when an
// update install did not happen, so the user is not left without a running
// app. The instance lock has already been released, and the single-instance
// mutex is only held while the process lives, so this copy must be running
// for the lock to mean anything.
//
// It is started with the arguments this run was given: without them a copy
// started with --env came back reading another settings file.
var relaunch_current = func() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return relaunch_command(exe, os.Args).Start()
}

// relaunch_command builds the command that starts exe again with the
// arguments of argv (os.Args: the program name, then its arguments).
func relaunch_command(exe string, argv []string) *exec.Cmd {
	var args []string
	if len(argv) > 1 {
		args = argv[1:]
	}
	return exec.CommandContext(context.Background(), exe, args...) //nolint:gosec // G204: exe is this program's own executable
}

// run_update_relaunch hands over to the installer, which starts the new
// version when it finishes. When the install did not happen — the shell
// refused to start it, the user declined UAC, or the installer failed — the
// current version is started again, so an update attempt never quits the
// app for good (#188).
func run_update_relaunch(install, restart func() error) error {
	if err := install(); err != nil {
		log.Printf("run installer: %v", err)
		return restart()
	}
	return nil
}
