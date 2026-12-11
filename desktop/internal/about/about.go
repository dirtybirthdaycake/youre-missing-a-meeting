// Package about holds the text shown on the About pane: the license and how
// the app was made.
package about

import (
	_ "embed"
	"strings"
)

// License is the app's MIT license, a copy of LICENSE at the repository
// root (a test keeps the two in step).
//
//go:embed LICENSE.txt
var License string

// LicenseName is the license's short name.
const LicenseName = "MIT License"

// Copyright returns the license's copyright line.
func Copyright() string {
	for _, line := range strings.Split(License, "\n") {
		if strings.HasPrefix(line, "Copyright") {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

// AuthorshipTitle heads the authorship card.
const AuthorshipTitle = "Human software, written by AI"

// Authorship explains how the app was made. The point it makes is that this
// is human software: a person decided what it does and stands behind it, and
// an AI wrote the code.
var Authorship = []string{
	"You're Missing a Meeting is human software. A career professional software " +
		"developer came up with it, wrote its requirements, made the design calls " +
		"and reviewed every change before it shipped.",
	"The code itself was written by AI: Claude, a model made by Anthropic, wrote " +
		"the Go, the tests and the build tooling from that developer's direction.",
	"The intent, the judgement and the accountability are human. The typing was AI.",
}

// FontCredits names the bundled fonts and their license.
const FontCredits = "Inter and JetBrains Mono (SIL OFL 1.1)" //nolint:gosec // G101: a font license, not a credential

// Project links.
const (
	SourceURL = "https://github.com/dirtybirthdaycake/youre-missing-a-meeting"
	IssuesURL = "https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/new/choose"
)
