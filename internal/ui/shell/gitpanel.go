package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/git"
	"github.com/obstinix/PyxForge/internal/toolchain"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// gitPanel is the Git tab: the branch, the changed files grouped as Git groups them, staging,
// committing, side-by-side diffs in an editor tab, and, in gitremote.go, fetch, pull, push
// and conflicts. Everything runs the git command; only Fetch, Pull and Push reach a remote.
type gitPanel struct {
	s       *Shell
	tab     *container.TabItem
	body    *fyne.Container
	view    fyne.CanvasObject
	list    *widget.List
	rows    []gitRow
	branch  *kit.Note // upstream and ahead/behind, beside the branch button; cut short first
	message *kit.Field
	commit  *kit.Button
	history *fyne.Container

	branchBtn *statusAction     // the current branch; opens the branch chooser
	barRow    *fyne.Container   // the tab's bar, laid out again when the branch changes
	bar       fyne.CanvasObject // the bar as placed: it scrolls sideways in a narrow panel
	stashBox  *fyne.Container
	stashes   []git.Stash

	unstageAll                 *kit.IconButton
	fetchBtn, pullBtn, pushBtn *kit.Button
	stopNet                    *kit.IconButton    // stops the fetch, pull or push running
	netBusy                    string             // what runs ("Pulling…"), or ""
	netStop                    context.CancelFunc // cancels it
	remotes                    []git.Remote
	banner                     *fyne.Container // the operation Git stopped in, above the files
	op                         string          // that operation (git.Repo.InProgress), or ""

	fetchTimer *time.Timer // the next background fetch (Settings › Source Control)
	fetches    int         // background fetches done, for tests

	repo    *git.Repo
	lack    reason // why repo is nil: Git has not read the folder yet, or what it said
	status  git.Status
	loaded  bool // a status has been read at least once
	running bool // a refresh is in flight
	again   bool // another refresh was asked for while one ran
	tell    bool // the user asked for the refresh: say when it is done
	done    chan struct{}
}

// gitRow is a group heading or a file in the list.
type gitRow struct {
	heading string
	count   string // how many files the heading is over
	file    git.File
	staged  bool // the row is in the Staged group: its action unstages
}

func (s *Shell) buildGitPanel() *container.TabItem {
	g := &gitPanel{s: s, lack: gitReading}
	s.gitp = g
	g.scheduleFetch()
	g.branch = kit.NewNote("").Small()
	g.branch.Truncation = fyne.TextTruncateEllipsis
	refresh := s.newCommandButton(icons.Refresh, "Refresh Git status", "git.refresh")
	stageAll := s.newCommandButton(icons.Plus, "Stage all changes", "git.stageAll")
	g.unstageAll = kit.NewIconButton(icons.Minus, "Unstage all", func() { g.apply("unstage", true, nil) })
	g.branchBtn = newStatusAction(icons.GitBranch, "branch", "Switch branch…", g.chooseBranch)
	stash := s.newCommandButton(icons.List, "Stash changes", "git.stash")
	g.fetchBtn = kit.NewButton("Fetch", g.fetch)
	g.pullBtn = kit.NewButton("Pull", g.pull)
	g.pushBtn = kit.NewButton("Push", g.push)
	for _, b := range []*kit.Button{g.fetchBtn, g.pullBtn, g.pushBtn} {
		b.Variant = kit.ButtonGhost
	}
	g.stopNet = kit.NewIconButton(icons.X, "Stop", g.stopNetwork)
	g.stopNet.Hide()
	// The upstream text gives way first; in a panel narrower than the rest, the bar scrolls
	// sideways rather than cutting buttons off.
	g.barRow = container.NewBorder(nil, nil, container.New(layout.NewCustomPaddedLayout(0, 0, -statusPad, 0), g.branchBtn),
		container.NewHBox(g.fetchBtn, g.pullBtn, g.pushBtn, g.stopNet, stageAll, g.unstageAll, stash, refresh), g.branch)
	g.bar = container.NewHScroll(g.barRow)
	top := dockBar(g.bar)

	g.list = widget.NewList(func() int { return len(g.rows) }, g.createRow, g.updateRow)
	g.list.HideSeparators = true
	g.list.OnSelected = func(i widget.ListItemID) {
		g.list.UnselectAll()
		switch {
		case i >= len(g.rows) || g.rows[i].heading != "":
		case g.rows[i].file.Conflicted(): // its markers are the thing to see, not a diff
			g.s.OpenFile(filepath.Join(g.repo.Root, filepath.FromSlash(g.rows[i].file.Path)))
		default:
			g.diff(g.rows[i].file)
		}
	}

	g.message = kit.NewMultiLineField()
	g.message.SetPlaceHolder("Commit message")
	g.message.Wrapping = fyne.TextWrapWord
	g.message.SetMinRowsVisible(2) // the recent commits show under it in a dock of the usual height
	g.commit = kit.NewButtonWithIcon("Commit", icons.GitCommit, g.doCommit)
	g.commit.Variant = kit.ButtonCTA
	g.commit.Allow(false, nothingStaged)
	g.history = container.NewVBox()
	g.stashBox = container.NewVBox()
	side := container.New(layout.NewCustomPaddedVBoxLayout(theme.Space2), g.message, g.commit, kit.Title("Recent commits"), g.history, g.stashBox)
	right := container.New(layout.NewCustomPaddedLayout(theme.Space2, theme.Space2, dockInset, dockInset), side)

	g.banner = container.NewVBox()
	split := newSashSplit(0.62, container.NewBorder(g.banner, nil, nil, nil, g.list), container.NewVScroll(right))
	g.view = container.NewBorder(top, nil, nil, nil, split)
	g.body = container.NewStack(placeholder(icons.GitBranch, "Reading Git status", "The Git panel shows the files this checkout has changed."))
	g.tab = container.NewTabItem("Git", g.body)
	return g.tab
}

func (g *gitPanel) createRow() fyne.CanvasObject {
	letter := kit.NewText("", kit.Mono, kit.Secondary)
	letter.TextSize = theme.TextSmall
	name := kit.NewText("", kit.Body, kit.Primary)
	// The folder gives way first in a narrow panel: it is cut with an ellipsis.
	where := kit.NewNote("").Small()
	where.Truncation = fyne.TextTruncateEllipsis
	action := kit.NewIconButton(icons.Plus, "", nil)
	action.Side = theme.IconButtonSmall
	row := container.NewBorder(nil, nil, container.NewHBox(container.New(&fixedWidth{w: theme.Space3}, letter), name), action, where)
	return container.New(layout.NewCustomPaddedLayout(0, 0, dockInset, dockInset-theme.Space1), row)
}

func (g *gitPanel) updateRow(i widget.ListItemID, o fyne.CanvasObject) {
	row := o.(*fyne.Container).Objects[0].(*fyne.Container)
	where := row.Objects[0].(*kit.Note)
	lead := row.Objects[1].(*fyne.Container)
	box := lead.Objects[0].(*fyne.Container)
	letter, name := box.Objects[0].(*kit.Text), lead.Objects[1].(*kit.Text)
	action := row.Objects[2].(*kit.IconButton)
	r := g.rows[i]
	if r.heading != "" {
		box.Hide()
		name.Face, name.Role = kit.Label, kit.Secondary
		name.SetText(r.heading)
		where.SetText(r.count)
		action.Hide()
		row.Refresh()
		return
	}
	box.Show()
	name.Face, name.Role = kit.Body, kit.Primary
	code := r.file.Work
	if r.staged {
		code = r.file.Index
	}
	letter.Role = letterRole(code)
	letter.SetText(string(code))
	name.SetText(filepath.Base(filepath.FromSlash(r.file.Path)))
	dir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(r.file.Path)))
	if dir == "." {
		dir = ""
	}
	if r.file.OrigPath != "" {
		dir = strings.TrimSpace(dir + "  ← " + r.file.OrigPath)
	}
	where.SetText(dir)
	file, staged := r.file, r.staged
	if file.Conflicted() {
		action.Icon, action.Label = icons.Check, "Mark "+file.Path+" resolved (stage it)"
		action.OnTapped = func() { g.resolve(file) }
	} else if staged {
		action.Icon, action.Label = icons.Minus, "Unstage "+file.Path
		action.OnTapped = func() { g.apply("unstage", false, []string{file.Path}) }
	} else {
		action.Icon, action.Label = icons.Plus, "Stage "+file.Path
		action.OnTapped = func() { g.apply("stage", false, []string{file.Path}) }
	}
	action.Show()
	action.Refresh()
	row.Refresh() // the texts changed width: lay the row out again
}

func letterRole(code byte) kit.Role {
	switch code {
	case 'A', '?':
		return kit.Success
	case 'D', 'U':
		return kit.Error
	case 'M', 'R', 'C', 'T':
		return kit.Warning
	}
	return kit.Secondary
}

// refresh reads the status again in the background. Requests made while one runs coalesce
// into one more read.
func (g *gitPanel) refresh() {
	if g.s.root == "" {
		g.setBody(placeholder(icons.GitBranch, "No folder open", "Open a folder to use Git."))
		return
	}
	if g.running {
		g.again = true
		return
	}
	g.running, g.done = true, make(chan struct{})
	repo, root, done := g.repo, g.s.root, g.done
	go func() {
		defer close(done)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var err error
		if repo == nil {
			repo, err = git.Open(ctx, root)
			if err == nil {
				repo.AllowHooksPath = g.hooksTrust(root)
			}
		}
		var st git.Status
		var log []string
		var stashes []git.Stash
		var remotes []git.Remote
		var op, message string
		if err == nil {
			st, err = repo.Status(ctx)
		}
		if err == nil {
			log, _ = repo.Log(ctx, 8)
			stashes, _ = repo.Stashes(ctx)
			remotes, _ = repo.Remotes(ctx)
			if op, _ = repo.InProgress(ctx); op == "merge" || op == "cherry-pick" || op == "revert" {
				message = repo.MergeMessage(ctx)
			}
		}
		g.s.dispatch(func() {
			g.stashes, g.remotes = stashes, remotes
			g.show(repo, st, log, err)
			if err == nil {
				g.showOperation(op, message)
			}
		})
	}()
}

func (g *gitPanel) show(repo *git.Repo, st git.Status, log []string, err error) {
	g.running = false
	defer func() {
		if g.again {
			g.again = false
			g.refresh()
		}
	}()
	if g.tell {
		g.tell = false
		switch {
		case errors.Is(err, git.ErrNoRepo):
			g.s.refuse(noRepo)
		case err == nil:
			g.s.flashStatus(notifications.Info, "Git status is up to date")
		}
	}
	switch {
	case errors.Is(err, git.ErrNoRepo):
		g.repo, g.loaded, g.lack = nil, false, noRepo
		g.setBody(placeholderAction(icons.GitBranch, "Not a Git repository",
			"This folder is not in a Git working tree. Initializing one adds a .git folder here; nothing is committed until you commit.",
			"Initialize repository", g.initRepo))
		g.s.statusBranch.SetText("no repository")
		return
	case errors.As(err, new(*toolchain.MissingError)):
		g.lack = reason{"Git is not installed", "The Git panel offers to install it."}
		g.setBody(placeholderAction(icons.GitBranch, "Git is not installed",
			"This panel, cloning and worktrees run the git command, which is not on this computer.",
			"Install Git…", func() { g.s.offerTool("git", "The Git panel", "") }))
		return
	case err != nil:
		g.lack = reason{"Git status unavailable", "The Git panel says why."}
		g.setBody(placeholder(icons.TriangleAlert, "Git status unavailable", err.Error()))
		return
	}
	g.repo, g.status, g.loaded = repo, st, true
	g.rows = g.rows[:0]
	group := func(title string, staged bool, keep func(git.File) bool) {
		var files []git.File
		for _, f := range st.Files {
			if keep(f) {
				files = append(files, f)
			}
		}
		if len(files) == 0 {
			return
		}
		g.rows = append(g.rows, gitRow{heading: title, count: strconv.Itoa(len(files))})
		for _, f := range files {
			g.rows = append(g.rows, gitRow{file: f, staged: staged})
		}
	}
	group("Conflicts", false, git.File.Conflicted)
	group("Staged", true, func(f git.File) bool { return f.Staged() && !f.Conflicted() })
	group("Changes", false, func(f git.File) bool { return f.Unstaged() && !f.Untracked() && !f.Conflicted() })
	group("Untracked", false, git.File.Untracked)
	g.list.Refresh()

	branch := st.Branch
	if branch == "" {
		branch = "detached at " + shortHash(st.Head)
	}
	label := ""
	if st.Upstream != "" {
		label = fmt.Sprintf("%s ↑%d ↓%d", st.Upstream, st.Ahead, st.Behind)
	}
	if st.Head == "" {
		label = "no commits yet"
	}
	g.branchBtn.SetText(branch + " ▾")
	g.branch.SetText(label)
	g.showStashes()
	g.showRemoteState()
	status := branch
	if n := len(st.Files); n > 0 {
		status += fmt.Sprintf(" · %d changed", n)
	}
	g.s.statusBranch.SetText(status)

	staged, conflicts := 0, 0
	for _, f := range st.Files {
		switch {
		case f.Conflicted():
			conflicts++
		case f.Staged():
			staged++
		}
	}
	g.commit.SetText("Commit")
	if conflicts > 0 { // Git refuses to commit unmerged files
		g.commit.SetText("Resolve " + countOf(conflicts, "conflict") + " first")
		g.commit.Allow(false, "Git does not commit files with conflicts")
	} else if staged > 0 {
		g.commit.SetText(fmt.Sprintf("Commit %s", countOf(staged, "file")))
		g.commit.Enable()
	} else {
		g.commit.Allow(false, nothingStaged)
	}
	g.unstageAll.Allow(slices.ContainsFunc(st.Files, git.File.Staged), "nothing is staged")
	g.s.syncButtons()
	g.history.RemoveAll()
	for _, l := range log {
		t := kit.NewText(l, kit.Mono, kit.Secondary)
		t.TextSize, t.Fit = theme.TextSmall, true // long subjects must not widen the column
		g.history.Add(t)
	}
	if len(st.Files) == 0 {
		g.rows = append(g.rows, gitRow{heading: "No changes"})
		g.list.Refresh()
	}
	g.setBody(g.view)
	g.syncDiffs()
}

func shortHash(h string) string {
	if len(h) > 8 {
		return h[:8]
	}
	return h
}

func (g *gitPanel) setBody(o fyne.CanvasObject) {
	if len(g.body.Objects) == 1 && g.body.Objects[0] == o {
		return
	}
	g.body.Objects = []fyne.CanvasObject{o}
	g.body.Refresh()
}

// apply stages or unstages paths (all changes with all), then refreshes.
func (g *gitPanel) apply(op string, all bool, paths []string) {
	repo := g.repo
	if repo == nil {
		return
	}
	if all {
		paths = []string{"."}
		if left := g.unresolved(); op == "stage" && len(left) > 0 {
			verb := "have"
			if len(left) == 1 {
				verb = "has"
			}
			g.s.choose("Stage files with conflict markers?", fmt.Sprintf("%s still %s conflict markers (<<<<<<< and >>>>>>>). "+
				"Staging marks them resolved with the markers in them.", strings.Join(left, ", "), verb),
				choice{label: "Stage all anyway", run: func() { g.update(repo, "stage", paths) }})
			return
		}
		if op == "unstage" {
			paths = nil
			for _, f := range g.status.Files {
				if f.Staged() {
					paths = append(paths, f.Path)
				}
			}
			if len(paths) == 0 {
				return
			}
		}
	}
	g.update(repo, op, paths)
}

// update runs the stage or unstage, then refreshes.
func (g *gitPanel) update(repo *git.Repo, op string, paths []string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var err error
		if op == "stage" {
			err = repo.Stage(ctx, paths...)
		} else {
			err = repo.Unstage(ctx, paths...)
		}
		g.s.dispatch(func() {
			if err != nil {
				g.s.Notify(notifications.Error, "Git "+op+" failed", err.Error())
			}
			g.refresh()
		})
	}()
}

// doCommit commits the staged files with the message in the box.
func (g *gitPanel) doCommit() {
	repo, msg := g.repo, g.message.Text
	if repo == nil {
		return
	}
	if strings.TrimSpace(msg) == "" {
		g.s.Notify(notifications.Info, "Write a commit message", "The message says what the commit changes and why.")
		g.s.win.Canvas().Focus(g.message)
		return
	}
	g.commit.Allow(false, "Git is committing")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		hash, err := repo.Commit(ctx, msg)
		g.s.dispatch(func() {
			if g.askHooks(err, "Commit", g.doCommit) {
				g.commit.Enable()
				return
			}
			if err != nil {
				g.s.Notify(notifications.Error, "Commit failed", err.Error())
			} else {
				g.message.SetText("")
				g.s.Notify(notifications.Success, "Committed "+hash, firstLine(msg))
			}
			g.refresh()
		})
	}()
}

// nothingStaged is why Commit is greyed out most of the time.
const nothingStaged = "Stage a file first: + on its row, or “Stage all changes”"

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// diff shows a changed file beside the text it is compared with (diffview.go).
func (g *gitPanel) diff(f git.File) { g.openDiff(f) }

// hooksTrust is a repository's AllowHooksPath: its own core.hooksPath runs from PyxForge
// only in a trusted workspace.
func (g *gitPanel) hooksTrust(root string) func() bool {
	return func() bool { return g.s.trusted(root) }
}

// askHooks offers to trust the workspace when err is Git refusing to run the repository's own
// hooks folder, listing the hooks; retry runs the operation again once trusted. It reports
// whether err was that.
func (g *gitPanel) askHooks(err error, action string, retry func()) bool {
	var hp *git.HooksPathError
	if !errors.As(err, &hp) {
		return false
	}
	cmds := [][]string{{"git", strings.ToLower(strings.Fields(action)[0])}}
	dir := hp.Path
	if !filepath.IsAbs(dir) && g.repo != nil {
		dir = filepath.Join(g.repo.Root, dir)
	}
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && !strings.HasSuffix(e.Name(), ".sample") {
				cmds = append(cmds, []string{filepath.ToSlash(filepath.Join(hp.Path, e.Name()))})
			}
		}
	}
	g.s.askTrust(g.s.root, action, cmds, retry)
	return true
}
