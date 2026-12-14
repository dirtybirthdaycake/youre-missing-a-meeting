---
title: Command line
description: Command-line flags for the ymm desktop app and the ymmd headless service.
---

## ymm

The desktop app. Most people start it from the Start menu, Applications, or their launcher.

| Flag | Meaning |
|---|---|
| `--env <path>` | Load this settings file instead of searching for one. See [Files and folders](/reference/files/#how-the-settings-file-is-found). |
| `--version` | Print the version and exit. |

## ymmd

The [headless service](/guides/headless/).

| Flag | Meaning |
|---|---|
| `--config <path>` | Settings file to read. Optional: `OUTLOOK_ALERTS_*` environment variables override it, and can replace it entirely. |
| `--state-dir <dir>` | Where to keep reminder state. Defaults to `$YMM_STATE_DIR`, then the per-user settings directory. |
| `--listen <addr>` | Serve `/healthz` and `/next` on this address, such as `127.0.0.1:8080`. Off by default. The endpoints have no authentication. |
| `--version` | Print the version and exit. |

`ymmd` stops cleanly on `SIGINT` and `SIGTERM`. It exits with status 2 for a bad flag or a stray argument (name a settings file with `--config`), 0 for `--help`, and 1 for any other error, such as settings that fail validation.
