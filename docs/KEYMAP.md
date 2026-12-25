# Keyboard shortcuts

PyxForge takes the keys editors usually take. The editor or the terminal gets every other key.

## Which keys PyxForge takes

1. **Ctrl+Shift chords** (Cmd+Shift on macOS) are PyxForge's wherever keyboard focus is.
2. **The conventional editor keys** Ctrl+N, Ctrl+O, Ctrl+S, Ctrl+W, Ctrl+F, Ctrl+H and Ctrl+P
   (Cmd on macOS) are PyxForge's, except:
   - in the **Terminal** panel, where the shell program gets them: Ctrl+W deletes a word, Ctrl+R
     and Ctrl+P walk the history, Ctrl+C interrupts.
   Only the keys bound below are taken; an unbound one (Ctrl+B, Ctrl+J…) still reaches the editor.
3. **Ctrl+Tab** and **Ctrl+Shift+Tab** switch tabs wherever focus is (Ctrl on every platform:
   Cmd+Tab switches applications on macOS). **Ctrl+`** shows and hides the terminal wherever focus
   is, the terminal included (as in other IDEs; a shell has no use for it).
4. PyxForge never binds **Alt** or **Ctrl+Alt**. On Windows, AltGr arrives as Ctrl+Alt, and code
   needs AltGr for `{ } [ ] \ |` on many layouts (Hungarian AltGr+B is `{`).
5. Every command is in the command palette (Ctrl+Shift+P), so nothing depends on a key.

## Changing keys

Settings › Hotkeys changes a command's key: choose Change and press the new one. Backspace removes the
key and Esc leaves it as it was. A key can be Ctrl or Ctrl+Shift with another key. If another command
has it, PyxForge asks before moving it. **Reset** and **Reset all keys** bring the defaults back. The editor's own
keys, such as F9, stay as they are.

## Bindings

| Keys | Command |
|---|---|
| Ctrl+N | New file |
| Ctrl+O | Open file… |
| Ctrl+P | Go to file |
| Ctrl+S | Save |
| Ctrl+Shift+S | Save as… |
| Ctrl+F | Find |
| Ctrl+H | Find and replace |
| Ctrl+W | Close editor tab |
| Ctrl+Shift+W | Close all editor tabs |
| Ctrl+Tab | Next tab |
| Ctrl+Shift+Tab | Previous tab |
| Ctrl+Shift+P | Show all commands |
| Ctrl+Shift+E | Show or hide left sidebar |
| Ctrl+Shift+J | Show or hide bottom dock |
| Ctrl+Shift+I | Show or hide right sidebar |
| Ctrl+Shift+B | Build |
| Ctrl+Shift+M | Show problems |
| Ctrl+Shift+F8 | Next problem |
| Ctrl+Shift+F7 | Previous problem |
| Ctrl+Shift+F9 | Run current file |
| Ctrl+Shift+R | Run in QEMU |
| Ctrl+Shift+D | Debug in QEMU |
| Ctrl+Shift+F2 | Stop QEMU |
| Ctrl+Shift+F5 | Continue |
| Ctrl+Shift+F10 | Step over |
| Ctrl+Shift+F11 | Step into |
| Ctrl+Shift+F12 | Step out |
| Ctrl+` | Show or hide terminal |
| Ctrl+Shift+` | New terminal |
| Ctrl+Shift+] | Next terminal |
| Ctrl+Shift+[ | Previous terminal |
| Ctrl+Shift+F | Find in terminal output |
| Ctrl+Shift+Up | Previous command in terminal |
| Ctrl+Shift+Down | Next command in terminal |
| Ctrl+Shift+G | Show Git |
| Ctrl+Shift+O | Go to symbol in file |
| Ctrl+Shift+, | Open settings |

Ctrl+Shift+PageDown and Ctrl+Shift+PageUp also move to the next and previous tab. **New file** opens
an untitled file; saving it asks where. **Find** and **Find and replace** open a bar under the file:
literal text, Match case and Whole word, Enter for the next match, Esc to close. **Next tab** and
**Previous tab** move through the tabs of the active region (editor or bottom dock), or open the right
sidebar's sections one after another. Every panel has commands
in the palette that show it and move it (**Show registers**, **Move memory to the right sidebar**), and so do
the layouts (**Apply a layout…**, **Save current layout…**, **Reset layout**) and every setting. **Open settings** opens
Settings with focus in its search field (see Settings below). The debugger chords follow the F5/F10/F11 convention of other debuggers, with Ctrl+Shift added so the editor
and the terminal keep the plain function keys. They step a program by source line and the machine in
QEMU by instruction; **Step out** is for programs. Git branches and stashes (**Switch branch…**, **Create branch…**,
**Stash changes…**, **Pop stash…**), **Switch terminal…**, **Add breakpoint…** and the other actions are in the
palette.

Right-click an editor tab to close it, the others, those to its right, the saved ones or all, to pin or
unpin it, to copy its path or its path within the folder, and to show it in the file manager. Pinned tabs
stay at the front with a pin in place of the close mark (click it to unpin); **Close others**, **Close to the
right**, **Close saved** and **Close all** (Ctrl+Shift+W) leave them open, a middle click does not close them,
and **Close** or Ctrl+W still does. Drag a tab to move it; the palette also has **Move editor tab left** and
**right**, **Pin or unpin editor tab** and the commands that close several. Pins and the tab order come back
with the folder.

The editor splits into up to three groups side by side: **Split right** in a tab's menu or **Split
editor right** in the palette moves the tab into the group on its right, adding one; a file is in one group at a time.
The palette also has **Move editor to left group**, **Focus next** and **previous editor group** and **Join all
editor groups**. Commands and keys act on the active group, whose selected tab is drawn in the
accent. A group closes with its last tab, and the groups come back with the folder.

In the Git panel, selecting a changed file opens its side-by-side diff in an editor tab;
**Show changes in current file** in the palette does the same for the active file. The diff's bar has
**Previous change**, **Next change**, **Refresh** and **Open file**.

In the editor, F9 sets or clears a breakpoint on the cursor's line, and so does a click in the
gutter (the sign and line-number columns) on that line.

In the explorer, a click shows a file in a tab that the next file clicked takes over (its name is in
italics); a double click, or editing the file, keeps the tab. Enter opens the highlighted file and Space previews it; F2 renames it and
Delete moves it to the Recycle Bin (the Trash on Linux) after asking. With no highlighted row,
F2 and Delete act on the active file. Right-click a row for the same actions, a new
file or folder, copying its path, and showing it in the file manager.

The editor has keys of its own, which act
only while it has focus because no shell chord uses them: F9 sets or clears a breakpoint, F12
goes to the definition of the symbol at the cursor, Shift+F12 lists its references in the
palette, F2 renames it, Ctrl+K shows the language
server's description of it, Ctrl+Space asks for completions (they also appear while typing),
Ctrl+/ comments or uncomments the selected lines, and Tab and Shift+Tab indent and outdent
them. Ctrl+Z and Ctrl+Y (or Ctrl+Shift+Z) undo and redo, Ctrl+Left and Ctrl+Right move by words,
and Ctrl+Home and Ctrl+End go to the start and end of the file. A click on a line number sets or
clears a breakpoint there; a click in the narrow column between the numbers and the text folds
the block that starts on that line, as **Fold or unfold block** in the palette does at the cursor.

The Terminal panel gives every key to the program except the Ctrl+Shift chords and
Ctrl+Tab. Ctrl+C copies when text is selected and interrupts otherwise; Ctrl+Shift+C and
Ctrl+Shift+V copy and paste, as does Shift+Insert for paste; on Windows Ctrl+V pastes too.
The wheel and Shift+PageUp/PageDown scroll the history, typing returns to the end, a drag or
a double click selects, and a right click copies the selection or pastes. A program that asks
for the mouse (htop, vim with `mouse=a`) gets it; Shift with the mouse still selects.

**Command blocks.** Ctrl+Shift+Up and Ctrl+Shift+Down jump between prompts. The shell keeps every plain Ctrl key. Ctrl+Shift+F opens **Find in terminal output** over the
panes: Enter and Shift+Enter step through the matches and Esc closes it. Ctrl+click opens a
`path:line` link in the editor. Hovering a block shows its actions: copy the command or
its output, run it again, collapse it, and send its errors to Problems. From the keyboard they are palette
commands (**Copy terminal command** and so on), which act on the command at the top of the view after
Ctrl+Shift+Up or Down, otherwise on the last one that ended. The session
rail's right-click menu renames, restarts, splits and closes sessions, and **Split terminal
right**, **Close terminal split** and **Close ended terminals** are in the palette. A QEMU serial or
GDB session is read only until its Send input switch (Tab reaches it, Space turns it on).

**Printed lines.** In the build's output, GDB's and QEMU's, and in the Log, a click marks a line and Ctrl+C
copies it; with no line marked, Ctrl+C copies everything. A right click offers both, and Esc takes the mark
away. From the keyboard, Up and Down go through the lines and Space marks one.

## Graph view

**Open graph view** and **Show local graph** are in the palette, and **Graph** in the ribbon opens the
former. With keyboard focus on the graph, the arrows pan, + and - zoom, 0 fits the graph to the
view, Tab and Shift+Tab go through the nodes in PageRank order (the most linked first), Enter
opens the node's file and Esc lets go of the node. With the mouse, the wheel zooms around the
pointer, a drag on the background pans, a drag on a node moves and pins it, a double click on a
pinned node lets it go, a click opens the file and Ctrl+click opens it in another editor group. Tab reaches everything
in the controls panel.

## Forge Notes

**New note…**, **New note from selection…**, **Open today's dev log**, **Insert link to current location**,
**Open Markdown preview** and **Show backlinks** are in the palette (the Notes commands). In a preview,
a link is a button: Tab reaches it, Enter or a click follows it. A link to a name several files
have opens the palette to choose one. The Backlinks panel lists each note that links here.

## Settings

Ctrl+Shift+, opens Settings over the window with keyboard focus in its search field; the status bar's theme item opens it at Appearance with focus on
the current theme. Typing searches every page. Tab moves from the search field to the page
list, where Up and Down move and Enter chooses a page, and on into the page's controls. Esc closes
Settings whatever has focus, except that in a search field with text it clears the text first; the
close button and a click outside Settings close it too.

## Controls

Every PyxForge control takes keyboard focus with Tab and Shift+Tab and shows the 2 px focus
ring while it has it.

| Control | Keys |
|---|---|
| Button | Space, Enter or Return presses it; in a dialog, Esc closes the dialog |
| Switch | Space, Enter or Return turns it on or off |
| Dropdown | Space, Enter or Return opens the list; Up and Down change the choice without opening it |
| Slider | Left/Down and Right/Up move one step, with Shift ten steps; Home and End go to the ends |
| Navigation list | Up and Down move the cursor past section headings; Enter, Return or Space selects |
| Search field | Esc clears the text; Esc on an empty field leaves it (what holds the field decides what that does) |

