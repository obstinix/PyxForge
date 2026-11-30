# Phase 9 refinement: right sidebar, dock, notifications, accents, graph (before Phase 10)

2026-11-30, at the owner's review of the Phase 9 build, with screenshots of the right sidebar and
the Problems tab. The left sidebar, Explorer, Settings and menus were the reference and are
unchanged. Phase 10 has not been started.

## Root causes

| Seen | Cause |
|---|---|
| Right sidebar: text over headers, "Registers" and "No debug session" on one line, Debug in QEMU half covered | Every open section got an equal share of the column, whatever it held. An empty state taller than its share was still centred in it, so it reached up into its own header and down into the next section; nothing clipped or scrolled |
| Debug in QEMU in Registers, Flags and Call Stack | Each debug view built its own empty state with the action |
| The same description in Image Bytes and Disassembly | One helper made both with one text |
| A dark band in glass notifications | The message sat on an opaque plate (square-cornered) inside the translucent, rounded toast |
| Popup fatigue | Every notification was a toast, routine ones included; a background task failing the same way stacked a toast each time; file errors showed the system call's text |
| Accents | Two accents, ignored by every community theme |
| Local Graph cropped | Zoom to fit measured the nodes only; labels are centred under them and reached past the edge |

## Changes

| Area | Built | Files |
|---|---|---|
| Right sidebar | Sections size to their content: an empty one as tall as its words, one with content at least 140 px, those with content share the rest; the column scrolls when what is open does not fit. Empty states in a narrow space are compact (no medallion, top-aligned) | `internal/ui/shell/dockpanels.go`, `panels.go` |
| Debugging | One banner at the top of the right sidebar ("No debug session", Debug in QEMU) while a debug panel is open there and no session runs; the views say what they would show ("No registers", "No call stack"); a session fills them as before | `debugbanner.go`, `machineviews.go`, `sectormap.go`, `headerrow.go` |
| Bottom dock | Maximize or Restore, and Close, at the end of the tab row (also in the palette); the sash still resizes it | `layout.go`, `dockpanels.go`, `shell.go`, `commands.go` |
| Notifications | Toasts are the flat floating material, one opaque rounded body, no plate. Information and success show for 6 s in the status bar; warnings and errors are toasts (errors stay). A repeat of a toast showing counts on it (×N). Every notification is kept in a history behind a bell in the status bar, with an unread count; the Log keeps the whole text. A missing file reads "boot.asm is not there", not the system call | `internal/ui/notifications`, `notifyui.go`, `icons/svg/bell.svg` |
| Accents | Theme default (a fresh install's), Crimson, Amber, Graphite, Copper, Azure, Teal, Violet, Moss, and a custom colour; a preset or custom colour is fitted to each theme so it keeps 4.5:1. An explicit choice is kept across theme changes and restarts; a Crimson saved before this, when everyone had it, becomes Theme default, so no theme changes colour | `internal/ui/theme/registry.go`, `tokens.go`, `build.go`, `shell/accents.go`, `settings.go`, `settingsmodal.go` |
| Graph | Zoom to fit leaves room for labels | `internal/ui/graphview/view.go` |

## Tests added

`TestRightSidebarSections`, `TestDockControls`, `TestNotificationRouting`,
`TestRepeatsGroupAndHistory`, `TestAccents`, `TestAccentChoices`. Changed: `TestGlassContrast`
(toasts are flat), `TestBackdrop`, `TestKeyboardReachesEveryControl` (ten accent cards),
`TestEverySettingHasARow`.

## Deviations

- **The terminal's spacing is unchanged**: its line height is already about 1.45 times the
  font and its text is inset 12 px; the cramped look was the dock's and the sidebar's.
- **Theme changes keep an accent the user chose**; Theme default, the default, follows the theme.
- **Dock tabs are unchanged** apart from the controls: their spacing and indicator already match
  the editor's tabs.

## Known issues

- Crimson and Amber, made for text on Base, are under 4.5:1 as text on Raised in Smoked Kraft
  (4.34) and Verdigris Forge (3.90); the presets are fitted to both.
- In a 300 px sidebar the Local Graph's longest names still pass its edge.
- `TestLargeFiles` can measure garbage left by earlier tests in a full run (25.8 MB once; 4.0 MB
  alone, every time).
- Launch is 2.2 s against 1.5 s, on the Phase 8 build too (`phase-09-results.md`).
