package shell

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/obstinix/PyxForge/internal/git"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
)

// No control is ever dead without a word. A command that cannot do anything now has one reason,
// worked out here: menus and the palette show it greyed out with the reason, buttons have it in
// their tooltip, and its key says it in the status bar.

// reason is why a command cannot do anything now: a title and what would help. The zero reason is
// none: it can.
type reason struct{ title, what string }

func (r reason) none() bool { return r == reason{} }

// sentence is the reason in one line, for a tooltip.
func (r reason) sentence() string {
	if r.what == "" {
		return r.title
	}
	return r.title + ". " + r.what
}

// refuse says why a command did nothing.
func (s *Shell) refuse(r reason) { s.Notify(notifications.Info, r.title, r.what) }

// available reports whether a command can do something now.
func (s *Shell) available(id string) bool { return s.whyNot(id).none() }

// commandButton is an icon button that runs a command.
type commandButton struct {
	button   *kit.IconButton
	name, id string
}

// newCommandButton is an icon button that runs a command. Its tooltip is name and the command's
// key. While the command cannot do anything the button is greyed out, and its tooltip says why
// (syncButtons).
func (s *Shell) newCommandButton(n icons.Name, name, id string) *kit.IconButton {
	b := kit.NewIconButton(n, name, func() { s.cmds.Run(id) })
	s.cmdButtons = append(s.cmdButtons, commandButton{b, name, id})
	return b
}

// syncButtons brings the command buttons up to date: whether each can do something now, and its
// key, which Settings > Hotkeys may have changed. What changes either calls it.
func (s *Shell) syncButtons() {
	if len(s.cmdRuns) == 0 {
		return // the window is still being built
	}
	set := func(b *kit.IconButton, name, id string) {
		b.Label = s.withKey(name, id)
		why := s.whyNot(id)
		b.Allow(why.none(), why.title)
	}
	for _, c := range s.cmdButtons {
		set(c.button, c.name, c.id)
	}
	name, id := s.whatToRun()
	set(s.headerRun, name, id)
}

// withKey is a control's name with a command's key, for its tooltip.
func (s *Shell) withKey(name, id string) string {
	if k := s.keyLabel(id); k != "" {
		return name + " (" + k + ")"
	}
	return name
}

// The reasons more than one command has.
var (
	noFolder = reason{"No folder open", "Open a project folder first."}
	noFile   = reason{"No file in the editor", "Open a file in the editor first."}
	noTab    = reason{"No tab is open", "Open a file first."}
	noRepo   = reason{"Not a Git repository", "Git > Initialize repository… starts one in this folder."}
	// gitReading is what stands there until Git has looked at the folder, which takes seconds in a large one.
	gitReading = reason{"Git is still reading the folder", "Try again in a moment."}
	noSession  = reason{"No terminal session", "“New terminal” starts one."}
	noDebug    = reason{"Nothing is being debugged", "“Debug current file” debugs a program, “Debug in QEMU” a machine."}
	isRunning  = reason{"It is running", "Pause it, or let it reach a breakpoint, first."}
)

// unless is r when what a command needs is missing.
func unless(have bool, r reason) reason {
	if have {
		return reason{}
	}
	return r
}

// first is the first reason there is.
func first(rs ...reason) reason {
	for _, r := range rs {
		if !r.none() {
			return r
		}
	}
	return reason{}
}

// whyNot is why a command cannot do anything now, or no reason. A command that opens something, or
// asks for what it needs, has none.
func (s *Shell) whyNot(id string) reason {
	if id == "file.closeWorkspace" {
		return unless(s.root != "", reason{"No folder open", "There is none to close."})
	}
	switch group, _, _ := strings.Cut(id, "."); group {
	case "file", "edit", "editor", "go", "bookmarks", "notes":
		return s.whyNotFile(id)
	case "view":
		return s.whyNotView(id)
	case "git":
		return s.whyNotGit(id)
	case "build", "run", "debug", "machine", "qemu", "inspector", "snapshot", "problems":
		return s.whyNotRun(id)
	case "terminal":
		return s.whyNotTerminal(id)
	case "explorer", "workspace":
		return s.whyNotFolder(id)
	}
	return reason{}
}

func (s *Shell) whyNotFolder(id string) reason {
	switch id {
	case "explorer.reveal":
		return unless(s.activeFile() != "", reason{"No file to reveal", "Open a file in the editor first."})
	case "explorer.collapseAll":
		return first(unless(s.root != "", noFolder),
			unless(len(s.explorer.Expanded()) > 0, reason{"Nothing to collapse", "No folder is open in the explorer."}))
	}
	return unless(s.root != "", noFolder)
}

func (s *Shell) whyNotFile(id string) reason {
	doc := s.activeDoc()
	switch id {
	case "file.save", "file.saveAs":
		return unless(doc != nil, reason{"Nothing to save", "No file is open in the editor."})
	case "file.saveAll":
		modified := s.nat != nil && slices.ContainsFunc(s.allTabs(), func(it *container.TabItem) bool {
			d := s.docOf(it)
			return d != nil && d.ed.Buf.Modified()
		})
		return unless(modified, reason{"Nothing to save", "No file has unsaved changes."})
	case "file.recent":
		return unless(len(s.app.Preferences().StringList(prefRecentFiles))+len(s.recentFolders()) > 0,
			reason{"Nothing recent yet", "Files and folders you open are listed here."})
	case "file.copyPath", "file.copyRelativePath":
		return unless(s.activeFile() != "", reason{"No file to copy the path of", "Open a file in the editor first."})
	case "go.file":
		return unless(s.root != "", noFolder)
	case "go.line", "editor.definition", "editor.references", "editor.symbols", "editor.hover", "editor.rename",
		"editor.format", "editor.comment", "editor.fold":
		return unless(doc != nil, noFile)
	case "edit.find", "edit.replace":
		return unless(doc != nil, reason{"Nothing to search", "Find works in a file open in the editor."})
	case "edit.undo", "edit.redo", "edit.cut", "edit.copy", "edit.paste", "edit.selectAll":
		return s.whyNotEdit(id)
	case "bookmarks.toggle":
		return unless(doc != nil, reason{"No file to bookmark", "Open a file and put the cursor on the line."})
	case "bookmarks.next":
		return unless(len(s.bookmarks) > 0, reason{"No bookmarks", "“Toggle bookmark” marks the cursor's line."})
	case "notes.new", "notes.devLog":
		return unless(s.root != "", reason{"No folder open", "Notes live in a project's notes folder: open a folder first."})
	case "notes.fromSelection":
		return first(unless(s.root != "", reason{"No folder open", "Notes live in a project's notes folder: open a folder first."}),
			unless(doc != nil && doc.ed.HasSelection(), reason{"Nothing selected", "Select code in a file first."}))
	case "notes.insertLink":
		return unless(doc != nil, noFile)
	case "notes.preview":
		p := strings.ToLower(s.activeFile())
		return unless(strings.HasSuffix(p, ".md") || strings.HasSuffix(p, ".markdown"),
			reason{"Not a Markdown file", "Open a note or another .md file first."})
	}
	return reason{}
}

// whyNotEdit is why an item of the Edit menu has nothing to act on.
func (s *Shell) whyNotEdit(id string) reason {
	target := s.editTarget()
	if target == nil {
		return reason{"Nothing to edit", "Put the cursor in the editor or a text field first."}
	}
	doc := s.activeDoc()
	if doc == nil || target != fyne.Focusable(doc.ed) {
		return reason{}
	}
	switch id {
	case "edit.cut", "edit.copy":
		return unless(doc.ed.HasSelection(), reason{"Nothing selected", "Select some text first."})
	case "edit.undo":
		return unless(doc.ed.Buf.CanUndo(), reason{"Nothing to undo", "The file is as it was opened or saved."})
	case "edit.redo":
		return unless(doc.ed.Buf.CanRedo(), reason{"Nothing to redo", "“Redo” brings back what was undone last."})
	case "edit.paste":
		return unless(s.app.Clipboard().Content() != "", reason{"Nothing to paste", "The clipboard holds no text."})
	}
	return reason{}
}

func (s *Shell) whyNotView(id string) reason {
	g := s.editors
	if g == nil {
		return reason{}
	}
	n, at := len(g.Items), g.SelectedIndex()
	split := unless(len(s.groups) > 1, reason{"The editor is not split", "“Split editor right” puts a file beside another."})
	switch id {
	case "view.closeEditor", "view.pinTab", "view.focusEditor":
		return unless(len(s.allTabs()) > 0, noTab)
	case "view.closeAll":
		return first(unless(len(s.allTabs()) > 0, noTab), s.whyNotClose(s.allTabs(), noTab.title))
	case "view.closeOthers":
		if n == 0 {
			return noTab
		}
		return s.whyNotClose(slices.Concat(g.Items[:at], g.Items[at+1:]), "No other tab to close")
	case "view.closeRight":
		if n == 0 {
			return noTab
		}
		return s.whyNotClose(g.Items[at+1:], "No tab to the right")
	case "view.closeSaved":
		saved := slices.ContainsFunc(s.unpinned(s.allTabs()), func(it *container.TabItem) bool {
			d := s.docOf(it)
			return d == nil || !d.ed.Buf.Modified()
		})
		return first(unless(len(s.allTabs()) > 0, noTab), unless(saved, reason{"No saved tab to close", "Every tab is pinned or has unsaved changes."}))
	case "view.moveTabLeft":
		return first(unless(n > 0, noTab), unless(at > 0, reason{"The tab is the first already", ""}))
	case "view.moveTabRight":
		return first(unless(n > 0, noTab), unless(at < n-1, reason{"The tab is the last already", ""}))
	case "view.splitRight":
		return first(unless(n > 0, noTab), s.whyNotSplit(g))
	case "view.moveToLeftGroup":
		return first(split, unless(slices.Index(s.groups, g) > 0, reason{"There is no group to the left", ""}))
	case "view.nextGroup", "view.previousGroup", "view.joinGroups":
		return split
	case "view.nextTab", "view.previousTab":
		tabs := n
		switch s.active {
		case regionPanel:
			tabs = len(s.dock.Items)
		case regionInspector:
			tabs = len(s.areas[areaRight].panels)
		}
		return unless(tabs > 1, reason{"No other tab", "There is only one here."})
	case "view.graph":
		return unless(s.root != "", reason{"No folder open", "The graph shows a project's files: open a folder first."})
	}
	return reason{}
}

func (s *Shell) whyNotGit(id string) reason {
	if id == "git.clone" {
		return reason{}
	}
	if s.root == "" {
		return noFolder
	}
	g := s.gitp
	repo := unless(g.repo != nil, g.lack)
	reading := repo == gitReading
	switch id {
	case "git.init":
		return first(unless(!reading, gitReading), unless(g.repo == nil, reason{"Already a Git repository", "The Git panel shows its changes."}))
	case "git.refresh": // it looks again, for a repository made elsewhere too
		return reason{}
	case "git.stageAll":
		return first(repo, unless(!g.loaded || slices.ContainsFunc(g.status.Files, func(f git.File) bool { return f.Unstaged() || f.Conflicted() }),
			reason{"Nothing to stage", "Every change is staged already, or there is none."}))
	case "git.fetch", "git.pull", "git.push":
		return first(repo, unless(g.netBusy == "", reason{"Git is busy", "Wait for " + g.netBusy + ", or stop it in the Git panel."}))
	case "git.diffCurrent": // it opens the repository itself while the panel is still reading
		return first(unless(s.activeFile() != "", noFile), unless(g.repo != nil || reading, g.lack))
	case "git.continue":
		return unless(g.op != "", reason{"Nothing to continue", "Git has no merge, rebase, cherry-pick or revert in progress."})
	case "git.abort":
		return unless(g.op != "", reason{"Nothing to abort", "Git has no merge, rebase, cherry-pick or revert in progress."})
	}
	return repo
}

func (s *Shell) whyNotRun(id string) reason {
	doc, m := s.activeDoc(), s.mach
	host, machine := s.host.active(), m.inst != nil
	switch id {
	case "problems.next", "problems.previous":
		return unless(len(s.problems) > 0, reason{"No problems", "A build and the language servers list them."})
	case "build.run":
		return first(unless(s.root != "", noFolder), unless(!s.buildp.running, reason{"A build is running", "Stop it, or wait for it to end."}))
	case "run.run", "run.debug":
		return first(unless(s.root != "", noFolder), unless(!m.starting, reason{"The machine is starting", "“Stop QEMU” stops it."}))
	case "build.profile", "machine.setup":
		return unless(s.root != "", noFolder)
	case "build.stop":
		return unless(s.buildp.running, reason{"No build is running", "“Build” starts one."})
	case "run.file", "run.debugFile", "run.debugFileTerminal":
		return unless(doc != nil, reason{"No file to run", "Open a file in the editor first."})
	case "run.stop":
		return unless(machine || m.starting, reason{"QEMU is not running", "“Run in QEMU” starts it."})
	case "debug.toggleBreakpoint":
		return unless(doc != nil, reason{"No file in the editor", "A breakpoint is a line of a file open in the editor."})
	case "debug.continue":
		return first(unless(host || machine, noDebug),
			unless(host && s.host.state == hostStopped || !host && m.paused, reason{"It is running already", "“Pause” stops it."}))
	case "debug.pause":
		return first(unless(host || machine, noDebug),
			unless(host && s.host.state == hostRunning || !host && !m.paused, reason{"It is paused already", "“Continue” lets it run."}))
	case "debug.stepInstruction", "debug.nextInstruction":
		return first(unless(host || m.dbg != nil, noDebug), unless(host && s.host.state == hostStopped || !host && m.paused, isRunning))
	case "debug.stepOut":
		return first(unless(host || m.dbg != nil, noDebug),
			unless(host, reason{"No function to step out of", "A machine in QEMU steps by instruction: “Step into” and “Step over”."}),
			unless(s.host.state == hostStopped, isRunning))
	case "debug.stop":
		return unless(host || m.dbg != nil, noDebug)
	case "debug.restart":
		return unless(s.host.again != nil || m.dbg != nil, reason{"Nothing to restart", "“Debug current file” debugs a program, “Debug in QEMU” a machine."})
	case "debug.breakpoint":
		return unless(m.dbg != nil, reason{"No machine is being debugged", "“Debug in QEMU” starts one with GDB attached."})
	case "snapshot.capture":
		return unless(m.dbg != nil && m.paused, reason{"Nothing to capture", "“Capture” records a machine paused under GDB: “Debug in QEMU” stops one."})
	case "machine.save":
		return unless(machine, reason{"QEMU is not running", "“Run in QEMU” starts a machine whose state can be saved."})
	case "inspector.disassembleAs":
		return unless(s.root != "", noFolder)
	}
	return reason{}
}

func (s *Shell) whyNotTerminal(id string) reason {
	t := s.term
	if t == nil {
		return reason{}
	}
	switch id {
	case "terminal.switch", "terminal.rename", "terminal.restart", "terminal.clear", "terminal.close", "terminal.find":
		return unless(t.current != nil, noSession)
	case "terminal.next", "terminal.previous":
		return first(unless(len(t.sessions) > 0, noSession), unless(len(t.sessions) > 1, reason{"No other terminal", "“New terminal” starts a second one."}))
	case "terminal.closeExited":
		return unless(slices.ContainsFunc(t.sessions, func(ts *termSession) bool { return ts.done }), reason{"No terminal has ended", "Every session is still running."})
	case "terminal.split":
		return unless(len(t.panes) < 2, reason{"The terminal is split already", "It shows two sessions at most; close one first."})
	case "terminal.unsplit":
		return unless(len(t.panes) > 1, reason{"The terminal is not split", "“Split terminal right” shows a second session."})
	case "terminal.previousPrompt", "terminal.nextPrompt", "terminal.copyCommand", "terminal.copyOutput", "terminal.rerun",
		"terminal.collapse", "terminal.sendToProblems":
		if t.current == nil {
			return noSession
		}
		_, ok := t.view.CurrentBlock()
		return unless(ok, reason{"No command", "Command blocks show in shells PyxForge starts with them on: PowerShell, bash, zsh or fish."})
	}
	return reason{}
}
