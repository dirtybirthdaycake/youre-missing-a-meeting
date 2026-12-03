package settings

import (
	"testing"
)

// ---- mask_url ----

func TestMaskURL_Empty(t *testing.T) {
	if got := mask_url(""); got != "(none)" {
		t.Errorf("mask_url('') = %q, want (none)", got)
	}
}

func TestMaskURL_ValidHTTPS(t *testing.T) {
	got := mask_url("https://hooks.example.com/path/to/webhook?token=secret")
	want := "https://hooks.example.com/…"
	if got != want {
		t.Errorf("mask_url(https) = %q, want %q", got, want)
	}
}

func TestMaskURL_NoHost(t *testing.T) {
	// A relative-ish URL with no host falls through to the truncation path.
	raw := "not-a-url-at-all"
	got := mask_url(raw)
	if got == "" || got == "(none)" {
		t.Errorf("mask_url(%q) = %q, unexpected", raw, got)
	}
}

func TestMaskURL_LongNoHost(t *testing.T) {
	raw := "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR;COUNT=100;INTERVAL=1;WKST=SU"
	got := mask_url(raw)
	if len([]rune(got)) > 40 {
		t.Errorf("long non-URL not truncated: %q", got)
	}
}

// ---- int_slice_to_str / str_to_int_slice ----

func TestIntSliceToStr(t *testing.T) {
	cases := []struct {
		in   []int
		want string
	}{
		{[]int{5, 10, 15}, "5, 10, 15"},
		{[]int{1}, "1"},
		{[]int{}, ""},
		{nil, ""},
	}
	for _, c := range cases {
		got := int_slice_to_str(c.in)
		if got != c.want {
			t.Errorf("int_slice_to_str(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestStrToIntSlice(t *testing.T) {
	cases := []struct {
		in   string
		want []int
	}{
		{"5, 10, 15", []int{5, 10, 15}},
		{"1", []int{1}},
		{"", nil},
		{"  ", nil},
		{"5,bad,10", []int{5, 10}},
	}
	for _, c := range cases {
		got := str_to_int_slice(c.in)
		if len(got) != len(c.want) {
			t.Errorf("str_to_int_slice(%q) = %v, want %v", c.in, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("str_to_int_slice(%q)[%d] = %d, want %d", c.in, i, got[i], c.want[i])
			}
		}
	}
}

// ---- format_headers_text / parse_headers_text ----

func TestFormatHeadersText_Empty(t *testing.T) {
	got := format_headers_text(nil)
	if got != "" {
		t.Errorf("format_headers_text(nil) = %q, want empty", got)
	}
}

func TestFormatHeadersText_OneEntry(t *testing.T) {
	h := map[string]string{"X-Token": "abc123"}
	got := format_headers_text(h)
	if got != "X-Token: abc123" {
		t.Errorf("format_headers_text = %q", got)
	}
}

func TestParseHeadersText_Empty(t *testing.T) {
	if got := parse_headers_text(""); got != nil {
		t.Errorf("parse_headers_text('') = %v, want nil", got)
	}
	if got := parse_headers_text("   "); got != nil {
		t.Errorf("parse_headers_text whitespace = %v, want nil", got)
	}
}

func TestParseHeadersText_OneEntry(t *testing.T) {
	got := parse_headers_text("X-Token: abc123")
	if got == nil || got["X-Token"] != "abc123" {
		t.Errorf("parse_headers_text = %v", got)
	}
}

func TestParseHeadersText_NoColon(t *testing.T) {
	got := parse_headers_text("no-colon-here")
	if len(got) != 0 {
		t.Errorf("expected empty map for no-colon entry, got %v", got)
	}
}

func TestParseHeadersText_RoundTrip(t *testing.T) {
	orig := map[string]string{"Authorization": "Bearer tok", "X-Custom": "val"}
	text := format_headers_text(orig)
	got := parse_headers_text(text)
	for k, v := range orig {
		if got[k] != v {
			t.Errorf("round-trip failed: got[%q] = %q, want %q", k, got[k], v)
		}
	}
}

// Values containing commas must survive a round-trip (newline separator means
// commas in values are never treated as delimiters).
func TestParseHeadersText_ValueWithComma(t *testing.T) {
	orig := map[string]string{"Accept": "application/json, text/html"}
	text := format_headers_text(orig)
	got := parse_headers_text(text)
	if got["Accept"] != orig["Accept"] {
		t.Errorf("value with comma: got %q, want %q", got["Accept"], orig["Accept"])
	}
}

func TestReindexAfterInsert(t *testing.T) {
	got := reindex_after_insert([]int{1, 2, 3}, 2)
	if len(got) != 3 || got[0] != 1 || got[1] != 3 || got[2] != 4 {
		t.Errorf("got %v, want [1 3 4]", got)
	}
	if got = reindex_after_insert(nil, 1); len(got) != 0 {
		t.Errorf("empty list (all calendars) must stay empty, got %v", got)
	}
}

func TestReindexAfterDelete(t *testing.T) {
	// Calendars 1,2,3 with a webhook on 1 and 3; deleting 2 renumbers 3 to 2.
	got := reindex_after_delete([]int{1, 3}, 2)
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("got %v, want [1 2]", got)
	}
	// Deleting a referenced calendar drops the reference.
	got = reindex_after_delete([]int{1, 3}, 1)
	if len(got) != 1 || got[0] != 2 {
		t.Errorf("got %v, want [2]", got)
	}
	if got = reindex_after_delete(nil, 1); len(got) != 0 {
		t.Errorf("empty list (all calendars) must stay empty, got %v", got)
	}
}
