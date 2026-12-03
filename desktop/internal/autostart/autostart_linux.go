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
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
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
// argument, per the Desktop Entry spec.
func desktop_exec_escape(path string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`, `%`, `%%`).Replace(path)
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
// written by Set: it drops the surrounding quotes and undoes the escapes.
func desktop_exec_unescape(value string) string {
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
