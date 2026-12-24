package shell

import (
	"image/color"
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The menus are PyxForge's own pop-up menus under a row of titles, not
// Fyne's main menu: a main menu runs its items' shortcuts before the focused widget sees the key,
// which would take Ctrl+W from a shell in the terminal (KEYMAP.md). Here the shortcuts are only
// shown; keys go through the keyboard policy. Every item is a registered command, so the menus,
// the palette and the keys cannot disagree, and the menus are built when they open, so what is
// unavailable is greyed out, and says why under the pointer.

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
	for i, m := range menus {
		b := kit.NewButton(m.title, func() { s.openBarMenu(i) })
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
			s.openBarMenu(i)
		}
	}
}

// openBarMenu opens the menu bar's menu i.
func (s *Shell) openBarMenu(i int) {
	title := s.menuBar.Objects[i].(*kit.Button)
	s.showMenu(menus[i].title, menus[i].items, title)
	s.openMenu.bar, s.openMenu.title = i, title
	title.SetHeld(true)
}

// showMenu opens a menu under its title.
func (s *Shell) showMenu(title string, ids []string, under fyne.CanvasObject) {
	s.closeMenu() // what the commands act on has the keyboard again before they are looked at
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(under).AddXY(0, under.Size().Height)
	s.showMenuAt(s.menu(title, ids), pos)
}

// showMenuAt opens menu with its top-left corner at pos on the window's canvas. Every menu
// (the bar's, the context menus, the panels', a dropdown's list) is on the same floating material
// as the palette and Settings: frosted glass when glass is on, the flat overlay when not.
func (s *Shell) showMenuAt(menu *fyne.Menu, pos fyne.Position) {
	why := map[*fyne.MenuItem]reason{} // this menu's; those of the menus before it are done with
	for _, it := range menu.Items {
		if r, ok := s.menuWhy[it]; ok {
			why[it] = r
		}
	}
	s.menuWhy = why
	l := kit.NewMenuList(menu.Items)
	l.Keys = func(it *fyne.MenuItem) string {
		if sc, ok := it.Shortcut.(*desktop.CustomShortcut); ok {
			return shortcutLabel(sc)
		}
		return ""
	}
	l.Why = func(it *fyne.MenuItem) string { return why[it].sentence() }
	l.OnRefused = func(it *fyne.MenuItem) {
		if r, ok := why[it]; ok {
			s.refuse(r)
		}
	}
	scroll := container.NewVScroll(l) // a window lower than the menu
	scroll.SetMinSize(l.MinSize())
	l.OnMoved = func(top, bottom float32) {
		at := min(scroll.Offset.Y, top-theme.Space1)
		at = max(at, bottom+theme.Space1-scroll.Size().Height)
		scroll.ScrollToOffset(fyne.NewPos(0, at))
	}
	p := s.pop(scroll, pos)
	p.menu = l
	l.OnChosen = func(it *fyne.MenuItem) {
		p.Hide()
		if it.Action != nil {
			it.Action()
		}
	}
}

// grey greys out a menu's row, and says why.
func (s *Shell) grey(it *fyne.MenuItem, why reason) {
	if why.none() {
		return
	}
	if s.menuWhy == nil {
		s.menuWhy = map[*fyne.MenuItem]reason{}
	}
	it.Disabled = true
	s.menuWhy[it] = why
}

// pop shows content on the floating material with its top-left corner at pos, or as near as it fits
// on the window. A click elsewhere and Escape close it.
func (s *Shell) pop(content fyne.CanvasObject, pos fyne.Position) *menuPop {
	s.closeMenu()
	g := kit.NewGlassFloat(content)
	g.Padding = 0
	p := &menuPop{s: s, c: s.win.Canvas(), float: g, at: pos, bar: -1}
	under := newMenuCatcher(p)
	p.layer = container.New(&menuLayout{p: p}, under, g)
	g.Refract(p.c)
	p.c.Overlays().Add(p.layer)
	p.c.Focus(under) // the keys are the menu's while it is open; what had them gets them back
	p.shown = true
	g.Opened()
	s.openMenu = p
	return p
}

// closeMenu closes the menu that is open, if one is.
func (s *Shell) closeMenu() {
	if s.openMenu != nil {
		s.openMenu.Hide()
	}
}

// menuPop is an open menu, or something else that pops up: the glass under it, and a clear layer
// over the window that closes it when something else is clicked.
type menuPop struct {
	s     *Shell
	c     fyne.Canvas
	layer *fyne.Container
	float *kit.Float
	menu  *kit.MenuList // nil for something else
	bar   int           // which of the menu bar's menus it is, or -1
	title *kit.Button   // its title there
	at    fyne.Position
	width float32 // at least this wide: as wide as the dropdown it is the list of
	shown bool
}

// Hide closes the menu.
func (p *menuPop) Hide() {
	if !p.shown {
		return
	}
	p.shown = false
	if p.menu != nil {
		p.menu.Leave()
	}
	p.c.Overlays().Remove(p.layer)
	if p.title != nil {
		p.title.SetHeld(false)
	}
}

// Visible reports whether the menu is open.
func (p *menuPop) Visible() bool { return p.shown }

// typed is a key while the menu is open: the arrows go through it, and from one of the menu bar's
// menus to the next; Enter and Space choose the row; Escape closes it.
func (p *menuPop) typed(k fyne.KeyName) {
	m := p.menu
	switch {
	case k == fyne.KeyEscape:
		p.Hide()
	case p.bar >= 0 && (k == fyne.KeyLeft || k == fyne.KeyRight):
		step := 1
		if k == fyne.KeyLeft {
			step = len(menus) - 1
		}
		p.s.openBarMenu((p.bar + step) % len(menus))
		p.s.openMenu.menu.First()
	case m == nil:
	case k == fyne.KeyDown:
		m.Step(1)
	case k == fyne.KeyUp:
		m.Step(-1)
	case k == fyne.KeyHome:
		m.First()
	case k == fyne.KeyEnd:
		m.Last()
	case k == fyne.KeyReturn || k == fyne.KeyEnter || k == fyne.KeySpace:
		m.Choose()
	}
}

// over is the pointer over the window while the menu is open: on another title of the menu bar, that
// menu opens in its place.
func (p *menuPop) over(at fyne.Position) {
	if p.bar < 0 {
		return
	}
	for i, title := range p.s.menuBar.Objects {
		if i != p.bar && within(title, at) {
			p.s.openBarMenu(i)
			return
		}
	}
}

// menuLayout puts the menu at its place, moved in to stay on the window, over a full-window
// catcher.
type menuLayout struct{ p *menuPop }

func (l *menuLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(size)
	ms := objs[1].MinSize()
	ms.Width, ms.Height = max(ms.Width, l.p.width), min(ms.Height, size.Height)
	x := max(0, min(l.p.at.X, size.Width-ms.Width))
	y := max(0, min(l.p.at.Y, size.Height-ms.Height))
	objs[1].Move(fyne.NewPos(x, y))
	objs[1].Resize(ms)
}

func (l *menuLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

// menuCatcher is the clear layer under an open menu: a click outside the menu closes it, and it has
// the keyboard for it.
type menuCatcher struct {
	widget.BaseWidget
	p *menuPop
}

var (
	_ fyne.Focusable    = (*menuCatcher)(nil)
	_ desktop.Hoverable = (*menuCatcher)(nil)
)

func newMenuCatcher(p *menuPop) *menuCatcher {
	c := &menuCatcher{p: p}
	c.ExtendBaseWidget(c)
	return c
}

func (c *menuCatcher) Tapped(*fyne.PointEvent)          { c.p.Hide() }
func (c *menuCatcher) TappedSecondary(*fyne.PointEvent) { c.p.Hide() }
func (c *menuCatcher) MouseIn(e *desktop.MouseEvent)    { c.p.over(e.AbsolutePosition) }
func (c *menuCatcher) MouseMoved(e *desktop.MouseEvent) { c.p.over(e.AbsolutePosition) }
func (c *menuCatcher) MouseOut()                        {}
func (c *menuCatcher) FocusGained()                     {}
func (c *menuCatcher) FocusLost()                       {}
func (c *menuCatcher) TypedRune(r rune) {
	if r == ' ' {
		c.p.typed(fyne.KeySpace)
	}
}
func (c *menuCatcher) TypedKey(e *fyne.KeyEvent) {
	if e.Name != fyne.KeySpace { // it comes as a rune, too
		c.p.typed(e.Name)
	}
}

func (c *menuCatcher) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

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
		s.grey(it, s.whyNot(id))
		items = append(items, it)
	}
	return fyne.NewMenu(title, items...)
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
