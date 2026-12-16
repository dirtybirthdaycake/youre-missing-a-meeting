<p align="center">
  <img src="desktop/Icon.png" alt="You're Missing a Meeting icon" width="128">
</p>

<h1 align="center">You're Missing a Meeting</h1>

<p align="center">
  <strong>Never again be the person everyone is waiting for.</strong><br>
  A tiny tray app that reads your calendar feed and taps you on the shoulder before every meeting.
</p>

<p align="center">
  <a href="https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/latest"><img src="https://img.shields.io/github/v/release/dirtybirthdaycake/youre-missing-a-meeting?label=download&sort=semver" alt="Latest release"></a>
  <a href="https://github.com/dirtybirthdaycake/youre-missing-a-meeting/actions/workflows/ci-desktop.yml"><img src="https://github.com/dirtybirthdaycake/youre-missing-a-meeting/actions/workflows/ci-desktop.yml/badge.svg" alt="Desktop CI"></a>
  <a href="https://scorecard.dev/viewer/?uri=github.com/dirtybirthdaycake/youre-missing-a-meeting"><img src="https://api.scorecard.dev/projects/github.com/dirtybirthdaycake/youre-missing-a-meeting/badge" alt="OpenSSF Scorecard"></a>
  <a href="https://golang.org/dl/"><img src="https://img.shields.io/badge/go-1.27-blue.svg" alt="Go 1.27"></a>
  <img src="https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey" alt="Windows, macOS, Linux">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="License: MIT"></a>
</p>

<p align="center">
  <a href="https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/latest"><strong>Download the latest release</strong></a>
  &nbsp;·&nbsp;
  <a href="https://dirtybirthdaycake.github.io/youre-missing-a-meeting/"><strong>Documentation</strong></a>
  &nbsp;·&nbsp;
  <a href="#quick-start">Quick start</a>
  &nbsp;·&nbsp;
  <a href="#features">Features</a>
  &nbsp;·&nbsp;
  <a href="#screenshots">Screenshots</a>
  &nbsp;·&nbsp;
  <a href="#configuration-reference">Configuration</a>
</p>

---

## Why this exists

Calendar apps are good at storing meetings and bad at making sure you show up to them. Their reminders get buried under other notifications, only work while a particular app or browser tab is open, and fall apart entirely when your meetings live in a calendar your company will not let you sign in to from your own machine.

**You're Missing a Meeting** (`ymm`) takes a different approach. Give it the iCal/WebCal link that Outlook, Google Calendar, Fastmail, iCloud, Proton and almost every other calendar can publish, and it will:

- watch that feed quietly from your system tray,
- show you what is next with a live countdown and a one-click **Join** button,
- fire a native notification exactly when you asked for one, and
- optionally echo every reminder to Slack, Discord, ntfy (your phone) or any JSON endpoint.

No account, no cloud service, no browser extension, no calendar app. One small binary and a URL.

<p align="center">
  <img src="docs/images/popover.png" alt="Tray popover showing a countdown to the next meeting, a Join Zoom button and the rest of today's agenda" width="360">
  <br>
  <em>Left-click the tray icon: the next meeting, a countdown, a Join button, and the rest of your day.</em>
</p>

---

## Quick start

1. **Download** the build for your platform from the [latest release](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/latest).
2. **Run it.** On first launch the Settings window opens straight into a new calendar.
3. **Paste your calendar's ICS link** (see [Where do I find my calendar link?](#where-do-i-find-my-calendar-link)), pick when you want to be reminded, and close the window. Settings save automatically.

That is it. The indigo calendar icon in your tray is now watching your day.

---

## Download

All builds are published on the **[latest release page](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/latest)**. Pick the file that matches your machine:

| Platform | File to download | Notes |
|---|---|---|
| **Windows** (installer) | `ymm_vX.Y.Z_windows_amd64_installer.exe` | Installs, adds a Start menu entry. Recommended. |
| **Windows** (portable) | `ymm_X.Y.Z_windows_amd64.zip` | Unzip and run `ymm.exe`. No install needed. |
| **macOS** Apple Silicon (M1 and later) | `ymm_vX.Y.Z_darwin_arm64.tar.gz` | Contains the `.app` bundle. |
| **macOS** Intel | `ymm_vX.Y.Z_darwin_amd64.tar.gz` | Contains the `.app` bundle. |
| **Linux** Debian 12 / Ubuntu 22.04+ (x86-64, glibc ≥ 2.35) | `ymm_X.Y.Z_linux_amd64.deb` | `sudo apt install ./ymm_*.deb` |
| **Linux** Fedora / openSUSE (x86-64, glibc ≥ 2.35) | `ymm_X.Y.Z_linux_amd64.rpm` | `sudo dnf install ./ymm_*.rpm` |
| **Linux** any distro | `ymm_X.Y.Z_linux_amd64.tar.gz` | Extract and run `./ymm`. |
| **Headless** server / NAS / Raspberry Pi | `ymmd_X.Y.Z_<os>_<arch>.tar.gz` | No GUI, webhooks only. Linux amd64/arm64/armv7, macOS, Windows. |
| **Docker** | `ghcr.io/dirtybirthdaycake/ymmd:latest` | Headless image. See [Headless mode](#headless-mode-server-nas-raspberry-pi-docker). |

Checksums for every file are in `ymm_vX.Y.Z_SHA256SUMS` on the same page, signed
keylessly with [Sigstore](https://www.sigstore.dev/) by this repository's release
workflow (`ymm_vX.Y.Z_SHA256SUMS.sigstore.json`). The in-app updater checks the
signature before installing an update. To check by hand with
[cosign](https://github.com/sigstore/cosign):

```bash
cosign verify-blob ymm_vX.Y.Z_SHA256SUMS \
  --bundle ymm_vX.Y.Z_SHA256SUMS.sigstore.json \
  --certificate-identity https://github.com/dirtybirthdaycake/youre-missing-a-meeting/.github/workflows/release.yml@refs/tags/vX.Y.Z \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
sha256sum --check --ignore-missing ymm_vX.Y.Z_SHA256SUMS
```

> **macOS note:** the app is signed ad hoc but not notarized, so macOS blocks it the first time. On macOS 15 and later, right-click then **Open** no longer works. Open the app once, dismiss the warning, then go to **System Settings > Privacy & Security**, scroll to the message about "YoureMissingAMeeting" and choose **Open Anyway**. Or remove the quarantine flag in a terminal:
>
> ```bash
> xattr -dr com.apple.quarantine /Applications/YoureMissingAMeeting.app
> ```

Do not want to install anything at all? Deploy the [Cloudflare Worker](hosted/cloudflare-worker/README.md) to your own free Cloudflare account and get reminders on your phone through ntfy, with nothing running on your computer.

---

## Features

### Know what is next, at a glance

| | |
|---|---|
| **Tray popover** | Left-click the tray icon for a live countdown to the next meeting, its time, calendar and location, and the rest of today's agenda. Right-click keeps a small native menu. |
| **One-click join** | Finds Microsoft Teams, Zoom, Google Meet and Webex links in the location, URL or description and turns them into a **Join Zoom** / **Join Teams** button. |
| **Conflict detection** | Overlapping meetings are called out by name ("Overlaps 1:1 with Sam") so double bookings never surprise you. |
| **Alerted tray icon** | The flat indigo calendar icon gains an orange badge when a reminder fires, and changes again while alerts are paused. |
| **Morning agenda** | An optional digest of the day's meetings at a time you choose, e.g. 08:00. |

### Reminders that actually reach you

| | |
|---|---|
| **Native OS notifications** | Windows Action Center, macOS Notification Center, and Linux FreeDesktop / D-Bus. |
| **Your schedule, per calendar** | Remind at any mix of minutes before start (e.g. 15, 5 and 0) for each calendar separately. |
| **Snooze** | "Remind me in 5 / 10 / 30 min" from the popover. Snoozes survive a restart. |
| **Late reminder catch-up** | Laptop asleep when a reminder was due? It is still delivered on wake, within a window you control. |
| **Change alerts** | Find out when a meeting in the next 24 hours is added, moved or cancelled, even if the change happened while the app was closed. Optionally also on renames and location changes. |
| **Webhooks** | POST every reminder to Slack, Discord, ntfy or any JSON endpoint, with custom headers and per-calendar routing. |

### Many calendars, kept under control

| | |
|---|---|
| **Multiple feeds** | Up to 20 iCal/WebCal URLs, each with its own name, reminder schedule and filters. |
| **Private feeds** | Bearer token or HTTP Basic authentication for feeds that need a login. |
| **Free/busy-only feeds** | Feeds that only publish "Busy" blocks are detected automatically and announced as "Busy block on Work starts in 5 min". Name recurring slots ("Tue 10:00 = Sprint planning"), skip out-of-office blocks, or only remind for the first of back-to-back blocks. |
| **Filters** | Skip events marked Free, and skip all-day events. |
| **Per-calendar mute** | Mute a calendar from the popover: its meetings still show, but it stays silent. |
| **Pause alerts** | Silence desktop and webhook alerts for 30 minutes, 1 hour, the rest of today, or until resumed. The pause survives a restart. |
| **Full recurrence support** | RRULE, EXDATE, moved and cancelled single occurrences, Windows time zone names, floating and all-day events. |
| **Time zone override** | Display and interpret times in any IANA zone, or follow the system. |
| **12h or 24h times** | Show 3:04 PM or 15:04 everywhere, or follow the system's region settings. |

### Set it and forget it

| | |
|---|---|
| **Autosaving settings window** | A clean sidebar window. Every change saves on its own; mistakes are flagged inline; removals can be undone. |
| **Test buttons** | "Test feed" fetches your calendar and reports what it found; "Send test" fires a webhook; "Send a test notification" checks your OS. |
| **Import / export** | Move your whole setup between machines as one `.env` file. |
| **Start at login** | Registers with each OS's autostart mechanism. |
| **Smart polling** | The next fetch is scheduled around your nearest upcoming meeting, so it is fresh when it matters and quiet when it does not. |
| **Update check** | Checks GitHub Releases daily and shows a banner when a new version is out. |
| **Single instance** | A second launch exits instead of sending every reminder twice. |
| **Headless and hosted modes** | Run the same engine as a background service (`ymmd`, Docker image included) or as a Cloudflare Worker. |

---

## Screenshots

All settings live in one small window with four panes. Changes save as you type; the sidebar shows **Saved** when they are on disk.

<table>
  <tr>
    <td width="50%" valign="top">
      <img src="docs/images/settings-calendars.png" alt="Settings, Calendars pane listing Work, Home and Team availability feeds">
      <p><strong>Calendars.</strong> Every feed at a glance: name, masked URL and reminder schedule. Click a row to expand it in place.</p>
    </td>
    <td width="50%" valign="top">
      <img src="docs/images/settings-alerts.png" alt="Settings, Alerts pane with desktop notifications, morning agenda, late reminders and change alerts">
      <p><strong>Alerts.</strong> Desktop notifications, the morning agenda, the late-reminder window and change alerts.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <img src="docs/images/settings-general.png" alt="Settings, General pane with start at login, time zone, check interval and import/export">
      <p><strong>General.</strong> Start at login, time zone, how often to check, and settings import / export.</p>
    </td>
    <td width="50%" valign="top">
      <img src="docs/images/settings-webhook-editor.png" alt="Settings, Webhooks pane with a Slack webhook expanded, showing format and calendar routing">
      <p><strong>Webhooks.</strong> Pick a format (Slack, Discord, ntfy, JSON), route only some calendars, add custom headers, and send a test.</p>
    </td>
  </tr>
</table>

<details>
<summary><strong>Expanded calendar editor</strong> (reminder chips, filters, free/busy options and sign-in)</summary>
<br>
<p align="center">
  <img src="docs/images/settings-calendar-editor.png" alt="Expanded calendar editor with feed URL, name, reminder chips, skip toggles, free/busy options, sign-in fields and Test feed button" width="620">
</p>
</details>

---

## Who is this for?

### Everyday use

- **The back-to-back meeting day.** A countdown and a Join button in the tray beat hunting for the right browser tab with two minutes to spare.
- **Locked-down work calendars.** Your employer blocks Outlook sign-in on personal devices, but lets you publish an ICS link. `ymm` needs nothing more than that link.
- **Several calendars, one view.** Work, personal and a shared team calendar, each with its own reminder timing, in one place.
- **People who live in Slack or Discord.** Route work-calendar reminders to a private Slack channel or a Discord DM so they show up where you are already looking.
- **Reminders on your phone.** Point a webhook at an ntfy topic and your phone buzzes before every meeting, even when you are away from your desk.
- **Linux desktops.** A proper tray reminder app that does not depend on a particular desktop environment's calendar integration.

### Less obvious, just as useful

- **Watching someone else's availability.** Subscribe to a colleague's or manager's free/busy feed and get "Busy block on Alex starts in 5 min" so you know when to stop sending messages, or when they have just come free.
- **Assistants and coordinators.** Track an executive's or a whole team's calendars and be told the moment a meeting is moved or cancelled, not after the fact.
- **Shift workers and on-call rotations.** Many scheduling and rota tools export an ICS feed. Get a nudge before each shift or hand-over.
- **Classes, lectures and office hours.** University timetables and course systems often publish ICS. Never miss the start of a lecture or a TA session.
- **Recurring personal routines.** A private calendar of "take medication", "stand up and stretch" or "feed the sourdough starter" becomes a lightweight reminder system.
- **Meeting rooms and kiosks.** Run `ymmd` on a Raspberry Pi next to a room and post the room calendar's upcoming meetings to a channel or read them from the `/next` JSON endpoint for a door display.
- **Team-wide channel announcements.** One headless instance posting a shared calendar (all-hands, release trains, maintenance windows) to a team channel, with no one's laptop needing to be on.
- **Home labs and NAS boxes.** Drop the Docker image on the machine that is always on and get phone reminders without a desktop app at all.
- **Spotting surprise meetings.** Change alerts tell you when someone drops a meeting into tomorrow morning, so you find out tonight instead of at 08:59.
- **Sports fixtures and events.** Many leagues and event sites publish ICS feeds. Get a heads-up before kick-off.

---

## Where do I find my calendar link?

| Calendar | Where to look |
|---|---|
| **Outlook / Microsoft 365** (web) | Settings > Calendar > Shared calendars > **Publish a calendar**, then copy the ICS link. |
| **Google Calendar** | Settings > *your calendar* > Integrate calendar > **Secret address in iCal format**. |
| **Apple iCloud** | Calendar app > share the calendar as a **Public Calendar**, then copy the `webcal://` link. |
| **Fastmail, Proton, Nextcloud, Zoho, ...** | Look for "Share", "Export" or "Subscribe" and an ICS / iCal / WebCal URL. |

A published calendar link works like a password: anyone who has it can read your calendar. `ymm` keeps it on your machine only.

---

## Configuration reference

Most people never need to leave the Settings window. Everything it does is stored in a plain `.env` file, which is handy for scripting, backups and the headless service.

The app looks for `.env` next to the executable, then in the current directory, then in the per-user settings directory:

| OS | Path |
|---|---|
| macOS | `~/Library/Application Support/youre-missing-a-meeting/.env` |
| Linux | `$XDG_CONFIG_HOME/youre-missing-a-meeting/.env` or `~/.config/youre-missing-a-meeting/.env` |
| Windows | `%APPDATA%\youre-missing-a-meeting\.env` |

If the `.env` it finds sits in a folder the app cannot write to (such as an install folder under Program Files), it is copied to the per-user settings directory once and that copy is used from then on, so settings can still be saved.

The same directory holds `state.json` (reminders already sent), `snooze.json`, `pause.json` (only while alerts are paused), `snapshot.json` (each calendar's last fetch, for change alerts), and `ymm.log`. The Windows build has no console window, so `ymm.log` is the place to look when something misbehaves.

You can also pass `--env /path/to/.env` to load a specific file.

<details>
<summary><strong>All settings, with examples</strong></summary>

```env
# Primary calendar (iCal/WebCal URL)
OUTLOOK_ALERTS_CALENDAR_URL=https://outlook.office365.com/owa/calendar/...

# Optional display name shown in the tray
OUTLOOK_ALERTS_CALENDAR_NAME=Work

# Minutes before each meeting to remind (comma-separated)
OUTLOOK_ALERTS_REMINDER_MINUTES=15,5

# Skip events marked as "Free"
OUTLOOK_ALERTS_SKIP_FREE=true

# Skip all-day events
OUTLOOK_ALERTS_SKIP_ALL_DAY=true

# Remind only for meetings you have accepted. Off by default: invitations you
# have not answered are reminded too; declined meetings never are.
# Numbered calendars use OUTLOOK_ALERTS_CALENDAR_N_ONLY_ACCEPTED.
OUTLOOK_ALERTS_CALENDAR_ONLY_ACCEPTED=false

# The address whose answers to invitations count (read from the feed's
# ATTENDEE replies). Leave it unset to use the address the feed is named
# after, as Google's primary calendar feeds are. Numbered calendars use
# OUTLOOK_ALERTS_CALENDAR_N_MY_EMAIL.
OUTLOOK_ALERTS_CALENDAR_MY_EMAIL=you@example.com

# Mute this calendar: its meetings still show in the tray, but it sends no
# desktop or webhook alerts. Numbered calendars use OUTLOOK_ALERTS_CALENDAR_N_MUTED.
OUTLOOK_ALERTS_CALENDAR_MUTED=false

# Free/busy-only feeds (every event is just "Busy", "Tentative", ...): auto
# detects them, on/off overrides. Blocks are announced as e.g.
# "Busy block on Work starts in 5 min".
OUTLOOK_ALERTS_CALENDAR_FREEBUSY=auto
# Out-of-office and working-elsewhere blocks are skipped unless this is true.
OUTLOOK_ALERTS_CALENDAR_FREEBUSY_INCLUDE_AWAY=false
# Only remind for the first of back-to-back blocks.
OUTLOOK_ALERTS_CALENDAR_FREEBUSY_FIRST_ONLY=false
# Name recurring slots: weekday, 24-hour start, optional /minutes, then the label.
# Rules are separated by ";". A label may contain "="; write a ";" in a label as \;
OUTLOOK_ALERTS_CALENDAR_LABELS=Tue 10:00/60=Sprint planning; Mon 09:30=Standup

# Morning agenda digest
OUTLOOK_ALERTS_DAILY_AGENDA=true
OUTLOOK_ALERTS_DAILY_AGENDA_TIME=08:00

# Launch ymm at login
OUTLOOK_ALERTS_START_AT_LOGIN=true

# Optional webhook: json (default), slack, discord, ntfy, or apprise
OUTLOOK_ALERTS_WEBHOOK_URL=https://hooks.slack.com/services/...
OUTLOOK_ALERTS_WEBHOOK_FORMAT=slack

# Zone used to display times and to place all-day / floating events.
# Leave unset to use the system zone, which is read once at start-up: after
# travelling, floating and all-day events stay in the old zone until the app
# restarts. Changing this setting can raise "Moved" alerts for them.
OUTLOOK_ALERTS_TIMEZONE=America/New_York

# Show times as 12h ("3:04 PM") or 24h ("15:04") in the tray, notifications,
# webhook messages and change alerts. Leave unset to follow the system.
#OUTLOOK_ALERTS_TIME_FORMAT=24h

# How long after its scheduled time a missed reminder is still delivered
# (e.g. after the laptop wakes from sleep). Default 10.
OUTLOOK_ALERTS_LATE_WINDOW_MINUTES=10

# Change alerts (added, moved, cancelled) cover meetings starting within this
# many hours. Default 24. Turn them off per calendar with
# OUTLOOK_ALERTS_CALENDAR_CHANGE_ALERTS=false (or ..._CALENDAR_N_CHANGE_ALERTS).
OUTLOOK_ALERTS_CHANGE_WINDOW_HOURS=24
# Also alert when a meeting is renamed or its location changes.
OUTLOOK_ALERTS_CHANGE_ALERT_DETAILS=false
```

For ntfy, use the topic URL (`https://ntfy.sh/my-topic`) as the webhook URL.

For `apprise`, the webhook URL is an [Apprise](https://github.com/unraid/apprise-go) service URL such as `tgram://bot_token/chat_id`, which reaches Telegram, Pushover, Matrix, email and 100+ other services without an HTTP endpoint of your own. In the settings window, choosing the Apprise format shows a searchable service list and a form for the service you pick (secrets are masked in the preview); "Advanced: paste a raw Apprise URL" always works, and is all you see if the service list cannot load. The list comes from a snapshot of apprise-go's service schema embedded at build time; refresh it with `go generate ./internal/apprise_catalog/...` from `desktop/` after bumping apprise-go.

Meetings that start at the same minute are announced together ("2 meetings in 5 min", one title per line) in the desktop notification and in Slack, Discord and ntfy messages; JSON webhooks still get one payload per meeting. A reminder for a meeting that overlaps another adds a line such as "Overlaps Cabal Leads", and JSON payloads carry the clashing titles in `overlaps`.

Additional calendar feeds use a numbered suffix: `OUTLOOK_ALERTS_CALENDAR_2_URL`, `OUTLOOK_ALERTS_CALENDAR_2_NAME`, etc. (up to 20).

</details>

### Headless mode (server, NAS, Raspberry Pi, Docker)

`ymmd` runs the same engine with no tray or window and sends reminders through webhooks only, so at least one webhook is required. It reads the same `OUTLOOK_ALERTS_*` keys from `--config <file>` and/or the environment (the environment wins), keeps its state in `--state-dir` or `$YMM_STATE_DIR`, and with `--listen 127.0.0.1:8080` serves `/healthz` and `/next` (upcoming meetings as JSON).

These endpoints have no authentication, and `/next` returns upcoming meeting titles and join links. Bind them to `127.0.0.1` (as the Docker, compose and systemd examples do) and do not expose them beyond a trusted network; if something else needs to reach them, put them behind a reverse proxy that adds authentication. The Docker image listens on `:8080` inside the container, so publish the port to localhost only (`-p 127.0.0.1:8080:8080`).

```bash
sudo chown 10001 .env && chmod 600 .env   # the container runs as user 10001
docker run -d -v "$PWD/.env:/settings/.env:ro" -v ymmd-state:/state -p 127.0.0.1:8080:8080 \
  ghcr.io/dirtybirthdaycake/ymmd:latest --config /settings/.env
```

Mount the `.env` rather than passing `--env-file`: Docker keeps the double quotes the desktop app writes around values with spaces.

`:latest` is always the newest stable release; release candidates are published as `:rc` and `:<version>` only (see [docs/releasing.md](docs/releasing.md)).

Release archives named `ymmd_*` hold static binaries for Linux (amd64, arm64, armv7), macOS and Windows. `desktop/deploy/` has a `docker-compose.yml` and a systemd unit.

The systemd unit loads `/etc/ymmd/ymmd.env` with `EnvironmentFile=`, so systemd reads it as root and ymmd gets the values as environment variables. The file holds feed tokens, passwords and webhook URLs, so keep it private:

```bash
sudo install -D -m 600 -o root -g root .env /etc/ymmd/ymmd.env
sudo cp desktop/deploy/ymmd.service /etc/systemd/system/ && sudo systemctl enable --now ymmd
```

A `.env` saved by the desktop app loads as is, including values with spaces or quotes. If you edit it by hand, put any value containing a backslash in double quotes and write each backslash as `\\`.

### Hosted mode (Cloudflare Worker)

For phone reminders with nothing installed anywhere, deploy [`hosted/cloudflare-worker`](hosted/cloudflare-worker/README.md) to your own free Cloudflare account with one click. Your calendar URL is stored as an encrypted secret in your account only.

---

## Build from source

```bash
git clone https://github.com/dirtybirthdaycake/youre-missing-a-meeting.git
cd youre-missing-a-meeting/desktop

# Linux: requires libgl and X11/Wayland headers
sudo apt-get install libgl1-mesa-dev xorg-dev libayatana-appindicator3-dev

go build -o ymm ./cmd/ymm
./ymm
```

The headless service needs no CGo and no GUI libraries:

```bash
CGO_ENABLED=0 go build -o ymmd ./cmd/ymmd
```

---

## Architecture

```
desktop/
├── cmd/ymm/           # Entry point — wires Fyne app, engine, tray, settings
├── cmd/ymmd/          # Headless entry point: engine + webhooks, no GUI, no CGo
├── internal/
│   ├── calendar/      # iCal fetch, parse, recurrence expansion, reminder scheduling
│   ├── config/        # .env read/write, settings struct, validation
│   ├── engine/        # Background poll loop, dispatch, snooze, daily agenda
│   ├── headless/      # ymmd run loop, env overlay, /healthz and /next
│   ├── tray/          # System tray icon, right-click menu, popover window
│   ├── ui/popover/    # Tray popover content (hero card, agenda, pause, mute)
│   ├── ui/placement/  # Moves the popover next to the tray, per OS
│   ├── ui/theme/      # Colors, fonts, sizes and icons from docs/design
│   ├── ui/widgets/    # Reusable widgets (switch, chip, list group, …)
│   ├── ui/settings/   # Settings window: sidebar panes, autosave, inline Undo
│   ├── autostart/     # Platform-specific login-item registration
│   ├── updater/       # GitHub Releases version check
│   ├── webhook/       # HTTP POST formatting (JSON, Slack, Discord, ntfy) and Apprise delivery
│   ├── apprise_catalog/ # Apprise service model, URL build/parse, and the apprise-go adapter
│   ├── assets/        # Embedded PNG tray icons
│   └── singleinstance/# Single-instance guard (named mutex on Windows, flock elsewhere)
└── cmd/gen-icons/     # Programmatic icon generator (run once; output committed)
```

The engine knows nothing about the UI: it reports through a `NotifyFunc` callback. One engine lives for the whole process and is restarted in place when settings change. The tray reads meetings and status from it and calls back into it for pause and snooze.

---

## Roadmap and feedback

Planned work and known issues are tracked in [GitHub Issues](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues). Found a bug or have an idea? [Open an issue](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/new/choose). Release notes for every version are in the [changelog](CHANGELOG.md).

---

## AI Authorship

This project — from the initial architecture to the final binary — was written entirely by [Claude](https://claude.ai) (Anthropic). No human wrote any Go, CI configuration, or build tooling. The developer's role was direction, review, and iteration via chat.

### A professional developer's assessment

**What was done well:**

The codebase reflects solid Go idioms throughout. Package boundaries are clean: `calendar` owns all iCal concerns, `engine` owns the loop and dispatch logic, `config` owns persistence — none bleed into each other. The `.env` round-trip implementation (`EnvFile`) is notably careful: it preserves comments and unrecognised keys across save cycles, which is rare attention to detail for config code. Concurrency is handled correctly — mutexes guard all shared state, goroutine lifetimes are tied to `context.Context`, and `Stop()` drains cleanly. The recurrence expansion logic handles RRULE, EXDATE, and per-instance overrides in a way that would be tedious to write by hand. Test coverage is focused on the right things: parsing edge cases, recurrence expansion, and config round-trips.

**Where human review would add value:**

The settings window follows the design language in `docs/design`: changes autosave, invalid fields are flagged inline, and removals can be undone for a few seconds. The `.env` file as a configuration surface is pragmatic but not user-friendly for non-technical users; a future version would benefit from proper keychain integration for credential storage. The Windows cross-compilation via mingw works but has not been tested end-to-end on a real Windows machine — the CI runner validates the build, not the runtime behaviour. The autostart implementations are straightforward but do not handle edge cases like the executable path changing after an in-place update.

**Overall:**

For a project of this scope — cross-platform GUI app, iCal parsing with full recurrence support, CI/CD, multiple notification backends, and clean architecture — the output is production-adjacent. It is not production-ready (no code signing, no crash reporting, no telemetry, limited error surfaces in the UI), but it is a solid foundation that a small team could ship from with a few weeks of polish.

---

## License

MIT
