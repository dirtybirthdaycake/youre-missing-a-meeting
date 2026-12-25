package calendar

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	cases := []struct{ in, want string }{
		{"webcal://example.com/cal.ics", "https://example.com/cal.ics"},
		{"https://example.com/cal.ics", "https://example.com/cal.ics"},
		{"http://example.com/cal.ics", "http://example.com/cal.ics"},
		{"webcal://host/path?token=x", "https://host/path?token=x"},
	}
	for _, c := range cases {
		got := normalize_url(c.in)
		if got != c.want {
			t.Errorf("normalize_url(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestIsHTMLPage(t *testing.T) {
	cases := []struct {
		body string
		want bool
	}{
		{"<!doctype html><html>", true},
		{"<!DOCTYPE HTML><html>", true},
		{"<html><head>", true},
		{"BEGIN:VCALENDAR\r\n", false},
		{"", false},
		{"   <!doctype html>", true},
	}
	for _, c := range cases {
		got := is_html_page([]byte(c.body))
		if got != c.want {
			t.Errorf("is_html_page(%q) = %v, want %v", c.body, got, c.want)
		}
	}
}

func TestMin(t *testing.T) {
	if min(3, 5) != 3 {
		t.Error("min(3,5) should be 3")
	}
	if min(5, 3) != 3 {
		t.Error("min(5,3) should be 3")
	}
	if min(4, 4) != 4 {
		t.Error("min(4,4) should be 4")
	}
}

func TestFetch_OK(t *testing.T) {
	body := "BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	got, err := Fetch(context.Background(), srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != body {
		t.Errorf("unexpected body: %q", string(got))
	}
}

func TestFetch_HTMLReject(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<!doctype html><html><body>login</body></html>"))
	}))
	defer srv.Close()

	_, err := Fetch(context.Background(), srv.URL, nil)
	if err == nil {
		t.Error("expected error for HTML response")
	}
}

func TestFetch_NonOKStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	_, err := Fetch(context.Background(), srv.URL, nil)
	if err == nil {
		t.Error("expected error for 401 status")
	}
}

func TestFetch_BearerAuth(t *testing.T) {
	var got_header string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got_header = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"))
	}))
	defer srv.Close()

	_, err := Fetch(context.Background(), srv.URL, &FetchAuth{BearerToken: "mytoken"})
	if err != nil {
		t.Fatal(err)
	}
	if got_header != "Bearer mytoken" {
		t.Errorf("expected Authorization: Bearer mytoken, got %q", got_header)
	}
}

func TestFetch_BasicAuth(t *testing.T) {
	var got_user, got_pass string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got_user, got_pass, _ = r.BasicAuth()
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"))
	}))
	defer srv.Close()

	_, err := Fetch(context.Background(), srv.URL, &FetchAuth{Username: "alice", Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if got_user != "alice" || got_pass != "secret" {
		t.Errorf("expected alice/secret, got %q/%q", got_user, got_pass)
	}
}

func TestFetch_BearerTakesPriorityOverBasic(t *testing.T) {
	var got_header string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got_header = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"))
	}))
	defer srv.Close()

	_, err := Fetch(context.Background(), srv.URL, &FetchAuth{
		BearerToken: "tok",
		Username:    "user",
		Password:    "pass",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got_header != "Bearer tok" {
		t.Errorf("bearer should take priority, got %q", got_header)
	}
}

// Fetch returns an error when the server is unreachable (network error).
func TestFetch_NetworkError(t *testing.T) {
	_, err := Fetch(context.Background(), "http://127.0.0.1:1/cal.ics", nil)
	if err == nil {
		t.Error("expected error for unreachable server")
	}
}

func TestFetch_WebcalURL(t *testing.T) {
	// normalize_url converts webcal:// → https://, so we can only test the
	// normalization step in isolation here; end-to-end against an http test
	// server is not useful because the scheme will be rewritten to https.
	got := normalize_url("webcal://example.com/cal.ics")
	if got != "https://example.com/cal.ics" {
		t.Errorf("normalize_url(webcal) = %q, want https://example.com/cal.ics", got)
	}
}

func TestFetch_OversizedFeedIsAnError(t *testing.T) {
	big := strings.Repeat("X", max_body_bytes+1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(big))
	}))
	defer srv.Close()
	if _, err := Fetch(context.Background(), srv.URL, nil); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("want an oversize error, got %v", err)
	}

	exact := strings.Repeat("X", max_body_bytes)
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(exact))
	}))
	defer srv2.Close()
	if body, err := Fetch(context.Background(), srv2.URL, nil); err != nil || len(body) != max_body_bytes {
		t.Fatalf("a feed at the limit must be read: %v", err)
	}
}

func TestFetchConditional_SendsValidatorsAnd304(t *testing.T) {
	const etag = `"abc"`
	const stamp = "Wed, 09 Dec 2026 10:00:00 GMT"
	var got_etag, got_since string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got_etag = r.Header.Get("If-None-Match")
		got_since = r.Header.Get("If-Modified-Since")
		if got_etag == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		w.Header().Set("Last-Modified", stamp)
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"))
	}))
	defer srv.Close()

	body, next, not_modified, err := FetchConditional(context.Background(), srv.URL, nil, Validators{})
	if err != nil || not_modified || len(body) == 0 {
		t.Fatalf("first: %q %v %v", body, not_modified, err)
	}
	if got_etag != "" || got_since != "" {
		t.Errorf("first request sent validators: %q %q", got_etag, got_since)
	}
	if next.ETag != etag || next.LastModified != stamp {
		t.Errorf("validators = %+v", next)
	}

	body, again, not_modified, err := FetchConditional(context.Background(), srv.URL, nil, next)
	if err != nil || !not_modified || body != nil {
		t.Fatalf("second: %q %v %v", body, not_modified, err)
	}
	if got_etag != etag || got_since != stamp {
		t.Errorf("second request headers: %q %q", got_etag, got_since)
	}
	if again != next {
		t.Errorf("304 validators = %+v, want %+v", again, next)
	}
}

// A 304 to a request that sent no validators is not a valid answer.
func TestFetchConditional_Unasked304IsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotModified)
	}))
	defer srv.Close()
	if _, _, _, err := FetchConditional(context.Background(), srv.URL, nil, Validators{}); err == nil {
		t.Error("want an error")
	}
}
