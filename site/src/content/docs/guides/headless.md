---
title: Headless mode (ymmd)
description: Run the You're Missing a Meeting reminder engine with no GUI on a server, NAS, Raspberry Pi or in Docker. Webhook reminders, systemd unit, docker compose, and the /healthz and /next endpoints.
---

`ymmd` runs the same reminder engine as the desktop app with no tray and no window. It sends reminders and change alerts through [webhooks](/guides/webhooks/) only, so it needs at least one webhook. It is a single static binary with no GUI libraries.

Good uses: one always-on machine posting a shared team calendar to a channel, phone reminders through ntfy without a desktop app, or a door display next to a meeting room reading `/next`.

## Configuration

`ymmd` reads the same `OUTLOOK_ALERTS_*` keys as the desktop app (see the [configuration reference](/reference/configuration/)) from:

- a settings file given with `--config <file>`, and/or
- environment variables, which win over the file.

A `.env` saved by the desktop app loads as is, so the easiest start is to set everything up in the desktop app, **Export** it, and copy the file to the server.

A minimal file:

```ini
OUTLOOK_ALERTS_CALENDAR_URL=https://calendar.example.com/feed.ics
OUTLOOK_ALERTS_CALENDAR_NAME=Team
OUTLOOK_ALERTS_REMINDER_MINUTES=10,1
OUTLOOK_ALERTS_WEBHOOK_URL=https://ntfy.sh/my-hard-to-guess-topic
OUTLOOK_ALERTS_WEBHOOK_FORMAT=ntfy
```

State (reminders already sent, snoozes, snapshots) is kept in `--state-dir`, or `$YMM_STATE_DIR`, or the per-user settings directory.

## Docker

```bash
sudo chown 10001 .env && chmod 600 .env
docker run -d --name ymmd \
  -v "$PWD/.env:/settings/.env:ro" \
  -v ymmd-state:/state \
  -p 127.0.0.1:8080:8080 \
  ghcr.io/dirtybirthdaycake/ymmd:latest --config /settings/.env
```

The container runs as user `10001`, and the desktop app saves `.env` readable by its owner only, so give the file to that user as above (on Linux; Docker Desktop on macOS and Windows does not need it). Mount the file rather than using `--env-file`: Docker's `--env-file` keeps the double quotes the desktop app puts around values with spaces, such as a calendar name, and `ymmd` reads the file exactly as the desktop app does.

The image listens on `:8080` inside the container. Publish it to localhost only, as above. `desktop/deploy/docker-compose.yml` in the repository is a ready-made compose file.

| Tag | What it is |
|---|---|
| `:latest` | Newest stable release |
| `:X.Y.Z` | A specific release |
| `:rc` | Newest release candidate |

## systemd

The repository ships a unit in `desktop/deploy/ymmd.service`. It loads `/etc/ymmd/ymmd.env` with `EnvironmentFile=`, so systemd reads it as root and `ymmd` gets the values as environment variables. The file holds feed tokens, passwords and webhook URLs, so keep it private:

```bash
sudo install -D -m 600 -o root -g root .env /etc/ymmd/ymmd.env
sudo cp desktop/deploy/ymmd.service /etc/systemd/system/
sudo systemctl enable --now ymmd
```

If you edit an env file by hand, put any value containing a backslash in double quotes and write each backslash as `\\`.

## HTTP endpoints

With `--listen 127.0.0.1:8080`, `ymmd` serves two endpoints:

| Endpoint | Returns |
|---|---|
| `GET /healthz` | `{"status": "ok", "last_fetch": "..."}`. Answers **503** until the first fetch finishes and while the last fetch failed, so container health checks notice a feed that stopped working. |
| `GET /next` | Up to 20 upcoming meetings as a JSON array: `summary`, `start`, `end`, `calendar` (number, from 1), `join_url` and `all_day`. |

Example `/next` answer:

```json
[
  {
    "summary": "Sprint planning",
    "start": "2026-12-14T10:00:00+01:00",
    "end": "2026-12-14T11:00:00+01:00",
    "calendar": 1,
    "join_url": "https://teams.microsoft.com/l/meetup-join/..."
  }
]
```

:::danger[No authentication]
These endpoints have no authentication, and `/next` returns meeting titles and join links. Bind them to `127.0.0.1` and do not expose them beyond a trusted network. If something else needs to reach them, put them behind a reverse proxy that adds authentication.

On a loopback address, `ymmd` answers only requests addressed to `localhost` or a loopback IP, and refuses others with `421`. That stops a web page in a browser on the same machine from reading `/next` through DNS rebinding. A reverse proxy on the same machine must pass a loopback `Host` (nginx's default `proxy_pass http://127.0.0.1:8080` does).
:::

## Command line

See [Command line](/reference/command-line/#ymmd) for every flag.
