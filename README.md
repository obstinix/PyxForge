<p align="center">
  <img src="assets/branding/pyxforge-logo.gif" alt="PyxForge: the forge mark (an anvil, the piece being worked and a spark) and the name, drawn by the app's own start-up animation" width="420">
</p>

<p align="center">
  <b>A native development environment for systems work.</b><br>
  One Go program with its own editor, terminal, build runner, QEMU and GDB front end, and Git client. It works offline.
</p>

<p align="center">
  <a href="#development-status"><img src="https://img.shields.io/badge/status-active%20development-orange" alt="Status: active development"></a>
  <a href="https://github.com/obstinix/PyxForge/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/obstinix/PyxForge/ci.yml?branch=main&label=CI" alt="CI"></a>
  <a href="https://github.com/obstinix/PyxForge/releases"><img src="https://img.shields.io/github/v/release/obstinix/PyxForge?include_prereleases&label=pre-release" alt="Latest pre-release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/obstinix/PyxForge" alt="License"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/obstinix/PyxForge" alt="Go version">
  <img src="https://img.shields.io/badge/UI-Fyne%20v2.8-2b2b2b" alt="Fyne v2.8">
  <img src="https://img.shields.io/badge/platforms-Windows%20%7C%20Linux-444444" alt="Windows and Linux">
</p>

<p align="center">
  <img src="https://img.shields.io/github/last-commit/obstinix/PyxForge/main" alt="Last commit">
  <img src="https://img.shields.io/github/commit-activity/m/obstinix/PyxForge" alt="Commit activity">
  <a href="https://github.com/obstinix/PyxForge/issues"><img src="https://img.shields.io/github/issues/obstinix/PyxForge" alt="Open issues"></a>
  <a href="https://github.com/obstinix/PyxForge/pulls"><img src="https://img.shields.io/github/issues-pr/obstinix/PyxForge" alt="Open pull requests"></a>
  <a href="https://github.com/obstinix/PyxForge/graphs/contributors"><img src="https://img.shields.io/github/contributors/obstinix/PyxForge" alt="Contributors"></a>
  <img src="https://img.shields.io/github/languages/top/obstinix/PyxForge" alt="Top language">
</p>

<p align="center">
  <img src="assets/screenshots/glass-smoked-kraft-wallpaper.png" alt="The PyxForge workbench in Smoked Kraft: a NASM boot sector with its outline, the terminal's command blocks and the right sidebar" width="900">
</p>

---

## Contents

1. [Overview](#overview)
2. [Development status](#development-status)
3. [Why PyxForge?](#why-pyxforge)
4. [Features](#features)
5. [Architecture](#architecture)
6. [Engineering principles and architectural foundations](#engineering-principles-and-architectural-foundations)
7. [Technology stack](#technology-stack)
8. [Themes and appearance](#themes-and-appearance)
9. [Part of the PyxisOS ecosystem](#part-of-the-pyxisos-ecosystem)
10. [Screenshots](#screenshots)
11. [Installation](#installation)
12. [Quick start](#quick-start)
13. [Project structure](#project-structure)
14. [Roadmap](#roadmap)
15. [Contributing](#contributing)
16. [Contributors](#contributors)
17. [License and code of conduct](#license-and-code-of-conduct)
18. [Acknowledgements](#acknowledgements)
19. [References](#references)

---

## Overview

Operating-system and low-level work usually means switching between an editor, an assembler or
compiler, a linker, QEMU, GDB and a hex or ELF viewer, each in its own window with its own
configuration. PyxForge puts that loop in one window:

**edit → build → boot in QEMU → debug with GDB → inspect registers, memory and the binary**

PyxForge 3.1 is a single Go executable that is both the desktop app (Fyne) and a command-line
tool (`pyxforge build`, `run`, `inspect`, `doctor`…). The editor and the terminal are its own
code, not embedded programs. Compilers, QEMU, GDB, Git and language servers are external tools
that PyxForge finds, runs and supervises, and on Windows it can install the missing ones for you.

## Development status

> [!IMPORTANT]
> **PyxForge is in active development.** Interfaces and internal architecture still change, and
> packaging is still being hardened. Treat every published build as a development build until a
> stable release is declared. Testing, bug reports and architectural feedback are welcome.

- **Where it stands:** the 3.1 milestone (phases 1–11: component kit, Settings, glass, terminal,
  graph, notes, workbench, look, terminal skin, README) is complete. Since then: graph symbols and
  linker scripts (12), changeable hotkeys (13), the Machine and Source Control settings (14), and a
  launch under 1.5 s (15). [`STATUS_AND_ROADMAP.md`](STATUS_AND_ROADMAP.md) has the detail.
- **Verified platforms:** Windows 11 x64 and Ubuntu 24.04 x64, tested in CI on every push, with
  and without the race detector. macOS is compile-checked only and is **unsupported** until it
  has been run.
- **Published builds lag behind `main`:** `3.0.0-rc.2` and `3.0.0-dev.9237c75` (October 2026)
  predate the native editor and terminal and still embed Neovim. To try the current
  architecture, [build from source](#installation).
- **Evidence:** every claim in [`docs/FEATURES.md`](docs/FEATURES.md) names the test that proves
  it on each platform; each phase's measurements are in [`docs/audits`](docs/audits).
  [`docs/PROJECT_STATE.md`](docs/PROJECT_STATE.md) is the running record.

Status labels used below: **Available** (tested on Windows and Linux), **Experimental** (built
and partly verified), **In development**, **Planned**, **Unsupported**.

## Why PyxForge?

Systems work is a loop: change a line, build, boot, stop at the instruction that misbehaved,
read the registers and the bytes, change the line again. Most environments make that loop cross
five windows. PyxForge is built around it.

- **One loop, one window.** Build profiles, QEMU, a GDB/MI debugger and the views that matter at
  a breakpoint (registers with decoded flags, memory and the image's bytes in a paged hex view,
  disassembly, the call stack, the boot-sector map) share one project file, `pyxforge.toml`, and
  one workbench. A failing build lands in Problems; a `path:line` in the terminal opens the
  editor there.
- **A workbench you arrange.** Every view is a panel you can put in the left sidebar, the right
  sidebar or the bottom dock, and save as a named layout. The ribbon opens any panel and a
  second click puts it away; each sidebar collapses from its own header. The command palette
  reaches every command, panel, theme and setting, and the keys can be changed in Settings.
- **A terminal that keeps up.** PyxForge's own emulator: command blocks with exit status and
  duration, splits, search, links into the editor, WSL and Git Bash profiles, and 50 MB of
  output in about three seconds without the window stalling.
- **Research next to the code.** Forge Notes are Markdown files in the project, linked to files
  and lines, with backlinks. The project graph shows how files, notes, functions and labels
  connect, including which file calls which and how a linker script puts the image together.
- **Set up in a minute.** A first-start wizard checks the tools your kind of work needs and
  installs the missing ones: toolchains PyxForge manages are downloaded pinned and checked, and
  others run their own installer (winget, npm, `go install`, rustup, apt…) in a terminal tab.
- **Native and quiet.** Go and Fyne, with no HTML, JavaScript or WebView (`tools/forbidcheck`
  enforces it in CI). Glass surfaces, 24 themes checked for contrast in CI, Inter and JetBrains
  Mono, and nothing that moves unless it means something. Reduce Motion stills what does.
- **Offline and private.** No telemetry and no account. Nothing uses the network unless you ask:
  update checks and toolchain downloads are explicit.
- **Real tools, supervised.** Every external program is started with an argument list (never a
  shell string), and its process tree ends with PyxForge, even after a forced exit.

### What's new since 3.0

| Area | What changed |
|---|---|
| Look | Neutral frosted glass by default ([D26](docs/ARCHITECTURE_DECISIONS.md)), with the sidebars as inset glass cards and every menu on the same material; 24 themes with contrast tested in CI; accents fitted to each theme; Inter, Geist and JetBrains Mono |
| Workbench | Ribbon, movable panels in three areas, saved layouts, Outline, Bookmarks, Breakpoints, Watch, a paged hex view, a machine pill in the header |
| Terminal | Session rail, splits, command blocks with exit status and duration, QEMU serial and GDB sessions, WSL and Git Bash profiles, cursor shapes |
| Graph and notes | A project graph from real imports, symbol nodes and calls between files, linker-script links; Forge Notes with backlinks and a Markdown preview |
| Settings | A searchable modal: General, Editor, Appearance, Terminal, Hotkeys (change any key), Files & Explorer, Machine, Source Control, Toolchains, Trusted Folders |
| Machine | QEMU's accelerator (Windows Hypervisor Platform or KVM) and window chosen once for every project |
| Git | Your name, email and first branch kept in Git's own settings; optional fetch in the background |
| Setup | The setup wizard installs what is missing instead of listing it |
| Speed | Launch in about 1.4 s warm; 50 MB of terminal output in about 3 s |

### From 2.x to 3.0

PyxForge 2.x was a Rust core with a Tauri desktop shell and a VS Code extension. 3.0 replaced it
with one Go program (2.x is in git history up to `fd193a2`). Early 3.0 builds embedded
**Neovim** as the editor and terminal. That was reversed by decisions
[D16 and D17](docs/ARCHITECTURE_DECISIONS.md), for three reasons:

- Neovim was a second runtime to bundle and version.
- Its modal key model fought the conventional keys a general IDE needs.
- Its terminal crashed on Windows (#80).

The trade-off is honest: PyxForge now owns a text editor, a language-server client and a
terminal emulator, which is more code to maintain. In exchange there are no external runtime
dependencies for editing, and behaviour is identical on Windows and Linux.

## Features

| Area | Feature | Status |
|---|---|---|
| **Editor** | Tabs, save, Save As, undo groups, find and replace, go to line, auto-indent, bracket matching, folding, comment toggling | Available |
| | Encodings: UTF-8 (with or without BOM) and UTF-16 with BOM; line endings kept; binary files open read-only | Available |
| | Syntax highlighting (Chroma lexers, compiled in) | Available |
| | Language servers: diagnostics, completion, hover, go to definition, find references, go to symbol in file, rename, format, through `clangd` | Available |
| | Language servers for Go, Rust, Python, TypeScript, assembly, Lua, TOML, Markdown, shell (configured in `internal/lsp/servers.go`) | Experimental (not yet tested against the editor) |
| | Changed-on-disk handling: reload, or ask when there are unsaved changes | Available |
| | Side-by-side Git diff view (working tree against the index, staged changes against HEAD), from the Git tab or the palette | Available |
| | Tab management: right-click menu, pinned tabs, moving by drag or the palette; pins and order restored | Available |
| | Split editor groups: up to three side by side, a file in one group at a time; restored with the workspace | Available |
| | Encoding and line endings shown in the status bar | Available (display only; no conversion yet) |
| **Terminal** | Shell sessions on ConPTY (Windows) or a Unix pty; xterm emulation, 256 and 24-bit colour, 10,000 lines of history, mouse reporting, bracketed paste | Available |
| | Session rail with named sessions, splits, restart, output kept after exit with the exit status | Available |
| | Command blocks: each command with its exit status and duration, copy, rerun, Send to Problems (PowerShell, bash, zsh, fish) | Available |
| | Profiles: PowerShell, cmd, Git Bash, WSL distributions; cursor shapes and blink; links into the editor | Available |
| **Build, run, debug** | Build profiles from `pyxforge.toml`, streamed output, Problems from GCC, Clang, Cargo and SARIF | Available |
| | Run Current File: C, C++, Go, Rust, Python, JavaScript, TypeScript, Java, Lua and more | Available |
| | Debug Current File: GDB, Delve, `node inspect`, `jdb`, with editor breakpoints | Available |
| | Run and Debug in QEMU: serial output, QMP, registers, memory, disassembly, call stack, boot-sector map, machine snapshots | Available (Linux in CI, Windows tested locally) |
| | Set Up Machine… writes the `[qemu]` and `[gdb]` tables; Settings › Machine sets QEMU's accelerator and window for every project | Available |
| | Binary inspection: boot-sector checks, paged hex view, x86 disassembly, ELF headers, sections and symbols | Available |
| **Git** | Status, diff, stage, commit, branches, stash, merge or rebase with conflict handling, worktrees, fetch, pull, push, credential prompts | Available |
| | Settings › Source Control: name, email and first branch in Git's global settings; fetch in the background | Available |
| **Graph and notes** | Project graph from real includes and imports, filters, groups, presets, a local graph of the open file | Available |
| | Symbol nodes and calls between files; linker-script includes, inputs, objects and entry | Available |
| | Forge Notes: Markdown notes linked to files and lines, backlinks, unlinked mentions, Markdown preview, a dated dev log | Available |
| **Workbench** | Ribbon, movable panels in the left and right sidebars and the bottom dock, named layouts, collapsible sidebars | Available |
| | Explorer that follows the disk, Search, Outline, Bookmarks, Breakpoints, Watch | Available |
| | Command palette, Go to File, menus, keyboard policy; keys changeable in Settings › Hotkeys | Available |
| | Notifications: routine ones in the status bar, warnings and errors as toasts, a history behind the bell | Available |
| **Look** | Neutral frosted glass (or Flat), 24 themes with System mode, accents fitted to each theme, optional low-poly background, Reduce Motion | Available |
| | Contrast checked in CI for every theme and accent | Available |
| **Toolchain** | Doctor: finds tools, their versions, and lets you point at another copy | Available |
| | Setup wizard: checks the tools a kind of work needs and installs the missing ones | Available |
| | Managed toolchains on Windows (GCC, GDB, NASM, binutils, Python, JDK, Go, Git; QEMU through its installer) | Experimental |
| | Update check against GitHub Releases with SHA-256 verification | Available |
| **Packaging** | Windows installer and portable zip, `.deb`, AppImage | Experimental (CI-built; not yet tried on a clean machine) |
| | macOS build, code signing | Planned |
| **Not planned** | AI agents or a coding assistant: PyxForge stays an editor and development environment | — |

## Architecture

PyxForge is one process. The UI never talks to a tool directly. It calls application packages,
and those packages own the child processes.

```mermaid
flowchart TB
    User([User])
    subgraph APP["PyxForge (one Go binary)"]
        direction TB
        CLI["cmd/pyxforge + internal/cli<br/>desktop app and command line"]
        subgraph UI["Desktop UI: Fyne (internal/ui)"]
            SHELL["shell: workbench, panels, dialogs"]
            THEME["theme + kit: design tokens, widgets"]
        end
        subgraph ED["Editor"]
            CODE["codeedit: editor widget"]
            BUF["textbuf: document, undo, encodings"]
            SYN["syntax: Chroma highlighting"]
            LSPC["lsp: language-server client"]
        end
        subgraph TERM["Terminal"]
            TV["termview: widget"]
            VT["vt: xterm emulator"]
            PTY["pty: ConPTY / Unix pty"]
        end
        subgraph TOOLS["Build, run, debug, Git"]
            BLD["build + config: pyxforge.toml"]
            QG["qemu + gdb + inspect"]
            GITP["git"]
        end
        TC["toolchain + managed: Doctor, toolchains"]
        PERS["workspace + preferences: saved state"]
    end
    subgraph EXT["External programs on your machine"]
        LS[["language servers<br/>clangd, gopls, ..."]]
        SH[["shells and programs"]]
        CC[["nasm, gcc, clang, cargo, make"]]
        QE[["qemu-system-*"]]
        GD[["gdb"]]
        GT[["git"]]
    end
    User --> CLI --> SHELL
    THEME --> SHELL
    SHELL --> CODE --> BUF
    CODE --> SYN
    SHELL --> LSPC -- "JSON-RPC over stdio" --> LS
    SHELL --> TV --> VT
    TV --> PTY --> SH
    SHELL --> BLD --> CC
    SHELL --> QG
    QG -- "QMP, serial" --> QE
    QG -- "GDB/MI" --> GD
    GD -- "remote protocol" --> QE
    SHELL --> GITP --> GT
    SHELL --> TC
    SHELL --> PERS
```

**A. Application core.** `cmd/pyxforge` shows a start-up screen (`internal/ui/splash`) while
tools are located and the workbench is built behind it, then opens the workbench, or runs a CLI
command from `internal/cli`. Commands
live in one registry (`internal/command`), shared by the palette, menus and key bindings.
`internal/proc` makes child processes end with PyxForge: a Windows job object, `Pdeathsig` on
Linux.

**B. Desktop UI.** `internal/ui/shell` assembles the window: a menu bar, a ribbon, a left
sidebar, editor groups, a right sidebar and a bottom dock that hold movable panels, a status
bar, the palette, Settings and notifications. Colours come from design tokens in
`internal/ui/theme`, so widgets restyle when the theme changes; `internal/ui/kit` holds the
components (buttons, switches, setting rows, the floating glass material) every screen shares.

**C. Editor.** `internal/textbuf` holds each document (lines of runes, grouped undo, atomic save
that keeps line endings, BOM and encoding). `internal/syntax` reduces Chroma tokens to a small
set of kinds. `internal/ui/codeedit` draws and edits them. `internal/lsp` speaks LSP 3.17 to one
server per language and project root, negotiating UTF-32 positions and falling back to UTF-16.
There is no Lua and no plugin system; Tree-sitter was evaluated and deferred.

**D. Terminal.** `internal/pty` runs a program on ConPTY (Windows) or a Unix pty, reports its
exit status, and drains its last output before closing. `internal/vt` emulates an xterm screen
with history. `internal/term` joins the two, and `internal/ui/termview` draws the screen and
encodes keys, pastes and mouse input. New sessions start the user's shell (`%COMSPEC%` or
`$SHELL`) in the workspace folder.

**E. Toolchain.** `internal/toolchain` looks for each tool in a fixed order: a path chosen in
Doctor, a copy bundled with PyxForge, a toolchain PyxForge installed, `PATH`, then the tool's
usual install folders. `internal/managed` installs pinned, SHA-256-checked toolchains on Windows
when asked, and the setup wizard runs other tools' own installers in a terminal when you click
Install. Nothing is downloaded on start-up.

| Dependency | How it is provided |
|---|---|
| Go 1.27.4+, a C compiler for cgo | Build-time only |
| Git | Bundled (MinGit) in the Windows installer, otherwise from the system |
| GCC, GDB, NASM, binutils | System, or managed toolchains on Windows |
| Python, a JDK, Go | System, or managed toolchains on Windows (for Run Current File) |
| QEMU | System; on Windows, its official installer, run with approval |
| Language servers | Installed by you, or from the setup wizard (optional) |

**F. Configuration and persistence.** Projects are described by `pyxforge.toml`
(`internal/config`): build profiles, `[qemu]` and `[gdb]`. Per-workspace layout, open files and
breakpoints are kept in the user config folder (`internal/workspace`). Theme and preferences use
Fyne's preferences store. Tool paths chosen in Doctor go to `tools.json`. Nothing is written into
a project except what its build tools write.

**G. Graph and notes.** `internal/graph` builds the project graph from includes, imports,
links and linker scripts, with symbols from `internal/outline`'s static scanner;
`internal/ui/graphview` lays it out and draws it. `internal/notes` resolves Forge Notes' links
and backlinks, and `internal/ui/mdview` renders Markdown.

**H. Packaging.** `tools/winpkg` builds the Windows installer (Inno Setup) and portable zip. Each
program is built twice and must be byte-identical, and an SPDX SBOM is written.
`tools/linuxpkg` builds the `.deb`, a portable tarball and an AppImage.
`.github/workflows/release-windows.yml` attests build provenance. Details are in
[`docs/INSTALL.md`](docs/INSTALL.md).

## Engineering principles and architectural foundations

These are the ideas the design rests on, with the primary sources behind them. They are design
rationale, not separate features.

- **Go.** A compiled language with a small runtime, a standard library that covers processes and
  files on every platform, and goroutines. PyxForge reads many child processes' output
  (servers, shells, QEMU, GDB) without blocking the UI. The cost is cgo: Fyne's OpenGL driver
  needs a C compiler, so each platform builds on that platform.
  [Go documentation](https://go.dev/doc/), [cgo](https://pkg.go.dev/cmd/cgo)
- **Fyne.** A Go toolkit that draws its own widgets with OpenGL instead of wrapping native
  controls. Rendering is identical across platforms, and PyxForge can run its own design tokens.
  The known gap is that Fyne exposes no accessibility API, so screen readers cannot read the UI;
  PyxForge keeps every action reachable by keyboard and by the CLI.
  [Fyne documentation](https://docs.fyne.io/), [repository](https://github.com/fyne-io/fyne)
- **Language Server Protocol.** Editor intelligence comes from per-language servers over
  JSON-RPC, so PyxForge implements one client rather than per-language analysis.
  [LSP 3.17 specification](https://microsoft.github.io/language-server-protocol/specifications/lsp/3.17/specification/)
- **Pseudo-terminals.** Windows' ConPTY (Windows 10 1809+) and the Unix pty give programs a real
  terminal, so shells, compilers and full-screen tools behave as they do in a terminal app. The
  emulator follows xterm's control sequences.
  [Windows pseudoconsole](https://learn.microsoft.com/en-us/windows/console/creating-a-pseudoconsole-session),
  [xterm control sequences](https://invisible-island.net/xterm/ctlseqs/ctlseqs.html)
- **Offline-first and local data.** Projects, settings and history stay on the machine, and the
  app is fully usable without a network, in the spirit of local-first software.
  [Ink & Switch, *Local-first software*](https://www.inkandswitch.com/local-first/)
- **Reproducible, verifiable distribution.** Byte-identical rebuilds, SHA-256 sums, SPDX SBOMs
  and provenance attestations let users check what they install.
  [Reproducible Builds](https://reproducible-builds.org/), [SPDX](https://spdx.dev/)
- **History: Neovim, Lua and Tree-sitter.** Early 3.0 builds drove Neovim over its UI protocol,
  configured in Lua. That was replaced by PyxForge's own editor (D16); Tree-sitter was evaluated
  and is deferred.
  [Neovim UI protocol](https://neovim.io/doc/user/ui.html), [Lua](https://www.lua.org/manual/),
  [Tree-sitter](https://tree-sitter.github.io/tree-sitter/)

## Technology stack

| Category | Technology | Notes |
|---|---|---|
| Language | ![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white) | `go 1.27.4` in `go.mod` |
| Desktop GUI | Fyne v2.8.2 | OpenGL rendering through cgo |
| Syntax highlighting | Chroma v2 (MIT) | Lexers compiled into the binary |
| Terminal | ConPTY (`golang.org/x/sys/windows`), `creack/pty` (Unix), own xterm emulator | `go-runewidth` for wide characters |
| Configuration | TOML (`BurntSushi/toml`) | `pyxforge.toml` |
| File watching | `fsnotify` | Explorer follows the disk |
| Disassembly | `golang.org/x/arch` | x86 decoding in the inspector |
| Version control | Git (external; MinGit bundled on Windows) | Run with argument lists |
| CI/CD | ![GitHub Actions](https://img.shields.io/badge/GitHub%20Actions-2088FF?logo=githubactions&logoColor=white) | `ci.yml` (Windows, Ubuntu, macOS compile, govulncheck), `fuzz.yml`, `dependencies.yml`, `release-windows.yml` |
| Packaging | Inno Setup, `.deb`, AppImage, SPDX SBOM | `tools/winpkg`, `tools/linuxpkg` |
| Fonts and icons | Inter, Geist, JetBrains Mono (OFL), Lucide icons | Bundled |
| Platforms | Windows 11 x64, Ubuntu 24.04 x64 | macOS compile-checked only |

- **Core dependencies** (compiled in): Fyne, Chroma, `x/sys`, `x/arch`, `x/crypto`, `x/image`,
  TOML, `fsnotify`, `go-runewidth`, `creack/pty`, `oksvg`/`rasterx`.
- **Optional integrations** (found at run time): language servers, Git, QEMU, GDB, compilers.
- **Development tools:** staticcheck, govulncheck, `tools/forbidcheck`, `tools/snapshot` (UI renders).

## Themes and appearance

| Smoked Kraft, glass over a desktop picture | Catppuccin Mocha with the low-poly background |
|---|---|
| ![The workbench in Smoked Kraft: neutral frosted glass over a desktop picture, boot.asm with its outline, the terminal's command blocks and the right sidebar](assets/screenshots/glass-smoked-kraft-wallpaper.png) | ![The same workbench in Catppuccin Mocha over the neutral low-poly facets](assets/screenshots/glass-catppuccin-mocha-facets.png) |
| **Ink & Paper, glass over a desktop picture** | **Settings: themes and accents** |
| ![The workbench in the light Ink & Paper theme, neutral frosted glass over a desktop picture](assets/screenshots/glass-ink-paper-wallpaper.png) | ![Settings, Appearance: the theme cards grouped by family](assets/screenshots/settings-appearance.png) |

The desktop picture in these is a stand-in drawn by `tools/snapshot`: renders never show the
machine's own.

- **Glass** ([D26](docs/ARCHITECTURE_DECISIONS.md)). The dock, header and tab rows are neutral
  frosted glass: your desktop shows through them in light and dark only, blurred, never in
  colour, so the theme stays as it is. The sidebars are inset glass cards, and floating surfaces
  (menus, the palette, Settings, dialogs) blur the workspace under them. Code, the terminal and
  dense lists sit on a near-solid plate. Flat makes everything opaque.
- **24 themes.** PyxForge's own (Smoked Kraft, the dark default; Ink & Paper, the light one;
  Verdigris Forge; Monochrome), Pure Black, High Contrast Dark and Light, and 17 community
  palettes (Catppuccin, Rosé Pine, Tokyo Night, Kanagawa, Gruvbox Material, Everforest, Nord,
  Oxocarbon, Carbonfox), each with its terminal colours. **System** follows the operating system.
- **Accents.** Each theme's own by default, or Crimson, Amber, Graphite, Copper, Azure, Teal,
  Violet, Moss or a colour of your own, fitted to each theme so it keeps its contrast.
- **Contrast is tested, not hoped for.** CI checks body text at 4.5:1 and secondary text at 3:1
  on every surface in every theme and accent, over the glass whatever is behind it.
- **Optional low-poly background** (off by default): soft facets in the theme's own colour,
  lighter and darker, or a picture of your own in light and dark only.
- **Type.** Inter for the interface, JetBrains Mono for code and the terminal, Geist for titles;
  any font dropped into PyxForge's `fonts` folder can be chosen instead.

| Smoked Kraft + Crimson | Ink & Paper + Crimson |
|---|---|
| ![Smoked Kraft](assets/screenshots/theme-smoked-kraft-crimson.png) | ![Ink & Paper](assets/screenshots/theme-ink-paper-crimson.png) |
| **Verdigris Forge + Crimson** | **Smoked Kraft + Amber** |
| ![Verdigris Forge](assets/screenshots/theme-verdigris-forge-crimson.png) | ![Smoked Kraft with the Amber accent](assets/screenshots/theme-smoked-kraft-amber.png) |
| **Monochrome + Crimson** | **Monochrome + Amber** |
| ![Monochrome with Crimson](assets/screenshots/theme-monochrome-crimson.png) | ![Monochrome with Amber](assets/screenshots/theme-monochrome-amber.png) |

## Part of the PyxisOS ecosystem

PyxForge is one of three related, independently developed projects by the same maintainer:

```mermaid
flowchart LR
    P["PyxisOS<br/>operating system and<br/>systems infrastructure"]
    F["PyxForge<br/>native development<br/>environment"]
    A["Aegis<br/>hypervisor and hardware<br/>virtualization research"]
    F -- "builds, boots and debugs<br/>(verified with PyxisOS v7)" --> P
    A -. "virtualization layer<br/>being built for" .-> P
```

- [**PyxisOS**](https://github.com/obstinix/PyxisOS) is an experimental AI-oriented operating
  system for x86-64 hardware, covering the OS and systems-infrastructure layer.
- **PyxForge** covers the developer-tooling layer: a general environment for C, C++, Rust, Go,
  assembly and other projects.
- [**Aegis**](https://github.com/obstinix/Aegis) is a staged x86-64 hypervisor research project,
  described by its README as the virtualization layer being built for PyxisOS.

PyxForge is **not** the operating system. It does not need PyxisOS to run, and it is not made
only for it. There is no PyxisOS-specific integration in the code. What has been verified is
using PyxForge as the development environment for PyxisOS v7: its Makefile run as a build
profile, the kernel booted in QEMU, and GDB stopping at `kernel_main`, on Windows and Ubuntu. See
[`docs/cross-project/pyxisos-integration.md`](docs/cross-project/pyxisos-integration.md).

## Screenshots

Images are the real application, rendered offscreen by Fyne's software renderer at 1440×900
(`tools/snapshot` and the same code path), not mock-ups. The themes above and the terminal below
are the current build; the debugging and build images are from the 3.0 workbench, because a
render cannot run QEMU and GDB.

| The terminal: command blocks, exit chips and the session pills | Debugging a boot sector in QEMU with GDB (3.0) |
|---|---|
| ![The Terminal panel: commands as blocks with exit chips, and the session rail's pills](assets/screenshots/terminal.png) | ![Paused at 0x7c01 under GDB: registers, the QEMU panel and the editor's breakpoint mark](assets/screenshots/debug-qemu-gdb.png) |
| **A build with streamed output (3.0)** | **Settings › Machine** |
| ![The Build panel after nasm assembled boot.asm](assets/screenshots/build-panel.png) | ![Settings, Machine: this project's machine with Set Up Machine…, and QEMU's accelerator and window for every project](assets/screenshots/settings-machine.png) |

## Installation

### Prebuilt builds

Pre-releases are on the [Releases page](https://github.com/obstinix/PyxForge/releases): a Windows
installer, a portable zip and standalone executables. They are not code-signed, so SmartScreen may
warn. As noted under [Development status](#development-status), the published builds predate
the native editor and terminal. Verify a download against the release's `SHA256SUMS.txt`:

```powershell
Get-FileHash .\PyxForge-Setup-<version>.exe -Algorithm SHA256
```

### Build from source

You need **Go 1.27.4 or newer** and a **C compiler** for cgo (Fyne draws with OpenGL). The desktop
app also needs an OpenGL 2.1 driver.

**Windows (PowerShell),** with a MinGW-w64 GCC or LLVM-MinGW on `PATH`:

```powershell
git clone https://github.com/obstinix/PyxForge.git
cd PyxForge
go build -o pyxforge.exe ./cmd/pyxforge
.\pyxforge.exe doctor
```

**Ubuntu / Debian:**

```sh
sudo apt-get install gcc libgl1-mesa-dev libx11-dev xorg-dev libwayland-dev libxkbcommon-dev
git clone https://github.com/obstinix/PyxForge.git
cd PyxForge
go build -o pyxforge ./cmd/pyxforge
./pyxforge doctor
```

Optional tools enable their own features: NASM or GCC and Clang to build, QEMU to run, GDB to
debug, Git for the Git tab, and language servers for completion. `pyxforge doctor --commands`
prints install commands for whatever is missing, for you to review and run.

**Troubleshooting:** the window does not open when there is no OpenGL 2.1 driver; install the GPU
vendor's driver, or Mesa on Linux. A tool installed off `PATH` can be chosen in **Tools:
Doctor…**. More is in [`docs/INSTALL.md`](docs/INSTALL.md).

## Quick start

The repository ships a 512-byte boot sector in [`examples/boot-sector`](examples/boot-sector).
It needs NASM and QEMU:

```sh
cd examples/boot-sector
pyxforge build                 # nasm -f bin ... -> build/boot.bin
pyxforge inspect build/boot.bin
pyxforge run                   # boots it; the serial console prints "PyxForge boot sector OK"
pyxforge .                     # or open it in the desktop app
```

In the app:

| Key | Action |
|---|---|
| `Ctrl+Shift+P` | Command palette (every action) |
| `Ctrl+P` | Go to File |
| `Ctrl+Shift+B` | Build |
| `Ctrl+Shift+D` | Debug in QEMU |
| `Ctrl+Shift+F9` | Run Current File |
| `F9` / `F12` / `F2` | Breakpoint / go to definition / rename |
| ``Ctrl+Shift+` `` | New terminal |

All key bindings are listed in [`docs/architecture/KEYMAP.md`](docs/architecture/KEYMAP.md),
and Settings › Hotkeys changes them. On the first start, the setup wizard asks what you build,
shows which tools are already here and installs the missing ones; Help › Setup Wizard… brings it
back.

## Project structure

```text
cmd/pyxforge/          entry point: desktop app and CLI
internal/
  ui/                  Fyne UI: shell (workbench), codeedit (editor), termview (terminal),
                       explorer, commandpalette, notifications, graphview, mdview, hexview,
                       kit and theme (design system), ambience, splash, brand, icons
  textbuf/ syntax/ lsp/            editor model, highlighting, language-server client
  graph/ notes/ outline/           project graph, Forge Notes, symbol scanner
  pty/ vt/ term/                   pseudo-terminal, terminal emulator, sessions
  build/ config/ runfile/          build profiles, pyxforge.toml, Run Current File
  qemu/ gdb/ inspect/ listing/ snapshot/   machines, debugger, binary inspection
  git/ askpass/                    Git operations and credential prompts
  toolchain/ managed/ update/      tool detection, managed toolchains, update check
  workspace/ proc/ trash/ ...      persistence, process supervision, recycle bin
tools/                 snapshot renders, winpkg, linuxpkg, release, forbidcheck, ...
packaging/             Windows installer script, Linux desktop entry
examples/boot-sector/  NASM boot sector with a pyxforge.toml
docs/                  decisions, state, features, install guide, design system, archive
assets/                README logo and screenshots
```

The 2.x implementation (Tauri, VS Code extension, Rust core) is no longer in the tree. It is in
git history up to commit `fd193a2` and documented in [`docs/archive/2.x`](docs/archive/2.x/README.md).

## Roadmap

**Recently finished**
- Graph symbol nodes and linker-script links (Phase 12), changeable hotkeys (13), Settings ›
  Machine and Source Control (14), launch under 1.5 s (15), the whole suite in CI with the
  network cut (16); the ribbon, sidebars, menus and setup wizard after the owner's review.

**Current development**
- The first release built from the native architecture: CI green, a standalone Windows build and
  archive verified on a clean machine, and MSIX packaging for the Microsoft Store.

**Short term**
- Testing the configured language servers beyond clangd against the editor.
- QEMU's process ID and uptime in the status bar.
- Installers tried on clean machines, and Linux packages tested beyond Ubuntu.

**Long-term research (exploratory)**
- macOS support, once the app and integration tests have run there.
- Code signing, which needs a certificate.
- Screen-reader accessibility, which depends on Fyne gaining an accessibility API.

**Not planned:** AI agents or coding assistants.

The detailed, evidence-based roadmap is [`docs/ROADMAP.md`](docs/ROADMAP.md), and decisions are
recorded in [`docs/ARCHITECTURE_DECISIONS.md`](docs/ARCHITECTURE_DECISIONS.md).

## Contributing

1. Fork the repository and create a branch for your change.
2. Enable the shared hook: `git config core.hooksPath .githooks`.
3. Make the change. Pull requests that touch process lifecycle (builds, QEMU, GDB, terminals)
   should include a test against the real program.
4. Run the checks CI runs: `gofmt -l .`, `go vet ./...`, `staticcheck ./...`,
   `go test -race ./...` and `go run ./tools/forbidcheck`.
5. Open a pull request against `main`.

The rules (no web technology, offline first, no fake data, no committed secrets) are in
[`CONTRIBUTING.md`](CONTRIBUTING.md). For bugs and feature requests, use
[issues](https://github.com/obstinix/PyxForge/issues). For a security problem, please do not open
a public issue; contact the maintainer through their [GitHub profile](https://github.com/obstinix)
first. There is no `SECURITY.md` yet.

## Contributors

- [**@obstinix**](https://github.com/obstinix): creator and maintainer.
- [**@t7-rehan**](https://github.com/t7-rehan): contributor.
- One further account on the contributors page, `antigravity-google-bot`, is an automated account.

See the [contributors graph](https://github.com/obstinix/PyxForge/graphs/contributors),
[issues](https://github.com/obstinix/PyxForge/issues) and
[pull requests](https://github.com/obstinix/PyxForge/pulls). Discussions are not enabled.

## License and code of conduct

PyxForge is licensed under the **[Apache License 2.0](LICENSE)**. You may use, modify and
redistribute it, including commercially, provided that you:

- include the license;
- keep the existing notices;
- state significant changes to files you modify.

The license also grants a patent license from contributors, which ends for anyone who brings
patent litigation over the work. It gives no trademark rights and comes without warranty. The
`LICENSE` file is the standard text without a separate copyright line. Third-party components
keep their own licenses, listed in `THIRD-PARTY-NOTICES.txt` in each Windows release.

There is no `CODE_OF_CONDUCT.md` yet. Until one is adopted, contributors are expected to be
respectful and constructive. A standard such as the Contributor Covenant is a likely candidate.

## Acknowledgements

- [Fyne](https://github.com/fyne-io/fyne), the GUI toolkit PyxForge is built on.
- [Chroma](https://github.com/alecthomas/chroma), whose lexers descend from [Pygments](https://pygments.org/).
- [creack/pty](https://github.com/creack/pty), and Microsoft's ConPTY.
- [Inter](https://github.com/rsms/inter), [Geist](https://github.com/vercel/geist-font) and
  [JetBrains Mono](https://github.com/JetBrains/JetBrainsMono) fonts (SIL OFL), and
  [Lucide](https://github.com/lucide-icons/lucide) icons.
- The community themes' palettes: Catppuccin, Rosé Pine, Tokyo Night, Kanagawa, Gruvbox
  Material, Everforest, Nord, Oxocarbon and Nightfox (see [`docs/THIRD_PARTY.md`](docs/THIRD_PARTY.md)).
- QEMU, GDB, NASM, Git and the language-server authors whose tools PyxForge drives.

## References

- Go: <https://go.dev/doc/> · cgo: <https://pkg.go.dev/cmd/cgo>
- Fyne: <https://docs.fyne.io/> · <https://github.com/fyne-io/fyne>
- Language Server Protocol 3.17: <https://microsoft.github.io/language-server-protocol/specifications/lsp/3.17/specification/>
- Windows pseudoconsole (ConPTY): <https://learn.microsoft.com/en-us/windows/console/creating-a-pseudoconsole-session>
- xterm control sequences: <https://invisible-island.net/xterm/ctlseqs/ctlseqs.html>
- QEMU Machine Protocol: <https://www.qemu.org/docs/master/interop/qmp-spec.html>
- GDB/MI: <https://sourceware.org/gdb/current/onlinedocs/gdb.html/GDB_002fMI.html>
- Local-first software (Ink & Switch): <https://www.inkandswitch.com/local-first/>
- Reproducible Builds: <https://reproducible-builds.org/> · SPDX: <https://spdx.dev/>
- WCAG 2.1 contrast: <https://www.w3.org/TR/WCAG21/#contrast-minimum>
- Historical: Neovim UI protocol <https://neovim.io/doc/user/ui.html> · Lua <https://www.lua.org/manual/> · Tree-sitter <https://tree-sitter.github.io/tree-sitter/>

<p align="center"><sub>Built by <a href="https://github.com/obstinix">@obstinix</a> · no telemetry · works offline</sub></p>
