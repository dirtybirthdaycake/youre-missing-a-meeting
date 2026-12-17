//go:build linux

package autostart

import (
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

const desktop_tmpl = `[Desktop Entry]
Type=Application
Name=You're Missing a Meeting
Exec="{{.ExecPath}}"
Hidden=false
NoDisplay=false
X-GNOME-Autostart-enabled=true
`

func desktop_path() string {
	cfg := os.Getenv("XDG_CONFIG_HOME")
	if cfg == "" {
		cfg = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(cfg, "autostart", "ymm.desktop")
}

// set_entry writes or removes the XDG autostart .desktop entry.
func set_entry(enabled bool, exec_path string) error {
	path := desktop_path()
	if !enabled {
		err := os.Remove(path)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	t := template.Must(template.New("desktop").Parse(desktop_tmpl))
	if err := t.Execute(f, struct{ ExecPath string }{desktop_exec_escape(exec_path)}); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// desktop_exec_escape escapes a path for use inside a double-quoted Exec
// argument, per the Desktop Entry spec. Two layers apply: the quoting rule
// of Exec (\", \`, \$, \\ inside the quotes, and %% for a literal %),
// and under it the string rule of every value, which unescapes \\ first.
// So a literal backslash in the path is written as four, and a quoting
// escape's backslash as two: one layer alone let launchers read a path
// with a backslash, quote, dollar or backtick as another path.
func desktop_exec_escape(path string) string {
	quoted := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`, `%`, `%%`).Replace(path)
	return strings.ReplaceAll(quoted, `\`, `\\`)
}

// IsEnabled reports whether the .desktop autostart entry exists.
func IsEnabled() bool {
	_, err := os.Stat(desktop_path())
	return err == nil
}

func autostart_file_path() string { return desktop_path() }

// entry_exec_path returns the program named by the Exec line of the
// autostart entry, and false when there is no entry or no Exec line.
func entry_exec_path() (string, bool) {
	data, err := os.ReadFile(desktop_path())
	if err != nil {
		return "", false
	}
	for _, line := range strings.Split(string(data), "\n") {
		value, found := strings.CutPrefix(strings.TrimSpace(line), "Exec=")
		if !found {
			continue
		}
		return desktop_exec_unescape(value), true
	}
	return "", false
}

// desktop_exec_unescape reverses desktop_exec_escape on a whole Exec value
// written by Set: it undoes the string layer, drops the surrounding quotes
// and undoes the quoting layer. An entry written before the string layer
// was added reads back differently only for a path with a backslash,
// quote, dollar or backtick, and Refresh then writes it again correctly.
func desktop_exec_unescape(value string) string {
	value = unescape_string_value(value)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		value = value[1 : len(value)-1]
	}
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case c == '\\' && i+1 < len(value):
			i++
			b.WriteByte(value[i])
		case c == '%' && i+1 < len(value) && value[i+1] == '%':
			i++
			b.WriteByte('%')
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// unescape_string_value undoes the escapes the Desktop Entry spec defines
// for every string value: \s, \n, \t, \r and \\. Any other backslash is
// kept, for the quoting layer under it.
func unescape_string_value(value string) string {
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c != '\\' || i+1 == len(value) {
			b.WriteByte(c)
			continue
		}
		switch value[i+1] {
		case 's':
			b.WriteByte(' ')
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case '\\':
			b.WriteByte('\\')
		default:
			b.WriteByte(c)
			continue
		}
		i++
	}
	return b.String()
}
