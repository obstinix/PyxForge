package shell

import (
	"image/color"
	"net/url"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
)

// The menus are PyxForge's own pop-up menus under a row of titles, not
// Fyne's main menu: a main menu runs its items' shortcuts before the focused widget sees the key,
// which would take Ctrl+W from a shell in the terminal (KEYMAP.md). Here the shortcuts are only
// shown; keys go through the keyboard policy. Every item is a registered command, so the menus,
// the palette and the keys cannot disagree, and the menus are built when they open, so what is
// unavailable is greyed out.

// menuSep separates groups in a menu.
const menuSep = "-"

// menus lists each menu's commands by ID, in order.
var menus = []struct {
	title string
	items []string
}{
	{"File", []string{"file.new", "file.open", "file.openFolder", "file.recent", menuSep,
		"file.save", "file.saveAs", "file.saveAll", menuSep, "view.closeEditor", "view.closeAll", menuSep, "app.exit"}},
	{"Edit", []string{"edit.undo", "edit.redo", menuSep, "edit.cut", "edit.copy", "edit.paste", "edit.selectAll",
		menuSep, "edit.find", "edit.replace"}},
	{"View", []string{"view.commands", menuSep, "view.explorer", "view.panel", "view.inspector", menuSep,
		"view.nextTab", "view.previousTab", menuSep, "view.focusExplorer", "view.focusEditor", "view.focusPanel",
		"view.focusInspector", menuSep, "prefs.settings"}},
	{"Go", []string{"go.file", "go.line", menuSep, "problems.next", "problems.previous"}},
	{"Git", []string{"git.fetch", "git.pull", "git.push", menuSep, "git.commit", "git.stageAll", menuSep,
		"git.switchBranch", "git.createBranch", "git.worktrees", "git.addRemote", menuSep, "git.continue", "git.abort", "git.init", menuSep, "git.refresh"}},
	{"Run", []string{"run.file", "run.debugFile", "debug.toggleBreakpoint", menuSep, "build.run", "build.stop", "build.profile", menuSep, "run.run", "run.debug", "run.stop",
		"machine.setup", menuSep, "terminal.new", menuSep, "tools.check", "tools.doctor", "tools.dependencies"}},
	{"Help", []string{"help.welcome", "help.setup", "help.keys", "help.docs", menuSep, "help.updates", "help.about"}},
}

// buildMenuBar is the row of menu titles above the workbench.
func (s *Shell) buildMenuBar() fyne.CanvasObject {
	row := container.NewHBox()
	for _, m := range menus {
		title, items := m.title, m.items
		var b *kit.Button
		b = kit.NewButton(title, func() { s.showMenu(title, items, b) })
		b.Variant = kit.ButtonGhost
		row.Add(b)
	}
	s.menuBar = row
	bar := container.NewBorder(nil, nil, row, nil, s.buildHeaderExtras())
	return container.New(layout.NewCustomPaddedVBoxLayout(0), kit.NewPane(kit.Raised, bar), kit.NewRule(false))
}

// OpenMenu opens the menu bar's menu with this title, as a click on it does.
func (s *Shell) OpenMenu(title string) {
	for i, m := range menus {
		if m.title == title {
			s.showMenu(m.title, m.items, s.menuBar.Objects[i])
		}
	}
}

// showMenu opens a menu under its title.
func (s *Shell) showMenu(title string, ids []string, under fyne.CanvasObject) {
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(under).AddXY(0, under.Size().Height)
	s.showMenuAt(s.menu(title, ids), pos)
}

// showMenuAt opens menu with its top-left corner at pos on the window's canvas. Every menu
// (the bar's, the context menus, the panels') is on the same floating material as the palette
// and Settings: frosted glass when glass is on, the flat overlay when not. Fyne's pop-up drew
// its own opaque plate under it, so the menu is an overlay of PyxForge's own, as dialogs are.
func (s *Shell) showMenuAt(menu *fyne.Menu, pos fyne.Position) {
	if s.openMenu != nil {
		s.openMenu.Hide()
	}
	m := widget.NewMenu(menu)
	g := kit.NewGlassFloat(container.NewThemeOverride(m, clearMenuTheme{}))
	g.Padding = 0
	p := &menuPop{c: s.win.Canvas(), float: g, at: pos}
	m.OnDismiss = p.Hide
	p.layer = container.New(&menuLayout{p: p}, newMenuCatcher(p.Hide), g)
	g.Refract(p.c)
	p.c.Overlays().Add(p.layer)
	p.shown = true
	g.Opened()
	s.openMenu = p
}

// menuPop is an open menu: the glass under it, and a clear layer over the window that closes
// it when something else is clicked.
type menuPop struct {
	c     fyne.Canvas
	layer *fyne.Container
	float *kit.Float
	at    fyne.Position
	shown bool
}

// Hide closes the menu.
func (p *menuPop) Hide() {
	if !p.shown {
		return
	}
	p.shown = false
	p.c.Overlays().Remove(p.layer)
}

// Visible reports whether the menu is open.
func (p *menuPop) Visible() bool { return p.shown }

// menuLayout puts the menu at its place, moved in to stay on the window, over a full-window
// catcher.
type menuLayout struct{ p *menuPop }

func (l *menuLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(size)
	ms := objs[1].MinSize()
	ms.Height = min(ms.Height, size.Height)
	x := max(0, min(l.p.at.X, size.Width-ms.Width))
	y := max(0, min(l.p.at.Y, size.Height-ms.Height))
	objs[1].Move(fyne.NewPos(x, y))
	objs[1].Resize(ms)
}

func (l *menuLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

// menuCatcher is the clear layer under an open menu: a click outside the menu closes it.
type menuCatcher struct {
	widget.BaseWidget
	onTap func()
}

func newMenuCatcher(onTap func()) *menuCatcher {
	c := &menuCatcher{onTap: onTap}
	c.ExtendBaseWidget(c)
	return c
}

func (c *menuCatcher) Tapped(*fyne.PointEvent)          { c.onTap() }
func (c *menuCatcher) TappedSecondary(*fyne.PointEvent) { c.onTap() }

func (c *menuCatcher) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

// clearMenuTheme is the app's theme with the menu's own plate taken away: the floating
// material under it is the menu's surface.
type clearMenuTheme struct{}

func (clearMenuTheme) th() fyne.Theme { return fyne.CurrentApp().Settings().Theme() }

func (t clearMenuTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	if n == fynetheme.ColorNameMenuBackground {
		return color.Transparent
	}
	return t.th().Color(n, v)
}
func (t clearMenuTheme) Font(s fyne.TextStyle) fyne.Resource     { return t.th().Font(s) }
func (t clearMenuTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return t.th().Icon(n) }
func (t clearMenuTheme) Size(n fyne.ThemeSizeName) float32       { return t.th().Size(n) }

// menu builds one menu from the registry, as it is now.
func (s *Shell) menu(title string, ids []string) *fyne.Menu {
	var items []*fyne.MenuItem
	for _, id := range ids {
		if id == menuSep {
			items = append(items, fyne.NewMenuItemSeparator())
			continue
		}
		c, ok := s.cmds.Get(id)
		if !ok {
			continue // a command a build left out
		}
		it := fyne.NewMenuItem(strings.TrimSuffix(c.Title, " PyxForge"), c.Run)
		if sc, ok := s.cmdKeys[id]; ok {
			it.Shortcut = sc // shown only; see the comment above
		}
		it.Disabled = !s.available(id)
		items = append(items, it)
	}
	return fyne.NewMenu(title, items...)
}

// available reports whether a command can do something now; menus grey out the rest.
func (s *Shell) available(id string) bool {
	switch id {
	case "view.moveToLeftGroup":
		return slices.Index(s.groups, s.editors) > 0
	case "view.nextGroup", "view.previousGroup", "view.joinGroups":
		return len(s.groups) > 1
	case "git.diffCurrent":
		return (s.gitp.repo != nil || s.root != "") && s.activeFile() != ""
	case "file.save", "file.saveAs", "go.line", "edit.find", "edit.replace", "run.file", "run.debugFile", "debug.toggleBreakpoint":
		return s.activeDoc() != nil
	case "file.saveAll":
		return s.nat != nil
	case "editor.definition", "editor.references", "editor.symbols", "editor.hover", "editor.rename", "editor.format", "editor.comment", "editor.fold":
		return s.activeDoc() != nil
	case "view.closeEditor", "view.closeAll", "view.nextTab", "view.previousTab", "view.closeOthers", "view.closeRight",
		"view.closeSaved", "view.pinTab", "view.moveTabLeft", "view.moveTabRight", "view.splitRight":
		return len(s.allTabs()) > 0
	case "edit.undo", "edit.redo", "edit.cut", "edit.copy", "edit.paste", "edit.selectAll":
		return s.editTarget() != nil
	case "build.stop":
		return s.buildp.running
	case "git.fetch", "git.pull", "git.push":
		return s.gitp.repo != nil && s.gitp.netBusy == ""
	case "git.commit", "git.stageAll", "git.switchBranch", "git.createBranch", "git.addRemote", "git.worktrees", "git.createWorktree":
		return s.gitp.repo != nil
	case "git.init":
		return s.root != "" && s.gitp.repo == nil
	case "git.abort", "git.continue":
		return s.gitp.op != ""
	case "file.recent":
		return len(s.app.Preferences().StringList(prefRecentFiles))+len(s.recentFolders()) > 0
	}
	return true
}

// editTarget is what the Edit menu's clipboard and undo items act on: the editor, or a text
// field, when it has keyboard focus; nil otherwise. The click that opens the menu takes that
// focus, so with none it is the editor in view.
func (s *Shell) editTarget() fyne.Focusable {
	f := s.win.Canvas().Focused()
	if f == nil {
		if d := s.activeDoc(); d != nil && s.active == regionEditor && len(s.modals) == 0 {
			return d.ed
		}
		return nil
	}
	if _, ok := f.(fyne.Shortcutable); ok && f != fyne.Focusable(s.term.view) { // the terminal is no text field
		return f
	}
	return nil
}

// editAction runs an Edit menu item on the focused editor or text field, as its own shortcut.
func (s *Shell) editAction(kind string) {
	f := s.editTarget()
	if f == nil {
		return
	}
	cb := s.app.Clipboard()
	var sc fyne.Shortcut
	switch kind {
	case "undo":
		sc = &fyne.ShortcutUndo{}
	case "redo":
		sc = &fyne.ShortcutRedo{}
	case "cut":
		sc = &fyne.ShortcutCut{Clipboard: cb}
	case "copy":
		sc = &fyne.ShortcutCopy{Clipboard: cb}
	case "paste":
		sc = &fyne.ShortcutPaste{Clipboard: cb}
	case "selectAll":
		sc = &fyne.ShortcutSelectAll{}
	}
	f.(fyne.Shortcutable).TypedShortcut(sc)
}

// openURL opens a page in the user's browser, saying so if it cannot.
func (s *Shell) openURL(raw string) {
	u, err := url.Parse(raw)
	if err == nil {
		err = s.app.OpenURL(u)
	}
	if err != nil {
		s.Notify(notifications.Error, "Cannot open the page", raw+": "+err.Error())
	}
}
