# PyxForge architecture decisions

The record of what PyxForge has decided and why. Newest decisions first; each says what would make
it worth revisiting. D1–D15 are in the table further down. The longer record for the stack is
[ADR 0005](architecture/0005-native-go-fyne.md) (Go + Fyne). A decision that was replaced keeps a
short entry naming what replaced it; its full text is in the repository's git history.

## D35 — Host programs are debugged through GDB's machine interface

- **Date:** 2026-12-22. **Status:** Done (#59).
- **Problem.** Debug Current File ran GDB as a command line in the Terminal: breakpoints and the
  stopped line showed in the editor, but no call stack and no variables.
- **Options.** (a) Read them out of GDB's console text. (b) Drive GDB through its machine interface
  (MI), as a machine in QEMU already is. (c) A Debug Adapter Protocol layer for every language (#60).
- **Selected.** (b) for C, C++ and Rust, whose debugger is GDB. GDB runs on pipes PyxForge speaks to
  (`internal/gdb`), and the program has a Terminal session to itself. Each stop fills the Debugger
  panel's call stack and the Variables panel. Debug Current File in the Terminal keeps GDB's own
  command line. Python, JavaScript, Go and Java are debugged in the Terminal by their own debuggers,
  and the panels say so.
- **Trade-offs.** One program at a time, and one language family; (c) is what would bring the rest.
- **Revisit when** the Debug Adapter Protocol layer (#60) is built.

## D34 — Settings pages for the machine and for source control

- **Date:** 2026-11-30. **Status:** Done.
- **Problem.** How QEMU ran and who Git said wrote a commit could only be changed outside
  Settings: in each project's pyxforge.toml, in Git's configuration from a terminal. There was no
  way to make QEMU faster on every project, run it without a window, or keep the Git tab's
  behind count current.
- **Options.** (a) Copy every [qemu] key into Settings as defaults. (b) Settings › Machine shows
  the project's machine with Set Up Machine… and adds only what is a choice of this computer
  rather than of the project. (c) Keep a separate PyxForge identity for commits. (d) Read and write
  Git's own global settings.
- **Selected.** (b) and (d).
  - **Machine.** "This project" says what pyxforge.toml boots, on which QEMU, with how much
    memory and which GDB port, with Set Up Machine… (or Open Folder…, or the file's problem).
    "Every project": the accelerator (None, emulation, by default; Windows Hypervisor Platform on
    Windows, KVM on Linux), passed as `-accel`; and QEMU's window, off passing `-display none`. A
    project whose `extra_args` already choose an accelerator or a display keeps its own; an
    accelerator saved on the other system is not used. Both reach the launch and the command the
    trust prompt shows.
  - **Source control.** Name, email and first branch are `user.name`, `user.email` and
    `init.defaultBranch` of `git config --global`, read when the page opens and written by Save to
    Git, so the terminal and PyxForge agree; nothing else in the file changes, and an empty field
    removes its setting. Fetch in the background (off; every 5, 15 or 30 minutes) fetches the open,
    trusted repository's remote while nothing else talks to it; it never pulls, never asks for a
    password, and a failure only goes to the Log.
- **Trade-offs.** With an accelerator, single-stepping under GDB can be less exact, which the row
  says. Settings writes the user's global Git file, which another program may also be editing;
  only the three keys are touched, through Git itself.
- **Revisit when** a per-project override of the shared machine settings, or signing commits, is
  asked for.

## D33 — Keys can be changed, within the keyboard policy

- **Date:** 2026-11-30. **Status:** Done.
- **Problem.** Every key was fixed; anyone used to another editor's keys had to learn PyxForge's.
- **Options.** (a) A keymap file to edit. (b) Settings › Hotkeys changes keys in place.
- **Selected.** (b). Change captures the next chord in a field that has focus, so even a key
  PyxForge already uses is captured rather than run. The keyboard policy (KEYMAP.md) holds for
  new keys too: Ctrl+Shift or Ctrl with a key; never Alt (AltGr arrives as Ctrl+Alt); never a
  key alone, Tab, Enter, Esc, Backspace or Delete; never the editor's and terminal's copy, paste,
  cut, undo, redo and select all. A key another command has moves after a question naming both.
  Changes are a JSON object of command to key, put in force at start; Reset and Reset All Keys
  return the defaults. Menus, the palette and the empty editor's list read the new keys.
- **Trade-offs.** One key a command: a command's extra default keys (where it has two) stay. The
  editor's own keys (F9, F12, Shift+F12) are not rebindable.
- **Revisit when** a keymap preset (another editor's keys) is asked for.

## D32 — Symbol nodes and linker-script links in the project graph

- **Date:** 2026-11-30. **Status:** Done.
- **Problem.** The graph showed which files include or import which, but not what a systems
  project most needs to see: which function lives where and who calls it across files, and how
  the linker script ties the image together from the objects.
- **Options.** (a) Symbols from a language server, as D23 left open. (b) The Outline's static
  scanner. (c) Parse object files or the ELF.
- **Selected.** (b), with linker scripts read as text.
  - **Symbols.** The Outline's scanner moves to `internal/outline`, shared by the Outline panel and
    the graph. With the Graph view's Symbols switch on (off by default), each code file's
    definitions are nodes joined to it ("defines"); a C call (`name(`) or an assembly `call` or
    jump to a name defined in exactly one other file joins the caller to it ("calls"). A name
    defined in more than one file links nowhere. At most 300 symbols a file and 50,000 in all.
    The graph is built with symbols only while they are shown, and built again, on a worker, when
    files change under it.
  - **Linker scripts** (`.ld`, `.lds`): `INCLUDE`, `INPUT` and `GROUP` link to the files they
    name; an object in an input-section description (`*boot.o(.text)`, `KEEP(*crt0.o(.init))`)
    links to the one source with its stem (`boot.asm`, `crt0.s`), or the one beside the script;
    `ENTRY(sym)` links to the symbol when symbols are on. Comments are skipped; an object with no
    single source is listed as unresolved, never guessed; libraries (`-l…`) are not the project's.
- **Trade-offs.** Static and best effort: a C call through a function pointer, a macro or a name
  defined twice links nowhere; a language server would know more, and a project without one
  still gets these. A rebuild with symbols costs about 50 ms more on this repository (753 files,
  4,008 symbols).
- **Revisit when** a language server's workspace symbols are worth asking for, or object files'
  symbol tables are.

## D31 — The terminal's skin, profiles and output pace

- **Date:** 2026-11-30. **Status:** Done.
- **Problem.** The terminal looked like a plain shell, not a well-kept tiling-desktop terminal
  (kitty or foot); WSL users had no way to open their distribution; a flood
  of output made the terminal crawl.
- **Selected.**
  - **Look.** The grid inset 14 px across and 10 px down. A beam cursor in the accent by default
    (block and underline in Settings), with a fade blink that redraws only the cursor and only
    while it fades; none under Reduce Motion. Bold is weight; bright bold is a setting. In a
    split, the active pane has a 1.5 px accent outline at 60 % and no glow (D18); the other is
    dimmed to 85 %. Session rail entries are pills: the profile's icon, the running program or the
    folder as title, and the status shapes used everywhere. Each command block ends its prompt line in
    an exit chip in those shapes.
  - **Floating card**, a setting, off by default: rounded 12 px on a glass a little thinner than
    the panels', no border, the text on its plate. A choice, not the default: no
    unnecessary glass.
  - **Profiles.** Settings › Terminal › Shell lists PowerShell, cmd, Git Bash and each WSL
    distribution (`wsl.exe -l -q`, read once a run); profiles are saved by ID, since all of WSL's
    run wsl.exe. Every profile starts with `TERM=xterm-256color` and `COLORTERM=truecolor`;
    WSL's pass them through `WSLENV`. A WSL shell starts in the project folder, which wsl.exe
    maps to `/mnt/…`.
  - **Prompt preset.** `docs/terminal/starship.toml`, in PyxForge's colours; Install Prompt
    Preset writes it to Starship's configuration file after asking and changes nothing else.
    Starship and a Nerd Font are the user's to install.
  - **Ctrl+`** shows and hides the terminal wherever focus is (KEYMAP.md rule 3).
  - **Pace.** A session is redrawn at most once a frame. The emulator dropped its oldest history
    line by copying the whole history, once per line when full; it now trims in chunks of an
    eighth.
- **Trade-offs.** PyxForge bundles no Nerd Font, so the pills' shell icons are Lucide's. On
  Windows, ConPTY hands a program's tiny writes over one by one: `yes | head -n 2000000` takes
  over a minute whatever PyxForge does, against about a second for its emulator to take the same
  output.
- **Revisit when** a Nerd Font is bundled, or ConPTY batches small writes.

## D30 — Movable panels in three areas replace the Inspector

- **Date:** 2026-11-29. **Status:** Done.
- **Problem.** The fixed rail, explorer, dock and Inspector could not change: the rail's icons were few and some did nothing; the Inspector held seven views
  in one narrow column; nothing could be moved.
- **Options.** (a) A wider Inspector. (b) A fixed set of sidebars. (c) A registry of panels that
  can sit in any of three areas, with layouts.
- **Selected.** (c). Each panel is registered once (title, icon, ribbon group, home area). The
  left sidebar shows one panel under a 28 px header; the right sidebar stacks open and closed
  sections; the bottom dock has tabs. Panels move by Move to… or by dragging their tab or header.
  The ribbon is the Settings window's navigation list, and an entry exists only for a registered
  panel. Layouts (where every panel is, open sections, sizes) are kept per workspace and saved by
  name. The debug views are panels of their own; Memory is the hex view through GDB and starts
  in the bottom dock, where sixteen bytes a row fit.
- **Trade-offs.** The left sidebar has no tab row: a panel there is chosen from the ribbon or its
  header's menu.
- **Revisit when** panels need to float in windows of their own.

## D29 — Opening a folder that holds everything asks first

- **Date:** 2026-11-28. **Status:** Done.
- **Problem.** Opening a drive's root or the home folder means listing, searching and watching
  every file the user has, which froze the start.
- **Options.** (a) Refuse such folders. (b) Open them, with work on workers. (c) Ask first.
- **Selected.** (c), with (b) as well. A drive's root, the file system's root and the home folder
  are asked about from every way in (Open Folder, a recent folder, a drop, the command line);
  Cancel is the default and Enter cancels. Reopen Last Workspace is a setting, off by default.
- **Revisit when** a project legitimately lives at a drive's root.

## D28 — Work off the UI thread, and crashes contained

- **Date:** 2026-11-28. **Status:** Done.
- **Problem.** File walks and drawing on the UI thread froze the window; a panic in any
  goroutine ended the app and left no trace.
- **Selected.** Walks (Go to File, Explorer folders, the graph) and drawing run on workers. An
  Explorer folder that lists within 30 ms shows at once, as before; a slower one shows
  "Loading…". Workers run through `crash.Go`: a panic is logged with its stack to
  `%APPDATA%\PyxForge\logs` (the newest 20 kept) and said in the window, and the app goes on.
  A panic on the UI thread is logged before the app exits. A watchdog logs each time the window
  did not answer for over 200 ms.
- **Trade-offs.** A UI-thread panic still ends the app: Fyne's event loop cannot be resumed.
- **Revisit when** Fyne offers a recoverable event loop.

## D27 — Large files: lines as slices of the file, limits, a paged hex view

- **Date:** 2026-11-28. **Status:** Done.
- **Problem.** A 100 MB log took 3 s on the UI thread and grew the heap by 575 MB; larger files
  ran out of memory.
- **Options.** (a) A rope or piece table over the file on disk. (b) Lines as slices of the bytes
  read, edited lines copied. (c) Refuse large files.
- **Selected.** (b): unedited lines share the file's bytes, so a file costs its size plus a
  slice header a line; columns still count runes. With limits in Settings > Files & Explorer:
  large-file mode above 2 MB (no colours, no language server), read-only above 50 MB, the hex
  view above 512 MB and for binaries. The hex view reads one screen at a time from disk.
- **Trade-offs.** Text between 50 and 512 MB is in memory whole; (a) would page it.
- **Revisit when** files over 512 MB need editing as text.

## D26 — Glass on by default; an optional low-poly background

- **Date:** 2026-11-29; the background became optional and neutral on 2026-11-30.
  **Status:** Done. Replaces D21's opt-in and D18's flat-only rule.
- **Problem.** Opt-in glass on floating surfaces only (D21) left the workbench itself flat and
  plain. The material is to be PyxForge's look, on by default, without costing text its contrast.
- **Options.** (a) Keep D21. (b) Glass on every surface over a photograph or gradient. (c) Glass
  on the docked surfaces over a quiet backdrop, with text on plates.
- **Selected.** (c).
  - **Where.** The sidebars, the ribbon, the bottom dock, the header and menu bar, the tab bar
    and the status bar are panes of tinted glass: their surface colour at the glass intensity
    (0.55–0.75, default 0.55) with a 1 px highlight on the top and left edges and a 1 px shade on
    the bottom and right (strength from the Highlight setting). The editor's, the terminal's
    and the hex view's text sit on a plate of the base colour at 0.88. Floating surfaces keep
    D21's recipe.
  - **Behind it.** By default the desktop's picture, as frosted glass shows it: over a flat backdrop
    the docked glass looked opaque. It is read from where the system keeps it (the registry's
    `Control Panel\Desktop\WallPaper` on Windows, GNOME's `picture-uri` through gsettings on
    Linux), on a worker, again whenever the window comes to the front; decoded once. Only its
    light and dark reach the window: each pixel moves the theme's base lighter or darker by the
    same amount on every channel, so the base keeps its hue and nothing is tinted. It is held
    within `ambience.WallpaperRoom` (most of the way to where text would lose contrast) and blurred
    past recognition. Settings › Appearance › Wallpaper behind glass turns it off; without a
    picture the glass is over the theme's base colour. Tests and renders never read the machine's
    own picture.
  - **Low-Poly Background**, a setting, off by default because it distracts: a procedural field
    (`internal/ui/ambience`) of about five large facets across the window, each the theme's base
    made lighter or darker by its tilt toward a light from the top left, blurred. Facets, None or a
    picture of your own, in light and dark only. It is drawn on a worker at a quarter of the
    window's size, cached, and drawn again 150 ms after the last resize or theme change; the old
    image is stretched meanwhile. Drift is off by default; on, it redraws at most 10 times a second
    and stops while the window is in the background or Reduce Motion is on. While the background is
    off nothing of it is drawn, kept in memory or timed. No image is bundled.
  - **Contrast.** The field is held within a limit per theme (`ambience.Room`): the furthest a
    grey can go toward the text before any text colour, on any pane at the weakest tint (0.55),
    falls under 4.6:1. Facets go half of the way there, at most 12 levels on a dark theme and
    20 on a light one. `TestAmbienceKeepsContrast` draws every preset under every theme and checks
    text on panes and code on the plate against the darkest and lightest pixel. Built themes
    thicken their floating glass's tint until primary text keeps 4.6:1 over a bright backdrop:
    0.62 to 0.82 on dark themes, 0.72 to 0.78 on light ones. The house themes keep D21's tints.
  - **Migration.** Preferences with no material key get glass; an explicit Flat is kept. The 2.x
    glass key is still dropped.
- **Unchanged from D18.** No glows, no neon, no gradient meshes.
- **Trade-offs.** On dark themes the facets are a few grey levels apart through the glass: a
  texture, not a picture. With nothing behind it, the glass on a dark theme reads close to Flat
  apart from the panes' edge highlights. The backdrop costs one window-sized image in memory and a
  few milliseconds a redraw. Opening a glass float captures the window for its refraction band.
- **Revisit when** idle CPU with glass exceeds 2 %, or a surface must sit over content the
  theme does not control.

## D25 — Forge Notes: research notes inside the project

- **Date:** 2026-11-27. **Status:** Done.
- **Problem.** Systems work is mostly research: datasheets read, registers decoded, why a boot
  hang happened. Today it lives outside the project, in a separate notes app, and nothing links
  it to the code it explains.
- **Options.** (a) Leave notes to other tools. (b) A notes database of PyxForge's own. (c) Plain
  Markdown files in a project folder, with links PyxForge understands.
- **Selected.** (c). Notes are Markdown in `notes/` (set by `[notes] dir` in `pyxforge.toml`,
  created only with the first note), so they travel with the repository and open anywhere.
  Links: `[[path]]`, `[[file.c]]` by unique base name (an ambiguous name is listed, never
  guessed), `[[file.c:42]]`, `[[file.c#symbol]]` (language server first, else a text search
  marked approximate), `[[other-note]]` and `#tags`. A Backlinks panel shows the notes that link
  to the active file; notes are nodes in the graph (D23). Reading a note runs nothing (D14).
- **As built.** `internal/notes` parses and resolves the links and keeps the backlink index;
  every Markdown file in the project counts as a note for backlinks, and a note name resolves
  to the notes folder first. `[[file.c#symbol]]` asks the language server when the file has
  one (off the UI thread, when the link is opened); the index and Backlinks use the text
  search, and say so. A rename on disk is a delete and a create: links to the old name lead
  nowhere until the note is edited, and Backlinks lists them under "Links that lead nowhere".
  The preview is `internal/ui/mdview` (Fyne's RichText; code blocks in the editor's syntax
  colours); it opens in the editor group beside the note and follows its edits. Notes are
  rounded squares in the graph, and `[[file.c]]` links connect notes to code there.
- **Trade-offs.** Link syntax is Obsidian's, not CommonMark's; other viewers show `[[…]]`
  literally.
- **Revisit when** notes need attachments or embeds beyond images.

## D24 — Terminal command blocks through shell integration

- **Date:** 2026-11-27. **Status:** Done.
- **Problem.** The Terminal panel is a plain terminal: nothing shows whether a command worked,
  output cannot be navigated by command, and errors in it never reach Problems.
- **Options.** (a) Guess prompts from the screen text. (b) Shell integration: the shell marks
  prompts and commands with OSC 133 (`A` prompt, `B` command, `C` output, `D;exit` end) and the
  folder with OSC 7, as other terminals do.
- **Selected.** (b). `internal/vt` records the marks as history positions; `internal/term` turns
  them into blocks (command, folder, start, end, exit, duration). The scripts are embedded in
  PyxForge and given only to sessions PyxForge starts, through wrapper files: bash `--rcfile`
  (a wrapper that sources `~/.bashrc`), zsh `ZDOTDIR` (a wrapper folder in the cache), fish
  `--init-command`, pwsh/PowerShell `-NoExit -Command`. **The user's own rc files are never
  changed.** Settings > Terminal > Command blocks (on by default) turns it off.
- **Shell choice.** cmd.exe has no way to emit the marks, and it is
  `%COMSPEC%`, so on Windows blocks would never show by default. Settings > Terminal > Shell
  lists the shells found on the machine (PowerShell 7 `pwsh`, Windows PowerShell, cmd.exe, Git
  Bash; on Unix `$SHELL` and the others in `/etc/shells`), and new sessions default to `pwsh`,
  else Windows PowerShell, else `%COMSPEC%`; on Unix to `$SHELL` as before. With cmd.exe chosen
  the panel says once "Command blocks need PowerShell, bash, zsh or fish" with a link to the
  setting.
- **Keys.** K2 stands: the terminal keeps every plain-Ctrl key, so jumping between prompts and
  searching output use Ctrl+Shift chords where K2 has room, otherwise the palette. Built as
  Ctrl+Shift+Up/Down (previous and next command) and Ctrl+Shift+F (Find in Terminal Output).
- **As built.** Windows' ConPTY passes OSC 133 and OSC 7 through (checked before building).
  bash marks a command with PS0 on bash 4.4 and later (the DEBUG trap misses a command that
  starts with a subshell) and the DEBUG trap on older bash; zsh with preexec and precmd
  hooks, re-marking PS1 when a prompt theme rebuilds it; fish with its prompt and preexec
  events, wrapping fish_prompt lazily because fish loads it after --init-command; PowerShell
  through its prompt function and PSReadLine's PSConsoleHostReadLine. QEMU's serial port and
  GDB's console are Terminal sessions, read only until Send input.
- **Trade-offs.** Integration runs PyxForge's own script in the user's shell; a shell started
  by hand inside a session (ssh, a nested bash) has no marks until it loads one.
- **Revisit when** a shell people use cannot be integrated through a wrapper.

## D23 — Graph view

- **Date:** 2026-11-27. **Status:** Done; symbols and linker scripts came with D32.
- **Problem.** Nothing shows how a
  project's files, notes and builds connect.
- **Options.** (a) Export to an external graph tool. (b) One Fyne object per node and edge.
  (c) A model and layout in pure Go, drawn into one raster.
- **Selected.** (c). `internal/graph` (no Fyne): node and edge model, import parsers per language
  (C/C++ `#include "…"` against the file's folder and `pyxforge.toml` include paths, NASM
  `%include`, Go imports within the module, Rust `mod`/`use crate::` best effort, Python
  relative and project imports, JS/TS relative imports, Markdown links and `[[wikilinks]]`),
  metrics (degree, PageRank, components, label-propagation clusters with a fixed seed) and a
  deterministic force layout with a Barnes–Hut tree above 500 nodes. No parser runs project
  code (D14). `internal/ui/graphview` draws it in one `canvas.Raster` with `srwiley/rasterx`
  (already a direct dependency): no canvas object per node.
- **Glow.** Allowed only inside the graph canvas, as data: a halo that grows with a node's
  importance, which the user can switch off. It is never decoration elsewhere (D18 stands for
  the workspace). Colour schemes derive from the theme and accent and are contrast-checked
  against the graph background; no hard-coded neon.
- **As built.** A Go import links to the file that represents its package (doc.go, else the
  first by name), one link per imported package, so a package's dozens of files do not each
  take a link. C and NASM includes also resolve against the -I and -i folders of the build
  profiles in `pyxforge.toml`. Clusters are label propagation in a fixed shuffled order (a
  sweep in index order let one label flood a component). Measured on Windows 11: a layout tick
  at 2,000 nodes and 6,000 links takes 1.2 ms; this repository's graph (about 630 files) builds
  in 70 ms. Groups are numbered by size, so the largest take the scheme's first colours; a folder
  that holds most of the project is split into its own folders, or one colour would cover the graph.
- **Drawing.** The layout has a goroutine to itself and publishes copies of the positions: the
  window never waits for a step. A frame is drawn on several cores into an `*image.RGBA`, the one
  kind of picture Fyne hands to the graphics driver without converting it on the UI thread
  (`BenchmarkUIThreadFrame`: 20.5 ms a frame at 2560×1440 before, 0.06 ms after).
- **Trade-offs.** Import parsing is static and best effort (macros, build-generated includes and
  dynamic imports are missed); the graph says what it could not resolve rather than guess.
- **Revisit when** projects of more than about 20,000 files need the graph.

## D22 — Settings as a modal with categories and search

- **Date:** 2026-11-27. **Status:** Done.
- **Problem.** Settings was one scrolling editor tab; it grew with every feature, and nothing
  could be searched.
- **Options.** (a) Keep the tab and add sections. (b) A separate OS window. (c) An in-window
  modal with a navigation list and search, as Obsidian has.
- **Selected.** (c). An in-window modal (90 % of the window, at most 1100×780) over a scrim: a
  search field and a navigation list on the left, pages of grouped rows on the right. Esc, × and a
  click on the scrim close it. Search covers titles, descriptions and keywords of every row.
  - The shortcut is **Ctrl+Shift+,** (K2 gives PyxForge no plain Ctrl+, chord).
  - A page or a switch exists only for a feature that does: a control never does nothing.
  - Help opens documentation bundled with the program (INSTALL, KEYMAP, FEATURES,
    ACCESSIBILITY, CHANGELOG), so it works offline.
  - Hotkeys can be changed since D33.
- **Trade-offs.** A modal hides the workspace while open, so a setting's effect on the editor is
  seen after closing it (Appearance keeps live previews of its own).
- **Revisit when** settings need per-project values.

## D21 — Liquid Glass on floating surfaces

- **Date:** 2026-11-27. **Status:** Its scope (opt-in, floating surfaces only) was replaced by D26.
  The recipe and the plate rule below stand.
- **Recipe** (`kit.Float` with `Glass`). Fyne's live `canvas.Blur`; a per-theme `GlassTint` (the
  Overlay colour at 62 % on dark palettes, 72 % on Ink & Paper); a refraction band 10 px wide at
  the rim (the backdrop captured when the surface opens, magnified 4 %, under the blur); a 1 px
  specular line (white 35 % top-left to 8 % bottom-right) inside a 1 px dark hairline; a shadow
  outside; and a 140 ms open (98 % to 100 %, glass fading in; none under Reduce Motion).
- **Contrast.** 4.5:1 over an all-white and an all-black backdrop cannot hold at that tint, so text
  is measured against the workspace actually behind the glass, and dense text gets a plate:
  - text-dense content (palette results, Settings pages, notification bodies, completion and
    hover lists) sits on a **plate**, the opaque Overlay surface (`kit.Plate`), so every text
    role meets 4.5:1 whatever is behind;
  - text on bare glass (the Settings page list and header, notification titles, tooltips) is
    primary only, and meets 4.5:1 against the glass as drawn over a busy editor with a selection
    and an accent button, in every theme and accent (`TestGlassContrast`).
- **Revisit when** a floating surface can sit over content the theme does not control (images,
  a web view), or the frame cost cannot be held.

## D20 — Split editor groups: one file in one group

- **Date:** 2026-11-27. **Status:** Done.
- **Problem.** Files should be shown side by side. PyxForge's editor
  (D16) has one `codeedit` widget per document, and a Fyne widget can be in one place only, so
  showing one file in two groups needs several views over one buffer: cursors, selections,
  folds and undo grouping per view, and edits reaching every view.
- **Options.** (a) Several views per buffer, as other editors do. (b) A file in at most one
  group: groups only arrange the open documents side by side.
- **Selected.** (b). Up to three groups; moving a tab takes it out of its
  group, and splitting a group's only tab is refused with the reason. `s.editors` is the active
  group; workspace state records each file's group.
- **Revisit when** someone needs the same file side by side (for example its top and bottom):
  that is option (a), a change to `codeedit` and the document model.

## D19 — Retire the 2.x stack

- **Date:** 2026-11-24. **Status:** Done. Replaces D8.
- **Problem.** The Tauri desktop app, the VS Code extension and the Rust core were kept in
  `legacy/`: 128 files of the technology 3.0 forbids, an npm lock file with a security alert, and a
  three-platform CI job, for code nothing in 3.0 runs.
- **Selected.** Delete it. No Go package read anything there, and the Rust core's tests and the
  extension's fixtures had been ported as golden cases (`internal/config`, `internal/build`,
  `internal/inspect`, `internal/qemu`). The 2.x code is in git history up to `fd193a2`.

## D18 — No glow, no neon, no decorative gradients

- **Date:** 2026-11-24. **Status:** Replaced in part by D26: the workspace is glass again, by
  default. What stands: no glows, neon or gradient meshes, and depth from four surface steps and 1 px
  borders.
- **Reason.** Accent glows behind translucent panes looked generic, and translucent panes under
  text cost contrast. Ink & Glass, whose only identity was that material, was retired; saved settings
  that name it fall back to Ink & Paper.

## D17 — PyxForge's own terminal

- **Date:** 2026-11-24. **Status:** Done. Replaces D13.
- **Problem.** The Terminal panel was Neovim's `:terminal` (D13), which crashed on Windows when a
  program exited (#80) and kept Neovim as a runtime dependency.
- **Options.** `github.com/fyne-io/terminal` was tried first. It has no scrollback, fixed ANSI
  colours that cannot follow a theme, a hard-coded shell on Windows, and no per-program exit status.
- **Selected.** Packages of PyxForge's own, none of which knows about Fyne except the last:
  - `internal/pty`: ConPTY through `golang.org/x/sys/windows`, `github.com/creack/pty` elsewhere. It
    reports the exit status, and closes its side only once output has been quiet for 60 ms (at most
    2 s) after the exit, so the last line always arrives. `Resize` and `Write` after the end return
    `ErrClosed`, under the same lock that closes the console.
  - `internal/vt`: an xterm-compatible screen with 10,000 lines of history: cursor movement, erase,
    scroll regions, insert/delete, 16/256/24-bit colour, the alternate screen, DEC line drawing,
    bracketed paste, mouse modes, status and cursor reports.
  - `internal/term` joins them (typing at a prompt, Clear); `internal/ui/termview` draws a screen in
    the theme's colours and encodes keys, pastes and the mouse.
- **Trade-offs.** Lines are cut or padded on resize, not re-wrapped, like xterm without reflow;
  combining characters are dropped.
- **Revisit when** a program people use needs a sequence `internal/vt` lacks, or reflow on
  resize is asked for.

## D16 — PyxForge's own editor replaces embedded Neovim

- **Date:** 2026-11-24. **Status:** Done. Replaces D4.
- **Problem.** The editor was an embedded Neovim (D4): a separate program with its own Lua
  configuration and plugins and a second process per panel, which behaves like Vim rather than a
  conventional IDE, and whose terminal crashed on Windows (#80). PyxForge needs an editor of its
  own that installs with nothing else.
- **Alternatives investigated (from the projects' own repositories and licences):**

  | Option | What it would take | Verdict |
  |---|---|---|
  | Keep Neovim (A) | Nothing new; #80 stays until upstream fixes it | Rejected: external runtime, Vim model, upstream crash |
  | Helix (A) | Terminal-only program (MPL-2.0), no embedding API or UI protocol; would run in a terminal pane and lose structured events | Rejected: the same dependency problem, less integration than Neovim |
  | Zed (A) | GPL-3.0 editor; its GPUI framework (Apache-2.0) is Rust and owns the whole window | Rejected: not embeddable in a Fyne window; licence |
  | Lapce (A) | Rust, Floem UI, its core is not published as a library | Rejected: would mean a Rust sidecar and a second UI toolkit |
  | Scintilla (B) | C++ component (permissive licence) drawing into a native Win32 window or a GTK widget | Rejected: Fyne draws everything into one OpenGL canvas; there is no native child widget to host it, so it would need a different hack per platform |
  | Tree-sitter (C, parsing) | Official Go bindings (MIT), cgo, one C grammar per language | Deferred: highlighting comes from Chroma first; Tree-sitter is the upgrade path for folding and structure |
  | **Native Go editor (C)** | Document model, Fyne widget, Chroma highlighting (pure Go, MIT), a Go LSP client | **Selected** |

- **Selected approach.** `internal/textbuf` (text as lines of runes, grouped undo and redo,
  atomic save keeping line endings and BOM, change events), `internal/syntax` (Chroma lexers
  reduced to the theme's eleven syntax roles), `internal/ui/codeedit` (the widget: cursor and
  selection, conventional keys, auto-indent, auto-pairing, bracket matching, folding, find
  and replace, comment toggling, completion list, information box, diagnostics, gutter
  marks), `internal/lsp` (JSON-RPC client: diagnostics, completion, hover, definition,
  references, rename, formatting, code actions; UTF-32 positions when offered, else UTF-16).
  Language servers stay separate programs found on the machine or installed by the
  Dependency Manager; the editor works without them.
- **Evidence.** `TestClangd` drives a real clangd through diagnostics, hover, definition, references, rename, completion and formatting
  (positions in UTF-32). `TestLargeFileFrameTime`: a 10,000-line C file opens and draws its
  first frame in about 0.2 s; a scrolling frame averages well under 1 ms (test driver).
  `TestHighlightSpeed`: 5,000 lines coloured in about 0.18 s.
- **Trade-offs.** No Vim emulation (Vim users lose modal editing; an optional Vim keymap is
  possible later inside the widget). Highlighting is lexical (Chroma), not syntactic, until
  Tree-sitter is added.
- **Revisit when** a measured editing feature cannot be done well in the widget (IME input,
  right-to-left text) and an embeddable component that fits one OpenGL canvas appears.

## Decisions D1–D15

From 2026-10-08 and after. Where a later decision above replaces one, its row says so.

| ID | Decision | Answer | Notes |
|---|---|---|---|
| D1 | Backend language | **Go for everything.** The Rust core was ported package by package. | Its unit tests and the VS Code extension's diagnostic and preset tests are golden cases of the Go packages. |
| D2 | Visual direction | **Themes plus an accent system independent of them**, and a System mode: OS light maps to Ink & Paper, OS dark to Smoked Kraft. | House themes: Smoked Kraft, Ink & Paper, Verdigris Forge and Monochrome. The contrast and community themes came with D26. |
| D3 | Glass | Replaced by D18, then D21 and D26. | |
| D4 | Editor engine | Embedded Neovim. Replaced by D16. | |
| D5 | Platforms for 3.0 | **Windows and Linux released; macOS compile-checked only.** | WSL2 is the Linux development path. |
| D6 | Repository delivery | **`main` is the delivery branch.** Verified increments are committed and pushed to `main` directly, without pull requests. | |
| D7 | Commit attribution | **Commits are authored only as `obstinix`.** | Not open for change. |
| D8 | Legacy code | Kept in `legacy/` until parity. Replaced by D19. | |
| D9 | Plugins | **No plugin loader.** The 2.x one ran arbitrary files with no sandbox. | |
| D10 | Child processes | **Every process PyxForge starts ends with it**, also after a forced exit: a kill-on-close Job Object for PyxForge on Windows, `Pdeathsig` for QEMU, GDB and build tools on Linux. Processes started in the integrated terminal end with PyxForge too. | Decided 2026-10-10 after a QEMU outlived a killed PyxForge. `internal/proc`, `TestChildrenDieWithAKilledParent`. |
| D11 | Snapshots | **Two kinds, never mixed.** Machine states are QEMU's own (`savevm`), stored in a qcow2 overlay in the cache folder that is rebuilt with the image, at most 10. Diagnostic snapshots are JSON records of a paused machine for comparison, in the config folder, at most 50; they restore nothing. | Decided 2026-10-10. A raw boot image cannot hold QEMU snapshots, and writing into the user's project was ruled out. |
| D12 | Disassembly | **PyxForge decodes x86 itself** (`golang.org/x/arch`), from GDB's memory reads or the image, in the mode chosen (real, protected, long). GDB's own listing is used only for addresses. | GDB decodes 16-bit code as 32-bit against QEMU's x86-64 register layout; `objdump` on PATH is often LLVM's, which cannot read raw images. |
| D13 | Terminal sessions | Buffers of a Neovim of the panel's own. Replaced by D17. | |
| D14 | Opening a project | **Opening a project executes nothing from it.** Git runs with `core.fsmonitor=false`, with the content filters named in the repository's own configuration emptied, and without going into submodules; staging, committing, switching and stashing are refused, with the reason, when that configuration names a filter, merge driver or signing program they would run; fetch, pull and push likewise when it names a program Git runs to reach a remote (`core.sshCommand`, `core.askPass`, `core.gitProxy`, a credential helper, `remote.<name>.uploadpack` or `.receivepack`) or allows the `ext::` transport. ssh runs in batch mode unless the user chose an ssh command, so nothing waits on a prompt nobody sees. A repository setting that repeats one from the user's global or system configuration, key and value, is the user's own (`git lfs install --local` writes such copies) and is not refused. Settings from the user's global and the system configuration (Git LFS) apply as usual, and so do the hooks in the repository's `.git/hooks` on commit, switch, pull and push, as with `git`. A hooks folder named by the repository's own `core.hooksPath` (one the user's configuration doesn't repeat) runs only in a trusted folder: it can be a tracked folder named by a `.git/config` that came with an archive, while `.git/hooks` travels with neither a clone nor an archive (#30). **Running a project's own commands needs trust (#31).** Build, Run and Debug in QEMU, and Run and Debug Current File run only on request, with arguments as arrays and folders inside the project, and in a folder the user hasn't trusted they first show the commands they would run and ask: Cancel runs nothing; Trust and run remembers the folder. Trust is kept in the user's configuration folder (`trusted-folders.json`), never in a project, covers the folders inside, and is revoked in Settings > Trusted folders or with Revoke Trust for This Folder; projects PyxForge creates from its own templates are trusted. The command line (`pyxforge build`, `run`) runs what the user typed and doesn't ask. **Language servers.** One that runs a project's own code or what its files name (rust-analyzer, TypeScript's, gopls, pyright, asm-lsp, lua-language-server) starts only in a trusted folder, and stops when the trust is revoked; clangd and the others run nothing of the project's. **Reading runs nothing.** The log is read without checking signatures, and staging, unstaging and fetching go on without the project's hooks. | A repository's own Git configuration could otherwise run a program on `git status`: `core.fsmonitor`, or a clean filter once file times differ from the index, as after unpacking an archive. `TestRepositoryConfigCannotRunCode`, `TestReadingRunsNoSigningProgram`, `TestProjectHooksRunFromNoCommand`, `TestRepositoryFiltersDoNotRun`, `TestSubmoduleFiltersDoNotRun`, `TestRepeatedUserFiltersAreNotRefused`, `TestGitLFSRepositoryStagesAndCommits`, `TestRepositoryNetworkProgramsAreRefused`, `TestRepositoryHooksPathNeedsTrust`, `TestCommitAsksToTrustTheRepositoryHooks`, `TestBuildAsksForTrust`, `TestMachineAndRunCurrentFileAskForTrust`, `TestTrustStore`. |
| D15 | Windows distribution | **An Inno Setup installer and a portable zip, per user by default.** `PyxForge.exe` is the windowed program (no console) and `pyxforge.com` the console one, from the same source. Git (MinGit) ships unmodified, pinned by version and SHA-256; QEMU, GDB and compilers are not bundled and are found, installed or chosen in Tools: Doctor and the Dependency Manager. Settings stay in the user profile; uninstalling removes them only on request. Releases are drafted by CI and published by a maintainer. | Decided 2026-10-20. Users should not need Go or a Git clone to run PyxForge. The other tools are large, separately licensed and updated, and many users already have them. `tools/winpkg`, `packaging/windows/pyxforge.iss`. |

## Records from 2.x

ADR 0003 (Tauri as the desktop stack) and ADR 0004 (CodeMirror as the editor) are replaced by
[ADR 0005](architecture/0005-native-go-fyne.md) and D16.

## Theme and keyboard decisions

From 2026-10-08, still in force unless the row says otherwise.

| ID | Decision | Answer |
|---|---|---|
| R1 | Accessibility comes first in the design | Keyboard operation, visible focus and clear ownership of keys come before finish. |
| K1 | Who owns keys while the editor has focus | Neovim. Replaced by K2. |
| K2 | The same (2026-10-20) | **PyxForge takes the conventional editor keys.** Ctrl+N, O, S, W, F, H and P (Cmd on macOS) and Ctrl(+Shift)+Tab run PyxForge's commands in the editor; Ctrl+Shift chords everywhere; the terminal keeps every plain-Ctrl key; Alt and Ctrl+Alt (AltGr) are never bound. Policy: [`KEYMAP.md`](architecture/KEYMAP.md). `TestKeyboardPolicy`, `TestEditorShortcutRunsOnce`. |
| G1 | Glass as an appearance setting | Replaced by D18, then D21 and D26. |
| A1 | Where the accent goes | **On the active tab of the focused region only**, as a 2 px underline (Fyne also tints that tab's label), so one accent mark shows at a time. |
