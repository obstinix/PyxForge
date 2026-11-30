# Phase 15 results: launch under 1.5 s

2026-12-01, `main` from `0ec1c77`. The roadmap's "Next": launch took 2.2 s against the 1.5 s
budget of owner review gate 7, on the Phase 8 build too.

## What the time was

Measured with `PYXFORGE_STARTUP_TIME=1` (the time from `main` to the main window shown, on
stderr), warm, on this workspace with the owner's saved state, five starts each:

| Part | Time |
|---|---|
| Before the start-up screen (appearance, the command line, tool paths) | 8 ms |
| The screen's window and the event loop starting, until the first step runs | about 190 ms |
| Locating toolchains (the one step, off the UI thread) | 75–85 ms |
| The screen's minimum: its 800 ms entrance and 150 ms to read it | 950 ms from its start |
| Building the main window (`shell.New`, the workspace, its files) | 285–310 ms |
| Showing it | 85–110 ms |

The main window was built only after the minimum was up, so its 300 ms came on top of it: about
1.53 s warm. The 2.2 s measured in Phase 9 was a first start after a build, when Windows
Defender scans the new program; a first start still takes about 2.1 s.

## Done

| Item | Built | Files | Proof |
|---|---|---|---|
| The window is built while the screen holds still | `splash.Options.Prepare` runs on the UI thread once the steps are done and the entrance has played (at once with motion reduced, and never later than the entrance and half a second); `main` builds the main window there and shows it when the minimum is up. The entrance is never interrupted; the building takes the place of the moment to read | `internal/ui/splash/splash.go`, `cmd/pyxforge/main.go` | `TestPrepareRunsBeforeDone`, `TestEnteredWithReducedMotion`, `TestRunsEveryStep` |

## Gate

| Check | Result |
|---|---|
| Launch under 1.5 s, warm | **Met**: 1.40–1.43 s over five starts (was 1.51–1.59 s) |
| No stall over 200 ms in the first 10 s | None reported |
| `go vet`, staticcheck, `go test` and `go test -race` on Windows 11 and Ubuntu under WSL | See the gate commit |

## Known issues

- A first start after installing or building is about 2.1 s: Windows scans the new program.
- Building the main window still takes about 300 ms on the UI thread; with the screen's minimum
  it no longer adds to the start, but a shorter entrance would show it again.
