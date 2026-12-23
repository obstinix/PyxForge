# Contributing to PyxForge

Thank you for helping. Everyone taking part follows the [code of conduct](CODE_OF_CONDUCT.md);
security problems are reported privately, as [`SECURITY.md`](SECURITY.md) explains, never in a
public issue.

## Branches

`main` is the only long-lived branch. The maintainer commits to it directly in small, verified
increments. Contributors open a pull request against `main`.

## Before you commit

Enable the shared pre-commit hook once per clone:

```sh
git config core.hooksPath .githooks
```

It blocks forbidden web technology, unformatted Go, local environment files and, when
[gitleaks](https://github.com/gitleaks/gitleaks) is installed, anything that looks like a secret.

Then run the same checks CI runs:

```sh
go run ./tools/forbidcheck
gofmt -l .
go vet ./...
staticcheck ./...
go test -race ./...
go test -count=1 ./...                       # also without the race detector: it slows timing
```

The integration tests run real language servers (clangd, gopls, rust-analyzer), shells, Git, QEMU, `qemu-img`, GDB, NASM, rustc and Clang when
they are installed. A package whose tests all skipped still prints `ok`;
`go test -json ./... | go run ./tools/testsummary` lists every skipped test with its reason, as
CI does in a notice on each run. [`docs/INSTALL.md`](docs/INSTALL.md)
lists how to install them.

One test opens PyxForge's real window, so it runs only when asked: set `PYXFORGE_WINDOW_TESTS=1`
and run `go test ./cmd/pyxforge`. Run it after a change to how PyxForge starts or closes; CI runs it
on Linux.

The application icon is drawn in `internal/ui/brand/icon.svg`; after changing it, run
`go run ./tools/appicon` (a test fails while the rendered PNG and `.ico` are out of date). The
Windows installer is built with `go run ./tools/winpkg -version <version>`, described in
[`docs/INSTALL.md`](docs/INSTALL.md#windows-installer-and-portable-archive).

## Dependencies

No bot opens pull requests in this repository: dependency updates are made by the maintainer,
tested with the checks above and committed to `main` like any other change. What keeps them
visible:

- every push runs `govulncheck` on Linux and Windows, failing on a known vulnerability that
  PyxForge's code reaches;
- the weekly Dependencies workflow (`.github/workflows/dependencies.yml`) runs `govulncheck`
  again, so a vulnerability published since the last push shows up, and lists every Go module
  and pinned action with a newer release in its summary (`go run ./tools/depreport` prints the
  same list locally);
- GitHub's Dependabot alerts report vulnerable dependencies on the repository's Security tab;
  Dependabot's version and security-update pull requests are off.

Actions are pinned to a full commit SHA with the version in a comment (`tools/workflowcheck`
fails otherwise); to update one, take the SHA its new release tag points to.

## Rules that are not negotiable

- **No web technology in the application.** No HTML, CSS, JavaScript, TypeScript, npm, Electron,
  Tauri, WebView, CodeMirror or Monaco outside `docs/`. `tools/forbidcheck` enforces
  this in CI.
- **The editor is PyxForge's own** (`internal/ui/codeedit`, decision D16), and so is the
  terminal (`internal/pty`, `internal/vt`, decision D17). Neovim was removed; do not add
  features that need it.
- **Offline first.** No network request at startup; networked features are optional and off
  until the user enables them.
- **No fake data.** A panel whose tool is not built says so; nothing invents values.
- **Secrets never enter the repository.** No tokens, keys or `.env` files. A committed secret is
  treated as compromised and rotated.
- **Design values come from the design system.** Read
  [`docs/design/DESIGN_SYSTEM.md`](docs/design/DESIGN_SYSTEM.md) before changing UI.
- **Every action is a command** in `internal/command` before it gets a keybinding, and shell
  keybindings are Ctrl+Shift chords only ([`docs/architecture/KEYMAP.md`](docs/architecture/KEYMAP.md)).

## Commit messages

One meaningful, completed change per commit, in Conventional Commits form:

```text
<type>(<area>): <what changed>
```

Types: `feat`, `fix`, `docs`, `build`, `ci`, `test`, `chore`. Areas in use include `editor`,
`terminal`, `build`, `problems`, `git`, `qemu`, `debug`, `inspect`, `snapshot`, `proc`,
`security`, `workspace`, `keys`, `cli`, `doctor`, `release`, `ui` and `theme`. The body explains why, and how the change was verified.

## Tests

Tests must be able to fail. UI behaviour is tested with Fyne's test driver; parsers and services
with table tests and golden cases ported from the 2.x Rust tests.
