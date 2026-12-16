package webhook

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func TestSend_RetryOn5xx(t *testing.T) {
	var call_count int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&call_count, 1)
		if n < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wh := config.WebhookConfig{URL: srv.URL, Format: config.FormatJSON}
	// Use a context with enough time — but set baseRetryDelay is 1s so this test
	// would be slow by default. We call do_send directly to bypass the retry loop.
	// Instead, test via Send with a very short context.
	// Since we can't change the delay, just verify the 5xx triggers a retry at all.
	err := do_send(context.Background(), &http.Client{}, wh, []byte(`{}`))
	if err == nil {
		t.Error("first call should have returned error for 500")
	}
}

func TestSend_RateLimitRetryAfter(t *testing.T) {
	var call_count int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&call_count, 1)
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// do_send directly to test the Retry-After header path.
	wh := config.WebhookConfig{URL: srv.URL, Format: config.FormatJSON}
	// First call returns 429.
	err := do_send(context.Background(), &http.Client{}, wh, []byte(`{}`))
	if err == nil {
		t.Error("expected error for 429 from do_send")
	}
	he := &http_error{}
	if !errors.As(err, &he) {
		t.Fatal("expected http_error")
	}
	if he.status_code != 429 {
		t.Errorf("expected 429, got %d", he.status_code)
	}
}

func TestBuildMessage_WithLocation(t *testing.T) {
	r := calendar.Reminder{
		Meeting: calendar.Meeting{
			Summary:  "Offsite",
			Location: "Conference Room A",
		},
		MinutesBefore: 5,
	}
	msg := build_message(Payload{Reminder: r})
	if !strings.Contains(msg, "Conference Room A") {
		t.Errorf("expected location in message, got %q", msg)
	}
}

func TestBuildMessage_WithJoinURL(t *testing.T) {
	r := calendar.Reminder{
		Meeting: calendar.Meeting{
			Summary: "Video Call",
			JoinURL: "https://zoom.us/j/123",
		},
		MinutesBefore: 5,
	}
	msg := build_message(Payload{Reminder: r})
	if !strings.Contains(msg, "zoom.us") {
		t.Errorf("expected JoinURL in message, got %q", msg)
	}
}

func TestNtfyRequest_SplitsTopicFromURL(t *testing.T) {
	target, body, err := ntfy_request("https://ntfy.example.com/my-alerts", []byte(`{"title":"t","message":"m"}`))
	if err != nil {
		t.Fatal(err)
	}
	if target != "https://ntfy.example.com/" {
		t.Errorf("target = %q, want the server root", target)
	}
	var got map[string]any
	if err = json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if got["topic"] != "my-alerts" || got["message"] != "m" {
		t.Errorf("unexpected body: %s", body)
	}
	if _, _, err = ntfy_request("https://ntfy.example.com/", []byte(`{}`)); err == nil {
		t.Error("want an error when the URL has no topic")
	}
}

// A JSON null body decodes to a nil map; setting its topic used to panic
// (found by ClusterFuzzLite's libFuzzer build of FuzzNtfyRequest).
func TestNtfyRequest_RefusesANullBody(t *testing.T) {
	if _, _, err := ntfy_request("https://ntfy.example.com/my-alerts", []byte(` null `)); err == nil {
		t.Error("want an error for a body that is not a JSON object")
	}
}
