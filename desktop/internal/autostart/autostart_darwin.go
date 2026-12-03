//go:build darwin

package autostart

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

const plist_id = "com.dirtybirthdaycake.ymm"

const plist_tmpl = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
  "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>{{xml .Label}}</string>
  <key>ProgramArguments</key>
  <array>
    <string>{{xml .ExecPath}}</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <false/>
</dict>
</plist>
`

func plist_path() string {
	return filepath.Join(os.Getenv("HOME"), "Library", "LaunchAgents", plist_id+".plist")
}

// Set registers or removes the app from the login-item list via a LaunchAgent plist.
func Set(enabled bool, exec_path string) error {
	path := plist_path()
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
	t := template.Must(template.New("plist").Funcs(template.FuncMap{"xml": xml_escape}).Parse(plist_tmpl))
	if err := t.Execute(f, struct {
		Label    string
		ExecPath string
	}{plist_id, exec_path}); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// xml_escape escapes s for use as XML character data, so paths containing
// &, < or > still produce a valid plist.
func xml_escape(s string) (string, error) {
	var b strings.Builder
	if err := xml.EscapeText(&b, []byte(s)); err != nil {
		return "", err
	}
	return b.String(), nil
}

// IsEnabled reports whether the LaunchAgent plist is present.
func IsEnabled() bool {
	_, err := os.Stat(plist_path())
	return err == nil
}

func autostart_file_path() string { return plist_path() }
