package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/assets"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/supervisor"
	uitheme "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

const app_id = "com.dirtybirthdaycake.ymm"

// startup_error_timeout_env, when set to a Go duration, closes the start-up
// error window on its own after that long. The e2e smoke test uses it; no
// one clicks OK under Xvfb.
const startup_error_timeout_env = "YMM_STARTUP_ERROR_TIMEOUT"

// startup_failure describes why the app cannot start.
type startup_failure struct {
	// what finishes "could not ...", e.g. "read the settings file".
	what string
	// path is the file or folder involved; empty when there is none.
	path string
	err  error
	// log_path is where the log is written; empty when there is no log.
	log_path string
}

// message is the text shown to the user: what failed, on which file, why,
// and where to find the log.
func (f startup_failure) message() string {
	var b strings.Builder
	fmt.Fprintf(&b, "You're Missing a Meeting could not start because it could not %s.\n\n", f.what)
	if f.path != "" {
		fmt.Fprintf(&b, "File: %s\n", f.path)
	}
	fmt.Fprintf(&b, "Problem: %s\n\n", f.problem())
	if f.log_path != "" {
		fmt.Fprintf(&b, "Details are in the log: %s", f.log_path)
	} else {
		b.WriteString("No log could be written.")
	}
	return b.String()
}

// problem explains f.err in words a user can act on where the raw error
// would not.
func (f startup_failure) problem() string {
	if errors.Is(f.err, bufio.ErrTooLong) {
		return "a line in the file is longer than 1 MB (" + f.err.Error() + ")"
	}
	return f.err.Error()
}

// log_line is the single line written to the log for the failure.
func (f startup_failure) log_line() string {
	if f.path == "" {
		return fmt.Sprintf("start-up failed: could not %s: %v", f.what, f.err)
	}
	return fmt.Sprintf("start-up failed: could not %s %s: %v", f.what, f.path, f.err)
}

// fail_startup logs f, shows it in a window and exits with
// supervisor.ExitDoNotRestart: the user has seen why, and starting again
// would only show the same window. The Windows build has no console, so
// without the window the app would just never appear. release runs before exiting, since os.Exit skips defers.
func fail_startup(f startup_failure, release func()) {
	log.Print(f.log_line())
	show_startup_failure(f, startup_error_timeout())
	if release != nil {
		release()
	}
	os.Exit(supervisor.ExitDoNotRestart)
}

// startup_error_timeout reads startup_error_timeout_env; zero means wait for
// the user.
func startup_error_timeout() time.Duration {
	raw := os.Getenv(startup_error_timeout_env)
	if raw == "" {
		return 0
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		log.Printf("%s: ignoring %q", startup_error_timeout_env, raw) //nolint:gosec // G706: %q escapes newlines and control characters
		return 0
	}
	return d
}

// show_startup_failure starts just enough of Fyne to show f, and returns
// once the window is closed (or after timeout, when it is positive).
func show_startup_failure(f startup_failure, timeout time.Duration) {
	// Failing to show the window must still let the caller exit with the
	// logged reason.
	defer func() {
		if r := recover(); r != nil {
			log.Printf("start-up error window failed: %v", r)
		}
	}()
	a := app.NewWithID(app_id)
	a.SetIcon(assets.IconNormal())
	a.Settings().SetTheme(uitheme.New())

	w := a.NewWindow("You're Missing a Meeting")
	w.SetMaster()
	text := widget.NewLabel(f.message())
	text.Wrapping = fyne.TextWrapWord
	ok := widget.NewButton("Quit", a.Quit)
	ok.Importance = widget.HighImportance
	w.SetContent(container.NewBorder(nil, container.NewHBox(layout.NewSpacer(), ok), nil, nil, text))
	w.Resize(fyne.NewSize(520, 240))
	w.CenterOnScreen()
	w.Show()
	log.Print("showing start-up error window")

	if timeout > 0 {
		go func() {
			time.Sleep(timeout)
			fyne.Do(a.Quit)
		}()
	}
	a.Run()
}
