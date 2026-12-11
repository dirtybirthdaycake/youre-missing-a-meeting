---
title: Change alerts
description: Get notified when a meeting in the next 24 hours is added, moved or cancelled, even if it changed while the app was closed. Optional alerts on renames and location changes.
---

Change alerts tell you when your schedule changes under you: someone drops a meeting into tomorrow morning, moves your 1:1, or cancels the review you were preparing for.

## What is reported

For meetings that start within the **change window** (24 hours by default):

- **Added**: a new meeting appeared.
- **Moved**: a meeting's start or end changed.
- **Cancelled**: a meeting disappeared or was cancelled.

Turn on **Renames and location changes** in **Alerts** to also be told when only a meeting's title or location changes.

Meetings you declined are tracked but never alerted on. Pausing alerts or muting a calendar silences change alerts too, and a cancelled meeting's snoozes are dropped.

## Changes while the app was closed

The app keeps each calendar's last fetch in `snapshot.json`. When it starts, it compares the fresh feed with that snapshot, so changes made while it was not running are still reported.

## Where alerts go

Change alerts are shown as desktop notifications and sent to your [webhooks](/guides/webhooks/), like reminders. JSON webhooks receive them with `"kind": "change"` so a receiver can tell them apart. See [Webhook payloads](/reference/webhook-payloads/#change-alerts).

## Settings

| Setting | Where | `.env` key |
|---|---|---|
| Change window, in hours | **Alerts > Change alerts** | `OUTLOOK_ALERTS_CHANGE_WINDOW_HOURS` (default 24) |
| Renames and location changes | **Alerts** | `OUTLOOK_ALERTS_CHANGE_ALERT_DETAILS` |
| Turn off for one calendar | Calendar's **Change alerts** switch | `OUTLOOK_ALERTS_CALENDAR_CHANGE_ALERTS=false` |

Change alerts are on for every calendar unless you turn them off. Changing the time zone setting can raise "Moved" alerts for all-day and floating events, because their times really do move.
