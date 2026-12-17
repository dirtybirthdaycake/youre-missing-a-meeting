package webhook

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func TestSend_OK(t *testing.T) {
	var got_body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body_bytes, _ := io.ReadAll(r.Body)
		got_body = string(body_bytes)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wh := config.WebhookConfig{
		URL:    srv.URL,
		Format: "json",
	}
	if err := Send(context.Background(), wh, []byte(`{"test":1}`)); err != nil {
		t.Fatal(err)
	}
	if got_body != `{"test":1}` {
		t.Errorf("unexpected body: %q", got_body)
	}
}

func TestSend_NonOKStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest) // 400 — no retry, immediate failure
	}))
	defer srv.Close()

	wh := config.WebhookConfig{URL: srv.URL, Format: "json"}
	if err := Send(context.Background(), wh, []byte(`{}`)); err == nil {
		t.Error("expected error for 400 status")
	}
}

func TestSend_CustomHeaders(t *testing.T) {
	var got_header string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got_header = r.Header.Get("X-Custom-Token")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wh := config.WebhookConfig{
		URL:     srv.URL,
		Format:  "json",
		Headers: map[string]string{"X-Custom-Token": "secret123"},
	}
	if err := Send(context.Background(), wh, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if got_header != "secret123" {
		t.Errorf("expected custom header value secret123, got %q", got_header)
	}
}

func TestSend_ContentTypeIsJSON(t *testing.T) {
	var got_ct string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got_ct = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wh := config.WebhookConfig{URL: srv.URL, Format: "json"}
	if err := Send(context.Background(), wh, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if got_ct != "application/json" {
		t.Errorf("expected application/json, got %q", got_ct)
	}
}

func TestSendTest_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wh := config.WebhookConfig{URL: srv.URL, Format: "json"}
	if err := SendTest(context.Background(), wh); err != nil {
		t.Fatal(err)
	}
}

func TestHTTPError_Message(t *testing.T) {
	e := &http_error{status_code: 403}
	msg := e.Error()
	if msg == "" {
		t.Error("http_error.Error() should return a non-empty string")
	}
	if !strings.Contains(msg, "403") {
		t.Errorf("error message should contain status code, got %q", msg)
	}
}

// A send whose context is already cancelled fails with that cause at once,
// without reaching the server or waiting out retries.
func TestSend_ContextCancelled(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	wh := config.WebhookConfig{URL: srv.URL, Format: "json"}
	start := time.Now()
	err := Send(ctx, wh, []byte(`{}`))
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("server saw %d requests, want 0", n)
	}
	if d := time.Since(start); d > initRetryDelay {
		t.Errorf("Send took %v; a cancelled send must not wait to retry", d)
	}
}
