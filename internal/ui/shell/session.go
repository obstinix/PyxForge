package shell

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/ui/graphview"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/workspace"
)

// captureState records the layout and open files for the next session.
func (s *Shell) captureState() workspace.State {
	st := workspace.State{Root: s.root, Expanded: s.explorer.Expanded(), Build: s.buildp.pick.Selected,
		Layout: s.captureLayout(), Layouts: s.layouts}
	if sel := s.dock.Selected(); sel != nil {
		st.PanelTab = sel.Text
	}
	st.Explorer, st.Panel, st.Inspector = &s.bench.explorerOn, &s.bench.dockOn, &s.bench.inspectorOn
	if strings.HasPrefix(st.PanelTab, "Problems") {
		st.PanelTab = "Problems" // the title carries a count
	}
	if size := s.win.Canvas().Size(); size.Width > 0 {
		st.Width, st.Height = size.Width, size.Height
	}
	st.ExplorerWidth, st.DockHeight, st.InspectorWidth = s.bench.explorerW, s.bench.dockH, s.bench.inspectorW
	st.Breakpoints = keptBreakpoints(s.breakpoints)
	st.Bookmarks, st.Watch = keptBreakpoints(s.bookmarks), s.watches
	if s.graphState != nil {
		st.Graph, _ = json.Marshal(s.graphState)
	}
	st.GraphPresets = s.graphPresetsRaw
	selected := s.editors.Selected()
	saved := 0 // groups with a file saved so far: a group of Settings alone is not kept
	for _, g := range s.groups {
		group := false
		for _, it := range g.Items {
			p := s.tabFile(it)
			if p == "" {
				continue
			}
			if !group {
				group = true
				saved++
			}
			st.Files = append(st.Files, p)
			st.Groups = append(st.Groups, saved-1)
			if g.Pinned(it) {
				st.Pinned = append(st.Pinned, p)
			}
			if it == selected {
				st.Active = p
			}
		}
	}
	if saved < 2 {
		st.Groups = nil // one group: nothing to record
	}
	return st
}

// tabFile is the file an editor tab shows, or "" for other tabs (Settings).
func (s *Shell) tabFile(it *container.TabItem) string {
	if s.nat != nil {
		if d := s.nat.docs[it]; d != nil {
			return d.path
		}
	}
	for p, t := range s.open {
		if t == it {
			return p
		}
	}
	return ""
}

// saveState writes the workspace state, when this shell keeps one.
func (s *Shell) saveState() {
	if s.states == nil || s.root == "" {
		return
	}
	st := s.captureState()
	if err := s.states.Save(st); err != nil {
		s.logf("Workspace layout not saved: %v", err)
		return
	}
	s.lastSaved, _ = json.Marshal(st)
}

// autosave writes the workspace state when it differs from what was last written, so a crash
// or a forced exit loses at most a few seconds of layout changes.
func (s *Shell) autosave() {
	if s.states == nil || s.root == "" || s.closed.Load() {
		return
	}
	if data, err := json.Marshal(s.captureState()); err == nil && !bytes.Equal(data, s.lastSaved) {
		s.saveState()
	}
}

// startAutosave runs autosave on the UI thread every interval until Shutdown.
func (s *Shell) startAutosave(every time.Duration) {
	t := time.NewTicker(every)
	go func() {
		defer t.Stop()
		for range t.C {
			if s.closed.Load() {
				return
			}
			s.dispatch(s.autosave)
		}
	}()
}

// restoreState brings back the previous session's layout and files.
func (s *Shell) restoreState() {
	if s.states == nil || s.root == "" {
		return
	}
	st := s.states.Load(s.root)
	if len(st.Graph) > 0 {
		var gs graphview.Settings
		if json.Unmarshal(st.Graph, &gs) == nil {
			s.graphState = &gs
		}
	}
	s.graphPresetsRaw = st.GraphPresets
	if st.Explorer != nil {
		s.bench.explorerOn = *st.Explorer
	}
	if st.Panel != nil {
		s.bench.dockOn = *st.Panel
	}
	if st.Inspector != nil {
		s.bench.inspectorOn = *st.Inspector
		s.inspectorAuto = false
	}
	s.bench.explorerW, s.bench.dockH, s.bench.inspectorW = st.ExplorerWidth, st.DockHeight, st.InspectorWidth
	s.layouts = st.Layouts
	if st.Layout != nil {
		if s.machineProject() || layoutHasMachine(st.Layout) {
			s.showMachineTools()
		}
		s.applyLayout(st.Layout)
	}
	s.syncLayoutList()
	s.relayout()
	for i, it := range s.dock.Items {
		if strings.HasPrefix(it.Text, st.PanelTab) && st.PanelTab != "" && it != s.term.tab {
			s.dock.SelectIndex(i) // the terminal is not started on its own at launch
		}
	}
	if st.Build != "" {
		s.app.Preferences().SetString(prefBuildPick, st.Build)
	}
	if s.opts.window == nil && st.Width >= 640 && st.Height >= 400 {
		s.fitWindow(fyne.NewSize(st.Width, st.Height)) // a screen may be smaller than the last one
	}
	s.explorer.Expand(st.Expanded)
	s.breakpoints = restoredBreakpoints(st.Breakpoints) // given to the editor when it starts
	s.bookmarks, s.watches = restoredBreakpoints(st.Bookmarks), st.Watch
	s.syncBookmarks()
	s.syncBreakpointList()
	if len(st.Files) > 0 {
		s.openFiles(st.Files, st.Active)
		if len(st.Groups) == len(st.Files) {
			for i, p := range st.Files {
				if it := s.tabFor(p); it != nil && st.Groups[i] > 0 {
					s.moveToGroup(it, min(st.Groups[i], len(s.groups)))
				}
			}
		}
		for _, p := range st.Pinned {
			if it := s.tabFor(p); it != nil {
				s.groupOf(it).SetPinned(it, true)
			}
		}
		if it := s.tabFor(st.Active); it != nil {
			s.selectTab(it, false)
		}
	}
}

// openFiles opens several files in order, then selects active. The editor opens them one
// after another, so tabs keep their order.
func (s *Shell) openFiles(files []string, active string) {
	for _, f := range files {
		s.OpenFile(f)
	}
	if active != "" {
		s.OpenFile(active)
	}
}

// newEntry asks for a path relative to the workspace and creates a file or a folder there.
// The entry starts in the active file's folder.
func (s *Shell) newEntry(dir bool) {
	if p := s.activeFile(); p != "" {
		s.newEntryIn(dir, filepath.Dir(p))
		return
	}
	s.newEntryIn(dir, "")
}

// newEntryIn is newEntry with the entry starting in folder (or the workspace's top, for "").
func (s *Shell) newEntryIn(dir bool, folder string) {
	if !s.requireWorkspace() {
		return
	}
	start := ""
	if folder != "" {
		if rel, err := filepath.Rel(s.root, folder); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			start = filepath.ToSlash(rel) + "/"
		}
	}
	what, verb := "File", "Create File"
	if dir {
		what, verb = "Folder", "Create Folder"
	}
	entry := s.newDialogEntry()
	entry.SetText(start)
	entry.SetPlaceHolder("path relative to " + filepath.Base(s.root))
	d := escForm("New "+what, verb, "Cancel",
		[]*widget.FormItem{widget.NewFormItem("Name", entry)}, func(ok bool) {
			if !ok {
				return
			}
			p, err := s.explorer.Create(entry.Text, dir)
			if err != nil {
				s.Notify(notifications.Error, "Cannot create "+strings.ToLower(what), err.Error())
				return
			}
			s.explorer.Reveal(p)
			if !dir {
				s.OpenFile(p)
			}
		}, s.win)
	d.Resize(fyne.NewSize(420, d.MinSize().Height))
	s.submitForm(d, entry)
	s.win.Canvas().Focus(entry)
	s.lastDialog = d
}

// activeFile is the file in the selected editor tab, or "".
func (s *Shell) activeFile() string {
	if it := s.editors.Selected(); it != nil {
		return s.tabFile(it)
	}
	return ""
}

// revealActive shows the active file in the explorer.
func (s *Shell) revealActive() {
	p := s.activeFile()
	if p == "" {
		s.Notify(notifications.Info, "No file to reveal", "Open a file in the editor first.")
		return
	}
	if !s.bench.explorerOn {
		s.ToggleExplorer()
	}
	s.explorer.Reveal(p)
	s.FocusExplorer()
}
