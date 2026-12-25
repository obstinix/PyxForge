<p align="center">
  <img src="assets/branding/pyxforge-logo.gif" alt="PyxForge" width="560">
</p>

<p align="center">
  A native development environment for operating systems, firmware and other low-level work.<br>
  Edit, build, boot in QEMU and debug with GDB, in one window.
</p>

<p align="center">
  <a href="https://github.com/obstinix/PyxForge/releases/latest"><img src="https://img.shields.io/github/v/release/obstinix/PyxForge?label=release" alt="Latest release"></a>
  <a href="https://github.com/obstinix/PyxForge/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/obstinix/PyxForge/ci.yml?branch=main&label=CI" alt="CI"></a>
  <img src="https://img.shields.io/badge/platforms-Windows%20%7C%20Linux-444444" alt="Windows and Linux">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/obstinix/PyxForge" alt="License: Apache-2.0"></a>
</p>

<p align="center">
  <a href="https://github.com/obstinix/PyxForge/releases/latest/download/PyxForge-Beta-Windows-x64.exe"><b>Download for Windows</b></a> ·
  <a href="#linux"><b>Download for Linux</b></a> ·
  <a href="https://pyxforge.obstinix.workers.dev/">Website</a> ·
  <a href="docs/INSTALL.md">Install guide</a> ·
  <a href="CHANGELOG.md">Changelog</a>
</p>

![A boot sector stopped in QEMU in the middle of its message: the source, the registers the last loop changed, and the serial port, which reads PyxForge](assets/screenshots/workbench.png)

Writing a bootloader or a kernel usually means five programs: an editor, a terminal, QEMU, GDB and a
hex viewer. PyxForge is all of them in one window, around one small project file. It is a single
program written in Go. There is no browser engine inside, no account and no telemetry, and it works
offline.

> [!NOTE]
> PyxForge 3.2 is in beta testing. It is ready to be used, and it is still being improved. If something goes
> wrong or could work better, please [say so](https://github.com/obstinix/PyxForge/issues/new/choose).

## New in 3.2

- A new logo, start-up and Welcome page, which offers to **boot your first sector**.
- 32 themes, and a compass drawn in characters where nothing is open.
- A terminal that keeps its text when it changes size, and panels that line up.
- Downloads for Linux, and a smaller Windows installer.
- Everything that cannot be done now says why.

All of it is in the [changelog](CHANGELOG.md).

## Features

**Editor.** Tabs and split groups, find and replace, folding, go to line, and highlighting for the
usual languages. Language servers add completion, hover, definitions, references, rename and
formatting. Files keep their encoding and line endings.

**Build and run.** Build profiles come from `pyxforge.toml`, and errors from GCC, Clang, Cargo and
others are listed in Problems. A single file in C, C++, Go, Rust, Python, JavaScript, TypeScript, Java
and more runs without a project.

**Debugger.** Breakpoints, stepping, the call stack and variables for C, C++ and Rust. In QEMU, the
registers with decoded flags, memory, disassembly, the call stack and a map of the boot sector, for
16-bit code too.

**Virtual machine.** Boot a disk image or a kernel, type into its serial port, and save and restore
the machine's state.

**Terminal.** A full terminal with PowerShell, Command Prompt, bash, zsh, fish, Git Bash and WSL. In PowerShell,
bash, zsh and fish each command shows its exit status and how long it took. A `file:line` in the output opens in
the editor.

**Git.** Side-by-side diffs, commits, branches, stashes, worktrees, merge and rebase, fetch, pull and
push.

**Project graph and notes.** See which files include, import or call which, and keep Markdown notes that
link to files, lines and symbols.

**Binary inspection.** Boot-sector checks, a hex view, ELF headers, sections and symbols, in the window
or with `pyxforge inspect`.

| | |
|---|---|
| ![A C program stopped at a breakpoint, with its call stack and variables](assets/screenshots/debugger.png) | ![Two terminals side by side: a shell, with the exit status and duration of each command, and a machine's serial port](assets/screenshots/terminal.png) |
| ![The project graph, coloured by folder](assets/screenshots/graph.png) | ![The Welcome page](assets/screenshots/welcome.png) |

PyxForge comes with 32 themes, on Liquid Glass or flat. In each of them text keeps a contrast of at least 4.5 to 1.

![The 32 themes](assets/screenshots/themes.png)

## Install

| System | Download | Needs |
|---|---|---|
| Windows | [Installer](https://github.com/obstinix/PyxForge/releases/latest/download/PyxForge-Beta-Windows-x64.exe) or [portable archive](https://github.com/obstinix/PyxForge/releases/latest/download/PyxForge-Beta-Windows-x64-Portable.zip) | Windows 10 version 1809 or later, 64-bit |
| Linux | [`.deb`, AppImage or portable archive](https://github.com/obstinix/PyxForge/releases/latest) | x86-64; tested on Ubuntu 24.04 |
| macOS | Coming soon | |

Both need a graphics driver with OpenGL 2.1, which any driver of the last decade has.

### Windows

[**PyxForge-Beta-Windows-x64.exe**](https://github.com/obstinix/PyxForge/releases/latest/download/PyxForge-Beta-Windows-x64.exe)
installs for your account, without administrator rights. The portable archive installs nothing: unzip it and run
`PyxForge.exe`.

The installer is not code-signed yet, so Windows may show *Windows protected your PC*. Compare the file
with [`SHA256SUMS.txt`](https://github.com/obstinix/PyxForge/releases/latest/download/SHA256SUMS.txt),
then choose **More info › Run anyway**:

```powershell
Get-FileHash .\PyxForge-Beta-Windows-x64.exe -Algorithm SHA256
```

It can also put "Open with PyxForge" into Explorer's menus and `pyxforge` on your PATH, if you tick the boxes. To
upgrade, run the new installer. Your settings, projects and toolchains are kept.

### Linux

Take the files whose names end in `linux-x64` from the
[latest release](https://github.com/obstinix/PyxForge/releases/latest). On Ubuntu, install the package:

```sh
sudo apt install ./PyxForge-*-linux-x64.deb
pyxforge
```

On other distributions try the AppImage: make it executable (`chmod +x PyxForge-*.AppImage`) and run it. The
portable archive is one folder with the program in it. `SHA256SUMS-linux.txt` has their checksums. Or build it from
source, with Go 1.27.5 or later:

```sh
sudo apt-get install gcc libgl1-mesa-dev libx11-dev xorg-dev libwayland-dev libxkbcommon-dev
git clone https://github.com/obstinix/PyxForge.git
cd PyxForge
go build -o pyxforge ./cmd/pyxforge
./pyxforge
```

## First steps

1. Start PyxForge. The setup wizard looks for compilers, QEMU and GDB and offers to install what is
   missing. You can skip it.
2. On the Welcome page choose **Boot your first sector**: 512 bytes to build, boot and debug yourself. Or open a
   folder, or make a new project.
3. Press `Ctrl+Shift+B` to build and `Ctrl+Shift+R` to boot it in QEMU.
4. Press `Ctrl+Shift+D` to stop at its first instruction. `F9` sets a breakpoint.

The [tutorial](https://pyxforge.obstinix.workers.dev/docs/tutorial) goes through all of it.

A project is described by `pyxforge.toml`:

```toml
[project]
name = "boot"

[profiles.boot]
tool = "nasm"
args = ["-f", "bin", "boot.asm", "-o", "boot.bin"]

[qemu]
boot_image = "boot.bin"
```

The same project works from a terminal:

```sh
pyxforge build
pyxforge run
pyxforge inspect boot.bin
```

| Key | Action |
|---|---|
| `Ctrl+Shift+P` | All commands |
| `Ctrl+P` | Go to file |
| `Ctrl+Shift+B` | Build |
| `Ctrl+Shift+F9` | Run the current file |
| `Ctrl+Shift+R` / `Ctrl+Shift+D` | Run / debug in QEMU |
| `F9` / `F12` / `F2` | Breakpoint / definition / rename |
| ``Ctrl+` `` | Terminal |

## Documentation

- [Install guide](docs/INSTALL.md): tools, command line, where files are kept, troubleshooting
- [`pyxforge.toml`](docs/pyxforge-toml.md): every setting of a project
- [Keyboard shortcuts](docs/KEYMAP.md)
- [Accessibility](docs/ACCESSIBILITY.md)
- [Architecture](docs/ARCHITECTURE.md): how the program is put together

## Known limits

- macOS: not yet. Coming soon.
- The installer is not code-signed, so Windows warns the first time.
- Python, JavaScript, Go and Java are debugged at their own debugger's command line, without the call
  stack and variables views.
- Rust programs built for the MSVC target cannot be debugged; the GNU target works.
- Screen readers cannot read the window yet. Everything can be reached from the keyboard.

## Contributing

Bug reports and pull requests are welcome; [CONTRIBUTING.md](CONTRIBUTING.md) explains how to build and
test. Please report security problems privately, as described in [SECURITY.md](SECURITY.md).

## License

[Apache License 2.0](LICENSE). Bundled fonts, icons, theme palettes and logos keep their own licences, listed in
[docs/THIRD_PARTY.md](docs/THIRD_PARTY.md). Names and logos belong to their owners, and PyxForge is not affiliated
with them.

Built with [Go](https://go.dev), [Fyne](https://fyne.io), [Chroma](https://github.com/alecthomas/chroma) and
[creack/pty](https://github.com/creack/pty).

Made by [@obstinix](https://github.com/obstinix). Special thanks to [@t7-rehan](https://github.com/t7-rehan) for
software testing and help with the documentation.
