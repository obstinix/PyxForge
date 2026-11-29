# Phase 8 results: the workbench (owner review F7, F8, F9 layout)

2026-11-29, `main` from `a9327e0`. What the workbench was before is in
[`phase-08-preflight.md`](phase-08-preflight.md). Measured on Windows 11, Intel Core Ultra 9 275HX.

## Done

| Prompt | Built | Files | Proof |
|---|---|---|---|
| 8.1 Layout: ribbon, left sidebar, editor groups, right sidebar, bottom dock; any panel in any area; sizes and state persist; saved layouts; Reset | A panel registry and three areas: the left sidebar shows one panel under a 28 px header, the right sidebar stacks sections that open and close, the bottom dock has tabs. Move to… in a panel's menu, or drag its tab or section header to another area. Where each panel is, open sections, shown areas and sizes are kept with the workspace; layouts are saved by name, applied and reset | `internal/ui/shell/dockpanels.go`, `layouts.go`, `internal/workspace/state.go` | `TestPanelsMoveAndPersist` (move, save, reset, apply, restart), `TestDragPanelToAnotherArea` |
| 8.2 Ribbon like the Settings navigation; every entry works; grouped entries; one icon family | The Settings window's `kit.NavList` (compact mode with tooltips beside, or icons and names under group headings); Workspace, Build & Run, Debug, Views, and Settings and Layouts at the foot. An entry exists only for a registered panel. Lucide icons, ten added, one per entry; 1.5 px strokes at 20 px | `ribbon.go`, `internal/ui/kit/navlist.go`, `internal/ui/icons` | `TestRibbonHasNoDeadEntries` walks every entry |
| New panels | Search (workspace text, on a worker), Outline (language server, else a scan for C, Go, Rust, Python, assembly, Markdown), Bookmarks, Breakpoints, Watch (GDB expressions at each stop), Layouts | `workbenchpanels.go`, `layouts.go`, `internal/gdb` | `TestSearchPanel`, `TestScanOutline`, `TestOutlinePanel`, `TestBookmarksAndBreakpoints` |
| 8.3 Inspector broken up; no session view in a debug panel | Registers, Memory, Image Bytes, Boot-sector Map, Disassembly and Call Stack are panels. Registers: general purpose, segment, control, flags with each bit decoded, model-specific on request, changed values tinted with a fade, a click copies. Memory: the hex view reading guest memory through GDB. The GDB tab is gone (its console is a terminal session); the Machine panel shows the [qemu] settings, the controls with Reset, the monitor, and a button to the serial console | `shell.go`, `machineviews.go`, `machinepanel.go` | `TestDebugSessionInTheShell` (real QEMU and GDB: registers, flags, memory read into the hex view) |
| Hex view | 64 KB pages read on a worker, the 16 most recent kept; cursor and selection linked across hex and text; Ctrl+G; Find in hex or text on a worker; the selection's size; interpret as u8–u64 LE/BE, f32/f64 and one x86 instruction; zero bytes dimmed, control bytes muted; 8 bytes a row when narrow | `internal/ui/hexview` | `TestFourGigabytesScroll`, `TestPanel`, `TestInterpret`, `TestCursorSelectionAndCopy` |
| 8.4 Header row | Menus, a breadcrumb of the workspace and active file, a command palette button, Build, Run, and the machine pill (Stopped, Booting, Running, Paused at breakpoint, Crashed, each with its own icon and in words) | `headerrow.go`, `menus.go`, `machine.go` | review renders |
| Panel headers | One 28 px row: the title in the interface face, semibold, 13 px; actions as icon buttons; a "…" menu | `dockpanels.go` | review renders |
| Editor tabs | 30 px, the selected tab on the editor's surface, an unsaved dot that becomes × on hover, middle-click close, drag to reorder or onto another group, an overflow menu | `internal/ui/kit/tabs.go`, `editorgroups.go` | review renders |
| Palette | Show and Move to… for every panel; Apply, Save and Reset Layout; every theme; every Settings page and setting | `commands.go`, `settingsmodal.go` | `TestPaletteReachesEverything` |

## Root causes found on the way

- **The graph's first frame.** Before its first frame the graph's raster returned
  `image.Uniform`, whose bounds are infinite; a painter that scales the raster's image
  (Fyne's software painter, used for renders) tried to fill them and crashed. Found when the Local
  Graph became an open section. It is now a blank image the view's size.
- **A race in every shell.** The Memory panel's hex view was made with the shell, and its first
  draw started a read from no debug session; under Fyne's test driver the read's redraw ran on the
  worker. It is made at the first stop now.

## Deviations

- **Memory starts in the bottom dock**, not the right sidebar: sixteen bytes a row and their text
  need about 620 px, twice the sidebar's width, and at eight a row the text column was still cut
  (owner review F8: cramped). It moves to the right sidebar like any panel, where it shows eight
  a row.
- **Flags fold into Registers** (each bit decoded there), as the prompt's grouping implies; there
  is no Flags panel.
- **Icons are recoloured by PyxForge's icon package, not `theme.NewThemedResource`**: a themed
  resource recolours fills, which fills Lucide's stroke-only outlines solid (unchanged since Phase 1).
- **The ten new icons were transcribed** from Lucide's published source, as three earlier ones
  were, and are not checked against the 1.53.0 archive's digest.
- **MSRs on request** are those GDB reports for the target (EFER and the FS/GS bases on x86-64);
  QEMU's other MSRs are not read.
- **Branch:** `main`, as the owner chose for 3.1.

## Numbers

| Measure | Result |
|---|---|
| Launch, window shown (start-up screen's 950 ms minimum included) | 1.36–1.37 s |
| RSS 10 s after start | 198 MB (Aegis, 13,542 files), 207 MB (this repository) |
| Idle CPU, 10 s to 20 s after start | 2.3 % (Aegis), 0.6 % (this repository) of one core |
| Worst UI stall | none over 200 ms (the watchdog) |
| Hex view through 4 GB: 200 jumps and 1,000 pages | heap +1.0 MB, 2.3 s |
| Opening a 1 GB image | 8–11 ms; heap +14 MB, once, for the panel's fields and fonts |

## Gate 8

| Check | Result |
|---|---|
| No dead ribbon entries, enforced by a test | `TestRibbonHasNoDeadEntries` |
| The Inspector is gone; its panels move and persist | `TestPanelsMoveAndPersist` |
| Hex through 4 GB with under 50 MB of growth | +1.0 MB (`TestFourGigabytesScroll`) |
| Saved layouts survive a restart | `TestPanelsMoveAndPersist` |
| Static checks, `go test -race` on Windows 11 and Ubuntu under WSL | See the report for the gate commit |
| Renders of the default layout in every theme | `workspace-*`, `workbench-*`, `debug-*`, `hexview-*`, looked at |
| The packaged build by hand | Not done here: the screen tool cannot attach to a development build |

## Known issues

- The ribbon with names does not fit a 900 px window: Dev Log scrolls below the fold.
- A panel moved to the left sidebar is picked from the ribbon or its header's menu; the left
  sidebar has no tab row.
- Watch reads its expressions only when the machine stops under GDB, not while it runs.
- The Outline's scan finds C function definitions written on one line; a definition split across
  lines is found only with a language server.
