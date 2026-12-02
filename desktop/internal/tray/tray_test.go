package tray

import (
	"testing"
	"unicode/utf8"
)

func TestTruncate(t *testing.T) {
	cases := []struct {
		in   string
		max  int
		want string
	}{
		{"Standup", 10, "Standup"},
		{"Quarterly planning review", 10, "Quarterly…"},
		{"Réunion d'équipe hebdomadaire", 10, "Réunion d…"},
		{"週次ミーティング定例会議です", 6, "週次ミーテ…"},
	}
	for _, c := range cases {
		got := truncate(c.in, c.max)
		if got != c.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
		}
		if !utf8.ValidString(got) {
			t.Errorf("truncate(%q, %d) produced invalid UTF-8", c.in, c.max)
		}
	}
}
