# Phase 14 results: Settings › Machine and Source Control

2026-11-30, `main` from `e81b8a4`. The roadmap's "Next": Settings pages for the machine (QEMU)
and source control. Decision [D34](../ARCHITECTURE_DECISIONS.md).

## Done

| Item | Built | Files | Proof |
|---|---|---|---|
| This project's machine | Settings › Machine says what pyxforge.toml boots, on which QEMU, with how much memory and which GDB port; Set Up Machine… changes it, Open Folder… without a project, the file's problem when it does not load | `internal/ui/shell/settingsmachine.go` | `TestMachineSettings` |
| Accelerator | None (emulation) by default; Windows Hypervisor Platform on Windows, KVM on Linux, passed as `-accel`; one saved on the other system is not used | `internal/qemu/qemu.go`, `settingsmachine.go`, `machine.go` | `TestDefaultsArgs`, `TestMachineSettings` |
| QEMU window | Off passes `-display none`: the serial port in the Terminal is the output | `qemu.go`, `settingsmachine.go` | `TestDefaultsArgs` |
| The project keeps its own | `extra_args` that choose an accelerator (`-accel`, `-enable-kvm`, `-machine …accel=`) or a display (`-display`, `-nographic`, `-vnc`, `-curses`) win; the shared settings reach both the launch and the command the trust prompt shows | `qemu.go`, `machine.go` | `TestDefaultsArgs` |
| Git identity and first branch | Name, email and first branch are `user.name`, `user.email` and `init.defaultBranch` of `git config --global`, read when the page is shown and written by Save to Git; the file's other settings are kept; an empty field removes its setting | `internal/git/config.go`, `settingsmachine.go`, `settingsmodal.go` | `TestGlobalConfig`, `TestSourceControlSettings` |
| Fetch in the background | Off, or every 5, 15 or 30 minutes: the open, trusted repository's remote, while nothing else talks to it; no pull, no password prompt, a failure only in the Log; stopped at shutdown | `settingsmachine.go`, `gitpanel.go`, `lifecycle.go` | `TestBackgroundFetch` |

## Deviations

- The shared machine settings are for every project; a project overrides them only through its
  own `extra_args`, not through Settings.
- Review renders use an empty Git configuration of their own, so they never show this computer's
  identity.

## Gate

| Check | Result |
|---|---|
| `go vet`, staticcheck | Pass |
| `go test ./...` on Windows 11 | Pass |
| `go test -race ./...` on Windows 11 and Ubuntu under WSL | Pass at `20d53fc`. The first run, at `6700ce4`, found the page reading Git's settings whenever Settings was built (its search index builds every page), with the reply reaching the window from a worker in test shells; it now reads when the page is shown |
| Renders | `settings-machine-smoked-kraft-*`, `settings-source-control-ink-paper-*`, looked at |

## Known issues

- With an accelerator, stepping under GDB can be less exact; the row says so.
- Commit signing is not in Settings.
