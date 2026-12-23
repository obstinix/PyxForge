package shell

import (
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/obstinix/PyxForge/internal/textbuf"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
)

// fileStamp tells one state of a file from another. A file can be replaced by an older one (a
// restored backup, an unpacked archive), so any difference counts, not only a later time.
type fileStamp struct {
	mtime time.Time
	size  int64
}

// stampOf is path's stamp, or false when there is no such file.
func stampOf(path string) (fileStamp, bool) {
	st, err := os.Stat(path)
	if err != nil {
		return fileStamp{}, false
	}
	return fileStamp{st.ModTime(), st.Size()}, true
}

func (a fileStamp) same(b fileStamp) bool { return a.size == b.size && a.mtime.Equal(b.mtime) }

// checkDisk reloads a document whose file changed on disk while it had no unsaved changes, and
// asks what to do when it has some: once per change on disk (Save asks again).
func (h *nativeHost) checkDisk(d *nativeDoc) {
	if d.path == "" || d.ed.Buf.ReadOnly {
		return
	}
	disk, ok := stampOf(d.path)
	if !ok || disk.same(d.disk) || disk.same(d.askedFor) {
		return
	}
	if d.ed.Buf.Modified() {
		d.askedFor = disk
		h.s.askConflict(d) // d.disk stays: saving asks again until the user chooses
		return
	}
	if !h.reload(d) {
		d.askedFor = disk // it was said once; saving still asks before it writes over the file
	}
}

// reload replaces a document's text with its file's, dropping unsaved changes; false, after
// telling the user why, when the file cannot be read as text any more.
func (h *nativeHost) reload(d *nativeDoc) bool {
	load := textbuf.Load
	if d.ed.Buf.Binary() {
		load = textbuf.LoadBinary
	}
	disk, _ := stampOf(d.path)
	buf, err := load(d.path)
	if err != nil {
		h.s.Notify(notifications.Error, "Reload failed", err.Error())
		return false
	}
	cur := d.ed.Cur
	if d.ed.Buf.ReadOnly {
		d.ed.Buf.Reset(buf) // Reload would copy all of a file this large
	} else {
		d.ed.Buf.Reload(buf)
	}
	d.ed.Fix()
	d.ed.SetCursor(cur, false)
	d.disk = disk
	h.edited(d)
	d.ed.Refresh()
	h.s.logf("%s reloaded: it changed on disk", d.name())
	return true
}

// save writes a document to its file; false, after telling the user why, when it could not.
func (h *nativeHost) save(d *nativeDoc) bool {
	if d.path == "" {
		h.s.nativeSaveAs(d, nil)
		return false
	}
	if d.ed.Buf.ReadOnly {
		h.s.Notify(notifications.Info, d.name()+" is read-only", "It is a binary file shown as text; nothing is written back.")
		return false
	}
	if disk, ok := stampOf(d.path); ok && !disk.same(d.disk) {
		h.s.askConflict(d) // changed on disk since it was loaded or saved
		return false
	}
	return h.write(d)
}

// write saves a document over its file, whatever the file holds now.
func (h *nativeHost) write(d *nativeDoc) bool {
	if err := d.ed.Buf.Save(d.path); err != nil {
		h.s.Notify(notifications.Error, "Save failed", err.Error())
		return false
	}
	d.disk, _ = stampOf(d.path)
	if d.client != nil {
		_ = d.client.DidSave(d.uri)
	}
	h.title(d)
	h.syncStatus()
	if h.s.gitp.loaded {
		h.s.gitp.refresh()
	}
	return true
}

// saveAs writes a document to a new path, which becomes its file; false, after telling the user
// why, when it could not.
func (h *nativeHost) saveAs(d *nativeDoc, path string) bool {
	if o := h.docFor(path); o != nil && o != d {
		// Two tabs on one file would each save over the other's changes.
		h.s.Notify(notifications.Warning, filepath.Base(path)+" is open in another tab", "Close that tab first, or choose another name.")
		return false
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		h.s.Notify(notifications.Error, "Save As failed", err.Error())
		return false
	}
	if err := d.ed.Buf.Save(path); err != nil {
		h.s.Notify(notifications.Error, "Save As failed", err.Error())
		return false
	}
	if d.client != nil && d.uri != "" {
		_ = d.client.DidClose(d.uri)
		d.client, d.uri = nil, ""
	}
	d.path, d.untitled = path, ""
	d.disk, _ = stampOf(path)
	d.ed.SetPath(path) // the new name may be another language's
	d.lspDiags = nil
	h.showDiagnostics(d, nil)
	h.title(d)
	h.s.addRecent(prefRecentFiles, path)
	h.s.explorer.SetActive(h.s.activeFile())
	h.attach(d)
	h.syncStatus()
	return true
}

// modified lists the documents with unsaved changes.
func (h *nativeHost) modified() []*nativeDoc {
	var out []*nativeDoc
	for _, d := range h.docs {
		if d.ed.Buf.Modified() {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name() < out[j].name() })
	return out
}

// saveAll saves every modified document; false when one could not be (an untitled one is
// given a name first).
func (h *nativeHost) saveAll() bool {
	ok := true
	for _, d := range h.modified() {
		ok = h.save(d) && ok
	}
	return ok
}

// saveFiles saves the modified documents that have a file, before a build or a run: an untitled
// one is no part of it.
func (h *nativeHost) saveFiles() bool {
	ok := true
	for _, d := range h.modified() {
		if d.path != "" {
			ok = h.save(d) && ok
		}
	}
	return ok
}

// saveThen saves docs one after the other, asking for a name for each untitled one, and runs
// then once all are saved. It stops at the first that is not: save said why, or the user
// cancelled.
func (h *nativeHost) saveThen(docs []*nativeDoc, then func()) {
	for i, d := range docs {
		if d.path == "" {
			h.s.nativeSaveAs(d, func() { h.saveThen(docs[i+1:], then) })
			return
		}
		if !h.save(d) {
			return
		}
	}
	then()
}
