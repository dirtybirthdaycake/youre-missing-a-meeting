package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/logfile"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/singleinstance"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/supervisor"
)

// supervisor_log_name is the supervisor's own log in the state directory.
// The app writes ymm.log; two processes rotating one file would lose lines.
const supervisor_log_name = "ymm-supervisor.log"

// supervise_env holds what maybe_supervise reads from the process and the
// system, so tests can stand in for each.
type supervise_env struct {
	getenv   func(string) string
	unsetenv func(string) error
	// reopen reports whether the Reopen setting is on in the settings file
	// the app would read.
	reopen    func() bool
	state_dir func() (string, error)
	acquire   func(dir string) (func(), error)
	// pause waits between tries of a busy supervisor lock.
	pause func(time.Duration)
	run   func(ctx context.Context, opts supervisor.Options) supervisor.Outcome
	// app starts the app itself, marked as supervised.
	app func() *exec.Cmd
}

// maybe_supervise turns this process into the supervisor when the app
// should be reopened after it closes unexpectedly, and reports whether it
// did; main then exits without starting the UI. It returns false, and the
// process carries on as the app, when this process was started by a
// supervisor, when the setting is off, or when another supervisor is
// already running (an update that starts the new version while the old
// supervisor is still exiting must still get an app).
//
// A busy lock is tried again for a few seconds first: after an update on
// macOS and Linux the new version starts while the old one is still
// quitting, and its supervisor lets go only once that app has exited.
// Without the wait the new version ran unsupervised until the next start.
func maybe_supervise(env supervise_env) bool {
	if env.getenv(supervisor.EnvSupervised) == "1" {
		// Programs the app starts (the update installer, a relaunch after
		// a failed install) must not inherit the mark, or the next copy
		// would run without a supervisor.
		_ = env.unsetenv(supervisor.EnvSupervised)
		return false
	}
	if !env.reopen() {
		return false
	}
	dir, err := env.state_dir()
	if err != nil || os.MkdirAll(dir, 0o700) != nil {
		return false
	}
	release, err := acquire_supervisor(env, dir)
	if err != nil {
		return false
	}
	defer release()

	if f, log_err := logfile.Open(filepath.Join(dir, supervisor_log_name), 256<<10); log_err == nil {
		log.SetOutput(f)
		defer f.Close()
	}

	// Logging out or shutting down ends the app and this process together;
	// a signal here must not be read as the app crashing.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	outcome := env.run(ctx, supervisor.Options{
		Start:   supervisor.StartCommand(env.app),
		Enabled: env.reopen,
		Logf:    log.Printf,
	})
	log.Printf("supervisor: done (%s)", outcome)
	return true
}

// default_supervise_env is the real process and system for maybe_supervise.
// env_flag is the --env value, so the supervisor reads the same settings
// file the app will.
// supervisor_lock_tries and supervisor_lock_pause bound the wait for a
// supervisor that is exiting: about five seconds in all.
const (
	supervisor_lock_tries = 20
	supervisor_lock_pause = 250 * time.Millisecond
)

// acquire_supervisor takes the supervisor lock, waiting a few seconds while
// another supervisor holds it. Any other error is returned at once.
func acquire_supervisor(env supervise_env, dir string) (func(), error) {
	for try := 1; ; try++ {
		release, err := env.acquire(dir)
		if !errors.Is(err, singleinstance.ErrAlreadyRunning) || try >= supervisor_lock_tries {
			return release, err
		}
		env.pause(supervisor_lock_pause)
	}
}

func default_supervise_env(env_flag string) supervise_env {
	return supervise_env{
		getenv:    os.Getenv,
		unsetenv:  os.Unsetenv,
		reopen:    func() bool { return reopen_setting(env_flag) },
		state_dir: config.StateDir,
		acquire:   singleinstance.AcquireSupervisor,
		pause:     time.Sleep,
		run:       supervisor.Run,
		app: func() *exec.Cmd {
			exe, err := os.Executable()
			if err != nil {
				exe = os.Args[0]
			}
			return supervised_command(exe, os.Args, os.Environ())
		},
	}
}

// supervised_command builds the command that starts the app under the
// supervisor: the same program with the same arguments, marked as
// supervised.
func supervised_command(exe string, argv, environ []string) *exec.Cmd {
	cmd := relaunch_command(exe, argv)
	cmd.Env = append(append([]string(nil), environ...), supervisor.EnvSupervised+"=1")
	return cmd
}

// reopen_setting reads the Reopen setting from the settings file the app
// would use. A missing or unreadable file reads as off: the app then shows
// its own error, and there is nothing worth reopening.
func reopen_setting(env_flag string) bool {
	path := env_flag
	if path == "" {
		found, err := config.FindEnvFile()
		if err != nil {
			return false
		}
		path = found
	}
	_, s, err := config.LoadSettings(path)
	return err == nil && s.ReopenIfClosed
}
