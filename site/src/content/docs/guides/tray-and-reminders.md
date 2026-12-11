---
title: Tray, popover and reminders
description: How the tray icon, popover, Join button, reminders, snooze, pause, mute, morning agenda and late reminder catch-up work in You're Missing a Meeting.
---

![Tray popover showing a countdown to the next meeting, a Join Zoom button and the rest of today's agenda](../../../../../docs/images/popover.png)

## The tray icon

The app lives in your system tray as a flat indigo calendar icon.

- It gains an **orange badge** when a reminder fires.
- It changes again while alerts are **paused**, so you can see at a glance that you will not be reminded.
- **Left-click** opens the popover.
- **Right-click** opens a small menu: **Open**, **Settings…**, **Pause alerts** and **Quit**.

## The popover

The popover shows the next meeting with a live countdown, its time, calendar and location, and the rest of today's agenda underneath.

### Join button

If the meeting has a video link, the popover shows a **Join** button for it. The app looks in the event's location, URL and description, and prefers links to Microsoft Teams, Google Meet, Zoom, Webex, GoTo Meeting, BlueJeans and Whereby. When none of those is present it falls back to any other `https://` link it finds.

### Conflicts

When meetings overlap, the popover calls it out by name, for example "Overlaps 1:1 with Sam". Reminders for a meeting that overlaps another add the same line.

### Snooze

Under the next meeting, **Remind me in** offers 5, 10 and 30 minutes. Snoozes are saved, so they survive a restart.

### Status

If a calendar could not be refreshed, the popover says so ("Couldn't refresh ...") and keeps showing the last good copy. When an update is available, it shows a link to it. See [Updates](/guides/updates/).

## Reminders

Each calendar has its own list of reminder times, in minutes before the start. `15, 5, 0` means three reminders: 15 minutes before, 5 minutes before and at the start. The default is 5.

Reminders are shown as native notifications: Action Center on Windows, Notification Center on macOS, and FreeDesktop notifications over D-Bus on Linux. You can turn desktop notifications off in **Alerts** and use [webhooks](/guides/webhooks/) only.

Meetings that start at the same minute are announced together, for example "2 meetings in 5 min", with one title per line.

### Late reminders

If the computer was asleep when a reminder was due, it is still delivered when the computer wakes, as long as it is no older than the **late window**. The default is 10 minutes. Set it in **Alerts**, up to 1,440 minutes (one day). A reminder is never sent twice.

### What is not reminded

- Meetings you **declined** are never reminded, as long as the app knows your address. It uses the address the feed is named after (as Google's feeds are), or the one you set in **My email**. See [Calendars](/guides/calendars/#whose-answers-count).
- **Skip meetings marked Free** skips events marked "Free". Invitations you have not answered are still reminded.
- **Skip all-day events** skips all-day events.
- Turning off **Remind me about invitations I haven't accepted** skips invitations you have not accepted yet.

## Pause and mute

**Pause alerts** silences desktop and webhook alerts for 30 minutes, 1 hour, the rest of today, or until you resume. The pause is saved, so it survives a restart. Pause from the popover or the tray menu.

**Mute** a single calendar from the popover. Its meetings still show, but it sends no desktop or webhook alerts until you unmute it.

## Morning agenda

Turn on **Morning agenda** in **Alerts** to get a digest of the day's meetings at a time you choose, for example 08:00.

## How often calendars are checked

Each calendar is fetched once per **check interval**: 60 seconds by default, between 10 seconds and 1 hour (set it in **General**). The app asks the server whether the feed changed since the last fetch, so an unchanged feed costs very little. Reminders do not wait for the next fetch: they fire at their exact time from the last copy, even if the calendar server is slow or down.
