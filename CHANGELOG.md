# Changelog

Versions follow [Semantic Versioning](https://semver.org).

## 3.2.0-beta.1 (2026-12-25)

A refinement of 3.1: a new face, eight more themes, a terminal that keeps its text, a better installer, and many
faults put right. Run the installer over any earlier version; your settings, layouts, projects and toolchains are
kept.

### New

- A new logo: one block that reads as a P from the left and as an F from the right. PyxForge builds it from its
  thirty bricks while it starts, and it is ready in about half the time 3.1 took.
- A new Welcome page. On a first visit it offers to boot your first sector: an example project that three keys
  build, boot and debug.
- Eight more themes, 32 in all: Pyxis, in the colours of PyxForge's website; Engraving, its light counterpart;
  VGA and Phosphor, after old screens; Solarized Dark and Light, Dracula and Ayu Mirage. A new installation
  starts in Pyxis. Yours keeps the theme it has.
- A ship's compass drawn in characters behind the Welcome page and, small and quiet, where nothing is open.
  Settings > Appearance > ASCII artwork turns it off.
- About tells what PyxForge is made with, whom it thanks and to whom the names in it belong, copies the build's
  details for a report, and opens the licences.
- The changelog and the other documents in Help open as pages to read, with their tables. So do your own notes and
  Markdown files in the preview.
- What cannot be done now is greyed out and says why, in the menus, the command palette and the toolbars.
- When a program is missing, PyxForge names it and offers to install it.

### Terminal

- Text stays whole when the terminal changes its size: long lines are wrapped anew. Until now lines were lost,
  and the marks of the commands stood beside the wrong ones.
- A command's exit status, its duration and the bar with its actions no longer cover text, and full-screen
  programs such as vim are no longer drawn over.
- Two panes begin at the same height, each under its session's name, and the line between them can be gripped.
- The list of sessions says what runs in each one, and how one ended in words.
- One notch of the mouse wheel scrolls three lines, here, in the editor and in the hex view.

### Workbench

- The first debugging session opens the registers, and what the last step changed stays marked until the next
  stop.
- Long lines of a build's output and of the Log wrap, and can be copied: click a line and press Ctrl+C.
- The sidebars reach the window's edges, their sections are as high as what they show, and the names, lists and
  buttons in the panels line up.
- The theme picker shows the themes by family. A search in Settings finds a page by its name.
- Every name is in sentence case, and one thing has one name everywhere. The command palette still finds the
  commands by the names they had.
- The menus work with the keyboard alone: arrows, Enter and Esc.

### Installer

- It follows Windows' light or dark mode, and is a quarter smaller: 38 MB instead of 52.
- Two choices, both off unless you tick them: "Open with PyxForge" in Explorer's menus, and `pyxforge` on your
  PATH. Uninstalling takes both back and leaves the rest of your PATH as it was.
- The Start menu entry opens the Welcome page, or the last folder if Settings says so. It always opened
  "PyxForge Projects".

### Linux

- PyxForge for Linux (x86-64) can be downloaded: a package for Ubuntu 24.04, an AppImage and a portable archive.
  Until now it had to be built from its source.

### Fixed

- Keyboard shortcuts work wherever the cursor is. In the explorer, in Search and in every other text field of a
  panel they did nothing. With a dialog open they wait: Ctrl+W used to close the file behind Settings.
- With a binary file, the graph or a preview in front, what you typed went unseen into the text file behind it. The
  tab in front takes the keys now: a page scrolls with the arrows, Page Up and Down, Space, Home and End.
- Pause in the Debugger panel pauses the program, and stopping and restarting the debugger work for a machine in
  QEMU too.
- A window that grows shows more of the file and of the terminal at once, not after the next key.
- The right sidebar comes back when a window that was too narrow for it is made wider.
- Tooltips show in dialogs and in Settings, and name the key a command has after you changed it.
- On the first start the setup wizard opens with the window. It came seconds later, over what you had begun.
- The command palette finds the word you typed before letters scattered over a name.
- An open diff follows a stage, a commit and a save.
- The Outline names the local labels of assembly files.
- A panel of the right sidebar that you show is scrolled into view.
- The keys in the menus can be read.
- Settings that need Liquid Glass are greyed out on Flat, where they changed nothing.

### Known limits

- The installer is not code-signed, so Windows SmartScreen warns the first time.
- macOS: not yet. Coming soon.
- Command blocks, with each command's exit status and duration, need PowerShell, bash, zsh or fish; Command Prompt
  and WSL shells work without them. Emoji are not drawn in the terminal, and changing its size again and again
  while a program prints fast can still lose a line.
- Python, JavaScript, Go and Java are debugged at their own debugger's command line. Rust programs built for
  the MSVC target cannot be debugged.
- Screen readers cannot read the window.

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
