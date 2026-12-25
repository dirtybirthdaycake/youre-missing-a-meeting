package clockfmt

import (
	"sync"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// set_for_test sets the format for one test and puts back 12-hour, the default.
func set_for_test(t *testing.T, on bool) {
	t.Helper()
	Set24h(on)
	t.Cleanup(func() { Set24h(false) })
}

func TestClock(t *testing.T) {
	at := time.Date(2026, 12, 16, 15, 4, 0, 0, time.UTC)
	morning := time.Date(2026, 12, 16, 9, 30, 0, 0, time.UTC)

	set_for_test(t, false)
	if Uses24h() || Layout() != "3:04 PM" {
		t.Errorf("default should be 12-hour, got layout %q", Layout())
	}
	if got := Clock(at); got != "3:04 PM" {
		t.Errorf("12-hour Clock = %q", got)
	}
	if got := Range(morning, at); got != "9:30 AM–3:04 PM" {
		t.Errorf("12-hour Range = %q", got)
	}

	set_for_test(t, true)
	if !Uses24h() || Layout() != "15:04" {
		t.Errorf("24-hour layout %q", Layout())
	}
	if got := Clock(at); got != "15:04" {
		t.Errorf("24-hour Clock = %q", got)
	}
	if got := Range(morning, at); got != "09:30–15:04" {
		t.Errorf("24-hour Range = %q", got)
	}
}

func TestResolve(t *testing.T) {
	yes := func() bool { return true }
	no := func() bool { return false }
	cases := []struct {
		f      config.TimeFormat
		system func() bool
		want   bool
	}{
		{config.TimeFormat12h, yes, false},
		{config.TimeFormat24h, no, true},
		{config.TimeFormatSystem, yes, true},
		{config.TimeFormatSystem, no, false},
		{"bogus", yes, true},
	}
	for _, c := range cases {
		if got := Resolve(c.f, c.system); got != c.want {
			t.Errorf("Resolve(%q) = %v, want %v", c.f, got, c.want)
		}
	}
}

func TestApply(t *testing.T) {
	t.Cleanup(func() { Set24h(false) })
	Apply(config.TimeFormat24h)
	if !Uses24h() {
		t.Error("Apply(24h)")
	}
	Apply(config.TimeFormat12h)
	if Uses24h() {
		t.Error("Apply(12h)")
	}
	Apply(config.TimeFormatSystem)
	if Uses24h() != system_24h() {
		t.Error("Apply(system) should follow the system")
	}
}

func TestClock_ConcurrentUse(t *testing.T) {
	t.Cleanup(func() { Set24h(false) })
	at := time.Date(2026, 12, 16, 15, 4, 0, 0, time.UTC)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for range 200 {
				Set24h(i%2 == 0)
				if got := Clock(at); got != "3:04 PM" && got != "15:04" {
					t.Errorf("torn format %q", got)
				}
			}
		})
	}
	wg.Wait()
}
