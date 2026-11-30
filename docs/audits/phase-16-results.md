# Phase 16 results: the suite with the network cut

2026-12-01. The roadmap's "Open": "Offline test job: a CI job that runs the suite with the network
cut". PyxForge works offline (no account, no telemetry, nothing fetched unless asked), so its
tests must pass offline too: a test that reached the internet, or a feature that quietly needed
it, would otherwise pass on a connected runner.

## Done

| Item | Built | Files | Proof |
|---|---|---|---|
| The cut | `offline-test.sh` runs a command in a network namespace of its own with only the loopback interface up, so the tests' own servers on 127.0.0.1 (QMP, the GDB stub, Git, update and toolchain download servers) work and nothing else does. Before the command it proves the cut: a request to the Go module proxy must fail, or the script stops (exit 97). Go is kept off the network (`GOPROXY=off`). An unprivileged user namespace where the system allows one (WSL, desktops); otherwise `sudo unshare --net`, with the command run as the calling user again through `runuser` | `.github/scripts/offline-test.sh` | WSL run below |
| The CI job | `Go (Ubuntu, network cut)`: installs the tools the Linux job installs (QEMU, GDB, NASM, clangd, zsh, fish), downloads the modules and builds every test with the network up, then runs `go test ./...` in full through `offline-test.sh` | `.github/workflows/ci.yml` | The CI run on this commit |
| It stays | `TestOfflineJobRunsTheWholeSuite`: the job exists, runs `go test ./...` without `-run` or `-short` through the script, and the script still cuts the network, brings loopback up, proves the cut and keeps Go off the network | `tools/workflowcheck/offline_test.go` | `go test ./tools/workflowcheck` |

## What the cut found

Run under WSL (Ubuntu 24.04) at `90a7dbd`, through the script as CI calls it: every package passed
except `internal/ui/graphview`'s `TestDrawNeverStalls`, a timing test that fails on GitHub's
connected runners too; it is fixed in `99ad065` (see that commit). No test needed the internet.

## Known issues

- The job is Linux only: Windows has no network namespace a CI step can make; the Windows job
  runs connected.
- The sudo path (GitHub's Ubuntu runners restrict unprivileged user namespaces) can only be
  exercised on the runner; the unprivileged path was run under WSL.
