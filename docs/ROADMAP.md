# PyxForge roadmap

Where PyxForge stands, what comes next and what it will not do. What each feature does on each
platform, with the test that proves it, is in [`FEATURES.md`](FEATURES.md); why things are the way
they are is in [`ARCHITECTURE_DECISIONS.md`](ARCHITECTURE_DECISIONS.md); what changed in each
release is in [`../CHANGELOG.md`](../CHANGELOG.md).

Status as of 2026-12-23: **3.1 Beta 3.**

## Done

| Area | What there is |
|---|---|
| Editor | PyxForge's own editor: tabs, split groups, find and replace, folding, encodings and line endings kept, language servers (completion, hover, definition, references, symbols, rename, formatting) |
| Terminal | Its own emulator on ConPTY or a Unix pty: sessions, splits, command blocks with exit status and duration, WSL and Git Bash profiles, QEMU serial and GDB consoles, links into the editor |
| Build, run, debug | Build profiles from `pyxforge.toml`, problems from GCC, Clang, Cargo and SARIF, Run and Debug Current File for C, C++, Go, Rust, Python, JavaScript, TypeScript, Java and more; call stack and variables for C, C++ and Rust |
| Machine | QEMU with QMP and the monitor, GDB/MI with registers, flags, memory, disassembly, call stack, boot-sector map, machine snapshots; Set Up Machine… and Settings › Machine |
| Git | Status, diffs (side by side), stage, commit, branches, stash, merge and rebase with conflicts, worktrees, fetch, pull and push, credential prompts, fetch in the background |
| Graph and notes | A project graph from real includes and imports, symbols and calls between files, linker scripts; Forge Notes with backlinks and a Markdown preview |
| Workbench | Ribbon, movable panels, named layouts, command palette, changeable keys, Settings with search |
| Look | Neutral frosted glass or Flat, 24 themes contrast-checked in CI, fitted accents, Reduce Motion |
| Setup | Doctor, the setup wizard, managed toolchains on Windows, an update check |
| Distribution | Windows installer, portable archive and standalone programs (reproducible, SBOM, provenance); `.deb`, AppImage and archive for Linux; MSIX packaging for the Microsoft Store |
| Quality | CI on Windows and Ubuntu with and without the race detector, the whole suite with the network cut, fuzzing of every parser of outside input, vulnerability scanning |

PyxisOS v7 has been built, booted and debugged through PyxForge; see
[`cross-project/pyxisos-integration.md`](cross-project/pyxisos-integration.md).

## Next

| Item | What finishes it |
|---|---|
| A stable 3.1.0 | The Beta used on real projects, its reports fixed; the release below |
| Code signing | A certificate for the Windows installer and programs (#33), so SmartScreen does not warn |
| Microsoft Store | A Partner Center account and reservation, then the MSIX from [`packaging/msix`](../packaging/msix/README.md) through certification |
| Clean machines | The Windows installer on a clean physical machine (a clean container passes); Linux packages beyond Ubuntu |
| More language servers tested | The Python, TypeScript, assembly and other servers run against the editor in CI, as clangd, gopls and rust-analyzer are |
| Debugging | A Debug Adapter Protocol layer (#60), which would bring a call stack and variables to Python, JavaScript, Go and Java; Rust's MSVC target (#64) |
| QEMU facts | Its process ID and uptime in the status bar, from QMP |
| macOS | The app and its tests run on macOS (#89) before support is claimed (decision D5) |
| Accessibility | Screen readers, once Fyne gives an accessibility API; meanwhile everything stays reachable by keyboard and the command line |

## Not planned

AI agents or a coding assistant: PyxForge is an editor and development environment, not an
agent-based coding tool.

## Principles kept

Offline after setup, no account and no telemetry, no web technology in the application
(`tools/forbidcheck`), every external program run with an argument list and never through a
shell string, and nothing run on opening a project until its folder is trusted.
