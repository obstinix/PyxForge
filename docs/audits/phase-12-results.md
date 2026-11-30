# Phase 12 results: graph symbols and linker-script links

2026-11-30, `main` from `a94a672`. The first item of the 3.1 roadmap's "Planned later". Decision
[D32](../ARCHITECTURE_DECISIONS.md). Measured on Windows 11, Intel Core Ultra 9 275HX.

## Done

| Item | Built | Files | Proof |
|---|---|---|---|
| One definition scanner | The Outline's scanner is `internal/outline`, shared by the Outline panel and the graph | `internal/outline`, `internal/ui/shell/workbenchpanels.go` | `TestScan`, `TestScanOutline` |
| Symbol nodes | `Options.Symbols`: each code file's definitions as nodes it "defines"; capped at 300 a file and 50,000 in all; a symbol node is named by its symbol | `internal/graph/symbols.go`, `graph.go` | `TestSymbols` |
| Calls between files | A C call or an assembly `call`/jump to a name defined in exactly one other file; none within a file | `symbols.go` | `TestSymbols` |
| Linker scripts | `.ld`/`.lds`: `INCLUDE`, `INPUT`, `GROUP`; objects in input-section descriptions to their single source (or the one beside the script); `ENTRY` to its symbol; comments skipped; unresolved objects listed | `internal/graph/linkscript.go`, `parse.go`, `resolve.go` | `TestLinkerScript`, `TestSymbols` |
| The Graph view | A Symbols switch under Filters (off by default, saved with the view); the graph is built with symbols only while they show, again on a worker when files change; the Local Graph follows; the count says nodes when symbols are in it | `internal/ui/graphview`, `internal/ui/shell/graphhost.go` | `TestGraphSymbols` |

## Numbers

| Measure | Result |
|---|---|
| Building this repository's graph | 173 ms (753 files, 700 links); with symbols 224 ms (4,008 symbols, 4,709 links) |

## Deviations

- **Symbols come from the static scanner, not a language server** (D23 had left a server open):
  every project gets them, with or without one installed.

## Gate

| Check | Result |
|---|---|
| Graph, outline and shell tests | Pass |
| Renders | `graph-symbols-linker-script-smoked-kraft` (every link of the test project), `graph-symbols-repo-smoked-kraft`, looked at |
| Static checks, `go test -race` on Windows 11 and Ubuntu under WSL | See the gate commit |

## Known issues

- A call through a function pointer or a macro, or to a name defined in two files, links nowhere.
- The controls panel can cover the leftmost nodes; the graph fits the whole view behind it.
