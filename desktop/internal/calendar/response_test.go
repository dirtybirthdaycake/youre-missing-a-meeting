package calendar

import (
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func by_uid(t *testing.T, name string) map[string]Meeting {
	t.Helper()
	meetings, err := Parse(loadTestdata(t, name), 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]Meeting{}
	for _, m := range meetings {
		out[m.UID] = m
	}
	return out
}

func TestParse_OwnerResponse(t *testing.T) {
	got := by_uid(t, "invites_google.ics")
	want := map[string]Response{
		"accepted@test":   ResponseAccepted,
		"pending@test":    ResponseNeedsAction,
		"maybe@test":      ResponseTentative,
		"declined@test":   ResponseDeclined,
		"mine@test":       ResponseAccepted,
		"nopartstat@test": ResponseNeedsAction,
		"solo@test":       ResponseUnknown,
	}
	for uid, r := range want {
		if got[uid].Response != r {
			t.Errorf("%s: Response = %d, want %d", uid, got[uid].Response, r)
		}
	}
}

func TestParse_OutlookTentativeIsNotFree(t *testing.T) {
	got := by_uid(t, "invites_outlook.ics")
	pending := got["outlook-pending@test"]
	if pending.ShowAs != ShowAsTentative || pending.Response != ResponseUnknown || pending.accepted(pending.Response) {
		t.Errorf("pending = %+v, want a tentative meeting not yet accepted", pending)
	}
	busy := got["outlook-busy@test"]
	if busy.ShowAs != ShowAsBusy || !busy.accepted(busy.Response) {
		t.Errorf("busy = %+v, want an accepted busy meeting", busy)
	}
}

func TestCalendarOwnerNeedsAnAddress(t *testing.T) {
	for name, want := range map[string]bool{"me@example.com": true, "Work": false, "@x": false, "a@": false, "a b@c": false} {
		if is_address(name) != want {
			t.Errorf("is_address(%q) = %v, want %v", name, !want, want)
		}
	}
	if parse_partstat("delegated") != ResponseUnknown {
		t.Error("an unknown PARTSTAT is unknown")
	}
}

func TestIsRemindable_Responses(t *testing.T) {
	start := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	meeting := func(r Response, show ShowAs) Meeting {
		return Meeting{Start: start, End: start.Add(time.Hour), Response: r, ShowAs: show}
	}
	all := config.CalendarConfig{SkipFree: true}
	only := config.CalendarConfig{SkipFree: true, OnlyAccepted: true}
	cases := []struct {
		name      string
		m         Meeting
		all, only bool
	}{
		{"accepted", meeting(ResponseAccepted, ShowAsBusy), true, true},
		{"not answered", meeting(ResponseNeedsAction, ShowAsBusy), true, false},
		{"not answered, marked free", meeting(ResponseNeedsAction, ShowAsFree), true, false},
		{"tentative", meeting(ResponseTentative, ShowAsBusy), true, false},
		{"declined", meeting(ResponseDeclined, ShowAsBusy), false, false},
		{"unknown busy", meeting(ResponseUnknown, ShowAsBusy), true, true},
		{"unknown outlook tentative", meeting(ResponseUnknown, ShowAsTentative), true, false},
		{"accepted but free", meeting(ResponseAccepted, ShowAsFree), false, false},
	}
	for _, c := range cases {
		if got := IsRemindable(c.m, all); got != c.all {
			t.Errorf("%s: remindable = %v with unaccepted on, want %v", c.name, got, c.all)
		}
		if got := IsRemindable(c.m, only); got != c.only {
			t.Errorf("%s: remindable = %v with only accepted, want %v", c.name, got, c.only)
		}
	}
}
