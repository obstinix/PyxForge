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
5. What cannot be done now is greyed out and says why.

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

A theme is a `Palette`. There are 32: eight of PyxForge's own, three made for contrast, and 21 with the published
colours of other authors ([THIRD_PARTY.md](THIRD_PARTY.md)). `build.go` makes a palette from a few colours and
moves one only as far as contrast needs. A new installation starts in Pyxis, the colours of the website.
Accents are chosen separately and fitted to the theme; "Theme default" is the theme's own.

`TestContrast` checks every theme with every accent: 4.5:1 for text, 3:1 for the focus ring. The glass has
tests of its own over light and dark backdrops; `PYXFORGE_GLASS_ALL=1` has them try every accent.

## Type

| Role | Face | Size |
|---|---|---|
| Interface | Inter 400, 500, 600 | 13 |
| Captions and badges | Inter | 11, 12 |
| Dialog and section titles | Inter SemiBold | 15 |
| Page titles | Geist SemiBold | 20 |
| Code | JetBrains Mono | 14 |
| Terminal, registers, hex | JetBrains Mono | 13.5 |

Nothing a user has to read is smaller than 11. PyxForge's name has a lettering of its own, drawn as outlines
(`ui/brand`), not a font.

## Space and size

Spacing is 4, 8, 12, 16 or 24. A list row is 24 high, a tab bar 32, the status bar 24. Corners are 4 on
controls, 6 on panels and 8 on floating surfaces. Icons are Lucide's, 16 px, or 20 on the ribbon. An icon's
button is 24 in a panel's header or a row, 28 beside a field and 32 on the ribbon. The numbers are in
`theme/metrics.go`, and nowhere else.

Panels are flush: the sidebars and the dock reach the window's edges, with a line between them, and a box is not
put inside a box. What a sidebar shows begins 12 from its edge, under the mark of its title; what the dock shows
begins on the terminal's column, 16 from its edge. A section of the right sidebar is as high as what it shows. A
name that is too long ends in an ellipsis (`Text.Fit`), a sentence wraps, and a line that a program printed goes on
in the next row.

## Material

**Liquid Glass**, the default, shows the desktop through the panels, blurred and without its colour. Floating
surfaces blur what is behind them and have a 1 px lit edge. Lists and long text on glass go on a
`kit.Plate`. **Flat** makes every surface opaque.

## Pictures made of characters

A ship's compass, printed with characters whose shape follows the light in each cell (`ui/asciiart`), stands behind
the Welcome page and the start-up screen, and small where nothing is open. It takes the theme's text colour and is
so faint at rest that text over it keeps 4.5:1. The pointer lights the characters near it; only the cells that
change are drawn, at most thirty times a second, and nothing runs while nothing happens. It never stands behind
code, a terminal or a list. Settings turns it off.

## The logo

One block of thirty bricks that reads as a P from the left and as an F from the right. `tools/appicon` holds its
shapes and writes every file from them: the icon at each size Windows asks for, the drawings for dark and light
grounds, and the installer's pictures. The logos of others (`ui/marks`) are shown as their owners publish them.

## States

| State | How it looks |
|---|---|
| Hover | the hover wash; icon and label in Text.Primary |
| Keyboard focus | a 2 px ring in Accent.Focus; not shown after a click |
| Selected | the selected wash |
| Active tab | accent label and underline in the active region, Text.Primary in the others |
| Disabled | Text.Disabled; the pointer, a click or a key says why |

Every control is reached with Tab and pressed with Space or Enter.

## Controls

| Control | Use |
|---|---|
| `Button` | Default; CTA for a view's one main action; Ghost in toolbars; Title for a panel's title that opens a menu; Danger for what destroys |
| `Link` | a name that leads to a page on the web |
| `Switch`, `Dropdown`, `Slider`, `SearchField` | settings and filters |
| `SettingRow`, `SettingGroup` | a page of settings |
| `NavList` | a list of pages |
| `MenuList` | the rows of a menu, a context menu and a dropdown |
| `Float`, `Plate` | a floating surface, and the solid ground for text on it |

`Allow(on, why)` greys a control out with its reason. A command's reason is in `shell/available.go`, once, for the
menus, the palette, the toolbars and its key.

A control that is clicked embeds `kit.Clicks`, and one that is also dragged uses `kit.Press`. Without them
Fyne drops a click whose pointer moved by two pixels.

## Motion

Motion follows something the user did and lasts 120 ms or less. What a search or a command led to is lit for a
second and then goes out (`kit.Light`). The exceptions are the start-up screen, the pictures made of characters and
the logos in About, which move once when it opens. With Reduce motion on, everything happens at once.

## Words

- Sentence case everywhere: "Show or hide left sidebar". Names keep their capitals: programs, themes, "Liquid
  Glass", and a panel where a sentence speaks of it, as in "the Git panel". `TestSentenceCase` checks the commands.
- One name for one thing. The open folder is a folder, a machine's saved state is a machine state, and one chooses.
- A command that a sentence speaks of stands in quotes: “New terminal” starts one. A way through the menus is
  written Run > Doctor….
- A message says what happened and what to do next, in plain words.
