# Design system

The values live in `internal/ui/theme` and the controls in `internal/ui/kit`. This page says how to use
them. `go run ./tools/snapshot -only kit-gallery` draws every control in every state.

## Principles

1. Code, terminal output and hex are what people read here. They sit on a near-solid plate of the
   theme's base colour, and everything around them is quieter.
2. The accent marks what matters now: keyboard focus, the active tab, the current instruction, a view's
   one main action. It is not decoration.
3. Surfaces are told apart by tone and a 1 px line. Only things that float cast a shadow.
4. Widgets read tokens from `theme.Current()` and never ask which theme is in use.

## Tokens

| Group | Tokens | Used for |
|---|---|---|
| Surface | Base, Raised, Sunken, Overlay | panels and editor; header and tab bars; terminal and inputs; floating surfaces |
| Text | Primary, Secondary, Tertiary, Disabled | the reading order |
| Border | Hairline, Strong | dividers; inputs and emphasised edges |
| State | Hover, Pressed, Selected, Focus | translucent washes over any surface |
| Status | Success, Warning, Error, Info | diagnostics and results, always with an icon |
| Syntax | Keyword, Type, Function, String, … | editor and terminal colours |
| Accent | Primary, Hover, Muted, Focus, Selection, OnPrimary, … | see principle 2 |

A theme is a `Palette`. The community themes are built from their published colours by `build.go`, which
moves a colour only as far as contrast needs. Accents are chosen separately and fitted to the theme.

`TestContrast` checks every theme with every accent: 4.5:1 for text, 3:1 for the focus ring. The glass has
tests of its own over light and dark backdrops.

## Type

| Role | Face | Size |
|---|---|---|
| Interface | Inter 400, 500, 600 | 13 |
| Captions and badges | Inter | 11, 12 |
| Dialog and section titles | Inter SemiBold | 15 |
| Page titles, the Welcome page's name | Geist SemiBold | 20, 28 |
| Code | JetBrains Mono | 14 |
| Terminal, registers, hex | JetBrains Mono | 13.5 |

Nothing a user has to read is smaller than 11.

## Space and size

Spacing is 4, 8, 12, 16 or 24. A list row is 24 high, a tab bar 32, the status bar 24. Corners are 4 on
controls, 6 on panels and 8 on floating surfaces. Icons are Lucide's, 16 px, or 20 on the ribbon. Panels
are flush; a box is not put inside a box.

## Material

**Glass**, the default, shows the desktop through the panels, blurred and without its colour. Floating
surfaces blur what is behind them and have a 1 px lit edge. Lists and long text on glass go on a
`kit.Plate`. **Flat** makes every surface opaque.

## States

| State | How it looks |
|---|---|
| Hover | the hover wash; icon and label in Text.Primary |
| Keyboard focus | a 2 px ring in Accent.Focus; not shown after a click |
| Selected | the selected wash |
| Active tab | accent label and underline in the active region, Text.Primary in the others |
| Disabled | Text.Disabled, no response |

Every control is reached with Tab and pressed with Space or Enter.

## Controls

| Control | Use |
|---|---|
| `Button` | Default; CTA for a view's one main action; Ghost in toolbars; Danger for what destroys |
| `Switch`, `Dropdown`, `Slider`, `SearchField` | settings and filters |
| `SettingRow`, `SettingGroup` | a page of settings |
| `NavList` | a list of pages |
| `Float`, `Plate` | a floating surface, and the solid ground for text on it |

A control that is clicked embeds `kit.Clicks`, and one that is also dragged uses `kit.Press`. Without them
Fyne drops a click whose pointer moved by two pixels.

## Motion

Motion follows a change of state and lasts 120 ms or less for a control. With Reduce Motion it happens at
once.
