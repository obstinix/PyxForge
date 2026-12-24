package shell

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/obstinix/PyxForge/internal/lsp"
	"github.com/obstinix/PyxForge/internal/textbuf"
	"github.com/obstinix/PyxForge/internal/toolchain"
	"github.com/obstinix/PyxForge/internal/ui/codeedit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
)

// The native editor: each tab holds one codeedit.Editor over its own document, and
// a language server per language and project root is started the first time a file of that
// language opens. The shell's entry points (open, save, find, go to line, Problems, breakpoints,
// Run Current File, quit) reach it through activeDoc.

// nativeDoc is one open document.
type nativeDoc struct {
	ed       *codeedit.Editor
	path     string // "" for a new, untitled file
	untitled string
	item     *container.TabItem
	lang     string // LSP language identifier, "" when no server takes the file
	uri      string
	client   *lsp.Client
	version  int
	lspDiags []Diagnostic // the language server's, lines and columns 0-based
	disk     fileStamp    // the file as it was when loaded or saved
	stopLine int          // 1-based line a debugger stopped at, 0 for none
	asking   bool         // the changed-on-disk question is showing (askConflict)
	askedFor fileStamp    // the changed file last asked about
	// untrusted is the language server that waits for the folder to be trusted, or "".
	untrusted string
}

func (d *nativeDoc) name() string {
	if d.path == "" {
		return d.untitled
	}
	return filepath.Base(d.path)
}

// nativeHost owns the native editor's tabs and language servers.
type nativeHost struct {
	s        *Shell
	docs     map[*container.TabItem]*nativeDoc
	clients  map[string]*lsp.Client // by server name and root
	waiting  map[string][]*nativeDoc
	missing  map[string]bool
	command  func(*lsp.Server) []string // how a server is started, nil when it is not installed
	restarts map[string]int             // how often each server was started again after it ended by itself
	untitled int
	mu       sync.Mutex // guards clients, running and stopped for stop from another goroutine
	// running is every server started and not yet stopped, whether or not its start has been
	// reported on the UI thread; starting counts the starts under way. stop ends them all.
	running  map[*lsp.Client]bool
	starting sync.WaitGroup
	stopped  bool
}

// startNative makes the native host the first time it is needed; false when editing is off.
func (s *Shell) startNative() bool {
	if s.nat != nil {
		return true
	}
	if !s.editorEnabled {
		return false
	}
	s.nat = &nativeHost{s: s, docs: map[*container.TabItem]*nativeDoc{}, clients: map[string]*lsp.Client{},
		waiting: map[string][]*nativeDoc{}, missing: map[string]bool{}, restarts: map[string]int{}, command: func(srv *lsp.Server) []string { return srv.Command(toolchain.LookPath) }, running: map[*lsp.Client]bool{}}
	s.logf("Native editor ready (%s)", s.root)
	return true
}

// activeDoc is the native document in the selected tab, or nil.
func (s *Shell) activeDoc() *nativeDoc {
	if s.nat == nil {
		return nil
	}
	return s.nat.docs[s.editors.Selected()]
}

// docFor is the open document of path, or nil.
func (h *nativeHost) docFor(path string) *nativeDoc {
	want := lsp.Canonical(path) // a server names files in their long, resolved spelling
	for _, d := range h.docs {
		if d.path != "" && (sameFile(d.path, path) || sameFile(lsp.Canonical(d.path), want)) {
			return d
		}
	}
	return nil
}

// open edits a file in a tab of its own, or selects its tab.
func (h *nativeHost) open(path string, focus bool) *nativeDoc {
	s := h.s
	if d := h.docFor(path); d != nil {
		s.selectTab(d.item, focus)
		return d
	}
	disk, _ := stampOf(path) // before it is read: a change while it is shows as one
	buf, err := textbuf.Load(path)
	if err != nil {
		s.fileError(path, err)
		return nil
	}
	if int64(buf.Size()) > readOnlyBytes {
		buf.ReadOnly = true // a file this large is for reading
		s.Notify(notifications.Info, "Large file opened read-only",
			fmt.Sprintf("Files over %s open read-only, without colours or a language server.", humanSize(readOnlyBytes)))
	}
	d := h.add(buf, path, disk)
	s.addRecent(prefRecentFiles, path)
	s.logf("Tab %s: opened in PyxForge", d.name())
	s.selectTab(d.item, focus)
	h.attach(d)
	return d
}

// openBinary shows a binary file as read-only text, each byte one character, with no language
// server: its strings can be read, and nothing can be written back.
func (h *nativeHost) openBinary(path string) {
	if d := h.docFor(path); d != nil {
		h.s.selectTab(d.item, true)
		return
	}
	buf, err := textbuf.LoadBinary(path)
	if err != nil {
		h.s.Notify(notifications.Error, "Cannot open as text", err.Error())
		return
	}
	d := h.add(buf, path, fileStamp{})
	h.title(d)
	h.s.logf("Tab %s: opened as text, read-only", d.name())
	h.s.selectTab(d.item, true)
}

// newUntitled opens an empty document that Save asks a name for.
func (h *nativeHost) newUntitled() {
	h.untitled++
	d := h.add(textbuf.New(""), "", fileStamp{})
	d.untitled = fmt.Sprintf("Untitled-%d", h.untitled)
	h.title(d)
	h.s.selectTab(d.item, true)
}

func (h *nativeHost) add(buf *textbuf.Buffer, path string, disk fileStamp) *nativeDoc {
	s := h.s
	ed := codeedit.New(buf, path)
	ed.LineHeight = s.editorLineHeight()
	ed.SetTextSize(s.textSize(prefEditorTextSize))
	ed.ShellTakes = s.takesFromEditor
	ed.OnShortcut = s.runChord
	ed.Dispatch = s.dispatch
	d := &nativeDoc{ed: ed, path: path, disk: disk}
	d.item = container.NewTabItem(filepath.Base(path), ed)
	ed.OnEdit = func() { h.edited(d) }
	ed.OnCursor = func(codeedit.Pos) { h.syncStatus() }
	ed.OnGutterTap = func(line int) {
		if d.path != "" {
			h.toggleBreakpointAt(d, line+1)
		}
	}
	buf.OnChange = func(c textbuf.Change) { h.shiftLines(d, c) }
	// The editor's own keys (KEYMAP.md): plain function keys and Ctrl+K, which no shell chord
	// uses, so they act only while the editor has focus.
	ed.OnKey = func(k fyne.KeyName, m fyne.KeyModifier) bool {
		switch {
		case m == 0 && k == fyne.KeyF9:
			s.toggleBreakpoint()
		case m == 0 && k == fyne.KeyF12:
			h.definition(d)
		case m == fyne.KeyModifierShift && k == fyne.KeyF12:
			h.references(d)
		case m == 0 && k == fyne.KeyF2:
			s.nativeRename(d)
		case m == fyne.KeyModifierShortcutDefault && k == fyne.KeyK:
			h.hover(d)
		default:
			return false
		}
		return true
	}
	h.docs[d.item] = d
	s.selectQuietly = true
	s.editors.Append(d.item)
	s.selectQuietly = false
	s.syncEditor()
	h.marks(d)
	return d
}

// edited runs after every change to a document's text.
func (h *nativeHost) edited(d *nativeDoc) {
	h.s.keepTab(d.item)
	h.title(d)
	h.syncStatus()
	h.s.outlineSoon()
	if f := h.s.forge; f != nil && f.previews[d.path] != nil {
		f.refreshPreview(d.path) // its Markdown preview follows the text
	}
	if d.client != nil && d.uri != "" {
		d.version++
		_ = d.client.DidChange(d.uri, d.version, d.ed.Buf.Text())
	}
}

// title marks unsaved documents with a dot.
func (h *nativeHost) title(d *nativeDoc) {
	t := d.name()
	switch {
	case d.ed.Buf.ReadOnly:
		t += " (read-only)"
	case d.ed.Buf.Modified():
		t += " ●"
	}
	if d.item.Text != t {
		d.item.Text = t
		if g := h.s.groupOf(d.item); g != nil {
			g.Refresh()
		}
	}
}

// selected runs when a document's tab becomes the selected one.
func (h *nativeHost) selected(it *container.TabItem, focus bool) {
	d := h.docs[it]
	if d == nil {
		return
	}
	h.checkDisk(d)
	h.syncStatus()
	if focus {
		h.s.win.Canvas().Focus(d.ed)
	}
}

// close closes a tab, asking first when the document has unsaved changes.
func (h *nativeHost) close(d *nativeDoc) {
	if !d.ed.Buf.Modified() {
		h.remove(d)
		return
	}
	h.s.confirmUnsaved(fmt.Sprintf("Save changes to %s?", d.name()),
		func() { h.saveThen([]*nativeDoc{d}, func() { h.remove(d) }) }, func() { h.remove(d) })
}

func (h *nativeHost) remove(d *nativeDoc) {
	if d.client != nil && d.uri != "" {
		_ = d.client.DidClose(d.uri)
	}
	delete(h.docs, d.item)
	h.s.removeTab(d.item)
	h.s.refreshProblems()
	h.syncStatus()
}

// noFileOpen is the editor's status with the native editor and no document selected.
const noFileOpen = "No file open"

// syncStatus shows the current document, its cursor, its encoding and line endings, its language
// and its language server in the status bar.
func (h *nativeHost) syncStatus() {
	d := h.s.activeDoc()
	if d == nil {
		text := noFileOpen
		if p := h.s.activeFile(); p != "" { // a picture or a binary file, which has no cursor
			text = filepath.Base(p)
		} else if it := h.s.editors.Selected(); it != nil { // the graph, a diff, a preview
			text = it.Text
		}
		if h.s.statusEditor.text.Text != text {
			h.s.statusEditor.SetText(text)
		}
		return
	}
	text := d.name()
	if d.ed.Buf.Modified() {
		text += " ●"
	}
	text += fmt.Sprintf(" · Ln %d, Col %d", d.ed.Cur.Line+1, d.ed.Cur.Col+1)
	if d.ed.Buf.ReadOnly {
		text += " · Read-only"
	} else {
		text += " · " + d.ed.Buf.EncodingName() + " · " + d.ed.Buf.LineEnding()
	}
	if lang := d.ed.Language(); lang != "" {
		text += " · " + lang
	}
	if d.ed.Large {
		text += " · Large file"
	}
	if n := d.ed.LineCut(d.ed.Cur.Line); n > 0 {
		text += fmt.Sprintf(" · Line cut: %d more characters at its end", n)
	}
	switch {
	case d.client != nil && d.client.Name != "": // a server need not say its name
		text += " · " + d.client.Name
	case d.untrusted != "":
		text += " · " + d.untrusted + " (folder not trusted)"
	}
	if h.s.statusEditor.text.Text != text {
		h.s.statusEditor.SetText(text)
	}
}

// --- Shutdown

// stop ends every language server, waiting a short while for each to exit by itself.
func (h *nativeHost) stop() {
	h.mu.Lock()
	h.stopped = true
	h.mu.Unlock()
	// A server still starting shuts itself down once started; wait a while for that, not for
	// one that hangs in its start.
	started := make(chan struct{})
	go func() { h.starting.Wait(); close(started) }()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
	}
	h.mu.Lock()
	clients := make([]*lsp.Client, 0, len(h.running))
	for c := range h.running {
		clients = append(clients, c)
	}
	h.running = map[*lsp.Client]bool{}
	h.clients = map[string]*lsp.Client{}
	h.mu.Unlock()
	var wg sync.WaitGroup
	for _, c := range clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			c.Shutdown(ctx)
		}()
	}
	wg.Wait()
}
