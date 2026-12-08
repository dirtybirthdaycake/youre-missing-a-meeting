package widgets

import (
	"strings"
	"testing"
)

func TestShortName(t *testing.T) {
	if got := ShortName("Work", 24); got != "Work" {
		t.Errorf("short name changed: %q", got)
	}
	long := strings.Repeat("é", 40)
	got := ShortName(long, 24)
	if r := []rune(got); len(r) != 24 || r[23] != '…' {
		t.Errorf("long name = %q", got)
	}
}
