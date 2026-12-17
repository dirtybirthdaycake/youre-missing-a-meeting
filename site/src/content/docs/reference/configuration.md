---
title: Configuration reference
description: Every setting in the You're Missing a Meeting .env file, with defaults and examples. Calendars, reminders, webhooks, free/busy, change alerts, updates and more.
---

Most people never need this page: the Settings window writes everything for you. All settings are stored in a plain `.env` file, which is handy for scripting, backups and the [headless service](/guides/headless/). See [Files and folders](/reference/files/) for where it lives.

## Format

One `KEY=value` per line. Lines starting with `#` are comments. The app keeps your comments and any keys it does not recognise when it saves.

Booleans are `true` or `false` (`1` and `yes` also mean true). Lists are comma separated.

A `.env` saved by the app loads as is, including values with spaces or quotes. If you edit it by hand, put any value containing a backslash in double quotes and write each backslash as `\\`.

## Calendars

The first calendar uses the keys below. Calendars 2 to 20 use the same keys with their number after `CALENDAR_`: `OUTLOOK_ALERTS_CALENDAR_2_URL`, `OUTLOOK_ALERTS_CALENDAR_2_NAME`, and so on. The three keys that have no `CALENDAR` in their name gain one too: `OUTLOOK_ALERTS_CALENDAR_2_REMINDER_MINUTES`, `OUTLOOK_ALERTS_CALENDAR_2_SKIP_FREE` and `OUTLOOK_ALERTS_CALENDAR_2_SKIP_ALL_DAY`.

| Key (first calendar) | Default | Meaning |
|---|---|---|
| `OUTLOOK_ALERTS_CALENDAR_URL` | required | ICS feed. `https://`, `http://` or `webcal://`. |
| `OUTLOOK_ALERTS_CALENDAR_NAME` | | Name shown in the tray and in reminders. |
| `OUTLOOK_ALERTS_REMINDER_MINUTES` | `5` | Minutes before the start, such as `15,5,0`; at most 40320 (four weeks). |
| `OUTLOOK_ALERTS_SKIP_FREE` | `false` | Skip events marked Free. |
| `OUTLOOK_ALERTS_SKIP_ALL_DAY` | `false` | Skip all-day events. |
| `OUTLOOK_ALERTS_CALENDAR_ONLY_ACCEPTED` | `false` | Remind only for meetings you accepted. Declined meetings are never reminded either way. |
| `OUTLOOK_ALERTS_CALENDAR_MY_EMAIL` | feed's address | The address whose replies to invitations count. |
| `OUTLOOK_ALERTS_CALENDAR_MUTED` | `false` | Show meetings but send no alerts. |
| `OUTLOOK_ALERTS_CALENDAR_CHANGE_ALERTS` | `true` | Set `false` to turn off [change alerts](/guides/change-alerts/) for this calendar. |
| `OUTLOOK_ALERTS_CALENDAR_BEARER_TOKEN` | | Sent as `Authorization: Bearer <token>`. |
| `OUTLOOK_ALERTS_CALENDAR_USERNAME` | | HTTP Basic auth user name. |
| `OUTLOOK_ALERTS_CALENDAR_PASSWORD` | | HTTP Basic auth password. |

### Free/busy

| Key (first calendar) | Default | Meaning |
|---|---|---|
| `OUTLOOK_ALERTS_CALENDAR_FREEBUSY` | `auto` | `auto` detects free/busy-only feeds, `on` and `off` override. |
| `OUTLOOK_ALERTS_CALENDAR_FREEBUSY_INCLUDE_AWAY` | `false` | Also remind for out-of-office and working-elsewhere blocks. |
| `OUTLOOK_ALERTS_CALENDAR_FREEBUSY_FIRST_ONLY` | `false` | Only remind for the first of back-to-back blocks. |
| `OUTLOOK_ALERTS_CALENDAR_LABELS` | | Name recurring slots, such as `Tue 10:00/60=Sprint planning; Mon 09:30=Standup`. See [Free/busy calendars](/guides/free-busy/#name-recurring-slots). |

Calendar *N* uses `OUTLOOK_ALERTS_CALENDAR_N_FREEBUSY` and so on.

## Webhooks

The first webhook uses the keys below. Webhooks 2 to 20 use `OUTLOOK_ALERTS_WEBHOOK_2_URL`, `OUTLOOK_ALERTS_WEBHOOK_2_FORMAT`, and so on.

| Key | Default | Meaning |
|---|---|---|
| `OUTLOOK_ALERTS_WEBHOOK_URL` | | Where to send. For `apprise`, an Apprise URL. |
| `OUTLOOK_ALERTS_WEBHOOK_FORMAT` | `json` | `json`, `slack`, `discord`, `ntfy` or `apprise`. |
| `OUTLOOK_ALERTS_WEBHOOK_HEADERS` | | `Name: value` pairs separated by commas. Write a comma inside a value as `\,`. |
| `OUTLOOK_ALERTS_WEBHOOK_CALENDARS` | all | Calendar numbers to send, such as `1,3`. Empty means all. |

See [Webhooks](/guides/webhooks/).

## Alerts

| Key | Default | Meaning |
|---|---|---|
| `OUTLOOK_ALERTS_DESKTOP_NOTIFICATIONS` | `true` | Native OS notifications. Ignored by `ymmd`. |
| `OUTLOOK_ALERTS_DAILY_AGENDA` | `false` | Morning agenda digest. |
| `OUTLOOK_ALERTS_DAILY_AGENDA_TIME` | `08:00` | When to send it, `HH:MM` in 24-hour form. |
| `OUTLOOK_ALERTS_LATE_WINDOW_MINUTES` | `10` | How late a missed reminder is still delivered, 0 to 1440. |
| `OUTLOOK_ALERTS_CHANGE_WINDOW_HOURS` | `24` | Change alerts cover meetings starting within this many hours. The app holds 45 days of meetings, so a value above 1080 acts as 1080. |
| `OUTLOOK_ALERTS_CHANGE_ALERT_DETAILS` | `false` | Also alert on renames and location changes. |

## General

| Key | Default | Meaning |
|---|---|---|
| `OUTLOOK_ALERTS_TIMEZONE` | system zone | IANA zone name, such as `America/New_York`, for display and for all-day and floating events. |
| `OUTLOOK_ALERTS_TIME_FORMAT` | system | `12h` ("3:04 PM") or `24h` ("15:04") for times in the tray, notifications, webhook messages and change alerts. Unset follows the operating system's region settings, or 12h when it names no region. |
| `OUTLOOK_ALERTS_CHECK_INTERVAL` | `60` | Seconds between feed fetches, 10 to 3600. |
| `OUTLOOK_ALERTS_START_AT_LOGIN` | `false` | Start the app when you log in. |
| `OUTLOOK_ALERTS_REOPEN_IF_CLOSED` | `false` | Start the app again if it crashes or is ended from Task Manager or Activity Monitor. Quit from the tray is respected. Takes effect the next time the app starts. Ignored by `ymmd`. |
| `OUTLOOK_ALERTS_UPDATE_CHECK` | `true` | Check for updates daily. Only `false` is written. |
| `OUTLOOK_ALERTS_UPDATE_AUTO_DOWNLOAD` | `false` | Download updates in the background. Installing still asks. |
| `OUTLOOK_ALERTS_UPDATE_AUTO_INSTALL` | `true` | Download and install updates and restart the app, with no click, then show "Updated to" until it is clicked. Waits for a moment with no meeting about to start. Only `false` is written. Ignored by `ymmd`. |

## Environment variables

| Variable | Used by | Meaning |
|---|---|---|
| `YMM_STATE_DIR` | `ymmd` | Directory for state files, if `--state-dir` is not given. |

`ymmd` also reads every `OUTLOOK_ALERTS_*` key from the environment, and the environment wins over the settings file.

## Full example

```ini
# Primary calendar
OUTLOOK_ALERTS_CALENDAR_URL=https://outlook.office365.com/owa/calendar/.../calendar.ics
OUTLOOK_ALERTS_CALENDAR_NAME=Work
OUTLOOK_ALERTS_REMINDER_MINUTES=15,5
OUTLOOK_ALERTS_SKIP_FREE=true
OUTLOOK_ALERTS_SKIP_ALL_DAY=true

# A colleague's availability
OUTLOOK_ALERTS_CALENDAR_2_URL=https://outlook.office365.com/owa/calendar/.../reachcalendar.ics
OUTLOOK_ALERTS_CALENDAR_2_NAME=Alex
OUTLOOK_ALERTS_CALENDAR_2_REMINDER_MINUTES=0
OUTLOOK_ALERTS_CALENDAR_2_FREEBUSY=auto

# Work reminders to Slack, everything to the phone
OUTLOOK_ALERTS_WEBHOOK_URL=https://hooks.slack.com/services/...
OUTLOOK_ALERTS_WEBHOOK_FORMAT=slack
OUTLOOK_ALERTS_WEBHOOK_CALENDARS=1
OUTLOOK_ALERTS_WEBHOOK_2_URL=https://ntfy.sh/my-hard-to-guess-topic
OUTLOOK_ALERTS_WEBHOOK_2_FORMAT=ntfy

OUTLOOK_ALERTS_DAILY_AGENDA=true
OUTLOOK_ALERTS_DAILY_AGENDA_TIME=08:00
OUTLOOK_ALERTS_TIMEZONE=America/New_York
OUTLOOK_ALERTS_START_AT_LOGIN=true
```
