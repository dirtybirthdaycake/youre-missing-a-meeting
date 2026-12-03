; NSIS installer script for You're Missing a Meeting
; Requires NSIS 3.x and the ymm.exe binary in the same directory.

!define APP_NAME "You're Missing a Meeting"
!define APP_EXE "ymm.exe"
!define APP_DIR_NAME "YoureMissingAMeeting"
!define APP_REG_KEY "Software\${APP_DIR_NAME}"
!define UNINSTALL_REG_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_DIR_NAME}"
; Start-at-login entry; must match reg_app_name in internal/autostart/autostart_windows.go.
!define RUN_KEY "Software\Microsoft\Windows\CurrentVersion\Run"
!define RUN_VALUE "YoureMissingAMeeting"

; Releases v0.1.1 to v0.1.10 installed under a name with a zero-width space
; (U+200B) after the "M". The installer moves such installs to the plain name.
!define LEGACY_DIR_NAME "YoureM${U+200B}issingAMeeting"
!define LEGACY_APP_REG_KEY "Software\${LEGACY_DIR_NAME}"
!define LEGACY_UNINSTALL_REG_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\${LEGACY_DIR_NAME}"

Name "${APP_NAME}"
OutFile "ymm_installer.exe"
InstallDir "$PROGRAMFILES64\${APP_DIR_NAME}"
InstallDirRegKey HKLM "${APP_REG_KEY}" "InstallPath"
RequestExecutionLevel admin
SetCompressor /SOLID lzma

Function .onInit
  ; An upgrade from a legacy install keeps a folder the user chose, but moves
  ; one at the legacy default location to the new default.
  ReadRegStr $0 HKLM "${APP_REG_KEY}" "InstallPath"
  StrCmp $0 "" 0 done
  ReadRegStr $0 HKLM "${LEGACY_APP_REG_KEY}" "InstallPath"
  StrCmp $0 "" done
  StrCmp $0 "$PROGRAMFILES64\${LEGACY_DIR_NAME}" done
  StrCpy $INSTDIR $0
done:
FunctionEnd

; Runs after the new files are in place.
Function migrate_legacy_install
  ReadRegStr $0 HKLM "${LEGACY_APP_REG_KEY}" "InstallPath"
  StrCmp $0 "" done

  ; Point start-at-login at the new executable if it targets the old one.
  ReadRegStr $1 HKCU "${RUN_KEY}" "${RUN_VALUE}"
  StrCmp $1 '"$0\${APP_EXE}"' 0 run_done
  WriteRegStr HKCU "${RUN_KEY}" "${RUN_VALUE}" '"$INSTDIR\${APP_EXE}"'
run_done:

  StrCmp $0 $INSTDIR keys

  ; Carry over a .env kept next to the old executable to the per-user
  ; settings folder (see settingsDir in internal/config/find.go); the install
  ; folder is not writable without elevation. The original is left in place,
  ; which also keeps the old folder from being removed.
  IfFileExists "$0\.env" 0 env_done
  IfFileExists "$APPDATA\youre-missing-a-meeting\.env" env_done
  CreateDirectory "$APPDATA\youre-missing-a-meeting"
  CopyFiles /SILENT "$0\.env" "$APPDATA\youre-missing-a-meeting"
env_done:

  Delete /REBOOTOK "$0\${APP_EXE}"
  Delete /REBOOTOK "$0\uninstall.exe"
  RMDir /REBOOTOK "$0"

keys:
  DeleteRegKey HKLM "${LEGACY_UNINSTALL_REG_KEY}"
  DeleteRegKey HKLM "${LEGACY_APP_REG_KEY}"
done:
FunctionEnd

Page directory
Page instfiles

Section "Install"
  SetOutPath "$INSTDIR"
  File "${APP_EXE}"

  ; Write registry keys for uninstall
  WriteRegStr HKLM "${APP_REG_KEY}" "InstallPath" "$INSTDIR"
  WriteRegStr HKLM "${UNINSTALL_REG_KEY}" "DisplayName" "${APP_NAME}"
  WriteRegStr HKLM "${UNINSTALL_REG_KEY}" "UninstallString" "$INSTDIR\uninstall.exe"
  WriteRegStr HKLM "${UNINSTALL_REG_KEY}" "DisplayIcon" "$INSTDIR\${APP_EXE}"
  WriteRegStr HKLM "${UNINSTALL_REG_KEY}" "Publisher" "dirtybirthdaycake"
  WriteRegStr HKLM "${UNINSTALL_REG_KEY}" "URLInfoAbout" "https://github.com/dirtybirthdaycake/youre-missing-a-meeting"

  ; Create Start Menu shortcut
  CreateDirectory "$SMPROGRAMS\${APP_NAME}"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\Uninstall.lnk" "$INSTDIR\uninstall.exe"

  ; Write uninstaller
  WriteUninstaller "$INSTDIR\uninstall.exe"

  Call migrate_legacy_install
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\${APP_EXE}"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"

  Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\Uninstall.lnk"
  RMDir "$SMPROGRAMS\${APP_NAME}"

  DeleteRegKey HKLM "${UNINSTALL_REG_KEY}"
  DeleteRegKey HKLM "${APP_REG_KEY}"
SectionEnd
