package config

import (
	"os"
	"strings"
	"testing"
)

// The Windows installer runs elevated, possibly as another account, so it
// must not put settings in $APPDATA (that may be the admin's profile).
func TestInstallerDoesNotUseAppData(t *testing.T) {
	script, err := os.ReadFile("../../cmd/ymm/installer.nsi")
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range strings.Split(string(script), "\n") {
		code, _, _ := strings.Cut(strings.TrimSpace(line), ";")
		if strings.Contains(strings.ToUpper(code), "$APPDATA") {
			t.Errorf("installer.nsi line %d uses $APPDATA: %s", i+1, line)
		}
	}
}

func TestInstallerDoesNotMigrateLegacyInstall(t *testing.T) {
	script, err := os.ReadFile("../../cmd/ymm/installer.nsi")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(script)), "legacy") {
		t.Error("installer.nsi should not contain legacy install support")
	}
}

// The uninstaller removes the .env in the install folder and then the folder,
// but only if it is empty: it must not delete the folder recursively or touch
// the per-user settings folder.
func TestUninstallerRemovesInstallFolderEnv(t *testing.T) {
	script, err := os.ReadFile("../../cmd/ymm/installer.nsi")
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(script), `Section "Uninstall"`)
	if !found {
		t.Fatal(`installer.nsi has no Section "Uninstall"`)
	}
	section, _, _ = strings.Cut(section, "SectionEnd")
	var lines []string
	for _, line := range strings.Split(section, "\n") {
		code, _, _ := strings.Cut(strings.TrimSpace(line), ";")
		if code = strings.TrimSpace(code); code != "" {
			lines = append(lines, code)
		}
	}
	index := func(want string) int {
		for i, line := range lines {
			if line == want {
				return i
			}
		}
		t.Errorf("uninstall section is missing %s", want)
		return -1
	}
	env := index(`Delete "$INSTDIR\.env"`)
	dir := index(`RMDir "$INSTDIR"`)
	if env >= 0 && dir >= 0 && env > dir {
		t.Error(`uninstall section should delete the .env before removing $INSTDIR`)
	}
	for _, line := range lines {
		upper := strings.ToUpper(line)
		if strings.HasPrefix(upper, "RMDIR") && strings.Contains(upper, "/R") {
			t.Errorf("uninstall section removes a folder recursively: %s", line)
		}
		if strings.HasPrefix(upper, "DELETE") && strings.Contains(line, "*") {
			t.Errorf("uninstall section deletes by wildcard: %s", line)
		}
	}
}

// An in-app update starts the installer with /UPDATE while the app's
// process, and its supervisor, still run ymm.exe. The installer must not
// wait for ymm.exe to be free then (it never is, and the silent installer
// gave up without installing): it moves the running file aside instead.
func TestInstallerUpdateModeDoesNotWaitForTheApp(t *testing.T) {
	script, err := os.ReadFile("../../cmd/ymm/installer.nsi")
	if err != nil {
		t.Fatal(err)
	}
	text := string(script)
	_, on_init, found := strings.Cut(text, "Function .onInit")
	if !found {
		t.Fatal("installer.nsi has no .onInit")
	}
	on_init, _, _ = strings.Cut(on_init, "FunctionEnd")
	update := strings.Index(on_init, `${GetOptions} $R0 "/UPDATE" $R1`)
	wait := strings.Index(on_init, "Call wait_for_app_to_quit")
	not_update := strings.Index(on_init, "not_update:")
	if update < 0 || wait < 0 || not_update < 0 {
		t.Fatalf(".onInit must read /UPDATE and wait only without it:\n%s", on_init)
	}
	if wait < not_update || update > not_update {
		t.Errorf(".onInit waits for the app before it checks for /UPDATE:\n%s", on_init)
	}

	_, install, _ := strings.Cut(text, `Section "Install"`)
	install, _, _ = strings.Cut(install, "SectionEnd")
	rename := strings.Index(install, `Rename "$INSTDIR\${APP_EXE}" "$R4"`)
	copy_new := strings.Index(install, `File /nonfatal "${APP_EXE}"`)
	if rename < 0 || copy_new < 0 || rename > copy_new {
		t.Errorf("update mode must move the running ymm.exe aside before copying the new one:\n%s", install)
	}
	if !strings.Contains(install, `Rename "$R4" "$INSTDIR\${APP_EXE}"`) {
		t.Error("a failed copy must put the old ymm.exe back")
	}

	_, uninstall, _ := strings.Cut(text, `Section "Uninstall"`)
	for _, name := range []string{`Delete "$INSTDIR\${APP_EXE}.old"`, `Delete "$INSTDIR\${APP_EXE}.old2"`} {
		if !strings.Contains(uninstall, name) {
			t.Errorf("uninstall section is missing %s", name)
		}
	}
}

// The installer is per user, so an in-app update needs no administrator
// approval: no HKLM writes and no admin execution level, outside the one
// function that removes a Program Files copy left by earlier releases.
func TestInstallerIsPerUser(t *testing.T) {
	script, err := os.ReadFile("../../cmd/ymm/installer.nsi")
	if err != nil {
		t.Fatal(err)
	}
	text := string(script)
	for _, want := range []string{
		"RequestExecutionLevel user",
		`InstallDir "$LOCALAPPDATA\Programs\${APP_DIR_NAME}"`,
		`InstallDirRegKey HKCU "${APP_REG_KEY}" "InstallPath"`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("installer.nsi is missing %s", want)
		}
	}
	_, elevated, found := strings.Cut(text, "Function remove_program_files_copy_elevated")
	if !found {
		t.Fatal("installer.nsi has no remove_program_files_copy_elevated")
	}
	elevated, _, _ = strings.Cut(elevated, "FunctionEnd")
	outside := strings.Replace(text, elevated, "", 1)
	for i, line := range strings.Split(outside, "\n") {
		code, _, _ := strings.Cut(strings.TrimSpace(line), ";")
		upper := strings.ToUpper(code)
		if strings.Contains(upper, "REQUESTEXECUTIONLEVEL ADMIN") {
			t.Errorf("line %d asks for admin: %s", i+1, line)
		}
		if strings.Contains(upper, "HKLM") && !strings.HasPrefix(upper, "READREG") {
			t.Errorf("line %d changes HKLM outside the elevated removal: %s", i+1, line)
		}
	}
}

// The Program Files copy is removed by name, only from under Program Files,
// and never with its own uninstaller, which would delete the new copy's
// Start menu entry and start-at-login entry.
func TestInstallerRemovesProgramFilesCopySafely(t *testing.T) {
	script, err := os.ReadFile("../../cmd/ymm/installer.nsi")
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout has CRLF line ends.
	text := strings.ReplaceAll(string(script), "\r\n", "\n")
	_, elevated, _ := strings.Cut(text, "Function remove_program_files_copy_elevated")
	elevated, _, _ = strings.Cut(elevated, "FunctionEnd")
	for _, want := range []string{
		`StrCmp $R4 "$PROGRAMFILES64\" remove`,
		`StrCmp $R4 "$PROGRAMFILES32\" remove done`,
		`DeleteRegKey HKLM "${UNINSTALL_REG_KEY}"`,
	} {
		if !strings.Contains(elevated, want) {
			t.Errorf("elevated removal is missing %s", want)
		}
	}
	for i, line := range strings.Split(elevated, "\n") {
		code, _, _ := strings.Cut(strings.TrimSpace(line), ";")
		upper := strings.ToUpper(code)
		if strings.Contains(code, "*") || (strings.HasPrefix(upper, "RMDIR") && strings.Contains(upper, "/R ")) {
			t.Errorf("elevated removal line %d deletes broadly: %s", i+1, line)
		}
		if strings.Contains(upper, "UNINSTALL.EXE") && !strings.HasPrefix(upper, "DELETE") {
			t.Errorf("elevated removal runs the old uninstaller: %s", line)
		}
	}
	// Asked once: the flag is written before the elevated copy starts.
	_, ask, _ := strings.Cut(text, "Function remove_program_files_copy\n")
	ask, _, _ = strings.Cut(ask, "FunctionEnd")
	flag := strings.Index(ask, `WriteRegDWORD HKCU "${APP_REG_KEY}" "${OLD_DONE_VALUE}" 1`)
	run := strings.Index(ask, `ExecShellWait "runas" "$EXEPATH" "/S /REMOVEPROGRAMFILESCOPY"`)
	if flag < 0 || run < 0 || flag > run {
		t.Errorf("the removal must be recorded as asked before it runs:\n%s", ask)
	}
}

// The new version is started before the one-time question about the
// Program Files copy: that permission prompt can sit unanswered behind
// other windows, and the app must not stay closed until it is answered.
// Installed apps lists the version, which winget reads to tell which
// version is installed.
func TestInstallerStartsTheAppBeforeAskingAndListsItsVersion(t *testing.T) {
	script, err := os.ReadFile("../../cmd/ymm/installer.nsi")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(script), "\r\n", "\n")
	_, install, _ := strings.Cut(text, `Section "Install"`)
	install, _, _ = strings.Cut(install, "SectionEnd")
	start := strings.Index(install, `Exec '"$INSTDIR\${APP_EXE}"'`)
	ask := strings.Index(install, "Call remove_program_files_copy")
	if start < 0 || ask < 0 || start > ask {
		t.Errorf("the install must start the app before it asks to remove the old copy:\n%s", install)
	}
	if !strings.Contains(install, `WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayVersion" "${VERSION}"`) {
		t.Error("the install does not record DisplayVersion")
	}
	release, err := os.ReadFile("../../../.github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(release), `makensis -DVERSION="${GITHUB_REF_NAME#v}" installer.nsi`) {
		t.Error("release.yml does not pass the version to makensis")
	}
}
