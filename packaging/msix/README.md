# MSIX and the Microsoft Store

PyxForge goes to the Microsoft Store as an MSIX: Microsoft's recommended format, which the Store
signs and hosts itself, so no code-signing certificate is needed for the Store. (The other route,
an EXE or MSI installer on our own server, would need a certificate from a trusted CA, which
PyxForge does not have yet: #33.)

## Build it

On Windows with Go, a C compiler for cgo, Git and the Windows SDK (for `makeappx.exe`):

```powershell
go run ./tools/winpkg -version 3.1.0 -no-installer
go run ./tools/msixpkg -version 3.1.0 -identity-name "<Name>" -publisher "<CN=…>" -publisher-display-name "<Display name>"
```

`dist\msix\PyxForge-3.1.0-x64.msix` is the package to upload; `dist\msix\layout` is its contents.
The same runs in GitHub Actions: **Actions › MSIX package › Run workflow**, with the version and
the three identity values; the package is kept as the run's artifact.

- **Identity.** `Name`, `Publisher` and `PublisherDisplayName` must match Partner Center's
  Product identity page for the reserved name. Without them, the package carries
  `PLACEHOLDER…` values: it installs for testing, and Partner Center rejects it.
- **Version.** Four numbers, the last 0 (the Store keeps it): 3.1.0 and 3.1.0-rc.1 are both
  3.1.0.0, so an update must raise the first three.
- **Contents.** Exactly the files the installer and the portable archive hold (PyxForge.exe,
  pyxforge.com, the bundled MinGit, licenses and notices), built twice and checked
  byte-identical by `tools/winpkg`, which also checks that no program needs a DLL a clean Windows
  lacks.
- **Manifest.** A full-trust desktop app (`runFullTrust`, the only capability), Windows 10 1809
  or newer (the terminal needs ConPTY), the tile and Store logos drawn from the brand icon, and
  `pyxforge` as a command through an execution alias to the console build, which the package
  holds as `pyxforge-cli.exe` (a manifest can name only `.exe` programs).
- **Updates.** A copy installed as a package does not offer PyxForge's own updates (Store policy:
  apps update through the Store); Check for Updates says the Store keeps it up to date.

## Test it before submitting

With Developer Mode on (Settings › System › For developers), Windows installs the unsigned
layout as a package:

```powershell
Add-AppxPackage -Register dist\msix\layout\AppxManifest.xml
pyxforge version          # through the alias: "…, MSIX package"
# Start menu › PyxForge, then try it
Get-AppxPackage *PyxForge* | Remove-AppxPackage
```

The Windows App Certification Kit (Windows SDK, `appcert.exe`, run as administrator) runs the
Store's local checks on the `.msix`:

```powershell
& "${env:ProgramFiles(x86)}\Windows Kits\10\App Certification Kit\appcert.exe" test -appxpackagepath dist\msix\PyxForge-3.1.0-x64.msix -reportoutputpath $env:TEMP\wack.xml
```

## Submit it

1. Partner Center: create a developer account (individual or company; verification can take
   days), then **Apps and games › New product › MSIX or PWA app**, reserve **PyxForge**.
2. Copy the three identity values from **Product management › Product identity** and build the
   package with them (above).
3. Fill the submission from [`STORE_LISTING.md`](STORE_LISTING.md): pricing (free), properties
   (category Developer tools), the age-rating questionnaire, the package, the listing
   (description, screenshots, privacy policy URL), and the notes for certification with the
   `runFullTrust` justification.
4. Submit for certification. Microsoft certifies it; nothing here claims it will pass.
