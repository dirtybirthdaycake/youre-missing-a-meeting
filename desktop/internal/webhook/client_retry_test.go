package webhook

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func init() {
	// Use a very short retry delay so retry tests complete quickly.
	initRetryDelay = time.Millisecond
}

func TestSend_RetriesOn5xx_ThenSucceeds(t *testing.T) {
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
	err := Send(context.Background(), wh, []byte(`{}`))
	if err != nil {
		t.Errorf("expected success after retries, got: %v", err)
	}
	if call_count < 3 {
		t.Errorf("expected at least 3 calls, got %d", call_count)
	}
}

func TestSend_RetriesOn429_ThenSucceeds(t *testing.T) {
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

	wh := config.WebhookConfig{URL: srv.URL, Format: config.FormatJSON}
	err := Send(context.Background(), wh, []byte(`{}`))
	if err != nil {
		t.Errorf("expected success after 429 retry, got: %v", err)
	}
	if call_count < 2 {
		t.Errorf("expected at least 2 calls, got %d", call_count)
	}
}

func TestSend_GivesUpOn4xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	wh := config.WebhookConfig{URL: srv.URL, Format: config.FormatJSON}
	err := Send(context.Background(), wh, []byte(`{}`))
	if err == nil {
		t.Error("expected error for 400 response")
	}
}

func TestSend_ExceedsMaxRetries(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	wh := config.WebhookConfig{URL: srv.URL, Format: config.FormatJSON}
	err := Send(context.Background(), wh, []byte(`{}`))
	if err == nil {
		t.Error("expected error after max retries exhausted")
	}
}

func TestSend_ContextCancelledDuringRetryWait(t *testing.T) {
	var call_count int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&call_count, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	// Cancel the context immediately so it's cancelled before the retry wait.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	wh := config.WebhookConfig{URL: srv.URL, Format: config.FormatJSON}
	err := Send(ctx, wh, []byte(`{}`))
	if err == nil {
		t.Error("expected error when context is cancelled")
	}
}

func TestSend_ConnectionRefused_RetriesThenSucceeds(t *testing.T) {
	old := initRetryDelay
	initRetryDelay = 20 * time.Millisecond
	t.Cleanup(func() { initRetryDelay = old })

	// Reserve a port, then free it so the first attempts are refused.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()

	var calls int32
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusOK)
	})}
	started := make(chan error, 1)
	go func() {
		time.Sleep(50 * time.Millisecond)
		l, err := net.Listen("tcp", addr)
		started <- err
		if err == nil {
			_ = srv.Serve(l)
		}
	}()
	t.Cleanup(func() { srv.Close() })

	wh := config.WebhookConfig{URL: "http://" + addr, Format: config.FormatJSON}
	sendErr := Send(context.Background(), wh, []byte(`{}`))
	if err := <-started; err != nil {
		t.Skipf("could not rebind %s: %v", addr, err)
	}
	if sendErr != nil {
		t.Fatalf("expected delivery once the server accepts, got: %v", sendErr)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("expected 1 delivered request, got %d", got)
	}
}

func TestSend_ConnectionDropped_RetriesThenSucceeds(t *testing.T) {
	for name, reset := range map[string]bool{"closed": false, "reset": true} {
		t.Run(name, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			var conns, calls int32
			// Drop the first two connections without responding, then serve normally.
			dropping := &droppingListener{Listener: ln, drop: 2, reset: reset, count: &conns}
			srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				w.WriteHeader(http.StatusOK)
			})}
			go func() { _ = srv.Serve(dropping) }()
			t.Cleanup(func() { srv.Close() })

			wh := config.WebhookConfig{URL: "http://" + ln.Addr().String(), Format: config.FormatJSON}
			if err := Send(context.Background(), wh, []byte(`{}`)); err != nil {
				t.Fatalf("expected success after dropped connections, got: %v", err)
			}
			if got := atomic.LoadInt32(&conns); got < 3 {
				t.Errorf("expected at least 3 connections, got %d", got)
			}
			if got := atomic.LoadInt32(&calls); got != 1 {
				t.Errorf("expected 1 delivered request, got %d", got)
			}
		})
	}
}

// droppingListener closes the first drop accepted connections immediately,
// with a TCP reset when reset is set.
type droppingListener struct {
	net.Listener
	drop  int32
	reset bool
	count *int32
}

func (l *droppingListener) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		if atomic.AddInt32(l.count, 1) <= l.drop {
			if tc, ok := c.(*net.TCPConn); ok && l.reset {
				_ = tc.SetLinger(0)
			}
			c.Close()
			continue
		}
		return c, nil
	}
}

func TestSend_PermanentErrors_ReturnImmediately(t *testing.T) {
	old := initRetryDelay
	initRetryDelay = time.Hour // any retry would hang the test
	t.Cleanup(func() { initRetryDelay = old })

	cases := map[string]config.WebhookConfig{
		"unparseable URL":    {URL: "http://[::1", Format: config.FormatJSON},
		"unsupported scheme": {URL: "ftp://example.com/hook", Format: config.FormatJSON},
		"ntfy without topic": {URL: "https://ntfy.sh/", Format: config.FormatNtfy},
	}
	for name, wh := range cases {
		t.Run(name, func(t *testing.T) {
			done := make(chan error, 1)
			go func() { done <- Send(context.Background(), wh, []byte(`{}`)) }()
			select {
			case err := <-done:
				if err == nil {
					t.Error("expected an error")
				}
			case <-time.After(5 * time.Second):
				t.Fatal("Send retried a permanent error")
			}
		})
	}
}

func TestSend_CancelledContext_NetworkErrorNotRetried(t *testing.T) {
	old := initRetryDelay
	initRetryDelay = time.Hour
	t.Cleanup(func() { initRetryDelay = old })

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	wh := config.WebhookConfig{URL: "http://127.0.0.1:1", Format: config.FormatJSON}
	err := Send(ctx, wh, []byte(`{}`))
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got: %v", err)
	}
}

// A Retry-After longer than the backoff allows is clamped: honoured in
// full, an hour from one webhook held back every alert queued behind it
// (#198).
func TestSend_RetryAfterIsClamped(t *testing.T) {
	const clamp = 40 * time.Millisecond
	old := max_retry_delay
	max_retry_delay = clamp
	t.Cleanup(func() { max_retry_delay = old })

	var calls int32
	var first, second atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch atomic.AddInt32(&calls, 1) {
		case 1:
			first.Store(time.Now().UnixNano())
			w.Header().Set("Retry-After", "3600")
			w.WriteHeader(http.StatusTooManyRequests)
		case 2:
			second.Store(time.Now().UnixNano())
			w.WriteHeader(http.StatusOK)
		}
	}))
	t.Cleanup(srv.Close)

	// Honoured in full, the next attempt would be an hour away.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := Send(ctx, config.WebhookConfig{URL: srv.URL, Format: config.FormatJSON}, []byte(`{}`)); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if gap := time.Duration(second.Load() - first.Load()); gap > time.Second {
		t.Errorf("the next attempt came %v after Retry-After: 3600; want no later than %v", gap, clamp)
	}
}

// Send stops once the alert is too old to be useful, whatever retries and
// Retry-After values are left (#198).
func TestSend_StopsAtItsDeadline(t *testing.T) {
	deadline := 150 * time.Millisecond
	old := send_deadline
	send_deadline = deadline
	t.Cleanup(func() { send_deadline = old })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(srv.Close)

	started := time.Now()
	err := Send(context.Background(), config.WebhookConfig{URL: srv.URL, Format: config.FormatJSON}, []byte(`{}`))
	if err == nil {
		t.Fatal("Send delivered to a webhook that always answers 429")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want it to say the alert was abandoned as too old", err)
	}
	if took := time.Since(started); took > 2*time.Second {
		t.Errorf("Send kept trying for %v, want it to stop at %v", took, deadline)
	}
}

// The caller's own deadline is reported as theirs, not as Send giving up.
func TestSend_CallersDeadlineIsReportedAsSuch(t *testing.T) {
	old := send_deadline
	send_deadline = time.Hour
	t.Cleanup(func() { send_deadline = old })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	err := Send(ctx, config.WebhookConfig{URL: srv.URL, Format: config.FormatJSON}, []byte(`{}`))
	if !errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "too late to be useful") {
		t.Errorf("err = %v, want the caller's deadline without Send's giving-up message", err)
	}
}

// Retry-After may be seconds or an HTTP date (RFC 9110); only the seconds
// form used to be read, so a server that sent a date got the plain backoff.
func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		in   string
		want time.Duration
	}{
		{"", 0},
		{"0", 0},
		{" 7 ", 7 * time.Second},
		{"-3", 0},
		{"soon", 0},
		{now.Add(20 * time.Second).Format(http.TimeFormat), 20 * time.Second},
		{now.Add(-time.Minute).Format(http.TimeFormat), 0},
		{now.Add(90 * time.Second).Format(time.RFC850), 90 * time.Second},
	}
	for _, c := range cases {
		if got := parse_retry_after(c.in, now); got != c.want {
			t.Errorf("parse_retry_after(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// Transport failures that can pass (a closed or refused connection, a
// timeout) are retried; a cancelled send and errors that are not network
// failures are not.
func TestIsTransientNetworkError(t *testing.T) {
	timeout := &net.OpError{Op: "dial", Net: "tcp", Err: os.ErrDeadlineExceeded}
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"url error around nil", &url.Error{Op: "Post", URL: "u", Err: nil}, false},
		{"cancelled", context.Canceled, false},
		{"cancelled in url error", &url.Error{Op: "Post", URL: "u", Err: context.Canceled}, false},
		{"eof", io.EOF, true},
		{"unexpected eof", fmt.Errorf("read: %w", io.ErrUnexpectedEOF), true},
		{"idle close", errors.New("http: server closed idle connection"), true},
		{"net error", timeout, true},
		{"net error in url error", &url.Error{Op: "Post", URL: "u", Err: timeout}, true},
		{"plain error", errors.New("unsupported protocol scheme"), false},
	}
	for _, c := range cases {
		if got := is_transient_network_error(c.err); got != c.want {
			t.Errorf("%s: is_transient_network_error = %v, want %v", c.name, got, c.want)
		}
	}
}

// The test message for each format is a body that format's service accepts.
func TestSendTest_ShapesEachFormat(t *testing.T) {
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]any
		_ = json.NewDecoder(r.Body).Decode(&m)
		bodies = append(bodies, m)
	}))
	defer srv.Close()
	for _, f := range []config.WebhookFormat{config.FormatSlack, config.FormatNtfy, config.FormatJSON} {
		u := srv.URL
		if f == config.FormatNtfy {
			u += "/topic"
		}
		if err := SendTest(context.Background(), config.WebhookConfig{URL: u, Format: f}); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}
	if len(bodies) != 3 {
		t.Fatalf("got %d bodies, want 3", len(bodies))
	}
	if bodies[0]["text"] == nil {
		t.Errorf("slack body %v has no text", bodies[0])
	}
	if bodies[1]["topic"] != "topic" || bodies[1]["message"] == nil {
		t.Errorf("ntfy body %v lacks topic or message", bodies[1])
	}
	if bodies[2]["test"] != true {
		t.Errorf("json body %v is not marked as a test", bodies[2])
	}
}
