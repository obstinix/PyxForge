# Phase 8 preflight audit (2026-11-28, `main` at `a9327e0`)

What the workbench is today, against the owner's Phase 8 (§4 of the 3.1 prompt), before any
change.

## Prompt versus code

| Prompt says | Code says | Resolution |
|---|---|---|
| Branch `phase-08-workbench` | The owner chose `main` only for 3.1 | Stay on `main` |
| Icons: Lucide or Phosphor, through `theme.NewThemedResource` | All icons are already Lucide 0.4x SVGs (`internal/ui/icons`, ISC). A themed resource recolours *fills*, which turns these stroke-only outlines into solid blobs; the package recolours `currentColor` instead | Keep Lucide and the package's recolouring; set the stroke to 1.5 px at 20 px. Add `third_party/lucide/LICENSE` and `docs/THIRD_PARTY.md` (rule 8) |
| Remove "Phases 4–6 not tried by hand" | `STATUS_AND_ROADMAP.md` says "Phases 4–7" | Change the line as the prompt says |
| The Inspector holds a terminal | It holds no terminal; its tabs are Registers, Flags, Hex, Map, Disasm, Memory, Stack, Local Graph, Backlinks. The dock's QEMU and GDB tabs show the serial port's and GDB's output, which since Phase 4 are also terminal sessions | The Inspector goes. QEMU's and GDB's output stay only in the terminal's session rail |
| Search panel | None: Go to File (names) and find in the current file only | New: a project text search on a worker |
| Outline, Bookmarks | None (symbols are in the palette, Ctrl+Shift+O) | New |
| Call Stack | `gdb.Session.Frames` exists; the Inspector's Stack tab shows it | Becomes its own panel |
| Breakpoints | Set in the gutter, kept in `Shell.breakpoints`; no list | New panel listing them |
| Watch | No expression evaluation in `internal/gdb` | New: `-data-evaluate-expression` |
| Dev Log | A command that opens today's note | A ribbon entry that runs it |
| Every panel in any of three places | Fixed objects: rail, explorer, editor, dock, inspector (`layout.go`) | A panel registry and three areas (left, right, bottom) |
| Editor tabs: dirty dot to ×, middle-click close, reorder, move between groups, overflow | Middle-click close and drag reorder exist; the dirty mark is a "●" in the title; no move between groups by drag; overflow scrolls | Add the rest |
| Header row with menus, breadcrumb, palette, Build, Run, machine pill | A row of menu titles (PyxForge's own pop-ups, already not Fyne's `MainMenu`) | Extend that row |
| Hex: 64 KB pages, LRU, Ctrl+G, search, interpret | Phase 7's `hexview` reads one screen per move, no cache, no selection | Extend it, reading off the UI thread (rule 4) |

## Plan

1. `hexview`: 64 KB LRU pages read on a worker, cursor and selection, Ctrl+G, search, an
   "interpret as" strip, zero and control bytes dimmed; a GDB memory source.
2. Panels: a registry, three areas (left and bottom tabbed, right stacked sections), Move to…,
   drag a panel's tab to another area, sizes and state per workspace, saved layouts, Reset.
3. The ribbon: the Settings navigation list, grouped, collapsing to icons with tooltips; a
   test that every entry opens a panel.
4. Panels split from the Inspector; new Search, Outline, Bookmarks, Breakpoints, Watch, Layouts.
5. Header row, 28 px panel headers, editor tabs, palette entries for every panel, layout and
   setting.
