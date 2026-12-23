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

**The graph.** Links come from the includes and imports the sources state; nothing is run to find them. The
layout has a goroutine of its own and gives the window copies of the positions.

**Releases.** `tools/winpkg` builds the Windows files. Programs are built twice and must match byte for
byte. The release workflow installs them in a clean Windows container, signs their provenance and
attaches them to a draft release.
