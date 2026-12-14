package supervisor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"testing"
	"time"
)

// fake_proc exits with code (and err) as soon as it is waited on, or
// blocks until release is closed when block is set.
type fake_proc struct {
	code    int
	err     error
	release chan struct{}
}

func (p *fake_proc) Wait() (int, error) {
	if p.release != nil {
		<-p.release
	}
	return p.code, p.err
}

// harness records starts and sleeps and plays back a list of exit codes.
type harness struct {
	mu      sync.Mutex
	codes   []int
	starts  int
	sleeps  []time.Duration
	now     time.Time
	step    time.Duration // the clock moves this much per start
	enabled []bool        // answers to Enabled, in order; true once used up
	asked   int
	logs    []string
}

func (h *harness) opts() Options {
	return Options{
		Start: func() (Process, error) {
			h.mu.Lock()
			defer h.mu.Unlock()
			if h.starts >= len(h.codes) {
				return nil, fmt.Errorf("no more scripted exits")
			}
			code := h.codes[h.starts]
			h.starts++
			h.now = h.now.Add(h.step)
			return &fake_proc{code: code}, nil
		},
		Enabled: func() bool {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.asked++
			if h.asked <= len(h.enabled) {
				return h.enabled[h.asked-1]
			}
			return true
		},
		Now: func() time.Time {
			h.mu.Lock()
			defer h.mu.Unlock()
			return h.now
		},
		Sleep: func(_ context.Context, d time.Duration) bool {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.sleeps = append(h.sleeps, d)
			return true
		},
		Logf: func(f string, a ...any) {
			h.mu.Lock()
			defer h.mu.Unlock()
			h.logs = append(h.logs, fmt.Sprintf(f, a...))
		},
	}
}

func TestRun_CleanExitIsNotReopened(t *testing.T) {
	h := &harness{codes: []int{0}, now: time.Unix(0, 0)}
	if got := Run(context.Background(), h.opts()); got != Quit {
		t.Fatalf("Run() = %v, want quit", got)
	}
	if h.starts != 1 || len(h.sleeps) != 0 {
		t.Errorf("starts=%d sleeps=%v, want one start and no sleep", h.starts, h.sleeps)
	}
}

func TestRun_DoNotRestartStatusIsNotReopened(t *testing.T) {
	h := &harness{codes: []int{ExitDoNotRestart}, now: time.Unix(0, 0)}
	if got := Run(context.Background(), h.opts()); got != Quit {
		t.Fatalf("Run() = %v, want quit", got)
	}
	if h.starts != 1 {
		t.Errorf("starts=%d, want 1", h.starts)
	}
}

func TestRun_CrashIsReopenedUntilCleanExit(t *testing.T) {
	// End task (1), a panic (2), a signal (-1), then Quit.
	h := &harness{codes: []int{1, 2, -1, 0}, now: time.Unix(0, 0), step: time.Second}
	if got := Run(context.Background(), h.opts()); got != Quit {
		t.Fatalf("Run() = %v, want quit", got)
	}
	if h.starts != 4 {
		t.Errorf("starts=%d, want 4", h.starts)
	}
	want := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second}
	if fmt.Sprint(h.sleeps) != fmt.Sprint(want) {
		t.Errorf("sleeps=%v, want %v", h.sleeps, want)
	}
}

func TestRun_GivesUpAfterTooManyCrashesInWindow(t *testing.T) {
	h := &harness{codes: []int{1, 1, 1, 1, 1, 1, 1}, now: time.Unix(0, 0), step: time.Second}
	if got := Run(context.Background(), h.opts()); got != GaveUp {
		t.Fatalf("Run() = %v, want gave up", got)
	}
	if h.starts != DefaultMaxRestarts+1 {
		t.Errorf("starts=%d, want %d", h.starts, DefaultMaxRestarts+1)
	}
}

func TestRun_CrashesSpreadOutAreAlwaysReopened(t *testing.T) {
	// Each crash comes an hour after the last, so none share a window and
	// the backoff never grows.
	codes := make([]int, 20)
	for i := range codes {
		codes[i] = 1
	}
	codes = append(codes, 0)
	h := &harness{codes: codes, now: time.Unix(0, 0), step: time.Hour}
	if got := Run(context.Background(), h.opts()); got != Quit {
		t.Fatalf("Run() = %v, want quit", got)
	}
	for _, d := range h.sleeps {
		if d != DefaultFirstDelay {
			t.Fatalf("sleeps=%v, want each %v", h.sleeps, DefaultFirstDelay)
		}
	}
}

func TestRun_TurnedOffBeforeRestart(t *testing.T) {
	h := &harness{codes: []int{1, 0}, now: time.Unix(0, 0), enabled: []bool{false}}
	if got := Run(context.Background(), h.opts()); got != Disabled {
		t.Fatalf("Run() = %v, want disabled", got)
	}
	if h.starts != 1 || len(h.sleeps) != 0 {
		t.Errorf("starts=%d sleeps=%v", h.starts, h.sleeps)
	}
}

func TestRun_TurnedOffDuringDelay(t *testing.T) {
	h := &harness{codes: []int{1, 0}, now: time.Unix(0, 0), enabled: []bool{true, false}}
	if got := Run(context.Background(), h.opts()); got != Disabled {
		t.Fatalf("Run() = %v, want disabled", got)
	}
	if h.starts != 1 || len(h.sleeps) != 1 {
		t.Errorf("starts=%d sleeps=%v", h.starts, h.sleeps)
	}
}

func TestRun_StartFailure(t *testing.T) {
	h := &harness{now: time.Unix(0, 0)}
	if got := Run(context.Background(), h.opts()); got != StartFailed {
		t.Fatalf("Run() = %v, want start failed", got)
	}
	if len(h.logs) == 0 {
		t.Error("a failed start should be logged")
	}
}

func TestRun_StoppedWhileAppRuns(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	defer close(release)
	opts := Options{Start: func() (Process, error) {
		return &fake_proc{release: release}, nil
	}}
	done := make(chan Outcome, 1)
	go func() { done <- Run(ctx, opts) }()
	cancel()
	select {
	case got := <-done:
		if got != Stopped {
			t.Fatalf("Run() = %v, want stopped", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run() did not return after ctx ended")
	}
}

func TestRun_StoppedDuringDelay(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	opts := Options{
		Start: func() (Process, error) {
			cancel()
			return &fake_proc{code: 1}, nil
		},
		FirstDelay: time.Hour,
	}
	// The process exits at once; wait may see either the exit or the
	// cancel first, and both end the run as stopped.
	if got := Run(ctx, opts); got != Stopped {
		t.Fatalf("Run() = %v, want stopped", got)
	}
}

func TestRun_WaitErrorCountsAsCrash(t *testing.T) {
	calls := 0
	opts := Options{
		Start: func() (Process, error) {
			calls++
			if calls == 1 {
				return &fake_proc{err: errors.New("wait failed")}, nil
			}
			return &fake_proc{}, nil
		},
		Sleep: func(context.Context, time.Duration) bool { return true },
	}
	if got := Run(context.Background(), opts); got != Quit {
		t.Fatalf("Run() = %v, want quit", got)
	}
	if calls != 2 {
		t.Errorf("starts=%d, want 2", calls)
	}
}

func TestBackoff(t *testing.T) {
	cases := []struct {
		n    int
		want time.Duration
	}{{1, 2 * time.Second}, {2, 4 * time.Second}, {4, 16 * time.Second}, {5, 30 * time.Second}, {50, 30 * time.Second}}
	for _, c := range cases {
		if got := backoff(c.n, 2*time.Second, 30*time.Second); got != c.want {
			t.Errorf("backoff(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

func TestWithDefaults_MaxDelayBelowFirst(t *testing.T) {
	o := with_defaults(Options{FirstDelay: time.Minute, MaxDelay: time.Second})
	if o.MaxDelay != time.Minute {
		t.Errorf("MaxDelay = %v, want %v", o.MaxDelay, time.Minute)
	}
}

func TestSleep(t *testing.T) {
	if !sleep(context.Background(), time.Millisecond) {
		t.Error("sleep() = false for a short wait")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if sleep(ctx, time.Hour) {
		t.Error("sleep() = true after ctx ended")
	}
}

func TestOutcome_String(t *testing.T) {
	for o, want := range map[Outcome]string{
		Quit: "quit", Stopped: "stopped", Disabled: "disabled", GaveUp: "gave up",
		StartFailed: "start failed", Outcome(42): "Outcome(42)",
	} {
		if got := o.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", int(o), got, want)
		}
	}
}

// helper_env makes this test binary act as a stand-in app that exits with
// the status it names.
const helper_env = "YMM_SUPERVISOR_TEST_EXIT"

func TestMain(m *testing.M) {
	if v := os.Getenv(helper_env); v != "" {
		code, _ := strconv.Atoi(v)
		os.Exit(code)
	}
	os.Exit(m.Run())
}

func TestStartCommand_RealProcesses(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// The stand-in app crashes twice, then exits cleanly.
	statuses := []string{"1", "2", "0"}
	n := 0
	opts := Options{
		Start: StartCommand(func() *exec.Cmd {
			cmd := exec.Command(exe, "-test.run=^$")
			cmd.Env = append(os.Environ(), helper_env+"="+statuses[n])
			n++
			return cmd
		}),
		FirstDelay: time.Millisecond,
	}
	if got := Run(context.Background(), opts); got != Quit {
		t.Fatalf("Run() = %v, want quit", got)
	}
	if n != 3 {
		t.Errorf("started %d times, want 3", n)
	}
}

func TestStartCommand_DoNotRestartStatus(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^$")
	cmd.Env = append(os.Environ(), helper_env+"="+strconv.Itoa(ExitDoNotRestart))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	code, err := Command{cmd}.Wait()
	if err != nil || code != ExitDoNotRestart {
		t.Errorf("Wait() = %d, %v; want %d, nil", code, err, ExitDoNotRestart)
	}
}

func TestStartCommand_StartError(t *testing.T) {
	start := StartCommand(func() *exec.Cmd {
		return exec.Command("/nonexistent/ymm-test-binary")
	})
	if _, err := start(); err == nil {
		t.Error("start() of a missing program should fail")
	}
}

func TestCommand_WaitError(t *testing.T) {
	// Waiting on a command that was never started is an error that is not
	// an exit status.
	code, err := Command{exec.Command("unused")}.Wait()
	if err == nil || code != -1 {
		t.Errorf("Wait() = %d, %v; want -1 and an error", code, err)
	}
}
