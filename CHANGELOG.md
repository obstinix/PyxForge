# Changelog

Versions follow [Semantic Versioning](https://semver.org).

## 3.2.0-beta.1 (unreleased)

A refinement of 3.1: a new face, keys and buttons that always answer, and faults put right. Run the installer
over any earlier version; your settings, layouts, projects and toolchains are kept.

### New

- A new logo: one block that reads as a P from the left and as an F from the right. PyxForge builds it from its
  thirty bricks while it starts, and it is ready sooner than 3.1 was.
- A new Welcome page. On a first visit it offers Boot your first sector, an example project that three keys
  build, boot and debug.
- A ship's compass drawn in characters behind the Welcome page and, small and quiet, where nothing is open.
  Settings › Appearance › ASCII artwork turns it off.
- What cannot be done now is greyed out and says why, in the menus, the command palette and the toolbars.
- When a program is missing, PyxForge names it and offers to install it.
- The menus work with the keyboard alone: arrows, Enter and Esc.

### Fixed

- Keyboard shortcuts work wherever the cursor is. In the Explorer, in Search and in every other text field of a
  panel they did nothing. With a dialog open they wait: Ctrl+W used to close the file behind Settings.
- Pause in the Debugger panel pauses the program, and Stop Debugging and Restart Debugging act on a machine in
  QEMU too.
- Tooltips show in dialogs and in Settings, and name the key a command has after you changed it.
- An open diff follows a stage, a commit and a save.
- The Outline names the local labels of assembly files.
- A panel of the right sidebar that you show is scrolled into view.
- The keys in the menus can be read.
- Settings that need Liquid Glass are greyed out on Flat, where they changed nothing.

## 3.1.0-beta.3 (2026-12-23)

The Beta of PyxForge 3.1, rewritten from the ground up as a native program. It replaces the 3.0 previews and
the earlier betas: run the installer over any of them, and your settings, layouts, projects and toolchains
are kept. It is still being tested and improved, and reports are welcome.

### Editor

- PyxForge's own code editor, with tabs, up to three groups side by side, folding, find and replace, and
  go to line.
- A click in the explorer shows a file in a tab that the next one takes over; a double click, or an edit,
  keeps it.
- Completion, hover, definitions, references, rename and formatting through language servers. C, C++, Go
  and Rust are tested against theirs on every change.
- Files keep their encoding and each line its own ending. A file that changed on disk is never written over
  without asking.
- Markdown notes that link to files, lines and symbols, with backlinks and a preview.

### Build, run and debug

- Debug Current File shows the call stack, arguments and variables of C, C++ and Rust programs, with
  stepping by line, watches, and breakpoints you can change while the program runs.
- Run Current File for C, C++, Go, Rust, Python, JavaScript, TypeScript, Java, shell, PowerShell, Lua, Ruby,
  Perl, PHP and assembly.
- Run and Debug in QEMU, with registers, memory, disassembly, the call stack, a boot-sector map and saved
  machine states. Set Up Machine writes the configuration.
- Problems lists errors from GCC, Clang, MSVC, Cargo and SARIF, and marks them in the editor.

### Terminal and Git

- PyxForge's own terminal: sessions side by side, WSL and Git Bash, QEMU's serial port and GDB's console.
  Each command shows its exit status and duration, with Copy, Rerun and Send to Problems.
- Side-by-side diffs, staging, branches, stashes, worktrees, merge and rebase with conflicts, fetch, pull and
  push. Passwords and passphrases are asked for in the window.

### Workbench

- Panels that move between the sidebars and the bottom, saved layouts, and keys you can change.
- A project graph of includes, imports, calls and linker scripts, with a colour for each folder and the most
  used files named.
- 24 themes on frosted glass or flat, with contrast checked for each.
- A Welcome page with your recent projects, and a setup wizard that installs compilers, GDB, NASM, QEMU,
  Python, a JDK and Go.
- Help opens the documents offline.

### Safety

- Opening a project runs nothing from it. Builds, hooks and language servers that can run its code wait until
  you trust the folder.
- Downloads are pinned to a version and checked against their publisher's SHA-256.
- The debugger port of a virtual machine is open to this computer only.
- Built with Go 1.27.5. Every release file has a checksum, an SBOM and signed build provenance.

### Fixed

- Closing the window ends the program. Earlier betas stayed in memory; the installer ends copies that are
  still running.
- Backspace, Delete and typing act on selected lines wherever the mouse button was let go.
- Clicks count even when the mouse moves slightly, and act at once.
- The graph no longer makes the window stutter.
- Move to Recycle Bin leaves the file, and says so, on drives that have no Recycle Bin. It used to delete it
  for good.
- Installing QEMU works again; its publisher had moved the file.

### Known limits

- The installer is not code-signed, so Windows SmartScreen warns the first time.
- macOS: not yet. Coming soon.
- Python, JavaScript, Go and Java are debugged at their own debugger's command line. Rust programs built for
  the MSVC target cannot be debugged.
- Screen readers cannot read the window.

## 3.0.0 previews (October 2026)

Development previews of the native rewrite.
