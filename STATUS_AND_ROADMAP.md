# PyxForge: status and roadmap

As of 2026-12-01, `main` after Phase 16.

PyxForge is a native, offline desktop environment for systems work. It has its own editor and
terminal, builds, Git, QEMU and GDB debugging, a project graph and notes, all in one Go program.

## Tech stack

| Area | Used |
|---|---|
| Language | Go 1.27 |
| UI | Fyne 2.8 (native OpenGL; no web technology) |
| Editor | PyxForge's own (`internal/ui/codeedit`); syntax colours from Chroma |
| Terminal | PyxForge's own emulator (`internal/vt`) on ConPTY (Windows) or a Unix pty |
| Language features | Language servers (LSP), optional per language |
| Machine | QEMU (QMP), GDB/MI |
| Graph drawing | PyxForge's own anti-aliased rasteriser (`internal/ui/graphview/raster.go`), drawn on a worker |
| Config | `pyxforge.toml` (BurntSushi/toml), the same format as 2.x |
| Platforms | Windows 11, Linux, macOS (CI on all three) |

## Dropped

| What | Why |
|---|---|
| Embedded Neovim (D13, D16) | Crashes in the terminal (#80) and a heavy runtime dependency; replaced by PyxForge's own editor |
| Neovim's `:terminal` (D17) | Same crash; PyxForge's own emulator keeps scrollback and the theme's colours |
| The 2.x stack: Tauri, web front end, VS Code extension (D19) | No web technology; one native program |
| `rasterx` for the graph (Phase 7) | It cleared a window-sized rasteriser per node: 7 minutes a frame on a large graph |
| AI features, telemetry | Out of scope by rule; the app is offline |

## Done

| Work | Why |
|---|---|
| 3.0 core: editor, terminal, builds with Problems, Git, workspace state, explorer | The base of an IDE without Neovim |
| Systems tools: QEMU, GDB, registers, memory, disassembly, boot-sector map, snapshots | Debugging bare-metal code is the product's reason to exist |
| 3.1 Phases 1–6: component kit, Settings modal, Liquid Glass (opt-in), terminal rework, Graph view, Forge Notes | The identity prompt |
| **Phase 7, stability** (owner review F1, F2, F4, F5, F6): Explorer clicks, a graph that draws in milliseconds, large files, work off the UI thread, crash logs, the broad-folder question, Welcome pins, Explorer drag and drop, Settings > Files & Explorer | The owner's hand test found freezes and crashes; [`docs/audits/phase-07-results.md`](docs/audits/phase-07-results.md) has the numbers |
| **Phase 8, workbench** (F7, F8, F9 layout): a ribbon like the Settings navigation, movable panels in three areas, saved layouts, Search, Outline, Bookmarks, Breakpoints, Watch, the Inspector split into panels, a hex view with paging and interpretation, the header row with the machine pill, Obsidian-style tabs, everything in the palette | The side panel looked thin and did little, and the Inspector was cramped; [`docs/audits/phase-08-results.md`](docs/audits/phase-08-results.md) |
| **Phase 9, look** (F9 type, F10–F12, the Crimson gap): glass by default with text on plates, an optional low-poly background (off by default), Inter and font pickers, 24 themes with a contrast test, status shapes, one dialog frame, low-poly empty states | The owner wanted a polished native IDE, not a prototype; [`docs/audits/phase-09-results.md`](docs/audits/phase-09-results.md) |
| **Phase 10, terminal skin** (F13): the inset grid, cursor shapes and blink, split outline, session pills, exit chips, WSL and Git Bash profiles, the Starship preset, floating card, redraws once a frame; the emulator's history no longer copied per line | A terminal that looks kept and keeps up; [`docs/audits/phase-10-results.md`](docs/audits/phase-10-results.md) |
| **Neutral frosted glass** (owner's reviews, 2026-11-30): the docked glass shows the desktop in light and dark only, blurred, never tinted; neutral pane edges; the low-poly background neutral too; contrast held whatever the picture | Over a flat backdrop the glass looked opaque, and the owner wants minimal neutral glass, not colour |
| **Phase 11, README**: "Why PyxForge" for 3.1, the themes and the screenshots in three theme and ambience combinations | The README showed 3.0 |
| **Phase 12, graph symbols and linker scripts** (D32): the Symbols switch, the calls between files, a linker script's includes, inputs, objects and entry | The graph showed files but not what lives in them or how the image is put together; [`docs/audits/phase-12-results.md`](docs/audits/phase-12-results.md) |
| **Phase 13, hotkey rebinding** (D33): Settings › Hotkeys changes a command's key within the keyboard policy | Keys were fixed; [`docs/audits/phase-13-results.md`](docs/audits/phase-13-results.md) |
| **Refinement after Phase 13** (owner's review): ribbon entries mark and put away their panels wherever they are; both sidebars are glass cards with their own Hide button; every menu on the same glass; the setup wizard installs missing tools, managed ones by download and others by their own installer in the terminal | The Debug entries seemed dead, menus differed, the wizard only listed commands; [`docs/audits/phase-13-refinement.md`](docs/audits/phase-13-refinement.md) |
| **Phase 14, Settings › Machine and Source Control** (D34): the project's machine with Set Up Machine…, QEMU's accelerator and window for every project; Git's name, email and first branch in Git's own settings; fetching in the background | Neither could be set in Settings; [`docs/audits/phase-14-results.md`](docs/audits/phase-14-results.md) |
| **Phase 15, launch under 1.5 s**: the main window is built while the start-up screen holds still after its entrance, not after it; 1.40–1.43 s warm | Launch was over its budget; [`docs/audits/phase-15-results.md`](docs/audits/phase-15-results.md) |
| **Phase 16, the suite with the network cut**: a CI job runs every test in a network namespace with only loopback, after proving the cut | A test needing the internet would have passed on a connected runner; [`docs/audits/phase-16-results.md`](docs/audits/phase-16-results.md) |

## Progress

The weights are the owner's estimate of each part's share of 3.1, not a measured number.

| Part | Weight | Status |
|---|---|---|
| Phases 1–6 | 62 % | Done |
| Phase 7: stability | 10 % | Done |
| Phase 8: workbench | 13 % | Done; approved by the owner |
| Phase 9: look (glass by default, fonts, themes) | 8 % | Done, with the owner's refinements ([`phase-09-refinement.md`](docs/audits/phase-09-refinement.md)) |
| Phase 10: terminal skin, WSL profiles | 4 % | Done ([`docs/audits/phase-10-results.md`](docs/audits/phase-10-results.md)) |
| Phase 11: README, screenshots | 3 % | Done: "Why PyxForge" for 3.1, screenshots in three theme and ambience combinations |
| Phase 12: graph symbols, linker scripts | (after 3.1) | Done |
| Phase 13: hotkey rebinding | (after 3.1) | Done |
| Phase 14: Settings › Machine, Source Control | (after 3.1) | Done |
| Phase 15: launch under 1.5 s | (after 3.1) | Done |
| Phase 16: the suite with the network cut | (after 3.1) | Done |

## Next

1. The first release from the native architecture: CI green on every job, a standalone Windows
   build and archive verified on a clean machine, a GitHub release, MSIX packaging.

## Known gaps

- Owner review findings F1–F13 (the Phase 7–10 prompt) are all fixed: F1–F8 in Phases 7 and 8,
  F9–F12 in Phase 9, F13 in Phase 10.
- Symbol links through a language server are untested (none installed here).
- Fixed in Phase 9: a running session's dot under Crimson is now a filled dot, a failed one a
  cross, a finished one a check.
