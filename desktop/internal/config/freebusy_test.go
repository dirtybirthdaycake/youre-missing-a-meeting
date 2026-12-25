package config

import (
	"strings"
	"testing"
	"time"
)

func TestParseLabelRules(t *testing.T) {
	got := parse_label_rules("Tue 10:00=Sprint planning; monday 09:30/15=Standup; bad; Xyz 10:00=Nope; Fri 25:00=Nope; Wed 10:00=")
	want := []LabelRule{
		{Weekday: time.Tuesday, Hour: 10, Minute: 0, Label: "Sprint planning"},
		{Weekday: time.Monday, Hour: 9, Minute: 30, DurationMinutes: 15, Label: "Standup"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d rules, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("rule %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestFormatLabelRules_RoundTrips(t *testing.T) {
	rules := []LabelRule{
		{Weekday: time.Tuesday, Hour: 10, Minute: 0, DurationMinutes: 60, Label: "Sprint planning"},
		{Weekday: time.Sunday, Hour: 7, Minute: 5, Label: "Run"},
	}
	text := format_label_rules(rules)
	if text != "Tue 10:00/60=Sprint planning; Sun 07:05=Run" {
		t.Errorf("format_label_rules = %q", text)
	}
	back := parse_label_rules(text)
	if len(back) != 2 || back[0] != rules[0] || back[1] != rules[1] {
		t.Errorf("round trip = %+v", back)
	}
}

func TestParseFreeBusyMode(t *testing.T) {
	cases := map[string]FreeBusyMode{"": FreeBusyAuto, "auto": FreeBusyAuto, "ON": FreeBusyOn, " off ": FreeBusyOff, "maybe": FreeBusyAuto}
	for in, want := range cases {
		if got := parse_free_busy_mode(in); got != want {
			t.Errorf("parse_free_busy_mode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFreeBusySettings_LoadAndSave(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://cal1.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_FREEBUSY=on\n" +
		"OUTLOOK_ALERTS_CALENDAR_LABELS=Tue 10:00=Sprint planning\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_URL=https://cal2.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_FREEBUSY=off\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_FREEBUSY_INCLUDE_AWAY=true\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_FREEBUSY_FIRST_ONLY=true\n" +
		"OUTLOOK_ALERTS_CALENDAR_3_URL=https://cal3.example.com/cal.ics\n"
	ef, s, err := LoadSettingsFromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	c1, c2, c3 := s.Calendars[0], s.Calendars[1], s.Calendars[2]
	if c1.FreeBusy != FreeBusyOn || len(c1.Labels) != 1 || c1.Labels[0].Label != "Sprint planning" {
		t.Errorf("calendar 1 = %+v", c1)
	}
	if c2.FreeBusy != FreeBusyOff || !c2.IncludeAway || !c2.FirstOfBackToBack {
		t.Errorf("calendar 2 = %+v", c2)
	}
	if c3.FreeBusy != FreeBusyAuto || c3.IncludeAway || c3.FirstOfBackToBack || c3.Labels != nil {
		t.Errorf("calendar 3 should default to auto with no options, got %+v", c3)
	}

	apply_settings_to_env(ef, s)
	if ef.get("OUTLOOK_ALERTS_CALENDAR_3_FREEBUSY") != "" || ef.get("OUTLOOK_ALERTS_CALENDAR_3_FREEBUSY_INCLUDE_AWAY") != "" {
		t.Error("default options should not add keys")
	}
	again := SettingsFromEnvFile(ef)
	if again.Calendars[1].FreeBusy != FreeBusyOff || !again.Calendars[1].FirstOfBackToBack || again.Calendars[0].Labels[0] != c1.Labels[0] {
		t.Errorf("round trip lost free/busy settings: %+v", again.Calendars)
	}

	s.Calendars = s.Calendars[:1]
	apply_settings_to_env(ef, s)
	if ef.get("OUTLOOK_ALERTS_CALENDAR_2_FREEBUSY") != "" {
		t.Error("removed calendar's FREEBUSY key should be cleared")
	}
}

func TestFormatLabelRules_EscapesSemicolons(t *testing.T) {
	labels := []string{
		"Plan; review",
		"a;b;;c",
		`back\slash`,
		`trail\`,
		`dir\;x`,
		`two\;y`,
		`;lead`,
		"key=value",
	}
	var rules []LabelRule
	for i, l := range labels {
		rules = append(rules, LabelRule{Weekday: time.Weekday(i % 7), Hour: 9, Minute: i, Label: l})
	}
	// A trailing backslash on the last rule is followed by end of string,
	// so check it in both positions.
	rules = append(rules, LabelRule{Weekday: time.Friday, Hour: 17, Minute: 0, Label: `end\\`})
	text := format_label_rules(rules)
	back := parse_label_rules(text)
	if len(back) != len(rules) {
		t.Fatalf("got %d rules from %q, want %d: %+v", len(back), text, len(rules), back)
	}
	for i := range rules {
		if back[i] != rules[i] {
			t.Errorf("rule %d = %+v, want %+v (text %q)", i, back[i], rules[i], text)
		}
	}
	if got := format_label_rules(rules[:1]); got != `Sun 09:00=Plan\; review` {
		t.Errorf("format_label_rules = %q", got)
	}
}

func TestParseLabelRules_LegacyBackslashes(t *testing.T) {
	// Values written before semicolons were escaped keep their backslashes.
	got := parse_label_rules(`Tue 10:00=C:\Users\me; Wed 11:00=a\\b; Thu 12:00=x\`)
	want := []string{`C:\Users\me`, `a\\b`, `x\`}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, w := range want {
		if got[i].Label != w {
			t.Errorf("label %d = %q, want %q", i, got[i].Label, w)
		}
	}
}

func TestFreeBusySettings_LabelWithSemicolonSurvivesSave(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://cal1.example.com/cal.ics\n"
	ef, s, err := LoadSettingsFromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	s.Calendars[0].Labels = []LabelRule{
		{Weekday: time.Tuesday, Hour: 10, Label: "Plan; review"},
		{Weekday: time.Monday, Hour: 9, Minute: 30, DurationMinutes: 15, Label: "Standup"},
	}
	var buf strings.Builder
	if err := SaveSettingsToWriter(ef, s, &buf); err != nil {
		t.Fatal(err)
	}
	_, again, err := LoadSettingsFromReader(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}
	got := again.Calendars[0].Labels
	if len(got) != 2 || got[0] != s.Calendars[0].Labels[0] || got[1] != s.Calendars[0].Labels[1] {
		t.Errorf("labels after save and load = %+v (file %q)", got, buf.String())
	}
}
