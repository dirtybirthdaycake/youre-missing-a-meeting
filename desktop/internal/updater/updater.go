// Package updater checks the GitHub releases API for newer versions of ymm.
package updater

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

// releasesAPI is the GitHub releases endpoint. Tests override this to use a local server.
var releasesAPI = "https://api.github.com/repos/dirtybirthdaycake/youre-missing-a-meeting/releases/latest"

// LatestTag fetches the latest release tag (e.g. "v1.2.3") from GitHub.
// Returns an empty string on any error so callers can treat it as "no update".
func LatestTag() (string, error) {
	return latestTagFromURL(releasesAPI)
}

func latestTagFromURL(api_url string) (string, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodGet, api_url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ymm-updater")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("github API: HTTP %d", resp.StatusCode)
	}

	var body struct {
		TagName string `json:"tag_name"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}
	return body.TagName, nil
}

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
