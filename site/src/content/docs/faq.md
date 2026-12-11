---
title: FAQ
description: Frequently asked questions about You're Missing a Meeting, the free meeting reminder app for Outlook, Google Calendar and iCloud feeds.
head:
  - tag: script
    attrs:
      type: application/ld+json
    content: |
      {
        "@context": "https://schema.org",
        "@type": "FAQPage",
        "mainEntity": [
          { "@type": "Question", "name": "Is it free?", "acceptedAnswer": { "@type": "Answer", "text": "Yes. It is open source under the MIT license, with no account, subscription or telemetry." } },
          { "@type": "Question", "name": "Do I need to sign in to Outlook or Google?", "acceptedAnswer": { "@type": "Answer", "text": "No. The app reads the ICS link that your calendar publishes. It never asks for your calendar account password." } },
          { "@type": "Question", "name": "Does my calendar data leave my computer?", "acceptedAnswer": { "@type": "Answer", "text": "Only to the webhooks you configure. There is no server run by the project, and the app has no analytics or telemetry." } },
          { "@type": "Question", "name": "Which calendars work?", "acceptedAnswer": { "@type": "Answer", "text": "Any calendar that can publish an iCal, ICS or WebCal link: Outlook and Microsoft 365, Google Calendar, iCloud, Fastmail, Proton, Nextcloud, Zoho and many more." } },
          { "@type": "Question", "name": "Can I get reminders on my phone?", "acceptedAnswer": { "@type": "Answer", "text": "Yes. Add an ntfy webhook, or deploy the Cloudflare Worker to your own free Cloudflare account to get phone reminders with nothing installed." } }
        ]
      }
---

### Is it free?

Yes. It is open source under the MIT license. There is no account, no subscription, no ads and no telemetry.

### Do I need to sign in to Outlook or Google?

No. The app reads the ICS link that your calendar publishes. It never asks for your calendar account's password, which is why it works with work calendars that do not allow sign-in from personal devices. See [Find your calendar link](/getting-started/calendar-link/).

### Does my calendar data leave my computer?

Only to the [webhooks](/guides/webhooks/) you set up, and to GitHub when it checks for updates (which you can turn off). There is no server run by this project. See [Security and privacy](/security/).

### Which calendars work?

Any calendar that can publish an iCal, ICS or WebCal link: Outlook and Microsoft 365, Google Calendar, iCloud, Fastmail, Proton, Nextcloud, Zoho and many more, as well as rota, timetable, sports and event feeds.

### Can it change my calendar, or accept and decline meetings?

No. It only reads the published feed.

### How quickly does it notice new meetings?

The app fetches each feed every 60 seconds by default. Your calendar service decides how often the published feed itself is updated, which can take from minutes to hours, especially for Outlook and Google.

### Can I get reminders on my phone?

Yes, two ways. Add an [ntfy webhook](/guides/webhooks/#phone-reminders-with-ntfy) to the desktop app, or deploy the [Cloudflare Worker](/guides/cloudflare-worker/) to your own free Cloudflare account and get reminders with nothing installed anywhere.

### Can it run without a desktop?

Yes. [`ymmd`](/guides/headless/) is the same engine without a GUI, for servers, NAS boxes, a Raspberry Pi or Docker.

### Can I follow someone else's availability?

Yes. Subscribe to their free/busy feed and you will get "Busy block on Alex starts in 5 min". See [Free/busy calendars](/guides/free-busy/).

### Which meeting links get a Join button?

Microsoft Teams, Google Meet, Zoom, Webex, GoTo Meeting, BlueJeans and Whereby links are preferred. Any other `https://` link in the location, URL or description is used as a fallback.

### Why does macOS say the app is damaged or cannot be opened?

The app is not notarized by Apple. Follow [the one-time first-run steps](/getting-started/first-run/#macos-the-first-launch-is-blocked).

### Can I move my settings to another computer?

Yes. **Settings > General > Settings file > Export**, then **Import** on the other machine. The file contains your calendar links and tokens, so keep it private.

### How do I uninstall it?

Turn off **Start at login** first. Then on Windows use **Apps > Installed apps** (or delete the folder for the portable build), on macOS move the app to the Bin, and on Linux remove the package (`sudo apt remove youre-missing-a-meeting` or `sudo dnf remove youre-missing-a-meeting`). Delete the [settings directory](/reference/files/) to remove your settings too.

### Who made it?

A professional software developer conceived the app, wrote its requirements, made the design decisions and reviewed every change. The code was written by Claude, an AI model by Anthropic. Contributions and issues are welcome on [GitHub](https://github.com/dirtybirthdaycake/youre-missing-a-meeting).
