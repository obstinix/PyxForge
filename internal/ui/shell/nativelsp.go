package shell

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/obstinix/PyxForge/internal/lsp"
	"github.com/obstinix/PyxForge/internal/textbuf"
	"github.com/obstinix/PyxForge/internal/ui/codeedit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/workspace"
)

// --- Language servers

// attach starts (or reuses) the language server for a document's language and opens the
// document in it. A server that is not installed is reported once and not retried.
func (h *nativeHost) attach(d *nativeDoc) {
	if d.ed.Large {
		return // large-file mode: no language server, so no diagnostics either
	}
	srv, lang := lsp.ForFile(d.path)
	if srv == nil {
		return
	}
	d.lang, d.uri = lang, lsp.URI(d.path)
	root := srv.Root(d.path, h.s.root)
	if d.untrusted = ""; srv.RunsProject && !h.mayRun(d.path, root) {
		h.awaitTrust(d, srv.Name)
		return
	}
	key := srv.Name + "|" + strings.ToLower(root)
	h.mu.Lock()
	c := h.clients[key]
	h.mu.Unlock()
	if c != nil && c.Err() == nil {
		h.opened(d, c)
		return
	}
	if _, starting := h.waiting[key]; starting {
		h.waiting[key] = append(h.waiting[key], d)
		return
	}
	cmd := h.command(srv)
	if cmd == nil {
		if !h.missing[srv.Name] {
			h.missing[srv.Name] = true
			h.s.logf("%s is not installed: no completion or diagnostics for this file type. pyxforge doctor lists language servers.", srv.Name)
			h.s.Notify(notifications.Info, srv.Name+" not installed", "Editing works; language features need the server.")
		}
		return
	}
	h.mu.Lock()
	if h.stopped {
		h.mu.Unlock()
		return
	}
	h.starting.Add(1)
	h.mu.Unlock()
	h.waiting[key] = []*nativeDoc{d}
	settings := srv.Settings
	name := srv.Name
	go func() {
		defer h.starting.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		c, err := lsp.Start(ctx, root, cmd, func(c *lsp.Client, uri string, diags []lsp.Diagnostic) {
			h.s.dispatch(func() { h.diagnostics(c, uri, diags) })
		})
		if err == nil {
			h.mu.Lock()
			stopped := h.stopped
			if !stopped {
				h.running[c] = true
			}
			h.mu.Unlock()
			if stopped { // the editor stopped while this server started
				sctx, scancel := context.WithTimeout(context.Background(), 2*time.Second)
				c.Shutdown(sctx)
				scancel()
				return
			}
			_ = c.Configure(settings)
		}
		h.s.dispatch(func() {
			docs := h.waiting[key]
			delete(h.waiting, key)
			if err != nil {
				h.s.logf("%s did not start: %v", name, err)
				return
			}
			h.mu.Lock()
			h.clients[key] = c
			h.mu.Unlock()
			if h.s.closed.Load() {
				go c.Kill()
				return
			}
			h.s.logf("%s attached (%s)", name, root)
			for _, d := range docs {
				if h.docs[d.item] == d && d.uri == lsp.URI(d.path) { // not closed or saved under another name
					h.opened(d, c)
				}
			}
			h.syncStatus()
			go func() {
				<-c.Done
				h.s.dispatch(func() { h.serverEnded(key, name, c) })
			}()
		})
	}()
}

// maxRestarts is how often a language server that ends by itself is started again in a session.
const maxRestarts = 3

// serverEnded runs when a language server's process has ended while the editor still wants it:
// its documents lose their problems and get a new server, unless it keeps ending.
func (h *nativeHost) serverEnded(key, name string, c *lsp.Client) {
	h.mu.Lock()
	wanted := h.clients[key] == c && !h.stopped
	delete(h.running, c)
	if wanted {
		delete(h.clients, key)
	}
	h.mu.Unlock()
	if !wanted {
		return
	}
	again := h.restarts[key] < maxRestarts
	h.restarts[key]++
	if again {
		h.s.logf("%s stopped (%v); starting it again", name, c.Err())
	} else {
		h.s.Notify(notifications.Warning, name+" keeps stopping", "Completion and diagnostics are off for its files until PyxForge starts again.")
	}
	for _, d := range h.docs {
		if d.client != c {
			continue
		}
		h.detach(d)
		if again {
			h.attach(d)
		}
	}
	h.s.refreshProblems()
	h.syncStatus()
}

// detach takes a document from its language server, with the problems the server reported.
func (h *nativeHost) detach(d *nativeDoc) {
	d.client, d.lspDiags = nil, nil
	d.ed.Complete = nil
	d.ed.ShowCompletions(nil)
	h.showDiagnostics(d, nil)
}

// mayRun reports whether a server that can run a project's own code may start in root for the
// file at path: the user trusts root, or trusts the open workspace the file is in.
func (h *nativeHost) mayRun(path, root string) bool {
	s := h.s
	return s.trusted(root) || s.root != "" && workspace.Within(s.root, path) && s.trusted(s.root)
}

// awaitTrust notes that a document's server is not started because the folder is not trusted,
// and says so once per server.
func (h *nativeHost) awaitTrust(d *nativeDoc, name string) {
	d.untrusted = name
	h.syncStatus()
	if h.missing["trust "+name] {
		return
	}
	h.missing["trust "+name] = true
	h.s.Notify(notifications.Info, name+" waits for your trust",
		name+" can run code from the project, so it starts only in a folder you trust: “Trust this folder” in the palette.")
}

// trustChanged starts the language servers that waited for trust, and stops those whose folder
// is no longer trusted.
func (h *nativeHost) trustChanged() {
	for _, d := range h.docs {
		srv, _ := lsp.ForFile(d.path)
		if srv == nil || !srv.RunsProject {
			continue
		}
		root := srv.Root(d.path, h.s.root)
		switch may := h.mayRun(d.path, root); {
		case may && d.untrusted != "":
			h.attach(d)
		case !may && d.client != nil:
			key := srv.Name + "|" + strings.ToLower(root)
			c := d.client
			h.mu.Lock()
			if h.clients[key] == c {
				delete(h.clients, key)
				go c.Kill()
			}
			h.mu.Unlock()
			h.detach(d)
			h.awaitTrust(d, srv.Name)
		}
	}
	h.s.refreshProblems()
	h.syncStatus()
}

// opened tells a running server about a document and wires completion to it.
func (h *nativeHost) opened(d *nativeDoc, c *lsp.Client) {
	d.client = c
	d.version = 1
	_ = c.DidOpen(d.uri, d.lang, d.version, d.ed.Buf.Text())
	d.ed.Complete = func(at codeedit.Pos) { h.complete(d, at) }
}

// complete asks the server for completions at the cursor and shows those matching the word
// typed so far.
func (h *nativeHost) complete(d *nativeDoc, at codeedit.Pos) {
	c, uri := d.client, d.uri
	if c == nil {
		return
	}
	prefix, version := strings.ToLower(d.ed.IdentifierBefore()), d.ed.Buf.Version()
	pos := lsp.Position{Line: at.Line, Character: c.Character(d.ed.Buf.Line(at.Line), at.Col)}
	go func() {
		ctx, cancel := lsp.Context()
		defer cancel()
		items, err := c.Completion(ctx, uri, pos)
		if err != nil {
			return
		}
		var out []codeedit.Completion
		for _, it := range items {
			label := strings.TrimSpace(it.Label)
			insert := it.InsertText
			if it.TextEdit != nil {
				insert = it.TextEdit.NewText
			}
			if insert == "" {
				insert = label
			}
			key := it.FilterText
			if key == "" {
				key = label
			}
			if prefix != "" && !strings.HasPrefix(strings.ToLower(key), prefix) {
				continue
			}
			out = append(out, codeedit.Completion{Label: label, Detail: it.Detail, Insert: insert})
			if len(out) == 200 {
				break
			}
		}
		h.s.dispatch(func() {
			if d.client == c && d.ed.Buf.Version() == version && d.ed.Cur == at { // else it answers a question no longer asked
				d.ed.ShowCompletions(out)
			}
		})
	}()
}

// diagnostics records what a server reported for one document.
func (h *nativeHost) diagnostics(c *lsp.Client, uri string, diags []lsp.Diagnostic) {
	path := lsp.Path(uri)
	for _, d := range h.docs {
		if d.client != c || d.uri != uri && !sameFile(lsp.Canonical(d.path), path) {
			continue
		}
		d.lspDiags = d.lspDiags[:0]
		for _, x := range diags {
			line := d.ed.Buf.Line(x.Range.Start.Line)
			d.lspDiags = append(d.lspDiags, Diagnostic{Line: x.Range.Start.Line,
				Col: c.Column(line, x.Range.Start.Character), Severity: max(x.Severity, 1), Message: x.Message, Source: c.Name})
		}
		h.showDiagnostics(d, diags)
		h.s.refreshProblems()
	}
}

// showDiagnostics draws a document's problems: the language server's and the last build's.
func (h *nativeHost) showDiagnostics(d *nativeDoc, fromServer []lsp.Diagnostic) {
	var out []codeedit.Diagnostic
	if fromServer != nil && d.client != nil {
		for _, x := range fromServer {
			sl, el := d.ed.Buf.Line(x.Range.Start.Line), d.ed.Buf.Line(x.Range.End.Line)
			out = append(out, codeedit.Diagnostic{Severity: max(x.Severity, 1), Message: x.Message, Range: codeedit.Range{
				Start: codeedit.Pos{Line: x.Range.Start.Line, Col: d.client.Column(sl, x.Range.Start.Character)},
				End:   codeedit.Pos{Line: x.Range.End.Line, Col: d.client.Column(el, x.Range.End.Character)}}})
		}
	} else {
		for _, x := range d.lspDiags {
			p := codeedit.Pos{Line: x.Line, Col: x.Col}
			out = append(out, codeedit.Diagnostic{Severity: x.Severity, Message: x.Message, Range: codeedit.Range{Start: p, End: p}})
		}
	}
	for _, p := range h.s.buildp.diags {
		if p.located() && !p.noLine && d.path != "" && sameFile(p.path, d.path) {
			at := codeedit.Pos{Line: p.d.Line, Col: p.d.Col}
			out = append(out, codeedit.Diagnostic{Severity: p.d.Severity, Message: p.d.Message, Range: codeedit.Range{Start: at, End: at}})
		}
	}
	d.ed.SetDiagnostics(out)
}

// hover shows the server's description of the symbol at the cursor.
func (h *nativeHost) hover(d *nativeDoc) {
	if d.client == nil {
		h.s.Notify(notifications.Info, "No language server", "Hover needs a language server for this file type.")
		return
	}
	c, uri := d.client, d.uri
	pos := lsp.Position{Line: d.ed.Cur.Line, Character: c.Character(d.ed.Buf.Line(d.ed.Cur.Line), d.ed.Cur.Col)}
	go func() {
		ctx, cancel := lsp.Context()
		defer cancel()
		text, err := c.Hover(ctx, uri, pos)
		if err != nil {
			text = c.Name + " did not answer. Try again in a moment."
		} else if text == "" {
			text = "No information here."
		}
		d.ed.ShowInfo(text)
	}()
}

// definition goes to where the symbol at the cursor is defined, in its file.
func (h *nativeHost) definition(d *nativeDoc) {
	if d.client == nil {
		h.s.Notify(notifications.Info, "No language server", "“Go to definition” needs a language server for this file type.")
		return
	}
	c, uri := d.client, d.uri
	pos := lsp.Position{Line: d.ed.Cur.Line, Character: c.Character(d.ed.Buf.Line(d.ed.Cur.Line), d.ed.Cur.Col)}
	go func() {
		ctx, cancel := lsp.Context()
		defer cancel()
		locs, err := c.Definition(ctx, uri, pos)
		h.s.dispatch(func() {
			if err != nil || len(locs) == 0 {
				h.s.Notify(notifications.Info, "No definition found", "The language server knows no definition for the symbol at the cursor.")
				return
			}
			h.goTo(lsp.Path(locs[0].URI), locs[0].Range.Start, c)
		})
	}()
}

// goTo opens path and puts the cursor at a server position.
func (h *nativeHost) goTo(path string, p lsp.Position, c *lsp.Client) {
	if path == "" { // a server may name something that is no file, such as code inside an archive
		h.s.Notify(notifications.Info, "Not in a file", "The language server points to something PyxForge cannot open as a file.")
		return
	}
	d := h.open(path, true)
	if d == nil {
		return
	}
	col := p.Character
	if c != nil {
		col = c.Column(d.ed.Buf.Line(p.Line), p.Character)
	}
	d.ed.Reveal(codeedit.Pos{Line: p.Line, Col: col})
}

// rename renames the symbol at the cursor everywhere the server says it is used, in the
// documents that are open and in files on disk.
func (h *nativeHost) rename(d *nativeDoc, newName string) {
	if d.client == nil || strings.TrimSpace(newName) == "" {
		return
	}
	c, uri, asked := d.client, d.uri, h.versions()
	pos := lsp.Position{Line: d.ed.Cur.Line, Character: c.Character(d.ed.Buf.Line(d.ed.Cur.Line), d.ed.Cur.Col)}
	go func() {
		ctx, cancel := lsp.Context()
		defer cancel()
		w, err := c.Rename(ctx, uri, pos, newName)
		h.s.dispatch(func() {
			var n, files int
			if err == nil {
				n, files, err = h.applyEdits(w.Files(), c, asked)
			}
			if err != nil {
				h.s.Notify(notifications.Error, "Not renamed", err.Error())
				return
			}
			h.s.Notify(notifications.Success, "Renamed", fmt.Sprintf("%d changes in %d files.", n, files))
		})
	}()
}

// format replaces the document with the server's formatting of it.
func (h *nativeHost) format(d *nativeDoc) {
	if d.client == nil {
		h.s.Notify(notifications.Info, "No language server", "“Format document” needs a language server for this file type.")
		return
	}
	c, uri, asked := d.client, d.uri, h.versions()
	spaces, width := d.ed.Indent != "\t", d.ed.TabWidth
	if spaces {
		width = len(d.ed.Indent)
	}
	go func() {
		ctx, cancel := lsp.Context()
		defer cancel()
		edits, err := c.Format(ctx, uri, width, spaces)
		h.s.dispatch(func() {
			n := 0
			if err == nil {
				n, _, err = h.applyEdits(map[string][]lsp.TextEdit{uri: edits}, c, asked)
			}
			switch {
			case err != nil:
				h.s.Notify(notifications.Error, "Not formatted", err.Error())
			case n == 0:
				h.s.flashStatus(notifications.Info, d.name()+" is formatted already")
			default:
				h.s.flashStatus(notifications.Success, "Formatted "+d.name())
			}
		})
	}()
}

// versions is every open document's version now, for applyEdits.
func (h *nativeHost) versions() map[*nativeDoc]int {
	out := make(map[*nativeDoc]int, len(h.docs))
	for _, d := range h.docs {
		out[d] = d.ed.Buf.Version()
	}
	return out
}

// applyEdits applies a server's edits: to the open document of each file, as one undo step,
// or to the file on disk. It returns how many edits it made, and in how many files. asked is the
// documents' versions when the server was asked: its positions mean nothing in a text that has
// changed since. Every file is read first, so an error there changes none of them.
func (h *nativeHost) applyEdits(byURI map[string][]lsp.TextEdit, c *lsp.Client, asked map[*nativeDoc]int) (n, files int, err error) {
	type target struct {
		path  string
		d     *nativeDoc
		buf   *textbuf.Buffer
		edits []lsp.TextEdit
	}
	var targets []target
	for uri, edits := range byURI {
		if len(edits) == 0 {
			continue
		}
		t := target{path: lsp.Path(uri), edits: edits}
		if t.path == "" {
			return 0, 0, fmt.Errorf("%s is not a file PyxForge can change", uri)
		}
		if t.d = h.docFor(t.path); t.d != nil {
			t.buf = t.d.ed.Buf
			if v, ok := asked[t.d]; ok && v != t.buf.Version() {
				return 0, 0, fmt.Errorf("%s changed while the language server worked; try again", t.d.name())
			}
			if t.buf.ReadOnly {
				return 0, 0, fmt.Errorf("%s is read-only", t.d.name())
			}
		} else if t.buf, err = textbuf.Load(t.path); err != nil {
			return 0, 0, err
		}
		targets = append(targets, t)
	}
	var failed []error
	for _, t := range targets {
		t.buf.Seal()
		applyTo(t.buf, t.edits, c)
		t.buf.Seal()
		if t.d != nil {
			t.d.ed.Fix()
			h.edited(t.d)
			t.d.ed.Refresh()
		} else if err := t.buf.Save(t.path); err != nil {
			failed = append(failed, fmt.Errorf("%s was not changed: %w", filepath.Base(t.path), err))
			continue
		}
		n += len(t.edits)
		files++
	}
	return n, files, errors.Join(failed...)
}

// applyTo applies edits, last first, so earlier positions stay valid. Edits at one position keep
// their order: the text of the first ends up first.
func applyTo(b *textbuf.Buffer, edits []lsp.TextEdit, c *lsp.Client) {
	sorted := slices.Clone(edits)
	slices.SortStableFunc(sorted, func(a, b lsp.TextEdit) int {
		return cmp.Or(cmp.Compare(a.Range.Start.Line, b.Range.Start.Line), cmp.Compare(a.Range.Start.Character, b.Range.Start.Character))
	})
	pos := func(p lsp.Position) textbuf.Pos {
		return textbuf.Pos{Line: p.Line, Col: c.Column(b.Line(p.Line), p.Character)}
	}
	for _, e := range slices.Backward(sorted) {
		b.Replace(textbuf.Range{Start: pos(e.Range.Start), End: pos(e.Range.End)}, e.NewText)
	}
}
