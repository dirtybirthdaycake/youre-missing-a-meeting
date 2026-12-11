---
title: Troubleshooting
description: Fix common problems with You're Missing a Meeting - no tray icon, no notifications, calendar feed errors, missing reminders, wrong times, macOS blocked app and webhook failures.
---

## Start with the log

The app writes `ymm.log` in its [settings directory](/reference/files/). The Windows build has no console, so the log is the place to look when something misbehaves. It never contains your calendar links or passwords, so it is safe to attach to an issue after a quick read.

## The app does not start

- **Nothing happens on a second launch.** Only one copy runs at a time. Look for the existing icon in the tray (on Windows it may be in the overflow area behind the `^` arrow).
- **A window says the app could not start.** It names the file or folder involved and why. Most often the settings file or directory cannot be read or written: check its permissions.
- **macOS says the app cannot be opened.** See [the first-run steps](/getting-started/first-run/#macos-the-first-launch-is-blocked).

## No tray icon on Linux

The app needs a system tray (StatusNotifierItem / AppIndicator) area. KDE, Xfce, Cinnamon, MATE and most others have one. On GNOME, install and enable the AppIndicator extension, then start the app again.

## No desktop notifications

Click **Settings > Alerts > Send a test notification**.

- **Windows:** check **Settings > System > Notifications** and Focus Assist / Do Not Disturb.
- **macOS:** check **System Settings > Notifications** for YoureMissingAMeeting, and Focus.
- **Linux:** a notification daemon must be running. Most desktops include one.

Also check that **Desktop notifications** is on in **Alerts**, that alerts are not **paused** (the tray icon changes while paused), and that the calendar is not **muted**.

## Calendar errors

Click **Test feed** on the calendar. The message tells you what went wrong:

| Message | What it means |
|---|---|
| server returned an HTML page (probably a login redirect) | The link is a web page, not a calendar feed. Copy the ICS link. See [Find your calendar link](/getting-started/calendar-link/). |
| unexpected status 401 or 403 | The feed needs a login, or the link was reset. Add [sign-in details](/guides/calendars/#private-feeds) or copy a fresh link. |
| unexpected status 404 | The link no longer exists. Publish the calendar again and copy the new link. |
| feed is larger than 10 MB; it was not read | The calendar is too big. Publish a smaller calendar. |
| fetch failed: ... | A network problem: DNS, no connection, a proxy or a firewall. |

When a refresh fails, the popover says "Couldn't refresh ..." and keeps using the last good copy, so reminders still fire.

## A reminder did not arrive

- **Is the meeting filtered out?** Check **Skip meetings marked Free**, **Skip all-day events** and **Remind me about invitations I haven't accepted**. Meetings you declined are never reminded.
- **Was the computer asleep?** A missed reminder is delivered on wake only within the **late window** (10 minutes by default, in **Alerts**).
- **Was the meeting just added?** New meetings are picked up at the next fetch (every 60 seconds by default). A meeting added less than a minute before its reminder time can be missed.
- **Is the feed itself up to date?** Published calendars are refreshed by your calendar service, not by the app. Outlook and Google can take anywhere from a few minutes to several hours to update a published feed. Compare with **Test feed**.

## Times are wrong

- Check **General > Time zone**. Leave it on the system zone unless you need another.
- After travelling, restart the app: the system zone is read once at start-up.
- If a feed's events are off by whole hours, the feed may use a time zone name the app does not recognise. Please [open an issue](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/new/choose) with the event's `DTSTART` line, with private details removed.

## Webhook messages do not arrive

Click **Send test** on the webhook. Then:

- Check the URL and the **Format**. A Slack URL with the `json` format posts a body Slack rejects.
- For ntfy, use the topic URL (`https://ntfy.sh/my-topic`), not the ntfy web app address.
- Check routing: **Calendars (none means all)** may exclude the calendar.
- Look in `ymm.log`. Failed deliveries are logged with the HTTP status, and retried for up to 2 minutes.

## Updates fail

The updater refuses any download whose signature or checksum does not verify, and then links to the releases page. Verification needs to reach Sigstore's servers the first time, so it can also fail offline or behind a strict proxy. Installing by hand from the [releases page](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/latest) always works. On Linux, packages installed with `apt` or `dnf` must be updated the same way.

## Still stuck?

[Open an issue](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/new/choose) with your OS, the app version (**Settings > About**), what you expected, and the relevant lines of `ymm.log`. Never post your calendar link.
