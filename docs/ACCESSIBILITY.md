# Accessibility

## Keyboard

Everything in PyxForge can be done from the keyboard.

- Every command is in the command palette (`Ctrl+Shift+P`). Type part of its name and press Enter.
- The common actions have keys of their own, listed in the [keyboard shortcuts](KEYMAP.md). You can change
  them in Settings › Hotkeys.
- Tab and Shift+Tab move through a dialog, Settings or a panel, and a ring shows where you are. Space or
  Enter presses a control. Esc closes a dialog.
- What cannot be done now is greyed out. Pressing its key says why in the status bar.

## Seeing the screen

- Three themes are made for contrast: High Contrast Dark, High Contrast Light and Pure Black. In all 32
  themes text meets the WCAG 4.5:1 contrast ratio.
- Settings › Appearance › Material › Flat makes every surface opaque.
- Settings › Appearance › Reduce motion turns animation off, and so does Windows' own setting. ASCII artwork
  beside it turns the pictures made of characters off.
- Text sizes of the editor and the terminal can be changed, and the window follows the system's scaling.

## Screen readers

The window cannot be read by a screen reader yet, because the toolkit it is drawn with does not expose
PyxForge's own controls. The command line does the main work in a terminal, which a screen reader
does read:

```sh
pyxforge build                 # build the project
pyxforge run                   # boot it and print its serial output
pyxforge inspect boot.bin      # sections, symbols, disassembly
pyxforge doctor                # which tools were found
```

Projects are plain folders, so any editor that works for you can be used beside it.

If something is hard to use, please [open an issue](https://github.com/obstinix/PyxForge/issues) and say
what you use and what happened.
