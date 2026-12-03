# UI Design Language

The visual and interaction rules for the desktop app's tray popover and settings window.
Reference mockup: https://claude.ai/artifact/Jkzomsd3GF63qAkDuGh3JW

Every UI ticket should point at a section of this document. If a ticket needs something
this document does not cover, update this document in the same PR.

---

## 1. Principles

1. **Out of the way.** The app lives in the tray. Nothing opens unless the user clicks, except OS notifications.
2. **One click for common actions.** Join, snooze, pause, refresh and muting a calendar are all one click from the tray popover.
3. **Advanced is hidden, not removed.** Webhooks live under an "Advanced" heading in the settings sidebar. Nothing else is hidden.
4. **No modal dialogs for editing.** Items expand in place. Dialogs are reserved for destructive confirmation and file pickers.
5. **No Save button.** Every change autosaves. The window shows a quiet "Saving… / Saved" indicator.
6. **Color means something.** The UI is grayscale. Red only means "needs attention now" or "destructive".
7. **Buildable in Fyne.** Flat fills, rounded rectangles, hairline borders. No blur, gradients or translucency.

---

## 2. Color tokens

The theme follows the OS light/dark setting (`fyne.ThemeVariant`). There is no manual override.

| Token | Light | Dark | Used for |
|---|---|---|---|
| `surface` | `#FFFFFF` | `#1C1C1F` | Window background, inputs, list groups |
| `surface_2` | `#F4F4F5` | `#252528` | Sidebar, hero card, row hover |
| `surface_3` | `#EBEBED` | `#2E2E32` | Switch track (off), pressed/hover on `surface_2`, paused banner |
| `line` | `#E2E2E5` | `#313135` | Borders, dividers between rows |
| `fg` | `#18181B` | `#EDEDEF` | Primary text and icons |
| `fg_2` | `#52525B` | `#A1A1AA` | Secondary text, field labels, inactive sidebar items |
| `fg_3` | `#8A8A93` | `#71717A` | Captions, hints, section headers, placeholders |
| `ink` | `#18181B` | `#EDEDEF` | Primary button fill, selected chip, switch on |
| `ink_fg` | `#FFFFFF` | `#18181B` | Text/icon on `ink` |
| `alert` | `#E5484D` | `#FF6369` | Countdown when imminent, conflicts, pause switch on, Remove |
| `alert_soft` | `#FDECEC` | `#3A1D1F` | Hero card background when imminent |
| `ok` | `#2F9E6A` | `#4CC38A` | "Saved" tick, successful feed test |

Rules:
- `ink` is the only "accent". The primary button is black in light mode and near-white in dark mode.
- `alert` appears at most once or twice on screen at a time. Never use it for decoration.
- Calendars have no individual colors. A calendar's dot is filled `fg` when active and an `fg_3` outline when muted.

### Fyne mapping

Implement a single `ymm_theme` type satisfying `fyne.Theme` in `desktop/internal/ui/theme`.

| Fyne color name | Token |
|---|---|
| `ColorNameBackground` | `surface` |
| `ColorNameInputBackground` | `surface` |
| `ColorNameMenuBackground`, `ColorNameOverlayBackground` | `surface` |
| `ColorNameForeground` | `fg` |
| `ColorNamePlaceHolder`, `ColorNameDisabled` | `fg_3` |
| `ColorNamePrimary` | `ink` |
| `ColorNameForegroundOnPrimary` | `ink_fg` |
| `ColorNameButton` | `surface` |
| `ColorNameHover` | `surface_2` |
| `ColorNamePressed` | `surface_3` |
| `ColorNameSeparator`, `ColorNameInputBorder` | `line` |
| `ColorNameFocus` | `fg_2` at 40% alpha |
| `ColorNameSelection` | `fg` at 12% alpha |
| `ColorNameError` | `alert` |
| `ColorNameSuccess` | `ok` |
| `ColorNameShadow` | black at 10% (light) / 50% (dark) |

Tokens that have no Fyne name (`surface_3`, `fg_2`, `alert_soft`) are exposed as custom `fyne.ThemeColorName` constants and read by the custom widgets through `fyne.CurrentApp().Settings().Theme().Color(...)`.

---

## 3. Typography

Bundle both fonts as Fyne resources (both are SIL OFL, redistributable).

| Role | Face | Size | Weight | Used for |
|---|---|---|---|---|
| Body | Inter | 14 | Regular | Default text, list rows, inputs |
| Title | Inter | 15 | SemiBold | Popover header, pane titles, hero meeting title |
| Secondary | Inter | 13 | Regular | Meta lines, chips, sidebar items, row subtitles |
| Caption | Inter | 12 | Regular / Medium | Field labels (medium), hints, toasts |
| Section header | Inter | 12 | SemiBold, uppercase, +0.04em tracking | "LATER TODAY" |
| Countdown | JetBrains Mono | 22 | Medium | Hero countdown `4:12` |
| Times / URLs | JetBrains Mono | 13 | Medium / Regular | Agenda times, feed URLs, numeric inputs |

Rules:
- Times and countdowns always use the mono face so digits do not jitter.
- Long text (meeting titles, URLs) truncates with an ellipsis on one line; never wraps a row taller.
- Sentence case everywhere except the section header style.

Fyne: `Size(theme.SizeNameText)` returns 14, `SizeNameHeadingText` 15, `SizeNameSubHeadingText` 13, `SizeNameCaptionText` 12. `Font(style)` returns Inter for regular/bold and JetBrains Mono for `TextStyle{Monospace: true}`.

---

## 4. Spacing, radius and sizing

Base unit is 4 px. Use 4, 6, 8, 10, 12, 14, 16, 20.

| Element | Value |
|---|---|
| Window corner radius (popover) | 12 |
| Card / list group radius | 10 |
| Control radius (button, input, sidebar item) | 8 |
| Chip, pill, switch | fully rounded |
| Button height | 32, horizontal padding 14 |
| Input height | 34, horizontal padding 10 |
| Chip height | 28, horizontal padding 10 |
| Switch | 34 × 20, knob 16 |
| Icon button | 30 × 30, icon 16 |
| List row min height | 40 (popover agenda), 48 (settings) |
| Pane padding | 16 top, 18 sides |
| Gap between sibling groups | 14 |
| Gap inside a group | 10 to 12 |

Fyne: `SizeNamePadding` 4, `SizeNameInnerPadding` 8, `SizeNameInputRadius` 8, `SizeNameSelectionRadius` 8, `SizeNameInputBorder` 1, `SizeNameSeparatorThickness` 1, `SizeNameInlineIcon` 16.

---

## 5. Iconography

- 16 px line icons, 1.5 px stroke, round caps and joins, drawn in `currentColor` (SVG resources recolored by the theme).
- Set needed: refresh, gear, chevron, calendar, bell, sliders, webhook, video. Replace stock Fyne theme icons in the new UI.
- Icon-only buttons always carry a tooltip.
- Chevrons: point right when collapsed, rotate 90° when expanded.

---

## 6. Components

Each component below is a reusable widget in `desktop/internal/ui/widgets` unless Fyne already provides an equivalent that can be themed to match.

### Button
- **Primary** (`ink` fill, `ink_fg` text): one per view at most. Example: "Join Zoom".
- **Secondary** (`surface` fill, `line` border): "Add", "Test feed", "Import", "Export".
- **Link** (underlined `fg_2` text): low-priority actions. **Danger link** uses `alert`: "Remove".

### Icon button
Transparent, 30 × 30, `fg_2` icon, `surface_2` on hover. Tooltip required.

### Chip (toggle)
Pill with `line` border, `fg_2` text. Selected: `ink` fill, `ink_fg` text. Used for snooze durations, pause durations, reminder minutes, webhook calendar scope.

### Chip input
Dashed `fg_3` border, placeholder "+ min". Enter adds a new selected chip before it. Rejects non-numbers and negatives silently.

### Switch
Replaces `widget.Check` for on/off settings. Off: `surface_3` track. On: `ink` track. The pause switch uses `alert` when on.

### Calendar pill
Chip with a leading 8 px dot. Active: filled dot, `fg` text. Muted: outlined dot, `fg_3` text, strike-through.

### List group
Rounded `line` border around stacked rows separated by 1 px `line` dividers. Rows are 48 px min, 12 px horizontal padding, title (body) plus optional subtitle (caption, `fg_3`, single line, ellipsis) on the left and a control on the right.

### Expandable row
A list group row with a trailing chevron. Clicking the row toggles an edit area below it, inside the same group. Several rows may be open at once. New items are added already expanded with the URL field focused.

### Hero card
`surface_2` (or `alert_soft` when imminent) background, radius 10, padding 14. Contents top to bottom: countdown + "until start", meeting title, meta line, action row, toast line.

### Section toggle
Uppercase caption header with a chevron and a right-aligned count. Collapses the list beneath it. Collapsed state is remembered across launches.

### Sidebar item
Icon + label, 7 × 10 padding, radius 8. Current: `surface` fill, `fg`, medium weight, faint shadow. Others: `fg_2`, hover `surface_3`.

### Saved indicator
Bottom of the sidebar. Shows "Saving…" in `fg_3` while a write is pending, then "✓ Saved" with the tick in `ok`. On failure shows "Couldn't save" in `alert` with the reason as a tooltip.

### Inline status text
Caption-size text placed next to the control that produced it. Used instead of info dialogs: "OK · 37 events, next in 4 min", "Snoozed. You'll be reminded again in 10 minutes."

---

## 7. Tray popover

**Window:** 360 px wide, height fits content (max ~560, scroll the agenda beyond that). Borderless, radius 12, `line` border, shadow. Opens on tray icon click, positioned near the tray (bottom-right on Windows, top-right on macOS, top-right on Linux by default). Hides when it loses focus or on Esc.

**Layout, top to bottom:**
1. **Header:** "Up next" (title) · refresh icon button · settings icon button.
2. **Paused banner** (only when paused): `surface_3`, bell icon, "Alerts paused for 1 hour" / "for the rest of today" / "until you resume".
3. **Hero card** for the next meeting:
   - Countdown `m:ss` under 1 hour, else `1h 20m`, else the start time. Once started: "Started 3m ago".
   - Imminent (within the first reminder window or started) switches the card to `alert_soft` and the countdown to `alert`. Paused suppresses the imminent styling.
   - Meta: `10:30 to 11:15 · Work · Overlaps 1:1 with Sam` (conflict text in `alert`).
   - Actions: primary "Join <provider>" when a conference URL exists, otherwise "Open". Snooze chips 5m / 10m / 30m on the right, labelled "Remind me in".
   - Toast line confirms a snooze.
   - Empty state: "No more meetings today" with the first meeting of the next day in the meta line.
4. **Later today** section toggle with count, then agenda rows: mono start time (52 px column), title + calendar name, "Join" button revealed on row hover/focus.
5. **Footer** (top `line` border):
   - "Pause alerts" switch with subtitle "Desktop and webhooks". When on, duration chips appear: 30m · 1h (default) · Rest of today · Until resumed.
   - Calendar pills, one per calendar, click to mute/unmute.
6. **Status and updates:** fetch errors and "Update available" appear as a one-line caption row above the footer, only when relevant.

**Native tray menu** is reduced to: Open · Settings… · Pause/Resume · Quit, for right-click and for platforms where the popover cannot open.

---

## 8. Settings window

**Window:** 480 × ~520, titled "Settings", standard OS frame, resizable down to 420 wide. A second open request focuses the existing window.

**Sidebar** (132 px, `surface_2`): Calendars · Alerts · General · *ADVANCED* · Webhooks. Saved indicator pinned at the bottom.

**Calendars pane**
- Header "Calendars" + secondary "+ Add".
- List group of expandable rows: dot, name, subtitle `masked URL · 15, 5, 0 min` (or `Muted · …`).
- Edit area: Feed URL (mono), Name, "Remind me before" chips (0, 1, 5, 10, 15, 30 plus chip input), switches "Skip meetings marked Free" and "Skip all-day events", "Sign-in (optional)" with bearer token and username/password, footer with "Test feed" + inline result and a "Remove" danger link.
- Empty state: "Add an iCal or WebCal link to start getting reminders." with the Add button.

**Alerts pane**
- Desktop notifications (switch).
- Morning agenda (time input + switch).
- Late reminders: "Still alert if the app was asleep, up to" + minutes input.

**General pane**
- Start at login (switch).
- Time zone (select, first option "System (<detected zone>)").
- Check every (seconds input).
- Settings file: Import · Export.
- Footer caption: version and "Check for updates" link.

**Webhooks pane** (Advanced)
- One-line explanation, "+ Add", expandable rows titled by format with subtitle `masked URL · scope`.
- Edit area: URL, Format select, Calendars chips (none selected means all), "Custom headers" disclosure, "Send test", "Remove".

**Validation:** invalid fields get an `alert` border and a caption under the field. Invalid values are not saved; the rest of the form still autosaves.

---

## 9. Interaction rules

- **Autosave:** debounce 500 ms after the last change, save on field blur and on window close. Never block the UI thread on a save.
- **Remove:** removes immediately and shows an inline "Removed Work · Undo" row for 6 seconds instead of a confirm dialog.
- **Keyboard:** Tab order follows visual order. Esc closes the popover. Enter on a collapsed row expands it.
- **Focus ring:** 2 px `fg_2` outline, 2 px offset.
- **Motion:** 150 ms for chevrons, switches and expand/collapse. None when the OS requests reduced motion.
- **Hover:** every clickable row and button has a hover fill; nothing interactive looks static.

---

## 10. Copy

- Name things the way users think of them: "Alerts", not "notification dispatch"; "Sign-in", not "auth".
- Buttons say what happens: "Test feed", "Send test", "Join Zoom".
- Confirmations are inline and specific: "Snoozed. You'll be reminded again in 10 minutes."
- Errors say what went wrong and what to do: "Couldn't reach the feed (403). Check the sign-in details."
- No exclamation marks, no emoji.

---

## 11. Engine and platform work the design depends on

These are not visual, but the screens above cannot ship without them.

| Need | Current state |
|---|---|
| Tray icon left-click opens a custom window | Only a native menu is set today. Needs a spike against Fyne `v2.8.3` / `fyne.io/systray` for click handling and tray icon coordinates on each OS. |
| Positioning a borderless window near the tray | Needs per-OS logic (taskbar edge on Windows, menu bar on macOS, best effort on Linux). |
| Timed pause (30m, 1h, rest of today) | `Engine.SetPaused(bool)` only. Needs a pause-until timestamp that persists across restarts. |
| Per-calendar mute | Not in `config.CalendarConfig`. Needs a `Muted bool` field, persisted, honored by dispatch. |
| Refresh now | `Engine.poke()` exists but is unexported. |
| Conflict partner name | Conflicts are flagged, but the overlapping meeting's title is not exposed to the UI. |
| Autosave without a Save callback | Settings window currently applies everything on Save. Needs per-change apply with debounce. |
| Undo for Remove | New, UI-side only. |

---

## 12. Proposed ticket breakdown

Matches the Epic / Story / Task templates in `.github/ISSUE_TEMPLATE`.

**Epic: Compact UI redesign** (P1)

**Story 1: Design system foundation**
- Task: `ymm_theme` implementing `fyne.Theme` with the light/dark tokens in section 2.
- Task: Bundle Inter and JetBrains Mono; wire the type scale in section 3.
- Task: Size tokens from section 4.
- Task: Line icon set from section 5 as themed SVG resources.
- Task: Widgets: Switch, Chip, Chip input, Calendar pill.
- Task: Widgets: List group, Expandable row, Section toggle, Sidebar item, Saved indicator.

**Story 2: Tray popover**
- Task: Spike tray left-click and tray icon position on Windows, macOS, Linux.
- Task: Borderless popover window: positioning, hide on focus loss and Esc.
- Task: Hero card with countdown, imminent state, Join, snooze chips, empty state.
- Task: Later today list with collapsible section and hover Join.
- Task: Footer: pause switch with durations, calendar mute pills.
- Task: Status/update caption row; reduce native tray menu to Open, Settings, Pause, Quit.

**Story 3: Settings window**
- Task: Window shell with sidebar navigation and Saved indicator.
- Task: Calendars pane with expandable rows, reminder chips, sign-in fields, Test feed.
- Task: Alerts pane.
- Task: General pane with Import/Export and version row.
- Task: Webhooks pane under Advanced.
- Task: Autosave with debounce and inline validation; remove Save button and info dialogs.
- Task: Remove with inline Undo.

**Story 4: Engine support**
- Task: Timed pause with persisted pause-until.
- Task: Per-calendar mute in config and dispatch.
- Task: Public refresh-now on the engine.
- Task: Expose conflict partner meeting to the UI.

## 13. Implementation notes

Where the first implementation differs from the text above, and why:

- **Webhook format** is a row of single-select chips, not a dropdown. Four
  options fit on one line and save a click.
- **Times** use the 24-hour clock everywhere ("15:04"), as in the mockup.
- **"Remind me in"** before the snooze chips is dropped when the hero card is
  too narrow to fit it beside the join button.
- **Single-line inputs** hide their inner scroll bar and edge shadow; long
  values are clipped at the rounded border.
- **Previews**: `go test -tags preview ./internal/ui/preview/` with
  `YMM_PREVIEW_DIR` set renders the popover and every settings pane, light
  and dark, to PNG with Fyne's software renderer.
- **Tray click wiring** registers `systray.SetOnTapped` before the first tray
  call and does not use `SetSystemTrayWindow`, so Linux hosts send
  `Activate` instead of opening the menu
  (docs/research/tray-click-position.md).
- **Native tray menu** keeps the pause durations as a submenu rather than a
  single Pause item, so every duration stays reachable where the popover
  cannot open.
- **Calendar mute** is stored in the settings file (`..._MUTED`), applied to
  the running engine at once without a restart.
