# Hosted reminders on Cloudflare Workers

Meeting reminders on your phone without installing anything or running a
server. You deploy this Worker to **your own** free Cloudflare account. Your
calendar URL stays in your account as an encrypted secret, and no shared
service ever sees it. A published calendar URL works like a password, so
keep it there.

[![Deploy to Cloudflare](https://deploy.workers.cloudflare.com/button)](https://deploy.workers.cloudflare.com/?url=https://github.com/dirtybirthdaycake/youre-missing-a-meeting/tree/main/hosted/cloudflare-worker)

## Setup

1. Copy your calendar's ICS link. In Outlook on the web it is under
   Settings > Calendar > Shared calendars > Publish a calendar. In Google
   Calendar it is the "Secret address in iCal format".
2. Pick an ntfy topic name that is hard to guess, e.g. `ymm-7f3k2q9x`.
3. Click **Deploy to Cloudflare** and sign in. When asked for secrets, set:
   - `CALENDAR_URL` to the ICS link.
   - `WEBHOOK_URL` to `https://ntfy.sh/<your topic>`.
   - `CALENDAR_AUTH` only if your feed needs a login. With several calendars,
     list the one that needs it first: the login goes only to calendars on
     that host.
4. Install the ntfy app on your phone and subscribe to your topic.

Reminders arrive within about a minute of the reminder time.

## Settings

The plain variables are in `wrangler.toml`. You can change them in the
Cloudflare dashboard under Workers > ymm-reminders > Settings > Variables:

| Variable | Default | Meaning |
|---|---|---|
| `REMINDER_MINUTES` | `5` | Minutes before the start, comma separated (`10,1`); at most 40320 (four weeks). |
| `TIMEZONE` | `UTC` | Your IANA zone, e.g. `Europe/Berlin`. Used for times in messages, all-day and floating events. |
| `WEBHOOK_FORMAT` | `ntfy` | `ntfy`, `slack`, `discord` or `json`, with the same payloads as the desktop app. |
| `SKIP_FREE`, `SKIP_ALL_DAY` | `true` | Skip meetings marked free (invitations you have not answered are kept), and all-day events. Meetings you declined are always skipped when the feed is named after your address, as Google's is. |
| `FREEBUSY` | `auto` | Free/busy-only feeds become "Busy block on ..." reminders (`on`, `off`). |
| `CHANGE_ALERTS` | `false` | Alert when meetings in the next `CHANGE_WINDOW_HOURS` are added, moved or cancelled. |

## Deploy without the button

```bash
npm ci
```

```bash
npx wrangler deploy
```

```bash
npx wrangler secret put CALENDAR_URL
```

```bash
npx wrangler secret put WEBHOOK_URL
```

## Limits

The Worker runs every minute. It fetches the feed every
`FETCH_INTERVAL_MINUTES`, and every minute while a reminder is near. It uses
a conditional GET and caches the expanded schedule in KV, so most runs do
not parse anything. Sent reminders are recorded in KV, so a retried or
overlapping run does not send them twice. The scheduling rules and messages
follow the desktop app, and the tests run against the same `testdata/`
fixtures.
