// Package supervisor starts the app again after it closes unexpectedly.
//
// The supervisor is the same program, run in a mode that shows no UI: it
// starts the app as a child process, waits for it, and starts it again
// when it crashed or was ended from outside (Task Manager, Activity
// Monitor, kill). A deliberate exit is respected, so Quit from the tray
// still quits.
//
// A Windows service is not used: services run in session 0 and cannot show
// a tray icon or notifications in the user's desktop. Running the watcher
// in the user's own session works the same way on Windows, macOS and Linux,
// and covers every way the app is started (login entry, Start menu,
// Finder), where an OS mechanism such as launchd KeepAlive only covers the
// copy that the OS itself started.
package supervisor

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// ExitDoNotRestart is the exit status the app uses when starting it again
// would not help: another copy is already running, or start-up failed in a
// way the user has been shown (a broken settings file). The supervisor
// stops on it, as it does on a clean exit. It is not a small number: 1 is
// what Task Manager's End task leaves, 2 a Go panic and 3 a C abort() on
// Windows, and those should all reopen the app.
const ExitDoNotRestart = 78

// EnvSupervised is set to "1" in the environment of the app the supervisor
// starts, so that the app runs itself rather than becoming a second
// supervisor.
const EnvSupervised = "YMM_SUPERVISED"

// Defaults for Options.
const (
	DefaultMaxRestarts = 5
	DefaultWindow      = 10 * time.Minute
	DefaultFirstDelay  = 2 * time.Second
	DefaultMaxDelay    = 30 * time.Second
)

// Process is a started copy of the app.
type Process interface {
	// Wait blocks until the process exits and returns its exit status.
	// A process ended by a signal reports -1.
	Wait() (int, error)
}

// Options configures Run. Start is required; the rest have defaults.
type Options struct {
	// Start starts the app.
	Start func() (Process, error)
	// Enabled reports whether reopening is still wanted. It is read after
	// each unexpected exit, so turning the setting off in the app takes
	// effect without restarting the supervisor.
	Enabled func() bool
	// MaxRestarts unexpected exits within Window make the supervisor give
	// up, so a copy that crashes at start-up is not restarted forever.
	MaxRestarts int
	Window      time.Duration
	// FirstDelay is the wait before the first restart; each further
	// restart within Window doubles it, up to MaxDelay. The delay also
	// keeps a restart from racing a logout that is ending every process.
	FirstDelay time.Duration
	MaxDelay   time.Duration
	// Now and Sleep stand in for the clock in tests. Sleep returns false
	// when ctx ended before d passed.
	Now   func() time.Time
	Sleep func(ctx context.Context, d time.Duration) bool
	// Logf logs what the supervisor does.
	Logf func(format string, args ...any)
}

// Outcome says why Run returned.
type Outcome int

const (
	// Quit: the app exited on purpose (Quit, an update, another copy).
	Quit Outcome = iota
	// Stopped: ctx ended, usually because the supervisor was asked to
	// exit. The app, if running, is left running.
	Stopped
	// Disabled: the app closed unexpectedly, but the setting is now off.
	Disabled
	// GaveUp: the app closed unexpectedly too often in a short time.
	GaveUp
	// StartFailed: the app could not be started.
	StartFailed
)

func (o Outcome) String() string {
	switch o {
	case Quit:
		return "quit"
	case Stopped:
		return "stopped"
	case Disabled:
		return "disabled"
	case GaveUp:
		return "gave up"
	case StartFailed:
		return "start failed"
	}
	return fmt.Sprintf("Outcome(%d)", int(o))
}

// Run starts the app and starts it again each time it closes unexpectedly,
// until it exits on purpose, ctx ends, the setting is turned off or it has
// closed unexpectedly too often.
func Run(ctx context.Context, opts Options) Outcome {
	opts = with_defaults(opts)
	var crashes []time.Time
	for {
		proc, err := opts.Start()
		if err != nil {
			opts.Logf("supervisor: start the app: %v", err)
			return StartFailed
		}
		code, stopped := wait(ctx, proc)
		if stopped {
			opts.Logf("supervisor: stopping; the app keeps running")
			return Stopped
		}
		if code == 0 || code == ExitDoNotRestart {
			opts.Logf("supervisor: the app exited with status %d; not reopening it", code)
			return Quit
		}
		now := opts.Now()
		crashes = recent(append(crashes, now), now, opts.Window)
		opts.Logf("supervisor: the app closed unexpectedly (status %d)", code)
		if len(crashes) > opts.MaxRestarts {
			opts.Logf("supervisor: the app closed unexpectedly %d times in %s; not reopening it again", len(crashes), opts.Window)
			return GaveUp
		}
		if !opts.Enabled() {
			opts.Logf("supervisor: reopening is turned off; not reopening the app")
			return Disabled
		}
		delay := backoff(len(crashes), opts.FirstDelay, opts.MaxDelay)
		if !opts.Sleep(ctx, delay) {
			return Stopped
		}
		// The setting may have been turned off while waiting, for example
		// by a copy the user started by hand in the meantime.
		if !opts.Enabled() {
			opts.Logf("supervisor: reopening is turned off; not reopening the app")
			return Disabled
		}
		opts.Logf("supervisor: reopening the app")
	}
}

func with_defaults(o Options) Options {
	if o.Enabled == nil {
		o.Enabled = func() bool { return true }
	}
	if o.MaxRestarts <= 0 {
		o.MaxRestarts = DefaultMaxRestarts
	}
	if o.Window <= 0 {
		o.Window = DefaultWindow
	}
	if o.FirstDelay <= 0 {
		o.FirstDelay = DefaultFirstDelay
	}
	if o.MaxDelay < o.FirstDelay {
		o.MaxDelay = max(DefaultMaxDelay, o.FirstDelay)
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Sleep == nil {
		o.Sleep = sleep
	}
	if o.Logf == nil {
		o.Logf = func(string, ...any) {}
	}
	return o
}

// wait waits for proc to exit or ctx to end. stopped is true when ctx
// ended first.
func wait(ctx context.Context, proc Process) (code int, stopped bool) {
	type result struct {
		code int
		err  error
	}
	done := make(chan result, 1)
	go func() {
		c, err := proc.Wait()
		done <- result{c, err}
	}()
	select {
	case <-ctx.Done():
		return 0, true
	case r := <-done:
		if r.err != nil && r.code == 0 {
			// Waiting itself failed; the exit was not a clean one.
			return -1, false
		}
		return r.code, false
	}
}

// recent returns the times in ts no older than window before now.
func recent(ts []time.Time, now time.Time, window time.Duration) []time.Time {
	out := ts[:0]
	for _, t := range ts {
		if now.Sub(t) < window {
			out = append(out, t)
		}
	}
	return out
}

// backoff is the wait before restart number n (from 1): first, doubled for
// each restart after the first, never more than most.
func backoff(n int, first, most time.Duration) time.Duration {
	d := first
	for i := 1; i < n; i++ {
		d *= 2
		if d >= most {
			return most
		}
	}
	return d
}

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// Command adapts a started *exec.Cmd to Process.
type Command struct{ Cmd *exec.Cmd }

// Wait waits for the command and returns its exit status.
func (c Command) Wait() (int, error) {
	err := c.Cmd.Wait()
	if err == nil {
		return 0, nil
	}
	var exit_err *exec.ExitError
	if errors.As(err, &exit_err) {
		return exit_err.ExitCode(), nil
	}
	return -1, err
}

// StartCommand returns an Options.Start that starts a fresh command from
// build each time.
func StartCommand(build func() *exec.Cmd) func() (Process, error) {
	return func() (Process, error) {
		cmd := build()
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		return Command{cmd}, nil
	}
}
