package headless

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
)

func ics_with_meeting_in(d time.Duration) string {
	start := time.Now().UTC().Add(d)
	end := start.Add(30 * time.Minute)
	const fmt_dt = "20060102T150405Z"
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:headless@test\r\n" +
		"SUMMARY:Headless Meeting\r\n" +
		"DTSTART:" + start.Format(fmt_dt) + "\r\n" +
		"DTEND:" + end.Format(fmt_dt) + "\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
}

func TestLoadSettingsEnvironOverridesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	body := "OUTLOOK_ALERTS_CALENDAR_URL=https://file.example/cal.ics\n" +
		"OUTLOOK_ALERTS_WEBHOOK_URL=https://file.example/hook\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := LoadSettings(path, []string{
		"OUTLOOK_ALERTS_WEBHOOK_URL=https://env.example/hook",
		"PATH=/usr/bin",
		"NOEQUALS",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Calendars) != 1 || s.Calendars[0].URL != "https://file.example/cal.ics" {
		t.Fatalf("calendars = %+v", s.Calendars)
	}
	if len(s.Webhooks) != 1 || s.Webhooks[0].URL != "https://env.example/hook" {
		t.Fatalf("webhooks = %+v", s.Webhooks)
	}
}

func TestLoadSettingsEnvironOnly(t *testing.T) {
	s, err := LoadSettings("", []string{"OUTLOOK_ALERTS_CALENDAR_URL=https://env.example/cal.ics"})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Calendars) != 1 {
		t.Fatalf("calendars = %+v", s.Calendars)
	}
}

func TestLoadSettingsBadFile(t *testing.T) {
	dir := t.TempDir()
	// A directory cannot be read as a file.
	if _, err := LoadSettings(dir, nil); err == nil {
		t.Fatal("want error reading a directory")
	}
}

func TestValidateRequiresWebhook(t *testing.T) {
	s := config.DefaultSettings()
	s.Calendars = []config.CalendarConfig{{URL: "https://example.com/cal.ics", ReminderMinutes: []int{1}}}
	err := Validate(s)
	if err == nil || !strings.Contains(err.Error(), "webhook") {
		t.Fatalf("Validate = %v, want webhook error", err)
	}
	s.Webhooks = []config.WebhookConfig{{URL: "https://example.com/hook", Format: config.FormatJSON}}
	if err = Validate(s); err != nil {
		t.Fatalf("Validate = %v", err)
	}
}

func TestStateDir(t *testing.T) {
	got, err := StateDir("/flag", []string{"YMM_STATE_DIR=/env"})
	if err != nil || got != "/flag" {
		t.Fatalf("flag: %q %v", got, err)
	}
	got, err = StateDir("", []string{"OTHER=1", "YMM_STATE_DIR=", "YMM_STATE_DIR=/env"})
	if err != nil || got != "/env" {
		t.Fatalf("env: %q %v", got, err)
	}
	got, err = StateDir("", nil)
	if err != nil || got == "" {
		t.Fatalf("default: %q %v", got, err)
	}
}

func TestLoadTimezone(t *testing.T) {
	if loc, err := load_timezone(""); err != nil || loc != nil {
		t.Fatalf("empty: %v %v", loc, err)
	}
	if _, err := load_timezone("Not/AZone"); err == nil {
		t.Fatal("want error for a bad zone")
	}
	loc, err := load_timezone("UTC")
	if err != nil || loc.String() != "UTC" {
		t.Fatalf("UTC: %v %v", loc, err)
	}
}

// fake_source feeds Handler.
type fake_source struct {
	status   engine.Status
	err      error
	last     time.Time
	meetings []calendar.Meeting
}

func (f fake_source) Status() (engine.Status, error)       { return f.status, f.err }
func (f fake_source) LastFetch() time.Time                 { return f.last }
func (f fake_source) UpcomingMeetings() []calendar.Meeting { return f.meetings }

func get(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code, rec.Body.String()
}

func TestHealthz(t *testing.T) {
	now := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	code, body := get(t, Handler(fake_source{}, clock), "/healthz")
	if code != http.StatusServiceUnavailable || !strings.Contains(body, `"status":"idle"`) {
		t.Fatalf("before first fetch: %d %s", code, body)
	}

	code, body = get(t, Handler(fake_source{status: engine.StatusOK, last: now}, clock), "/healthz")
	if code != http.StatusOK || !strings.Contains(body, `"last_fetch":"2026-03-02T09:00:00Z"`) {
		t.Fatalf("ok: %d %s", code, body)
	}

	src := fake_source{status: engine.StatusFetchFail, err: errors.New("boom"), last: now}
	code, body = get(t, Handler(src, clock), "/healthz")
	if code != http.StatusServiceUnavailable || !strings.Contains(body, `"error":"boom"`) {
		t.Fatalf("fail: %d %s", code, body)
	}
}

func TestNext(t *testing.T) {
	now := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	var meetings []calendar.Meeting
	// One that already ended, then more than max_next upcoming ones.
	meetings = append(meetings, calendar.Meeting{Summary: "past", Start: now.Add(-time.Hour), End: now.Add(-time.Minute)})
	for i := 0; i < max_next+5; i++ {
		meetings = append(meetings, calendar.Meeting{
			Summary: "m",
			Start:   now.Add(time.Duration(i) * time.Hour),
			End:     now.Add(time.Duration(i)*time.Hour + 30*time.Minute),
			JoinURL: "https://meet.example/x",
		})
	}
	h := Handler(fake_source{meetings: meetings}, func() time.Time { return now })
	code, body := get(t, h, "/next")
	if code != http.StatusOK {
		t.Fatalf("code = %d", code)
	}
	var out []next_meeting
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	if len(out) != max_next {
		t.Fatalf("len = %d, want %d", len(out), max_next)
	}
	if out[0].Summary != "m" || out[0].Calendar != 1 || out[0].JoinURL == "" {
		t.Fatalf("first = %+v", out[0])
	}

	code, body = get(t, Handler(fake_source{}, time.Now), "/next")
	if code != http.StatusOK || strings.TrimSpace(body) != "[]" {
		t.Fatalf("empty: %d %q", code, body)
	}
}

func TestRunInvalidSettings(t *testing.T) {
	err := Run(context.Background(), Options{StateDir: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "invalid settings") {
		t.Fatalf("Run = %v", err)
	}
}

func TestRunBadEnvFile(t *testing.T) {
	if err := Run(context.Background(), Options{EnvPath: t.TempDir()}); err == nil {
		t.Fatal("want error")
	}
}

func valid_environ(cal_url, hook_url string) []string {
	return []string{
		"OUTLOOK_ALERTS_CALENDAR_URL=" + cal_url,
		"OUTLOOK_ALERTS_REMINDER_MINUTES=5",
		"OUTLOOK_ALERTS_WEBHOOK_URL=" + hook_url,
		"OUTLOOK_ALERTS_WEBHOOK_FORMAT=json",
	}
}

func TestRunBadTimezone(t *testing.T) {
	environ := append(valid_environ("https://example.com/c.ics", "https://example.com/h"), "OUTLOOK_ALERTS_TIMEZONE=Not/AZone")
	err := Run(context.Background(), Options{Environ: environ, StateDir: t.TempDir()})
	if err == nil {
		t.Fatal("want error")
	}
}

func TestRunBadStateDir(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	environ := valid_environ("https://example.com/c.ics", "https://example.com/h")
	if err := Run(context.Background(), Options{Environ: environ, StateDir: filepath.Join(file, "sub")}); err == nil {
		t.Fatal("want state dir error")
	}
}

func TestRunBadListen(t *testing.T) {
	environ := valid_environ("https://example.com/c.ics", "https://example.com/h")
	err := Run(context.Background(), Options{Environ: environ, StateDir: t.TempDir(), Listen: "256.0.0.1:bad"})
	if err == nil || !strings.Contains(err.Error(), "listen") {
		t.Fatalf("Run = %v", err)
	}
}

// TestRunDeliversWebhook is the smoke test: a feed with a meeting starting
// inside the reminder window produces exactly one webhook delivery, the
// health endpoint reports ok, and cancelling the context stops cleanly.
func TestRunDeliversWebhook(t *testing.T) {
	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_with_meeting_in(3 * time.Minute)))
	}))
	defer feed.Close()

	var mu sync.Mutex
	var bodies []string
	got := make(chan struct{}, 4)
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		mu.Unlock()
		got <- struct{}{}
	}))
	defer hook.Close()

	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, Options{
			Environ:  valid_environ(feed.URL, hook.URL),
			StateDir: dir,
			Listen:   "127.0.0.1:0",
			Ready:    ready,
		})
	}()

	var addr string
	select {
	case addr = <-ready:
	case err := <-done:
		t.Fatalf("Run returned early: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("not ready")
	}

	select {
	case <-got:
	case <-time.After(15 * time.Second):
		t.Fatal("no webhook delivered")
	}

	// Health turns ok once the fetch that produced the reminder is recorded.
	deadline := time.Now().Add(5 * time.Second)
	for {
		resp, err := http.Get("http://" + addr + "/healthz")
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("healthz = %d", resp.StatusCode)
		}
		time.Sleep(50 * time.Millisecond)
	}

	// A second instance on the same state dir is refused.
	err := Run(context.Background(), Options{Environ: valid_environ(feed.URL, hook.URL), StateDir: dir})
	if err == nil || !strings.Contains(err.Error(), "already") {
		t.Fatalf("second instance: %v", err)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not stop")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(bodies) != 1 || !strings.Contains(bodies[0], "Headless Meeting") {
		t.Fatalf("webhook bodies = %q", bodies)
	}
}

// TestRunTimezone runs with a Timezone setting while the engine, the health
// server and the webhook all run, so -race sees every reader of the zone.
// Times come out in the setting's zone and the process zone is untouched.
func TestRunTimezone(t *testing.T) {
	const zone = "Pacific/Kiritimati" // +14:00, no DST: unlike any CI zone
	local_before := time.Local

	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_with_meeting_in(3 * time.Minute)))
	}))
	defer feed.Close()
	bodies := make(chan string, 4)
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies <- string(b)
	}))
	defer hook.Close()

	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan string, 1)
	done := make(chan error, 1)
	environ := append(valid_environ(feed.URL, hook.URL), "OUTLOOK_ALERTS_TIMEZONE="+zone)
	go func() {
		done <- Run(ctx, Options{Environ: environ, StateDir: t.TempDir(), Listen: "127.0.0.1:0", Ready: ready})
	}()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(10 * time.Second):
			t.Error("Run did not stop")
		}
	}()

	var addr string
	select {
	case addr = <-ready:
	case err := <-done:
		t.Fatalf("Run returned early: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("not ready")
	}

	select {
	case body := <-bodies:
		if !strings.Contains(body, "+14:00") {
			t.Errorf("webhook body not in %s: %s", zone, body)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("no webhook delivered")
	}

	resp, err := http.Get("http://" + addr + "/next")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if !strings.Contains(string(body), "+14:00") {
		t.Errorf("/next not in %s: %s", zone, body)
	}
	// A rebinding page reaches 127.0.0.1 under its own host name.
	req, err := http.NewRequest(http.MethodGet, "http://"+addr+"/next", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "attacker.example:8080"
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMisdirectedRequest {
		t.Errorf("/next for a foreign Host = %d, want 421", resp.StatusCode)
	}
	if time.Local != local_before {
		t.Error("Run changed time.Local")
	}
}

// TestRunWarnsCredentialsOverHTTP checks that start-up logs one warning for
// each calendar and webhook that would send credentials over plain http,
// and none for those on https.
func TestRunWarnsCredentialsOverHTTP(t *testing.T) {
	var buf strings.Builder
	var mu sync.Mutex
	log.SetOutput(writer_func(func(p []byte) (int, error) {
		mu.Lock()
		defer mu.Unlock()
		return buf.Write(p)
	}))
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	environ := append(valid_environ("http://cal.example.com/c.ics", "http://hook.example.com/h"),
		"OUTLOOK_ALERTS_CALENDAR_BEARER_TOKEN=secret",
		"OUTLOOK_ALERTS_WEBHOOK_HEADERS=Authorization: Bearer x",
		"OUTLOOK_ALERTS_CALENDAR_2_URL=https://safe.example.com/c.ics",
		"OUTLOOK_ALERTS_CALENDAR_2_BEARER_TOKEN=secret",
		"OUTLOOK_ALERTS_CALENDAR_2_REMINDER_MINUTES=5",
	)
	// A state dir under a file makes Run stop right after the checks.
	if err := Run(context.Background(), Options{Environ: environ, StateDir: filepath.Join(file, "sub")}); err == nil {
		t.Fatal("want state dir error")
	}

	mu.Lock()
	out := buf.String()
	mu.Unlock()
	if n := strings.Count(out, "warning:"); n != 2 {
		t.Fatalf("got %d warnings, want 2:\n%s", n, out)
	}
	for _, want := range []string{"calendar 1:", "webhook 1:"} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "calendar 2:") {
		t.Errorf("https calendar warned:\n%s", out)
	}
}

type writer_func func([]byte) (int, error)

func (f writer_func) Write(p []byte) (int, error) { return f(p) }
