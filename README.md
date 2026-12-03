# You're Missing a Meeting

> A lightweight, cross-platform system tray app that watches your iCal/WebCal calendar feeds and fires desktop notifications before your meetings start.

[![Desktop CI](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/actions/workflows/ci-desktop.yml/badge.svg)](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/actions/workflows/ci-desktop.yml)
[![Go 1.24](https://img.shields.io/badge/go-1.24-blue.svg)](https://golang.org/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

---

## Overview

`ymm` runs silently in your system tray, polls one or more iCal/WebCal URLs on a smart schedule, and pops a native OS notification before each meeting. No browser extension, no calendar app required — just a URL and a binary.

```
Tray popover (left-click the tray icon)
┌──────────────────────────────────────┐
│  Up next                      ⟳  ⚙   │
│ ┌──────────────────────────────────┐ │
│ │ 4:12  until start                │ │
│ │ Design review                    │ │
│ │ 10:30 to 11:15 · Work · Overlaps │ │
│ │ [Join Zoom]   Remind me in 5m 10m│ │
│ └──────────────────────────────────┘ │
│  > LATER TODAY                    3  │
│  14:00  Sprint planning   Work       │
│  ──────────────────────────────────  │
│  Pause alerts                  ( o)  │
│  (● Work) (○ Home)                   │
└──────────────────────────────────────┘
Right-click: Open · Settings… · Pause alerts · Quit
```

---

## Features

| Feature | Detail |
|---|---|
| **Native OS notifications** | Dispatches to Windows Action Center, macOS Notification Center, and Linux FreeDesktop/D-Bus |
| **Tray popover** | Left-click the tray icon for a live countdown to the next meeting, a Join button, the rest of today, pause and per-calendar mute. Right-click keeps a small native menu |
| **System tray icon** | Flat indigo calendar icon; turns orange-badged when a notification fires |
| **Conflict detection** | The popover names the meeting a meeting overlaps ("Overlaps 1:1 with Sam") |
| **Snooze** | "Remind me in 5 / 10 / 30 min" from the popover re-announces the meeting when the time is up |
| **Multiple calendar feeds** | Unlimited iCal/WebCal URLs; each has its own name and reminder schedule |
| **Configurable reminders** | Per-calendar list of minutes-before (e.g. `15,5,0`) |
| **Conference URL extraction** | Finds Teams, Zoom, Meet, Webex links from location, URL, or description fields |
| **Daily agenda** | Optional morning digest of the day's meetings at a configurable time |
| **Webhooks** | POST notifications to Slack, Discord, ntfy, or any JSON endpoint |
| **Skip free / all-day** | Filter out events marked as Free or all-day |
| **Auto-update check** | Polls GitHub Releases every 24 h; shows a tray banner when a new version is available |
| **Start at login** | Registers with the OS autostart mechanism on each platform |
| **Single-instance lock** | A second launch exits instead of sending every reminder twice |
| **Smart polling** | Next fetch is scheduled relative to the nearest upcoming meeting |
| **Pause alerts** | Silences desktop and webhook alerts for 30 minutes, 1 hour, the rest of today, or until resumed. The pause survives a restart |
| **Change alerts** | Tells you when a meeting in the next 24 hours is added, moved or cancelled, including changes made while the app was closed |

---

## Installation

### Pre-built binaries

Download the latest release for your platform from the [Releases](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases) page.

| Platform | Archive |
|---|---|
| macOS arm64 (Apple Silicon) | `ymm_vX.Y.Z_darwin_arm64.tar.gz` |
| macOS amd64 (Intel) | `ymm_vX.Y.Z_darwin_amd64.tar.gz` |
| Linux amd64 | `ymm_vX.Y.Z_linux_amd64.tar.gz` |
| Windows amd64 | `ymm_vX.Y.Z_windows_amd64.zip` |

Extract and run `ymm` (or `ymm.exe`). On first launch with no config file detected, the Settings window opens automatically.

### Nothing to install

To get reminders on your phone with no app on your computer and no server, deploy the [Cloudflare Worker](hosted/cloudflare-worker/README.md) to your own free Cloudflare account.

### Build from source

```bash
git clone https://github.com/dirtybirthdaycake/youre-missing-a-meeting.git
cd youre-missing-a-meeting/desktop

# Linux — requires libgl and X11/Wayland headers
sudo apt-get install libgl1-mesa-dev xorg-dev libayatana-appindicator3-dev

go build -o ymm ./cmd/ymm
./ymm
```

---

## Configuration

Settings are stored in a `.env` file. The app looks next to the executable, then in the current directory, then in the per-user settings directory:

| OS | Path |
|---|---|
| macOS | `~/Library/Application Support/youre-missing-a-meeting/.env` |
| Linux | `$XDG_CONFIG_HOME/youre-missing-a-meeting/.env` or `~/.config/youre-missing-a-meeting/.env` |
| Windows | `%APPDATA%\youre-missing-a-meeting\.env` |

The same directory holds `state.json` (reminders already sent), `snooze.json`, `pause.json` (only while alerts are paused), `snapshot.json` (each calendar's last fetch, for change alerts), and `ymm.log`. The Windows build has no console window, so `ymm.log` is the place to look when something misbehaves.

You can also pass `--env /path/to/.env` to load a specific file, or use the **Settings** window in the tray menu.

### Key settings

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
OUTLOOK_ALERTS_CALENDAR_LABELS=Tue 10:00/60=Sprint planning; Mon 09:30=Standup

# Morning agenda digest
OUTLOOK_ALERTS_DAILY_AGENDA=true
OUTLOOK_ALERTS_DAILY_AGENDA_TIME=08:00

# Launch ymm at login
OUTLOOK_ALERTS_START_AT_LOGIN=true

# Optional webhook: json (default), slack, discord, or ntfy
OUTLOOK_ALERTS_WEBHOOK_URL=https://hooks.slack.com/services/...
OUTLOOK_ALERTS_WEBHOOK_FORMAT=slack

# Zone used to display times and to place all-day / floating events.
# Leave unset to use the system zone.
OUTLOOK_ALERTS_TIMEZONE=America/New_York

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

Additional calendar feeds use a numbered suffix: `OUTLOOK_ALERTS_CALENDAR_2_URL`, `OUTLOOK_ALERTS_CALENDAR_2_NAME`, etc. (up to 20).

### Headless mode (server, NAS, Raspberry Pi, Docker)

`ymmd` runs the same engine with no tray or window and sends reminders through webhooks only, so at least one webhook is required. It reads the same `OUTLOOK_ALERTS_*` keys from `--config <file>` and/or the environment (the environment wins), keeps its state in `--state-dir` or `$YMM_STATE_DIR`, and with `--listen :8080` serves `/healthz` and `/next` (upcoming meetings as JSON).

```bash
docker run -d --env-file .env -v ymmd-state:/state -p 127.0.0.1:8080:8080 ghcr.io/dirtybirthdaycake/ymmd:latest
```

Release archives named `ymmd_*` hold static binaries for Linux (amd64, arm64, armv7), macOS and Windows. `desktop/deploy/` has a `docker-compose.yml` and a systemd unit.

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
│   ├── webhook/       # HTTP POST formatting (JSON, Slack, Discord)
│   ├── assets/        # Embedded PNG tray icons
│   └── singleinstance/# Single-instance guard (named mutex on Windows, flock elsewhere)
└── cmd/gen-icons/     # Programmatic icon generator (run once; output committed)
```

The engine knows nothing about the UI: it reports through a `NotifyFunc` callback. One engine lives for the whole process and is restarted in place when settings change. The tray reads meetings and status from it and calls back into it for pause and snooze.

---

## Roadmap

Tracked as GitHub Issues:

| Issue | Description | Priority |
|---|---|---|
| [#3](../../issues/3) | Package macOS release as `.app` bundle | P2 |
| [#4](../../issues/4) | Settings UI: add/remove multiple calendar sources | P2 |
| [#5](../../issues/5) | Quick-join: open meeting URL directly from tray | P2 |
| [#6](../../issues/6) | Persist snooze state across restarts | P2 |
| [#7](../../issues/7) | Show next-meeting countdown in tray | P3 |
| [#8](../../issues/8) | iCal feed authentication (Basic Auth / Bearer token) | P3 |
| [#9](../../issues/9) | Linux: distribute as `.deb` and `.rpm` packages | P3 |
| [#10](../../issues/10) | Notification action buttons (Join / Snooze from toast) | P3 |
| [#11](../../issues/11) | Windows: produce an installer (`.exe`) | P3 |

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
