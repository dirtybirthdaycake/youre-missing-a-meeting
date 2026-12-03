package webhook

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// shrink_max_delay lowers the backoff cap for one test.
func shrink_max_delay(t *testing.T, d time.Duration) {
	t.Helper()
	old := maxRetryDelay
	maxRetryDelay = d
	t.Cleanup(func() { maxRetryDelay = old })
}

func TestSend_BackoffIsCapped(t *testing.T) {
	shrink_max_delay(t, 2*time.Millisecond)
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	start := time.Now()
	err := Send(context.Background(), config.WebhookConfig{URL: srv.URL}, []byte(`{}`))
	if err == nil || !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("err = %v", err)
	}
	if calls != maxRetries+1 {
		t.Errorf("calls = %d, want %d", calls, maxRetries+1)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("backoff not capped: took %v", elapsed)
	}
}

func TestSend_RetryAfterIsCapped(t *testing.T) {
	shrink_max_delay(t, 5*time.Millisecond)
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.Header().Set("Retry-After", "3600")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	start := time.Now()
	if err := Send(context.Background(), config.WebhookConfig{URL: srv.URL}, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("Retry-After of an hour was honoured: took %v", elapsed)
	}
}

func TestSend_BadURL(t *testing.T) {
	err := Send(context.Background(), config.WebhookConfig{URL: "http://bad host/"}, []byte(`{}`))
	if err == nil {
		t.Fatal("want error for an unparseable URL")
	}
}

func TestSend_NtfyErrors(t *testing.T) {
	cases := []struct {
		name, url, payload, want string
	}{
		{"unparseable URL", "http://bad host/x", `{}`, "ntfy URL"},
		{"no topic", "https://ntfy.sh/", `{}`, "topic name"},
		{"payload not an object", "https://ntfy.sh/t", `[1,2]`, "ntfy payload"},
	}
	for _, c := range cases {
		cfg := config.WebhookConfig{URL: c.url, Format: config.FormatNtfy}
		err := Send(context.Background(), cfg, []byte(c.payload))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to mention %q", c.name, err, c.want)
		}
	}
}

func TestSendTest_ShapesPayloadPerFormat(t *testing.T) {
	var mu sync.Mutex
	bodies := map[string]map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		mu.Lock()
		bodies[r.URL.Path+"?"+r.URL.RawQuery] = body
		mu.Unlock()
	}))
	defer srv.Close()

	formats := []struct {
		format config.WebhookFormat
		url    string
		key    string
		field  string
	}{
		{config.FormatSlack, srv.URL + "/slack", "/slack?", "text"},
		{config.FormatDiscord, srv.URL + "/discord", "/discord?", "content"},
		{config.FormatNtfy, srv.URL + "/my-topic", "/?", "message"},
		{config.FormatJSON, srv.URL + "/json", "/json?", "test"},
	}
	for _, f := range formats {
		cfg := config.WebhookConfig{URL: f.url, Format: f.format}
		if err := SendTest(context.Background(), cfg); err != nil {
			t.Fatalf("%s: %v", f.format, err)
		}
	}
	for _, f := range formats {
		body, ok := bodies[f.key]
		if !ok {
			t.Errorf("%s: no request to %s (got %v)", f.format, f.key, bodies)
			continue
		}
		if _, has := body[f.field]; !has {
			t.Errorf("%s: body %v lacks %q", f.format, body, f.field)
		}
	}
	if topic := bodies["/?"]["topic"]; topic != "my-topic" {
		t.Errorf("ntfy topic = %v", topic)
	}
}
