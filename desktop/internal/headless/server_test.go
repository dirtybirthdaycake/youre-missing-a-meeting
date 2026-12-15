package headless

import (
	"bufio"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
)

// Every phase of a request is bounded: Go's zero values wait forever, so a
// client that trickles a request or never reads the answer held a
// connection, and a goroutine, for as long as it liked.
func TestNewServer_BoundsEveryPhase(t *testing.T) {
	srv := new_server(http.NotFoundHandler())
	for name, d := range map[string]time.Duration{
		"ReadHeaderTimeout": srv.ReadHeaderTimeout,
		"ReadTimeout":       srv.ReadTimeout,
		"WriteTimeout":      srv.WriteTimeout,
		"IdleTimeout":       srv.IdleTimeout,
	} {
		if d <= 0 || d > time.Minute {
			t.Errorf("%s = %v, want a bound of at most a minute", name, d)
		}
	}
	if srv.MaxHeaderBytes <= 0 || srv.MaxHeaderBytes > 64<<10 {
		t.Errorf("MaxHeaderBytes = %d, want at most 64 KiB", srv.MaxHeaderBytes)
	}
}

// Headers past MaxHeaderBytes are refused rather than read: Go's default
// takes a megabyte from every connection.
func TestNewServer_RefusesHugeHeaders(t *testing.T) {
	ctx := t.Context()
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := new_server(Handler(fake_source{status: engine.StatusOK, last: time.Now()}, time.Now))
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })

	conn, err := new(net.Dialer).DialContext(ctx, "tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	request := "GET /healthz HTTP/1.1\r\nHost: x\r\nX-Pad: " + strings.Repeat("a", 64<<10) + "\r\n\r\n"
	if _, err = conn.Write([]byte(request)); err != nil {
		t.Fatal(err)
	}
	status, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(status, "431") {
		t.Errorf("status line %q, want 431 Request Header Fields Too Large", status)
	}
}

// The answers list meetings and their join links: no cache may keep them,
// and no browser may read them as anything but JSON.
func TestHandler_AnswersAreNotCachedOrSniffed(t *testing.T) {
	h := Handler(fake_source{status: engine.StatusOK, last: time.Now()}, time.Now)
	for _, path := range []string{"/healthz", "/next"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options = %q", path, got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s: Cache-Control = %q", path, got)
		}
	}
}

// A web page that rebinds its own name to 127.0.0.1 must not read /next.
func TestLoopbackHostsOnly(t *testing.T) {
	h := loopback_hosts_only(Handler(fake_source{status: engine.StatusOK, last: time.Now()}, time.Now))
	cases := map[string]int{
		"localhost:8080":      http.StatusOK,
		"LOCALHOST.":          http.StatusOK,
		"app.localhost:8080":  http.StatusOK,
		"127.0.0.1:8080":      http.StatusOK,
		"127.1.2.3":           http.StatusOK,
		"[::1]:8080":          http.StatusOK,
		"::1":                 http.StatusOK,
		"attacker.example":    http.StatusMisdirectedRequest,
		"attacker.example:80": http.StatusMisdirectedRequest,
		"localhost.example":   http.StatusMisdirectedRequest,
		"192.168.1.5:8080":    http.StatusMisdirectedRequest,
		"":                    http.StatusMisdirectedRequest,
	}
	for host, want := range cases {
		req := httptest.NewRequest(http.MethodGet, "/next", nil)
		req.Host = host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("Host %q: %d, want %d", host, rec.Code, want)
		}
	}
}
