# PyxForge privacy policy

Effective 2026-12-01. This policy covers the PyxForge desktop application, however it was
installed (Microsoft Store, installer, portable archive or built from source).

## The short version

PyxForge collects no personal information. It has no account, no telemetry, no analytics, no
advertising and no crash reporting to anyone. Everything it keeps stays on your computer.

## What stays on your computer

- Your settings, recent files and folders, window layout, workspace state and Forge Notes.
- Toolchains PyxForge installs for you, in its own folder under your user profile.
- Logs and crash reports, written to PyxForge's folder under your user profile so you can read
  them or attach them to a bug report yourself. PyxForge never sends them anywhere.

Your projects are your own files. PyxForge changes them only when you edit, build, run or use
Git on them.

## When PyxForge uses the network

Only for these, and only when you ask:

| What | When | Where it connects | What is sent |
|---|---|---|---|
| Check for updates | When you choose Check for Updates, or once a week if you turned that on (off by default; not offered in the Microsoft Store copy, which the Store updates) | `api.github.com` | A standard request for the latest PyxForge release; no identifier of you or your computer |
| Install a toolchain | When you click Install in the setup wizard or the Dependency Manager | The toolchain publisher's download address, shown before you install (for example GitHub or the Python, Java and Go download sites) | A standard download request |
| Git | When you clone, fetch, pull or push, or turn on fetching in the background | The Git remotes you configured | What Git itself sends |
| Programs you run | When you build, run, debug or use the terminal | Wherever those programs connect | PyxForge does not add anything |

Requests go directly from your computer to those services; their own privacy policies apply to
what they receive (for example, GitHub's for update checks and downloads from GitHub).

## Children

PyxForge is a development tool and is not directed at children.

## Changes

Changes to this policy are made in this file in the PyxForge repository, with their date, and
are visible in its history.

## Contact

Open an issue at <https://github.com/obstinix/PyxForge/issues>, or contact the maintainer through
<https://github.com/obstinix>.
