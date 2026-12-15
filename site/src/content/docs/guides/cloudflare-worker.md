---
title: Cloudflare Worker
description: Get meeting reminders on your phone with nothing installed anywhere. Deploy the You're Missing a Meeting Worker to your own free Cloudflare account and receive alerts through ntfy.
---

Want reminders on your phone without installing anything or running a server? Deploy the Worker in `hosted/cloudflare-worker` to **your own** free Cloudflare account. Your calendar link stays in your account as an encrypted secret, and no shared service ever sees it.

[![Deploy to Cloudflare](https://deploy.workers.cloudflare.com/button)](https://deploy.workers.cloudflare.com/?url=https://github.com/dirtybirthdaycake/youre-missing-a-meeting/tree/main/hosted/cloudflare-worker)

## Setup

1. Copy your calendar's [ICS link](/getting-started/calendar-link/).
2. Pick an ntfy topic name that is hard to guess, such as `ymm-7f3k2q9x`.
3. Click **Deploy to Cloudflare** and sign in. When asked for secrets, set:
   - `CALENDAR_URL` to the ICS link. For several calendars, put their links
     in one value, separated by spaces.
   - `WEBHOOK_URL` to `https://ntfy.sh/<your topic>`. Several webhooks are
     separated by spaces too; all use `WEBHOOK_FORMAT`.
   - `CALENDAR_AUTH` only if your feed needs a login. With several calendars,
     list the one that needs it first: the login goes only to calendars on
     that host.
4. Install the ntfy app on your phone and subscribe to your topic.

Reminders arrive within about a minute of the reminder time.

## Settings

The plain variables are in `wrangler.toml`. Change them in the Cloudflare dashboard under **Workers > ymm-reminders > Settings > Variables**:

| Variable | Default | Meaning |
|---|---|---|
| `REMINDER_MINUTES` | `5` | Minutes before the start, comma separated (`10,1`); at most 40320 (four weeks). |
| `TIMEZONE` | `UTC` | Your IANA zone, such as `Europe/Berlin`. Used for times in messages, and for all-day and floating events. |
| `WEBHOOK_FORMAT` | `ntfy` | `ntfy`, `slack`, `discord` or `json`, with the same payloads as the desktop app. |
| `SKIP_FREE`, `SKIP_ALL_DAY` | `true` | Skip meetings marked free (unanswered invitations are kept), and all-day events. Declined meetings are always skipped when the feed is named after your address, as Google's is. |
| `LATE_WINDOW_MINUTES` | `10` | A reminder missed by a late run still goes out this long after the meeting starts. |
| `FREEBUSY` | `auto` | Free/busy-only feeds become "Busy block on ..." reminders (`on`, `off`). |
| `FREEBUSY_INCLUDE_AWAY` | `false` | Also remind for out-of-office and working-elsewhere blocks. |
| `FREEBUSY_FIRST_ONLY` | `false` | Only remind for the first of back-to-back blocks. |
| `CALENDAR_NAME` | empty | Shown in free/busy block names ("Busy block on Work"). Empty, a block says "Calendar 1", "Calendar 2" and so on; set, every calendar uses the same name. |
| `CHANGE_ALERTS` | `false` | Alert when meetings in the next `CHANGE_WINDOW_HOURS` are added, moved or cancelled. |
| `CHANGE_WINDOW_HOURS` | `24` | How far ahead change alerts look, at most 672 (four weeks). |
| `CHANGE_ALERT_DETAILS` | `false` | Also alert on renames and location changes. |
| `FETCH_INTERVAL_MINUTES` | `5` | How often the feed is fetched when no reminder is near. |

## Deploy from the command line

From `hosted/cloudflare-worker`:

```bash
npm ci
npx wrangler deploy
npx wrangler secret put CALENDAR_URL
npx wrangler secret put WEBHOOK_URL
```

## How it runs

The Worker runs every minute. It fetches the feed every `FETCH_INTERVAL_MINUTES`, and every minute while a reminder is near. It uses conditional requests and caches the expanded schedule in KV, so most runs parse nothing. Sent reminders are recorded in KV, so a retried or overlapping run does not send them twice. The scheduling rules and messages follow the desktop app, and both are tested against the same calendar fixtures. One difference: meetings that start at the same minute arrive as separate messages, where the desktop app joins them into one.
