package main

import (
	"testing"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func TestKeepMute(t *testing.T) {
	current := []config.CalendarConfig{{URL: "a", Muted: true}, {URL: "b"}}
	edited := []config.CalendarConfig{{URL: "b", Muted: true}, {URL: "a"}, {URL: "c", Muted: true}}
	got := keep_mute(edited, current)
	if got[0].Muted || !got[1].Muted || !got[2].Muted {
		t.Errorf("keep_mute = %+v", got)
	}
	if !edited[0].Muted {
		t.Error("the input slice must not be changed")
	}
}
