package shell

import (
	"fmt"
	"github.com/obstinix/PyxForge/internal/term"
	"github.com/obstinix/PyxForge/internal/ui/termview"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/obstinix/PyxForge/internal/command"
	"github.com/obstinix/PyxForge/internal/git"
	"github.com/obstinix/PyxForge/internal/ui/commandpalette"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// oldNames are what commands were called before 3.2: the palette still finds them by these.
var oldNames = map[string]string{"view.explorer": "Toggle left sidebar", "view.panel": "Toggle bottom dock",
	"view.inspector": "Toggle right sidebar (inspector)", "view.ribbonNames": "Toggle names in the ribbon", "terminal.toggle": "Toggle terminal",
	"view.focusPanel": "Focus panel", "file.closeWorkspace": "Close workspace", "terminal.closeExited": "Close exited terminals"}

// registerCommands registers every action once. Only commands that do something real
// are registered. The keyboard policy is in keymap.go and docs/KEYMAP.md.
func (s *Shell) registerCommands() {
	// add registers a command; its first shortcut is the one the palette and menus show. Run from
	// anywhere, a command that cannot do anything now says why instead (available.go).
	add := func(id, category, title string, sc *desktop.CustomShortcut, do func(), more ...*desktop.CustomShortcut) {
		run := func() {
			if why := s.whyNot(id); !why.none() {
				s.refuse(why)
				return
			}
			do()
		}
		keys := ""
		s.cmdRuns[id] = run
		if sc != nil {
			keys = shortcutLabel(sc)
			s.bindKey(sc, run)
			s.cmdKeys[id] = sc
			s.defaultKeys[id] = sc
		}
		for _, m := range more {
			s.bindKey(m, run)
		}
		s.cmds.Add(command.Command{ID: id, Title: title, Also: oldNames[id], Category: category, Keys: keys, Run: run})
	}

	add("view.commands", "View", "Show all commands", chord(fyne.KeyP), s.ShowCommands)
	add("go.file", "Go", "Go to file", ctrl(fyne.KeyP), s.QuickOpen)
	add("go.line", "Go", "Go to line…", nil, s.goToLine)
	// The native editor's language features. They act on the document in the selected
	// tab.
	onDoc := func(f func(*nativeDoc)) func() {
		return func() {
			if d := s.activeDoc(); d != nil {
				f(d)
				return
			}
			s.Notify(notifications.Info, "No file in the editor", "Open a file in PyxForge's editor first.")
		}
	}
	add("editor.definition", "Go", "Go to definition (F12 in the editor)", nil, onDoc(func(d *nativeDoc) { s.nat.definition(d) }))
	add("editor.references", "Go", "Find references (Shift+F12 in the editor)", nil, onDoc(func(d *nativeDoc) { s.nat.references(d) }))
	add("editor.symbols", "Go", "Go to symbol in file", chord(fyne.KeyO), onDoc(func(d *nativeDoc) { s.nat.symbols(d) }))
	add("editor.hover", "Editor", "Show hover information (Ctrl+K in the editor)", nil, onDoc(func(d *nativeDoc) { s.nat.hover(d) }))
	add("editor.rename", "Editor", "Rename symbol… (F2 in the editor)", nil, onDoc(s.nativeRename))
	add("editor.format", "Editor", "Format document", nil, onDoc(func(d *nativeDoc) { s.nat.format(d) }))
	add("editor.comment", "Editor", "Toggle line comment (Ctrl+/ in the editor)", nil, onDoc(func(d *nativeDoc) {
		d.ed.ToggleComment()
		s.nat.edited(d)
		d.ed.Refresh()
	}))
	add("editor.fold", "Editor", "Fold or unfold block", nil, onDoc(func(d *nativeDoc) {
		if !d.ed.ToggleBlock(d.ed.Cur.Line) {
			s.refuse(reason{"Nothing to fold", "The cursor is not in a block that spans lines."})
			return
		}
		d.ed.Refresh()
	}))
	add("file.new", "File", "New file", ctrl(fyne.KeyN), s.newUntitled)
	add("file.open", "File", "Open file…", ctrl(fyne.KeyO), s.openFileDialog)
	add("view.explorer", "View", "Show or hide left sidebar", chord(fyne.KeyE), s.ToggleExplorer)
	add("view.panel", "View", "Show or hide bottom dock", chord(fyne.KeyJ), s.ToggleDock)
	add("view.panelMax", "View", "Maximize or restore bottom dock", nil, s.ToggleDockMax)
	add("view.inspector", "View", "Show or hide right sidebar", chord(fyne.KeyI), s.ToggleInspector)
	add("view.closeEditor", "View", "Close editor tab", ctrl(fyne.KeyW), s.closeEditor)
	add("view.closeAll", "View", "Close all editor tabs", chord(fyne.KeyW), s.closeAllTabs)
	add("view.closeOthers", "View", "Close other editor tabs", nil, func() {
		if it := s.editors.Selected(); it != nil {
			s.closeOthers(it)
		}
	})
	add("view.closeRight", "View", "Close editor tabs to the right", nil, func() {
		if it := s.editors.Selected(); it != nil {
			s.closeToTheRight(it)
		}
	})
	add("view.closeSaved", "View", "Close saved editor tabs", nil, s.closeSaved)
	add("view.pinTab", "View", "Pin or unpin editor tab", nil, s.togglePinTab)
	add("view.moveTabLeft", "View", "Move editor tab left", nil, func() { s.moveTab(-1) })
	add("view.moveTabRight", "View", "Move editor tab right", nil, func() { s.moveTab(1) })
	add("view.splitRight", "View", "Split editor right", nil, s.splitRight)
	add("view.moveToLeftGroup", "View", "Move editor to left group", nil, s.moveLeft)
	add("view.nextGroup", "View", "Focus next editor group", nil, func() { s.focusGroup(1) })
	add("view.previousGroup", "View", "Focus previous editor group", nil, func() { s.focusGroup(-1) })
	add("view.joinGroups", "View", "Join all editor groups", nil, s.joinGroups)
	add("file.save", "File", "Save", ctrl(fyne.KeyS), s.saveCurrent)
	add("file.saveAs", "File", "Save as…", chord(fyne.KeyS), s.saveAsDialog)
	add("file.saveAll", "File", "Save all", nil, s.saveAll)
	add("app.exit", "File", "Exit", nil, s.confirmQuit)
	for _, e := range []struct{ id, title string }{{"undo", "Undo"}, {"redo", "Redo"}, {"cut", "Cut"},
		{"copy", "Copy"}, {"paste", "Paste"}, {"selectAll", "Select all"}} {
		add("edit."+e.id, "Edit", e.title, nil, func() { s.editAction(e.id) })
	}
	add("edit.find", "Edit", "Find", ctrl(fyne.KeyF), func() { s.find.open(false) })
	add("edit.replace", "Edit", "Find and replace", ctrl(fyne.KeyH), func() { s.find.open(true) })
	add("build.run", "Build", "Build", chord(fyne.KeyB), func() {
		s.showDockItem(s.buildp.tab)
		s.buildp.start()
	})
	add("build.stop", "Build", "Stop build", nil, s.buildp.halt)
	add("workspace.trust", "Project", "Trust this folder", nil, s.trustFolder)
	add("workspace.revokeTrust", "Project", "Revoke trust for this folder", nil, s.revokeTrust)
	add("problems.next", "Go", "Next problem", chord(fyne.KeyF8), func() { s.stepProblem(1) })
	add("problems.previous", "Go", "Previous problem", chord(fyne.KeyF7), func() { s.stepProblem(-1) })
	add("build.profile", "Build", "Choose build profile", nil, s.chooseBuildProfile)
	add("git.refresh", "Git", "Refresh status", nil, func() { s.gitp.tell = true; s.gitp.refresh() })
	add("git.diffCurrent", "Git", "Show changes in current file", nil, s.gitp.diffCurrent)
	add("git.fetch", "Git", "Fetch", nil, s.gitp.fetch)
	add("git.pull", "Git", "Pull", nil, s.gitp.pull)
	add("git.push", "Git", "Push", nil, s.gitp.push)
	add("git.addRemote", "Git", "Add remote…", nil, func() { s.gitp.addRemote(nil) })
	add("git.init", "Git", "Initialize repository…", nil, s.gitp.initRepo)
	add("git.continue", "Git", "Continue merge or rebase", nil, s.gitp.continueOperation)
	add("git.abort", "Git", "Abort merge or rebase…", nil, s.gitp.abortOperation)
	add("git.stageAll", "Git", "Stage all changes", nil, func() { s.gitp.apply("stage", true, nil) })
	add("git.switchBranch", "Git", "Switch branch…", nil, s.gitp.chooseBranch)
	add("git.createBranch", "Git", "Create branch…", nil, s.gitp.createBranch)
	add("git.worktrees", "Git", "Worktrees…", nil, s.gitp.worktrees)
	add("git.createWorktree", "Git", "Create worktree…", nil, s.gitp.createWorktree)
	add("git.deleteBranch", "Git", "Delete branch…", nil, s.gitp.deleteBranch)
	add("git.stash", "Git", "Stash changes…", nil, s.gitp.stashChanges)
	add("git.stashApply", "Git", "Apply stash…", nil, func() {
		s.gitp.chooseStash("Apply a stash (it is kept)", func(st git.Stash) { s.gitp.applyStash(st.Ref, false) })
	})
	add("git.stashPop", "Git", "Pop stash…", nil, func() {
		s.gitp.chooseStash("Pop a stash (applied, then removed)", func(st git.Stash) { s.gitp.applyStash(st.Ref, true) })
	})
	add("git.stashDrop", "Git", "Drop stash…", nil, func() { s.gitp.chooseStash("Drop a stash", s.gitp.dropStash) })
	add("git.commit", "Git", "Commit…", nil, func() {
		s.showDockItem(s.gitp.tab)
		s.gitp.refresh()
		s.win.Canvas().Focus(s.gitp.message)
	})
	add("run.file", "Run", "Run current file", chord(fyne.KeyF9), func() { s.runCurrentFile(runPlain) })
	add("run.debugFile", "Run", "Debug current file", nil, func() { s.runCurrentFile(runDebug) })
	add("run.debugFileTerminal", "Run", "Debug current file in the terminal", nil, func() { s.runCurrentFile(runDebugIn) })
	add("run.run", "Run", "Run in QEMU", chord(fyne.KeyR), func() { s.mach.start(false) })
	add("run.debug", "Run", "Debug in QEMU", chord(fyne.KeyD), func() { s.mach.start(true) })
	add("run.stop", "Run", "Stop QEMU", chord(fyne.KeyF2), s.mach.halt)
	add("machine.setup", "Run", "Set up machine…", nil, s.mach.setup)
	add("debug.continue", "Debug", "Continue", chord(fyne.KeyF5), func() {
		if s.host.active() {
			s.host.cont()
		} else {
			s.mach.cont()
		}
	})
	add("debug.pause", "Debug", "Pause", nil, func() {
		if s.host.active() {
			s.host.pause()
		} else if !s.mach.paused {
			s.mach.togglePause()
		}
	})
	// A program steps by source line, the machine by instruction: one pair of keys for both.
	add("debug.stepInstruction", "Debug", "Step into", chord(fyne.KeyF11), func() {
		if s.host.active() {
			s.host.stepInto()
		} else {
			s.mach.stepInstruction()
		}
	})
	add("debug.nextInstruction", "Debug", "Step over", chord(fyne.KeyF10), func() {
		if s.host.active() {
			s.host.stepOver()
		} else {
			s.mach.nextInstruction()
		}
	})
	add("debug.stepOut", "Debug", "Step out", chord(fyne.KeyF12), s.host.stepOut)
	// Both act on what is being debugged: the program, else the machine.
	add("debug.stop", "Debug", "Stop debugging", nil, func() {
		if s.host.active() {
			s.host.stopDebugging()
		} else {
			s.mach.halt()
		}
	})
	add("debug.restart", "Debug", "Restart debugging", nil, func() {
		if s.host.active() || s.mach.dbg == nil {
			s.host.restart()
		} else {
			s.mach.start(true)
		}
	})
	add("inspector.disassembleAs", "Debug", "Disassemble as…", nil, s.mviews.disassembleAs)
	add("snapshot.capture", "Debug", "Capture snapshot…", nil, s.snaps.capture)
	add("snapshot.compare", "Debug", "Compare snapshots…", nil, func() {
		s.snaps.refresh()
		s.snaps.chooseCompare()
	})
	add("machine.save", "Run", "Save machine state…", nil, s.snaps.saveMachine)
	add("machine.restore", "Run", "Restore machine state…", nil, func() { s.snaps.chooseMachine("Restore a machine state", s.snaps.restoreMachine) })
	add("machine.delete", "Run", "Delete machine state…", nil, func() { s.snaps.chooseMachine("Delete a machine state", s.snaps.deleteMachine) })
	add("debug.breakpoint", "Debug", "Add breakpoint…", nil, s.mach.addBreakpoint)
	add("debug.toggleBreakpoint", "Debug", "Toggle breakpoint", nil, s.toggleBreakpoint)
	add("bookmarks.toggle", "Bookmarks", "Toggle bookmark", nil, s.toggleBookmark)
	add("bookmarks.next", "Bookmarks", "Go to next bookmark", nil, s.nextBookmark)
	// Shown in the menu only: the editor takes F9 itself, so a terminal keeps it.
	s.cmdKeys["debug.toggleBreakpoint"] = &desktop.CustomShortcut{KeyName: fyne.KeyF9}
	add("qemu.monitor", "Run", "QEMU monitor command…", nil, func() {
		s.mach.showTab()
		s.win.Canvas().Focus(s.mach.monitor)
	})
	showTerm := func(run func()) func() {
		return func() {
			s.showDockItem(s.term.tab)
			run()
		}
	}
	add("view.graph", "View", "Open graph view", nil, s.openGraph)
	add("notes.new", "Notes", "New note…", nil, func() { s.newNote("") })
	add("notes.fromSelection", "Notes", "New note from selection…", nil, s.noteFromSelection)
	add("notes.devLog", "Notes", "Open today's dev log", nil, s.openDevLog)
	add("notes.insertLink", "Notes", "Insert link to current location", nil, s.insertLink)
	add("notes.preview", "Notes", "Open Markdown preview", nil, s.openPreview)
	add("notes.backlinks", "Notes", "Show backlinks", nil, s.ShowBacklinks)
	add("view.localGraph", "View", "Show local graph", nil, s.ShowLocalGraph)
	add("terminal.new", "Terminal", "New terminal", chord(fyne.KeyBackTick), showTerm(s.term.newSession))
	add("terminal.toggle", "Terminal", "Show or hide terminal", ctrl(fyne.KeyBackTick), s.toggleTerminal)
	add("terminal.switch", "Terminal", "Switch terminal…", nil, s.term.chooseSession)
	add("terminal.next", "Terminal", "Next terminal", chord(fyne.KeyRightBracket), showTerm(func() { s.term.cycle(1) }))
	add("terminal.previous", "Terminal", "Previous terminal", chord(fyne.KeyLeftBracket), showTerm(func() { s.term.cycle(-1) }))
	add("terminal.rename", "Terminal", "Rename terminal…", nil, s.term.renameCurrent)
	add("terminal.restart", "Terminal", "Restart terminal", nil, showTerm(s.term.restart))
	add("terminal.clear", "Terminal", "Clear terminal", nil, showTerm(s.term.clear))
	add("terminal.close", "Terminal", "Close terminal", nil, s.term.closeCurrent)
	add("terminal.closeExited", "Terminal", "Close ended terminals", nil, s.term.closeExited)
	add("terminal.split", "Terminal", "Split terminal right", nil, showTerm(func() { s.term.splitRight(nil) }))
	add("terminal.unsplit", "Terminal", "Close terminal split", nil, s.term.unsplit)
	// The shell in the terminal keeps every plain-Ctrl key, so these are Ctrl+Shift chords.
	add("terminal.find", "Terminal", "Find in terminal output", chord(fyne.KeyF), s.term.find.open)
	add("terminal.previousPrompt", "Terminal", "Previous command in terminal", chord(fyne.KeyUp), showTerm(func() { s.term.view.JumpPrompt(-1) }))
	onBlock := func(f func(v *termview.View, b term.Block)) func() {
		return func() {
			v := s.term.view
			if b, ok := v.CurrentBlock(); ok {
				f(v, b)
				return
			}
			s.Notify(notifications.Info, "No command", "Command blocks show in shells PyxForge starts with them on: PowerShell, bash, zsh or fish.")
		}
	}
	add("terminal.copyCommand", "Terminal", "Copy terminal command", nil, onBlock(func(v *termview.View, b term.Block) { v.CopyCommand(b) }))
	add("terminal.copyOutput", "Terminal", "Copy terminal command's output", nil, onBlock(func(v *termview.View, b term.Block) { v.CopyOutput(b) }))
	add("terminal.rerun", "Terminal", "Rerun terminal command", nil, onBlock(func(v *termview.View, b term.Block) { v.Rerun(b) }))
	add("terminal.collapse", "Terminal", "Collapse or expand terminal command", nil, onBlock(func(v *termview.View, b term.Block) { v.ToggleCollapse(b) }))
	add("terminal.sendToProblems", "Terminal", "Send terminal command to Problems", nil, onBlock(func(v *termview.View, b term.Block) {
		s.sendBlockToProblems(b, term.OutputText(v.Screen(), b))
	}))
	add("terminal.nextPrompt", "Terminal", "Next command in terminal", chord(fyne.KeyDown), showTerm(func() { s.term.view.JumpPrompt(1) }))
	add("file.openFolder", "File", "Open folder…", nil, s.openFolder)
	add("file.recent", "File", "Open recent…", nil, s.chooseRecent)
	add("explorer.reload", "Explorer", "Reload", nil, s.reloadExplorer)
	add("explorer.newFile", "Explorer", "New file…", nil, func() { s.newEntry(false) })
	add("explorer.newFolder", "Explorer", "New folder…", nil, func() { s.newEntry(true) })
	add("explorer.reveal", "Explorer", "Reveal active file", nil, s.revealActive)
	add("explorer.collapseAll", "Explorer", "Collapse all folders", nil, s.explorer.CollapseAll)
	add("file.copyPath", "File", "Copy path of active file", nil, func() { s.copyActivePath(false) })
	add("file.copyRelativePath", "File", "Copy relative path of active file", nil, func() { s.copyActivePath(true) })
	add("tools.check", "Tools", "Check toolchain", nil, func() { s.checkTools(true) })
	add("tools.doctor", "Tools", "Doctor…", nil, s.openDoctor)
	add("tools.dependencies", "Tools", "Dependency manager…", nil, s.openDependencies)
	add("view.nextTab", "View", "Next tab", ctrlTab(false), func() { s.cycleTab(1) }, chord(fyne.KeyPageDown))
	add("view.previousTab", "View", "Previous tab", ctrlTab(true), func() { s.cycleTab(-1) }, chord(fyne.KeyPageUp))
	add("view.focusExplorer", "View", "Focus explorer", nil, s.FocusExplorer)
	add("view.focusEditor", "View", "Focus editor", nil, func() { s.FocusEditor(); s.focusWelcome() })
	add("view.focusPanel", "View", "Focus bottom dock", nil, s.FocusPanel)
	add("view.focusInspector", "View", "Focus right sidebar", nil, s.FocusInspector)
	// Every panel has a Show command and a Move command per area (every panel,
	// layout, theme and setting is in the palette). The old IDs stay as names for the same
	// panels: panel.qemu is the Machine panel, inspector.* the right sidebar's.
	panelKeys := map[string]fyne.KeyName{"problems": fyne.KeyM, "git": fyne.KeyG}
	alias := map[string][]string{"machine": {"panel.qemu"}, "registers": {"inspector.registers"},
		"flags": {"inspector.flags"}, "hex": {"inspector.hex"}, "map": {"inspector.map"}, "disasm": {"inspector.disasm"},
		"memory": {"inspector.memory"}, "stack": {"inspector.stack"}, "localGraph": {"inspector.graph"},
		"backlinks": {"inspector.backlinks"}}
	for _, id := range s.panelOrder {
		p := s.panels[id]
		var sc *desktop.CustomShortcut
		if k, ok := panelKeys[id]; ok {
			sc = chord(k)
		}
		show := func() {
			if p.parked {
				s.showMachineTools()
			}
			s.showPanel(id)
		}
		add("panel."+id, "Panel", "Show "+inWords(p.title()), sc, show)
		for _, a := range alias[id] {
			add(a, "Panel", "Show "+inWords(p.title()), nil, show)
		}
		for a := areaID(0); a < areaCount; a++ {
			add("panel."+id+".to."+areaKeys[a], "Panel", "Move "+inWords(p.title())+" to the "+a.label(), nil,
				func() { s.movePanel(id, a) })
		}
	}
	// Every Settings page and every setting has a command that opens Settings there.
	pages, rows := s.settingsIndex()
	for _, p := range pages {
		add("settings.page."+p[0], "Settings", p[1], nil, func() { s.openSettingsAt(p[0]) })
	}
	for i, r := range rows {
		add(fmt.Sprintf("settings.row.%s.%d", r[0], i), "Setting", r[2]+" ("+r[1]+")", nil, func() { s.openSetting(r[0], r[2]) })
	}
	add("layout.choose", "Layout", "Apply a layout…", nil, s.chooseLayout)
	add("layout.save", "Layout", "Save current layout…", nil, s.saveLayoutAs)
	add("layout.reset", "Layout", "Reset layout", nil, s.resetLayout)
	add("view.ribbonNames", "View", "Show or hide names in the ribbon", nil, func() { s.setRibbonLabels(s.ribbonTop.Compact) })
	add("prefs.settings", "Settings", "Open settings", chord(fyne.KeyComma), s.openSettingsFocused)
	add("prefs.theme", "Settings", "Change theme", nil, s.chooseTheme)
	add("prefs.accent", "Settings", "Change accent", nil, s.chooseAccent)
	// One command per theme and accent, grouped so "theme" finds Change Theme first and
	// "theme mono" finds Monochrome.
	add("prefs.theme."+theme.SystemID, "Theme", "System", nil, func() { s.setPalette(theme.SystemID) })
	for _, p := range theme.Palettes {
		id := p.ID
		add("prefs.theme."+id, "Theme", p.Name, nil, func() { s.setPalette(id) })
	}
	for _, a := range theme.Accents {
		id := a.ID
		name := a.Name
		if id == theme.ThemeAccent.ID { // its name, Theme default, would be the first find for "theme"
			name = "Default accent"
		}
		add("prefs.accent."+id, "Accent", name, nil, func() { s.setAccent(id) })
	}
	add("prefs.reset", "Settings", "Reset appearance", nil, s.confirmReset)
	add("help.welcome", "Help", "Welcome", nil, func() { s.showWelcome(); s.focusWelcome() })
	add("help.setup", "Help", "Setup wizard…", nil, s.openSetupWizard)
	add("file.closeWorkspace", "File", "Close folder", nil, s.closeWorkspace)
	add("file.newProject", "File", "New project", nil, s.newProject)
	add("git.clone", "Git", "Clone Git repository", nil, s.cloneRepository)
	add("help.updates", "Help", "Check for updates…", nil, s.checkForUpdates)
	add("help.about", "Help", "About PyxForge", nil, s.about)
	add("help.keys", "Help", "Keyboard shortcuts", nil, s.ShowCommands) // the palette lists every key
	add("help.docs", "Help", "Documentation…", nil, s.chooseDoc)        // shipped with PyxForge: offline
}

func (s *Shell) setPalette(id string) {
	sel := s.sel
	sel.PaletteID = id
	s.SetSelection(sel)
	s.flashStatus(notifications.Info, "Theme: "+s.themeLabel()) // the theme in force may be the one chosen
}

func (s *Shell) setAccent(id string) {
	s.app.Preferences().SetBool(prefAccentChosen, true) // an explicit choice: kept as it is
	sel := s.sel
	sel.AccentID = id
	s.SetSelection(sel)
	s.flashStatus(notifications.Info, "Theme: "+s.themeLabel())
}

// chooseTheme lists the themes in the palette.
func (s *Shell) chooseTheme() {
	mark := func(id string) string {
		if s.sel.PaletteID == id {
			return "current"
		}
		return ""
	}
	items := []commandpalette.Item{{Title: "System", Detail: mark(theme.SystemID), Icon: icons.SunMoon,
		Run: func() { s.setPalette(theme.SystemID) }}}
	for _, p := range theme.Palettes {
		id := p.ID
		items = append(items, commandpalette.Item{Title: p.Name, Detail: mark(id), Icon: icons.Palette,
			Run: func() { s.setPalette(id) }})
	}
	s.palette.Show("Choose a theme", items)
}

func (s *Shell) chooseAccent() {
	var items []commandpalette.Item
	for _, a := range theme.Accents {
		id, detail := a.ID, ""
		if s.sel.AccentID == id {
			detail = "current"
		}
		items = append(items, commandpalette.Item{Title: a.Name, Detail: detail, Icon: icons.Circle,
			Run: func() { s.setAccent(id) }})
	}
	s.palette.Show("Choose an accent", items)
}

// chooseBuildProfile lists pyxforge.toml's profiles in the palette; choosing one builds it.
func (s *Shell) chooseBuildProfile() {
	if !s.buildp.reload() {
		s.showDockItem(s.buildp.tab)
		return
	}
	var items []commandpalette.Item
	for _, name := range s.buildp.pick.Options {
		detail := ""
		if name == s.buildp.pick.Selected {
			detail = "current"
		} else if p, ok := s.buildp.cfg.Profiles[name]; ok {
			detail = p.Description
		}
		items = append(items, commandpalette.Item{Title: name, Detail: detail, Icon: icons.Hammer, Run: func() {
			s.buildp.pick.SetSelected(name)
			s.showDockItem(s.buildp.tab)
			s.buildp.start()
		}})
	}
	s.palette.Show("Choose a build profile", items)
}
