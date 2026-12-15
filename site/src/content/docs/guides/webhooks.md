---
title: Webhooks
description: Send meeting reminders to Slack, Discord, ntfy (phone push), any JSON endpoint, or 100+ services through Apprise. Per-calendar routing and custom headers.
---

Webhooks send every reminder, and every [change alert](/guides/change-alerts/), somewhere besides your desktop. Add up to 20 in the **Webhooks** pane. Each one has a **URL**, a **Format**, optional **calendar routing** and optional **headers**. **Send test** posts a sample message so you can check it arrives.

![Settings, Webhooks pane with a Slack webhook expanded, showing format and calendar routing](../../../../../docs/images/settings-webhook-editor.png)

## Formats

| Format | Use it for | URL |
|---|---|---|
| `slack` | A Slack channel or DM | A Slack incoming webhook URL, `https://hooks.slack.com/services/...` |
| `discord` | A Discord channel | A Discord webhook URL |
| `ntfy` | Push to your phone with the [ntfy](https://ntfy.sh) app | The topic URL, such as `https://ntfy.sh/my-topic` |
| `json` (default) | Your own service, Home Assistant, n8n, Zapier and the like | Any `http://` or `https://` endpoint |
| `apprise` | Telegram, Pushover, Matrix, email and 100+ others | An [Apprise](https://github.com/unraid/apprise-go) URL, such as `tgram://bot_token/chat_id` |

The exact bodies are listed in [Webhook payloads](/reference/webhook-payloads/).

### Phone reminders with ntfy

1. Install the ntfy app on your phone.
2. Pick a topic name that is hard to guess, such as `ymm-7f3k2q9x`, and subscribe to it in the app. Anyone who knows a topic name on the public server can read it.
3. Add a webhook with format `ntfy` and URL `https://ntfy.sh/ymm-7f3k2q9x`.
4. Click **Send test**.

A self-hosted ntfy server works the same way: use its topic URL.

### Apprise

Choosing the **Apprise** format shows a searchable list of services and a form for the one you pick. Secrets are masked in the URL preview. **Advanced: paste a raw Apprise URL** always works, and is all you see if the service list cannot load. Delivery happens inside the app, so you do not need to run an Apprise server.

## Route calendars

**Calendars (none means all)** limits a webhook to some calendars. For example, send only *Work* reminders to the team Slack channel and everything to your phone. In the settings file this is a comma-separated list of calendar numbers, starting at 1:

```ini
OUTLOOK_ALERTS_WEBHOOK_CALENDARS=1,3
```

## Custom headers

Add headers, one per line, such as `Authorization: Bearer abc123` or `X-Team: platform`. In the settings file they are stored on one line, separated by commas. A comma inside a value is written as `\,`:

```ini
OUTLOOK_ALERTS_WEBHOOK_HEADERS=Authorization: Bearer abc123, X-Team: platform
```

## Delivery

- Failed deliveries are retried with exponential backoff on rate limits (429), server errors (5xx) and network errors, which are common right after a laptop wakes. A server's `Retry-After` is honoured, up to 30 seconds between attempts.
- After 2 minutes a reminder is abandoned, because by then it is too late to be useful.
- Custom headers are never sent on to another host if the server redirects, and a redirect from `https` to `http` is refused.
- A `301`, `302` or `303` redirect is refused too, because following it would resend the message as an empty `GET`. The error says so: use the address the server redirects to.
- Pausing alerts and muting a calendar silence webhooks too.

## Several meetings at once

Meetings that start at the same minute are sent as one message in Slack, Discord, ntfy and Apprise ("2 meetings in 5 min", one title per line). JSON webhooks still get one payload per meeting.

## Settings file keys

The first webhook uses `OUTLOOK_ALERTS_WEBHOOK_URL`, `_FORMAT`, `_HEADERS` and `_CALENDARS`. The others are numbered from 2 to 20: `OUTLOOK_ALERTS_WEBHOOK_2_URL`, `OUTLOOK_ALERTS_WEBHOOK_2_FORMAT` and so on. See the [configuration reference](/reference/configuration/#webhooks).
