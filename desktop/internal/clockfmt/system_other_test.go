//go:build !windows && !darwin

package clockfmt

import "testing"

func TestDetectSystem24h_FollowsEnvironment(t *testing.T) {
	t.Setenv("LC_ALL", "de_DE.UTF-8")
	if !detect_system_24h() {
		t.Error("de_DE should give 24-hour times")
	}
	t.Setenv("LC_ALL", "en_US.UTF-8")
	if detect_system_24h() {
		t.Error("en_US should give 12-hour times")
	}
}
