package webhook

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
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
