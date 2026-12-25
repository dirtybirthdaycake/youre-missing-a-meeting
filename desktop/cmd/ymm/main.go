package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
	// Windows ships no IANA zone database, so without the embedded copy every
	// TZID in a feed fails to resolve and meeting times silently fall back to UTC.
	_ "time/tzdata"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/assets"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/autostart"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/clockfmt"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/logfile"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/notify_text"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/singleinstance"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/supervisor"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/tray"
	uisettings "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/settings"
	uitheme "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

// version is set at build time by GoReleaser via -ldflags.
var version = "dev"

func main() {
	env_flag := flag.String("env", "", "path to .env file (default: auto-detect)")
	show_version := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *show_version {
		fmt.Println("ymm", version)
		return
	}

	// With "Reopen if closed" on, this process watches the app and starts
	// it again after a crash; the app runs as its child.
	if maybe_supervise(default_supervise_env(*env_flag)) {
		return
	}

	state_dir, err := config.StateDir()
	if err != nil {
		fail_startup(startup_failure{what: "find the settings folder", err: err}, nil)
	}
	if err = os.MkdirAll(state_dir, 0o700); err != nil {
		fail_startup(startup_failure{what: "create the settings folder", path: state_dir, err: err}, nil)
	}
	release, err := singleinstance.Acquire(state_dir)
	if errors.Is(err, singleinstance.ErrAlreadyRunning) {
		// Only the running copy writes ymm.log: a second copy that rotated
		// it would move or truncate the file under the running one.
		log.Print("another instance is already running; exiting")
		// A supervisor must not start this copy again and again.
		os.Exit(supervisor.ExitDoNotRestart)
	}
	log_path := setup_logging(state_dir)

	// release_lock is idempotent: it runs before an update relaunches the
	// app, and again on the way out.
	release_lock := func() {}
	switch {
	case err != nil:
		// A broken lock must not keep the app from starting.
		log.Printf("single-instance lock unavailable: %v", err)
	default:
		var once sync.Once
		release_lock = func() { once.Do(release) }
		defer release_lock()
	}

	env_path := *env_flag
	if env_path == "" {
		found, find_err := config.FindEnvFile()
		if find_err == nil {
			env_path = found
		}
	}

	var ef *config.EnvFile
	var cfg config.Settings

	if env_path != "" {
		raw_ef, loaded_cfg, load_err := config.LoadSettings(env_path)
		if load_err != nil {
			fail_startup(startup_failure{
				what: "read the settings file", path: env_path, err: load_err, log_path: log_path,
			}, release_lock)
		}
		ef = raw_ef
		cfg = loaded_cfg
	} else {
		ef = config.NewEnvFile()
		cfg = config.DefaultSettings()
	}

	// Times in the popover, notifications and webhook text follow this from
	// here on; on_save applies a change.
	clockfmt.Apply(cfg.TimeFormat)

	state, err := calendar.LoadState(state_dir)
	if err != nil {
		fail_startup(startup_failure{
			what: "read the reminder history", path: filepath.Join(state_dir, calendar.StateFileName),
			err: err, log_path: log_path,
		}, release_lock)
	}

	a := app.NewWithID(app_id)
	// Used for the settings window and as the picture in notifications.
	a.SetIcon(assets.IconNormal())
	a.Settings().SetTheme(uitheme.New())

	// The store owns the settings from here on: on_save replaces them and
	// on_mute changes them, and the tray, the updater and the engine restart
	// read them through it. cfg keeps the start-up values.
	store := new_settings_store(ef, cfg, env_path, state_dir)
	current_calendars := store.calendars

	var settings_win fyne.Window
	var tray_mgr *tray.Manager
	settings_nav := &uisettings.Navigator{}

	// Called from the engine goroutine; Fyne calls must go through fyne.Do.
	notify_fn := func(title, body string) {
		title, body = notify_text.Current(title, body)
		fyne.Do(func() {
			// A panic here would unwind the UI loop and kill the app.
			defer func() {
				if r := recover(); r != nil {
					log.Printf("desktop notification failed: %v", r)
				}
			}()
			a.SendNotification(&fyne.Notification{
				Title:   title,
				Content: body,
			})
		})
		if tray_mgr != nil {
			tray_mgr.SetAlerted()
		}
	}

	snooze_file := filepath.Join(state_dir, "snooze.json")
	// One engine for the life of the process: the tray keeps a pointer to it,
	// so settings changes restart it in place rather than replacing it.
	eng := engine.New(cfg, state, notify_fn, snooze_file)

	exec_path, exec_err := os.Executable()
	if exec_err == nil && cfg.StartAtLogin {
		// The app or its folder may have moved since the entry was written.
		switch changed, as_err := autostart.Refresh(exec_path); {
		case errors.Is(as_err, autostart.ErrTranslocated):
			log.Printf("autostart: not repointing login entry at %s: %v", exec_path, as_err)
		case as_err != nil:
			log.Printf("autostart: refresh login entry: %v", as_err)
		case changed:
			log.Printf("autostart: login entry now starts %s", exec_path)
		}
	}

	update_svc := updater.NewService(updater.Options{
		Current: version,
		Dir:     filepath.Join(state_dir, "updates"),
		AutoDownload: func() bool {
			latest := store.settings()
			return latest.AutoDownloadUpdates || latest.AutoInstallUpdates
		},
	})
	// What the last install left behind: a version to announce, or a
	// release whose install did not happen and must not be retried alone.
	notice_path := filepath.Join(state_dir, updater.NoticeFileName)
	notice := read_update_notice(notice_path, version)
	// A download left from an earlier run has been installed (this is the
	// new version) or abandoned; nothing reuses it, so free the space.
	if err := update_svc.RemoveLeftovers(); err != nil {
		log.Printf("updater: remove old download: %v", err)
	}
	update_ctx, stop_updates := context.WithCancel(context.Background())
	defer stop_updates()
	// pending_relaunch starts the new version after the app has quit.
	var pending_relaunch updater.RelaunchFunc
	updates := &update_controller{
		svc: update_svc,
		ctx: update_ctx,
		on_install: func(to string) {
			record_install(notice_path, version, to)
		},
		on_installed: func(relaunch updater.RelaunchFunc) {
			fyne.Do(func() {
				pending_relaunch = relaunch
				a.Quit()
			})
		},
	}

	// settings_open is true while the settings window is open: an update
	// does not install itself under the user's edits.
	var settings_open atomic.Bool
	auto := &auto_installer{
		enabled:  func() bool { return store.settings().AutoInstallUpdates },
		snapshot: update_svc.Snapshot,
		quiet: func() bool {
			return !settings_open.Load() && no_meeting_soon(eng.UpcomingMeetings(), eng.Now())
		},
		install: func(string) {
			go updates.install(func(to string) { notify_installing(a, to) })
		},
		after: func(d time.Duration, f func()) { time.AfterFunc(d, f) },
	}

	restart := &coalescer{delay: engine_restart_delay, run: func() {
		latest := store.settings()
		eng.Stop()
		// The engine takes the Timezone setting from latest; nothing
		// process-wide changes, so the UI goroutines can keep running.
		eng.UpdateSettings(latest)
		eng.Start()
		if tray_mgr != nil {
			tray_mgr.Update()
		}
	}}

	on_save := func(edited config.Settings) error {
		// The store keeps the current mute for each feed the edited settings
		// still list (mute is set from the tray popover, so the settings
		// window may hold a stale copy), validates, writes and installs.
		old_cfg, new_cfg, err := store.save(edited)
		if err != nil {
			return err
		}
		new_download := new_cfg.AutoDownloadUpdates || new_cfg.AutoInstallUpdates
		old_download := old_cfg.AutoDownloadUpdates || old_cfg.AutoInstallUpdates
		turned_on_download := new_download && !old_download
		if turned_on_download && update_svc.Snapshot().State == updater.StateAvailable {
			updates.Download()
		}
		// An update that downloaded while installing was off can go now.
		if new_cfg.AutoInstallUpdates && !old_cfg.AutoInstallUpdates {
			auto.consider(update_svc.Snapshot())
		}
		if exec_err == nil && new_cfg.StartAtLogin != old_cfg.StartAtLogin {
			if as_err := autostart.Set(new_cfg.StartAtLogin, exec_path); as_err != nil {
				log.Printf("autostart: %v", as_err)
			}
		}
		// Only restart the engine for settings it uses, and only once edits
		// settle: a restart refetches every feed, and autosave fires on each
		// pause in typing.
		// The time format needs no engine restart: alert text is formatted
		// as it goes out. Redraw the tray so the popover shows it now.
		if new_cfg.TimeFormat != old_cfg.TimeFormat {
			clockfmt.Apply(new_cfg.TimeFormat)
			if tray_mgr != nil {
				tray_mgr.Update()
			}
		}
		if engine_settings_changed(old_cfg, new_cfg) {
			restart.trigger()
		}
		return nil
	}

	on_settings := func() {
		settings_open.Store(true)
		if settings_win != nil {
			settings_win.Show()
			settings_win.RequestFocus()
			return
		}
		snapshot := store.settings()
		settings_win = uisettings.ShowWithExtras(a, snapshot, on_save, uisettings.Extras{
			IsMuted:   store.is_muted,
			Version:   version,
			Updates:   updates,
			Navigator: settings_nav,
			OnClosed: func() {
				settings_win = nil
				settings_open.Store(false)
			},
		})
	}

	// Muting from the popover takes effect at once and is written to the
	// settings file, without the engine restart a full save does. This runs
	// on the UI goroutine, so the write happens in the background.
	on_mute := func(idx int, muted bool) {
		eng.SetCalendarMuted(idx, muted)
		// A failed write is logged; the mute still takes effect now.
		if store.mute(idx, muted) {
			store.persist_in_background()
		}
	}

	tray_mgr = tray.New(a, eng, tray.Options{
		OnSettings: on_settings,
		Calendars:  current_calendars,
		OnMute:     on_mute,
		OnUpdate: func() {
			on_settings()
			settings_nav.ShowAbout()
		},
		OnUpdatedNotice: func() {
			// The click acknowledges the notice; the file goes off the UI
			// goroutine.
			go acknowledge_notice(notice_path, notice.updated)
		},
	})
	tray_mgr.StartPeriodicUpdate()

	if notice.updated != "" {
		tray_mgr.SetUpdatedNotice(notice.updated, notice.release_url)
		a.Lifecycle().SetOnStarted(func() { notify_updated(a, notice.updated) })
	}
	if notice.failed != "" {
		auto.skip_release(notice.failed)
	}

	// The tray shows a found update. A finished download installs itself
	// when "Install updates automatically" is on; otherwise the user is
	// asked to install it.
	status := &update_status{
		set_update:   tray_mgr.SetUpdate,
		auto_install: auto.consider,
		notify_ready: func(tag string) { notify_update_ready(a, tag) },
	}
	update_svc.Subscribe(status.on_snapshot)
	// Checks 15 s after start, then daily while the setting is on.
	go update_svc.Run(update_ctx, 15*time.Second, 24*time.Hour, func() bool {
		return store.settings().AutoCheckUpdates
	})

	// Start engine only if config is valid; otherwise prompt for settings.
	validation_errs := config.Validate(cfg)
	if len(validation_errs) == 0 {
		eng.Start()
	} else {
		log.Printf("ymm %s: config invalid, opening settings", version)
		on_settings()
	}

	a.Run()

	// A settings change still waiting out its delay must not start the
	// engine again once it has been stopped.
	restart.stop()
	eng.Stop()
	// A mute made just before quitting may still be on its way to disk.
	store.wait_for_writes()
	stop_updates()
	if pending_relaunch != nil {
		// The new version must be able to take the instance lock.
		release_lock()
		// The installer starts the new version itself; when it did not run
		// (declined UAC, a failed install), the current version is started
		// again so the user is not left with nothing (#188).
		if err := run_update_relaunch(pending_relaunch, relaunch_current); err != nil {
			log.Printf("restart the app after an update: %v", err)
		}
	}
}

// notify_updated tells the user the app restarted into version tag. It is
// sent at each start until they click the notice in the tray.
func notify_updated(a fyne.App, tag string) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("updated notification failed: %v", r)
		}
	}()
	a.SendNotification(&fyne.Notification{
		Title:   "Updated to " + tag,
		Content: "You're Missing a Meeting installed the update and restarted. Click the tray icon to see what's new.",
	})
}

// notify_installing tells the user that the app is about to restart to
// install an update on its own.
func notify_installing(a fyne.App, tag string) {
	fyne.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("installing notification failed: %v", r)
			}
		}()
		a.SendNotification(&fyne.Notification{
			Title:   "Installing update " + tag,
			Content: "You're Missing a Meeting will restart in a moment.",
		})
	})
}

// notify_update_ready asks the user to install a downloaded update.
func notify_update_ready(a fyne.App, tag string) {
	fyne.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("update notification failed: %v", r)
			}
		}()
		a.SendNotification(&fyne.Notification{
			Title:   "Update ready to install",
			Content: "Version " + tag + " has downloaded. Open Settings, then About, to install it.",
		})
	})
}

// update_controller runs the update service for the settings window: each
// action runs in the background and reports through the service.
type update_controller struct {
	svc *updater.Service
	ctx context.Context
	// on_install is told the release about to be installed, before the
	// app quits for it.
	on_install func(to string)
	// on_installed quits the app; relaunch then starts the new version.
	on_installed func(relaunch updater.RelaunchFunc)
}

func (u *update_controller) Snapshot() updater.Snapshot { return u.svc.Snapshot() }

func (u *update_controller) Subscribe(f func(updater.Snapshot)) func() {
	return u.svc.Subscribe(f)
}

func (u *update_controller) Check() { go u.svc.Check(u.ctx) }

func (u *update_controller) Download() { go u.svc.Download(u.ctx) }

func (u *update_controller) Install() { go u.install(nil) }

// install puts the ready update in place and quits the app for it.
// announce, when not nil, is told the release once the install is under
// way: an install that fails at once (the file changed on disk) must not
// tell the user the app is about to restart.
func (u *update_controller) install(announce func(to string)) {
	to := u.svc.Snapshot().Latest
	relaunch, err := u.svc.Install()
	if err != nil {
		log.Printf("install update: %v", err)
		return
	}
	if u.on_install != nil {
		u.on_install(to)
	}
	if announce != nil {
		announce(to)
	}
	u.on_installed(relaunch)
}

// setup_logging mirrors the log to ymm.log in the state directory. The
// Windows release is a GUI-subsystem binary with no console, so without a
// file there is nowhere to look when something goes wrong. The file is
// rotated to ymm.log.old whenever it passes 1 MB, including mid-run, since
// the tray app can run for weeks between launches.
//
// It returns the log's path, or "" when the file cannot be opened.
func setup_logging(state_dir string) string {
	const max_log_bytes = 1 << 20
	path := filepath.Join(state_dir, "ymm.log")
	f, err := logfile.Open(path, max_log_bytes)
	if err != nil {
		return ""
	}
	// File first: io.MultiWriter stops at the first failing writer, and
	// stderr is not writable in a GUI-subsystem process.
	log.SetOutput(io.MultiWriter(f, os.Stderr))
	return path
}

// keep_mute returns cals with each calendar's Muted flag taken from the
// calendar with the same feed URL in current, when there is one. The copy
// leaves the caller's slice untouched.
func keep_mute(cals, current []config.CalendarConfig) []config.CalendarConfig {
	muted := map[string]bool{}
	for _, c := range current {
		muted[c.URL] = c.Muted
	}
	out := append([]config.CalendarConfig(nil), cals...)
	for i := range out {
		if m, ok := muted[out[i].URL]; ok {
			out[i].Muted = m
		}
	}
	return out
}
