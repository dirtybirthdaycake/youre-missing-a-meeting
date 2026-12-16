// Package updater checks the GitHub releases API for newer versions of ymm,
// downloads the release for the running platform, verifies it against the
// SHA-256 in its signed checksum manifest and installs it.
package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

// releases_api is the GitHub releases endpoint. Tests override this to use a local server.
var releases_api = "https://api.github.com/repos/dirtybirthdaycake/youre-missing-a-meeting/releases/latest"

// ReleasesPage is where people can download a release by hand.
const ReleasesPage = "https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/latest"

// Asset is one downloadable file of a release.
type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

// Release is the part of a GitHub release the updater uses.
type Release struct {
	Tag    string  `json:"tag_name"`
	URL    string  `json:"html_url"`
	Assets []Asset `json:"assets"`
}

// asset_named returns the asset called name.
func (r Release) asset_named(name string) (Asset, bool) {
	for _, a := range r.Assets {
		if a.Name == name {
			return a, true
		}
	}
	return Asset{}, false
}

// http_client is shared by the requests the updater makes for release
// metadata, the checksum manifest and its bundle. Its timeout covers the
// whole exchange, the body included. The update archive is fetched with
// download_client instead (download.go).
var http_client = &http.Client{Timeout: 10 * time.Minute}

// download_client fetches the update archive. It has no Timeout of its own:
// http.Client.Timeout covers reading the body too, so a large update on a
// slow link was cut off after ten minutes (#210). A download that stops
// making progress is given up by the stall guard in download.go instead.
var download_client = &http.Client{}

// LatestTag fetches the latest release tag (e.g. "v1.2.3") from GitHub.
func LatestTag() (string, error) {
	return latest_tag_from_url(releases_api)
}

func latest_tag_from_url(api_url string) (string, error) {
	rel, err := fetch_release(context.Background(), api_url)
	if err != nil {
		return "", err
	}
	return rel.Tag, nil
}

// LatestRelease fetches the latest published release. GitHub leaves drafts
// and pre-releases out of this endpoint.
func LatestRelease(ctx context.Context) (Release, error) {
	return fetch_release(ctx, releases_api)
}

func fetch_release(ctx context.Context, api_url string) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api_url, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ymm-updater")

	resp, err := http_client.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("github API: HTTP %d", resp.StatusCode)
	}

	var rel Release
	if err = json.NewDecoder(io.LimitReader(resp.Body, max_release_bytes)).Decode(&rel); err != nil {
		return Release{}, err
	}
	return rel, nil
}

// max_release_bytes caps the release description read from the GitHub API:
// a release with its assets is a few tens of kilobytes, and an answer read
// whole would otherwise hold whatever the server sends for 15 seconds.
const max_release_bytes = 4 << 20

// IsNewer reports whether latest is a strictly newer semantic version than
// current. current is the version ldflags variable (e.g. "1.2.3" or "dev");
// anything that is not a valid version never triggers an update. Pre-release
// ordering applies, so a final release is offered to its release candidates.
func IsNewer(latest, current string) bool {
	latest_v := "v" + strings.TrimPrefix(strings.TrimSpace(latest), "v")
	current_v := "v" + strings.TrimPrefix(strings.TrimSpace(current), "v")
	if !semver.IsValid(latest_v) || !semver.IsValid(current_v) {
		return false
	}
	return semver.Compare(latest_v, current_v) > 0
}
