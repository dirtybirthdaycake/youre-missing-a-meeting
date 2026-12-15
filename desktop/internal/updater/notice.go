package updater

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/atomicfile"
)

// NoticeFileName is the file in the state directory that remembers an
// install across the restart it causes.
const NoticeFileName = "update-notice.json"

// release_tag_page is the web page of one release, without its tag.
const release_tag_page = "https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/tag/"

// Notice is written just before the app quits to install an update. The
// next start reads it: when the running version is To, the install worked
// and the user is told so until they acknowledge it; otherwise the install
// did not happen, and Failed keeps the app from installing To on its own
// again (a failing install must not restart the app at every start).
type Notice struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Failed bool   `json:"failed,omitempty"`
}

// max_notice_bytes caps what LoadNotice reads; the file holds two tags.
const max_notice_bytes = 4 << 10

// SaveNotice writes n to path.
func SaveNotice(path string, n Notice) error {
	data, err := json.Marshal(n)
	if err != nil {
		return err
	}
	return atomicfile.WriteFile(path, data, 0o600)
}

// LoadNotice reads the notice at path. A missing file is no notice: ok is
// false and err nil. A file that cannot be read as a notice is an error.
func LoadNotice(path string) (n Notice, ok bool, err error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Notice{}, false, nil
	}
	if err != nil {
		return Notice{}, false, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, max_notice_bytes+1))
	if err != nil {
		return Notice{}, false, err
	}
	if len(data) > max_notice_bytes {
		return Notice{}, false, errors.New("update notice is too large")
	}
	if err = json.Unmarshal(data, &n); err != nil {
		return Notice{}, false, err
	}
	if n.To == "" {
		return Notice{}, false, errors.New("update notice names no version")
	}
	return n, true, nil
}

// ClearNotice deletes the notice at path; a missing file is not an error.
func ClearNotice(path string) error {
	err := os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Installed reports whether n describes an install that put current in
// place: To and current name the same version, with or without the "v".
func (n Notice) Installed(current string) bool {
	return same_version(n.To, current)
}

// ReleaseURL is the web page of the release n installed.
func (n Notice) ReleaseURL() string {
	return release_tag_page + "v" + strings.TrimPrefix(strings.TrimSpace(n.To), "v")
}

// same_version compares two version strings, ignoring a leading "v".
func same_version(a, b string) bool {
	a = strings.TrimPrefix(strings.TrimSpace(a), "v")
	b = strings.TrimPrefix(strings.TrimSpace(b), "v")
	return a != "" && a == b
}
