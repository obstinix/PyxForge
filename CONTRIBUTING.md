# Contributing

Thank you for helping. Please follow the [code of conduct](CODE_OF_CONDUCT.md), and report security
problems privately as [SECURITY.md](SECURITY.md) describes.

## Build and test

You need Go 1.27.5 or later and a C compiler for cgo: a MinGW-w64 GCC on Windows, or the packages listed
in the [README](README.md#linux) on Linux.

```sh
git config core.hooksPath .githooks   # once: formatting and secret checks before each commit
go build ./cmd/pyxforge
go test ./...
```

Before you open a pull request, run what CI runs:

```sh
go run ./tools/forbidcheck
gofmt -l .
go vet ./...
staticcheck ./...
go test -race ./...
go test -count=1 ./...
```

Many tests drive the real tools: language servers, shells, Git, QEMU, GDB, NASM and compilers. A test
whose tool is missing is skipped, and `go test -json ./... | go run ./tools/testsummary` lists those.
One test opens a real window. It runs with `PYXFORGE_WINDOW_TESTS=1 go test ./cmd/pyxforge`; run it after
changing how PyxForge starts or closes.

`go run ./tools/snapshot -only <name>` draws the interface to PNG files, which helps to review a change to
it.

## What to keep in mind

- PyxForge has no web technology in it: no HTML, CSS, JavaScript or webview.
- It works offline. Anything that uses the network is something the user asked for.
- Opening a project runs nothing from it. Builds, hooks and language servers that can run its code wait
  until the user trusts the folder.
- Every action is a command, so that the palette and the keyboard reach it. See
  [docs/KEYMAP.md](docs/KEYMAP.md) before adding a key.
- Colours, sizes and spacing come from `internal/ui/theme`; see [docs/DESIGN_SYSTEM.md](docs/DESIGN_SYSTEM.md).

[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) is a tour of the packages.

## Commits

One change per commit, with a [Conventional Commits](https://www.conventionalcommits.org) title such as
`fix(editor): keep the selection after undo`. Say why in the body when it is not obvious.

Dependencies are updated by hand. Actions are pinned to a commit, with the version in a comment.
