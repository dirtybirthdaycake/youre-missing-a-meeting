package tray

import "testing"

func TestTrayIcon(t *testing.T) {
	cases := []struct {
		paused, alerted bool
		want            icon_state
	}{
		{false, false, icon_normal},
		{false, true, icon_alerted},
		{true, false, icon_paused},
		{true, true, icon_paused},
	}
	for _, c := range cases {
		if got := tray_icon(c.paused, c.alerted); got != c.want {
			t.Errorf("tray_icon(paused=%v, alerted=%v) = %v, want %v", c.paused, c.alerted, got, c.want)
		}
	}
}
