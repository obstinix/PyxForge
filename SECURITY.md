# Security policy

## Supported versions

PyxForge is in Beta. Security fixes go into `main` and the next release; there are no
maintenance branches.

| Version | Supported |
|---|---|
| 3.1 Beta (`3.1.0-beta.N`) and `main` | Yes |
| 3.0 release candidates and older | No: update to the latest release |

## Reporting a vulnerability

**Please do not open a public issue for a security problem.**

Report it privately to the maintainer, [@obstinix](https://github.com/obstinix), through the
contact on that GitHub profile, with:

- what the problem is and what an attacker could do with it;
- the PyxForge version (`pyxforge version`) and the operating system;
- the steps, file or repository that reproduce it.

You should get an answer within a week. Once a fix is ready, it is released and the report is
credited in the release notes, unless you prefer otherwise.

## What is in scope

PyxForge runs programs and reads files on your behalf, so these matter most:

- a project, a file in it, or a Git repository's configuration that makes PyxForge run code
  before the folder is trusted (PyxForge asks before running a project's builds, machine, hooks
  and Git programs in a folder you have not trusted, and starts no language server there that can run
  the project's code);
- a path that escapes the project folder where PyxForge promises to stay inside it;
- a toolchain or update download that is installed without its checksum being checked;
- a crash or hang that a file, a terminal's output, a debugger's or QEMU's reply can trigger.

Problems in the tools PyxForge runs (compilers, QEMU, GDB, Git, language servers) belong to those
projects.

## How PyxForge is built

Release programs are built twice and must come out byte-identical; Windows releases carry an
SPDX SBOM and signed build provenance (`gh attestation verify <file> --repo obstinix/PyxForge`).
Every push runs `govulncheck`, and the parsers of outside input are fuzzed nightly.
