package main

import (
	"log"
	"strings"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

// start_notice is what the notice an install left means for this start.
type start_notice struct {
	// updated is the version the install put in place ("v1.2.3"), when this
	// is it and the user has not acknowledged it yet.
	updated string
	// release_url is that release's "What's new" page.
	release_url string
	// failed is a newer release whose install did not happen; it is not
	// installed again without the user's click.
	failed string
}

// read_update_notice reads the notice at path and decides what this start
// of version current shows. A notice for this version stays until the user
// acknowledges it, so it is shown again at each start until then. A notice
// for a newer version means the install did not happen; it is kept, marked
// failed, so that release waits for a click. Any other notice is stale and
// removed.
func read_update_notice(path, current string) start_notice {
	n, ok, err := updater.LoadNotice(path)
	if err != nil {
		log.Printf("updater: read update notice: %v", err)
		clear_notice(path)
		return start_notice{}
	}
	if !ok {
		return start_notice{}
	}
	switch {
	case n.Installed(current):
		return start_notice{updated: tag_of(n.To), release_url: n.ReleaseURL()}
	case updater.IsNewer(n.To, current):
		if !n.Failed {
			log.Printf("updater: the install of %s did not happen; it will wait for a click", n.To)
			n.Failed = true
			if err = updater.SaveNotice(path, n); err != nil {
				log.Printf("updater: save update notice: %v", err)
			}
		}
		return start_notice{failed: n.To}
	default:
		clear_notice(path)
		return start_notice{}
	}
}

// acknowledge_notice removes the notice at path once the user has clicked
// it, unless it now names another release (an install that started since).
func acknowledge_notice(path, tag string) {
	n, ok, err := updater.LoadNotice(path)
	if err != nil || (ok && tag_of(n.To) != tag) {
		return
	}
	clear_notice(path)
}

// record_install writes the notice that the next start reads, just before
// the app quits to install to.
func record_install(path, from, to string) {
	if err := updater.SaveNotice(path, updater.Notice{From: from, To: to}); err != nil {
		log.Printf("updater: save update notice: %v", err)
	}
}

func clear_notice(path string) {
	if err := updater.ClearNotice(path); err != nil {
		log.Printf("updater: remove update notice: %v", err)
	}
}

// tag_of spells a version as a release tag: "1.2.3" and "v1.2.3" are both
// "v1.2.3".
func tag_of(version string) string {
	return "v" + strings.TrimPrefix(strings.TrimSpace(version), "v")
}
