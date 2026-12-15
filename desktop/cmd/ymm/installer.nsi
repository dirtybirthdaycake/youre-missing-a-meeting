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

Name "${APP_NAME}"
OutFile "ymm_installer.exe"
; A per-user install: no administrator approval to install, and so none for
; an in-app update, which runs this installer silently.
InstallDir "$LOCALAPPDATA\Programs\${APP_DIR_NAME}"
InstallDirRegKey HKCU "${APP_REG_KEY}" "InstallPath"
RequestExecutionLevel user
SetCompressor /SOLID lzma

; Releases before the per-user install put the app under Program Files and
; recorded it in HKLM. The first per-user install removes that copy once,
; with administrator approval (see remove_program_files_copy).
!define OLD_DONE_VALUE "ProgramFilesCopyRemoved"

!include "FileFunc.nsh"

; 1 when the in-app updater started this installer (/UPDATE).
Var update_mode

; Single-instance mutex held by a running ymm; must match mutex_name in
; internal/singleinstance/lock_windows.go.
!define INSTANCE_MUTEX "Local\com.dirtybirthdaycake.ymm.instance"
; SYNCHRONIZE access right, enough to open the mutex to see that it exists.
!define SYNCHRONIZE 0x00100000

Function .onInit
  StrCpy $update_mode 0
  ${GetParameters} $R0
  ; The elevated copy this installer starts to remove the Program Files
  ; copy does only that.
  ClearErrors
  ${GetOptions} $R0 "/REMOVEPROGRAMFILESCOPY" $R1
  IfErrors not_remove
  Call remove_program_files_copy_elevated
  Quit
not_remove:
  ClearErrors
  ${GetOptions} $R0 "/UPDATE" $R1
  IfErrors not_update
  ; The in-app updater has quit the app's UI and released its lock, but the
  ; process stays alive until this installer ends, so it can start the old
  ; version again if the install fails (#188). With "Reopen if closed" on,
  ; its supervisor runs from ymm.exe too. So ymm.exe stays in use, and
  ; waiting for it to be free would wait forever: the install section moves
  ; it aside instead, which Windows allows for a running program.
  StrCpy $update_mode 1
  Return
not_update:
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

; Run elevated by remove_program_files_copy. Removes the files and registry
; keys an earlier install under Program Files left, by name. The folder is
; read from HKLM, which only an administrator can write, and must be under
; Program Files. The running old ymm.exe is moved aside and deleted at the
; next Windows restart; its uninstaller is not used, as it would also remove
; the Start menu entry and the start-at-login entry the new copy uses.
Function remove_program_files_copy_elevated
  ReadRegStr $R2 HKLM "${APP_REG_KEY}" "InstallPath"
  StrCmp $R2 "" done
  StrLen $R3 "$PROGRAMFILES64\"
  StrCpy $R4 $R2 $R3
  StrCmp $R4 "$PROGRAMFILES64\" remove
  StrLen $R3 "$PROGRAMFILES32\"
  StrCpy $R4 $R2 $R3
  StrCmp $R4 "$PROGRAMFILES32\" remove done
remove:
  Delete "$R2\${APP_EXE}.old"
  Delete "$R2\${APP_EXE}.old2"
  ClearErrors
  Delete "$R2\${APP_EXE}"
  IfErrors 0 removed_exe
  ; Still running: the app that started the update waits for it to end.
  Rename "$R2\${APP_EXE}" "$R2\${APP_EXE}.old"
  Delete /REBOOTOK "$R2\${APP_EXE}.old"
removed_exe:
  Delete "$R2\uninstall.exe"
  Delete "$R2\.env"
  RMDir /REBOOTOK "$R2"
  DeleteRegKey HKLM "${UNINSTALL_REG_KEY}"
  DeleteRegKey HKLM "${APP_REG_KEY}"
done:
FunctionEnd

; Asks once, by starting this installer again elevated, to remove the copy
; an earlier release installed under Program Files. Declining leaves it; it
; is not asked again, and the copy does no harm beyond taking up space.
Function remove_program_files_copy
  ReadRegStr $R2 HKLM "${APP_REG_KEY}" "InstallPath"
  StrCmp $R2 "" done
  ReadRegDWORD $R3 HKCU "${APP_REG_KEY}" "${OLD_DONE_VALUE}"
  StrCmp $R3 1 done
  WriteRegDWORD HKCU "${APP_REG_KEY}" "${OLD_DONE_VALUE}" 1
  DetailPrint "Removing the copy in $R2"
  ExecShellWait "runas" "$EXEPATH" "/S /REMOVEPROGRAMFILESCOPY"
done:
FunctionEnd

Page directory
Page instfiles

Section "Install"
  SetOutPath "$INSTDIR"
  ; Copies moved aside by earlier updates; one still running stays until
  ; the next update or a restart of Windows.
  Delete "$INSTDIR\${APP_EXE}.old"
  Delete "$INSTDIR\${APP_EXE}.old2"
  StrCmp $update_mode 1 0 copy_app
  IfFileExists "$INSTDIR\${APP_EXE}" 0 copy_app
  ; Two names, so a copy an earlier update left running does not block
  ; the move.
  StrCpy $R4 "$INSTDIR\${APP_EXE}.old"
  IfFileExists "$R4" 0 +2
  StrCpy $R4 "$INSTDIR\${APP_EXE}.old2"
  ClearErrors
  Rename "$INSTDIR\${APP_EXE}" "$R4"
  IfErrors 0 moved_aside
  DetailPrint "Could not move the running ${APP_EXE} aside."
  SetErrorLevel 3
  Abort
moved_aside:
  ClearErrors
  File /nonfatal "${APP_EXE}"
  IfErrors 0 remove_old
  ; Put the old version back, so the updater can start it again.
  Rename "$R4" "$INSTDIR\${APP_EXE}"
  SetErrorLevel 3
  Abort
remove_old:
  ; Still running until the old app and its supervisor exit; Windows
  ; deletes it at the next restart if this installer cannot.
  Delete /REBOOTOK "$R4"
  Goto app_in_place
copy_app:
  File "${APP_EXE}"
app_in_place:

  ; Write registry keys for uninstall
  WriteRegStr HKCU "${APP_REG_KEY}" "InstallPath" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayName" "${APP_NAME}"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "UninstallString" "$INSTDIR\uninstall.exe"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayIcon" "$INSTDIR\${APP_EXE}"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "Publisher" "dirtybirthdaycake"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "URLInfoAbout" "https://github.com/dirtybirthdaycake/youre-missing-a-meeting"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegDWORD HKCU "${UNINSTALL_REG_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_REG_KEY}" "NoRepair" 1
!ifdef VERSION
  ; Shown in Installed apps, and how winget tells which version is
  ; installed. The release build passes it: makensis -DVERSION=1.2.3.
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayVersion" "${VERSION}"
!endif

  ; Create Start Menu shortcut
  CreateDirectory "$SMPROGRAMS\${APP_NAME}"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\Uninstall.lnk" "$INSTDIR\uninstall.exe"

  ; Write uninstaller
  WriteUninstaller "$INSTDIR\uninstall.exe"

  ; Start the app when the install finishes. An in-app update runs this
  ; script silently (/S), and starting the app here is what brings the new
  ; version back after the updater quit the old one (#188). The installer
  ; runs as the user, so the app does too.
  Exec '"$INSTDIR\${APP_EXE}"'

  ; After the app is back: the permission prompt this may show can sit
  ; unanswered (a silent installer's prompt often opens behind other
  ; windows, as a flashing taskbar button), and reminders must not wait
  ; for it.
  Call remove_program_files_copy
SectionEnd

Function un.onInit
  ; Deleting ymm.exe fails while it runs (#210).
  Call un.wait_for_app_to_quit
FunctionEnd

Section "Uninstall"
  Delete "$INSTDIR\${APP_EXE}"
  Delete "$INSTDIR\${APP_EXE}.old"
  Delete "$INSTDIR\${APP_EXE}.old2"
  Delete "$INSTDIR\uninstall.exe"
  ; A .env here may hold feed and webhook credentials, so do not leave it
  ; behind. Once the app has run, it has copied it to the per-user settings
  ; folder (writableEnvFile in internal/config/find.go), and that copy is kept.
  ; Only these named files are deleted and RMDir is not recursive, so the
  ; folder stays if anything else is in it.
  Delete "$INSTDIR\.env"
  RMDir "$INSTDIR"

  Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\Uninstall.lnk"
  RMDir "$SMPROGRAMS\${APP_NAME}"

  DeleteRegKey HKCU "${UNINSTALL_REG_KEY}"
  DeleteRegKey HKCU "${APP_REG_KEY}"

  ; Start at login lives in the current user's Run key; do not leave an
  ; entry that points at a file that is gone (#210).
  DeleteRegValue HKCU "${RUN_KEY}" "${RUN_VALUE}"
SectionEnd
