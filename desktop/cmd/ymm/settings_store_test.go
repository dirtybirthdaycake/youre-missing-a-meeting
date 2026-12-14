package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// store_env is the settings file the tests start from: two feeds, neither
// muted.
const store_env = "OUTLOOK_ALERTS_CALENDAR_URL=https://a.example.com/a.ics\n" +
	"OUTLOOK_ALERTS_CALENDAR_NAME=Work\n" +
	"OUTLOOK_ALERTS_CALENDAR_2_URL=https://b.example.com/b.ics\n" +
	"OUTLOOK_ALERTS_CALENDAR_2_NAME=Home\n"

const (
	work_url = "https://a.example.com/a.ics"
	home_url = "https://b.example.com/b.ics"
)

// new_test_store writes store_env to a temp folder and returns a store on
// it, as main builds one when a .env is found at start-up.
func new_test_store(t *testing.T) *settings_store {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte(store_env), 0o600); err != nil {
		t.Fatal(err)
	}
	ef, cfg, err := config.LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	return new_settings_store(ef, cfg, path, dir)
}

// edited_settings is what the settings window hands to on_save after an
// edit: a copy of the current settings with Work renamed and the late
// window changed.
func edited_settings(st *settings_store) config.Settings {
	edited := st.settings()
	edited.Calendars = append([]config.CalendarConfig(nil), edited.Calendars...)
	edited.Calendars[0].Name = "Office"
	edited.LateWindowMinutes = 20
	return edited
}

// on_disk reloads the settings file.
func on_disk(t *testing.T, path string) config.Settings {
	t.Helper()
	_, cfg, err := config.LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// muted_flags lists the calendars' Muted flags, for messages and checks.
func muted_flags(cals []config.CalendarConfig) []bool {
	out := make([]bool, len(cals))
	for i, c := range cals {
		out[i] = c.Muted
	}
	return out
}

// want_both fails when s is not the state the interleavings must end in:
// the edit (Work renamed to Office, late window 20) and the mute (Work
// muted, Home not) are both present.
func want_both(t *testing.T, where string, s config.Settings) {
	t.Helper()
	if len(s.Calendars) != 2 {
		t.Fatalf("%s: %d calendars, want 2: %+v", where, len(s.Calendars), s.Calendars)
	}
	if s.Calendars[0].Name != "Office" || s.LateWindowMinutes != 20 {
		t.Errorf("%s: name %q, late window %d; want the edit (Office, 20)", where,
			s.Calendars[0].Name, s.LateWindowMinutes)
	}
	if got := muted_flags(s.Calendars); !got[0] || got[1] {
		t.Errorf("%s: muted %v; want the mute kept ([true false])", where, got)
	}
}

// stall_first_write makes the store's next write block inside the write,
// after the settings have been applied to ef as config.SaveSettings does
// before it touches the disk, until release is called. entered is closed
// once that write is in progress.
func stall_first_write(t *testing.T, st *settings_store) (entered <-chan struct{}, release func()) {
	t.Helper()
	in_write := make(chan struct{})
	gate := make(chan struct{})
	var first atomic.Bool
	first.Store(true)
	st.write = func(ef *config.EnvFile, s config.Settings, path string) error {
		if first.Swap(false) {
			_ = config.SaveSettingsToWriter(ef, s, io.Discard)
			close(in_write)
			<-gate
		}
		return config.SaveSettings(ef, s, path)
	}
	return in_write, func() { close(gate) }
}

// watch_torn_settings reads settings in a loop until stop is called; count
// reports how many snapshots mixed the edit with the settings it replaces,
// i.e. a reader seeing a half-installed save.
func watch_torn_settings(st *settings_store) (count func() int32, stop func()) {
	var torn atomic.Int32
	stop_ch, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop_ch:
				return
			default:
			}
			s := st.settings()
			if len(s.Calendars) > 0 && (s.Calendars[0].Name == "Office") != (s.LateWindowMinutes == 20) {
				torn.Add(1)
			}
		}
	}()
	var once sync.Once
	return torn.Load, func() { once.Do(func() { close(stop_ch); <-stopped }) }
}

// await fails the test when nothing arrives on ch within a few seconds,
// instead of hanging the whole package.
func await[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		var zero T
		return zero
	}
}

// A mute from the tray while an autosave is writing must neither race with
// it nor be lost: both end up on disk and in memory (#201).
func TestSettingsStore_MuteDuringSlowSaveKeepsBoth(t *testing.T) {
	st := new_test_store(t)
	torn, stop := watch_torn_settings(st)
	defer stop()
	edited := edited_settings(st)
	entered, release := stall_first_write(t, st)

	save_done := make(chan error, 1)
	go func() {
		_, _, err := st.save(edited)
		save_done <- err
	}()
	await(t, entered, "the save to start writing")

	mute_requested := make(chan struct{})
	mute_done := make(chan error, 1)
	go func() {
		close(mute_requested)
		mute_done <- st.set_mute(0, true)
	}()
	await(t, mute_requested, "the mute to be requested")
	release()

	if err := await(t, save_done, "the save"); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := await(t, mute_done, "the mute"); err != nil {
		t.Fatalf("set_mute: %v", err)
	}
	stop()
	want_both(t, "on disk", on_disk(t, st.path))
	want_both(t, "in memory", st.settings())
	if !st.is_muted(work_url) {
		t.Error("is_muted is false after a mute that was saved")
	}
	if n := torn(); n != 0 {
		t.Errorf("%d readings mixed the edit with the settings it replaces", n)
	}
}

// The other order: a save that starts while a mute's write is in flight
// must not be undone on disk by that write, which still holds the old
// settings (#201).
func TestSettingsStore_SaveDuringSlowMuteKeepsEdit(t *testing.T) {
	st := new_test_store(t)
	torn, stop := watch_torn_settings(st)
	defer stop()
	edited := edited_settings(st) // the window's copy, taken before the mute
	entered, release := stall_first_write(t, st)

	mute_done := make(chan error, 1)
	go func() { mute_done <- st.set_mute(0, true) }()
	await(t, entered, "the mute's write to start")

	save_requested := make(chan struct{})
	save_done := make(chan error, 1)
	go func() {
		close(save_requested)
		_, _, err := st.save(edited)
		save_done <- err
	}()
	await(t, save_requested, "the save to be requested")
	time.Sleep(50 * time.Millisecond) // let the save queue behind the write
	release()

	if err := await(t, mute_done, "the mute's write"); err != nil {
		t.Fatalf("set_mute: %v", err)
	}
	if err := await(t, save_done, "the save"); err != nil {
		t.Fatalf("save: %v", err)
	}
	stop()
	want_both(t, "on disk", on_disk(t, st.path))
	want_both(t, "in memory", st.settings())
	if n := torn(); n != 0 {
		t.Errorf("%d readings mixed the edit with the settings it replaces", n)
	}
}

// save hands back the settings before and after: on_save compares them to
// decide on the autostart entry, a download and an engine restart.
func TestSettingsStore_SaveReturnsBeforeAndAfter(t *testing.T) {
	st := new_test_store(t)
	old_cfg, new_cfg, err := st.save(edited_settings(st))
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if old_cfg.Calendars[0].Name != "Work" || old_cfg.LateWindowMinutes != 10 {
		t.Errorf("before = %q, late window %d; want Work, 10", old_cfg.Calendars[0].Name, old_cfg.LateWindowMinutes)
	}
	if new_cfg.Calendars[0].Name != "Office" || new_cfg.LateWindowMinutes != 20 {
		t.Errorf("after = %q, late window %d; want Office, 20", new_cfg.Calendars[0].Name, new_cfg.LateWindowMinutes)
	}
	if got := st.settings(); !reflect.DeepEqual(got, new_cfg) {
		t.Errorf("installed %+v, want the returned settings %+v", got, new_cfg)
	}
}

// A save that cannot be written installs nothing and returns the error.
func TestSettingsStore_FailedSaveInstallsNothing(t *testing.T) {
	st := new_test_store(t)
	before_disk := on_disk(t, st.path)
	disk_full := errors.New("disk full")
	st.write = func(*config.EnvFile, config.Settings, string) error { return disk_full }

	_, _, err := st.save(edited_settings(st))
	if !errors.Is(err, disk_full) || !strings.Contains(err.Error(), "could not write "+st.path) {
		t.Errorf("err = %v, want the write error under \"could not write %s\"", err, st.path)
	}
	if got := st.settings(); got.Calendars[0].Name != "Work" || got.LateWindowMinutes != 10 {
		t.Errorf("a failed save was installed: name %q, late window %d", got.Calendars[0].Name, got.LateWindowMinutes)
	}
	if got := on_disk(t, st.path); !reflect.DeepEqual(got, before_disk) {
		t.Errorf("the file changed: name %q", got.Calendars[0].Name)
	}
}

// The engine is muted before the store is told, so a mute whose write fails
// still holds in memory; the next save writes it.
func TestSettingsStore_FailedMuteWriteKeepsMuteInMemory(t *testing.T) {
	st := new_test_store(t)
	before_disk := on_disk(t, st.path)
	disk_full := errors.New("disk full")
	st.write = func(*config.EnvFile, config.Settings, string) error { return disk_full }

	if err := st.set_mute(0, true); !errors.Is(err, disk_full) {
		t.Fatalf("set_mute: err = %v, want the write error", err)
	}
	if !st.is_muted(work_url) {
		t.Error("the mute was dropped although the engine is already muted")
	}
	if got := on_disk(t, st.path); !reflect.DeepEqual(got, before_disk) {
		t.Errorf("the file changed: muted %v", muted_flags(got.Calendars))
	}

	st.write = config.SaveSettings
	if _, _, err := st.save(st.settings()); err != nil {
		t.Fatalf("save after a failed mute write: %v", err)
	}
	if got := muted_flags(on_disk(t, st.path).Calendars); !got[0] || got[1] {
		t.Errorf("the next save left muted %v on disk, want [true false]", got)
	}
}

// An index the tray should never give writes nothing.
func TestSettingsStore_MuteOutOfRangeWritesNothing(t *testing.T) {
	st := new_test_store(t)
	writes := 0
	st.write = func(ef *config.EnvFile, s config.Settings, path string) error {
		writes++
		return config.SaveSettings(ef, s, path)
	}
	for _, idx := range []int{-1, 2} {
		if err := st.set_mute(idx, true); err != nil {
			t.Errorf("set_mute(%d): %v", idx, err)
		}
	}
	if writes != 0 {
		t.Errorf("%d writes for an out-of-range calendar", writes)
	}
	if got := muted_flags(st.settings().Calendars); got[0] || got[1] {
		t.Errorf("muted %v after an out-of-range index, want [false false]", got)
	}
}

// With no .env at start-up the first save creates <state_dir>/.env, and a
// following mute writes that same file.
func TestSettingsStore_FirstWritePicksTheStateDirEnv(t *testing.T) {
	dir := t.TempDir()
	st := new_settings_store(config.NewEnvFile(), config.DefaultSettings(), "", dir)
	var paths []string
	st.write = func(ef *config.EnvFile, s config.Settings, path string) error {
		paths = append(paths, path)
		return config.SaveSettings(ef, s, path)
	}
	cfg := config.DefaultSettings()
	cfg.Calendars = []config.CalendarConfig{{URL: work_url, ReminderMinutes: []int{5}}}

	if _, _, err := st.save(cfg); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if err := st.set_mute(0, true); err != nil {
		t.Fatalf("mute: %v", err)
	}
	want := filepath.Join(dir, ".env")
	if len(paths) != 2 || paths[0] != want || paths[1] != want {
		t.Fatalf("written to %v, want %s twice", paths, want)
	}
	if got := muted_flags(on_disk(t, want).Calendars); len(got) != 1 || !got[0] {
		t.Errorf("on disk: muted %v, want the one calendar muted", got)
	}
}

// Invalid settings never reach the file.
func TestSettingsStore_InvalidSettingsAreNotSaved(t *testing.T) {
	st := new_test_store(t)
	before := st.settings()
	written := false
	st.write = func(*config.EnvFile, config.Settings, string) error {
		written = true
		return nil
	}
	edited := edited_settings(st)
	edited.Calendars = nil // every calendar removed

	if _, _, err := st.save(edited); err == nil || !strings.Contains(err.Error(), "at least one calendar URL is required") {
		t.Errorf("err = %v, want the validation problem", err)
	}
	if written {
		t.Error("invalid settings were written")
	}
	if got := st.settings(); !reflect.DeepEqual(got, before) {
		t.Errorf("invalid settings were installed: %+v", got.Calendars)
	}
}

// The settings window holds a copy from when it was opened: saving it must
// keep a mute made from the tray since. The engine holds the calendar slice
// from the last restart, which a mute must leave alone.
func TestSettingsStore_StaleWindowCopyKeepsTrayMute(t *testing.T) {
	st := new_test_store(t)
	window := st.settings()           // what ShowWithExtras was given
	engine := st.settings().Calendars // what UpdateSettings was given
	if err := st.set_mute(0, true); err != nil {
		t.Fatalf("set_mute: %v", err)
	}
	if engine[0].Muted {
		t.Error("the slice the engine holds was changed in place")
	}
	if !st.is_muted(work_url) || st.is_muted(home_url) {
		t.Errorf("is_muted: work %v, home %v; want true, false", st.is_muted(work_url), st.is_muted(home_url))
	}
	if st.is_muted("https://nowhere.example.com/x.ics") {
		t.Error("is_muted is true for a feed that is not configured")
	}

	if _, _, err := st.save(window); err != nil {
		t.Fatalf("save: %v", err)
	}
	if got := muted_flags(st.settings().Calendars); !got[0] || got[1] {
		t.Errorf("after saving the stale copy: muted %v in memory, want [true false]", got)
	}
	if got := muted_flags(on_disk(t, st.path).Calendars); !got[0] || got[1] {
		t.Errorf("after saving the stale copy: muted %v on disk, want [true false]", got)
	}
}

// The tray may keep or change what calendars() returns: it is a copy.
func TestSettingsStore_CalendarsReturnsACopy(t *testing.T) {
	st := new_test_store(t)
	got := st.calendars()
	if len(got) != 2 {
		t.Fatalf("calendars = %+v", got)
	}
	got[0].Muted = true
	got[0].Name = "changed"
	if c := st.settings().Calendars[0]; c.Muted || c.Name != "Work" {
		t.Errorf("a change to the copy reached the store: %+v", c)
	}
}

// Reading or muting must not wait for a write in progress: the popover
// reads the calendars every second and the Calendars pane asks whether a
// feed is muted on every keystroke, both on the UI goroutine, while an
// autosave can be syncing the file to a slow disk.
func TestSettingsStore_ReadsDoNotWaitForAWrite(t *testing.T) {
	for _, writer := range []string{"save", "persist"} {
		t.Run(writer, func(t *testing.T) {
			st := new_test_store(t)
			edited := edited_settings(st)
			entered, release := stall_first_write(t, st)
			write_done := make(chan error, 1)
			go func() {
				if writer == "save" {
					_, _, err := st.save(edited)
					write_done <- err
					return
				}
				write_done <- st.persist()
			}()
			await(t, entered, "the write to start")

			reads_done := make(chan struct{})
			go func() {
				defer close(reads_done)
				_ = st.settings()
				_ = st.calendars()
				_ = st.is_muted(work_url)
				_ = st.mute(1, true)
			}()
			select {
			case <-reads_done:
			case <-time.After(2 * time.Second):
				release()
				t.Fatal("reading the settings waited for the write to finish")
			}
			release()
			if err := await(t, write_done, "the write"); err != nil {
				t.Fatalf("write: %v", err)
			}
			// The mute made during the write is installed with it.
			if got := muted_flags(st.settings().Calendars); !got[1] {
				t.Errorf("muted %v after a mute during the write, want Home muted", got)
			}
		})
	}
}

// A mute from the popover is installed at once and written in the
// background; wait_for_writes returns once it is on disk.
func TestSettingsStore_PersistInBackground(t *testing.T) {
	st := new_test_store(t)
	entered, release := stall_first_write(t, st)
	if !st.mute(0, true) {
		t.Fatal("mute(0) reported no change")
	}
	st.persist_in_background()
	await(t, entered, "the background write to start")
	if !st.is_muted(work_url) {
		t.Error("the mute is not installed while its write runs")
	}
	waited := make(chan struct{})
	go func() {
		st.wait_for_writes()
		close(waited)
	}()
	select {
	case <-waited:
		t.Fatal("wait_for_writes returned before the write finished")
	case <-time.After(50 * time.Millisecond):
	}
	release()
	await(t, waited, "wait_for_writes")
	if got := muted_flags(on_disk(t, st.path).Calendars); !got[0] || got[1] {
		t.Errorf("on disk: muted %v, want [true false]", got)
	}
	if st.mute(5, true) {
		t.Error("mute reported a change for an out-of-range calendar")
	}
}
