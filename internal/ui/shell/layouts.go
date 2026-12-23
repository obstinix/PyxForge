package shell

import (
	"maps"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/commandpalette"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
	"github.com/obstinix/PyxForge/internal/workspace"
)

// Saved layouts: where the panels are, kept by name with the workspace,
// so "debugging" and "writing" can each be one click. Reset Layout puts everything back.

// buildWorkbenchPanels registers Search, Outline, Bookmarks, Breakpoints and Watch.
func (s *Shell) buildWorkbenchPanels() {
	s.buildWorkbenchExtras()
	s.buildDebugPanels()
	s.layoutList = container.NewVBox()
	save := kit.NewButtonWithIcon("Save Current Layout…", icons.Save, s.saveLayoutAs)
	reset := kit.NewButtonWithIcon("Reset Layout", icons.Refresh, s.resetLayout)
	body := container.NewBorder(
		container.New(layout.NewCustomPaddedLayout(theme.Space2, theme.Space2, theme.Space2, theme.Space2),
			container.NewVBox(save, reset)),
		nil, nil, nil, container.NewVScroll(s.layoutList))
	s.registerPanel(&panel{id: "layouts", icon: icons.LayoutDashboard, home: areaLeft,
		item: container.NewTabItem("Layouts", body), onShow: s.syncLayoutList}, true)
	s.syncLayoutList()
}

// savedLayouts are the workspace's named layouts.
func (s *Shell) savedLayouts() map[string]workspace.Layout {
	if s.layouts == nil {
		s.layouts = map[string]workspace.Layout{}
	}
	return s.layouts
}

// syncLayoutList lists the saved layouts in the Layouts panel.
func (s *Shell) syncLayoutList() {
	if s.layoutList == nil {
		return
	}
	s.layoutList.RemoveAll()
	names := slices.Sorted(maps.Keys(s.savedLayouts()))
	if len(names) == 0 {
		note := kit.NewParagraph("No saved layouts. Arrange the panels, then Save Current Layout.", kit.Tertiary)
		s.layoutList.Add(container.NewPadded(note))
	}
	for _, name := range names {
		apply := kit.NewButton(name, func() { s.useLayout(name) })
		apply.Variant = kit.ButtonGhost
		del := headerButton(icons.X, "Delete the layout "+name, func() { s.deleteLayout(name) })
		s.layoutList.Add(container.NewBorder(nil, nil, nil, del, apply))
	}
	s.layoutList.Refresh()
}

// saveLayoutAs asks for a name and saves the current layout under it.
func (s *Shell) saveLayoutAs() {
	entry := s.newDialogEntry()
	entry.SetPlaceHolder("Debugging")
	d := escForm("Save Layout", "Save", "Cancel", []*widget.FormItem{widget.NewFormItem("Name", entry)}, func(ok bool) {
		name := strings.TrimSpace(entry.Text)
		if !ok || name == "" {
			return
		}
		s.saveLayout(name)
	}, s.win)
	d.Resize(fyne.NewSize(380, d.MinSize().Height))
	s.submitForm(d, entry)
	s.win.Canvas().Focus(entry)
	s.lastDialog = d
}

// saveLayout keeps the current layout under name, replacing one of that name.
func (s *Shell) saveLayout(name string) {
	s.savedLayouts()[name] = *s.captureLayout()
	s.syncLayoutList()
	s.saveState()
	s.Notify(notifications.Success, "Layout saved", name+" is in Layouts and the command palette.")
}

// useLayout puts the panels where a saved layout has them.
func (s *Shell) useLayout(name string) {
	l, ok := s.savedLayouts()[name]
	if !ok {
		return
	}
	s.applyLayout(&l)
}

func (s *Shell) deleteLayout(name string) {
	delete(s.savedLayouts(), name)
	s.syncLayoutList()
	s.saveState()
}

// chooseLayout lists the saved layouts in the palette, with Save and Reset.
func (s *Shell) chooseLayout() {
	var items []commandpalette.Item
	for _, name := range slices.Sorted(maps.Keys(s.savedLayouts())) {
		items = append(items, commandpalette.Item{Title: name, Detail: "layout", Icon: icons.PanelRight,
			Run: func() { s.useLayout(name) }})
	}
	items = append(items,
		commandpalette.Item{Title: "Save Current Layout…", Icon: icons.Save, Run: s.saveLayoutAs},
		commandpalette.Item{Title: "Reset Layout", Icon: icons.Refresh, Run: s.resetLayout})
	s.palette.Show("Apply a layout", items)
}
