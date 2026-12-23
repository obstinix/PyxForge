# PyxForge Design System

The code is the source of truth for values: `internal/ui/theme/`. This document explains the model,
says where the values come from, and records the rules that produced derived ones. Decisions named
here (D2, D18, D21, D26, A1) are in [`ARCHITECTURE_DECISIONS.md`](../ARCHITECTURE_DECISIONS.md).

## 1. Principles

1. **One component system, many token sets.** Widgets read semantic tokens and never branch on
   a theme's name (D2).
2. **Readability first where the work happens.** Code, terminal output, hex and disassembly sit on a
   quiet plate of the theme's base colour, whatever the material around them. The panels are neutral
   frosted glass by default, or flat (Section 9); no glow, neon or gradient mesh anywhere (D18).
3. **The accent marks what matters.** One or two accented things per screen: keyboard focus, the
   active tab of the focused region, the current instruction. Never decoration, and never a
   status that is merely "on" (A1).
4. **Depth from tone, not effects.** Surfaces separated by 1 px rules; one soft shadow, only under
   overlays.
5. **Every value has a source**: a reference, a contrast calculation, or a written rule below.
   `TestContrast` enforces the accessibility rules in code.

## 2. Token model

```text
Selection {palette ID or "system", accent ID}   ← Settings → Appearance, persisted
   │  resolved per OS appearance (System mode)
   ▼
Tokens = Palette (surfaces, text, borders, states, float, status, syntax)
       + AccentSet for the palette's polarity (primary, hover, active, muted,
         focus, selection, border, onPrimary)
   │
   ├── Fyne theme adapter (internal/ui/theme/fyne.go) → every Fyne widget
   ├── PyxForge widgets: theme.Current(), re-read in Refresh on every theme change
   ├── Editor theme: Syntax + Surface → the editor's token colours (internal/ui/codeedit)
   ├── Terminal theme: Surface.Sunken, Text, Syntax/Status → ANSI 16
   └── Diagnostics: Status colours
```

| Group | Tokens | Used for |
|---|---|---|
| Surface | Base, Raised, Sunken, Overlay | panels and editor; rail, tab bars, headers; terminal, status bar, inputs; overlay body |
| Text | Primary, Secondary, Tertiary, Disabled | reading hierarchy |
| Border | Hairline, Strong | panel dividers; inputs and emphasized edges |
| State | Hover, Pressed, Selected | translucent washes over any surface |
| Float | Rim, Scrim, Shadow (+ blur, offset), GlassTint | rim, shadow and glass tint of floating overlays; their flat body is Surface.Overlay |
| Status | Success, Warning, Error, Info, OnStatus | diagnostics, notifications, process state |
| Syntax | Comment, Keyword, Type, Function, Variable, Constant, String, Number, Operator, Attribute, Error | editor and terminal |
| Accent | Primary, Hover, Active, Muted, Focus, Selection, Border, OnPrimary | focus, active markers, primary actions |

Shared metrics (spacing, sizes, radii, type scale) live in `metrics.go` and are the same for
every theme.

## 3. Source key

The house themes were drawn from reference concepts that are not in this repository. The comments
beside the values in `internal/ui/theme/` cite them by these letters:

| Key | Reference |
|---|---|
| SK:n | the Smoked Kraft concept, line n of its description |
| VF:n | the Verdigris Forge concept, line n |
| IG:n | the Ink & Glass concept, line n |
| K | the Ink & Paper concept, measured |
| L, D, M | the 2.x themes and design tokens, in git history |
| computed | measured from the concepts' renders |

The community themes come from their projects' published palettes; see
[`THIRD_PARTY.md`](../THIRD_PARTY.md).

## 4. Rules for derived values

A value marked *rule* or *derived* in the code comes from one of these:

| Rule | Statement | Why |
|---|---|---|
| Alpha ladder | Dark themes: Hover = Text.Primary at 4 %, Selected 8 %, Pressed 12 %, Hairline 8 %. Light themes: black at 4 / 6 / 10 % and hairline 10–12 %. | SK:251 and SK:182 define the ladder for Smoked Kraft; L defines 6 % and 12 % for Ink & Paper. Applying the same ladder keeps states identical in feel across themes. |
| Info = Text.Secondary | Info is neutral except in Verdigris, which has its own secondary sage. | Info is not alarming; colouring it would add a hue with no meaning. |
| Darken to 4.5:1 | Ink & Paper's tertiary `#7e7576` measures 4.25:1 on paper; it is darkened to `#6e6566` (5.37:1). | Tertiary text carries metadata a user must read. |
| Disabled weaker | Disabled text is about 2.7:1 on light themes and the reference placeholder colour on dark ones; `TestContrast` requires it to be weaker than Tertiary. | WCAG exempts disabled text; it must still read as unavailable, not as metadata. |
| Lighten to 4.5:1 | Smoked Kraft clay `#c75a4a` (SK:186) measures 4.17:1; lifted to `#d4685a` (4.96:1). | Errors are read as text in the Problems list. |
| Neutralize | Monochrome takes D's `#8a8f98`/`#5a5f68`, which lean blue, and removes the hue: `#8c8c8c`, `#5a5a5a`. | Monochrome is near-black, white and grey, with no hue. |
| Dark scrim | Black at 45–50 % behind modals on dark themes; ink at 18–20 % on light themes. | It dims enough to read as inactive while overlay text keeps its own contrast. |
| Dark shadow | Overlays on dark themes without their own value use black 60 %, blur 32, offset 12 (Smoked Kraft's SK:217 is 65 %, 36, 16). | One soft shadow, overlays only. |
| Light literals | Ink & Paper colours constants, strings and numbers one sepia `#6b4e2e`. | Restrained, no rainbow, no shared palette across themes. |
| Monochrome syntax | A neutral ramp from Text.Tertiary to white; keywords are white and bold. | Monochrome has no hue to spend; weight separates keywords. |

## 5. Themes

24 themes: the four house themes below, three for contrast (Pure Black, High Contrast Dark and
Light), and community themes (Catppuccin, Rosé Pine, Tokyo Night, Kanagawa, Gruvbox Material,
Everforest, Nord, Oxocarbon, Carbonfox) built from their published colours by `build.go`, which moves
a colour only as far as contrast needs. Polarity decides which accent set applies.

| Theme | Polarity | Base / Raised / Sunken / Overlay | Text primary / secondary / tertiary | Character |
|---|---|---|---|---|
| Smoked Kraft | dark (primary) | `#1c1916` / `#26211b` / `#14120f` / `#221e1a` | `#e8e6e1` / `#b5b0a8` / `#969088` | warm kraft-brown charcoal, chalk text, densest |
| Verdigris Forge | dark | `#111e1a` / `#1f2d28` / `#091612` / `#142822` | `#f4ede2` / `#c2c8c4` / `#8c928f` | oxidized green, cream text, copper operators |
| Monochrome | dark | `#0c0c0c` / `#151515` / `#000000` / `#171717` | `#ededed` / `#a0a0a0` / `#8c8c8c` | true neutral greys over a black well, crisp hairlines |
| Ink & Paper | light (primary) | `#faf9f6` / `#ffffff` / `#f3f3f4` / `#ffffff` | `#1a1c1c` / `#4c4546` / `#6e6566` | warm paper, flat, white chrome, sepia literals |

Signatures. At shell scale the surfaces fill the window, so each house theme must be recognisable
from them alone. Smoked Kraft is warmed toward kraft and Monochrome deepened to true neutrals over
black, because the reference greys of the two were nearly identical. `TestPalettesAreDistinct` keeps
every same-polarity pair of house themes at least ΔE 15 apart, summed over base, raised and sunken.

Each value's source is the comment beside it in `internal/ui/theme/<theme>.go`. Status colours:

| Theme | Success | Warning | Error | Info |
|---|---|---|---|---|
| Smoked Kraft | `#8a9a7b` SK:187 | `#d19a66` SK:185 | `#d4685a` SK:186 lifted | = secondary |
| Verdigris Forge | `#72b896` VF:164 | `#d48243` VF:163 | `#ffb4ab` VF:32 | `#a1d1bf` VF:24 |
| Monochrome | `#10b981` D | `#f59e0b` D | `#ef4444` D | = secondary |
| Ink & Paper | `#2f6b3a` derived | `#8a5300` derived | `#ba1a1a` K | = secondary |

Known overlap: Smoked Kraft's warning amber and the Amber accent share a hue, as they do in the
reference (SK:185 uses amber for both). Warnings always carry an icon, so hue is never the only
signal.

## 6. Accents

Independent of theme (D2). The two hand-made accents have one value set per polarity; the presets
(Graphite, Copper, Azure, Teal, Violet, Moss), a community theme's own accent and a custom colour are
fitted to the theme in use (`accentFrom`), so they keep their contrast in every theme.

| Accent | Polarity | Primary | OnPrimary | Selection | Source |
|---|---|---|---|---|---|
| Crimson | dark | `#e0566a` | `#1a0a0d` | primary at 30 % | derived: lifted until it reads as text (≥ 4.5:1) on every dark Base |
| Crimson | light | `#b0243a` | `#ffffff` | primary at 18 % | derived: deepened until white text reads on it (≥ 4.5:1) |
| Amber | dark | `#f6bb84` | `#2a1400` | primary at 24 % | SK:28, SK:30; borders at 50 % as rendered (computed) |
| Amber | light | `#9a5b13` | `#ffffff` | primary at 18 % | derived from SK amber, deepened for white text |

Measured by `TestContrastReport`, tightest cases:

| Theme + accent | Tertiary / base | Error / base | Accent text / base | On-accent | Focus / raised |
|---|---|---|---|---|---|
| Smoked Kraft + Crimson | 5.53 | 4.94 | 4.76 | 5.22 | 4.34 |
| Smoked Kraft + Amber | 5.53 | 4.94 | 10.30 | 10.31 | 9.39 |
| Verdigris + Crimson | 5.41 | 10.10 | 4.66 | 5.22 | 3.90 |
| Verdigris + Amber | 5.41 | 10.10 | 10.09 | 10.31 | 8.44 |
| Monochrome + Crimson | 5.82 | 5.20 | 5.32 | 5.22 | 4.96 |
| Monochrome + Amber | 5.82 | 5.20 | 11.51 | 10.31 | 10.75 |
| Ink & Paper + Crimson | 5.37 (5.10 on sunken) | 6.14 | 6.31 | 6.65 | 6.65 |
| Ink & Paper + Amber | 5.37 (5.10 on sunken) | 6.14 | 5.14 | 5.41 | 5.41 |

## 7. Typography

One scale. Settings › Appearance › Fonts changes the UI, editor and terminal faces live, and lists any `.ttf` in PyxForge's `fonts` folder.

| Role | Family | Size / weight | Where |
|---|---|---|---|
| UI body | Inter Regular | 13 px, 400 | labels, tree rows, menus |
| UI medium | Inter Medium | 13 px, 500 | tab captions, buttons |
| UI strong | Inter SemiBold | 13 px, 600 | panel and dialog titles, emphasis |
| Micro / caption / small | Inter | 11 / 12 / 12 px | badges, captions, status bar |
| Large | Inter SemiBold | 15 px | dialog titles |
| Heading | Geist SemiBold | 20 px | Settings and Welcome headings |
| Display | Geist SemiBold | 28 px | the start screen's title |
| Code | JetBrains Mono | 14 px, line height 1.5 | editor |
| Terminal | JetBrains Mono | 13.5 px | terminal, registers, hex |

Scale: 11 / 12 / 13 / 15 / 20 / 28; weights 400, 500 and 600 only. Rules: no functional text
below 11 px; wide tracking only on short uppercase labels; body line height at least 1.3. Fyne's `canvas.Text` has no
letter-spacing control, and its shaper exposes no OpenType features, so tracking is not
rendered and JetBrains Mono's ligatures cannot be switched off. Geist SemiBold and the medium and
semibold weights are applied per text object through `canvas.Text.FontSource`, so the theme's
regular font stays the UI face.

## 8. Spacing, sizing, radii

| Token | Value | Source |
|---|---|---|
| Spacing | 4, 8, 12, 16, 24 | 4 px grid |
| Ribbon | 48 | VF:181 |
| Left sidebar | 256 (resizable, 160 at least; double-click the sash for 256 again) | rendered width of every concept's sidebar (computed) |
| Right sidebar | 296 (resizable 220–600, collapsible) | the Verdigris concept's inspector at 1440 px, 291, rounded to the grid (computed) |
| Bottom dock | 220 (resizable, 72 at least; the editor keeps 160) | — chosen so a 640 px window keeps ≥ 300 px for the editor |
| Tab bar | 32 | — fits 13 px text with 8 px padding and a 2 px active marker |
| Status bar | 24 | rendered status bars are 28–32 px; 24 is the denser IDE norm, still 2× the 11 px caption |
| Tree / list row | 24 | SK:251 |
| Palette row | 36 | SK:240 |
| Icons | 16, 20 on the ribbon | the icons' 24 px grid |
| Focus ring | 2 px, Accent.Focus | one width everywhere |
| Radii | controls 4, panels 6, overlays 8 | the concepts' 2 px is too tight for a visible focus ring |

No card-in-card: panels are flush regions separated by hairlines, never boxes inside boxes.

## 9. Material

Settings › Appearance › Material: Liquid Glass (default) or Flat. The reasons are in D26 (docked
panes) and D21 (floating surfaces).

**Flat.** Every surface is opaque. A floating surface is Surface.Overlay with a 1 px Float.Rim and one
Float.Shadow (`kit.Float`); behind a modal the workspace is dimmed by Float.Scrim, never blurred.
`TestFlatOverlays` enforces it for every palette.

**Glass, docked.** The sidebars, ribbon, bottom dock, header, menu bar, tab bar and status bar are
their surface colour at the glass intensity (0.55–0.75), with a 1 px highlight on the top and left and
a 1 px shade on the bottom and right, over the desktop's picture reduced to light and dark and
blurred, the optional low-poly field, or the theme's base. Code, terminal output and hex sit on a
plate of the base colour at 0.88. `TestAmbienceKeepsContrast` and `TestWallpaperKeepsContrast` check
every text colour against the lightest and darkest pixel behind it.

**Glass, floating.** The palette, Settings, dialogs, menus, notifications, tooltips and the editor's
completion and hover boxes:

| Layer (bottom to top) | Value |
|---|---|
| Refraction | the backdrop captured on open, magnified 4 % in a 10 px band at the rim |
| Blur | `canvas.Blur`, radius 12 / 24 / 40 (Subtle / Normal / Strong), corner 8 |
| Tint | Float.GlassTint: Overlay at 62 % (dark house themes), 72 % (Ink & Paper); community themes thicken it until primary text keeps 4.6:1 |
| Shadow | Float.Shadow, outside the surface only (`DropShadow`) |
| Rim | 1 px dark hairline outermost (45 % dark, 16 % light), 1 px specular inside, white 35 % top-left to 8 % bottom-right: the one gradient allowed |
| Plate | `kit.Plate`: opaque Overlay, radius 4, under lists, setting pages, message bodies |
| Motion | 140 ms ease-out from 98 % with the glass fading in; none under Reduce Motion |

Text on bare glass is primary only; anything else moves onto a plate or up to primary (the
Settings page list on glass). `TestGlassContrast` checks it against a busy editor in two window
sizes, every theme and accent.

## 10. Shadows

Only overlays cast a shadow: Float.Shadow, blur 24–36, offset 8–16, drawn with
`canvas.Rectangle.Shadow`. Docked panels never cast one. No coloured or glowing shadows.

## 11. Icons

Lucide line icons, one stroke style (24 px grid, 2 px round strokes), drawn at 16 px (20 px on the
ribbon), coloured with Text.Secondary by default and Text.Primary when active. Icons are never
accented. License and list: `FONT_LICENSES.md`. No emoji anywhere.

## 12. States

| State | Treatment |
|---|---|
| Default | surface colour, Text.Secondary for icons and inactive labels |
| Hover | State.Hover wash; icon and label to Text.Primary |
| Focus-visible | 2 px Accent.Focus ring inside the control's radius; keyboard focus only. Fyne's tree and list cannot draw one per row, so the explorer and the Log list draw it around the whole list (`kit.FocusFrame`) and Fyne marks the row with the hover wash. Fyne's own buttons and menu items show State.Focus, a neutral wash |
| Pressed | State.Pressed wash |
| Selected | State.Selected wash plus a 2 px Text.Primary marker on the leading edge (ribbon entries for visible panels). Choice cards (Settings) show a Text.Primary check badge and a Border.Strong outline; a stroke would read as the focus ring |
| Active tab | In the active region (the one with keyboard focus or last used): Accent.Primary label and 2 px underline. In every other region: Text.Primary label and underline. One tab bar is accented at a time (decision A1); the explorer has no tabs, so while it is active none is |
| Disabled | Text.Disabled; no hover or press response |
| Keyboard activation | Space, Enter and Return activate every PyxForge control; Tab and Shift+Tab move between them in workbench order (ribbon, left sidebar, editor, bottom dock, right sidebar, status bar) |
| Loading | label stays; a determinate bar when progress is known; never a spinner without a label |
| Error / warning / success | Status colour on the icon and the leading marker; text stays Text.Primary |

## 12a. Components

`internal/ui/kit` holds the Obsidian-style controls the shell is built from; `go run
./tools/snapshot -only kit-gallery` draws each in every state.

| Component | Spec |
|---|---|
| `Button` | Default (Raised, 1 px hairline, control radius), CTA (accent fill, the view's one primary action), Ghost (no fill until hover), Danger (error text; hover shows an error outline, since a lighter fill would take the text under 4.5:1), Icon (square ghost, its text is the tooltip). 32 px, or 28 compact. Hover: a State.Hover wash and the strong border; press: one surface step down (Base); a pressed CTA is the accent under State.Pressed (Accent.Active failed 4.5:1 with Crimson on dark). Disabled: every colour at 40 %. The icon is drawn in the label's colour. `TestShellUsesKitButtons` keeps Fyne's button out of the shell |
| `Switch` | 36×20 pill, 16 px knob: accent fill and on-accent knob when on, Sunken with a strong outline and a secondary knob when off. The knob slides over 120 ms, or jumps with Reduce Motion |
| `SettingRow` | title (Body, Primary) and a wrapping description (12, Secondary) with at most one link on the left, the control top aligned on the right, 16 px around; keywords for search |
| `SettingGroup` | optional upper-case caption heading (Tertiary), rows on a Raised card with the panel radius and hairlines between them |
| `SearchField` | Fyne's entry (Sunken well, control radius) with a magnifier, a clear button while there is text, Esc to clear |
| `NavList` | section headings and icon-and-label items; the selected item on a Raised rounded fill; a keyboard cursor with the hover wash and focus ring |
| `Dropdown` | a Default button with the choice and a chevron, as wide as its longest option |
| `Slider` | label left, value right in mono, a Sunken track with a Secondary fill and a Primary knob |

`TestComponentContrast` checks every button variant in every state on Base, Raised and Overlay
(4.5:1) and the switch's knob and track (3:1), in every house theme and accent.

## 13. Motion

No idle animation, no pulsing dots, no wiggle or lift. Motion only follows a change of state and
never lasts longer than `TransitionMillis` (120 ms) for controls: a switch's knob slides, a
search result's row flashes once. With Settings > Reduce motion (`kit.ReduceMotion`) every one of
them happens at once instead.

## 14. Accessibility

- `TestContrast` checks, for every theme and accent: every text level on every
  surface (4.5:1), status and syntax colours on base and sunken (4.5:1), accent as text (4.5:1),
  on-accent text (4.5:1), the focus ring on base, raised and overlay (3:1), and text on selection,
  selected and pressed rows (4.5:1).
- Full keyboard operation; the command palette reaches every command.
- 11 px floor for functional text.

## 15. Density

One density, the compact scale above. A "comfortable" density, if wanted, scales
spacing and row heights only, never type below the floor.

## 16. Fyne mapping

| Fyne colour name | Token |
|---|---|
| background | Surface.Base |
| button, headerBackground | Surface.Raised |
| disabledButton, inputBackground | Surface.Sunken |
| menuBackground, overlayBackground | Surface.Overlay (Fyne's own dialogs and menus float; Fyne draws their shadow but not the rim) |
| foreground / placeholder / disabled | Text.Primary / Tertiary / Disabled |
| separator, innerWindowBorderInactive | Border.Hairline |
| inputBorder, innerWindowBorder | Border.Strong |
| hover / pressed | State.Hover / State.Pressed |
| primary, hyperlink / foregroundOnPrimary | Accent.Primary / Accent.OnPrimary |
| focus | State.Focus, a neutral wash (Fyne blends focus over button, menu-item and check backgrounds); `TestFocusIsNotSelection` keeps it at least ΔE 8 from selection |
| selection | Accent.Selection |
| shadow | Float.Scrim (Fyne draws it behind modals) |
| success, warning, error / foregroundOn* | Status.* / Status.OnStatus |

Sizes: text 13, caption 11, subheading 14, heading 16, padding 4, inner padding 8, input and
button radius 4, card radius 6, dialog/popup/menu radius 8, modal blur radius 0.
