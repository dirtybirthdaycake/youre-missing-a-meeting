package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
	// Windows ships no IANA zone database, so without the embedded copy every
	// TZID in a feed fails to resolve and meeting times silently fall back to UTC.
	_ "time/tzdata"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/assets"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/autostart"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/singleinstance"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/tray"
	uisettings "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/settings"
	uitheme "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

// version is set at build time by GoReleaser via -ldflags.
var version = "dev"

// system_local is the OS time zone, kept so the Timezone setting can be cleared.
var system_local = time.Local

func main() {
	env_flag := flag.String("env", "", "path to .env file (default: auto-detect)")
	show_version := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *show_version {
		fmt.Println("ymm", version)
		return
	}

	state_dir, err := config.StateDir()
	if err != nil {
		log.Fatalf("state dir: %v", err)
	}
	if err = os.MkdirAll(state_dir, 0o700); err != nil {
		log.Fatalf("mkdir state dir: %v", err)
	}
	setup_logging(state_dir)

	release, err := singleinstance.Acquire(state_dir)
	switch {
	case errors.Is(err, singleinstance.ErrAlreadyRunning):
		log.Print("another instance is already running; exiting")
		os.Exit(1)
	case err != nil:
		// A broken lock must not keep the app from starting.
		log.Printf("single-instance lock unavailable: %v", err)
	default:
		defer release()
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
			log.Fatalf("load settings from %s: %v", env_path, load_err)
		}
		ef = raw_ef
		cfg = loaded_cfg
	} else {
		ef = config.NewEnvFile()
		cfg = config.DefaultSettings()
	}
	apply_timezone(cfg.Timezone)

	state, err := calendar.LoadState(state_dir)
	if err != nil {
		log.Fatalf("load state: %v", err)
	}

	a := app.NewWithID("com.dirtybirthdaycake.ymm")
	// Used for the settings window and as the picture in notifications.
	a.SetIcon(assets.IconNormal())
	a.Settings().SetTheme(uitheme.New())

	// cfg is replaced by on_save and changed by on_mute; the tray reads it.
	var cfg_mu sync.Mutex
	current_calendars := func() []config.CalendarConfig {
		cfg_mu.Lock()
		defer cfg_mu.Unlock()
		return append([]config.CalendarConfig(nil), cfg.Calendars...)
	}

	var settings_win fyne.Window
	var tray_mgr *tray.Manager

	// Called from the engine goroutine; Fyne calls must go through fyne.Do.
	notify_fn := func(title, body string) {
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

	on_save := func(new_cfg config.Settings) error {
		// Mute is set from the tray popover, so the settings window may hold
		// a stale copy: keep the current mute for each feed it still lists.
		cfg_mu.Lock()
		new_cfg.Calendars = keep_mute(new_cfg.Calendars, cfg.Calendars)
		cfg_mu.Unlock()
		if errs := config.Validate(new_cfg); len(errs) > 0 {
			return errors.Join(errs...)
		}
		if env_path == "" {
			env_path = filepath.Join(state_dir, ".env")
		}
		if save_err := config.SaveSettings(ef, new_cfg, env_path); save_err != nil {
			log.Printf("save settings: %v", save_err)
			return fmt.Errorf("could not write %s: %w", env_path, save_err)
		}
		if exec_err == nil {
			if as_err := autostart.Set(new_cfg.StartAtLogin, exec_path); as_err != nil {
				log.Printf("autostart: %v", as_err)
			}
		}
		cfg_mu.Lock()
		cfg = new_cfg
		cfg_mu.Unlock()
		eng.Stop()
		apply_timezone(new_cfg.Timezone)
		eng.UpdateSettings(new_cfg)
		eng.Start()
		if tray_mgr != nil {
			tray_mgr.Update()
		}
		return nil
	}

	on_settings := func() {
		if settings_win != nil {
			settings_win.Show()
			settings_win.RequestFocus()
			return
		}
		cfg_mu.Lock()
		snapshot := cfg
		cfg_mu.Unlock()
		settings_win = uisettings.ShowWithExtras(a, snapshot, on_save, uisettings.Extras{
			IsMuted: func(feed_url string) bool {
				cfg_mu.Lock()
				defer cfg_mu.Unlock()
				for _, c := range cfg.Calendars {
					if c.URL == feed_url {
						return c.Muted
					}
				}
				return false
			},
			Version: version,
		})
		settings_win.SetOnClosed(func() { settings_win = nil })
	}

	// Muting from the popover takes effect at once and is written to the
	// settings file, without the engine restart a full save does.
	on_mute := func(idx int, muted bool) {
		eng.SetCalendarMuted(idx, muted)
		cfg_mu.Lock()
		if idx < 0 || idx >= len(cfg.Calendars) {
			cfg_mu.Unlock()
			return
		}
		// Copy before writing: the engine's settings share the old slice.
		cals := append([]config.CalendarConfig(nil), cfg.Calendars...)
		cals[idx].Muted = muted
		cfg.Calendars = cals
		snapshot := cfg
		cfg_mu.Unlock()
		if env_path == "" {
			env_path = filepath.Join(state_dir, ".env")
		}
		if err := config.SaveSettings(ef, snapshot, env_path); err != nil {
			log.Printf("save mute: %v", err)
		}
	}

	tray_mgr = tray.New(a, eng, tray.Options{
		OnSettings: on_settings,
		Calendars:  current_calendars,
		OnMute:     on_mute,
	})
	tray_mgr.StartPeriodicUpdate()

	// Background update checker: waits 15 s then polls every 24 h.
	go func() {
		time.Sleep(15 * time.Second)
		for {
			tag, err := updater.LatestTag()
			if err == nil && updater.IsNewer(tag, version) {
				tray_mgr.SetUpdateAvailable(tag)
			}
			time.Sleep(24 * time.Hour)
		}
	}()

	// Start engine only if config is valid; otherwise prompt for settings.
	validation_errs := config.Validate(cfg)
	if len(validation_errs) == 0 {
		eng.Start()
	} else {
		log.Printf("ymm %s: config invalid, opening settings", version)
		on_settings()
	}

	a.Run()

	eng.Stop()
}

// apply_timezone makes the Timezone setting the process-wide local zone, which
// is what meeting times are displayed in and what floating/all-day events are
// interpreted in. An empty or unknown name means the OS zone. Call only while
// the engine is stopped.
func apply_timezone(name string) {
	loc := system_local
	if name != "" {
		if named, err := time.LoadLocation(name); err == nil {
			loc = named
		} else {
			log.Printf("timezone %q: %v; using system zone", name, err)
		}
	}
	time.Local = loc
}

// setup_logging mirrors the log to ymm.log in the state directory. The
// Windows release is a GUI-subsystem binary with no console, so without a
// file there is nowhere to look when something goes wrong.
func setup_logging(state_dir string) {
	const max_log_bytes = 1 << 20
	path := filepath.Join(state_dir, "ymm.log")
	if info, err := os.Stat(path); err == nil && info.Size() > max_log_bytes {
		_ = os.Rename(path, path+".old")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	// File first: io.MultiWriter stops at the first failing writer, and
	// stderr is not writable in a GUI-subsystem process.
	log.SetOutput(io.MultiWriter(f, os.Stderr))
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
