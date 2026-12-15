# About pane and in-app updates

Status: proposed · Priority: P2 · Matches the Story template in `.github/ISSUE_TEMPLATE/story.yml`.

## Story

As someone who runs You're Missing a Meeting every day, I want to see which
version I have, who made it and under what license, and to get new versions
from inside the app, so that I never have to visit the releases page, pick the
right download and reinstall by hand.

## Why

Today the only update signal is a link in the tray popover and a "Check for
updates" link in the General pane. Both open the GitHub releases page, where the
user must pick the file for their platform, download it, quit the app and
reinstall. Most people will not, so they stay on old versions with fixed bugs.
The app also has nowhere that states its license or how it was made.

## Requirements

### R1. About pane

A new **About** item in the settings sidebar, pinned at the bottom above the
Saved indicator. The pane shows, top to bottom:

1. **Identity:** app icon, "You're Missing a Meeting", and `Version <x.y.z>`
   in mono (`dev` for local builds).
2. **Authorship:** a highlighted card titled **"Human software, written by AI"**.
   It says that a career professional software developer conceived the app,
   wrote its requirements, made the design decisions and reviewed every change,
   and that Claude, an AI model by Anthropic, wrote the code. The emphasis is
   that this is human software: the intent, judgement and accountability are a
   person's; the AI did the writing.
3. **Updates** (see R2 to R4).
4. **License:** "MIT License" with the copyright line, a "Show"/"Hide" toggle
   that reveals the full license text in mono, and a row crediting the bundled
   fonts (Inter and JetBrains Mono, SIL Open Font License 1.1).
5. **Links:** "Source code" and "Report a problem".

The version row and "Check for updates" link move out of the General pane.

### R2. Check for updates

- A status row shows one of: not checked yet, checking, up to date (with when
  it was last checked), version X available, downloading (percent), version X
  ready to install, or the reason the last attempt failed.
- **Check now** checks GitHub's latest release at once.
- **Check for updates automatically** (switch, on by default): checks 15 s after
  start and then once a day.
- Only strictly newer semantic versions count; pre-releases are never offered,
  and `dev` builds are never offered an update.
  A release candidate is offered its final release, but not the next RC
  (see [releasing](../releasing.md#how-testers-get-release-candidates)).

### R3. Download

- **Download** fetches the release asset for the running platform:

  | Platform | Asset |
  |---|---|
  | Windows | `ymm_<tag>_windows_<arch>_installer.exe` |
  | macOS | `ymm_<tag>_darwin_<arch>.tar.gz` (.app bundle) |
  | Linux | `ymm_<version>_linux_<arch>.tar.gz` |

- Every download is checked against its SHA-256 in the release's signed
  manifest, `ymm_<tag>_SHA256SUMS`, before it can be installed. The manifest's
  Sigstore bundle (`ymm_<tag>_SHA256SUMS.sigstore.json`) must show that this
  repository's release workflow signed it and logged it in Rekor. A release
  that is unsigned, badly signed or has no checksum for the asset is refused
  (see [releasing](../releasing.md#release-signing)).
- Downloads go to `<state dir>/updates`, replacing any earlier download.
- When there is no asset for the platform, the row offers the releases page
  instead.

### R4. Automatically download update and ask to install

- **Download updates automatically** (switch, off by default, subtitle "Asks
  before installing"). When on, a found update downloads in the background.
- When a download finishes the app **asks**; it never installs on its own:
  a desktop notification says the version is ready, the tray popover shows
  "Update ready: X", and clicking it opens Settings at About, where
  **Restart and install** finishes the job.
- Turning the switch on while an update is available starts the download.
- Only shown while **Install updates automatically** (R4a) is off.

### R4a. Install updates automatically

- **Install updates automatically** (switch, on by default, subtitle
  "Downloads, installs and restarts the app"). When on, a found update
  downloads and installs with no click: a notification says it is installing,
  the app quits, the new version starts.
- It waits for a quiet moment: not while the settings window is open and not
  within 10 minutes of a meeting's start; it looks again each minute.
- Just before quitting, the app writes `<state dir>/update-notice.json`
  (`from`, `to`). The next start reads it:
  - running `to`: a notification "Updated to X" is sent, and the tray menu and
    popover show "Updated to X. See what's new". Both come back at each start
    until the user clicks that item, which opens the release page and deletes
    the file.
  - running an older version: the install did not happen (a failed
    installer). The file is marked `failed`, and that release is not
    installed on its own again; the user is asked as in R4. A newer release
    installs on its own again.
- On Windows the app is installed per user (R5), so an update needs no
  administrator approval and is fully clickless.
- Installs by a package manager are never touched.

### R5. Install

**Restart and install** quits the app, releases the single-instance lock, and:

- **Windows:** starts the downloaded installer silently with `/S /UPDATE`
  and waits for it. The installer is per user
  (`%LOCALAPPDATA%\Programs\YoureMissingAMeeting`, HKCU keys,
  `RequestExecutionLevel user`), so there is no UAC prompt. The app's process, and the "Reopen if closed"
  supervisor, still run `ymm.exe`, so in update mode the installer does not
  wait for it to be free: it renames the running `ymm.exe` to `ymm.exe.old`
  (or `.old2`), copies the new one, puts the old one back if the copy fails,
  and starts the new version. The old file is deleted by the next install, or
  at the next Windows restart. Before this, the silent installer waited for
  `ymm.exe` to be free, which it never was, and gave up without installing.
- **Moving off Program Files:** releases before the per-user installer
  installed under Program Files with HKLM keys. The first per-user install
  (an in-app update from such a release, which passes only `/S`, or a manual
  install) puts the app in the per-user folder and starts it, then starts
  itself elevated with `/REMOVEPROGRAMFILESCOPY`, once (UAC prompt). The app
  is started first because a silent installer's prompt can open behind other
  windows and wait there. That copy deletes the old
  files by name, moving a still-running `ymm.exe` aside for deletion at the
  next restart, and the HKLM keys. It does not run the old uninstaller, which
  would also delete the Start menu entry and the start-at-login entry the new
  copy uses. HKCU `ProgramFilesCopyRemoved` records that it was asked, so
  declining is not asked again; the old copy is then left in place, unused.
- **macOS:** swaps the running `.app` bundle for the downloaded one, then
  reopens it. The old bundle is restored if the swap fails.
- **Linux:** replaces the running binary in place, then starts it again. When
  the binary is not writable (installed from `.deb`/`.rpm` into
  `/usr/local/bin`), the row says so and offers the releases page.

### R6. Settings

| Setting | `.env` key | Default |
|---|---|---|
| Check for updates automatically | `OUTLOOK_ALERTS_UPDATE_CHECK` (written only as `false`) | on |
| Download updates automatically | `OUTLOOK_ALERTS_UPDATE_AUTO_DOWNLOAD` (written only as `true`) | off |
| Install updates automatically | `OUTLOOK_ALERTS_UPDATE_AUTO_INSTALL` (written only as `false`) | on |

### R7. Release pipeline

The release workflow's `sign-release` job publishes `ymm_<tag>_SHA256SUMS`,
covering every file in the release, and its Sigstore bundle. It also publishes
unsigned `<asset>.sha256` files next to the macOS archives and the Windows
installer for people checking by hand; the app does not use them.

## Acceptance criteria

- [ ] Settings has an About item; the pane shows version, authorship card,
      updates, license and links as in R1.
- [ ] The authorship card reads as human software written by AI.
- [ ] Check now reports "up to date" or "Version X is available".
- [ ] With auto-install off and auto-download on, an available update
      downloads, a notification appears, and nothing installs until the user
      clicks Restart and install.
- [ ] With auto-install on, an update installs and the app restarts with no
      click (no UAC prompt on Windows), then shows "Updated to X" until the
      user clicks it.
- [ ] A download whose checksum does not match is rejected and the reason shown.
- [ ] A release that is unsigned or badly signed is refused and the reason shown.
- [ ] Restart and install relaunches into the new version on Linux and macOS
      and runs the installer on Windows.
- [ ] Both switches persist in `.env` and survive a restart.
- [ ] `go test ./...` passes and coverage stays at or above 90%.

## Out of scope

- Code signing and notarisation (tracked separately).
- Delta updates, rollback to an older version, and pre-release channels.
- Updating the headless `ymmd` service; containers update by image tag.
