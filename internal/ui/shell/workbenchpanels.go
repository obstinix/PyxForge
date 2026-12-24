package shell

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/obstinix/PyxForge/internal/outline"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/crash"
	"github.com/obstinix/PyxForge/internal/lsp"
	"github.com/obstinix/PyxForge/internal/ui/codeedit"
	"github.com/obstinix/PyxForge/internal/ui/explorer"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// More panels: Search, Outline, Bookmarks, Breakpoints and
// Watch. Each has a real empty state that says what will appear and how.

// listRow is one row of a panel's list: a title, a line under it, and an icon.
type listRow struct {
	title, detail string
	icon          icons.Name
	indent        int // levels in, for a row under another
}

// rowList is a list of rows; a click runs onTap, and with onRemove each row has a ×.
type rowList struct {
	rows     []listRow
	list     *widget.List
	empty    fyne.CanvasObject
	box      *fyne.Container
	onTap    func(i int)
	onRemove func(i int)
}

func newRowList(empty fyne.CanvasObject, onTap, onRemove func(i int)) *rowList {
	l := &rowList{empty: empty, onTap: onTap, onRemove: onRemove}
	l.list = widget.NewList(func() int { return len(l.rows) },
		func() fyne.CanvasObject {
			title := kit.NewText("", kit.Body, kit.Primary)
			detail := kit.NewText("", kit.Mono, kit.Tertiary)
			detail.TextSize = theme.TextSmall
			icon := kit.NewIcon(icons.File, kit.Secondary)
			var right fyne.CanvasObject = layout.NewSpacer()
			if onRemove != nil {
				right = headerButton(icons.X, "Remove", nil)
			}
			return container.NewBorder(nil, nil, container.NewCenter(icon), right, container.New(layout.NewCustomPaddedLayout(0, 0, 0, 0), container.NewVBox(title, detail)))
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			c := o.(*fyne.Container)
			body := c.Objects[0].(*fyne.Container)
			body.Layout = layout.NewCustomPaddedLayout(0, 0, float32(l.rows[i].indent)*theme.Space3, 0)
			text := body.Objects[0].(*fyne.Container)
			text.Objects[0].(*kit.Text).SetText(l.rows[i].title)
			d := text.Objects[1].(*kit.Text)
			d.SetText(l.rows[i].detail)
			if l.rows[i].detail == "" {
				d.Hide()
			} else {
				d.Show()
			}
			body.Refresh()
			ic := c.Objects[1].(*fyne.Container).Objects[0].(*kit.Icon)
			ic.Name = l.rows[i].icon
			ic.Refresh()
			if onRemove != nil {
				c.Objects[2].(*kit.IconButton).OnTapped = func() { l.onRemove(i) }
			}
		})
	l.list.HideSeparators = true
	l.list.OnSelected = func(i widget.ListItemID) {
		l.list.UnselectAll()
		if l.onTap != nil && i < len(l.rows) {
			l.onTap(i)
		}
	}
	l.box = container.NewStack(l.list, empty)
	l.set(nil)
	return l
}

// set shows rows, or the empty state when there are none.
func (l *rowList) set(rows []listRow) {
	l.rows = rows
	if len(rows) == 0 {
		l.list.Hide()
		l.empty.Show()
	} else {
		l.empty.Hide()
		l.list.Show()
	}
	l.list.Refresh()
}

func inset(o fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(theme.Space2, theme.Space2, theme.Space2, theme.Space2), o)
}

func (s *Shell) buildWorkbenchExtras() {
	s.buildSearchPanel()
	s.buildOutlinePanel()
	s.buildBookmarksPanel()
	s.buildBreakpointsPanel()
	s.buildWatchPanel()
}

// --- Search: text in every file of the workspace, on a worker

// searchHit is one line that matches.
type searchHit struct {
	path      string
	line, col int // 1-based line, 0-based column
	text      string
}

// maxSearchHits bounds a search, so a word in every file of a large tree stays readable.
const maxSearchHits = 2000

type searchPanel struct {
	s        *Shell
	query    *kit.Field
	matchCas *widget.Check
	status   *kit.Text
	results  *rowList
	hits     []searchHit
	gen      atomic.Int64
}

func (s *Shell) buildSearchPanel() {
	sp := &searchPanel{s: s}
	s.search = sp
	sp.query = kit.NewField()
	sp.query.SetPlaceHolder("Search the workspace")
	sp.query.OnSubmitted = func(string) { sp.run() }
	sp.matchCas = widget.NewCheck("Match case", func(bool) { sp.run() })
	sp.status = kit.NewText("", kit.Body, kit.Tertiary)
	sp.status.TextSize = theme.TextSmall
	empty := placeholder(icons.Search, "Search the workspace",
		"Type text and press Enter: every file is searched, as Go to File lists them.")
	sp.results = newRowList(empty, func(i int) {
		h := sp.hits[i]
		s.openAt(h.path, h.line-1, h.col)
	}, nil)
	top := inset(container.NewVBox(sp.query, container.NewHBox(sp.matchCas, layout.NewSpacer(), sp.status)))
	s.registerPanel(&panel{id: "search", icon: icons.Search, home: areaLeft,
		item:   container.NewTabItem("Search", container.NewBorder(top, nil, nil, nil, sp.results.box)),
		onShow: func() { s.win.Canvas().Focus(sp.query) }}, false)
}

// run searches for the query on a worker; a newer search stops an older one.
func (sp *searchPanel) run() {
	q := sp.query.Text
	gen := sp.gen.Add(1)
	if strings.TrimSpace(q) == "" || sp.s.root == "" {
		sp.hits = nil
		sp.results.set(nil)
		sp.status.SetText("")
		if q != "" && sp.s.root == "" {
			sp.status.SetText(noFolder.title)
			sp.s.refuse(noFolder)
		}
		return
	}
	sp.status.SetText("Searching…")
	root, match := sp.s.root, sp.matchCas.Checked
	crash.Go("Search", func() {
		hits, files := searchFiles(root, q, match, func() bool { return sp.gen.Load() != gen })
		sp.s.dispatch(func() {
			if sp.gen.Load() != gen {
				return
			}
			sp.hits = hits
			rows := make([]listRow, len(hits))
			for i, h := range hits {
				rel, _ := filepath.Rel(root, h.path)
				rows[i] = listRow{title: strings.TrimSpace(h.text), detail: fmt.Sprintf("%s:%d", filepath.ToSlash(rel), h.line), icon: icons.FileText}
			}
			sp.results.set(rows)
			more := ""
			if len(hits) == maxSearchHits {
				more = " (the first)"
			}
			sp.status.SetText(fmt.Sprintf("%d results%s in %d files", len(hits), more, files))
		})
	})
}

// searchFiles finds q in the workspace's files: text files up to 2 MB, as listed for Go to
// File. It stops when stop reports true.
func searchFiles(root, q string, matchCase bool, stop func() bool) ([]searchHit, int) {
	files, _ := explorer.Files(root, quickOpenLimit)
	needle := []byte(q)
	if !matchCase {
		needle = bytes.ToLower(needle)
	}
	var hits []searchHit
	searched := 0
	for _, rel := range files {
		if stop() || len(hits) >= maxSearchHits {
			break
		}
		p := filepath.Join(root, filepath.FromSlash(rel))
		if st, err := os.Stat(p); err != nil || st.Size() > 2<<20 {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil || bytes.IndexByte(data[:min(len(data), 8192)], 0) >= 0 {
			continue // unreadable, or binary
		}
		searched++
		hay := data
		if !matchCase {
			hay = bytes.ToLower(data)
		}
		line, start := 1, 0
		for off := 0; len(hits) < maxSearchHits; {
			i := bytes.Index(hay[off:], needle)
			if i < 0 {
				break
			}
			at := off + i
			line += bytes.Count(data[start:at], []byte{'\n'})
			ls := bytes.LastIndexByte(data[:at], '\n') + 1
			le := bytes.IndexByte(data[at:], '\n')
			if le < 0 {
				le = len(data)
			} else {
				le += at
			}
			text := string(data[ls:min(le, ls+200)])
			hits = append(hits, searchHit{path: p, line: line, col: len([]rune(string(data[ls:at]))), text: text})
			start, off = at, le
		}
	}
	return hits, searched
}

// --- Outline: the active file's symbols

// outlineItem is one symbol of the outline.
type outlineItem struct {
	name, kind string
	line       int // 0-based
	depth      int
}

func (s *Shell) buildOutlinePanel() {
	s.outline = newRowList(placeholder(icons.ListTree, "No outline",
		"Open a source file: its functions, labels and headings are listed here, from its language server when one is installed."),
		func(i int) {
			if d := s.activeDoc(); d != nil && i < len(s.outlineItems) {
				d.ed.Reveal(codeedit.Pos{Line: s.outlineItems[i].line})
				s.FocusEditor()
			}
		}, nil)
	refresh := headerButton(icons.Refresh, "Refresh Outline", func() {
		if s.activeDoc() == nil {
			s.refuse(noFile)
			return
		}
		s.outlineFor = ""
		s.syncOutline()
		s.flashStatus(notifications.Info, "Outline refreshed")
	})
	s.registerPanel(&panel{id: "outline", icon: icons.ListTree, home: areaLeft,
		item:    container.NewTabItem("Outline", s.outline.box),
		actions: []fyne.CanvasObject{refresh}, onShow: func() { s.outlineFor = ""; s.syncOutline() }}, false)
}

// syncOutline lists the active file's symbols when the Outline shows: from its language server,
// else from a scan of the text for the language's definitions. Both run off the UI thread.
func (s *Shell) syncOutline() {
	if s.outline == nil || !s.panelShown("outline") {
		return
	}
	d := s.activeDoc()
	key := ""
	if d != nil {
		key = fmt.Sprintf("%s#%d", d.path, d.ed.Buf.Version())
	}
	if key == s.outlineFor {
		return
	}
	s.outlineFor = key
	if d == nil || d.ed.Large {
		s.outlineItems = nil
		s.outline.set(nil)
		return
	}
	path, text, client, uri := d.path, d.ed.Buf.Text(), d.client, d.uri
	crash.Go("Outline", func() {
		var items []outlineItem
		if client != nil {
			ctx, cancel := lsp.Context()
			syms, err := client.DocumentSymbols(ctx, uri)
			cancel()
			if err == nil {
				lines := strings.Split(text, "\n")
				for _, sy := range syms {
					at := sy.Selection.Start.Line
					name := sy.Name
					if at < len(lines) {
						name = symbolName(name, lines[at])
					}
					items = append(items, outlineItem{name: name, kind: lsp.KindName(sy.Kind), line: at, depth: sy.Depth})
				}
			}
		}
		if items == nil {
			items = scanOutline(path, text)
		}
		s.dispatch(func() {
			if s.outlineFor != key {
				return
			}
			s.outlineItems = items
			rows := make([]listRow, len(items))
			top := math.MaxInt // a document whose headings start at the second level starts at the edge
			for _, it := range items {
				top = min(top, it.depth)
			}
			for i, it := range items {
				rows[i] = listRow{title: it.name, detail: fmt.Sprintf("%s · line %d", it.kind, it.line+1), icon: icons.Hash, indent: it.depth - top}
			}
			s.outline.set(rows)
		})
	})
}

// outlineSoon refreshes the outline a moment after typing stops.
func (s *Shell) outlineSoon() {
	if s.outlineTimer != nil {
		s.outlineTimer.Stop()
	}
	s.outlineTimer = time.AfterFunc(600*time.Millisecond, func() { s.dispatch(s.syncOutline) })
}

// scanOutline lists definitions without a language server (internal/outline, which the
// project graph's symbol nodes use too).
func scanOutline(path, text string) []outlineItem {
	var out []outlineItem
	for _, it := range outline.Scan(path, text) {
		out = append(out, outlineItem{name: it.Name, kind: it.Kind, line: it.Line, depth: it.Depth})
	}
	return out
}

// --- Bookmarks: lines to come back to, kept with the workspace

func (s *Shell) buildBookmarksPanel() {
	s.bookmarkList = newRowList(placeholder(icons.Pin, "No bookmarks",
		"Toggle Bookmark (palette, or the + here) marks the cursor's line; it is listed here and kept with the workspace."),
		func(i int) {
			if i < len(s.bookmarkRows) {
				b := s.bookmarkRows[i]
				s.openAt(b.file, b.line-1, 0)
			}
		},
		func(i int) {
			if i < len(s.bookmarkRows) {
				b := s.bookmarkRows[i]
				s.setBookmark(b.file, b.line, false)
			}
		})
	add := headerButton(icons.Plus, "Toggle Bookmark at the Cursor", s.toggleBookmark)
	s.registerPanel(&panel{id: "bookmarks", icon: icons.Bookmark, home: areaLeft,
		item: container.NewTabItem("Bookmarks", s.bookmarkList.box), actions: []fyne.CanvasObject{add}}, false)
	s.syncBookmarks()
}

// bookmarkRow is one bookmark as listed.
type bookmarkRow struct {
	file string
	line int // 1-based
}

// toggleBookmark sets or clears a bookmark on the cursor's line.
func (s *Shell) toggleBookmark() {
	d := s.activeDoc()
	if d == nil || d.path == "" {
		s.Notify(notifications.Info, "No file to bookmark", "Open a file and put the cursor on the line.")
		return
	}
	line := d.ed.Cur.Line + 1
	s.setBookmark(d.path, line, !s.hasBookmark(d.path, line))
}

func (s *Shell) hasBookmark(file string, line int) bool {
	for _, b := range s.bookmarks {
		if sameFile(b.File, file) {
			return slices.Contains(b.Lines, line)
		}
	}
	return false
}

// setBookmark sets or clears one bookmark.
func (s *Shell) setBookmark(file string, line int, on bool) {
	i := slices.IndexFunc(s.bookmarks, func(b Breakpoint) bool { return sameFile(b.File, file) })
	if i < 0 {
		if !on {
			return
		}
		s.bookmarks = append(s.bookmarks, Breakpoint{File: file})
		i = len(s.bookmarks) - 1
	}
	lines := slices.DeleteFunc(slices.Clone(s.bookmarks[i].Lines), func(l int) bool { return l == line })
	if on {
		lines = append(lines, line)
		slices.Sort(lines)
	}
	s.bookmarks[i].Lines = lines
	if len(lines) == 0 {
		s.bookmarks = slices.Delete(s.bookmarks, i, i+1)
	}
	s.syncBookmarks()
	if s.nat != nil {
		if d := s.nat.docFor(file); d != nil {
			s.nat.marks(d)
		}
	}
}

// nextBookmark moves to the next bookmark after the cursor, in any file, wrapping.
func (s *Shell) nextBookmark() {
	if len(s.bookmarkRows) == 0 {
		s.Notify(notifications.Info, "No bookmarks", "Toggle Bookmark marks the cursor's line.")
		return
	}
	cur, line := "", 0
	if d := s.activeDoc(); d != nil {
		cur, line = d.path, d.ed.Cur.Line+1
	}
	next := s.bookmarkRows[0]
	for i, b := range s.bookmarkRows {
		if sameFile(b.file, cur) && b.line > line {
			next = s.bookmarkRows[i]
			break
		}
	}
	s.openAt(next.file, next.line-1, 0)
}

func (s *Shell) syncBookmarks() {
	s.bookmarkRows = nil
	var rows []listRow
	for _, b := range s.bookmarks {
		for _, l := range b.Lines {
			s.bookmarkRows = append(s.bookmarkRows, bookmarkRow{b.File, l})
			rows = append(rows, listRow{title: fmt.Sprintf("%s:%d", filepath.Base(b.File), l), detail: s.inProject(b.File), icon: icons.Pin})
		}
	}
	if s.bookmarkList != nil {
		s.bookmarkList.set(rows)
	}
}

// --- Breakpoints: every breakpoint set in the editor

func (s *Shell) buildBreakpointsPanel() {
	s.breakpointList = newRowList(placeholder(icons.Circle, "No breakpoints",
		"F9 or a click in the editor's gutter sets one; Debug Current File and Debug in QEMU stop there."),
		func(i int) {
			if i < len(s.breakpointRows) {
				b := s.breakpointRows[i]
				s.openAt(b.file, b.line-1, 0)
			}
		},
		func(i int) {
			if i < len(s.breakpointRows) {
				s.removeBreakpoint(s.breakpointRows[i].file, s.breakpointRows[i].line)
			}
		})
	s.breakpointClear = headerButton(icons.X, "Remove All Breakpoints", func() {
		n := len(s.breakpointRows)
		s.setBreakpoints(nil)
		s.refreshBreakpointMarks()
		s.flashStatus(notifications.Info, "Removed "+countOf(n, "breakpoint"))
	})
	s.registerPanel(&panel{id: "breakpoints", icon: icons.CircleDot, home: areaRight,
		item: container.NewTabItem("Breakpoints", s.breakpointList.box), actions: []fyne.CanvasObject{s.breakpointClear},
		onShow: s.syncBreakpointList}, false)
	s.syncBreakpointList()
}

func (s *Shell) removeBreakpoint(file string, line int) {
	list := slices.Clone(s.breakpoints)
	for i := range list {
		if sameFile(list[i].File, file) {
			list[i].Lines = slices.DeleteFunc(slices.Clone(list[i].Lines), func(l int) bool { return l == line })
		}
	}
	list = slices.DeleteFunc(list, func(b Breakpoint) bool { return len(b.Lines) == 0 })
	s.setBreakpoints(list)
	s.refreshBreakpointMarks()
}

// refreshBreakpointMarks redraws the gutters of open files after breakpoints changed here.
func (s *Shell) refreshBreakpointMarks() {
	if s.nat == nil {
		return
	}
	for _, d := range s.nat.docs {
		s.nat.marks(d)
	}
}

func (s *Shell) syncBreakpointList() {
	if s.breakpointList == nil {
		return
	}
	s.breakpointRows = nil
	var rows []listRow
	for _, b := range s.breakpoints {
		for _, l := range b.Lines {
			s.breakpointRows = append(s.breakpointRows, bookmarkRow{b.File, l})
			rows = append(rows, listRow{title: fmt.Sprintf("%s:%d", filepath.Base(b.File), l), detail: s.inProject(b.File), icon: icons.Circle})
		}
	}
	s.breakpointList.set(rows)
	s.breakpointClear.Allow(len(rows) > 0, "there are none")
}

// inProject is a file's path within the open folder, or the whole path of one outside it.
func (s *Shell) inProject(file string) string {
	rel, err := filepath.Rel(s.root, file)
	if err != nil || strings.HasPrefix(rel, "..") {
		rel = file
	}
	return filepath.ToSlash(rel)
}

// --- Watch: expressions read from the paused program or machine (debugpanels.go)

func (s *Shell) buildWatchPanel() {
	s.watchList = newRowList(placeholder(icons.Bug, "Nothing watched",
		"Add an expression or a register, such as total, items[2] or $ax. Values are read each time the program or the machine stops under GDB."),
		nil, func(i int) {
			if i < len(s.watches) {
				s.watches = slices.Delete(s.watches, i, i+1)
				s.refreshWatch()
			}
		})
	entry := kit.NewField()
	entry.SetPlaceHolder("Add an expression")
	entry.OnSubmitted = func(t string) {
		if t = strings.TrimSpace(t); t != "" {
			s.watches = append(s.watches, t)
			entry.SetText("")
			s.refreshWatch()
		}
	}
	s.registerPanel(&panel{id: "watch", icon: icons.Eye, home: areaRight, parked: true,
		item:   container.NewTabItem("Watch", container.NewBorder(inset(entry), nil, nil, nil, s.watchList.box)),
		onShow: s.refreshWatch}, true)
}
