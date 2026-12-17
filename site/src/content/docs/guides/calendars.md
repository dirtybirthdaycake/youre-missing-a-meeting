---
title: Calendars
description: Add up to 20 calendar feeds, each with its own name, reminder times and filters. Private feeds with bearer tokens or basic auth, accepted-only reminders, time zones.
---

## Several calendars

Add up to **20** calendars in the **Calendars** pane. Each one has its own:

- **Name**, shown in the popover and in reminders.
- **Reminder times**, in minutes before the start.
- **Filters**: **Skip meetings marked Free**, **Skip all-day events**, and **Remind me about invitations I haven't accepted**.
- **Free/busy feed** options. See [Free/busy calendars](/guides/free-busy/).
- **Change alerts** switch. See [Change alerts](/guides/change-alerts/).

![Expanded calendar editor with feed URL, name, reminder chips, skip toggles, free/busy options, sign-in fields and Test feed button](../../../../../docs/images/settings-calendar-editor.png)

You can also mute a calendar from the tray popover: its meetings still show, but it sends no alerts.

Click a row to expand it in place. Removing a calendar can be undone for a few seconds.

## Private feeds

Some feeds need a login. Fill in the calendar's **Sign-in (optional)** field with either:

- a **bearer token**, sent as `Authorization: Bearer <token>`, or
- a **username and password**, sent with HTTP Basic authentication.

If the feed URL starts with `http://`, the settings window warns that the sign-in would be sent unencrypted. Use `https://` where you can. Credentials are never sent on to another host if the server redirects, and the app never follows a redirect from `https` down to `http`.

## Whose answers count

The app reads attendees' replies from the feed to tell which meetings you accepted, declined or have not answered yet. By default it uses the address the feed is named after, as Google's primary calendar feeds are. If your feed is named differently, set **My email** to your address.

- Meetings you declined are never reminded.
- With **Remind me about invitations I haven't accepted** turned off, invitations you have not answered are skipped too.

## Time zone

By default the app uses your computer's time zone. In **General** you can pick any IANA zone (such as `Europe/Berlin`) to display times and to place all-day and floating events.

The system zone is read once at start-up. After travelling, restart the app so all-day and floating events follow the new zone. Changing the zone setting can raise "Moved" [change alerts](/guides/change-alerts/) for those events.

## Time format

**General > Time format** shows times as 12-hour (3:04 PM) or 24-hour (15:04) in the tray, notifications, webhook messages and change alerts. **System default** follows your computer's region settings, including the 24-hour switch on macOS, and uses 12-hour when the system names no region. The JSON webhook's `start` and `end` fields stay in RFC 3339 either way.

## Recurrence and odd feeds

The app understands recurring events (RRULE, RDATE and EXDATE), moved and cancelled single occurrences, events with only a duration, all-day events, floating times, and the Windows time zone names that Outlook writes. Feeds over 10 MB are refused rather than read halfway.

## Import and export

In **General**, the **Settings file** row has **Export**, which saves your whole setup, calendars and webhooks included, as one `.env` file, and **Import**, which loads it on another machine. An import can be undone for a few seconds. The file contains your calendar links, passwords and tokens, so keep it private.
