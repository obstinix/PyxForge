// Package shell assembles PyxForge's main window: rail, explorer, editor tabs, bottom dock,
// inspector, status bar, command palette, notifications and dialogs.
package shell

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/obstinix/PyxForge/internal/ui/graphview"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/command"
	"github.com/obstinix/PyxForge/internal/config"
	"github.com/obstinix/PyxForge/internal/crash"
	"github.com/obstinix/PyxForge/internal/managed"
	"github.com/obstinix/PyxForge/internal/textfile"
	"github.com/obstinix/PyxForge/internal/toolchain"
	"github.com/obstinix/PyxForge/internal/ui/commandpalette"
	"github.com/obstinix/PyxForge/internal/ui/explorer"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
	"github.com/obstinix/PyxForge/internal/update"
	"github.com/obstinix/PyxForge/internal/workspace"
)

const (
	prefPalette = "appearance.palette"
	prefAccent  = "appearance.accent"

	// PrefReduceMotion turns animations off: the start-up screen is drawn still.
	PrefReduceMotion = "appearance.reduceMotion"
	maxLog           = 500
	// quickOpenLimit bounds the file walk so Go to File opens instantly in huge trees.
	quickOpenLimit = 20000
)

// Shell is one PyxForge window and the state of its workbench.
type Shell struct {
	app              fyne.App
	win              fyne.Window
	root             string
	opts             Options
	group            *workspaceGroup
	workspaceStatus  workspaceStatus
	workspaceError   error
	cloneStop        context.CancelFunc
	cloneDialog      dialog.Dialog
	folderPickerOpen bool
	switching        bool
	projectOffers    map[string]bool
	welcome          *container.TabItem
	welcomeRecent    *fyne.Container
	welcomeScroll    *container.Scroll
	cmds             command.Registry
	sel              theme.Selection

	shortcuts []*desktop.CustomShortcut          // every keybinding registered on the window
	cmdKeys   map[string]*desktop.CustomShortcut // each command's first shortcut, for the menus
	// defaultKeys are each command's keys as registered, and cmdRuns what each runs: Settings >
	// Hotkeys rebinds from them (keybind.go).
	defaultKeys map[string]*desktop.CustomShortcut
	cmdRuns     map[string]func()
	menuBar     *fyne.Container // File, Edit, View, Go, Run, Help (menus.go)
	tips        *kit.Tooltips   // icon buttons' tooltips
	emptyNote   *widget.Label   // the editor's empty state's note, which wraps
	emptyTitle  *kit.Text       // its "No file open"
	openMenu    *menuPop        // the menu showing, if one is
	ribbonLast  string          // the panel the ribbon last brought into view
	// The project graph (graphhost.go), the Graph view's settings and its saved views.
	graphs          *graphHost
	forge           *notesHost // Forge Notes (noteshost.go)
	graphState      *graphview.Settings
	graphPresetsRaw map[string]json.RawMessage
	layouts         map[string]workspace.Layout // saved layouts (layouts.go)
	layoutList      *fyne.Container             // the Layouts panel's list
	// termProblems are what Send to Problems took from terminal blocks, by command.
	termProblems map[string][]problem
	// noBlocksNoted: the cmd.exe note about command blocks was dismissed.
	noBlocksNoted bool

	probe       func(context.Context) []toolchain.Status                            // at start-up
	recheck     func(context.Context) []toolchain.Status                            // when asked, and after an install
	askpassExe  string                                                              // Options.Askpass
	updateCheck func(context.Context, update.Current) (update.Release, bool, error) // nil: GitHub; tests replace it
	tools       []toolchain.Status                                                  // the last toolchain detection, for the Log and later the build service
	doctor      *doctor                                                             // the Doctor dialog last opened
	setup       *setupWizard                                                        // the setup wizard, while it is open
	deps        *depsDialog                                                         // the Dependency Manager, while it is open
	cmdInstalls map[string]*termSession                                             // the setup wizard's installs running in the terminal, by tool
	depInstalls map[string]*depInstall                                              // toolchain installs in progress, by package
	updates     *updater                                                            // Check for Updates, while it is open
	// startInstaller starts a downloaded update's installer; nil means os/exec. Tests replace it.
	startInstaller func(path string) error
	machineShown   bool        // the machine's panels are in their areas (machinetools.go)
	machineFile    projectRead // what machineProject last read
	indexing       bool        // settingsIndex is building its throwaway Settings view
	shellFound     shellFound  // what terminalShell last found

	// settingsHooks refresh the open Settings view after an appearance change. They are
	// rebuilt with the view, so reopening Settings never keeps the old view's widgets alive.
	settingsHooks []func()
	windowHooks   []func()      // the same for the window's own views; never cleared
	statusNote    *statusItem   // a routine notification, for a moment (notifyui.go)
	statusBell    *statusAction // the notification history, with the unread count
	noteGen       int
	welcomeMark   *canvas.Image // the Welcome page's mark, which follows the theme

	bench         *workbench
	inspectorAuto bool // the inspector was collapsed by the breakpoint, not by the user
	content       *fyne.Container
	explorer      *explorer.Explorer
	explorerFrame *kit.FocusFrame
	palette       *commandpalette.Palette
	notes         *notifications.Center

	active     region               // holds keyboard focus or was last used; its active tab takes the accent
	regionBars map[region]*kit.Tabs // the tab bar of each region that has one

	editors     *kit.Tabs         // the active editor group (editorgroups.go)
	groups      []*kit.Tabs       // the editor groups, left to right
	groupRow    *fyne.Container   // the groups side by side
	editorPane  fyne.CanvasObject // the tab bar and its surface; hidden when no tabs are open
	editorStack fyne.CanvasObject // the editor area, tabs or not: a drop target (explorerdrag.go)
	dragLayer   *fyne.Container   // above everything, for the label of a dragged row
	ghost       *fyne.Container   // that label
	undoMove    *lastMove         // the last move by drag, for Ctrl+Z in the Explorer
	find        *findBar          // Find and Replace, under the editor
	editorEmpty fyne.CanvasObject
	emptyKeys   *fyne.Container               // the empty state's shortcut list, read from the registry
	open        map[string]*container.TabItem // absolute path → tab
	diffs       map[string]*diffView          // the Git diff tabs, by absolute path
	settingsUI  *settingsModal                // Settings while it is open (settingsmodal.go)
	themeCards  []*themeCard

	dock     *kit.Tabs
	logLines []string
	logList  *logList
	logFrame *kit.FocusFrame
	logTab   *container.TabItem

	// The panels and the three areas they sit in (dockpanels.go), and the ribbon (ribbon.go).
	panels        map[string]*panel
	panelOrder    []string
	areas         [areaCount]*area
	ribbon        fyne.CanvasObject
	ribbonTop     *kit.NavList
	ribbonFoot    *kit.NavList
	ribbonToggle  *kit.IconButton
	ribbonTopBox  *fyne.Container
	ribbonFootBox *fyne.Container
	ribbonRun     map[string]ribbonEntry
	restoring     bool             // a layout is being applied: panels are placed, their onShow not run
	focusedWindow bool             // the window is in front: the ambience drifts only then
	backdrop      *backdrop        // the ambience under the glass (backdrop.go)
	previewFrom   *theme.Selection // the theme chosen before a theme card previewed another (themepicker.go)
	memoryTab     *container.TabItem
	crumb         *kit.Text   // the header's breadcrumb (headerrow.go)
	pill          *kit.Button // the machine's state

	// Phase 8's panels (workbenchpanels.go).
	search         *searchPanel
	outline        *rowList
	outlineItems   []outlineItem
	outlineFor     string // the file and version the outline lists
	outlineTimer   *time.Timer
	bookmarks      []Breakpoint
	bookmarkList   *rowList
	bookmarkRows   []bookmarkRow
	breakpointList *rowList
	breakpointRows []bookmarkRow
	watches        []string
	watchGen       int // counts reads of the watches: only the last one's values are shown
	watchList      *rowList

	statusBranch, statusEditor *statusItem
	statusMachine              *statusItem // QEMU's state while it runs
	statusTheme                *statusAction

	// The editor (D16), started on the first open.
	nat           *nativeHost // the editor (D16)
	editorEnabled bool
	quickItems    []commandpalette.Item // Go to File's last listing, shown while the next is made
	chordRuns     map[string]func()     // shell commands by shortcut name, for keys the editor hands back
	post          func(func())          // posts to the UI without the shell's shutdown guard
	dispatch      func(func())          // runs work on the UI thread
	lastDialog    dialog.Dialog         // the most recent confirmation, for tests
	breakpoints   []Breakpoint          // set in the editor, at their lines now (breakpoints.go)
	modals        []*modal              // the dialogs showing, newest last (modal.go)
	selectQuietly bool                  // the editor tab being selected is not the user's pick

	problems       []problem
	problemList    *widget.List
	problemsEmpty  fyne.CanvasObject
	problemsTab    *container.TabItem
	problemView    *fyne.Container // the summary bar and the list
	problemSummary *kit.Text
	problemAt      int // the problem last gone to, for next and previous; -1 for none

	term   *terminalHost
	buildp *buildPanel
	gitp   *gitPanel
	mach   *machine
	snaps  *snapshotPanel
	mviews *machineViews
	host   *hostDebugger // the program debugged on this machine
	states *workspace.StateStore
	// trustPrompt is the trust dialog showing (tests answer it); trustBox is Settings' list of
	// trusted folders.
	trustPrompt *trustPrompt
	trustBox    *fyne.Container
	closed      atomic.Bool // Shutdown has run
	lastSaved   []byte      // the workspace state last written, as JSON
}

// workspaceGroup lets the original app owner address only the current workspace shell.
// The settings listener retains this group, not every shell created by a workspace switch.
type workspaceGroup struct {
	mu      sync.Mutex
	current *Shell
}

func (g *workspaceGroup) setCurrent(s *Shell) {
	g.mu.Lock()
	g.current = s
	g.mu.Unlock()
}

func (g *workspaceGroup) currentShell() *Shell {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.current
}

func (g *workspaceGroup) clear(s *Shell) {
	g.mu.Lock()
	if g.current == s {
		g.current = nil
	}
	g.mu.Unlock()
}

// Options adjust a shell for tests and review renders.
type Options struct {
	window fyne.Window // reuse the native window when changing workspace
	group  *workspaceGroup
	// SetupWizard opens the setup wizard after the first tool check on this computer (the app;
	// tests leave it off, and get the Dependency Manager offer instead).
	SetupWizard bool
	// Probe detects the toolchain in the background after the window is built. Nil skips
	// detection, so tests and renders stay deterministic.
	Probe func(context.Context) []toolchain.Status
	// Askpass is the program Git and ssh run to ask the user something: PyxForge's own
	// executable, which passes the question to this window (internal/askpass). "" lets them
	// fail instead, as in tests, where the executable is a test binary.
	Askpass string
	// Recheck detects the toolchain again when asked (Doctor, Check Toolchain) or after an
	// install, where Probe may answer from a cache. Nil means Probe.
	Recheck func(context.Context) []toolchain.Status
	// Toolchains installs the toolchains PyxForge manages; nil means the user's own folder.
	Toolchains *managed.Manager
	// Editor opens files in an editor. Off, files open as placeholders.
	Editor bool
	// Dispatch runs work on the UI thread; nil means fyne.Do. Tests pass a queue they drain,
	// because Fyne's test driver runs fyne.Do on the calling goroutine.
	Dispatch func(func())
	// State remembers the workspace's layout and open files between sessions; nil keeps none.
	State *workspace.StateStore
	// Trust is the folders the user trusts to run their own commands (#31): Build, Run and
	// Debug in QEMU, Run and Debug Current File and a repository's own hooks folder ask first
	// in any other. Nil trusts every folder, as tests that are not about trust need.
	Trust *workspace.TrustStore
	// WatchFiles makes the explorer follow changes on disk.
	WatchFiles bool
	// Autosave writes the workspace state this often when it changed; 0 saves only on exit.
	Autosave time.Duration
}

// New builds the window for the workspace at root; the caller shows it. It checks the
// toolchain in the background and reports what it finds in the status bar and the Log, and
// opens files in PyxForge's own editor (D16).
func New(a fyne.App, root string) *Shell {
	exe, _ := os.Executable()
	o := Options{Askpass: exe, Probe: toolchain.DetectCached, Recheck: toolchain.DetectFresh, Editor: true, WatchFiles: true, Autosave: 5 * time.Second,
		SetupWizard: true}
	if st, err := workspace.DefaultStateStore(); err == nil {
		o.State = &st
	}
	o.Trust = defaultTrust()
	s := NewWithOptions(a, root, o)
	s.gitp.refresh() // the status bar shows the branch and how many files changed
	return s
}

// NewWithOptions is New with explicit options.
func NewWithOptions(a fyne.App, root string, opts Options) *Shell {
	group := opts.group
	if group == nil {
		group = &workspaceGroup{}
	}
	s := &Shell{app: a, root: root, group: group, open: map[string]*container.TabItem{},
		regionBars: map[region]*kit.Tabs{}, probe: opts.Probe, recheck: opts.Recheck, askpassExe: opts.Askpass,
		editorEnabled: opts.Editor,
		dispatch:      opts.Dispatch, chordRuns: map[string]func(){}, cmdKeys: map[string]*desktop.CustomShortcut{},
		defaultKeys: map[string]*desktop.CustomShortcut{}, cmdRuns: map[string]func(){},
		projectOffers: map[string]bool{},
		states:        opts.State}
	s.opts = opts
	group.setCurrent(s)
	if root != "" {
		s.workspaceStatus = workspaceLoading
		w, err := workspace.Discover(root)
		if err != nil {
			s.root, s.workspaceStatus, s.workspaceError = "", workspaceFailed, err
		} else {
			s.root, s.workspaceStatus = w.Dir, workspaceOpen
		}
	}
	post := opts.Dispatch
	if post == nil {
		post = fyne.Do
	}
	s.post = post
	// After Shutdown, late reports from stopping processes are dropped: the UI is going away.
	s.dispatch = func(f func()) {
		if !s.closed.Load() {
			post(func() {
				if !s.closed.Load() {
					f()
				}
			})
		}
	}
	// The kit's controls defer their relayouts through the shell and honour Reduce Motion.
	kit.Defer = s.dispatch
	kit.ReduceMotion = func() bool { return ReduceMotion(a) }
	s.sel = loadSelection(a.Preferences())
	loadMaterial(a.Preferences())
	LoadFonts(a.Preferences())
	a.Settings().SetTheme(theme.NewFyne(s.sel))
	s.win = opts.window
	if s.win == nil {
		s.win = a.NewWindow("PyxForge")
	}
	s.win.SetTitle(workspaceTitle(s.root))
	shells.Store(s.win, s) // its dialogs' buttons answer Esc through this Shell (escdialog.go)
	s.content = s.build()
	// The frame is flat: one opaque base surface under every pane (D18).
	s.dragLayer = container.NewWithoutLayout()
	s.backdrop = newBackdrop(s)
	s.win.SetContent(container.NewStack(s.backdrop, container.New(&topFill{}, s.buildMenuBar(), s.content), s.dragLayer))
	s.backdrop.setDrift(a.Preferences().Bool(prefAmbienceDrift))
	s.addRecent(prefRecentFolders, s.root)
	s.registerCommands()
	s.applyKeyOverrides() // Settings > Hotkeys' changes
	s.fillEmptyKeys()
	if opts.window == nil {
		s.fitWindow(fyne.NewSize(1440, 900))
	}
	s.win.SetCloseIntercept(s.confirmQuit)
	s.win.SetOnDropped(s.dropped)            // a folder dropped on the window opens as the workspace
	s.win.Canvas().SetOnTypedKey(s.modalKey) // Esc and Enter for dialogs (modal.go)
	if dc, ok := s.win.Canvas().(desktop.Canvas); ok {
		dc.SetOnKeyDown(s.settingsKey) // Esc closes Settings whatever control has focus
	}
	if opts.WatchFiles {
		if err := s.explorer.Watch(s.dispatch); err != nil {
			s.logf("The explorer will not follow changes on disk: %v", err)
		}
	}
	// Open files changed by another program are noticed when the window comes back to the
	// front and as soon as the explorer sees them change.
	s.focusedWindow = true
	a.Lifecycle().SetOnEnteredForeground(func() {
		s.focusedWindow = true
		s.checkFiles()
		s.backdrop.lookForWallpaper() // the desktop's picture may have changed meanwhile
	})
	a.Lifecycle().SetOnExitedForeground(func() { s.focusedWindow = false }) // the ambience's drift pauses
	s.explorer.OnFilesChanged = func(paths []string) {
		s.graphs.filesChanged(paths)
		s.forge.filesChanged(paths)
		if s.openInEditor(paths) {
			s.checkFiles()
		}
		if slices.ContainsFunc(paths, func(p string) bool { return sameFile(p, filepath.Join(s.root, config.FileName)) }) {
			s.mach.showSetup() // pyxforge.toml changed: the machine may be set up, or gone
		}
	}
	s.restoreState()
	if s.states != nil && opts.Autosave > 0 {
		s.startAutosave(opts.Autosave)
	}
	if s.root == "" && a.Preferences().BoolWithFallback(prefWelcome, true) {
		s.showWelcome()
	}
	if s.workspaceError != nil {
		s.Notify(notifications.Error, "Could not open the folder", s.workspaceError.Error())
	}
	s.detectTools(s.probe, false)
	s.autoCheckForUpdates() // only if the user turned weekly checks on
	return s
}

// Window is the shell's window.
func (s *Shell) Window() fyne.Window { return s.win }

// Commands is the registry behind the palette and keybindings.
func (s *Shell) Commands() *command.Registry { return &s.cmds }

// Selection is the current appearance choice.
func (s *Shell) Selection() theme.Selection { return s.sel }

// SetSelection applies, persists and announces a new appearance.
func (s *Shell) SetSelection(sel theme.Selection) {
	s.previewFrom = nil
	s.applySelection(sel, true)
}

// applySelection puts a theme in force; with keep it is saved, else it is a preview.
func (s *Shell) applySelection(sel theme.Selection, keep bool) {
	if keep {
		p := s.app.Preferences()
		p.SetString(prefPalette, sel.PaletteID)
		p.SetString(prefAccent, sel.AccentID)
	}
	if sel == s.sel {
		return
	}
	s.sel = sel
	s.app.Settings().SetTheme(theme.NewFyne(sel))
	s.term.syncTheme()
	s.appearanceChanged()
	s.statusTheme.SetText(s.themeLabel())
	s.content.Refresh()
	s.logf("Appearance: %s", s.themeLabel())
}

func (s *Shell) onAppearance(f func()) { s.settingsHooks = append(s.settingsHooks, f) }

// onWindowAppearance is onAppearance for what lives as long as the window (the backdrop, the
// Welcome page): closing Settings drops its hooks, and must not drop these.
func (s *Shell) onWindowAppearance(f func()) { s.windowHooks = append(s.windowHooks, f) }

// appearanceChanged runs the hooks after a theme, font or material change.
func (s *Shell) appearanceChanged() {
	for _, f := range s.windowHooks {
		f()
	}
	for _, f := range s.settingsHooks {
		f()
	}
}

// ApplyAppearance gives the app the user's theme and returns its tokens, so what is drawn
// before the main window (the start-up screen) already looks like it.
func ApplyAppearance(a fyne.App) theme.Tokens {
	LoadFonts(a.Preferences())
	a.Settings().SetTheme(theme.NewFyne(loadSelection(a.Preferences())))
	return theme.Current()
}

// ReduceMotion reports whether the user turned animations off in Settings.
func ReduceMotion(a fyne.App) bool { return a.Preferences().Bool(PrefReduceMotion) }

func loadSelection(p fyne.Preferences) theme.Selection {
	p.RemoveValue("appearance.glass") // the retired glass setting (D18)
	if c, ok := parseHex(p.String(prefAccentCustom)); ok {
		theme.SetCustomAccent(c)
	}
	accent := p.StringWithFallback(prefAccent, theme.Default.AccentID)
	// Before the accent presets (2026-11-30) Crimson was saved for everyone and community themes
	// ignored it: it becomes the theme's own accent, which is Crimson on PyxForge's themes, so
	// no theme changes colour. A choice made since is kept.
	if accent == theme.Crimson.ID && !p.Bool(prefAccentChosen) {
		accent = theme.ThemeAccent.ID
	}
	return theme.Selection{
		PaletteID: p.StringWithFallback(prefPalette, theme.Default.PaletteID),
		AccentID:  accent,
	}
}

func (s *Shell) themeLabel() string {
	t := theme.Current()
	name := t.Name
	if s.sel.PaletteID == theme.SystemID {
		name = "System (" + t.Name + ")"
	}
	return name + " · " + t.AccentName
}

// ReportCrash says that a worker crashed and was stopped (crash.Go): what it was, and where its
// log is. The app goes on.
func (s *Shell) ReportCrash(what, msg, log string) {
	body := msg + ". PyxForge kept running."
	if log != "" {
		body += " Log: " + log
	}
	s.Notify(notifications.Error, what+" stopped after an internal error", body)
}

func (s *Shell) logf(format string, args ...any) {
	line := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(format, args...)
	s.logLines = append(s.logLines, line)
	if len(s.logLines) > maxLog {
		s.logLines = s.logLines[len(s.logLines)-maxLog:]
	}
	if s.logList != nil {
		s.logList.Refresh()
	}
}

func (s *Shell) build() *fyne.Container {
	s.notes = notifications.New()
	s.notes.Dispatch = s.dispatch
	s.palette = commandpalette.New(s.win.Canvas())
	s.explorer = explorer.New(s.root)
	s.explorer.Dispatch = s.dispatch
	s.applyFilePrefs() // the hidden folders, the folder limit and the large-file limits
	explorerBody := s.explorer.Widget()
	if s.root == "" {
		explorerBody = container.NewCenter(container.NewVBox(kit.Title("No Folder Open"), kit.NewButton("Open Folder", s.openFolder)))
	}
	s.explorerFrame = kit.NewFocusFrame(explorerBody)
	// A click or Enter opens a file for editing, and the editor takes keyboard focus; Space
	// previews it, and keyboard focus stays in the tree.
	s.explorer.OnOpen = s.OpenFile
	s.explorer.OnPreview = func(p string) { s.openFile(p, false) }
	s.explorer.OnContext = func(p string, dir bool, at fyne.Position) { s.showMenuAt(s.explorerMenu(p, dir), at) }
	s.explorer.OnRename = func(p string, _ bool) { s.renameEntry(p) }
	s.explorer.OnTrash = s.trashEntry
	s.explorer.OnDrag, s.explorer.OnDragEnd = s.dragRow, s.dropRow
	s.explorer.OnUndo = s.undoLastMove
	s.explorer.OnErr = func(err error) { s.Notify(notifications.Error, "Cannot read folder", err.Error()) }
	s.explorer.OnFocus = func(on bool) {
		s.explorerFrame.SetFocused(on)
		switch {
		case on:
			s.activate(regionExplorer)
		case s.active == regionExplorer:
			s.activate(regionEditor)
		}
	}

	s.panels = map[string]*panel{}
	for a := areaID(0); a < areaCount; a++ {
		s.areas[a] = newArea(s, a)
	}
	reload := headerButton(icons.Refresh, "Reload Explorer", s.explorer.Reload)
	s.registerPanel(&panel{id: "explorer", group: "Workspace", icon: icons.FolderTree, home: areaLeft,
		item: container.NewTabItem("Explorer", s.explorerFrame), actions: []fyne.CanvasObject{reload}}, false)
	inspector := s.areas[areaRight].box.(*sidePanel)
	// Every panel area starts collapsed (owner, Beta): the editor has the window until a panel
	// is asked for. A workspace's saved layout, when there is one, is restored over this.
	s.bench = &workbench{inspector: inspector,
		empty: func(a areaID) bool { return len(s.areas[a].panels) == 0 }}
	// Below the breakpoint the inspector collapses; if that was automatic, it comes back when
	// the window widens again. Fyne lays out at transient sizes during start-up, so a one-way
	// collapse would lose the inspector at full size. An explicit toggle always wins.
	s.bench.onBreakpoint = func(narrow bool) {
		switch {
		case narrow && s.bench.inspectorOn:
			s.bench.inspectorOn, s.inspectorAuto = false, true
			if s.active == regionInspector {
				s.activate(regionEditor)
			}
		case !narrow && s.inspectorAuto:
			s.bench.inspectorOn, s.inspectorAuto = true, false
		}
		s.syncRail()
	}

	objs := make([]fyne.CanvasObject, objCount)
	objs[objRailRule] = kit.NewRule(true)
	objs[objExplorer] = s.areas[areaLeft].box
	objs[objEditor] = s.buildEditor()
	s.buildInspector() // the machine views first: the machine reports to them
	objs[objDock] = s.buildDock()
	s.buildWorkbenchPanels()
	objs[objInspector] = inspector
	objs[objRail] = s.buildRibbon()
	// Dragging a sash resizes its panel; a double click gives it its default size back.
	sash := func(vertical bool, resize func(d float32), reset func()) *kit.Sash {
		sh := kit.NewSash(vertical, func(d float32) { resize(d); s.layoutOnly() })
		sh.OnReset = func() { reset(); s.layoutOnly() }
		return sh
	}
	// The sizes are kept at least at each minimum: 0 means "the default", not "as small as can be".
	objs[objExplorerRule] = sash(true, func(d float32) { s.bench.explorerW = max(minExplorer, s.bench.laidExplorer+d) },
		func() { s.bench.explorerW = 0 })
	objs[objExplorerRule].(*kit.Sash).Quiet = true // the sidebars are cards: no rule fences them
	objs[objDockRule] = sash(false, func(d float32) { s.bench.dockH = max(minDock, s.bench.laidDock-d) },
		func() { s.bench.dockH = 0 })
	objs[objInspectorRule] = sash(true, func(d float32) { s.bench.inspectorW = max(minInspector, s.bench.laidIns-d) },
		func() { s.bench.inspectorW = 0 })
	objs[objInspectorRule].(*kit.Sash).Quiet = true
	objs[objStatusRule] = kit.NewRule(false)
	objs[objStatus] = s.buildStatus()
	s.tips = kit.NewTooltips()
	s.tips.Dispatch = s.dispatch
	objs[objNotifications] = container.NewStack(s.notes.Layer(), s.tips.Layer())
	return container.New(s.bench, objs...)
}

// syncRail marks the ribbon's entry for the left sidebar's panel.
func (s *Shell) syncRail() { s.ribbonMark() }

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

func (s *Shell) buildDock() fyne.CanvasObject {
	s.logList = &logList{onFocus: func(on bool) {
		s.logFrame.SetFocused(on)
		if on {
			s.activate(regionPanel)
		}
	}}
	s.logList.Length = func() int { return len(s.logLines) }
	s.logList.CreateItem = func() fyne.CanvasObject {
		t := kit.NewText("", kit.Mono, kit.Secondary)
		t.TextSize = theme.TextSmall
		// Inset clear of the focus ring, on the same 8 px edge as the panel headers.
		return container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space2, theme.Space2), t)
	}
	s.logList.UpdateItem = func(i widget.ListItemID, o fyne.CanvasObject) {
		o.(*fyne.Container).Objects[0].(*kit.Text).SetText(s.logLines[i])
	}
	s.logList.ExtendBaseWidget(s.logList)
	s.logFrame = kit.NewFocusFrame(s.logList)
	s.logTab = container.NewTabItem("Log", s.logFrame)
	qemuTab, _ := s.buildMachine() // GDB's console is a terminal session (Phase 4); no tab of its own
	qemuTab.Text = "Machine"
	snaps := s.buildSnapshots()
	bottom := func(id string, icon icons.Name, group string, it *container.TabItem, onShow func(), parked bool) {
		s.registerPanel(&panel{id: id, icon: icon, group: group, home: areaBottom, item: it, onShow: onShow, parked: parked}, parked)
	}
	bottom("terminal", icons.Terminal, "", s.buildTerminal(), func() { s.term.start(); s.term.focus() }, false)
	bottom("build", icons.Hammer, "Build & Run", s.buildBuildPanel(), func() {
		if !s.buildp.running {
			s.buildp.reload()
		}
	}, false)
	bottom("problems", icons.TriangleAlert, "Build & Run", s.buildProblems(), nil, false)
	bottom("git", icons.GitBranch, "Workspace", s.buildGitPanel(), func() { s.gitp.refresh() }, false)
	bottom("machine", icons.Monitor, "Build & Run", qemuTab, nil, true)
	bottom("snapshots", icons.Camera, "Build & Run", snaps, func() { s.snaps.refresh() }, true)
	bottom("memory", icons.MemoryStick, "Debug", s.memoryTab, nil, true)
	bottom("log", icons.List, "", s.logTab, nil, false)
	s.dock = s.areas[areaBottom].tabs
	if s.machineProject() { // machinetools.go: an editor first, machine tools where a project uses them
		s.showMachineTools()
	}
	s.dock.SelectIndex(0)
	return s.areas[areaBottom].box
}

// buildInspector registers the panels that were the Inspector's tabs (owner review F8): each
// machine view its own panel, stacked in the right sidebar, with the Local Graph and Backlinks.
func (s *Shell) buildInspector() {
	views := s.buildMachineViews()
	right := func(id, title string, icon icons.Name, group string, it *container.TabItem, onShow func(), parked, open bool) {
		it.Text = title
		// Sections start closed, as every panel area does; open says what a click on its ribbon
		// entry or the palette opens first.
		_ = open
		s.registerPanel(&panel{id: id, icon: icon, group: group, home: areaRight, item: it, onShow: onShow,
			parked: parked}, parked)
	}
	image := func() {
		if !s.mach.paused {
			s.mviews.loadImage() // the image may have been rebuilt since
		}
	}
	right("registers", "Registers", icons.CPU, "Debug", views[0], nil, true, true)
	// The flags are decoded in Registers (owner review F8); views[1] keeps the bits for tests.
	s.panels["registers"].actions = []fyne.CanvasObject{headerButton(icons.Hash, "Show or Hide Model-Specific Registers", s.mviews.toggleMSR)}
	// Memory starts in the bottom dock: sixteen bytes a row and their text need about 620 px,
	// twice the right sidebar's width (owner review F8: the Inspector was cramped).
	views[5].Text = "Memory"
	s.memoryTab = views[5] // registered with the dock's panels, after Snapshots
	right("hex", "Image Bytes", icons.Binary, "Debug", views[2], image, true, false)
	right("map", "Boot-sector Map", icons.Map, "Debug", views[3], image, true, false)
	right("disasm", "Disassembly", icons.List, "Debug", views[4], image, true, false)
	right("stack", "Call Stack", icons.Layers, "Debug", views[6], nil, true, false)
	right("localGraph", "Local Graph", icons.GitFork, "Views", s.buildLocalGraph(), func() {
		s.graphs.localFor = ""
		s.graphs.syncLocal()
	}, false, false)
	right("backlinks", "Backlinks", icons.Link, "Workspace", s.buildBacklinks(), func() {
		s.forge.backFor = ""
		s.forge.syncBacklinks()
	}, false, false)
}

func (s *Shell) buildStatus() fyne.CanvasObject {
	branch := "no repository"
	if b, ok := workspace.GitBranch(s.root); ok {
		branch = b
	}
	s.statusBranch = newStatusItem(icons.GitBranch, branch)
	s.statusEditor = newStatusItem(icons.FileCode, noFileOpen)
	s.statusMachine = newStatusItem(icons.Server, "")
	s.statusMachine.Hide()
	s.statusTheme = newStatusAction(icons.Palette, s.themeLabel(), s.openAppearanceFocused)
	s.statusNote = newStatusItem(icons.Info, "")
	s.statusNote.Hide()
	s.statusBell = newStatusAction(icons.Bell, "", s.showNotificationHistory)
	bar := container.NewHBox(
		s.statusBranch, newStatusItem(icons.Folder, workspaceName(s.root)), s.statusEditor, s.statusMachine,
		layout.NewSpacer(), s.statusNote, s.statusTheme, s.statusBell)
	s.statusBranch.bar, s.statusEditor.bar, s.statusMachine.bar, s.statusTheme.bar = bar, bar, bar, bar
	s.statusNote.bar, s.statusBell.bar = bar, bar
	s.notes.OnChange = s.syncBell
	return kit.NewPane(kit.Sunken, bar)
}

// checkTools detects the toolchain off the UI thread, as `pyxforge doctor` does, and reports
// it in the status bar and the Log. With notify it also posts a summary notification, for
// when the user asked.
func (s *Shell) checkTools(notify bool) { s.detectTools(s.recheckProbe(), notify) }

// recheckProbe is the detection that asks every tool again.
func (s *Shell) recheckProbe() func(context.Context) []toolchain.Status {
	if s.recheck != nil {
		return s.recheck
	}
	return s.probe
}

// detectTools runs probe off the UI thread and applies what it finds.
func (s *Shell) detectTools(probe func(context.Context) []toolchain.Status, notify bool) {
	if probe == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		st := probe(ctx)
		s.dispatch(func() { s.applyTools(st, notify) })
	}()
}

// applyTools records detected tools. It runs on the UI thread.
func (s *Shell) applyTools(st []toolchain.Status, notify bool) {
	s.tools = st
	var missing []string
	for _, t := range st {
		switch {
		case !t.Found() && t.Tool.Optional:
			s.logf("%s: not found (optional). Install: %s", t.Tool.Label, t.Hint())
		case !t.Found():
			s.logf("%s: not found. Install: %s", t.Tool.Label, t.Hint())
			missing = append(missing, t.Tool.Label)
		case t.Err != nil:
			s.logf("%s: %s, version unknown (%v)", t.Tool.Label, t.Path, t.Err)
		default:
			s.logf("%s %s: %s", t.Tool.Label, t.Version, t.Path)
		}
	}
	if s.setup != nil {
		s.setup.render()
	}
	s.firstRunSetup(st)
	if !notify {
		return
	}
	if len(missing) == 0 {
		s.Notify(notifications.Success, "Toolchain ready", fmt.Sprintf("All required tools found (%d checked).", len(st)))
	} else {
		s.Notify(notifications.Warning, "Tools missing", strings.Join(missing, ", ")+". Tools: Doctor… shows what each is for and how to get it.")
	}
}

// ToggleExplorer shows or hides the explorer.
func (s *Shell) ToggleExplorer() {
	s.bench.explorerOn = !s.bench.explorerOn
	if !s.bench.explorerOn && s.active == regionExplorer {
		s.win.Canvas().Unfocus()
		s.activate(regionEditor)
	}
	s.relayout()
}

// ToggleDock shows or hides the bottom panel. Showing it makes it the active region.
func (s *Shell) ToggleDock() {
	s.bench.dockOn = !s.bench.dockOn
	if !s.bench.dockOn && s.bench.dockMax { // closed, it opens again at its own height
		s.bench.dockMax = false
		s.areas[areaBottom].syncTrail()
	}
	s.afterToggle(s.bench.dockOn, regionPanel)
}

// ToggleDockMax gives the bottom dock the editor's height, or gives it back.
func (s *Shell) ToggleDockMax() {
	s.bench.dockMax = !s.bench.dockMax
	if !s.bench.dockOn {
		s.bench.dockOn = true
	}
	s.areas[areaBottom].syncTrail()
	s.afterToggle(true, regionPanel)
}

// ToggleInspector shows or hides the inspector, docked or floating by window width. Showing it
// makes it the active region.
func (s *Shell) ToggleInspector() {
	s.inspectorAuto = false
	s.bench.inspectorOn = !s.bench.inspectorOn
	s.afterToggle(s.bench.inspectorOn, regionInspector)
}

func (s *Shell) afterToggle(shown bool, r region) {
	switch {
	case shown:
		s.activate(r)
	case s.active == r:
		s.win.Canvas().Unfocus()
		s.activate(regionEditor)
	}
	s.relayout()
}

func (s *Shell) relayout() {
	s.syncRail()
	if s.content != nil { // nil while the window is being built
		s.content.Refresh()
	}
}

// layoutOnly places the panels again without refreshing their content, for a sash drag.
func (s *Shell) layoutOnly() {
	s.content.Layout.Layout(s.content.Objects, s.content.Size())
}

// ShowCommands opens the command palette over every registered command.
func (s *Shell) ShowCommands() {
	s.palette.Show("Run a command", commandpalette.FromCommands(s.cmds.All()))
}

// QuickOpen opens the palette over the workspace's files.
// The files are listed on a worker (owner review F1: the walk ran on the UI thread, which in a
// large tree froze the window): the palette opens at once with the last listing, or with none,
// and takes the new one when the walk ends, keeping what was typed.
func (s *Shell) QuickOpen() {
	prompt := "Go to a file by name"
	if s.quickItems == nil {
		prompt = "Listing files…"
	}
	s.palette.Show(prompt, s.quickItems)
	gen, root := s.palette.Gen(), s.root
	crash.Go("Go to File", func() {
		files, truncated := explorer.Files(root, quickOpenLimit)
		s.dispatch(func() {
			if root != s.root {
				return
			}
			items, prompt := s.fileItems(files, truncated)
			s.quickItems = items
			s.palette.Update(gen, prompt, items)
		})
	})
}

// fileItems are the palette's rows for files listed relative to the workspace.
func (s *Shell) fileItems(files []string, truncated bool) ([]commandpalette.Item, string) {
	items := make([]commandpalette.Item, len(files))
	for i, f := range files {
		abs := filepath.Join(s.root, filepath.FromSlash(f))
		dir := path.Dir(f)
		if dir == "." {
			dir = ""
		}
		items[i] = commandpalette.Item{Title: path.Base(f), Detail: dir, Icon: icons.File,
			Run: func() {
				s.OpenFile(abs)
				s.FocusEditor()
			}}
	}
	prompt := "Go to a file by name"
	if truncated {
		prompt = fmt.Sprintf("Go to a file by name (first %d files)", quickOpenLimit)
		s.logf("Go to File lists the first %d files of %s; the rest are not searched.", quickOpenLimit, s.root)
	}
	return items, prompt
}

// Palette exposes the command palette, for tests and review renders.
func (s *Shell) Palette() *commandpalette.Palette { return s.palette }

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
