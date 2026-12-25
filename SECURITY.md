# Security

## Reporting a vulnerability

Please do not open a public issue. Write to [@obstinix](https://github.com/obstinix) through the contact on
that GitHub profile, with the PyxForge version (`pyxforge version`), your system, and the steps or the
file that show the problem. You should have an answer within a week. Fixes are credited in the release
notes unless you prefer otherwise.

## Supported versions

The latest release, which is the 3.2 Beta, gets security fixes.

## Scope

PyxForge runs programs and reads files for you, so these matter most:

- a project, file or repository that makes PyxForge run code before you trusted its folder;
- a path that leaves the project folder where PyxForge promises to stay inside it;
- a toolchain or update that is installed without its checksum being verified;
- a file, or output from a terminal, debugger or QEMU, that crashes or hangs PyxForge.

Problems in the tools PyxForge starts (compilers, QEMU, GDB, Git, language servers) belong to those
projects.

## Release files

Each release carries SHA-256 sums, an SBOM and signed build provenance:

```sh
gh attestation verify PyxForge-Beta-Windows-x64.exe --repo obstinix/PyxForge
```
