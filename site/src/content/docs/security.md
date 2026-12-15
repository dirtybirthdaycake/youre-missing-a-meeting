---
title: Security and privacy
description: What data You're Missing a Meeting stores and sends, how calendar links and credentials are protected, and how releases are signed and verified.
---

## What stays on your machine

- Your settings, including calendar links, tokens, passwords and webhook URLs, are stored in a plain `.env` file in your [settings directory](/reference/files/). Anyone who can read your user files can read it, as with most desktop app settings.
- Reminder state, snoozes and the last copy of each calendar are kept in the same directory.
- The log never contains calendar links or credentials, and fetch errors are reported without the URL.

There is no account, no server run by this project, and no analytics or telemetry.

## What is sent over the network

| To | What | When |
|---|---|---|
| Your calendar servers | A request for the feed, with your sign-in details if you set any | Every check interval |
| Your webhooks | Meeting title, times, location, join link and organizer | When a reminder or change alert fires |
| GitHub | A request for the latest release | Daily, if update checks are on |
| Sigstore | Trust root updates, to verify a release | When verifying a downloaded update |

Calendar sign-in details and webhook headers are never forwarded when a server redirects to another host, and the app refuses redirects from `https` to `http`. When a feed with sign-in details uses `http://`, the settings window warns that they would be sent unencrypted.

## Published calendar links

A published ICS link works like a password: anyone who has it can read the calendar. Keep it private, and reset it in your calendar service if it leaks.

## Release signing

Every release includes `ymm_vX.Y.Z_SHA256SUMS`, the SHA-256 of every file, signed keylessly with [Sigstore](https://www.sigstore.dev/) by the repository's GitHub Actions release workflow. There is no long-lived signing key to steal.

The in-app updater installs a download only when:

- the manifest's signature is valid,
- the signing certificate was issued to exactly this repository's `release.yml` workflow at that release's tag, by GitHub's OIDC issuer,
- the signature is recorded in the public Rekor transparency log, and
- the download's checksum is in the manifest.

Anything else is refused. You can run the same check by hand: see [Verify a download](/getting-started/install/#verify-a-download-optional).

## Headless endpoints

`ymmd --listen` serves `/healthz` and `/next` without authentication, and `/next` includes meeting titles and join links. Bind it to `127.0.0.1` and put a reverse proxy with authentication in front if anything else needs it. On a loopback address it answers only requests addressed to `localhost` or a loopback IP, so a web page cannot read `/next` through DNS rebinding. See [Headless mode](/guides/headless/#http-endpoints).

## Reporting a vulnerability

Please report security problems privately through GitHub's [private vulnerability reporting](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/security/advisories/new) rather than a public issue.
