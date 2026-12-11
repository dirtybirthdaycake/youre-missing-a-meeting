---
title: Build from source
description: Build the You're Missing a Meeting desktop app and the ymmd headless service from source with Go, run the tests, and work on this documentation site.
---

## Desktop app

You need [Go](https://go.dev/dl/) 1.27 or newer and a C compiler, because the GUI uses Fyne with CGo.

```bash
git clone https://github.com/dirtybirthdaycake/youre-missing-a-meeting.git
cd youre-missing-a-meeting/desktop

# Linux only: OpenGL, X11/Wayland and tray headers
sudo apt-get install libgl1-mesa-dev xorg-dev libayatana-appindicator3-dev

go build -o ymm ./cmd/ymm
./ymm
```

A local build reports its version as `dev` and is never offered updates.

## Headless service

`ymmd` needs no CGo and no GUI libraries:

```bash
CGO_ENABLED=0 go build -o ymmd ./cmd/ymmd
```

## Tests

```bash
cd desktop
go test ./...
```

The Cloudflare Worker has its own tests:

```bash
cd hosted/cloudflare-worker
npm ci
npx vitest run
```

## Project layout

| Path | What it is |
|---|---|
| `desktop/cmd/ymm` | Desktop entry point |
| `desktop/cmd/ymmd` | Headless entry point |
| `desktop/internal/calendar` | iCal fetch, parse, recurrence and reminder scheduling |
| `desktop/internal/engine` | Poll loop, dispatch, snooze, pause and change alerts |
| `desktop/internal/config` | `.env` read and write, settings and validation |
| `desktop/internal/webhook` | Webhook formats and delivery |
| `desktop/internal/updater` | Update check, download, signature check and install |
| `desktop/internal/ui` | Popover, settings window, theme and widgets |
| `hosted/cloudflare-worker` | The Cloudflare Worker |
| `site` | This website |

## This website

The site is built with [Astro](https://astro.build) and [Starlight](https://starlight.astro.build) and lives in `site/`. Pages are Markdown files in `site/src/content/docs/`, so a code change and its docs can go in the same pull request.

```bash
cd site
npm ci
npm run dev      # live preview at http://localhost:4321/youre-missing-a-meeting/
npm run build    # production build in site/dist
```

Link between pages with root paths such as `/guides/webhooks/`; the build adds the site's base path. Every pull request that touches `site/` is built in CI, and merges to `main` are deployed to GitHub Pages.
