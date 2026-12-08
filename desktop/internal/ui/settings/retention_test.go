package settings

import (
	"os"
	"os/exec"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// retention_child marks the process that does the work of
// TestSettings_ClosedWindowsAreCollected.
const retention_child = "YMM_TEST_RETENTION_CHILD"

// TestSettings_ClosedWindowsAreCollected opens and closes Settings fifty
// times, visiting every pane and opening every row, and then checks that the
// garbage collector can take the windows back (#202).
//
// Fyne records the theme of every canvas object under a theme override in a
// map it never clears for objects that are not widgets. Each record leads to
// the override and so to its content, an entry whose callbacks reach the
// whole window. Unless the app empties its overrides, every pane ever built
// stays in memory.
//
// Fyne also keeps a widget's renderer for a minute after it was last drawn,
// which would hide the result, so the test runs itself again with that
// minute cut to a millisecond (FYNE_CACHE is read when Fyne starts).
func TestSettings_ClosedWindowsAreCollected(t *testing.T) {
	if os.Getenv(retention_child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestSettings_ClosedWindowsAreCollected$", "-test.v")
		cmd.Env = append(os.Environ(), retention_child+"=1", "FYNE_CACHE=1ms")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}

	a := new_themed_app()
	defer a.Quit()
	use_fake_catalog(t, fake_services())
	const rounds = 50
	var collected atomic.Int32
	open_and_close := func() {
		// The save callback holds a marker, so a window that is still
		// reachable keeps its marker from being collected.
		marker := new([1 << 16]byte)
		runtime.SetFinalizer(marker, func(*[1 << 16]byte) { collected.Add(1) })
		nav := &Navigator{}
		win := ShowWithExtras(a, busy_settings(), func(config.Settings) error {
			_ = marker[0]
			return nil
		}, Extras{Navigator: nav})
		for _, pane := range []string{pane_webhooks, pane_alerts, pane_general, pane_about, pane_calendars} {
			nav.show(pane)
			rows := of_type[*w.ExpandableRow](win.Content())
			for _, header := range tappable_headers(t, rows) {
				test.Tap(header)
			}
			_ = all_objects(win.Content()) // gives every widget its renderer, as drawing would
		}
		win.Close()
	}
	for i := 0; i < rounds; i++ {
		open_and_close()
	}

	// Drawing anything runs Fyne's cache clean-up, which drops the
	// renderers that have expired: here, all of them.
	software.NewCanvas().Capture()
	deadline := time.Now().Add(5 * time.Second)
	for collected.Load() < rounds && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	// The last window may still be referenced by the driver's focus and
	// hover state.
	if got := collected.Load(); got < rounds-1 {
		t.Fatalf("%d of %d closed settings windows were collected; the rest are still reachable", got, rounds)
	}
}
