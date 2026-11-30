# Microsoft Store listing: PyxForge

What to enter in Partner Center for the Store listing (en-us). Paste and adjust; nothing here is
submitted automatically.

## Product name

**PyxForge** (reserve it under Apps and games › New product › MSIX or PWA app).

## Short description (one line)

A native development environment for systems work: edit, build, boot in QEMU and debug with GDB
in one window.

## Description

PyxForge puts the systems-programming loop in one window: edit, build, boot in QEMU, debug with
GDB, and read the registers, memory and the binary.

- **Editor** with syntax highlighting, find and replace, split groups, and language servers for
  completion, go to definition, references and rename.
- **Terminal** with sessions, splits and command blocks that show each command's exit status and
  duration; PowerShell, Command Prompt, Git Bash and WSL.
- **Build, run and debug**: build profiles from a project file, problems from the compiler's
  output, Run and Debug Current File for C, C++, Go, Rust, Python, JavaScript, Java and more.
- **QEMU and GDB**: boot a boot sector or kernel, stop at a breakpoint, and inspect registers with
  decoded flags, memory, disassembly, the call stack and machine snapshots.
- **Git**: status, diffs, staging, commits, branches, stash, merge and rebase, worktrees, fetch,
  pull and push.
- **Project graph and notes**: see how files, functions and notes connect; keep Markdown notes
  linked to files and lines, with backlinks.
- **Set up in a minute**: a setup wizard checks the tools your work needs and installs the missing
  ones.
- **Native and private**: no account, no telemetry, works offline. 24 themes, checked for
  contrast.

PyxForge drives tools you install (compilers, QEMU, GDB, language servers); it can install several
of them for you, each pinned and checked against its publisher's checksum.

## What's new in this version

First Microsoft Store release, built from the native architecture: neutral frosted glass, a
workbench you arrange, changeable keys, Settings for the machine and source control, and a
launch in about 1.4 seconds.

## Features (Partner Center allows up to 20, 200 characters each)

1. Edit, build, boot in QEMU and debug with GDB in one window
2. Registers with decoded flags, memory, disassembly and call stack at a breakpoint
3. Terminal with sessions, splits and command blocks
4. Language servers: completion, definition, references, rename
5. Git: stage, commit, branches, merge and rebase, worktrees
6. Project graph of files, functions and notes
7. Markdown notes linked to code, with backlinks
8. Setup wizard that installs missing toolchains
9. 24 themes, contrast-checked; keyboard first; changeable keys
10. No account, no telemetry, works offline

## Keywords (up to 7)

IDE, assembly, QEMU, GDB, osdev, systems programming, debugger

## Category

Developer tools (subcategory: Development kits or Code editors, as Partner Center offers).

## Screenshots (desktop)

The Store needs at least one PNG, 1366×768 or larger; four or more are recommended, current
version only, key content in the top two-thirds. The repository's renders are 1440×900 PNG,
rendered from the app's own code by `tools/snapshot`:

| File | Shows |
|---|---|
| `assets/screenshots/glass-smoked-kraft-wallpaper.png` | The workbench: a boot sector, its outline, the terminal's command blocks |
| `assets/screenshots/terminal.png` | The terminal: command blocks, the QEMU serial session, the session rail |
| `assets/screenshots/glass-ink-paper-wallpaper.png` | The light theme |
| `assets/screenshots/settings-appearance.png` | Settings: themes and accents |
| `assets/screenshots/settings-machine.png` | Settings › Machine |

Renders cannot run QEMU and GDB; for a screenshot of a real debugging session, capture the app on
a 1920×1080 display with a boot sector stopped at a breakpoint (`examples/boot-sector`).

## Store logos

The package carries its own tile logos (`tools/msixpkg` draws them from the brand icon). Partner
Center may also ask for a 1:1 Store logo of 300×300 or larger for the listing: draw it with
`go run ./tools/msixpkg` from `internal/ui/brand/icon.svg` at that size, or export
`internal/ui/brand/icon.png` (256×256) larger from `icon.svg`.

## Privacy policy URL

<https://github.com/obstinix/PyxForge/blob/main/PRIVACY.md> (required for every desktop app).

## Support and website

- Website: <https://github.com/obstinix/PyxForge>
- Support: <https://github.com/obstinix/PyxForge/issues>

## Copyright and license

© the PyxForge contributors. Apache License 2.0. Third-party components and their licenses are
listed in `THIRD-PARTY-NOTICES.txt` in the package.

## Age rating questionnaire (IARC)

PyxForge has no user-generated content shared with others, no communication between users, no
purchases, no location use and no violence or mature content. Answer the questionnaire as such;
the expected result is the lowest rating (3+ / Everyone). It does let users reach the internet
through Git and the programs they run; say so where the questionnaire asks about unrestricted web
access.

## Submission options: notes for certification

> PyxForge is a desktop development environment (Go and Fyne, no web technology). It needs
> runFullTrust because it is a Win32 desktop app that starts the user's own tools as child
> processes: shells in its terminal, compilers, QEMU, GDB, Git and language servers. To try it:
> open the folder examples/boot-sector from the repository (or File › New Project › Boot sector),
> then Build (Ctrl+Shift+B). Running in QEMU needs QEMU, which the setup wizard (Help › Setup
> Wizard…) can install; without it, the editor, terminal, Git and graph all work. The app makes no
> network request unless the user asks (see the privacy policy).

## Restricted capability justification (runFullTrust)

> PyxForge is a full-trust Win32 desktop application (Desktop Bridge). It runs the user's
> development tools as child processes (pseudo-console terminals, compilers, QEMU, GDB, Git,
> language servers) and reads and writes the user's project folders, which requires full trust.
