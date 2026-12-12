# Changelog

PyxForge 3 is a native rewrite in Go and Fyne of the 2.x desktop app and VS Code extension (in
git history up to `fd193a2`). Its editor and terminal are its own; early 3.0 builds embedded
Neovim, which was removed (D16, D17). Versions follow [Semantic Versioning](https://semver.org/);
pre-releases are tagged `vX.Y.Z-beta.N` (earlier, `vX.Y.Z-rc.N`).

## 3.1.0-beta.1 (2026-12-12) — Beta

The first Beta, and the first release built from the native architecture: everything since
3.0.0-rc.2, including the never-tagged 3.0.0-rc.3 below. **A Beta, not a stable release**:
expect rough edges, and report them. The programs are not code-signed yet (#33), so Windows
SmartScreen warns on first run.

### New in the Beta

- **A new Welcome page**: what PyxForge is for, six actions as cards (Open Folder first), next
  steps and recent projects with missing folders marked.
- **Panels start collapsed**: a new workspace opens with the editor alone; a saved layout comes
  back as it was.
- **Release files named for the channel**: the installer is `PyxForge-Beta-Windows-x64.exe`, with
  `PyxForge-Beta-Windows-x64-Portable.zip`, the SBOM and `SHA256SUMS.txt`; Check for Updates
  finds an installer by either name.

### Fixed in the Beta

- A start-up crash when Fyne's settings folder changed while the main window was being built.
- The setup wizard's dialog changed width from step to step, opened each step where the last was
  scrolled, and offered one toolchain once for every tool it provides.
- Linux: the documents Help opens offline are installed in `/usr/share/pyxforge/docs`, which no
  system leaves out (a minimal Ubuntu leaves out `/usr/share/doc`); the portable archive's are
  found beside the program.
- Terminal: a command typed past the edge of a long prompt and wrapped at a space lost that space
  in its block, so Copy Command and Re-run used `cmd /c exit3` for `cmd /c exit 3`.
- Windows: on an older ConPTY that kept a console alive after its program had exited and been
  closed, the Terminal tab waited for the end forever; the output now ends 2 s after the program.
- Debug Current File for JavaScript failed after 3 s whenever port 9229 was taken (another
  debugger, a Cloudflare dev server); node inspect now listens on a port the system picks.

### New since the 3.1 identity work

- **Neutral frosted glass by default** (D26): the dock, header and tab rows show the desktop
  through them, blurred and never tinted; the sidebars are inset glass cards with their own Hide
  button; every menu, the palette, Settings and dialogs float on the same material. Flat makes
  everything opaque. An optional low-poly background, off by default.
- **A workbench you arrange**: a ribbon whose entries open any panel and put it away on a second
  click, panels movable between the left and right sidebars and the bottom dock, named layouts,
  Search, Outline, Bookmarks, Breakpoints, Watch and a paged hex view.
- **24 themes** with System mode, contrast checked in CI for every theme and accent; accents
  fitted to each theme, or a colour of your own; Inter, Geist and JetBrains Mono.
- **Terminal skin**: an inset grid, cursor shapes and blink, exit chips, WSL and Git Bash
  profiles; 50 MB of output in about three seconds without the window stalling.
- **Graph symbols** (D32): functions and labels as nodes, calls between files, and a linker
  script's includes, inputs, objects and entry.
- **Change any command's key** (D33) in Settings › Hotkeys, within the keyboard policy.
- **Settings › Machine and Source Control** (D34): QEMU's accelerator (Windows Hypervisor
  Platform or KVM) and window for every project; your Git name, email and first branch in Git's
  own settings; fetch in the background.
- **The setup wizard installs what is missing**: managed toolchains by a pinned, checked
  download, other tools by their own installer (winget, npm, `go install`, rustup, cargo, pip,
  apt-get) in a terminal tab.
- **Notifications**: routine ones in the status bar, warnings and errors as toasts, repeats
  counted, a history behind the bell.
- **Launch in about 1.4 s** (warm): the window is built while the start-up screen holds still.
- **Microsoft Store packaging** (`tools/msixpkg`, `packaging/msix`): an MSIX of the same files as
  the installer; a copy installed from the Store leaves updates to the Store.

### Fixed since the 3.1 identity work

- Menus opened from some titles were opaque while others were glass; the ribbon's Debug entries
  seemed to do nothing; the setup wizard only listed commands.
- The right sidebar's sections overlapped their headers; notifications showed a dark band.
- Three timing tests failed on CI's race runners; the graph's first background was filled pixel by
  pixel on the UI thread; a zsh on a runner with group-writable function folders waited on
  compinit's question.

### Tests and CI

- The whole suite runs in CI with the network cut (Phase 16): no test or feature needs the
  internet.

### New in the 3.1 identity work

- **Controls in the Obsidian manner** (`internal/ui/kit`): Button (Default, CTA, Ghost, Danger,
  Icon), Switch, SettingRow and SettingGroup, SearchField, NavList, Dropdown and Slider, each
  keyboard-operable with a focus ring, contrast-checked in every theme and accent. Every button
  in the shell is now one of them.
- **Settings is a window over the workspace** (Ctrl+Shift+,): search across every page, a page
  list (General, Editor, Appearance, Terminal, Hotkeys, Toolchains, Trusted Folders, About),
  grouped rows with switches and lists. It replaces the Settings tab.
- **Terminal > Shell**: choose PowerShell 7, Windows PowerShell, the Command Prompt or Git Bash
  (on Linux, `$SHELL` or another installed shell). On Windows new terminals now start PowerShell
  when it is installed, instead of the Command Prompt.
- **Liquid Glass** (Settings > Appearance > Material; on by default since D26): the palette, Settings,
  notifications, tooltips and completion boxes float as blurred, tinted glass with a lit edge.
  Lists and descriptions stay on a solid plate so they read as on Flat. Blur strength Subtle,
  Normal or Strong, with a live preview; Reduce Motion turns off its opening motion.
- **Forge Notes**: Markdown notes kept in the project's `notes/` folder, linked to its code with
  `[[boot.asm]]`, `[[main.c:42]]`, `[[main.c#kmain]]` and `[[other-note]]`, tagged with `#tags`.
  Open Markdown Preview shows a note beside itself, links clickable and code coloured. The
  inspector's Backlinks tab lists the notes that link to the file you are in. New Note from
  Selection quotes code with a link back; Open Today's Dev Log keeps a log per day from a
  template you can edit. Notes are rounded squares in the graph.
- **Graph view** (View > Open Graph View, or the rail): your project's files and notes, linked by
  the includes and imports their sources state (C and C++, NASM, Go, Rust, Python, JavaScript and
  TypeScript, Markdown links and `[[wikilinks]]`), sized by PageRank and coloured by folder,
  extension, cluster or your own queries, in the theme's colours or the Spectrum and Galaxy
  schemes. Filter with `path:`, `ext:`, `tag:` and `-`, tune the forces, save views as presets.
  The inspector's Graph tab shows the current file's neighbourhood. Nothing is run to read
  imports.
- **The Terminal, reworked**: a session rail beside the output (each session's kind, status and
  exit code, its right-click menu), two sessions side by side, and QEMU's serial port and GDB's
  console as sessions you can type into with Send input. With PowerShell, bash, zsh or fish,
  every command is a block: a bar coloured by how it ended, a header with Copy Command, Copy
  Output, Rerun, Collapse and Send to Problems, its command pinned while its output scrolls.
  Ctrl+Shift+Up and Down move between commands, Ctrl+Shift+F searches the output, and
  Ctrl+click opens a `file:line` in the editor. Settings > Terminal > Command blocks turns the
  shell integration off; your shell's own files are never changed.
- **Help works offline**: the keymap, feature list, install guide, accessibility notes and this
  changelog ship with PyxForge, and Help > Documentation… opens them in the editor.

### Fixed in the 3.1 identity work

- The About dialog described the editor as an embedded Neovim, which was removed.
- Two racy tests and a stale clean-Ubuntu check had kept CI red since `de4b45b`; paths spelled
  with Windows 8.3 short names now match their long spelling (Show Changes, Find References).

## 3.0.0-rc.3 (never tagged; in 3.1.0-beta.1)

Since 3.0.0-rc.2: the Windows x64 installer, the portable archive and the programs on their own,
each with SHA-256 sums, signed build provenance and an SPDX SBOM, each installed and used in a
clean Windows container before it is attached.

### New

- **An editor first.** A project opens with the editor, the explorer and a panel of Terminal,
  Build, Problems, Git and Log. The register Inspector and the QEMU, GDB and Snapshots tabs come
  with projects that boot in QEMU (a `[qemu]` table) or when asked for. The Welcome page starts
  with New File, Open File and Open Folder.
- **A new identity.** The forge mark (an anvil, the piece being worked and a spark) as the app,
  installer and executable icon, in the About dialog and on the Welcome page, and a start-up
  screen that plays it in 800 ms, still when motion is reduced.
- **Glass by default.** The side panes, the panel, the menu and status bars are translucent over
  a soft glow of the accent; the editor stays solid. Settings > Glass turns it off.
- **Type.** A type scale with nothing under 12 units, and text sizes of their own for the editor
  and the terminal (Settings > Type), kept across restarts.
- **Languages.** Run Current File builds a C or C++ program from all the sources of its folder
  without a `main` of their own, and compiles Java with `javac`, packages included. On Windows,
  PyxForge installs Python 3.14, a Java JDK (Temurin 25) and Go 1.27 itself, beside GCC, GDB,
  NASM, Git and QEMU, each pinned and checked against its publisher's checksum.
- **Run and Debug Current File** for C, C++, Go, Rust, Python, JavaScript, TypeScript, Java,
  shell, PowerShell, batch, Lua, Ruby, Perl, PHP and assembly; debugging under GDB, pdb, Delve,
  node inspect and jdb, stopping at the editor's breakpoints.
- **Breakpoints** with F9 or a click in the gutter, kept per workspace and passed to every
  debugger and to Debug in QEMU.
- **Git**: fetch, pull (merge or rebase), push, Continue and Abort, worktrees, stashes;
  passwords, key passphrases and new host keys asked for in a dialog.
- **Workspace trust**: a project's builds, runs and repository hooks ask first in a folder you
  haven't trusted.
- **Explorer, editor and terminal**: rename, move to the Recycle Bin, Go to Line, Find and
  Replace, Save As, Close All, Open Recent; Clear Terminal and transcripts of exited sessions.
- **Linux**: a `.deb`, a portable archive and an AppImage, installed and run in CI.
- **Updates**: Help > Check for Updates, and an opt-in weekly check that only says so.

### Fixed

- The installer and the portable archive shipped a Neovim that could not start on a Windows
  without Microsoft's Visual C++ runtime (0xC0000135). The runtime now goes beside it, and the
  packager checks every program's DLL imports against what a clean Windows has.
- Doctor reported a program that could not start as found. It now says it is broken, and why.
- The terminal panel's Neovim crashing (0xC0000005) on Windows: closing a session right after a
  resize, and taking a terminal down while a resize was pending. The cause of the rare crash that
  remains is now known (#80).
- MSVC diagnostics for files in folders with non-ASCII names pointed at files that didn't exist:
  the build output is read in the console's code page.
- The theme cards in Settings were drawn over the next section, and long captions ran off the
  edge.
- Esc closes a dialog even when one of its buttons has focus; a Microsoft Store "python3" alias is
  no longer taken for Python; Neovim's own intro screen no longer shows in an empty editor; and
  many smaller fixes.

### Security and supply chain

- Go 1.27.4; govulncheck runs on every push and weekly.
- Every GitHub Action is pinned to a commit; release files carry signed SLSA provenance and an
  SPDX SBOM (`gh attestation verify <file> --repo obstinix/PyxForge`).
- Remote operations are tested against real SSH and HTTP servers with credentials, and parsers
  of untrusted input are fuzzed on each push and nightly.

### Known limitations

- The terminal panel's Neovim can still crash on Windows, rarely, when a program in a terminal
  exits at the moment the panel or window is resized. It is a Neovim bug (#80); the panel offers
  Restart and the editor is not affected.
- The installer and the executables are not code-signed yet (#33): SmartScreen may warn.
- Screen readers can't read the Fyne interface (docs/ACCESSIBILITY.md).
- macOS is tested in CI but not released; 21 of its tests fail (#89).

## 3.0.0-rc.2 (2026-10-20) and earlier

See the [releases page](https://github.com/obstinix/PyxForge/releases).
