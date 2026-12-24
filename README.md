<p align="center">
  <img src="assets/branding/pyxforge-logo.gif" alt="PyxForge" width="420">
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
  <a href="https://github.com/obstinix/PyxForge/releases/latest/download/PyxForge-Beta-Windows-x64.exe"><b>Download the Beta for Windows</b></a> ·
  <a href="#linux">Linux</a> ·
  <a href="docs/INSTALL.md">Install guide</a> ·
  <a href="CHANGELOG.md">Changelog</a>
</p>

![PyxForge with a boot sector open: its outline, the editor, the terminal and the inspector](assets/screenshots/workbench.png)

Writing a bootloader or a kernel usually means five programs: an editor, a terminal, QEMU, GDB and a
hex viewer. PyxForge is all of them in one window, around one small project file. It is a single
program written in Go. There is no browser engine inside, no account and no telemetry, and it works
offline.

> [!NOTE]
> PyxForge 3.1 is in beta testing. It is ready to be used, and it is still being improved. If something goes
> wrong or could work better, please [say so](https://github.com/obstinix/PyxForge/issues/new/choose).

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

**Terminal.** A full terminal with PowerShell, bash, zsh, fish, Git Bash and WSL. Each command shows its
exit status and how long it took, and a `file:line` in the output opens in the editor.

**Git.** Side-by-side diffs, commits, branches, stashes, worktrees, merge and rebase, fetch, pull and
push.

**Project graph and notes.** See which files include, import or call which, and keep Markdown notes that
link to files, lines and symbols.

**Binary inspection.** Boot-sector checks, a hex view, ELF headers, sections and symbols, in the window
or with `pyxforge inspect`.

| | |
|---|---|
| ![A C program stopped at a breakpoint, with its call stack and variables](assets/screenshots/debugger.png) | ![The terminal, with the exit status and duration of each command](assets/screenshots/terminal.png) |
| ![The project graph, coloured by folder](assets/screenshots/graph.png) | ![The Welcome page](assets/screenshots/welcome.png) |

PyxForge comes with 24 themes, on frosted glass or flat:

![The 24 themes](assets/screenshots/themes.png)

## Install

### Windows

[**PyxForge-Beta-Windows-x64.exe**](https://github.com/obstinix/PyxForge/releases/latest/download/PyxForge-Beta-Windows-x64.exe)
installs for your account, without administrator rights. It needs Windows 10 version 1809 or later,
64-bit. There is also a
[portable archive](https://github.com/obstinix/PyxForge/releases/latest/download/PyxForge-Beta-Windows-x64-Portable.zip):
unzip it and run `PyxForge.exe`.

The installer is not code-signed yet, so Windows may show *Windows protected your PC*. Compare the file
with [`SHA256SUMS.txt`](https://github.com/obstinix/PyxForge/releases/latest/download/SHA256SUMS.txt),
then choose **More info › Run anyway**:

```powershell
Get-FileHash .\PyxForge-Beta-Windows-x64.exe -Algorithm SHA256
```

To upgrade, run the new installer. Your settings, projects and toolchains are kept.

### Linux

Build it from source. On Ubuntu or Debian:

```sh
sudo apt-get install gcc libgl1-mesa-dev libx11-dev xorg-dev libwayland-dev libxkbcommon-dev
git clone https://github.com/obstinix/PyxForge.git
cd PyxForge
go build -o pyxforge ./cmd/pyxforge
./pyxforge
```

Go 1.27.5 or later is needed, and a driver with OpenGL 2.1 on either system.

## First steps

1. Start PyxForge. The setup wizard looks for compilers, QEMU and GDB and offers to install what is
   missing. You can skip it.
2. Open a folder, or choose **New project** for a boot sector or a C program that builds as it is.
3. Press `Ctrl+Shift+B` to build and `Ctrl+Shift+R` to boot it in QEMU.
4. Set a breakpoint with `F9` and press `Ctrl+Shift+D` to debug.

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
- Python, JavaScript, Go and Java are debugged at their own debugger's command line, without the call
  stack and variables views.
- Rust programs built for the MSVC target cannot be debugged; the GNU target works.
- Screen readers cannot read the window yet. Everything can be reached from the keyboard.

## Contributing

Bug reports and pull requests are welcome; [CONTRIBUTING.md](CONTRIBUTING.md) explains how to build and
test. Please report security problems privately, as described in [SECURITY.md](SECURITY.md).

## License

[Apache License 2.0](LICENSE). Bundled fonts, icons and theme palettes keep their own licences, listed in
[docs/THIRD_PARTY.md](docs/THIRD_PARTY.md).

Built with [Fyne](https://fyne.io), [Chroma](https://github.com/alecthomas/chroma) and
[creack/pty](https://github.com/creack/pty). Made by [@obstinix](https://github.com/obstinix), with
contributions from [@t7-rehan](https://github.com/t7-rehan).
