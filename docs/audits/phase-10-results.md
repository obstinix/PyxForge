# Phase 10 results: the terminal skin (owner review F13)

2026-11-30, `main` from `5a6cbb2`. Measured on Windows 11, Intel Core Ultra 9 275HX. Decision
[D31](../ARCHITECTURE_DECISIONS.md).

## Done

| Prompt | Built | Files | Proof |
|---|---|---|---|
| Placement, Ctrl+` | The terminal stays in the bottom dock, movable as any panel; Ctrl+` shows and hides it from anywhere, the terminal included; New Terminal is Ctrl+Shift+` | `internal/ui/shell/termlook.go`, `keymap.go`, `commands.go`, `docs/architecture/KEYMAP.md` | `TestTerminalLook`, `TestKeyboardPolicy`, `TestKeymapDocumentsEveryChord` |
| Padding | 14 px across, 10 px down; a block's bar in the left margin | `internal/ui/termview/blocks.go` | `TestBlockBars` |
| Floating card | A setting, off by default: 12 px corners, a glass a little thinner than the panels', no border, the text on its plate | `termlook.go` | renders `terminal-skin-*` |
| Splits | The active pane outlined in the accent at 60 %, 1.5 px, no glow; the other dimmed to 85 % | `internal/ui/termview/view.go`, `terminal.go` | renders `terminal-split-*`, `terminal-skin-*` |
| Session pills | Rounded pills with the profile's icon, the running program or folder as the title, and the status shapes | `termrail.go`, `termlook.go` | `TestSessionRail`, renders |
| Cursor | Beam (default), block or underline in the accent; a fade blink while focused that redraws only the cursor while it fades; none with Reduce Motion | `termview/view.go` | `TestTerminalLook`, `TestTerminalSessions` |
| ANSI and bold | The theme's 16 colours (Phase 9); bold as weight, bright as a setting | `termview/view.go` | `TestTerminalLook` |
| Command blocks | A hairline between blocks and an exit chip in the status shapes: check and 0, cross and the status, a dot while running, and the duration | `termview/blocks.go` | `TestBlockBars`, renders |
| Shell profiles | Each WSL distribution (`wsl.exe -d`), Git Bash, PowerShell, cmd; saved by ID; every profile with 256-colour variables, WSL's passed through `WSLENV` | `internal/pty/shells.go` | `TestWSLProfiles`, `TestShellSetting` |
| Prompt preset | `docs/terminal/starship.toml`; Install Prompt Preset writes it to Starship's file after asking and nothing else | `docs/terminal`, `termlook.go` | `TestPromptPreset` |
| Performance | At most one redraw a frame per session | `terminal.go` | `TestTerminalFlood` |

## Root causes found

- **The emulator copied its whole history for every line once the history was full**
  (`internal/vt`, from Phase 4): `trimHistory` re-sliced 10,000 lines per line scrolled off.
  2,000,000 lines took 95 s in the emulator alone; with trimming in chunks of an eighth, 1.3 s
  (`TestScrollingPastAFullHistory`).
- **ConPTY on Windows** hands a program's writes over one by one: `yes | head -n 2000000` arrives
  as 2,000,000 reads of 3 bytes over 70 s with nothing else running. PyxForge's work on top of
  that is now about 5 s.
- **Card mode showed an empty card**: the dock's tabs hide the content they showed before, and
  that was the terminal's frame, which the card now holds.

## Deviations

- **Lucide icons, not Nerd glyphs**, in the pills: PyxForge bundles no Nerd Font.
- **Floating card off by default**, after the owner's request for no unnecessary glass.
- **The prompt preset needs a Nerd Font** for its separators; it says how to drop one into the
  fonts folder, and carries a plain line for without.

## Numbers

| Measure | Result |
|---|---|
| `cat` of 50 MB in the terminal (Git Bash) | 3.2 s (37 s before); the UI thread's longest piece of work 42 ms |
| `yes \| head -n 2000000` (Git Bash, ConPTY) | 75 s, ConPTY's 70 s included; longest piece of UI work 32 ms; 4,624 redraws over 4,719 frames |
| Launch, window shown | 1.86–2.10 s |
| Working set 10 s after start | 280–284 MB |
| Idle CPU, 10 s to 20 s | 1.1–2.0 % of one core |
| Stalls over 200 ms | none |

## Gate 10

| Check | Result |
|---|---|
| Every Phase 4 feature still passes its tests | The full suite, Windows and WSL |
| Renders: the default theme with Aurora, Catppuccin Mocha with Nebula, Pure Black with Midnight | `terminal-skin-smoked-kraft-aurora`, `terminal-skin-catppuccin-mocha-nebula`, `terminal-skin-pure-black-midnight`, looked at |
| Performance numbers recorded | Above |
| Static checks, `go test -race` on Windows 11 and Ubuntu under WSL | Clean at `a3481c6` |

## Known issues

- On Windows, a program that writes many tiny lines through ConPTY is slow whatever PyxForge
  does; Linux and WSL ptys are not.
- A block's hover header can sit over a collapsed block's summary in the row below it.
- The cursor blink, while the terminal has focus, redraws the cursor a few times a second.
