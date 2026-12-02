//go:build preview

package preview

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/popover"
)

// sample_now is 4:12 before the design review in the mockup.
var sample_now = time.Date(2026, 12, 2, 10, 25, 48, 0, time.Local)

func at(h, m int) time.Time {
	return time.Date(2026, 12, 2, h, m, 0, 0, time.Local)
}

var sample_cals = []config.CalendarConfig{
	{URL: "https://outlook.office365.com/owa/calendar/9f2c/reachcal.ics", Name: "Work", ReminderMinutes: []int{15, 5, 0}},
	{URL: "https://calendar.google.com/calendar/ical/x/basic.ics", Name: "Personal", ReminderMinutes: []int{10}},
	{URL: "webcal://example.com/holidays.ics", Name: "Holidays", ReminderMinutes: []int{5}},
}

var sample_meetings = []calendar.Meeting{
	{UID: "review", Summary: "Design review: onboarding flow", Start: at(10, 30), End: at(11, 15), JoinURL: "https://zoom.us/j/123", CalendarIdx: 0},
	{UID: "1on1", Summary: "1:1 with Sam", Start: at(10, 45), End: at(11, 15), JoinURL: "https://meet.google.com/abc", CalendarIdx: 0},
	{UID: "sprint", Summary: "Sprint planning", Start: at(13, 0), End: at(14, 0), JoinURL: "https://zoom.us/j/456", CalendarIdx: 0},
	{UID: "vendor", Summary: "Vendor call: payments API", Start: at(15, 30), End: at(16, 0), JoinURL: "https://teams.microsoft.com/l/x", CalendarIdx: 0},
	{UID: "climb", Summary: "Climbing", Start: at(18, 0), End: at(20, 0), CalendarIdx: 1},
}

type fake_source struct {
	meetings []calendar.Meeting
	paused   bool
	until    time.Time
	forever  bool
	muted    map[string]bool
	status   engine.Status
	err      error
}

func (f *fake_source) UpcomingMeetings() []calendar.Meeting { return f.meetings }
func (f *fake_source) Status() (engine.Status, error)       { return f.status, f.err }
func (f *fake_source) PauseState() (bool, time.Time, bool)  { return f.paused, f.until, f.forever }
func (f *fake_source) PauseUntil(t time.Time)               { f.paused, f.until, f.forever = true, t, false }
func (f *fake_source) SetPaused(p bool)                     { f.paused, f.forever = p, p }
func (f *fake_source) Resume()                              { f.paused, f.forever = false, false }
func (f *fake_source) Snooze(string, time.Duration)         {}
func (f *fake_source) Refresh()                             {}
func (f *fake_source) CalendarMuted(u string) bool          { return f.muted[u] }
func (f *fake_source) SetCalendarMuted(u string, m bool)    { f.muted[u] = m }

func sample_popover(src *fake_source) *popover.Popover {
	return popover.New(popover.Options{
		Source:    src,
		Calendars: func() []config.CalendarConfig { return sample_cals },
		Now:       func() time.Time { return sample_now },
	})
}

func TestPopover(t *testing.T) {
	render(t, "popover", fyne.NewSize(popover.Width, 0), func() fyne.CanvasObject {
		src := &fake_source{meetings: sample_meetings, muted: map[string]bool{sample_cals[2].URL: true}, status: engine.StatusOK}
		return sample_popover(src).Content()
	})
}

func TestPopoverPaused(t *testing.T) {
	render(t, "popover-paused", fyne.NewSize(popover.Width, 0), func() fyne.CanvasObject {
		src := &fake_source{meetings: sample_meetings, muted: map[string]bool{}, paused: true, until: sample_now.Add(time.Hour)}
		return sample_popover(src).Content()
	})
}

func TestPopoverEmpty(t *testing.T) {
	render(t, "popover-empty", fyne.NewSize(popover.Width, 0), func() fyne.CanvasObject {
		tomorrow := calendar.Meeting{UID: "t", Summary: "Daily standup", Start: at(33, 30), End: at(33, 45)}
		src := &fake_source{meetings: []calendar.Meeting{tomorrow}, muted: map[string]bool{}, status: engine.StatusFetchFail, err: errString("Work: 401 Unauthorized")}
		return sample_popover(src).Content()
	})
}

type errString string

func (e errString) Error() string { return string(e) }
