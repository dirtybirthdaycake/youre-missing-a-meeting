package main

import (
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"sync"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// settings_store owns the settings in memory and the settings file.
//
// Two locks keep readers off the disk: write_mu orders writes of the file,
// and mu guards only the settings in memory. The tray, the popover and the
// settings window read the settings on the UI goroutine (the popover every
// second, the Calendars pane on every keystroke), so a reader must never
// wait for a write, which syncs to disk and can take a long time on a busy
// or scanned disk.
type settings_store struct {
	// write is the only seam; tests make it slow or failing.
	write func(ef *config.EnvFile, s config.Settings, path string) error

	// write_mu is held across each write of the file, and ef and path are
	// only touched under it. Take it before mu, never the other way round.
	write_mu  sync.Mutex
	ef        *config.EnvFile
	path      string // the settings file; "" until the first write picks one
	state_dir string

	mu  sync.Mutex
	cfg config.Settings

	// background counts the writes persist_in_background has started and
	// not finished, so the app can wait for them before it exits.
	background sync.WaitGroup
}

// new_settings_store takes the settings loaded at start-up. env_path is ""
// when no .env was found; the first write then creates <state_dir>/.env.
func new_settings_store(ef *config.EnvFile, cfg config.Settings, env_path, state_dir string) *settings_store {
	return &settings_store{
		write:     config.SaveSettings,
		ef:        ef,
		cfg:       cfg,
		path:      env_path,
		state_dir: state_dir,
	}
}

// settings returns the current settings.
func (st *settings_store) settings() config.Settings {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.cfg
}

// calendars returns a copy of the calendar list, for the tray.
func (st *settings_store) calendars() []config.CalendarConfig {
	return append([]config.CalendarConfig(nil), st.settings().Calendars...)
}

// is_muted reports whether the calendar with feed url is muted.
func (st *settings_store) is_muted(url string) bool {
	for _, c := range st.settings().Calendars {
		if c.URL == url {
			return c.Muted
		}
	}
	return false
}

// save writes edited to the settings file and makes it the current
// settings, returning the settings before and after for the caller's
// post-save side effects.
//
// Saves and mute writes take turns on write_mu, and each merges the mutes
// in memory when it starts, so neither can put the other's change back on
// disk (#201). A mute made while this writes is merged again at install,
// and its own write, waiting on write_mu, puts it in the file after this.
func (st *settings_store) save(edited config.Settings) (old_cfg, new_cfg config.Settings, err error) {
	st.write_mu.Lock()
	defer st.write_mu.Unlock()
	new_cfg = edited
	new_cfg.Calendars = keep_mute(edited.Calendars, st.settings().Calendars)
	if errs := config.Validate(new_cfg); len(errs) > 0 {
		return config.Settings{}, config.Settings{}, errors.Join(errs...)
	}
	path := st.file_path()
	if err = st.write(st.ef, new_cfg, path); err != nil {
		log.Printf("save settings: %v", err)
		return config.Settings{}, config.Settings{}, fmt.Errorf("could not write %s: %w", path, err)
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	new_cfg.Calendars = keep_mute(new_cfg.Calendars, st.cfg.Calendars)
	old_cfg = st.cfg
	st.cfg = new_cfg
	return old_cfg, new_cfg, nil
}

// mute installs a mute from the tray in memory, at once, and reports
// whether it changed anything that persist should write. It never waits
// for a write.
func (st *settings_store) mute(idx int, muted bool) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	if idx < 0 || idx >= len(st.cfg.Calendars) {
		return false
	}
	// Copy: the engine's settings share the old slice.
	new_cfg := st.cfg
	new_cfg.Calendars = append([]config.CalendarConfig(nil), st.cfg.Calendars...)
	new_cfg.Calendars[idx].Muted = muted
	st.cfg = new_cfg
	return true
}

// persist writes the settings in memory to the file, after any write in
// progress. Each call writes what is current when its turn comes, so the
// last of several calls leaves the latest settings on disk.
func (st *settings_store) persist() error {
	st.write_mu.Lock()
	defer st.write_mu.Unlock()
	path := st.file_path()
	if err := st.write(st.ef, st.settings(), path); err != nil {
		log.Printf("save mute: %v", err)
		return err
	}
	return nil
}

// persist_in_background runs persist on its own goroutine, for callers on
// the UI goroutine. wait_for_writes waits for it.
func (st *settings_store) persist_in_background() {
	st.background.Add(1)
	go func() {
		defer st.background.Done()
		// persist logs a failed write.
		_ = st.persist()
	}()
}

// wait_for_writes returns once every write persist_in_background started
// has finished. Call it before the process exits.
func (st *settings_store) wait_for_writes() {
	st.background.Wait()
}

// set_mute installs a mute and writes it. The engine is muted before this
// runs, so the mute is installed even when the file cannot be written; the
// next save writes it. It waits for the disk: the UI goroutine calls mute
// and runs persist in the background instead.
func (st *settings_store) set_mute(idx int, muted bool) error {
	if !st.mute(idx, muted) {
		return nil
	}
	return st.persist()
}

// file_path is the settings file, chosen once. Call with write_mu held.
func (st *settings_store) file_path() string {
	if st.path == "" {
		st.path = filepath.Join(st.state_dir, ".env")
	}
	return st.path
}
