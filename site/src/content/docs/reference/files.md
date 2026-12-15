---
title: Files and folders
description: Where You're Missing a Meeting keeps its .env settings file, state files and log on Windows, macOS and Linux, and how the settings file is found.
---

## The settings directory

| OS | Path |
|---|---|
| Windows | `%APPDATA%\youre-missing-a-meeting\` |
| macOS | `~/Library/Application Support/youre-missing-a-meeting/` |
| Linux | `$XDG_CONFIG_HOME/youre-missing-a-meeting/`, or `~/.config/youre-missing-a-meeting/` |

## How the settings file is found

The desktop app uses the first of these that applies:

1. `.env` in the settings directory, if it exists.
2. `.env` next to the executable, for portable installs.
3. `.env` in the current directory.
4. A new `.env` in the settings directory.

A `.env` next to the executable or in the current directory is only used when it looks like a settings file for this app, so starting the app inside a project folder never loads that project's unrelated `.env`. If that file sits in a folder you cannot write to, such as Program Files, it is copied to the settings directory once and the copy is used from then on.

`--env /path/to/.env` loads a specific file instead.

## What is in the directory

| File | Contents |
|---|---|
| `.env` | Your settings. Contains calendar links, tokens and webhook URLs: keep it private. |
| `state.json` | Reminders already sent, so none is sent twice. |
| `snooze.json` | Active snoozes. |
| `pause.json` | Only while alerts are paused: when the pause ends. |
| `snapshot.json` | Each calendar's last fetch, for [change alerts](/guides/change-alerts/). |
| `ymm.log` | The log. Rotated to `ymm.log.old` when it passes 1 MB. |
| `updates/` | The last downloaded update, waiting to be installed. |
| `ymm.lock` | macOS and Linux only: held while the app runs, so a second copy does not start. Safe to delete while the app is not running. |

The log never contains your calendar links or their credentials.

## Headless service

`ymmd` keeps `state.json`, `snooze.json`, `pause.json`, `snapshot.json` and `ymm.lock` in its state directory: `--state-dir`, or `$YMM_STATE_DIR`, or the settings directory above. Its settings come from `--config` and the environment, and it logs to standard error.

## Resetting

To start from scratch, quit the app and delete the settings directory. To keep your calendars but forget sent reminders and snoozes, delete only `state.json` and `snooze.json`.
