---
title: Updates
description: How You're Missing a Meeting checks for, downloads, verifies and installs updates on Windows, macOS and Linux, and how release candidates are handled.
---

The app checks GitHub Releases for new versions and, by default, downloads and installs them for you and restarts itself, with no click. You can turn that off and be asked instead.

All update settings live in **Settings > About**.

## Checking

- **Check for updates automatically** (on by default) checks 15 seconds after start and then once a day.
- **Check now** checks straight away.
- The status row says whether you are up to date (and when it last checked), which version is available, the download progress, or why the last attempt failed.

When a new version is available, the tray popover shows **Update available: X.Y.Z**. Clicking it opens **About**.

## Installing on its own

**Install updates automatically** (on by default) downloads a new version, installs it and restarts the app. It waits for a quiet moment: not while Settings is open, and not within 10 minutes of a meeting's start. A notification says it is installing just before the app restarts.

After the restart, a notification says **Updated to vX.Y.Z**, and the tray menu and popover show **Updated to vX.Y.Z. See what's new**. They come back each time the app starts until you click that item, which opens the release notes.

On Windows the app is installed for your user account only, so updates need no administrator approval. If an install fails, the old version comes back and that release is not installed on its own again: the app asks you instead, as below. The next release installs on its own again.

### Moving off Program Files

Earlier releases installed the app under Program Files. The first update to a release with the per-user installer moves it to `%LOCALAPPDATA%\Programs\YoureMissingAMeeting` and then asks, once, for administrator approval to delete the old copy. Your settings, Start menu entry and start-at-login setting carry over. If you decline, the old copy stays in Program Files, unused, and you are not asked again.

Apps installed with Homebrew, Scoop or winget are updated by the package manager, never by the app.

## Downloading

With **Install updates automatically** off, click **Download**, or turn on **Download updates automatically** (off by default) to fetch new versions in the background. When a download finishes, a notification says the version is ready, and the popover shows **Update ready to install: X.Y.Z**.

Every download is verified before it can be installed:

1. The release's checksum manifest, `ymm_vX.Y.Z_SHA256SUMS`, must carry a [Sigstore](https://www.sigstore.dev/) signature made by this repository's release workflow for that exact tag, recorded in the public Rekor transparency log.
2. The downloaded file's SHA-256 must match the manifest.

A release that is unsigned, badly signed, or has no checksum for your file is refused, and you are pointed to the releases page instead. See [Security and privacy](/security/) for the details.

## Installing

**Restart and install** quits the app and:

| OS | What happens |
|---|---|
| **Windows** | Starts the downloaded installer, which replaces the installed files and starts the new version. No administrator approval is needed. |
| **macOS** | Swaps the running `.app` bundle for the new one and reopens it. If the swap fails, the old bundle is restored. |
| **Linux** | Replaces the running binary in place and starts it again. |

On Linux, if the binary is not writable by you, as when it was installed from the `.deb` or `.rpm` into `/usr/local/bin`, the app says so and links to the releases page. Install the new package with your package manager as before.

## Builds that are never offered updates

- **Local builds** (version `dev`) are never offered an update.
- **Pre-releases** are never offered. Only strictly newer stable versions count.
- If you run a **release candidate**, such as `1.0.0-rc.1`, you are offered the final `1.0.0` when it ships, but not the next RC. Install newer RCs by hand from the [releases page](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases).

## Headless and Docker

`ymmd` does not update itself. Download the new archive, or pull the new image:

```bash
docker pull ghcr.io/dirtybirthdaycake/ymmd:latest
```

`:latest` is always the newest stable release. Release candidates are published as `:rc` and `:<version>` only.
