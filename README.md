<p align="center">
  <img src="assets/branding/pyxforge-logo.gif" alt="PyxForge: the forge mark (an anvil, the piece being worked and a spark) and the name, drawn by the app's own start-up animation" width="420">
</p>

<h3 align="center">A native development environment for systems work</h3>

<p align="center">
  Edit, build, boot in QEMU and debug with GDB, in one window.<br>
  One Go program. No web technology, no account, no telemetry. Works offline.
</p>

<p align="center">
  <a href="https://github.com/obstinix/PyxForge/releases"><img src="https://img.shields.io/github/v/release/obstinix/PyxForge?include_prereleases&label=release" alt="Latest release"></a>
  <img src="https://img.shields.io/badge/status-beta-orange" alt="Status: Beta">
  <a href="https://github.com/obstinix/PyxForge/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/obstinix/PyxForge/ci.yml?branch=main&label=CI" alt="CI"></a>
  <img src="https://img.shields.io/badge/platforms-Windows%20%7C%20Linux-444444" alt="Windows and Linux">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/obstinix/PyxForge" alt="License: Apache-2.0"></a>
</p>

<p align="center">
  <img src="assets/screenshots/workbench.png" alt="The PyxForge workbench: a NASM boot sector in the editor, its outline, the terminal's command blocks and the right sidebar, on neutral frosted glass" width="900">
</p>

> [!IMPORTANT]
> **PyxForge 3.1 is in Beta.** It is used for real work, and it is tested on every change, but it
> is not yet a stable release: expect rough edges, and please [report them](https://github.com/obstinix/PyxForge/issues).
> The Windows programs are not code-signed yet, so Windows SmartScreen warns the first time you
> run them (see [Installing](#installing)).

## Contents

1. [Why PyxForge](#why-pyxforge)
2. [What it does](#what-it-does)
3. [A look around](#a-look-around)
4. [Themes](#themes)
5. [Installing](#installing)
6. [Getting started](#getting-started)
7. [System requirements](#system-requirements)
8. [How it is built](#how-it-is-built)
9. [Building from source](#building-from-source)
10. [Troubleshooting](#troubleshooting)
11. [Known limitations of the Beta](#known-limitations-of-the-beta)
12. [Roadmap](#roadmap)
13. [Contributing, conduct and security](#contributing-conduct-and-security)
14. [License](#license)
15. [Acknowledgements and references](#acknowledgements-and-references)

## Why PyxForge

Low-level work is a loop: change a line, build, boot the machine, stop at the instruction that
misbehaved, read the registers and the bytes, change the line again. Usually that loop crosses
five programs: an editor, a terminal, QEMU, GDB and a hex or ELF viewer, each with its own window
and configuration. PyxForge puts the whole loop in one window, around one small project file,
`pyxforge.toml`.

- **One loop, one window.** Build profiles, QEMU, a GDB debugger and the views that matter at a
  breakpoint (registers with decoded flags, memory, disassembly, the call stack, the boot sector's
  layout) work together. A failed build lands in Problems; a `file:line` in the terminal opens
  the editor there.
- **More than an OS tool.** The same editor, terminal, Git client and Run Current File work for
  C, C++, Rust, Go, Python, JavaScript, TypeScript, Java and more.
- **Native and quiet.** A single program written in Go with the Fyne toolkit: no Electron, no
  browser engine, no plug-in runtime. It starts in about 1.2 seconds.
- **Offline and private.** No account and no telemetry. Nothing uses the network unless you ask
  (an update check, a toolchain download, a Git fetch). See the [privacy policy](PRIVACY.md).
- **Honest about what it knows.** Every feature claim in [`docs/FEATURES.md`](docs/FEATURES.md)
  names the automated test that proves it, on each platform.

## What it does

### Edit

- PyxForge's own code editor: tabs, up to three groups side by side, find and replace, go to
  line, folding, comment toggling, bracket matching and auto-indent.
- Syntax highlighting for every common language, and **language servers** for completion,
  hover, go to definition, find references, symbols, rename and formatting (`clangd`, `gopls` and
  `rust-analyzer` are tested in CI; Python, TypeScript and others are configured).
- Files keep their encoding (UTF-8, UTF-16) and every line its ending; binary files open read-only, and a
  file changed on disk under unsaved edits asks before anything is lost.
- **Forge Notes**: Markdown notes kept in the project, linked to files, lines and symbols
  (`[[boot.asm]]`, `[[main.c:42]]`), with backlinks and a live preview.

### Run and debug

- **Build profiles** from `pyxforge.toml`, with streamed output and errors from GCC, Clang, Cargo
  and SARIF gathered in Problems.
- **Run Current File** and **Debug Current File** for C, C++, Go, Rust, Python, JavaScript,
  TypeScript, Java and NASM boot sectors, with breakpoints set by F9 or a click in the gutter. For C,
  C++ and Rust, the call stack, arguments and variables show beside the code at every stop.
- **Run and Debug in QEMU**: boot a boot sector or a kernel, stop at a breakpoint, and read the
  registers with decoded flags, memory, real-mode disassembly, the call stack and the boot-sector
  map; save and restore machine snapshots. **Set Up Machine…** writes the configuration for you.
- **Binary inspection**: boot-sector checks, a paged hex view, x86 disassembly, ELF headers,
  sections and symbols, also from the command line (`pyxforge inspect`).

### Terminal

- PyxForge's own terminal emulator (xterm, 256 and 24-bit colour, mouse, bracketed paste) on
  Windows' ConPTY or a Unix pseudo-terminal.
- **Command blocks**: each command with its exit status and how long it took, with Copy, Rerun and
  Send to Problems (PowerShell, bash, zsh and fish).
- Sessions in a rail, two side by side, WSL and Git Bash profiles, and QEMU's serial port and
  GDB's console as sessions you can type into.

### Git

- Status, side-by-side diffs, staging, commits, branches, stash, merge and rebase with conflict
  handling, worktrees, fetch, pull and push, with password and passphrase prompts in the window.
- Your name, email and first branch in **Settings › Source Control**, kept in Git's own settings;
  optional fetching in the background.

### See the project

- A **project graph** from the includes and imports your sources actually state, and the notes
  that link them: filter it, colour it by folder or extension, and switch on **symbols** to see
  which function lives where and which file calls it. Linker scripts show how the image is put
  together.

### Workbench

- A **ribbon** that opens any panel; panels you can move between the left sidebar, the right
  sidebar and the bottom dock, and save as named layouts. A new workspace opens with the editor
  alone; panels come when you ask for them.
- The **command palette** (`Ctrl+Shift+P`) reaches every command, panel, theme and setting.
  Keys can be changed in **Settings › Hotkeys** (the editor's own, such as F9, stay).
- **Settings** with search: General, Editor, Appearance, Terminal, Hotkeys, Files & Explorer,
  Machine, Source Control, Toolchains, Trusted Folders.
- **Workspace trust**: a project's builds, machine, Git hooks and the language servers that can run
  its code start only after you trust its folder.

### Set up

- A **setup wizard** on the first start: say what you build, see which tools are already here,
  and install the missing ones. On Windows, PyxForge installs GCC, GDB, NASM, binutils, Git,
  Python, a JDK and Go itself, each pinned to a version and checked against its publisher's
  SHA-256; other tools are installed by their own installer (winget, npm, `go install`, rustup,
  cargo, pip, apt-get) in a terminal you can watch.
- **Doctor** shows every tool, its version and where it was found, and lets you point at another
  copy.

## A look around

| The Welcome page | The terminal: command blocks, QEMU's serial port, the session rail |
|---|---|
| ![The Welcome page: the PyxForge mark with a Beta label, six actions as cards, next steps and recent projects](assets/screenshots/welcome.png) | ![The terminal with command blocks showing exit status and duration, QEMU's serial output and the session rail](assets/screenshots/terminal.png) |
| **The project graph, with symbols** | **Settings › Machine** |
| ![The project graph of PyxForge's own repository with symbol nodes](assets/screenshots/graph.png) | ![Settings, Machine: this project's machine, and QEMU's accelerator and window for every project](assets/screenshots/settings-machine.png) |

Debugging a C program: the call stack, and the arguments and locals of the call you choose.

![A C program stopped at a breakpoint: the call stack, the debugger's controls and the variables of the current function, a structure opened and a changed value marked](assets/screenshots/debugger.png)

These are the real application, drawn by its own code through Fyne's software renderer at
1440×900 (`go run ./tools/snapshot`); the desktop picture behind the glass is a stand-in, never
your own.

## Themes

24 themes, each with its own terminal colours, and **System**, which follows Windows or your Linux
desktop between light and dark. Every text and accent colour is checked for contrast in CI
(WCAG: 4.5:1 for body text) in every theme, including over the glass.

![All 24 themes: the same workbench in each, from Smoked Kraft to Carbonfox](assets/screenshots/themes.png)

<details>
<summary>The same workbench, theme by theme (animated)</summary>

![The workbench stepping through all 24 themes, each named at the bottom](assets/screenshots/themes.gif)

</details>

| Family | Themes |
|---|---|
| PyxForge | Smoked Kraft (dark, the default), Ink & Paper (light), Verdigris Forge, Monochrome |
| Contrast | Pure Black, High Contrast Dark, High Contrast Light |
| Community | Catppuccin Mocha, Macchiato, Frappé and Latte; Rosé Pine, Moon and Dawn; Tokyo Night and Storm; Kanagawa Wave, Dragon and Lotus; Gruvbox Material; Everforest; Nord; Oxocarbon; Carbonfox |

- **Glass or Flat.** By default the sidebars, dock and menus are neutral frosted glass: your
  desktop shows through, blurred and never tinted, so the theme stays as it is. Code, the
  terminal and dense lists sit on a near-solid plate. Flat makes everything opaque.
- **Accents.** Each theme's own, or Crimson, Amber, Graphite, Copper, Azure, Teal, Violet, Moss, or
  a colour of your own, fitted to each theme so it keeps its contrast.
- **Type.** Inter for the interface, JetBrains Mono for code and the terminal, Geist for titles;
  any font you add can be chosen instead.
- **Reduce Motion** stills everything that moves.

## Installing

**[Download the PyxForge Beta](https://github.com/obstinix/PyxForge/releases/download/v3.1.0-beta.2/PyxForge-Beta-Windows-x64.exe)**
(3.1.0 Beta 2, Windows 10 or 11, 64-bit), or pick a file on the
[release page](https://github.com/obstinix/PyxForge/releases).

### Windows (x64)

| Download | What it is |
|---|---|
| `PyxForge-Beta-Windows-x64.exe` | **The installer.** Installs for your user only, needs no administrator rights, adds PyxForge to the Start menu and Settings › Apps for uninstalling. |
| `PyxForge-Beta-Windows-x64-Portable.zip` | **No installation.** Unzip anywhere and run `PyxForge.exe`; delete the folder to remove it. |
| `PyxForge-Beta-Windows-x64.spdx.json` | The software bill of materials: what the installer and the archive contain and what built them. |
| `SHA256SUMS.txt` | The SHA-256 of each file. |

1. Check the download against `SHA256SUMS.txt`:
   ```powershell
   Get-FileHash .\PyxForge-Beta-Windows-x64.exe -Algorithm SHA256
   ```
2. Run it. The programs are not code-signed yet, so Windows may show *Windows protected your
   PC*: choose **More info › Run anyway** once the SHA-256 has matched.
3. Start PyxForge from the Start menu. The setup wizard offers the compilers and tools for what
   you build; skip it and everything else still works.

The installer and the archive include Git (MinGit) and everything PyxForge needs to start; no
runtime or DLL has to be installed first. Compilers, QEMU, GDB and language servers are found on
your computer, or installed by the setup wizard. The installer and the archive also carry signed build
provenance: `gh attestation verify PyxForge-Beta-Windows-x64.exe --repo obstinix/PyxForge`.

**Upgrading** from an earlier build: run the new installer; your settings, projects and installed
toolchains are kept. A portable copy is replaced by unzipping the new one. **Uninstalling:**
Settings › Apps › PyxForge › Uninstall; your projects are never touched.

### Linux (x64)

A `.deb` for Ubuntu and Debian, an AppImage and a portable archive are built and tested in CI on
Ubuntu 24.04. Until they are attached to a release, [build from source](#building-from-source).

More, including uninstalling, where PyxForge keeps its files and the command-line install of
toolchains, is in [`docs/INSTALL.md`](docs/INSTALL.md).

## Getting started

1. **Start PyxForge.** The setup wizard opens on the first start: choose what you build, see which
   tools are here, install what is missing (or skip it; everything else works).
2. **Open a folder**, or **New Project** on the Welcome page: an empty folder, a boot sector that
   builds and boots in QEMU, or a C program, each with a `pyxforge.toml` that works as it is.
3. **Build** with `Ctrl+Shift+B`; problems open in Problems and in the editor.
4. **Run** the file you are in with `Ctrl+Shift+F9`, or the whole machine with **Run › Run in QEMU**.
5. **Debug**: set a breakpoint with `F9`, then `Ctrl+Shift+D` (Debug in QEMU). The registers,
   memory and disassembly views open in the right sidebar when the machine stops.

The repository's [`examples/boot-sector`](examples/boot-sector) is a 512-byte boot sector to try
it with (it needs NASM and QEMU, which the setup wizard installs):

```sh
pyxforge build                    # nasm -f bin ... -> build/boot.bin
pyxforge inspect build/boot.bin   # sections, the boot signature, disassembly
pyxforge run                      # boots it; the serial console prints "PyxForge boot sector OK"
```

A minimal `pyxforge.toml`:

```toml
[project]
name = "boot"

[profiles.boot]
tool = "nasm"
args = ["-f", "bin", "boot.asm", "-o", "boot.bin"]

[qemu]
boot_image = "boot.bin"                  # QEMU, the machine and its memory have defaults
```

Every key is documented in [`docs/reference/pyxforge-toml.md`](docs/reference/pyxforge-toml.md).

| Key | Action |
|---|---|
| `Ctrl+Shift+P` | Command palette: every action |
| `Ctrl+P` | Go to file |
| `Ctrl+Shift+B` | Build |
| `Ctrl+Shift+F9` | Run current file |
| `Ctrl+Shift+D` | Debug in QEMU |
| `F9` / `F12` / `F2` | Breakpoint / go to definition / rename |
| ``Ctrl+` `` | Show or hide the terminal |
| `Ctrl+Shift+,` | Settings |

All keys, and why they are what they are: [`docs/architecture/KEYMAP.md`](docs/architecture/KEYMAP.md).

## System requirements

| | Windows | Linux |
|---|---|---|
| Status | **Supported**, tested in CI on every change | **Supported**, tested in CI on every change (Ubuntu 24.04) |
| Version | Windows 10 version 1809 or newer, Windows 11; x64 | x64 with X11 or Wayland |
| Graphics | OpenGL 2.1 (any current GPU driver) | OpenGL 2.1 (Mesa or the GPU vendor's driver) |
| Disk | About 165 MB installed, with Git | The program and your tools |
| Optional tools | NASM, GCC or Clang, QEMU, GDB, language servers; the setup wizard installs most of them | The same, from your package manager |

macOS is compiled in CI but has not been run, so it is **not supported** yet.

## How it is built

PyxForge is one Go program that is both the desktop app and a command-line tool. The interface
never talks to a tool directly: it calls application packages, and those own the child processes,
which end when PyxForge does, even after a forced exit.

```mermaid
flowchart TB
    User([You])
    subgraph APP["PyxForge: one Go program"]
        direction TB
        CLI["cmd/pyxforge, internal/cli<br/>desktop app and command line"]
        subgraph UI["Interface (internal/ui, Fyne)"]
            SHELL["shell: workbench, panels, settings"]
            KIT["kit, theme: components, design tokens, glass"]
        end
        subgraph ED["Editor"]
            CODE["codeedit, textbuf, syntax"]
            LSPC["lsp: language-server client"]
        end
        subgraph TERM["Terminal"]
            TV["termview, vt: emulator"]
            PTY["pty: ConPTY or Unix pty"]
        end
        subgraph TOOLS["Build, machine, Git, graph"]
            BLD["build, config: pyxforge.toml"]
            QG["qemu, gdb, inspect"]
            GITP["git"]
            GR["graph, notes, outline"]
        end
        TC["toolchain, managed: Doctor, installs"]
    end
    subgraph EXT["Programs on your computer"]
        LS[["language servers"]]
        SH[["shells"]]
        CC[["nasm, gcc, clang, cargo, make"]]
        QE[["qemu-system-*"]]
        GD[["gdb"]]
        GT[["git"]]
    end
    User --> CLI --> SHELL
    KIT --> SHELL
    SHELL --> CODE
    SHELL --> LSPC -- "JSON-RPC" --> LS
    SHELL --> TV --> PTY --> SH
    SHELL --> BLD --> CC
    SHELL --> QG
    QG -- "QMP, serial" --> QE
    QG -- "GDB/MI" --> GD -- "remote protocol" --> QE
    SHELL --> GITP --> GT
    SHELL --> GR
    SHELL --> TC
```

| Part | Technology |
|---|---|
| Language | Go 1.27 (`go.mod`), with cgo for the graphics driver |
| Interface | [Fyne](https://fyne.io) 2.8, drawn with OpenGL; PyxForge's own components and design tokens |
| Editor | PyxForge's own (`internal/ui/codeedit`), [Chroma](https://github.com/alecthomas/chroma) for highlighting, an LSP 3.17 client |
| Terminal | PyxForge's own xterm emulator (`internal/vt`) on ConPTY (`golang.org/x/sys/windows`) or [creack/pty](https://github.com/creack/pty) |
| Machine and debugger | QEMU over QMP and its serial port; GDB over GDB/MI; `golang.org/x/arch` for x86 disassembly |
| Configuration | TOML ([BurntSushi/toml](https://github.com/BurntSushi/toml)) |
| Packaging | Inno Setup (Windows installer), a portable zip, `.deb`, AppImage, MSIX (`tools/winpkg`, `tools/linuxpkg`, `tools/msixpkg`) |
| Quality | CI on Windows and Ubuntu, with and without the race detector, and with the network cut; fuzzing; `govulncheck`; reproducible builds with an SBOM and signed provenance |

```text
cmd/pyxforge/            the program: desktop app and command line
internal/
  ui/                    the interface: shell (workbench), codeedit, termview, explorer,
                         graphview, mdview, hexview, commandpalette, notifications,
                         kit and theme (design system), splash, brand, icons
  textbuf/ syntax/ lsp/  the editor's document model, highlighting, language servers
  pty/ vt/ term/         pseudo-terminals, the terminal emulator, sessions
  build/ config/ runfile/ build profiles, pyxforge.toml, Run Current File
  qemu/ gdb/ inspect/    the machine, the debugger, binary inspection
  git/ graph/ notes/     Git, the project graph, Forge Notes
  toolchain/ managed/    finding and installing tools
tools/                   snapshot renders, packaging, release checks
packaging/               the Windows installer script, MSIX and Store material
examples/boot-sector/    a boot sector with its pyxforge.toml
docs/                    features, install guide, decisions, keymap, design system
```

Why it is built this way, decision by decision, is in
[`docs/ARCHITECTURE_DECISIONS.md`](docs/ARCHITECTURE_DECISIONS.md).

## Building from source

You need **Go 1.27.5 or newer** and a **C compiler** for cgo.

**Windows (PowerShell)**, with MinGW-w64 GCC or LLVM-MinGW on `PATH`:

```powershell
git clone https://github.com/obstinix/PyxForge.git
cd PyxForge
go build -ldflags "-H=windowsgui" -o PyxForge.exe ./cmd/pyxforge
.\PyxForge.exe
```

**Ubuntu or Debian:**

```sh
sudo apt-get install gcc libgl1-mesa-dev libx11-dev xorg-dev libwayland-dev libxkbcommon-dev
git clone https://github.com/obstinix/PyxForge.git
cd PyxForge
go build -o pyxforge ./cmd/pyxforge
./pyxforge
```

The release packages are built with `go run ./tools/winpkg -version <version>` (Windows, needs Inno
Setup) and `go run ./tools/linuxpkg`; see [`docs/INSTALL.md`](docs/INSTALL.md#build-from-source).
The checks CI runs are in [`CONTRIBUTING.md`](CONTRIBUTING.md).

## Troubleshooting

| Problem | What to do |
|---|---|
| The window does not open | PyxForge needs OpenGL 2.1: install your GPU vendor's driver (or Mesa on Linux). |
| *Windows protected your PC* | The Beta is not code-signed. Check the SHA-256, then **More info › Run anyway**. |
| A tool is "not found" | **Tools › Doctor…** shows where PyxForge looked; point it at your copy, or install it from **Help › Setup Wizard…**. |
| QEMU is installed but not found | The QEMU installer does not add itself to `PATH`; PyxForge also looks in `C:\Program Files\qemu`, or choose it in Doctor. |
| Something went wrong | The **Log** tab in the bottom dock has the details; a crash writes a log under your user folder (`%APPDATA%\PyxForge\logs` on Windows). Please attach it to an [issue](https://github.com/obstinix/PyxForge/issues). |

More in [`docs/INSTALL.md`](docs/INSTALL.md#troubleshooting).

## Known limitations of the Beta

- **Not code-signed** (#33): SmartScreen warns on the first run.
- **Language servers** other than `clangd`, `gopls` and `rust-analyzer` are configured but not yet tested against the editor.
- **Debugging** Python, JavaScript, Go and Java happens at their own debuggers' command lines, with
  breakpoints but no call stack or variables view (#60); Rust programs built for Windows' MSVC target cannot be debugged with GDB (#64).
- **macOS** is not supported yet (#89).
- **Screen readers** cannot read the window: Fyne has no accessibility API yet. Everything is
  reachable by keyboard and the command line ([`docs/ACCESSIBILITY.md`](docs/ACCESSIBILITY.md)).
- **Linux packages** are tested on Ubuntu only.
- The Microsoft Store listing is prepared ([`packaging/msix`](packaging/msix/README.md)) but not
  yet submitted.

## Roadmap

Next: the Beta used on real projects and its reports fixed, code signing, the Microsoft Store,
more language servers tested in CI, a debugger view for more languages, and macOS. Not planned: AI agents or a coding assistant. The full roadmap is
[`docs/ROADMAP.md`](docs/ROADMAP.md); what changed in each release is in
[`CHANGELOG.md`](CHANGELOG.md).

## Contributing, conduct and security

Bug reports, ideas and pull requests are welcome.

- **Contributing:** [`CONTRIBUTING.md`](CONTRIBUTING.md) has the checks CI runs, the commit style
  and the rules that are not negotiable (no web technology, offline first, no fake data).
- **Code of conduct:** [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md) (the Contributor Covenant).
- **Security:** please report vulnerabilities privately, as [`SECURITY.md`](SECURITY.md) explains,
  not in a public issue.

## License

PyxForge is licensed under the [Apache License 2.0](LICENSE). You may use, change and redistribute
it, including commercially, keeping the license and its notices and stating significant changes.
Bundled components keep their own licenses: see [`docs/THIRD_PARTY.md`](docs/THIRD_PARTY.md) and
`THIRD-PARTY-NOTICES.txt` in each Windows release.

## Acknowledgements and references

Thank you to everyone whose work PyxForge stands on:

- [Fyne](https://github.com/fyne-io/fyne), the toolkit the whole interface is built with.
- [Chroma](https://github.com/alecthomas/chroma) (and [Pygments](https://pygments.org/), its lexers'
  origin), [creack/pty](https://github.com/creack/pty) and Microsoft's ConPTY.
- [Inter](https://github.com/rsms/inter), [Geist](https://github.com/vercel/geist-font) and
  [JetBrains Mono](https://github.com/JetBrains/JetBrainsMono) (SIL OFL), and the
  [Lucide](https://github.com/lucide-icons/lucide) icons.
- The palettes of Catppuccin, Rosé Pine, Tokyo Night, Kanagawa, Gruvbox Material, Everforest,
  Nord, Oxocarbon and Nightfox.
- QEMU, GDB, NASM, Git and the language servers PyxForge drives.
- [@obstinix](https://github.com/obstinix), who created and maintains PyxForge, and
  [@t7-rehan](https://github.com/t7-rehan) for contributions.

PyxForge is related to two other projects by the same maintainer: [PyxisOS](https://github.com/obstinix/PyxisOS),
an experimental x86-64 operating system, which has been built, booted and debugged with PyxForge
([how](docs/cross-project/pyxisos-integration.md)), and [Aegis](https://github.com/obstinix/Aegis),
a hypervisor research project. PyxForge does not depend on either.

References: [Language Server Protocol 3.17](https://microsoft.github.io/language-server-protocol/specifications/lsp/3.17/specification/) ·
[Windows pseudoconsole](https://learn.microsoft.com/en-us/windows/console/creating-a-pseudoconsole-session) ·
[xterm control sequences](https://invisible-island.net/xterm/ctlseqs/ctlseqs.html) ·
[QEMU Machine Protocol](https://www.qemu.org/docs/master/interop/qmp-spec.html) ·
[GDB/MI](https://sourceware.org/gdb/current/onlinedocs/gdb.html/GDB_002fMI.html) ·
[Local-first software](https://www.inkandswitch.com/local-first/) ·
[Reproducible Builds](https://reproducible-builds.org/) · [SPDX](https://spdx.dev/) ·
[WCAG 2.1 contrast](https://www.w3.org/TR/WCAG21/#contrast-minimum)
