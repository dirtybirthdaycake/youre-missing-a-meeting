---
title: Webhook payloads
description: The exact JSON bodies You're Missing a Meeting posts to JSON, Slack, Discord, ntfy and Apprise webhooks for reminders and change alerts.
---

Every webhook is an HTTP `POST` with a JSON body. Times are RFC 3339 in your display time zone.

## Reminders

### json

One payload per meeting:

```json
{
  "kind": "reminder",
  "summary": "Design review",
  "start": "2026-12-14T14:00:00-05:00",
  "end": "2026-12-14T14:30:00-05:00",
  "location": "Room 4",
  "join_url": "https://zoom.us/j/123456789",
  "organizer": "sam@example.com",
  "minutes_before": 5,
  "minutes_until_start": 5,
  "free_busy": false,
  "overlaps": ["1:1 with Sam"]
}
```

| Field | Meaning |
|---|---|
| `kind` | Always `reminder` here. Change alerts say `change`. |
| `minutes_before` | The reminder time that fired, from your settings. |
| `minutes_until_start` | Minutes from now to the start. Can differ from `minutes_before` for a late reminder. |
| `free_busy` | `true` for a [free/busy block](/guides/free-busy/). |
| `overlaps` | Titles of meetings this one overlaps. |

### slack

```json
{ "text": "Meeting in 5 min: **Design review** at 2:00 PM\nhttps://zoom.us/j/123456789" }
```

### discord

```json
{ "content": "Meeting in 5 min: **Design review** at 2:00 PM\nhttps://zoom.us/j/123456789" }
```

The Slack and Discord text is the reminder title, the meeting, and its start time. An overlap note follows on its own line, then the join link, or the location if there is no link.

### ntfy

Sent to the ntfy server root with the topic taken from your topic URL, so ntfy reads the fields:

```json
{
  "topic": "my-topic",
  "title": "Meeting in 5 min",
  "message": "...",
  "priority": 4,
  "tags": ["calendar"]
}
```

### apprise

A title and body, delivered through the Apprise service URL you configured.

### Several meetings at once

For meetings starting at the same minute, Slack, Discord, ntfy and Apprise get one message ("2 meetings in 5 min", one line per meeting). JSON gets one payload per meeting.

## Change alerts

Slack, Discord, ntfy and Apprise get one line of text, such as "Moved: Standup 10:00 AM → 10:30 AM" or "Cancelled: Design review tomorrow at 2:00 PM", titled **Calendar change** where the format has a title. JSON gets:

```json
{
  "kind": "change",
  "change": "moved",
  "message": "Moved: Design review ...",
  "summary": "Design review",
  "start": "2026-12-15T15:00:00-05:00",
  "end": "2026-12-15T15:30:00-05:00",
  "previous_start": "2026-12-14T14:00:00-05:00",
  "previous_end": "2026-12-14T14:30:00-05:00",
  "occurrences": 1,
  "free_busy": false
}
```

| `change` | Extra fields |
|---|---|
| `added` | |
| `moved` | `previous_start`, `previous_end` |
| `cancelled` | |
| `renamed` | `previous_summary` |
| `location_changed` | `location` |

`renamed` and `location_changed` are only sent when **Renames and location changes** is on. `occurrences` is more than 1 when several occurrences of a recurring meeting changed at once. A free/busy block has no identity beyond its time slot, so a moved block arrives as a cancellation and an addition ("Cancelled or moved", "New or moved").
