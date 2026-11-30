# Phase 13 results: hotkey rebinding

2026-11-30, `main` from `ee2cb0f`. The second item of the 3.1 roadmap's "Planned later".
Decision [D33](../ARCHITECTURE_DECISIONS.md); the rules are in
[`architecture/KEYMAP.md`](../architecture/KEYMAP.md).

## Done

| Item | Built | Files | Proof |
|---|---|---|---|
| Change a key | Settings › Hotkeys: Change opens a field that takes the next chord pressed (a field with focus gets it before the window, so a key in use is captured, not run); Backspace removes the key, Esc leaves it | `internal/ui/shell/keybind.go`, `settingsmodal.go` | `TestHotkeyRebinding` |
| The policy for new keys | Ctrl+Shift or Ctrl with a key; never Alt, a key alone, Tab, Enter, Esc, Backspace, Delete, or the editor's and terminal's copy, paste, cut, undo, redo, select all; the reason shows in the field | `keybind.go` | `TestHotkeyRebinding` |
| Conflicts | A key another command has moves after a question naming both; that command is left without one | `keybind.go` | `TestHotkeyRebinding` |
| Kept, reset | Saved as overrides of the defaults, put in force at start; Reset per command, Reset All Keys; a saved change that no longer fits is dropped | `keybind.go`, `shell.go`, `commands.go`, `internal/command` | `TestHotkeyRebinding` |
| Shown everywhere | Menus, the command palette and the empty editor's key list read the new keys | `command.Registry.SetKeys` | `TestHotkeyRebinding` |

## Deviations

- **One key a command**: a command's second default key, where it has one, is not shown or
  changed. The editor's own keys (F9, F12, Shift+F12) stay as they are.

## Gate

| Check | Result |
|---|---|
| Shell, command and keymap tests | Pass |
| Render | `settings-hotkeys-smoked-kraft-crimson`, looked at |
| Static checks, `go test -race` on Windows 11 and Ubuntu under WSL | See the gate commit |

## Known issues

- No keymap presets (another editor's keys); each key is changed one at a time.
