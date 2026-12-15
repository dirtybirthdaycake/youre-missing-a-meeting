// Package headless runs the reminder engine with no GUI: no tray, settings
// window or desktop notifications. Reminders go out through webhooks only.
// It is what cmd/ymmd runs, on a server, NAS, Raspberry Pi or container, and
// it must stay free of Fyne and cgo.
package headless

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/singleinstance"
)

// StateDirEnv names the environment variable that sets the state directory.
const StateDirEnv = "YMM_STATE_DIR"

// Options configure a headless run.
type Options struct {
	// EnvPath is a .env file to read. "" means none: settings come from the
	// environment only.
	EnvPath string
	// Environ is the process environment ("KEY=value"); its OUTLOOK_ALERTS_*
	// entries override the file.
	Environ []string
	// StateDir holds sent-reminder state, snoozes and change snapshots.
	StateDir string
	// Listen, when not "", serves /healthz and /next on this address.
	Listen string
	// Ready, when not nil, receives the health server's address once it is
	// listening ("" when Listen is off) and the engine has started.
	Ready chan<- string
}

// LoadSettings reads the .env file at path (if any) and overlays the
// environment, which wins.
func LoadSettings(path string, environ []string) (config.Settings, error) {
	ef := config.NewEnvFile()
	if path != "" {
		loaded, _, err := config.LoadSettings(path)
		if err != nil {
			return config.Settings{}, fmt.Errorf("read %s: %w", path, err)
		}
		ef = loaded
	}
	config.OverlayEnviron(ef, environ)
	return config.SettingsFromEnvFile(ef), nil
}

// Validate checks s for a headless run. Besides the usual checks, at least
// one webhook is required: without one a headless instance would silently
// do nothing.
func Validate(s config.Settings) error {
	errs := config.Validate(s)
	if len(s.Webhooks) == 0 {
		errs = append(errs, errors.New("at least one webhook is required in headless mode (set OUTLOOK_ALERTS_WEBHOOK_URL)"))
	}
	return errors.Join(errs...)
}

// log_insecure_credentials warns once for each calendar or webhook that
// would send credentials over plain http. It is not an error: local test
// servers often have no TLS.
func log_insecure_credentials(s config.Settings) {
	for _, msg := range config.InsecureCredentialWarnings(s) {
		log.Printf("ymmd: warning: %s", msg)
	}
}

// StateDir picks the state directory: flag, then YMM_STATE_DIR, then the
// per-user settings directory.
func StateDir(flag_value string, environ []string) (string, error) {
	if flag_value != "" {
		return flag_value, nil
	}
	for _, kv := range environ {
		if v, ok := strings.CutPrefix(kv, StateDirEnv+"="); ok && v != "" {
			return v, nil
		}
	}
	return config.StateDir()
}

// Run loads the settings, starts the engine and blocks until ctx is done,
// then stops the engine cleanly.
func Run(ctx context.Context, opts Options) error {
	cfg, err := LoadSettings(opts.EnvPath, opts.Environ)
	if err != nil {
		return err
	}
	if err = Validate(cfg); err != nil {
		return fmt.Errorf("invalid settings: %w", err)
	}
	log_insecure_credentials(cfg)
	// Webhooks are the only way out; the desktop channel has nobody to show.
	cfg.DesktopNotifications = false
	// The engine applies the zone itself; this only refuses a bad name.
	if _, err = load_timezone(cfg.Timezone); err != nil {
		return err
	}

	if err = os.MkdirAll(opts.StateDir, 0o700); err != nil {
		return fmt.Errorf("state dir: %w", err)
	}
	release, err := singleinstance.Acquire(opts.StateDir)
	if errors.Is(err, singleinstance.ErrAlreadyRunning) {
		return fmt.Errorf("another instance is already using %s", opts.StateDir)
	}
	if err != nil {
		log.Printf("single-instance lock unavailable: %v", err)
	} else {
		defer release()
	}

	state, err := calendar.LoadState(opts.StateDir)
	if err != nil {
		return fmt.Errorf("load state: %w", err)
	}
	eng := engine.New(cfg, state, nil, filepath.Join(opts.StateDir, "snooze.json"))

	addr := ""
	var srv *http.Server
	if opts.Listen != "" {
		var lc net.ListenConfig
		ln, listen_err := lc.Listen(ctx, "tcp", opts.Listen)
		if listen_err != nil {
			return fmt.Errorf("listen %s: %w", opts.Listen, listen_err)
		}
		addr = ln.Addr().String()
		h := Handler(eng, eng.Now)
		if tcp, ok := ln.Addr().(*net.TCPAddr); ok && tcp.IP.IsLoopback() {
			h = loopback_hosts_only(h)
		}
		srv = new_server(h)
		go func() {
			if serve_err := srv.Serve(ln); serve_err != nil && !errors.Is(serve_err, http.ErrServerClosed) {
				log.Printf("health server: %v", serve_err)
			}
		}()
		log.Printf("health check on http://%s/healthz", addr)
	}

	eng.Start()
	log.Printf("ymmd: watching %d calendar(s), sending to %d webhook(s)", len(cfg.Calendars), len(cfg.Webhooks))
	if opts.Ready != nil {
		opts.Ready <- addr
	}

	<-ctx.Done()
	log.Print("ymmd: shutting down")
	if srv != nil {
		shutdown_ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = srv.Shutdown(shutdown_ctx)
		cancel()
	}
	eng.Stop()
	return nil
}

// load_timezone resolves the Timezone setting. "" (nil) keeps the system
// zone.
func load_timezone(name string) (*time.Location, error) {
	if name == "" {
		return nil, nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("time zone %q: %w", name, err)
	}
	return loc, nil
}

// Source is the part of the engine the health endpoints read.
type Source interface {
	Status() (engine.Status, error)
	LastFetch() time.Time
	UpcomingMeetings() []calendar.Meeting
}

// health is the /healthz body.
type health struct {
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
	LastFetch string `json:"last_fetch,omitempty"`
}

// next_meeting is one /next entry.
type next_meeting struct {
	Summary  string `json:"summary"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Calendar int    `json:"calendar"`
	JoinURL  string `json:"join_url,omitempty"`
	AllDay   bool   `json:"all_day,omitempty"`
}

// max_next caps the /next list.
const max_next = 20

// Handler serves /healthz and /next. /healthz answers 503 until the first
// fetch has finished and while the last one failed, so container health
// checks notice a feed that stopped working.
func Handler(src Source, now func() time.Time) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		st, err := src.Status()
		h := health{Status: st.String()}
		code := http.StatusOK
		if err != nil {
			h.Error = err.Error()
		}
		if last := src.LastFetch(); !last.IsZero() {
			h.LastFetch = last.Format(time.RFC3339)
		} else {
			code = http.StatusServiceUnavailable
		}
		if st == engine.StatusFetchFail {
			code = http.StatusServiceUnavailable
		}
		write_json(w, code, h)
	})
	mux.HandleFunc("GET /next", func(w http.ResponseWriter, r *http.Request) {
		t := now()
		out := []next_meeting{}
		for _, m := range src.UpcomingMeetings() {
			if !m.End.After(t) {
				continue
			}
			out = append(out, next_meeting{
				Summary:  m.Summary,
				Start:    m.Start.Format(time.RFC3339),
				End:      m.End.Format(time.RFC3339),
				Calendar: m.CalendarIdx + 1,
				JoinURL:  m.JoinURL,
				AllDay:   m.IsAllDay,
			})
			if len(out) == max_next {
				break
			}
		}
		write_json(w, http.StatusOK, out)
	})
	return mux
}

// loopback_hosts_only refuses requests whose Host header is not a loopback
// name. On a loopback address only this machine can connect, but a web page
// open in a browser here can point its own host name at 127.0.0.1 (DNS
// rebinding) and read /next; such a request still carries the page's name.
func loopback_hosts_only(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !is_loopback_host(r.Host) {
			http.Error(w, "use localhost or 127.0.0.1 to reach this address", http.StatusMisdirectedRequest)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// is_loopback_host reports whether a Host header names this machine:
// localhost (or a name under it) or a loopback IP, with or without a port.
func is_loopback_host(host string) bool {
	name := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		name = h
	}
	name = strings.TrimSuffix(strings.ToLower(strings.Trim(name, "[]")), ".")
	if name == "localhost" || strings.HasSuffix(name, ".localhost") {
		return true
	}
	ip := net.ParseIP(name)
	return ip != nil && ip.IsLoopback()
}

// new_server serves h with limits on every phase of a request, so a client
// that sends or reads slowly, or holds connections open, cannot tie up the
// daemon: Go's defaults wait forever, and accept a megabyte of headers.
func new_server(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
}

// write_json answers with v. The answer lists meetings and their join links,
// so it is not to be cached, nor read by a browser as anything but JSON.
func write_json(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
