# Architecture

PyxForge is one Go program: `cmd/pyxforge` is both the desktop app and the command line. The window is
drawn with [Fyne](https://fyne.io) and OpenGL. The interface calls application packages, and those own
the programs PyxForge starts.

```mermaid
flowchart LR
    CMD[cmd/pyxforge] --> CLI[cli]
    CMD --> SHELL[ui/shell]
    SHELL --> ED[ui/codeedit · textbuf · syntax]
    SHELL --> LSP[lsp] --> LS[[language servers]]
    SHELL --> TERM[ui/termview · term · vt · pty] --> SH[[shells]]
    SHELL --> BUILD[build · config · runfile] --> CC[[compilers]]
    SHELL --> DBG[gdb · qemu · inspect] --> Q[[GDB and QEMU]]
    SHELL --> GIT[git] --> G[[git]]
    SHELL --> GRAPH[graph · outline · notes]
    CLI --> BUILD
    CLI --> DBG
```

## Packages

| Package | What it does |
|---|---|
| `ui/shell` | The window: panels, menus, commands, settings, and what connects the rest |
| `ui/kit`, `ui/theme` | Controls, colours, sizes and the glass material |
| `ui/splash`, `ui/brand`, `ui/asciiart`, `ui/marks` | The start-up screen, the logo, the pictures made of characters, and the logos of Go and Fyne in About |
| `ui/codeedit`, `textbuf`, `syntax` | The editor, its text, and highlighting |
| `lsp` | A client for language servers |
| `pty`, `vt`, `term`, `ui/termview` | Pseudo-terminals, the terminal emulator, sessions, and drawing them |
| `config`, `build`, `runfile` | `pyxforge.toml`, build profiles, running a single file |
| `qemu`, `gdb`, `inspect`, `listing` | The virtual machine, the debugger, binaries and assembler listings |
| `git`, `diff`, `askpass` | Git, and its questions for a password |
| `graph`, `outline`, `notes` | The project graph, symbols, Markdown notes |
| `toolchain`, `managed` | Finding tools, and installing them |
| `workspace` | Saved layouts and trusted folders |
| `proc` | Child processes that end with PyxForge |

## How some things work

**Threads.** Fyne draws on one thread. Anything that can take time (walking a folder, a build, a language
server's answer, laying out the graph) runs on a goroutine and hands its result to that thread. A test
helper, `ui/mousetest`, clicks and drags as Fyne's desktop driver does.

**Starting.** The start-up screen needs no window toolkit. On Windows it is a window of its own on a thread of its
own, so it is up while the graphics driver starts and the main window is built, and holds nothing up.

**Commands.** Every action is registered once, with an ID. The menus, the palette, the toolbars and the keys run
it from there, and `shell/available.go` says for all of them when it cannot run, and why.

**Child processes.** On Windows they belong to a job object, and on Linux they are killed with their
parent, so none is left behind when PyxForge ends, even by force. Programs are started with a list of
arguments, never through a shell string.

**Trust.** Opening a folder runs nothing from it. Until the folder is trusted, Git runs without the
repository's own filters and hooks, and language servers that can run a project's code are not
started.

**Debugging.** GDB is driven through its machine interface, for programs on this computer and for a guest in
QEMU. QEMU itself is controlled over QMP. Breakpoints in a flat binary, which has no debug
information, are found through NASM's listing.

**The editor.** Text is kept in lines with their own endings, so a file with mixed ones is saved as it was.
Highlighting runs beside typing and never holds it up.

**The terminal.** `vt` keeps the screen and its history, and wraps long lines anew when the size changes by the
Windows console's own rules, because the console repaints its own copy over ours. Shells that PyxForge starts mark
where a command begins and ends (`shellint`), which is what the command blocks are made from.

**The graph.** Links come from the includes and imports the sources state; nothing is run to find them. The
layout has a goroutine of its own and gives the window copies of the positions.

**Releases.** `tools/winpkg` builds the Windows files. Programs are built twice and must match byte for
byte. The release workflow installs them, also over the last release and in a clean Windows container and on a clean Ubuntu, signs their
provenance and attaches them to a draft release.

**Pictures.** `tools/snapshot` draws the interface without a screen: `-only <name>` for a review, `-readme assets` for
the pictures in the README.
