# Phase 13 refinement: ribbon, sidebars, menus, setup wizard (before Phase 14)

2026-11-30, at the owner's review of the Phase 13 build, with screenshots of the ribbon's Debug
group and of the graph's controls panel (the reference for the sidebars). Phase 14 starts after
this.

## Root causes

| Seen | Cause |
|---|---|
| The ribbon's Debug entries "do nothing" | They opened their section in the right sidebar or their tab in the dock, but the ribbon marked only the left sidebar's panel, a second click did not put the panel away, and the opened section was often scrolled out of sight |
| No way to collapse the sidebars from the sidebars | Hiding them was a command and a key only |
| Only some menus looked like glass | Every menu was Fyne's pop-up: an opaque plate under a flat body. A menu over the translucent sidebars read as glass, one over the editor did not |
| Sidebars unlike the graph's controls | They were flush panes of the frame, fenced by rules |
| The setup wizard "does nothing" | On a computer with the profile's tools it said "nothing to install"; for every tool PyxForge does not manage it only printed the install command to copy |

## Changes

| Area | Built | Files |
|---|---|---|
| Ribbon | An entry marks its panel wherever it shows (left, right, dock); a second click puts it away (the left sidebar hides, a section closes and the right sidebar with its last section, the dock closes); a right-sidebar section is scrolled to and its header lit for a moment (none under Reduce Motion) | `ribbon.go`, `dockpanels.go`, `kit/navlist.go` |
| Sidebars | Both are inset cards on the floating material, as the graph's controls are: neutral frosted glass with glass on, the flat overlay with its rim with it off; sections are plain rows with a chevron. Each card has its own Hide button (Hide Sidebar, Hide Inspector). The sashes beside them draw no rule at rest. The Debug in QEMU banner sits under its words, so it fits the card at its least width | `dockpanels.go`, `panels.go`, `debugbanner.go`, `shell.go`, `kit/sash.go` |
| Menus | Every menu (the bar's, context menus, panel menus) is an overlay of PyxForge's own on the floating material, as the palette and dialogs are; Fyne's opaque plate is gone, and a click outside closes it | `menus.go` |
| Setup wizard | Your tools: every missing tool has what can be done on its row: Install (size shown) for a toolchain PyxForge manages; Install for one whose installer is a command (winget, npm, go install, rustup, cargo, pip, apt-get), run in a terminal session of its own, where its questions (agreements, sudo's password) are answered; the steps to follow for the rest; "needs npm" when the installer is missing. The wizard steps aside while a command runs and comes back at the same step when it ends; the tools are then checked again. Install also offers what the other kinds of work use, and Check Again. Nothing runs or downloads without a click | `setupinstall.go`, `setupwizard.go`, `terminal.go` |

## Tests added

`TestSetupWizardInstallsByCommand`, `TestInstallCommand`, the tools step's Install in
`TestSetupWizard`, Help's menu on the floating material in the menus test, and in
`TestRibbonHasNoDeadEntries` every panel entry put away by a second click and marked once shown.
