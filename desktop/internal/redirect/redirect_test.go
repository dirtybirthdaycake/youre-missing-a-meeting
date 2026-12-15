package redirect

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

// destination answers 200 and counts the requests sent to it.
func destination(t *testing.T) (*httptest.Server, *int32) {
	t.Helper()
	hits := new(int32)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(hits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv, hits
}

// send GETs url with the policy, and reports the final response and error.
func send(t *testing.T, srv *httptest.Server, url string, sensitive bool) (*http.Response, error) {
	t.Helper()
	client := srv.Client()
	client.CheckRedirect = Check(sensitive)
	resp, err := client.Get(url)
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	return resp, err
}

func redirecting(t *testing.T, to string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, to, http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// A redirect that leaks nothing is followed.
func TestCheck_FollowsHarmlessRedirect(t *testing.T) {
	dest, hits := destination(t)
	source := redirecting(t, dest.URL)

	resp, err := send(t, source, source.URL, false) //nolint:bodyclose // send closes the body
	if err != nil {
		t.Fatalf("redirect refused: %v", err)
	}
	if resp.StatusCode != http.StatusOK || atomic.LoadInt32(hits) != 1 {
		t.Errorf("status %d, %d requests at the destination; want 200 and 1", resp.StatusCode, *hits)
	}
}

// A request with credentials or private headers is not sent on to another
// host (#208).
func TestCheck_RefusesAnotherHostWhenSensitive(t *testing.T) {
	dest, hits := destination(t)
	source := redirecting(t, dest.URL)

	_, err := send(t, source, source.URL, true) //nolint:bodyclose // send closes the body
	if err == nil || !strings.Contains(err.Error(), "refused a redirect to another host") {
		t.Fatalf("err = %v, want the host change refused", err)
	}
	if atomic.LoadInt32(hits) != 0 {
		t.Errorf("the destination received %d requests", *hits)
	}
	// http.Client wraps the refusal with the URL it was about to request;
	// the refusal itself names no URL. Callers unwrap it before logging.
	var url_err *url.Error
	if !errors.As(err, &url_err) || strings.Contains(url_err.Err.Error(), dest.URL) {
		t.Errorf("the refusal itself names a URL: %v", err)
	}
}

// A step down from https to http is refused even for a request with
// nothing sensitive: with credentials, Go would keep them on this path.
func TestCheck_RefusesStepDownToHTTP(t *testing.T) {
	dest, hits := destination(t)
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, dest.URL, http.StatusFound)
	}))
	t.Cleanup(secure.Close)

	_, err := send(t, secure, secure.URL, false) //nolint:bodyclose // send closes the body
	if err == nil || !strings.Contains(err.Error(), "refused a redirect from https to http") {
		t.Fatalf("err = %v, want the downgrade refused", err)
	}
	if atomic.LoadInt32(hits) != 0 {
		t.Errorf("the http destination received %d requests", *hits)
	}
}

// A redirect loop ends.
func TestCheck_StopsALoop(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		http.Redirect(w, r, "/again", http.StatusFound)
	}))
	t.Cleanup(srv.Close)

	_, err := send(t, srv, srv.URL, false) //nolint:bodyclose // send closes the body
	if err == nil || !strings.Contains(err.Error(), "stopped after 10 redirects") {
		t.Fatalf("err = %v, want it to stop after ten redirects", err)
	}
	if got := atomic.LoadInt32(&hits); got != 10 {
		t.Errorf("%d requests; want 10: the first and nine redirects", got)
	}
}

// The URL that redirected is not sent on as the Referer: a secret calendar
// address (.../private-<token>/basic.ics) or a webhook URL is the secret.
func TestCheck_SendsNoReferer(t *testing.T) {
	referer := make(chan string, 1)
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		referer <- r.Header.Get("Referer")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(dest.Close)
	source := redirecting(t, dest.URL+"/feed.ics")

	resp, err := send(t, source, source.URL+"/private-s3cret/basic.ics?token=s3cret", false) //nolint:bodyclose // send closes the body
	if err != nil {
		t.Fatalf("redirect refused: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if got := <-referer; got != "" {
		t.Errorf("the destination was sent Referer %q", got)
	}
}

// A 301/302/303 turns a POST into a bodiless GET; a 307/308 keeps it.
func TestCheck_RefusesARedirectThatDropsThePost(t *testing.T) {
	dst, hits := destination(t)
	for _, tc := range []struct {
		code   int
		follow bool
	}{
		{http.StatusMovedPermanently, false},
		{http.StatusFound, false},
		{http.StatusSeeOther, false},
		{http.StatusTemporaryRedirect, true},
		{http.StatusPermanentRedirect, true},
	} {
		src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, dst.URL, tc.code)
		}))
		client := src.Client()
		client.CheckRedirect = Check(false)
		before := atomic.LoadInt32(hits)
		resp, err := client.Post(src.URL, "application/json", strings.NewReader("{}"))
		if resp != nil {
			_ = resp.Body.Close()
		}
		src.Close()
		followed := atomic.LoadInt32(hits) > before
		if followed != tc.follow || (err == nil) != tc.follow {
			t.Errorf("%d: followed %v, err %v; want follow %v", tc.code, followed, err, tc.follow)
		}
		if err != nil && !strings.Contains(err.Error(), "POST became GET") {
			t.Errorf("%d: error %v does not say why", tc.code, err)
		}
	}
}
