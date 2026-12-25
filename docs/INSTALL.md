# Installing PyxForge

PyxForge is one program, both the desktop app and a command-line tool. It uses other tools: an
assembler and a compiler to build, QEMU to boot, GDB to debug. The setup wizard installs most of them
for you, and nothing is downloaded unless you ask for it.

## Windows: the installer

Download `PyxForge-Beta-Windows-x64.exe` from the
[releases page](https://github.com/obstinix/PyxForge/releases) and check it against
`SHA256SUMS.txt` from the same release:

```powershell
Get-FileHash .\PyxForge-Beta-Windows-x64.exe -Algorithm SHA256
```

Every release carries signed build provenance. With the [GitHub CLI](https://cli.github.com/),

```powershell
gh attestation verify .\PyxForge-Beta-Windows-x64.exe --repo obstinix/PyxForge
```

checks that the file was built by this repository's release workflow from the tagged commit.
`PyxForge-Beta-Windows-x64.spdx.json` (an SPDX 2.3 SBOM, attested to the same files) lists what
the installer and the archive contain (PyxForge, its Go modules and the bundled Git) and what
built them, including the C compiler's version.

Run it. It installs for your account only, without administrator rights, into
`%LOCALAPPDATA%\Programs\PyxForge` (choose "all users" on the first page to install into
`Program Files` instead; that needs an administrator). It follows Windows' light or dark mode. It
downloads nothing and runs nothing but PyxForge itself, and only if you leave "Launch PyxForge" ticked
at the end.

It adds a Start menu entry. Three more things happen only when you tick them, and uninstalling takes them
back:

- **Create a desktop shortcut.**
- **Add "Open with PyxForge" to the menu of files and folders in Explorer.** Windows 11 lists it under *Show
  more options* (Shift+F10).
- **Add pyxforge to your PATH, so that any terminal finds it.** The folder goes to the end of your own PATH;
  everything that is there stays as it is. Terminals opened from then on find it. (Not offered when you
  install for all users.)

The installer is not code-signed yet, so Windows SmartScreen may say it "protected your PC":
choose **More info**, check the publisher and file name, then **Run anyway** if the checksum
matched.

What is installed:

| File | What it is |
|---|---|
| `PyxForge.exe` | The desktop app. The Start menu entry and desktop shortcut run it; it opens no console window |
| `pyxforge.com` | The same program as a console app, for `pyxforge doctor`, `pyxforge build` and the other commands in a terminal (Windows runs `.com` before `.exe` when you type `pyxforge`) |
| `git\` | MinGit, Git for Windows' minimal build, unchanged, which the Git panel and the terminal use |
| `LICENSE.txt`, `THIRD-PARTY-NOTICES.txt` | PyxForge's license and the licenses of everything it includes |

PyxForge starts with its Welcome page: a folder, a new project, or a first boot sector to build, boot and
debug. Setup makes `Documents\PyxForge Projects` for your projects, with that example in it.

Bundled: Git (Git for Windows' MinGit). The editor and the terminal are PyxForge's own, so
they and the Git panel work on a PC with nothing else installed. The compilers, GDB, NASM and binutils come as one
download PyxForge installs itself: **Run > Dependency manager…** (also in Settings) installs,
updates, repairs and removes it, in `%LOCALAPPDATA%\PyxForge\toolchains`, without touching
`PATH` or your own installations. The setup wizard offers it on the first start when those tools are
missing. QEMU's official Windows installer needs administrator rights, so the dependency
manager downloads and checks it, then runs it silently into `C:\Program Files\qemu` after
Windows asks you to approve; a QEMU you installed yourself is used as it is and never replaced.
Language servers are still installed by you (below). **Run > Doctor…**
shows which tools were found and where, what each is for, how to get it,
and lets you choose an executable by hand. PyxForge starts and edits without any of them.

Without the PATH box, the command line is `"%LOCALAPPDATA%\Programs\PyxForge\pyxforge.com"`, as in
`"%LOCALAPPDATA%\Programs\PyxForge\pyxforge.com" doctor`.

**Upgrading:** run the newer installer. It finds the existing installation, closes a running
PyxForge (which asks about unsaved files first), and replaces the program files. Settings, themes,
layouts, trusted folders, toolchains and projects are kept, and so are the boxes you ticked.

**Finding updates:** Help > Check for updates… (or `pyxforge update`) asks GitHub Releases
whether a newer version is out, shows its notes, and can download its installer, checked against
the release's SHA-256; it runs it only when you say so. PyxForge contacts nothing on its own
unless you turn on Settings > General > Check for updates automatically, which then asks at
start-up, at most weekly, and only notifies.

**Uninstalling:** in Windows, Settings > Apps > Installed apps > PyxForge > Uninstall. It removes the
program files, the shortcuts, the entries in Explorer's menus and its folder from your PATH, then asks
whether to delete your settings, caches and the toolchains PyxForge installed too (the answer
defaults to No). Projects are never removed.

### Portable archive

`PyxForge-Beta-Windows-x64-Portable.zip` holds the same files plus `examples\boot-sector` and
`PORTABLE.txt`, a one-page guide. Unzip it anywhere and run `PyxForge.exe`; there is nothing to
install or uninstall. Settings still go to
your profile (the folders under [Where PyxForge keeps things](#where-pyxforge-keeps-things)), so
delete those as well to remove every trace.

## Linux

The files whose names end in `linux-x64` on the [releases page](https://github.com/obstinix/PyxForge/releases) are
for Linux on x86-64. They are built and tested on Ubuntu 24.04; `SHA256SUMS-linux.txt` has their checksums
(`sha256sum -c --ignore-missing SHA256SUMS-linux.txt`), and `gh attestation verify` works for them too.

| File | What it is |
|---|---|
| `PyxForge-<version>-linux-x64.deb` | The package: `sudo apt install ./PyxForge-<version>-linux-x64.deb`. It adds `pyxforge` and an entry in the applications menu; `sudo apt remove pyxforge` takes both away |
| `PyxForge-<version>-linux-x64.AppImage` | One file for other distributions: make it executable and run it. Where FUSE is missing, `APPIMAGE_EXTRACT_AND_RUN=1` runs it all the same |
| `PyxForge-Portable-<version>-linux-x64.tar.gz` | One folder: extract it and run `./pyxforge` |

**Upgrading:** install the newer package over the old one. Settings and projects are kept, and removing the package
leaves them too; [Where PyxForge keeps things](#where-pyxforge-keeps-things) lists the folders. Compilers, GDB, NASM
and QEMU come from your package manager: `pyxforge doctor --commands` prints the commands.

## Platforms

| Platform | Status | What has been verified |
|---|---|---|
| Windows 11, x86-64 | Supported | Build, the full test suite, the desktop app (editor, terminal, build, Git, Run and Debug in QEMU), process clean-up after a forced exit |
| Linux, x86-64 (Ubuntu 24.04) | Supported | Build, the full test suite in CI and WSL2, the desktop app under X11 (Xvfb), Run and Debug in QEMU, clean-up after `kill -9` |
| macOS | Coming soon | Tests run in CI and some of them fail |

The desktop app needs Windows 10 version 1809 or later (x64) or Linux, and an OpenGL 2.1
driver: any GPU driver from the last decade. Windows' basic display driver in some virtual
machines and remote sessions only offers OpenGL 1.1; install the GPU vendor's driver there, or
Mesa's `opengl32.dll` (the
[mesa-dist-win](https://github.com/pal1000/mesa-dist-win) build) beside `PyxForge.exe`.

## Tools PyxForge uses

The desktop app edits files and runs a terminal with nothing else installed; each tool below
enables one feature, and PyxForge says what is missing when you use that
feature. `pyxforge doctor` and **Run > Doctor…** check them all.

PyxForge looks for each tool in this order: the path chosen in **Run > Doctor…**, a copy
shipped with PyxForge (Git in the Windows installer), a toolchain PyxForge installed
(Dependency manager), `PATH`, then the folders the tool's own installer uses
(`C:\Program Files\qemu`, `C:\Program Files\Git\cmd`). Builds use the same order. Paths chosen
in Doctor are saved per user in `PyxForge\tools.json` in the user config folder, never in a
project. Programs PyxForge starts (a build's tools, the Terminal's shell) also find the bundled
and installed tools, after your own on `PATH`; nothing outside PyxForge changes.

| Tool | Needed for | Required? |
|---|---|---|
| NASM, a C compiler (GCC or Clang), a linker, Make | Building the profiles in `pyxforge.toml` | What your profiles name |
| QEMU (`qemu-system-x86_64`, also `-i386`, `-arm`) | Run and Debug | For Run and Debug |
| `qemu-img` | Machine states (`snapshots = true`) | Optional |
| GDB (`gdb`, or `gdb-multiarch` for ARM) | Debug | For Debug |
| Git | The Git panel and status bar | Optional |
| clangd, gopls, rust-analyzer, asm-lsp, lua-language-server, pyright, typescript-language-server, taplo, marksman, bash-language-server | Completion, diagnostics, hover, go to definition and rename in the editor | Optional |
| Python, Node.js, Go, Rust (Cargo or rustc), a C or C++ compiler, a JDK 11+, Deno or tsx, PowerShell, Lua, Ruby, Perl, PHP | **Run current file** (Ctrl+Shift+F9), each for its own language | Optional |

### Windows

With the installer, Git is already there. For the compilers, GDB, NASM and
binutils, use **Run > Dependency manager…**, or from a terminal:

```powershell
pyxforge toolchains                          # what PyxForge can install, and what is installed
pyxforge toolchains install mingw-toolchain  # GCC/G++ 16.2, GDB, NASM, binutils, make (276 MB)
pyxforge toolchains install python           # Python 3.14 with pip and venv (16 MB)
pyxforge toolchains install jdk              # Eclipse Temurin JDK 25: javac, java, jdb (141 MB)
pyxforge toolchains install go               # Go 1.27 (79 MB)
pyxforge toolchains verify mingw-toolchain   # check an install; install again to repair it
pyxforge toolchains install qemu             # QEMU 2026-08-11 build (207 MB); Windows asks for approval
```

Each download is pinned to a version and checked against its published SHA-256 before anything
is unpacked; a failed or cancelled install keeps what was there. To use your own tools instead,
install them (below) and choose them in Doctor, or remove PyxForge's with
`pyxforge toolchains uninstall <id>`.

```powershell
winget install --id NASM.NASM --exact
winget install --id MartinStorsjo.LLVM-MinGW.UCRT --exact     # C compiler, linker, make, clangd
winget install --id BrechtSanders.WinLibs.POSIX.UCRT --exact   # GDB, objdump
winget install --id SoftwareFreedomConservancy.QEMU --exact    # QEMU and qemu-img
winget install --id Git.Git --exact
```

The QEMU installer does not add itself to `PATH`; PyxForge also looks in
`C:\Program Files\qemu`. `pyxforge doctor --commands` prints the commands for whatever is still
missing on your machine, for you to review and run.

### Ubuntu and Debian

```sh
sudo apt-get install nasm gcc binutils make clangd git \
  qemu-system-x86 qemu-utils gdb gdb-multiarch
```

The clipboard goes through the window system (Fyne), so no xclip, xsel or wl-copy is needed.

## Build from source

Requirements: Go 1.27.5 or newer (an older Go 1.21+ downloads it by itself) and a C compiler for cgo
(Fyne draws with OpenGL).

On Linux, also install Fyne's build dependencies:

```sh
sudo apt-get install gcc libgl1-mesa-dev libx11-dev xorg-dev libwayland-dev libxkbcommon-dev
```

Then:

```sh
git clone https://github.com/obstinix/PyxForge.git
cd PyxForge
go build -o pyxforge ./cmd/pyxforge     # pyxforge.exe on Windows
./pyxforge doctor
./pyxforge                              # opens the Welcome page
```

### Windows installer and portable archive

On Windows, with Go, a C compiler for cgo, Git and [Inno Setup](https://jrsoftware.org/isinfo.php) 6.6 or later
(`winget install JRSoftware.InnoSetup`):

```powershell
go run ./tools/winpkg -version 3.2.0
```

writes `dist\windows\PyxForge-Setup-3.2.0.exe`, `PyxForge-Portable-3.2.0.zip`, the SBOM
`PyxForge-3.2.0.spdx.json`, `SHA256SUMS.txt` and the staged folder `PyxForge-3.2.0` (a GitHub
release carries them under shorter names: `PyxForge-Beta-Windows-x64.exe` for a beta, `PyxForge-Windows-x64.exe` for a version without one). It:

- builds `PyxForge.exe` (no console) and `pyxforge.com`, each twice, and stops unless both
  builds are byte-identical;
- downloads Git for Windows' MinGit once into the user cache, and stops unless its SHA-256 is
  the pinned one;
- gives each program its icon, its manifest (Windows 10 and 11, no administrator rights, sharp on every
  monitor, long paths, UTF-8) and its version information, with go-winres, and adds every third-party
  license;
- runs the checks: the subsystems, the version information, the manifest, `pyxforge.com version`, the
  bundled Git's version, that no staged program needs a DLL a clean Windows lacks, and that
  the archive holds every required file;
- writes the SBOM from the Go build information recorded in `PyxForge.exe` (the modules
  actually linked), the pinned MinGit download, and `gcc --version`. Its time is
  the commit's, so the same commit gives the same SBOM.

The installer's pictures are drawn by `tools/appicon`, one for each screen scaling.
`.github/scripts/install-check.ps1` installs it, checks every box, installs it over an earlier release and
uninstalls it; the release workflow runs it.

`-no-installer` skips Inno Setup. The installer itself is not byte-reproducible (Inno Setup
stamps the build time); the programs and the portable archive are. The
`.github/workflows/release-windows.yml` workflow runs the same build on a version tag, with a
C compiler pinned by version and SHA-256 (`.github/scripts/install-winlibs.sh`), attests the
build provenance and the SBOM (`gh attestation verify` checks them in the same job), and
attaches the files to a draft release for a maintainer to publish. A draft's files appear
only to maintainers, on the Releases page; the tag's page shows them once the release is
published. To build an existing tag again and attach or check its files, run the workflow by
hand (Actions > Release > Run workflow) with that tag. It uploads only to a release
with none of the files, leaves a complete one alone, stops on a partial one rather than
replacing anything, and then downloads the attached files and checks them against
`SHA256SUMS.txt`; the run's summary lists them. The same workflow builds the Linux files on Ubuntu 24.04, installs
and runs the package on a clean one, and attaches them with `SHA256SUMS-linux.txt`.

### Release builds

```sh
go run ./tools/release -version 3.2.0
```

builds `dist/pyxforge-<version>-<os>-<arch>` with `-trimpath` and an empty build ID, builds it a
second time to check the bytes match, and writes an archive (zip on Windows, tar.gz elsewhere)
with the binary, README, LICENSE and this guide, reads the archive back to check it holds that
binary, and writes a `SHA256SUMS` file (`sha256sum -c` checks it). The version must be a
semantic version such as `3.2.0` or `3.2.0-rc.1`. If any step fails, the files it wrote are
removed. Fyne needs cgo, so each platform is built on that platform; CI builds Windows and Linux
archives on every push and keeps them as workflow artifacts. Nothing is published.

### Linux packages

```sh
go run ./tools/linuxpkg -version 3.2.0 -binary dist/pyxforge-3.2.0-linux-amd64
```

writes `dist/linux/PyxForge-<version>-linux-x64.deb`, a Debian package that installs `pyxforge`
in `/usr/bin` with a desktop entry and icon (depends on libc6, libgl1, libx11-6 and
libwayland-client0; recommends Git; suggests QEMU, GDB, NASM, GCC and make), and
`PyxForge-Portable-<version>-linux-x64.tar.gz`, the same files in one folder, with
`SHA256SUMS-linux.txt`. The same program gives the same bytes. It runs on any system; the
program itself is built on Linux. CI builds both on every push, installs the package with apt,
runs the installed program and removes it again. Install it with
`sudo apt install ./PyxForge-<version>-linux-x64.deb`. With `-appimage` (on Linux x86-64) it also
builds `PyxForge-<version>-linux-x64.AppImage` from the same files, with appimagetool 1.9.1 and
the type2 runtime of 2025-11-08, each pinned by SHA-256 and downloaded once into the user cache;
CI builds it and runs the program inside. Make it executable and run it; where FUSE is missing,
`APPIMAGE_EXTRACT_AND_RUN=1` runs it without mounting.

## First run

```sh
pyxforge doctor                 # which tools were found, and how to get the rest
pyxforge doctor --commands      # the install commands for this platform, to review and run
pyxforge path/to/project        # the desktop app on a project
```

Nothing here uses the network. Syntax highlighting is built in (Chroma lexers, compiled into
the program); completion, diagnostics and navigation come from the language servers you have
installed.

## Where PyxForge keeps things

PyxForge writes nothing into your projects except what your build tools write. Its own files:

| What | Where |
|---|---|
| A folder's layout and open files | user config folder `PyxForge/workspaces` |
| Diagnostic snapshots (at most 50 per folder) | user config folder `PyxForge/snapshots/<workspace>` |
| Machine states (QEMU overlays) | user cache folder `PyxForge/qemu/<workspace>` |
| Programs compiled by **Run current file** | user cache folder `PyxForge/run` |
| Theme and preferences | Fyne's preferences for `io.github.obstinix.pyxforge` (`%AppData%\fyne\io.github.obstinix.pyxforge` on Windows) |
| Tool paths chosen in Doctor | user config folder `PyxForge/tools.json` |
| Toolchains installed by PyxForge (Dependency manager) | `%LocalAppData%\PyxForge\toolchains` on Windows, `~/.local/share/pyxforge/toolchains` elsewhere |
| Their install log, and downloads not yet installed | `logs\toolchains.log` and `cache\downloads` in the same `PyxForge` folder |
| Projects, unless you choose another folder | `Documents\PyxForge Projects` |

The user config folder is `%AppData%` on Windows and `~/.config` on Linux; the user cache folder
is `%LocalAppData%` and `~/.cache`.

PyxForge also leaves an empty `%LocalAppData%\fyne` on Windows. `pyxforge clean` removes caches it can
make again, and what 3.0 pre-releases left behind. The installer's uninstaller offers to delete
PyxForge's folders, never your projects. Without the installer, delete the program and the folders above.

## Troubleshooting

| Symptom | Cause and fix |
|---|---|
| No completion or diagnostics in a file | Its language server is not installed: PyxForge says so once per server, and **Run > Doctor…** lists the servers and how to get them. Editing works without one |
| A file does not open in the editor | It is binary, or neither UTF-8 nor UTF-16 with a byte-order mark: binary files open in a tab of their own, with **Open as text (read-only)** |
| The window does not open on Windows, or closes at once | No OpenGL 2.1 driver (typical of virtual machines and some remote sessions): install the GPU vendor's driver, or put Mesa's `opengl32.dll` beside `PyxForge.exe`. `pyxforge.com` in a terminal still works and prints errors |
| SmartScreen blocks the installer | It is not code-signed yet: **More info**, then **Run anyway** after checking `SHA256SUMS.txt` |
| A tool is installed but Doctor says missing | It is not on `PATH` and not in its usual folder: **Choose…** in Doctor and pick its `.exe` |
| A path chosen in Doctor stopped working | The program moved or was uninstalled; Doctor says so. **Use default** goes back to finding it automatically |
| `pyxforge` in a terminal does nothing | You ran `PyxForge.exe`, which has no console: run `pyxforge.com` (or tick the PATH box in the installer and type `pyxforge`) |
| The window does not open on Linux | No OpenGL: install Mesa (`libgl1-mesa-dri`); under WSL use WSLg |
| "qemu-system-x86_64 is not installed" on Windows | Install QEMU; PyxForge finds it in `C:\Program Files\qemu` even off `PATH` |
| Debug says the GDB port is in use | Another QEMU holds `gdb_port` (1234 by default): stop it, or set another port under `[qemu.debug]` |
| GDB disassembles 16-bit code as 32-bit | GDB uses QEMU's x86-64 register layout; the Disassembly panel and `pyxforge inspect --disasm` decode real mode correctly |
| "no block device can store vmstate" | Machine states need `snapshots = true` under `[qemu]` and `qemu-img` |
| A build error has no file | Linker and tool messages without a source line are listed under the tool's name; select one to see the Build output |

## Safety

Opening a project runs nothing from it: PyxForge reads `pyxforge.toml`, lists files and runs
`git status` with Git's file-system-monitor hook and the repository's own filters disabled. Language servers start for files you
open; one that can run the project's own code (rust-analyzer, gopls, pyright, TypeScript's, asm-lsp,
lua-language-server) starts only in a folder you trust. Build, Run and Debug run the tools `pyxforge.toml` names, with their arguments passed
directly (never through a shell), only when you ask; review that file in a project you did not
write. Builds cannot create their output folder outside the project.
