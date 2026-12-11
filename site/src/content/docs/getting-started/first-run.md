---
title: First run
description: What happens the first time you start You're Missing a Meeting, how to get past the macOS Gatekeeper warning, and how to add your first calendar.
---

## What you see

On first launch there is no calendar yet, so the **Settings** window opens straight into a new calendar. Paste your calendar's ICS link, choose when to be reminded, and close the window. Settings save automatically as you type, and the sidebar shows **Saved** once they are on disk.

From then on the app lives in your system tray (the menu bar on macOS) as an indigo calendar icon. Left-click it for the [popover](/guides/tray-and-reminders/), right-click for a small menu with **Open**, **Settings…**, **Pause alerts** and **Quit**.

## Add your calendar

1. Copy your calendar's ICS or WebCal link. [Where to find it](/getting-started/calendar-link/) covers Outlook, Google, iCloud and others.
2. Paste it into the **URL** field of the new calendar. `https://`, `http://` and `webcal://` links all work.
3. Give it a name, such as *Work*. The name shows in the popover and in reminders.
4. Pick your reminder times. The default is 5 minutes before the start. Add more chips for several reminders, such as 15 and 5.
5. Click **Test feed**. The app fetches the calendar and tells you what it found.

## Check notifications

In **Alerts**, click **Send a test notification**. If nothing appears, your operating system is probably blocking notifications for the app. See [Troubleshooting](/troubleshooting/#no-desktop-notifications).

## Start at login

Turn on **Start at login** in **General** so the app is running whenever you are. It uses each operating system's own mechanism: a LaunchAgent on macOS, the Run key on Windows, and an XDG autostart entry on Linux.

## macOS: the first launch is blocked

The app is signed ad hoc but not notarized by Apple, so macOS blocks it the first time you open it. On macOS 15 and later, right-click then **Open** no longer gets past this. Instead:

1. Open the app once and dismiss the warning.
2. Go to **System Settings > Privacy & Security**.
3. Scroll to the message about "YoureMissingAMeeting" and choose **Open Anyway**.

Or remove the quarantine flag in Terminal:

```bash
xattr -dr com.apple.quarantine /Applications/YoureMissingAMeeting.app
```

You only need to do this once. Updates installed from inside the app keep working.

## Windows: SmartScreen

The Windows installer is not signed with a commercial certificate, so SmartScreen may say it "protected your PC". Choose **More info**, then **Run anyway**. You can [verify the download](/getting-started/install/#verify-a-download-optional) first if you like.

## Only one copy runs

Starting the app a second time does nothing: the second copy sees the first and exits, so you never get every reminder twice.
