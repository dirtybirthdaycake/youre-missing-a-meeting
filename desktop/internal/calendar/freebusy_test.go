package calendar

import (
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// The freebusy_*.ics samples are hand-built copies of the formats Outlook
// ("Can view when I'm busy") and Google (free/busy sharing) publish, plus a
// feed that leaves SUMMARY and some UIDs out entirely.

func parse_sample(t *testing.T, name string) []Meeting {
	t.Helper()
	meetings, err := Parse(loadTestdata(t, name), 0)
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	return meetings
}

func TestIsFreeBusyOnly_Samples(t *testing.T) {
	cases := map[string]bool{
		"freebusy_outlook.ics":    true,
		"freebusy_google.ics":     true,
		"freebusy_no_summary.ics": true,
		"basic.ics":               false,
		"freebusy.ics":            false, // a titled "Focus Time" event marked free
	}
	for name, want := range cases {
		if got := IsFreeBusyOnly(parse_sample(t, name)); got != want {
			t.Errorf("IsFreeBusyOnly(%s) = %v, want %v", name, got, want)
		}
	}
}

func TestIsFreeBusyOnly_EmptyCalendar(t *testing.T) {
	if IsFreeBusyOnly(nil) {
		t.Error("an empty calendar must not be detected as free/busy-only")
	}
}

func TestIsFreeBusyOnly_OneRealMeetingSpoilsDetection(t *testing.T) {
	data := string(loadTestdata(t, "freebusy_google.ics"))
	data = strings.Replace(data, "SUMMARY:Busy", "SUMMARY:Design review", 1)
	meetings, err := Parse([]byte(data), 0)
	if err != nil {
		t.Fatal(err)
	}
	if IsFreeBusyOnly(meetings) {
		t.Error("a feed with one titled meeting is not free/busy-only")
	}
}

func TestApplyFreeBusy_OutlookSample(t *testing.T) {
	cal := config.CalendarConfig{Name: "Work"}
	got := ApplyFreeBusy(parse_sample(t, "freebusy_outlook.ics"), cal, 0)

	// Away and working-elsewhere blocks are dropped by default.
	want := []string{"Busy block on Work", "Busy block on Work", "Tentative block on Work", "Free block on Work"}
	if len(got) != len(want) {
		t.Fatalf("got %d blocks, want %d: %+v", len(got), len(want), got)
	}
	for i, m := range got {
		if m.Summary != want[i] {
			t.Errorf("block %d Summary = %q, want %q", i, m.Summary, want[i])
		}
		if !m.IsFreeBusy {
			t.Errorf("block %d not marked IsFreeBusy", i)
		}
		if !strings.HasPrefix(m.UID, "freebusy-0-") {
			t.Errorf("block %d UID = %q, want calendar+start+end identity", i, m.UID)
		}
	}
	// Adjacent blocks stay separate.
	if !got[0].End.Equal(got[1].Start) || got[0].Key() == got[1].Key() {
		t.Error("back-to-back blocks must stay separate meetings")
	}
}

func TestApplyFreeBusy_IncludeAway(t *testing.T) {
	cal := config.CalendarConfig{Name: "Work", IncludeAway: true}
	got := ApplyFreeBusy(parse_sample(t, "freebusy_outlook.ics"), cal, 0)
	var names []string
	for _, m := range got {
		names = append(names, m.Summary)
	}
	joined := strings.Join(names, "|")
	if !strings.Contains(joined, "Out of office block on Work") || !strings.Contains(joined, "Working elsewhere block on Work") {
		t.Errorf("IncludeAway should keep away blocks, got %v", names)
	}
}

func TestApplyFreeBusy_Modes(t *testing.T) {
	basic := parse_sample(t, "basic.ics")
	fb := parse_sample(t, "freebusy_google.ics")

	if got := ApplyFreeBusy(basic, config.CalendarConfig{}, 0); got[0].IsFreeBusy {
		t.Error("auto must leave a full feed alone")
	}
	if got := ApplyFreeBusy(basic, config.CalendarConfig{FreeBusy: config.FreeBusyOn}, 0); !got[0].IsFreeBusy {
		t.Error("on must force free/busy handling")
	}
	if got := ApplyFreeBusy(fb, config.CalendarConfig{FreeBusy: config.FreeBusyOff}, 0); got[0].IsFreeBusy {
		t.Error("off must disable detection")
	}
}

func TestApplyFreeBusy_UnnamedCalendar(t *testing.T) {
	got := ApplyFreeBusy(parse_sample(t, "freebusy_google.ics"), config.CalendarConfig{}, 1)
	if got[0].Summary != "Busy block on Calendar 2" {
		t.Errorf("Summary = %q, want %q", got[0].Summary, "Busy block on Calendar 2")
	}
}

func TestApplyFreeBusy_NoSummaryFeed(t *testing.T) {
	got := ApplyFreeBusy(parse_sample(t, "freebusy_no_summary.ics"), config.CalendarConfig{Name: "Work"}, 0)
	if len(got) != 3 {
		t.Fatalf("got %d blocks, want 3", len(got))
	}
	keys := map[string]bool{}
	for _, m := range got {
		if m.Summary == "" {
			t.Error("a block must never have an empty title")
		}
		keys[m.Key()] = true
	}
	if len(keys) != 3 {
		t.Errorf("blocks without UIDs must still have distinct keys, got %v", keys)
	}
}

// A feed that regenerates UIDs on every publish must not look like new
// meetings, or reminders would repeat.
func TestApplyFreeBusy_IdentitySurvivesUIDChurn(t *testing.T) {
	data := loadTestdata(t, "freebusy_google.ics")
	first, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	churned := strings.ReplaceAll(string(data), "@google.com", "-republished@google.com")
	second, err := Parse([]byte(churned), 0)
	if err != nil {
		t.Fatal(err)
	}
	a := ApplyFreeBusy(first, config.CalendarConfig{}, 0)
	b := ApplyFreeBusy(second, config.CalendarConfig{}, 0)
	for i := range a {
		if a[i].Key() != b[i].Key() {
			t.Errorf("block %d key changed with its UID: %q vs %q", i, a[i].Key(), b[i].Key())
		}
	}
}

func local_block(weekday_offset, hour, minute, length_min int) Meeting {
	// 2026-12-06 is a Sunday.
	start := time.Date(2026, time.December, 6+weekday_offset, hour, minute, 0, 0, time.Local)
	return Meeting{Start: start, End: start.Add(time.Duration(length_min) * time.Minute), is_placeholder: true}
}

func TestApplyFreeBusy_LabelRules(t *testing.T) {
	cal := config.CalendarConfig{
		Name:     "Work",
		FreeBusy: config.FreeBusyOn,
		Labels: []config.LabelRule{
			{Weekday: time.Tuesday, Hour: 10, Minute: 0, DurationMinutes: 60, Label: "Sprint planning"},
			{Weekday: time.Monday, Hour: 9, Minute: 30, Label: "Standup"},
		},
	}
	meetings := []Meeting{
		local_block(2, 10, 0, 60), // Tue 10:00, 60 min: matches
		local_block(2, 10, 0, 30), // Tue 10:00, 30 min: wrong length
		local_block(1, 9, 30, 15), // Mon 09:30, any length: matches
		local_block(3, 10, 0, 60), // Wed: wrong day
	}
	want := []string{"Sprint planning", "Busy block on Work", "Standup", "Busy block on Work"}
	got := ApplyFreeBusy(meetings, cal, 0)
	for i := range want {
		if got[i].Summary != want[i] {
			t.Errorf("block %d = %q, want %q", i, got[i].Summary, want[i])
		}
	}
}

func TestReminder_FreeBusyWording(t *testing.T) {
	m := local_block(2, 10, 0, 30)
	m.IsFreeBusy = true
	m.Summary = "Busy block on Work"
	r := Reminder{Meeting: m, MinutesBefore: 5}

	if got := r.Title(m.Start.Add(-5 * time.Minute)); got != "Busy block on Work starts in 5 min" {
		t.Errorf("Title = %q", got)
	}
	if got := r.Title(m.Start); got != "Busy block on Work starting now" {
		t.Errorf("Title at start = %q", got)
	}
	if got := r.Title(m.Start.Add(3 * time.Minute)); got != "Busy block on Work started 3 min ago" {
		t.Errorf("Title after start = %q", got)
	}
	if got := r.Body(); got != "10:00 AM–10:30 AM, 30 min" {
		t.Errorf("Body = %q", got)
	}

	plain := Reminder{Meeting: Meeting{Summary: "Standup", Start: m.Start, End: m.End}}
	if plain.Body() != "Standup" || !strings.HasPrefix(plain.Title(m.Start.Add(-5*time.Minute)), "Meeting in") {
		t.Error("full-feed reminders must keep their wording")
	}
}

func TestFormatLength(t *testing.T) {
	cases := map[time.Duration]string{
		30 * time.Minute: "30 min",
		time.Hour:        "1 h",
		90 * time.Minute: "1 h 30 min",
	}
	for d, want := range cases {
		if got := format_length(d); got != want {
			t.Errorf("format_length(%v) = %q, want %q", d, got, want)
		}
	}
}

func fb_settings(cal config.CalendarConfig) config.Settings {
	cal.ReminderMinutes = []int{5}
	return config.Settings{LateWindowMinutes: 2, Calendars: []config.CalendarConfig{cal}}
}

func never_sent(string, int) bool { return false }

func TestPendingReminders_BackToBack(t *testing.T) {
	first := local_block(2, 10, 0, 30)
	second := local_block(2, 10, 30, 30)
	blocks := ApplyFreeBusy([]Meeting{first, second}, config.CalendarConfig{FreeBusy: config.FreeBusyOn}, 0)
	// At 10:28 the second block's 5-minute reminder is due; the first block
	// is under way and past its late window, so it has nothing due.
	now := second.Start.Add(-2 * time.Minute)

	all := PendingReminders(blocks, now, fb_settings(config.CalendarConfig{}), never_sent)
	if len(all) != 1 || !all[0].Meeting.Start.Equal(second.Start) {
		t.Fatalf("without the option the second block is reminded, got %d reminders", len(all))
	}

	only_first := PendingReminders(blocks, now, fb_settings(config.CalendarConfig{FirstOfBackToBack: true}), never_sent)
	if len(only_first) != 0 {
		t.Errorf("FirstOfBackToBack should silence a block that follows another, got %d", len(only_first))
	}
}

func TestPendingReminders_BackToBackAfterSkippedBlock(t *testing.T) {
	free := local_block(2, 10, 0, 30)
	free.ShowAs = ShowAsFree
	busy := local_block(2, 10, 30, 30)
	blocks := ApplyFreeBusy([]Meeting{free, busy}, config.CalendarConfig{FreeBusy: config.FreeBusyOn}, 0)
	now := busy.Start.Add(-2 * time.Minute)

	settings := fb_settings(config.CalendarConfig{FirstOfBackToBack: true, SkipFree: true})
	got := PendingReminders(blocks, now, settings, never_sent)
	if len(got) != 1 {
		t.Errorf("a block after a skipped free block is the first remindable one, got %d reminders", len(got))
	}
}

func TestPendingReminders_FreeBlocksFollowSkipFree(t *testing.T) {
	free := local_block(2, 10, 0, 30)
	free.ShowAs = ShowAsFree
	blocks := ApplyFreeBusy([]Meeting{free}, config.CalendarConfig{FreeBusy: config.FreeBusyOn}, 0)
	now := free.Start.Add(-2 * time.Minute)
	if got := PendingReminders(blocks, now, fb_settings(config.CalendarConfig{SkipFree: true}), never_sent); len(got) != 0 {
		t.Error("SKIP_FREE must apply to free blocks")
	}
	if got := PendingReminders(blocks, now, fb_settings(config.CalendarConfig{}), never_sent); len(got) != 1 {
		t.Error("free blocks are reminded when SKIP_FREE is off")
	}
}
