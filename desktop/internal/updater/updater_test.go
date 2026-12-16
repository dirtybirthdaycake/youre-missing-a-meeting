package updater

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsNewer_SameVersion(t *testing.T) {
	if IsNewer("v1.2.3", "1.2.3") {
		t.Error("same version should not be newer")
	}
}

func TestIsNewer_NewerVersion(t *testing.T) {
	if !IsNewer("v1.2.4", "1.2.3") {
		t.Error("v1.2.4 should be newer than 1.2.3")
	}
}

func TestIsNewer_Ordering(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.1.0", "0.2.0-rc1", false},
		{"v0.1.0", "0.1.0-rc1", true},
		{"v0.1.0-rc2", "0.1.0-rc1", true},
		{"v1.10.0", "1.9.0", true},
		{"v1.2.3", "v1.2.4", false},
		{"not-a-version", "1.0.0", false},
	}
	for _, c := range cases {
		if got := IsNewer(c.latest, c.current); got != c.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

func TestIsNewer_EmptyLatest(t *testing.T) {
	if IsNewer("", "1.0.0") {
		t.Error("empty latest should not be newer")
	}
}

func TestIsNewer_DevBuild(t *testing.T) {
	if IsNewer("v1.2.3", "dev") {
		t.Error("dev build should never trigger update")
	}
}

func TestIsNewer_EmptyCurrent(t *testing.T) {
	if IsNewer("v1.2.3", "") {
		t.Error("empty current should not trigger update")
	}
}

func TestLatestRelease_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := json.Marshal(map[string]string{"tag_name": "v1.0.0"})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	orig := releases_api
	releases_api = srv.URL
	defer func() { releases_api = orig }()

	got, err := LatestRelease(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Tag != "v1.0.0" {
		t.Errorf("want v1.0.0, got %q", got.Tag)
	}
}

func TestLatestRelease_NonOKStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	_, err := fetch_release(context.Background(), srv.URL)
	if err == nil {
		t.Error("expected error for 404 response")
	}
}

func TestLatestRelease_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not json"))
	}))
	defer srv.Close()

	_, err := fetch_release(context.Background(), srv.URL)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestLatestRelease_NetworkError(t *testing.T) {
	_, err := fetch_release(context.Background(), "http://127.0.0.1:1")
	if err == nil {
		t.Error("expected error for unreachable server")
	}
}

func TestIsNewer_ComparesVersions(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.2.0", "0.1.0", true},
		{"v0.1.0", "0.1.0", false},
		{"v0.1.0", "0.2.0", false}, // running something newer than the latest release
		{"v0.10.0", "0.9.3", true},
		{"v1.0.0", "0.1.0-SNAPSHOT-abc123", true},
		{"nightly", "0.1.0", false},
	}
	for _, c := range cases {
		if got := IsNewer(c.latest, c.current); got != c.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

func TestLatestRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v2.0.0",
			"html_url": "https://example.com/v2.0.0",
			"assets":   []map[string]any{{"name": "a", "browser_download_url": "https://example.com/a", "size": 3}},
		})
	}))
	defer srv.Close()
	old := releases_api
	releases_api = srv.URL
	defer func() { releases_api = old }()
	rel, err := LatestRelease(t.Context())
	if err != nil || rel.Tag != "v2.0.0" || rel.URL == "" || len(rel.Assets) != 1 || rel.Assets[0].Size != 3 {
		t.Errorf("LatestRelease = %+v, %v", rel, err)
	}
	if minimum(2, 1) != 1 || minimum(1, 2) != 1 {
		t.Error("minimum")
	}
}

// An answer past max_release_bytes is refused rather than read whole.
func TestFetchRelease_RefusesAHugeAnswer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"tag_name":"v9.9.9","body":"`)
		chunk := strings.Repeat("a", 1<<20)
		for range 2 * max_release_bytes >> 20 {
			if _, err := io.WriteString(w, chunk); err != nil {
				return
			}
		}
		_, _ = io.WriteString(w, `"}`)
	}))
	defer srv.Close()
	if _, err := fetch_release(context.Background(), srv.URL); err == nil {
		t.Fatal("a release answer twice the cap was read")
	}
	small := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"tag_name":"v9.9.9"}`)
	}))
	defer small.Close()
	rel, err := fetch_release(context.Background(), small.URL)
	if err != nil || rel.Tag != "v9.9.9" {
		t.Fatalf("a normal answer: %+v, %v", rel, err)
	}
}
