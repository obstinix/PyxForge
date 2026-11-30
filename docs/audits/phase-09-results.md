# Phase 9 results: the look (owner review F9 type, F10, F11, F12, the Crimson gap)

2026-11-30, `main` from `ea93b03`. The plan and the review of the screens before it are in
[`../design/PHASE9_PLAN.md`](../design/PHASE9_PLAN.md). Measured on Windows 11, Intel Core
Ultra 9 275HX.

## Done

| Prompt | Built | Files | Proof |
|---|---|---|---|
| 9.1 Glass by default (D26) | The sidebars, ribbon, dock, header, tab rows and status bar are tinted glass (0.55–0.75, default 0.62) with a 1 px highlight and shade; editor, terminal and hex text sit on a 0.88 plate. A config without a material key gets glass; an explicit Flat is kept. Settings: Material, Blur strength, Glass intensity, Highlight | `internal/ui/theme/material.go`, `internal/ui/kit/surface.go`, `internal/ui/shell/material.go` | `TestGlassIsDefault`, `TestGlassSettings`, `TestGlassContrast` (every theme, two window sizes, over a busy editor) |
| 9.2 Type | Inter 13 for the interface, JetBrains Mono 14 at line height 1.5 for the editor and 13.5 for the terminal, Geist SemiBold for display. One scale (11 / 12 / 13 / 15 / 20 / 28), weights 400 / 500 / 600. UI, Editor and Terminal font pickers, with any `.ttf` in PyxForge's `fonts` folder; changes apply live | `internal/ui/theme/fonts.go`, `metrics.go`, `internal/ui/shell/fonts.go` | `TestFontsApplyLive`, `TestLoadFontDir` |
| 9.3 Themes | 24: the five house themes on one ladder of surfaces, borders and states; Pure Black, High Contrast Dark and Light; 17 community themes (Catppuccin ×4, Rosé Pine ×3, Tokyo Night ×2, Kanagawa ×3, Gruvbox Material, Everforest, Nord, Oxocarbon, Carbonfox), each with its own accent and 16 ANSI colours. The picker is a grid of preview cards grouped by family, arrow keys move, focus previews live | `internal/ui/theme/build.go`, `community.go`, `internal/ui/shell/themepicker.go`, `settings.go` | `theme` tests (4.5:1 body, 3:1 secondary, every theme and accent), `TestComponentContrast`, `TestThemePreviewOnFocus` |
| Status shapes (the Crimson gap) | A terminal session's state is a shape as well as a colour: a filled dot running, a check succeeded, a cross failed, a ring detached | `internal/ui/shell/termrail.go` | `TestStatusShapes` |
| 9.4 Ambience | A procedural low-poly background, drawn on a worker at a quarter of the window's size, blurred, redrawn 150 ms after a resize; presets Aurora to Midnight and None, a custom image, drift (at most 10 fps, paused unfocused or under Reduce Motion). **Optional and off by default** at the owner's review of 2026-11-30: Settings › Appearance › Low-Poly Background. Off, nothing of it is drawn, kept or timed | `internal/ui/ambience`, `internal/ui/shell/backdrop.go` | `TestBackdrop`, `TestAmbienceKeepsContrast` (every preset under every theme, its darkest and lightest pixel), `TestFacetsShow` |
| Dialogs | About, the setup wizard, confirmations and every other dialog in one frame: a title row with a close button that answers as Cancel, the body on a plate, buttons right-aligned | `internal/ui/shell/dialogframe.go`, `escdialog.go` | `TestDialogFrame` and the existing dialog tests |
| Empty states | A low-poly medallion per kind (its icon in the middle, its own stone from the icon's name), a larger one on the empty editor; it gives way in a short dock | `internal/ui/kit/facet.go`, `internal/ui/shell/panels.go` | `TestFacetMedallion` (icon at 3:1 on every facet it covers, every theme) |
| `docs/THIRD_PARTY.md` | Every font, icon set and palette with its licence; the packages ship them | `docs/THIRD_PARTY.md`, `third_party/`, `tools/winpkg`, `tools/linuxpkg` | `winpkg` and `linuxpkg` tests |

## Root causes found on the way

- **The facets did not show.** The first contrast guard let the backdrop only darken from the
  base: two grey levels of range under the glass. Each theme now has a measured limit
  (`ambience.Room`): how far toward the text a grey may go before any text on any pane falls
  under 4.6:1.
- **Some review renders were stale.** The snapshot tool's `-only` took one name, so a list
  rendered nothing and the old files were measured. It takes a list now, and waits for the
  backdrop before capturing.
- **Built themes' floating glass.** A lighter Overlay (Nord, Catppuccin) let a bright editor
  through: primary text at 3.9:1 on Settings' bare glass. Their tint is thickened to the contrast
  it needs (0.62–0.82); the house themes keep D21's.
- **Status colours on Raised.** A danger button's label is error-coloured text on Raised, which
  the builder had not fitted against.
- **Closing Settings dropped the backdrop's theme hook**, and the Welcome page's: Settings
  cleared every appearance hook. Window-long views now register where Settings does not clear.
- **The packages copied Syne's licence**, removed with the font: the packaged build would have
  failed. They ship Inter's and the palettes' licences.
- **Tests and the default glass.** Every surface a test opened captured the window in software
  for the refraction band (the shell tests passed ten minutes under `-race`); the backdrop's and
  the fonts' background work ran on workers under Fyne's test driver. Tests skip the capture
  (`kit.SkipRefraction`, back on in `TestGlassContrast`), test shells without a queue leave the
  backdrop undrawn, `SetFonts` writes nothing when nothing changes, and the Explorer's tests let
  a listing finish inline.

## Deviations

- **The low-poly background is off by default**, where the prompt asked for Aurora on a fresh
  install: the owner's review of 2026-11-30. Glass itself is on.
- **17 community themes**, not 18: the plan's count was wrong.
- **Ligatures cannot be turned off**: Fyne's text shaper exposes no OpenType features.
- **Blur radius is a three-step slider** (Subtle, Normal, Strong), as D21's floating blur was.
- **Branch:** `main`, as the owner chose for 3.1.

## Numbers

Each start opens this repository with the owner's saved state, measured from outside
(`PYXFORGE_STARTUP_TIME`): the window shown, the working set 10 s in, the CPU used from 10 s to
20 s, and every stall the watchdog reported. The Phase 8 build (`ea93b03`) was measured again the
same day, alternating with Phase 9's, because the same machine and workspace no longer give
Phase 8's published 1.36 s.

| Measure | Phase 8 build, today | Phase 9, low-poly off (default) | Phase 9, low-poly on |
|---|---|---|---|
| Launch, window shown (start-up screen's 950 ms minimum included) | 2.08–2.16 s | 2.15–2.27 s | 2.15–2.24 s |
| Working set 10 s after start | 253–256 MB | 264–275 MB | 312–319 MB |
| Idle CPU, 10 s to 20 s, of one core | 0.6–3.9 % | 0.9–1.9 % | 1.1–4.7 %, about 2 % typical |
| Stalls over 200 ms | one of 1,143 ms, first start after a build | one of 284 ms, first start after a build; none after | none |

Readings taken while something outside PyxForge loaded the machine (26 % idle CPU with the
background off) are left out. Phase 9 costs about 50 ms of start and 11 MB (Inter's faces and
24 themes); the low-poly background about 48 MB more while it is on: Fyne scales a picture to the
window's device pixels on the CPU and keeps that copy for its texture. A redraw with nothing
changed is skipped, so it is drawn once at start, not four times.

## Gate 9

| Check | Result |
|---|---|
| A fresh install: glass on, Inter and JetBrains Mono, the default theme | `TestGlassIsDefault`, `TestFontsApplyLive`; the low-poly background off, at the owner's review (`TestBackdrop`) |
| Contrast, editor plate and status dots included | `theme` tests, `TestComponentContrast`, `TestAmbienceKeepsContrast`, `TestGlassContrast`, `TestFacetMedallion`, `TestStatusShapes` |
| Fonts, themes and ambience apply live | `TestFontsApplyLive`, `TestThemePreviewOnFocus`, `TestBackdrop` |
| `docs/THIRD_PARTY.md` complete | Every font, icon set and palette, each licence in `third_party/` and in the packages |
| Static checks | `gofmt`, `go vet`, `staticcheck` clean |
| `go test -race` | Windows 11 and Ubuntu under WSL clean at `980f750` (no data races; WSL's one timing failure fixed and re-run) |
| Renders of every screen family in every theme | 1,157 renders, looked at as contact sheets per family; `lowpoly-*` show the background on |
| Idle CPU under 2 % | Met with the default settings; with the low-poly background on, about 2 %, sometimes above |
| Launch under 1.5 s | **Not met**: 2.2 s, as the Phase 8 build measures today too (see Known issues) |
| The packaged build by hand | The owner's |

## Known issues

- **Launch takes about 2.2 s** on this workspace with the owner's saved state, against a 1.5 s
  budget. The Phase 8 build measures the same today, so Phase 9 did not cause it (it adds about
  50 ms); what grew since Phase 8's 1.36 s is not yet found.
- **The low-poly background costs about 48 MB while on**, a window-sized copy for Fyne's texture.
- With the low-poly background off, glass over the base colour reads close to Flat on dark
  themes, apart from the panes' edges; that is the quiet default the owner asked for.
- Opening a glass surface captures the window for its refraction band (a framebuffer read on
  the GPU); the stall watchdog reports none over 200 ms, but it is the one per-open cost glass
  adds.
- The Welcome page's medallion and every empty state's are drawn in software at 3× samples
  each time they are laid out at a new size: a few milliseconds.
