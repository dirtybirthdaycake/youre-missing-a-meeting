package notify_text

import (
	"fmt"
	"strings"
	"testing"
)

// Fyne's Windows notification runs fmt.Sprintf("$title = %q", title)
// through Invoke-Expression. Whatever a meeting title holds, the text
// powershell_safe makes must stay one PowerShell string: read with
// PowerShell's own rules for double-quoted strings, the string %q writes
// ends at its closing quote, and nothing in it runs.
func FuzzPowershellSafe(f *testing.F) {
	for _, seed := range []string{
		"Weekly sync", `"; Start-Process calc; "`, "$(calc)", "${env:PATH}", "`$x", "“smart” „quotes“",
		"line\nbreak", "\x00\x1b[31m", `\"`, "a`", "$", " ", "\xff",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, title string) {
		safe := powershell_safe(title)
		literal := fmt.Sprintf("%q", safe)
		end, runs := read_powershell_string(literal)
		if end != len(literal) {
			t.Fatalf("%q: the string ends at byte %d of %d, leaving %q to run", title, end, len(literal), literal[end:])
		}
		if runs != "" {
			t.Fatalf("%q: %q in %s would run", title, runs, literal)
		}
	})
}

// read_powershell_string reads the double-quoted PowerShell string that
// starts s, the way PowerShell's tokenizer does, and returns where it ends
// and the first variable or sub-expression it would expand ("" if none).
// The quotes are the ASCII one and U+201C, U+201D and U+201E; a backtick
// escapes the next character; two quotes in a row stand for one.
func read_powershell_string(s string) (end int, runs string) {
	runes := []rune(s)
	is_quote := func(r rune) bool { return r == '"' || r == '“' || r == '”' || r == '„' }
	if len(runes) == 0 || !is_quote(runes[0]) {
		return 0, ""
	}
	offset := len(string(runes[0]))
	for i := 1; i < len(runes); i++ {
		r := runes[i]
		switch {
		case r == '`':
			if i+1 < len(runes) {
				offset += len(string(r))
				i++
				r = runes[i]
			}
		case is_quote(r):
			if i+1 < len(runes) && is_quote(runes[i+1]) {
				offset += len(string(r))
				i++
				r = runes[i]
				break
			}
			return offset + len(string(r)), runs
		case r == '$' && runs == "" && i+1 < len(runes):
			next := runes[i+1]
			if next == '(' || next == '{' || next == '_' || next == '?' || next == '^' || next == '$' || next == ':' ||
				(next >= 'a' && next <= 'z') || (next >= 'A' && next <= 'Z') || (next >= '0' && next <= '9') || next > 127 {
				runs = string(runes[i : i+2])
			}
		}
		offset += len(string(r))
	}
	return offset, runs
}

// The reader itself must see the attacks the fuzz target looks for.
func TestReadPowershellString(t *testing.T) {
	for literal, want := range map[string]struct {
		end  int
		runs string
	}{
		`"plain"`:          {7, ""},
		`"a"; calc; "b"`:   {3, ""},
		`"$(calc)"`:        {9, "$("},
		"\"`$(calc)\"":     {10, ""},
		"\"a”; calc\"":     {5, ""},
		`"say ""hi"" now"`: {16, ""},
	} {
		end, runs := read_powershell_string(literal)
		if end != want.end || runs != want.runs {
			t.Errorf("%s: end %d runs %q, want %d %q", literal, end, runs, want.end, want.runs)
		}
	}
	if !strings.HasPrefix(powershell_safe("$(calc)"), "`$") {
		t.Error("powershell_safe left $ unescaped")
	}
}
