---
title: Install
description: Download and install You're Missing a Meeting on Windows, macOS or Linux, or run the headless service in Docker. Which file to pick, and how to verify the download.
---

Every build is published on the **[latest release page](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/latest)** on GitHub. Pick the file that matches your machine. In the file names below, `X.Y.Z` is the version number.

## Windows

| File | What it is |
|---|---|
| `ymm_vX.Y.Z_windows_amd64_installer.exe` | **Recommended.** Installs for your user account (no administrator approval needed) and adds a Start menu entry. |
| `ymm_X.Y.Z_windows_amd64.zip` | Portable. Unzip anywhere and run `ymm.exe`. Nothing is installed. |

The Windows build has no console window. If something goes wrong, look in `ymm.log` (see [Files and folders](/reference/files/)).

## macOS

| File | Mac |
|---|---|
| `ymm_vX.Y.Z_darwin_arm64.tar.gz` | Apple Silicon (M1 and later) |
| `ymm_vX.Y.Z_darwin_amd64.tar.gz` | Intel |

The app needs macOS 13 Ventura or later. Each archive contains `YoureMissingAMeeting.app`. Double-click the archive to extract it, then drag the app to **Applications**.

The app is signed ad hoc but not notarized, so macOS blocks the first launch. The [first-run guide](/getting-started/first-run/#macos-the-first-launch-is-blocked) shows how to allow it.

## Linux

The desktop builds are for x86-64 and need glibc 2.35 or newer (Debian 12, Ubuntu 22.04 and later, current Fedora and openSUSE).

| File | Distribution | Install with |
|---|---|---|
| `ymm_X.Y.Z_linux_amd64.deb` | Debian, Ubuntu and derivatives | `sudo apt install ./ymm_*.deb` |
| `ymm_X.Y.Z_linux_amd64.rpm` | Fedora, openSUSE, RHEL | `sudo dnf install ./ymm_*.rpm` |
| `ymm_X.Y.Z_linux_amd64.tar.gz` | Any distribution | Extract and run `./ymm` |

The packages install `ymm` to `/usr/local/bin` and add an application launcher entry.

The app lives in the system tray, so your desktop needs a tray (status notifier) area. Most do. On GNOME, install the AppIndicator extension if no tray icon appears.

## Headless service and Docker

For a server, NAS or Raspberry Pi there is `ymmd`, which has no GUI and sends reminders through webhooks only.

| File | What it is |
|---|---|
| `ymmd_X.Y.Z_<os>_<arch>.tar.gz` | Static binaries for Linux (amd64, arm64, armv7), macOS and Windows |
| `ghcr.io/dirtybirthdaycake/ymmd:latest` | Docker image of the newest stable release |

See [Headless mode](/guides/headless/) for setup.

## Verify a download (optional)

Each release has a checksum manifest, `ymm_vX.Y.Z_SHA256SUMS`, signed keylessly with [Sigstore](https://www.sigstore.dev/) by this repository's release workflow. The signature bundle is `ymm_vX.Y.Z_SHA256SUMS.sigstore.json`. The in-app updater checks it automatically. To check by hand with [cosign](https://github.com/sigstore/cosign):

```bash
cosign verify-blob ymm_vX.Y.Z_SHA256SUMS \
  --bundle ymm_vX.Y.Z_SHA256SUMS.sigstore.json \
  --certificate-identity https://github.com/dirtybirthdaycake/youre-missing-a-meeting/.github/workflows/release.yml@refs/tags/vX.Y.Z \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
sha256sum --check --ignore-missing ymm_vX.Y.Z_SHA256SUMS
```

## Next step

[Run it for the first time](/getting-started/first-run/).
