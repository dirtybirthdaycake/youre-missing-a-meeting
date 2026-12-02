package updater

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func TestLatestTag_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := json.Marshal(map[string]string{"tag_name": "v1.0.0"})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	orig := releasesAPI
	releasesAPI = srv.URL
	defer func() { releasesAPI = orig }()

	got, err := LatestTag()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "v1.0.0" {
		t.Errorf("want v1.0.0, got %q", got)
	}
}

func TestLatestTag_NonOKStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	_, err := latestTagFromURL(srv.URL)
	if err == nil {
		t.Error("expected error for 404 response")
	}
}

func TestLatestTag_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not json"))
	}))
	defer srv.Close()

	_, err := latestTagFromURL(srv.URL)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestLatestTag_NetworkError(t *testing.T) {
	_, err := latestTagFromURL("http://127.0.0.1:1")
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
