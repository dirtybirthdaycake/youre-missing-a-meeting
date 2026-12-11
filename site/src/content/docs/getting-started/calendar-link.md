---
title: Find your calendar link
description: How to get the ICS, iCal or WebCal link for Outlook / Microsoft 365, Google Calendar, Apple iCloud, Fastmail, Proton, Nextcloud and other calendars.
---

You're Missing a Meeting reads a calendar through its published **ICS link** (also called an iCal, iCalendar or WebCal link). Almost every calendar service can publish one, and you do not need to sign in to anything from the app.

| Calendar | Where to look |
|---|---|
| **Outlook / Microsoft 365** (web) | Settings > Calendar > Shared calendars > **Publish a calendar**, then copy the ICS link. |
| **Google Calendar** | Settings > *your calendar* > Integrate calendar > **Secret address in iCal format**. |
| **Apple iCloud** | Calendar app > share the calendar as a **Public Calendar**, then copy the `webcal://` link. |
| **Fastmail, Proton, Nextcloud, Zoho, ...** | Look for "Share", "Export" or "Subscribe" and an ICS, iCal or WebCal URL. |

The app accepts links that start with `https://`, `http://` or `webcal://`.

:::caution[Treat the link like a password]
Anyone who has a published calendar link can read that calendar. The app keeps it on your machine only, in your settings file, and never writes it to the log. Don't paste it into chats or issues. If a link leaks, most calendar services let you reset it.
:::

## Free/busy-only links

Some services, Outlook in particular, let you publish a calendar with **availability only**: every event is just "Busy" or "Tentative" with no title. The app detects these feeds and announces blocks as "Busy block on Work starts in 5 min". See [Free/busy calendars](/guides/free-busy/) for what you can do with them, such as naming recurring slots.

## Links that need a login

If your calendar server only serves the feed after a login, add a bearer token or a username and password in the calendar's **Sign-in** section. See [Calendars](/guides/calendars/#private-feeds).

## If the link does not work

Click **Test feed** in the calendar's settings. The most common answers are:

- **"server returned an HTML page (probably a login redirect)"**: the link is a web page, not a feed. Copy the ICS link, not the address of the calendar website.
- **"unexpected status 401" or "403"**: the feed needs a login, or the link has been reset.
- **"feed is larger than 10 MB"**: the calendar is too large to read. Publish a smaller calendar, or a shorter date range if your service allows it.

More in [Troubleshooting](/troubleshooting/).
