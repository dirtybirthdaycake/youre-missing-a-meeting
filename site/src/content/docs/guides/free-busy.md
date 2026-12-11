---
title: Free/busy calendars
description: Get reminders from availability-only calendar feeds that just say Busy or Tentative. Name recurring slots, skip out-of-office blocks, and remind only for the first of back-to-back blocks.
---

Some calendars are published with **availability only**: every event is a nameless "Busy", "Tentative" or "Out of office" block. Outlook offers this when you publish a calendar, and it is a handy way to follow a colleague's or manager's availability without seeing their meeting details.

## Detection

The **Free/busy feed** setting on each calendar has three choices:

| Choice | `.env` value | Meaning |
|---|---|---|
| **Detect** | `auto` (default) | Treated as free/busy when every event is an anonymous placeholder block. |
| **Always** | `on` | Always treated as free/busy. |
| **Never** | `off` | Treated as a normal calendar. |

## What reminders look like

Blocks are announced with the calendar's name, for example:

> Busy block on Alex starts in 5 min (10:00 AM–10:30 AM, 30 min)

## Options

- **Remind for out-of-office blocks** (off by default). Out-of-office and working-elsewhere blocks are skipped unless this is on.
- **Only the first of back-to-back blocks** (off by default). When one block starts exactly as another ends, only the first is reminded.

## Name recurring slots

If you know that Tuesday at 10:00 is always sprint planning, you can give that slot a name. Label rules are set in the [settings file](/reference/configuration/#freebusy) with `OUTLOOK_ALERTS_CALENDAR_LABELS` (or `OUTLOOK_ALERTS_CALENDAR_N_LABELS` for calendar *N*):

```ini
OUTLOOK_ALERTS_CALENDAR_LABELS=Tue 10:00/60=Sprint planning; Mon 09:30=Standup
```

Each rule is:

1. a three-letter weekday (`Mon` to `Sun`),
2. the start time in 24-hour form,
3. optionally `/` and the length in minutes, to match only blocks of that length,
4. `=` and the label.

Rules are separated by `;`. A label may contain `=`. To put a `;` in a label, write `\;`. Rules that do not parse are skipped. Times are matched against the clock you see, in your display time zone.

A block that matches a rule is announced by its label, such as "Sprint planning starts in 5 min".
