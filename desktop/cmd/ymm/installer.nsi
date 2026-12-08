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

; Single-instance mutex held by a running ymm; must match mutex_name in
; internal/singleinstance/lock_windows.go.
!define INSTANCE_MUTEX "Local\com.dirtybirthdaycake.ymm.instance"
; SYNCHRONIZE access right, enough to open the mutex to see that it exists.
!define SYNCHRONIZE 0x00100000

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
  Call wait_for_app_to_quit
FunctionEnd

; The running-app check is used by the installer and, with the "un." prefix
; NSIS requires, by the uninstaller. verb is the word for the message.
!macro app_running_funcs un verb
; Sets $R0 to 1 if ymm is running, else 0. A running copy holds the
; single-instance mutex; the file check also catches a copy that has just
; released it but not yet exited, and builds from before the mutex existed.
Function ${un}is_app_running
  StrCpy $R0 0
  System::Call 'kernel32::OpenMutexW(i ${SYNCHRONIZE}, i 0, w "${INSTANCE_MUTEX}") p .R1'
  IntPtrCmp $R1 0 file_check
  System::Call 'kernel32::CloseHandle(p R1)'
  StrCpy $R0 1
  Return
file_check:
  IfFileExists "$INSTDIR\${APP_EXE}" 0 not_running
  ClearErrors
  ; Windows refuses to open a running program's file for writing.
  FileOpen $R1 "$INSTDIR\${APP_EXE}" a
  IfErrors locked
  FileClose $R1
  Return
locked:
  StrCpy $R0 1
not_running:
FunctionEnd

; Stops the installer from failing to replace ymm.exe while ymm is running.
; The in-app updater quits before starting the installer, so give a copy
; that is shutting down a few seconds before asking the user.
Function ${un}wait_for_app_to_quit
  StrCpy $R2 0
wait:
  Call ${un}is_app_running
  StrCmp $R0 0 done
  IntCmp $R2 20 ask
  Sleep 250
  IntOp $R2 $R2 + 1
  Goto wait
ask:
  MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION \
    "${APP_NAME} is running, so it can't be ${verb}.$\r$\n$\r$\nQuit it from its icon in the notification area (right-click, then Quit), then click Retry." \
    /SD IDCANCEL IDRETRY retry
  Quit
retry:
  Call ${un}is_app_running
  StrCmp $R0 1 ask
done:
FunctionEnd
!macroend
!insertmacro app_running_funcs "" "updated"
!insertmacro app_running_funcs "un." "uninstalled"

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

  ; Carry over a .env kept next to the old executable by putting a copy next
  ; to the new one. Do not copy it to $APPDATA: the installer runs elevated,
  ; possibly as a different (admin) account, so $APPDATA may be the wrong
  ; user's profile. On first run the app finds this read-only copy and copies
  ; it to the settings folder of the user actually running it (see
  ; writableEnvFile in internal/config/find.go). The original is left in
  ; place, which also keeps the old folder from being removed.
  IfFileExists "$0\.env" 0 env_done
  IfFileExists "$INSTDIR\.env" env_done
  CopyFiles /SILENT "$0\.env" "$INSTDIR"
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

  ; Start the app when the install finishes. An in-app update runs this
  ; script silently (/S), and starting the app here is what brings the new
  ; version back after the updater quit the old one (#188). The installer
  ; runs elevated; explorer starts the app with the logged-in user's token,
  ; so it is not left running as administrator.
  Exec '"$WINDIR\explorer.exe" "$INSTDIR\${APP_EXE}"'
SectionEnd

Function un.onInit
  ; Deleting ymm.exe fails while it runs (#210).
  Call un.wait_for_app_to_quit
FunctionEnd

Section "Uninstall"
  Delete "$INSTDIR\${APP_EXE}"
  Delete "$INSTDIR\uninstall.exe"
  ; A .env here is either one migrate_legacy_install copied from a portable
  ; install or one the user put next to ymm.exe. It may hold feed and webhook
  ; credentials, so do not leave it behind. Once the app has run, it has
  ; copied it to the per-user settings folder (writableEnvFile in
  ; internal/config/find.go), and that copy is kept. Only these named files
  ; are deleted and RMDir is not recursive, so the folder stays if anything
  ; else is in it.
  Delete "$INSTDIR\.env"
  RMDir "$INSTDIR"

  Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\Uninstall.lnk"
  RMDir "$SMPROGRAMS\${APP_NAME}"

  DeleteRegKey HKLM "${UNINSTALL_REG_KEY}"
  DeleteRegKey HKLM "${APP_REG_KEY}"

  ; Start at login lives in the current user's Run key; do not leave an
  ; entry that points at a file that is gone (#210). Best effort: when the
  ; uninstaller runs elevated as another account, that is not this user's key.
  DeleteRegValue HKCU "${RUN_KEY}" "${RUN_VALUE}"
SectionEnd
