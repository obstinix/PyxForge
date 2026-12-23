package shell

import (
	"fmt"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/textfile"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

func (s *Shell) buildEditor() fyne.CanvasObject {
	g := s.newGroup()
	s.groups = []*kit.Tabs{g}
	s.groupRow = container.New(groupsLayout{}, g)
	s.editors = g
	s.editorEmpty = kit.NewPane(kit.Base, s.emptyState())
	s.find = s.buildFindBar()
	// The find bar sits under the file, where Neovim's own search line would be.
	s.editorPane = kit.NewPane(kit.Base, container.NewBorder(nil, s.find.box, nil, nil, s.groupRow))
	s.regionTabs(regionEditor, g)
	stack := container.NewStack(s.editorEmpty, s.editorPane)
	s.editorStack = stack
	s.syncEditor()
	return newRegionArea(stack, func() { s.activate(regionEditor) })
}

func (s *Shell) syncEditor() {
	s.explorer.SetActive(s.activeFile())
	s.graphs.syncLocal() // the Local Graph follows the active file
	s.syncOutline()      // and so does the Outline
	s.syncHeader()       // and the breadcrumb
	if len(s.allTabs()) == 0 {
		s.editorPane.Hide()
		s.editorEmpty.Show()
	} else {
		s.editorEmpty.Hide()
		s.editorPane.Show()
	}
}

// emptyState is what the editor area shows with no tabs open: real shortcuts, and an honest
// note about the editor.
func (s *Shell) emptyState() fyne.CanvasObject {
	title := kit.NewText("No file open", kit.Display, kit.Primary)
	title.TextSize = theme.TextHeading
	s.emptyKeys = container.New(layout.NewFormLayout())
	// The note wraps in a column, so the block fits the editor at its narrowest (PXF-DEF-006).
	note := widget.NewLabel("Files open in PyxForge's editor. Language servers installed on this computer add completion, diagnostics and go to definition.")
	note.Wrapping = fyne.TextWrapWord
	note.Importance = widget.LowImportance
	s.emptyNote = note
	// A label draws its text inside the theme's inner padding (Space2); the title and keys are
	// set in by as much so all three share a left edge (#51).
	s.emptyTitle = title
	head := container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space2, 0), container.NewVBox(title, s.emptyKeys))
	hero := kit.NewFacet(icons.FileCode) // the Welcome's low-poly medallion (Phase 9); it gives way when short
	hero.Side, hero.Leading = 96, theme.Space2
	return container.New(&column{max: 560}, container.NewVBox(hero, head, note))
}

// emptyStateCommands are the commands the empty state teaches, in order.
var emptyStateCommands = []string{"file.open", "go.file", "view.commands", "view.explorer", "view.panel", "prefs.settings"}

// fillEmptyKeys lists the empty state's commands with their bindings as registered, so the
// list cannot drift from the keymap.
func (s *Shell) fillEmptyKeys() {
	s.emptyKeys.RemoveAll()
	for _, id := range emptyStateCommands {
		c, ok := s.cmds.Get(id)
		if !ok || c.Keys == "" {
			continue
		}
		keys := kit.NewText(c.Keys, kit.Mono, kit.Tertiary)
		keys.TextSize = theme.TextSmall
		s.emptyKeys.Add(kit.NewText(c.Title, kit.Body, kit.Secondary))
		s.emptyKeys.Add(keys)
	}
}

// OpenFile opens a file in the editor, or selects its tab if it is already open. Without
// Neovim the file gets a placeholder tab that says how to enable editing.
func (s *Shell) OpenFile(p string) { s.openFile(p, true) }

// openFile opens p. With focus, the editor takes keyboard focus once the file shows, as after
// a click in the explorer, Quick Open or a problem; without it (a preview with Space), focus
// stays where it is.
func (s *Shell) openFile(p string, focus bool) {
	t, ok := s.open[p]
	if !ok && s.nat != nil {
		if d := s.nat.docFor(p); d != nil {
			t = d.item
		}
	}
	if t != nil {
		s.selectTab(t, focus)
		if focus {
			s.offerProjectForFile(p)
		}
		return
	}
	info, err := os.Stat(p)
	if err != nil {
		s.fileError(p, err)
		return
	}
	if info.Mode().IsRegular() && info.Size() > hexOnlyBytes {
		// Too large for the editor at all (owner review F4): the paged hex view reads only
		// what is on screen.
		s.openBinary(p, info, textfile.Info{Binary: true}, focus)
		return
	}
	if info.Mode().IsRegular() {
		ti, err := textfile.Detect(p)
		if err != nil {
			s.fileError(p, err)
			return
		}
		if ti.Binary {
			s.openBinary(p, info, ti, focus)
			if focus {
				s.offerProjectForFile(p)
			}
			return
		}
	}
	if s.startNative() {
		s.nat.open(p, focus)
		if focus {
			s.offerProjectForFile(p)
		}
		return
	}
	t = container.NewTabItem(filepath.Base(p), s.fileView(p, info))
	s.open[p] = t
	s.addRecent(prefRecentFiles, p)
	s.selectQuietly = true
	s.editors.Append(t)
	s.selectQuietly = false
	s.syncEditor()
	s.selectTab(t, focus)
	if focus {
		s.offerProjectForFile(p)
	}
}

// selectTab shows an open tab. With focus, the editor becomes the active region and takes
// keyboard focus after the current event: a tap on a tree row focuses the tree once its
// handler, which got here, has returned.
func (s *Shell) selectTab(t *container.TabItem, focus bool) {
	s.selectQuietly = true
	if g := s.groupOf(t); g != nil {
		g.Select(t)
		s.setActiveGroup(g) // Select reports nothing for a tab already selected in its group
	}
	s.selectQuietly = false
	if s.nat != nil {
		s.nat.selected(t, false) // the document, even when the tab was already the selected one
	}
	if focus {
		s.activate(regionEditor)
		s.dispatch(s.FocusEditor)
	}
}

// fileView holds an open file's place in a window where editing is off (tests): its facts,
// and that it cannot be edited here.
func (s *Shell) fileView(p string, info os.FileInfo) fyne.CanvasObject {
	rel, err := filepath.Rel(s.root, p)
	if err != nil {
		rel = p
	}
	facts := container.NewVBox(
		kit.NewText(filepath.ToSlash(rel), kit.Mono, kit.Secondary),
		kit.NewText(fmt.Sprintf("%s · modified %s", humanSize(info.Size()),
			info.ModTime().Format("2006-01-02 15:04")), kit.Body, kit.Tertiary),
	)
	return container.NewBorder(container.NewPadded(facts), nil, nil, nil,
		placeholder(icons.FileCode, "Editing is off", "Editing is turned off in this window."))
}

func humanSize(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	}
	if n < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
	return fmt.Sprintf("%.2f GB", float64(n)/(1024*1024*1024))
}

func (s *Shell) closeEditor() {
	if t := s.editors.Selected(); t != nil {
		s.editors.CloseIntercept(t)
	}
}

// saveCurrent writes the current buffer; saveAll writes every modified one. A buffer whose
// file changed on disk under unsaved changes is not written: the user is asked instead.
func (s *Shell) saveCurrent() {
	if d := s.activeDoc(); d != nil {
		s.nat.save(d)
		return
	}
	s.Notify(notifications.Info, "Nothing to save", "No file is open in the editor.")
}
func (s *Shell) saveAll() { s.editorSave(true) }

func (s *Shell) editorSave(all bool) {
	if s.nat == nil {
		return
	}
	if all {
		s.nat.saveAll()
	} else if d := s.activeDoc(); d != nil {
		s.nat.save(d)
	}
}
