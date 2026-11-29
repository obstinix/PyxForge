# Third-party assets

Every font, icon set and theme palette PyxForge bundles, its licence, and where its full licence
text is kept (owner review rule 8). Go modules are listed by `go list -m all` and checked by
`tools/depreport`; this file covers what is copied into the repository.

| Asset | Used for | Licence | Licence text | Details |
|---|---|---|---|---|
| Lucide icons | Every icon in the interface | ISC | [`third_party/lucide/LICENSE`](../third_party/lucide/LICENSE) (also `internal/ui/icons/LICENSE`) | [`design/FONT_LICENSES.md`](design/FONT_LICENSES.md#icons-internaluiiconssvg) |
| Inter 4.1 | Interface text (default) | SIL OFL 1.1 | [`third_party/inter/LICENSE`](../third_party/inter/LICENSE) | [`design/FONT_LICENSES.md`](design/FONT_LICENSES.md) |
| Geist 1.7.2 | Display titles; interface text when chosen | SIL OFL 1.1 | [`third_party/geist/LICENSE`](../third_party/geist/LICENSE) | [`design/FONT_LICENSES.md`](design/FONT_LICENSES.md) |
| JetBrains Mono 2.304 | Code, data, terminal | SIL OFL 1.1 | [`third_party/jetbrainsmono/LICENSE`](../third_party/jetbrainsmono/LICENSE) | [`design/FONT_LICENSES.md`](design/FONT_LICENSES.md) |
| Syne | Display titles | SIL OFL 1.1 | [`third_party/syne/LICENSE`](../third_party/syne/LICENSE) | [`design/FONT_LICENSES.md`](design/FONT_LICENSES.md) |

| Catppuccin palette | Catppuccin Mocha, Macchiato, Frappé, Latte themes | MIT | [`third_party/catppuccin/LICENSE`](../third_party/catppuccin/LICENSE) | `catppuccin/palette` `palette.json` |
| Rosé Pine palette | Rosé Pine, Moon, Dawn themes | MIT | [`third_party/rose-pine/LICENSE`](../third_party/rose-pine/LICENSE) | `rose-pine/palette` `palette.json` |
| Tokyo Night palette | Tokyo Night, Storm themes | Apache-2.0 | [`third_party/tokyonight/LICENSE`](../third_party/tokyonight/LICENSE) | `folke/tokyonight.nvim` `lua/tokyonight/colors/` |
| Kanagawa palette | Kanagawa Wave, Dragon, Lotus themes | MIT | [`third_party/kanagawa/LICENSE`](../third_party/kanagawa/LICENSE) | `rebelot/kanagawa.nvim` `colors.lua`, `themes.lua` |
| Gruvbox Material palette | Gruvbox Material theme | MIT | [`third_party/gruvbox-material/LICENSE`](../third_party/gruvbox-material/LICENSE) | `sainnhe/gruvbox-material` |
| Everforest palette | Everforest theme | MIT | [`third_party/everforest/LICENSE`](../third_party/everforest/LICENSE) | `sainnhe/everforest` |
| Nord palette | Nord theme | MIT | [`third_party/nord/LICENSE`](../third_party/nord/LICENSE) | `nordtheme/nord` `src/nord.css` |
| Oxocarbon palette | Oxocarbon theme | MIT | [`third_party/oxocarbon/LICENSE`](../third_party/oxocarbon/LICENSE) | `nyoom-engineering/oxocarbon.nvim` |
| Nightfox palette | Carbonfox theme | MIT | [`third_party/nightfox/LICENSE`](../third_party/nightfox/LICENSE) | `EdenEast/nightfox.nvim` `palette/carbonfox.lua` |

The house themes (Smoked Kraft, Ink & Paper, Verdigris Forge, Monochrome) and the contrast themes
(Pure Black, High Contrast Dark and Light) are PyxForge's own. Community palettes are used as
their authors publish them, mapped to PyxForge's roles; where a published colour misses PyxForge's
contrast targets (4.5:1 for text, syntax and status colours), the theme builder moves it toward
the text's end of the scale, keeping its hue (`internal/ui/theme/build.go`).
