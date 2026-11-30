# Phase 9 plan: the look (owner review F9 type, F10, F11, F12, the Crimson gap)

2026-11-29. The owner's Phase 9 prompt (§5 of the 3.1 prompt) and the owner's direction of the
same day, read together: PyxForge should feel like a polished, professional native IDE,
Obsidian-inspired but its own; refined type, spacing and alignment; consistent controls; subtle
transitions; low-poly illustrations where they help; no heavy gradients, glows, neon or generic
"AI" look. Nothing that works is rewritten for its own sake; Phase 8's panels, layouts, keys,
palette and editor groups stay as they are.

## Owner's answers (2026-11-29)

| Question | Answer |
|---|---|
| UI font | Inter, downloaded from the official rsms/inter v4.1 release (`Inter-4.1.zip`, 33,707,794 bytes, SHA-256 `9883fdd4…756b11e`; GitHub publishes no digest). Only Regular, Medium, SemiBold, Bold and Italic are bundled. The picker offers Inter and Geist (UI), JetBrains Mono (code), and any `.ttf` dropped into PyxForge's `fonts` folder |
| Themes | Refine the five (System, Smoked Kraft, Ink & Paper, Verdigris Forge, Monochrome) and both accents; add Pure Black, High Contrast Dark, High Contrast Light; add the 17 community palettes from their official sources (MIT, and Apache-2.0 for Tokyo Night), each with its own fixed accent |
| Backdrop | A procedural low-poly ambience behind the glass: flat-shaded triangles tinted toward the theme, softened by the blur. No gradient mesh. The same low-poly style draws the empty-state illustrations |

## Owner's review, 2026-11-30

The low-poly background was distracting as a default. It stays, as Settings › Appearance ›
Low-Poly Background, off for fresh installs, calmer when on (about five large facets across, a
14 % tint, at most 12 grey levels of light on a dark theme), and costs nothing while off.

## Review of today's screens (renders `p9before`, every screen family, a dark and a light theme)

| Seen | Change |
|---|---|
| Dialogs (About, setup wizard, confirmations) wear Fyne's stock dialog chrome; Settings has PyxForge's own | One dialog style: PyxForge's float with a title row like a panel header, the body on a plate, buttons right-aligned |
| Empty states are an icon, a line and a button | A small low-poly illustration per kind (terminal, debug, search, outline, breakpoints, graph), the same text |
| Headers, dock tabs, menus and status bar mix sizes and weights | One type scale, 11 / 12 / 13 / 15 / 20 / 28, weights 400, 500, 600 only, in Inter |
| Padding differs from panel to panel | One inset (8 px) inside every panel body; 28 px headers everywhere (Phase 8) |
| The five themes differ in hue but not in structure: borders and hovers are stronger in some | One ladder of surfaces, borders and states applied to every theme; contrast checked in CI |
| Status dots are told apart by colour alone (the Crimson gap) | Shape and colour: a filled dot (running), a check (succeeded), a cross (failed) |
| Glass is opt-in, on floating surfaces only | On by default across sidebars, dock, header, tab bar and editor, with text on plates (D26) |

## Work, in order

1. **Type.** Inter as the UI face (13 px), Geist SemiBold for display titles, JetBrains Mono for
   code (14 px, line height 1.5) and the terminal. The scale and weights above. Settings ›
   Appearance › Fonts: UI, Editor and Terminal pickers with live samples, sizes and the editor's
   line height; fonts dropped into the config `fonts` folder are listed. Changes apply live.
2. **Theme model.** Each theme defines its interface colours, glass tint, sixteen ANSI colours and
   syntax colours; community themes carry one fixed accent. Pure Black, High Contrast Dark and
   Light; the 17 community palettes. A contrast test for every theme: 4.5:1 for body text and
   3:1 for secondary text on its plates, and the status shapes.
3. **The five refined.** Surfaces, borders, states and accents brought onto one ladder.
4. **Glass by default (D26).** The low-poly ambience is drawn once per window size on a worker,
   blurred and cached (resize debounced 150 ms, the old image scaled meanwhile); docked surfaces
   are its tinted glass with a 1 px highlight and shade; the editor's text sits on a plate of at
   least 85 % opacity. Settings: on/off, intensity, blur radius, highlight. Configs with no glass
   key get it on; an explicit off is kept. Ambience presets: Aurora, Nebula, Dusk, Deep Sea, Ember,
   Moss, Regolith, Frost, Midnight, None; drift off by default, at most 10 fps, paused unfocused;
   a custom image goes through the same blur.
5. **Polish.** Dialogs, empty-state illustrations, the theme picker as a grid of preview cards
   with keyboard navigation and live preview on focus, transitions kept short and off with Reduce
   Motion.
6. **Proof.** Renders of every screen family in every theme; regression tests (contrast,
   status shapes, glass migration and plates, live font changes, theme picker); Gate 9.

## Budgets and limits

- Idle CPU under 2 %; no frame stall over 200 ms on resize; launch under 1.5 s.
- Fyne's text shaper exposes no OpenType features, so ligatures cannot be switched off; the
  editor and terminal draw what JetBrains Mono's defaults give.
- Windows and Linux both run the gate; nothing here is platform-specific.
