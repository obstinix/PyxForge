# PyxForge roadmap

PyxForge 3.0 replaced the 2.x stack (a Rust core with a VS Code extension and a Tauri shell,
removed from the tree by decision D19; it is in git history up to `fd193a2`) with one native Go
and Fyne program. Each phase lists the evidence that it is done: a test, a command or a recorded
check, never only the presence of code. Per-feature status by platform is in
[`FEATURES.md`](FEATURES.md); where things stand day to day is in
[`PROJECT_STATE.md`](PROJECT_STATE.md); the 2.x roadmap and its documents are in
[`archive/2.x/`](archive/2.x/README.md).

Status as of 2026-12-01.

## Done

| Phase | Scope | Evidence |
|---|---|---|
| 1–2 | Design system, workbench shell, command palette, keyboard policy (K2), themes: four palettes with two accents and a System mode, flat surfaces (D18) | `TestContrast`, `TestKeyboardPolicy`, `TestKeymapDocumentsEveryChord`, `TestFlatOverlays`; review renders (`tools/snapshot`) |
| 3 | The editor. First an embedded Neovim (2026-10); since D16 PyxForge's own: a document model with undo and encodings (`internal/textbuf`), Chroma highlighting (`internal/syntax`), the editor widget (`internal/ui/codeedit`) and a language-server client (`internal/lsp`). Neovim was removed on 2026-11-24 | `TestNativeEditorInTheShell`, `TestNativeEditorLanguageServer`, `TestClangd`, `TestUTF16RoundTrip`, `TestLargeFileFrameTime` |
| 4 | Core tools: `pyxforge.toml` (2.x compatible), build profiles with streamed output and Stop, GNU, Cargo, SARIF and GCC JSON diagnostics, Problems with navigation and inline editor diagnostics, the Terminal panel on PyxForge's own pseudo-terminal and emulator (D17), Git (status, diff, stage, commit, branches, stash), workspace persistence, an explorer that follows the disk | `TestBuildProblemsInTheEditor`, `TestTerminalSessions`, `TestShellSession`, `TestGitBranchesAndStashes`, `TestWorkspaceStateRestores` |
| 5 | Systems tools: QEMU launch with serial output, QMP and the monitor, GDB/MI debugging, registers, flags, memory, real-mode disassembly, hex, boot-sector map, ELF summary, machine snapshots (qcow2 overlay) and diagnostic snapshots | `TestDebugSessionInTheShell`, `TestSnapshotsInTheShell` (real QEMU and GDB), `TestMap*`, `TestReadELF`; `examples/boot-sector` |
| 8 (part) | Hardening: process trees end with PyxForge after a forced exit, shutdown on signals, crash-safe workspace state, path containment, Git configuration that cannot run code, reproducible release builds | `TestChildrenDieWithAKilledParent`, `TestRepositoryConfigCannotRunCode`, `TestRunStaysInsideTheProject`, `tools/release`; [`INSTALL.md`](INSTALL.md) |
| 9 | Everyday workflow: Run and Debug Current File for C, C++, Rust, Go, Python, JavaScript, Java and NASM boot sectors; editor breakpoints (F9 or a gutter click) and the stopped line; explorer rename, delete to the Recycle Bin or Trash, context menu; tool versions cached between launches; `pyxforge clean`; merge or rebase a diverged branch, with Continue; New Project presets; Git worktrees | `TestRunCurrentFile`, `TestStopLine`, `TestBreakAtALine`, `TestExplorerContextMenu`, `TestVersionCache`, `TestClean`, `TestCombineByRebaseWithAConflict`, `TestPresetsBuild`, `TestWorktrees` |
| 10 | Distribution: Windows installer and portable archive with MinGit, managed toolchains (GCC, GDB, NASM, binutils, Git; QEMU through its own installer), `.deb` and AppImage, an update check against GitHub Releases that verifies SHA-256 | CI builds the `.deb`, installs and removes it with apt, and runs the AppImage (Ubuntu); `internal/managed` and `internal/update` tests. The Windows installer installs, runs and uninstalls in a clean Windows Server Core container (release workflow, 2026-11-25) |
| 11 (part) | Workspace and editor (master transformation prompt, 2026-11-26): first-start setup wizard, editor tab management (right-click menu, pinned tabs, moving, restored with the workspace), encoding and line endings in the status bar, a side-by-side Git diff (`internal/diff`, Myers' algorithm), Find References and Go to Symbol in File in the palette, split editor groups (D20) | `TestEditorGroups`, `TestNativeEditorLanguageServer`, `TestSetupWizard`, `TestTabsPinAndMove`, `TestEditorTabManagement`, `TestPinnedTabsRestore`, `TestEncodingAndLineEndingNames`, `TestGitDiffView`, `internal/diff` tests |

Verified platforms: Windows 11 x64 and Ubuntu 24.04 x64 (CI and WSL2). macOS is
compile-checked only.

PyxisOS v7 has been built (`make build` as a profile), booted (`-kernel`, after an ELF32 copy) and
debugged (GDB on its symbols) through PyxForge; see
[`cross-project/pyxisos-integration.md`](cross-project/pyxisos-integration.md).

## 3.1: the identity prompt (owner, 2026-11-27; decisions D21–D25)

| Phase | Scope | Status |
|---|---|---|
| 1 | Obsidian-style component kit (`internal/ui/kit`): Button, Switch, SettingRow/Group, SearchField, NavList, Dropdown, Slider; every shell button a `kit.Button` | Done: `TestComponentContrast`, `TestButton`, `TestSwitch`, `TestSettingRowsAndGroups`, `TestSearchField`, `TestNavList`, `TestDropdown`, `TestSlider`, `TestShellUsesKitButtons`; render `kit-gallery-*` in all eight theme and accent combinations |
| 2 | Settings as a modal with categories and search (D22), Terminal > Shell (D24), documentation shipped for Help | Done: `TestSettingsOpensAndCloses`, `TestSettingsKeyboard`, `TestSettingsSearch`, `TestEverySettingHasARow`, `TestShellSetting`, `TestHelpOpensShippedDocs`; renders `settings-*` in all eight combinations. Files & Explorer came with its settings in Phase 7; Machine and Source Control in Phase 14 (D34); Hotkeys became editable in Phase 13 (D33) |
| 3 | Liquid Glass, opt-in, floating surfaces only (D21), after a frame-time spike | Done: spike in `docs/development/liquid-glass-spike.md` (live blur 0.2–3.2 ms a frame); `TestGlassContrast`, `TestFlatIsDefault`, `TestGlassIsOptIn`, `TestFloatMaterial`, `TestGlassRim`, `TestGlassOpens`, `TestPlate`, `TestRefract`, `TestGlassPopups`; renders `palette-glass-*` and `settings-glass-*` in all eight combinations. Floating chrome (3b) PLANNED |
| 4 | Terminal: session rail, splits, QEMU serial and GDB sessions, command blocks (D24), links and Send to Problems | Done: `internal/vt` mark tests, `TestBlocks*`, `TestIntegratedShells` (bash, zsh, fish, PowerShell 7, Windows PowerShell; a shell the machine lacks skips with the reason), `internal/ui/termview` block tests, `TestTerminalCommandBlocks`, `TestSessionRail`, `TestTerminalSplit`, `TestSerialSession`, `TestTerminalLinkResolution`, `TestSendBlockToProblems`; renders `terminal-blocks-*`, `terminal-rail-narrow-*`, `terminal-split-*` in all eight combinations. Prompt jumps are Ctrl+Shift+Up/Down (K2) |
| 5 | Graph view from real imports (D23) | Done: parser tests per language with fixtures in `internal/graph/testdata`, `TestMetrics`, `TestNeighbours`, `TestLayoutDeterministic`, `TestBudgets` (and benchmarks), `TestUpdate`; `internal/ui/graphview` tests (schemes' contrast, filters, groups, zoom and pan, hover dimming, open and pin, keyboard, presets); `TestGraphView`, `TestLocalGraph`, `TestGraphFollowsChanges`, `TestGraphPresetsPersist`; renders `graph-pyxforge-repo-*`, `graph-local-*`, `graph-controls-*` in four themes and three schemes. Symbol nodes and linker-script links done in Phase 12 (D32) |
| 6 | Forge Notes, backlinks, Markdown preview (D25) | Done: `internal/notes` tests (every link form, ambiguous and missing targets, symbols by server and by search, backlinks through renames and deletes on disk, unlinked mentions), `internal/ui/mdview` rendering tests, `TestNoteCommands`, `TestBacklinksPanel`, `TestMarkdownPreview`, `TestNoteShape`, `TestNotesDir`; renders `notes-preview-*`, `backlinks-*` in all eight combinations |
| 7 | Workbench: ribbon, sidebars with icon tabs, Outline, Bookmarks, layouts, machine pill | Done in the 3.1 prompt's Phase 8 ([`audits/phase-08-results.md`](audits/phase-08-results.md)); the ribbon and sidebars refined after Phase 13 ([`audits/phase-13-refinement.md`](audits/phase-13-refinement.md)) |

## After 3.1

| Phase | Scope | Status |
|---|---|---|
| 12 | Graph symbol nodes, calls between files, linker-script links (D32) | Done: [`audits/phase-12-results.md`](audits/phase-12-results.md) |
| 13 | Hotkey rebinding in Settings (D33) | Done: [`audits/phase-13-results.md`](audits/phase-13-results.md) |
| — | The owner's review: ribbon, sidebars as glass cards, menus, a setup wizard that installs | Done: [`audits/phase-13-refinement.md`](audits/phase-13-refinement.md) |
| 14 | Settings › Machine and Source Control (D34) | Done: [`audits/phase-14-results.md`](audits/phase-14-results.md) |
| 15 | Launch under 1.5 s | Done: [`audits/phase-15-results.md`](audits/phase-15-results.md) |

## Open

| Item | What finishes it |
|---|---|
| Language servers beyond clangd | Run the Python, Go, Rust, TypeScript and other servers in `internal/lsp/servers.go` against the editor in CI, as clangd is |
| QEMU PID and uptime | Status bar facts from QMP (the serial port and GDB became Terminal sessions in 3.1 Phase 4) |
| Offline test job | A CI job that runs the suite with the network cut (in progress: the suite passes offline under WSL) |
| macOS | Run the app and the integration tests on macOS before claiming support (decision D5) |
| Accessibility | Screen readers: Fyne has no accessibility API; follow upstream, keep everything reachable by keyboard meanwhile |
| Release | Code signing for the Windows installer and programs (needs a certificate: owner decision); Linux packages tested beyond Ubuntu; the Windows installer on a clean physical machine (a clean container passes) |

## Not planned

| Item | Why |
|---|---|
| AI agents or a coding assistant | PyxForge is an editor and development environment, not an agent-based coding tool (owner, 2026-11-25). The earlier design, [ADR 0007](architecture/0007-agents.md), is kept as a record only |

## Principles kept

Offline after setup, no telemetry, no web technology in the application (`tools/forbidcheck`),
every external tool run with argument arrays and never through a shell, and nothing executed on
opening a project.
