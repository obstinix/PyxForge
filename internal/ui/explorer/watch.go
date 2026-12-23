package explorer

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2/widget"
	"github.com/fsnotify/fsnotify"
	"github.com/obstinix/PyxForge/internal/workspace"
)

// watcher follows the folders the tree has listed and refreshes them when they change on disk
// (a build writing build/, Git switching branches), a moment after the changes settle.
type watcher struct {
	fs       *fsnotify.Watcher
	dispatch func(func())

	mu    sync.Mutex
	dirty map[string]bool // folder IDs to list again
	files map[string]bool // paths that changed, for OnFilesChanged
	timer *time.Timer
}

const settle = 150 * time.Millisecond

// Watch starts following changes on disk. dispatch runs the refresh on the UI thread. Without
// Watch the tree changes only on Reload.
func (e *Explorer) Watch(dispatch func(func())) error {
	if e.Root == "" {
		return nil
	}
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	w := &watcher{fs: fw, dispatch: dispatch, dirty: map[string]bool{}, files: map[string]bool{}}
	e.watch = w
	for id := range e.children {
		e.follow(id)
	}
	go func() {
		for {
			select {
			case ev, ok := <-fw.Events:
				if !ok {
					return
				}
				e.changed(w, ev.Name)
			case err, ok := <-fw.Errors:
				if !ok {
					return
				}
				if errors.Is(err, fsnotify.ErrEventOverflow) { // some changes went unreported: any folder may be out of date
					dispatch(func() {
						if e.watch == w {
							for id := range e.children {
								e.forget(id)
							}
							e.tree.Refresh()
						}
					})
				} else if e.OnErr != nil {
					dispatch(func() { e.OnErr(fmt.Errorf("watching files: %w", err)) })
				}
			}
		}
	}()
	return nil
}

// Close stops watching.
func (e *Explorer) Close() {
	if e.watch != nil {
		_ = e.watch.fs.Close()
		e.watch = nil
	}
}

// follow watches a listed folder.
func (e *Explorer) follow(id string) {
	if e.watch != nil {
		_ = e.watch.fs.Add(e.abs(id))
	}
}

func (e *Explorer) abs(id string) string { return filepath.Join(e.Root, filepath.FromSlash(id)) }

// changed marks the folder holding path for listing again. It runs on the watcher's goroutine.
func (e *Explorer) changed(w *watcher, path string) {
	rel, err := filepath.Rel(e.Root, filepath.Dir(path))
	if err != nil || strings.HasPrefix(rel, "..") {
		return
	}
	id := filepath.ToSlash(rel)
	if id == "." {
		id = ""
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.dirty[id] = true
	w.files[path] = true
	if w.timer == nil {
		w.timer = time.AfterFunc(settle, func() { w.dispatch(func() { e.refreshDirty(w) }) })
	}
}

// refreshDirty lists changed folders again, on the UI thread.
func (e *Explorer) refreshDirty(w *watcher) {
	if e.watch != w {
		return // closed since
	}
	w.mu.Lock()
	ids, files := w.dirty, w.files
	w.dirty, w.files, w.timer = map[string]bool{}, map[string]bool{}, nil
	w.mu.Unlock()
	for id := range ids {
		e.forget(id)
	}
	e.tree.Refresh()
	if e.OnFilesChanged != nil && len(files) > 0 {
		e.OnFilesChanged(slices.Sorted(maps.Keys(files)))
	}
}

// forget marks a folder's listing as out of date: the tree lists it again when it draws,
// showing the old rows until the new ones arrive.
func (e *Explorer) forget(id string) {
	if _, ok := e.children[id]; ok {
		e.stale[id] = true
	}
}

// Expanded lists the open folders, for saving the layout.
func (e *Explorer) Expanded() []string {
	var out []string
	for id, dir := range e.isDir {
		if dir && id != "" && e.tree.IsBranchOpen(id) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// Expand opens folders, parents first, skipping any that no longer exist.
func (e *Explorer) Expand(ids []string) {
	if e.Root == "" {
		return
	}
	ids = slices.Clone(ids)
	slices.SortFunc(ids, func(a, b string) int { return strings.Count(a, "/") - strings.Count(b, "/") })
	for _, id := range ids {
		if fi, err := os.Stat(e.abs(id)); err != nil || !fi.IsDir() {
			continue
		}
		e.listNow(parentID(id)) // learn that id is a folder
		e.tree.OpenBranch(id)
	}
}

func parentID(id string) string {
	if i := strings.LastIndex(id, "/"); i >= 0 {
		return id[:i]
	}
	return ""
}

// Reveal opens the folders above path, scrolls to it and highlights it, without opening it.
func (e *Explorer) Reveal(path string) bool {
	if e.Root == "" {
		return false
	}
	rel, err := filepath.Rel(e.Root, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return false
	}
	id := filepath.ToSlash(rel)
	var parts []string
	for p := parentID(id); p != ""; p = parentID(p) {
		parts = append(parts, p)
	}
	slices.Reverse(parts)
	e.listNow("")
	for _, p := range parts {
		e.listNow(p)
		e.tree.OpenBranch(p)
	}
	if !slices.Contains(e.listNow(parentID(id)), widget.TreeNodeID(id)) {
		return false
	}
	if slices.Index(e.children[parentID(id)], id) >= e.limit() {
		e.showAll[parentID(id)] = true // past the "Show all" row: list them all
	}
	e.SetActive(path)
	e.tree.ScrollTo(id)
	return true
}

// Create makes a file, or a folder with dir, at rel (slash-separated, relative to Root),
// creating missing parent folders. It refuses names that leave Root or already exist, and
// returns the absolute path.
func (e *Explorer) Create(rel string, dir bool) (string, error) {
	if e.Root == "" {
		return "", errors.New("open a folder first")
	}
	rel = strings.Trim(filepath.ToSlash(strings.TrimSpace(rel)), "/")
	if rel == "" {
		return "", errors.New("enter a name")
	}
	p := filepath.Join(e.Root, filepath.FromSlash(rel))
	if !workspace.Within(e.Root, p) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("%s is outside the workspace", rel)
	}
	if _, err := os.Lstat(p); err == nil {
		return "", fmt.Errorf("%s already exists", rel)
	}
	if !workspace.Contains(e.Root, p) {
		return "", fmt.Errorf("%s is inside a folder that links outside the workspace", rel)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", err
	}
	var err error
	if dir {
		err = os.Mkdir(p, 0o755)
	} else {
		var f *os.File
		if f, err = os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644); err == nil {
			err = f.Close()
		}
	}
	if err != nil {
		return "", err
	}
	// List the changed folders again now rather than waiting for the watcher.
	for id := parentID(rel); ; id = parentID(id) {
		e.forget(id)
		if id == "" {
			break
		}
	}
	e.tree.Refresh()
	return p, nil
}

// Rename gives the file or folder at path (absolute, inside Root) the name name, in the same
// folder, and returns its new path. It refuses a name with a path separator, one Windows cannot
// hold, or one already taken.
func (e *Explorer) Rename(path, name string) (string, error) {
	if e.Root == "" {
		return "", errors.New("open a folder first")
	}
	name = strings.TrimSpace(name)
	switch {
	case name == "" || name == "." || name == "..":
		return "", errors.New("enter a name")
	case strings.ContainsAny(name, `/\:*?"<>|`):
		return "", errors.New(`a name cannot hold / \ : * ? " < > |`)
	case !workspace.Within(e.Root, path) || filepath.Clean(path) == filepath.Clean(e.Root):
		return "", fmt.Errorf("%s is not in the workspace", path)
	}
	to := filepath.Join(filepath.Dir(path), name)
	if filepath.Base(path) == name {
		return path, nil
	}
	// A change of letter case alone finds the file itself on Windows, which is no clash.
	if dst, err := os.Lstat(to); err == nil {
		if src, err := os.Lstat(path); err != nil || !os.SameFile(src, dst) {
			return "", fmt.Errorf("%s already exists", name)
		}
	}
	if err := e.Relocate(path, func() error { return os.Rename(path, to) }); err != nil {
		return "", err
	}
	return to, nil
}

// Relocate runs move, which takes path away from where it is, with nothing under path watched:
// Windows does not move a folder while a folder in it is open, as each watched one is. Then it
// lists the tree again.
func (e *Explorer) Relocate(path string, move func() error) error {
	released := false
	if e.watch != nil {
		for _, p := range e.watch.fs.WatchList() {
			if p == path || workspace.Within(path, p) {
				released = e.watch.fs.Remove(p) == nil || released
			}
		}
	}
	err := move()
	for end := time.Now().Add(time.Second); err != nil && released && errors.Is(err, os.ErrPermission) && time.Now().Before(end); {
		time.Sleep(20 * time.Millisecond) // the watch is closed on a thread of its own
		err = move()
	}
	e.Reload() // which watches again what it lists
	return err
}

// Move puts path (a file or a folder in the workspace) into the folder dir, keeping its name,
// and returns where it went. It refuses a move out of the workspace, into itself, or onto a
// name that is taken.
func (e *Explorer) Move(path, dir string) (string, error) {
	if e.Root == "" {
		return "", errors.New("open a folder first")
	}
	path, dir = filepath.Clean(path), filepath.Clean(dir)
	to := filepath.Join(dir, filepath.Base(path))
	switch {
	case !workspace.Within(e.Root, path) || path == filepath.Clean(e.Root):
		return "", fmt.Errorf("%s is not in the workspace", path)
	case !workspace.Within(e.Root, dir) && dir != filepath.Clean(e.Root):
		return "", fmt.Errorf("%s is not in the workspace", dir)
	case dir == path || workspace.Within(path, dir):
		return "", fmt.Errorf("a folder cannot go into itself")
	case filepath.Dir(path) == dir:
		return path, nil // already there
	}
	if _, err := os.Lstat(to); err == nil {
		return "", fmt.Errorf("%s already has a %s", filepath.Base(dir), filepath.Base(path))
	}
	if err := e.Relocate(path, func() error { return os.Rename(path, to) }); err != nil {
		return "", err
	}
	return to, nil
}

// CollapseAll closes every open folder.
func (e *Explorer) CollapseAll() { e.tree.CloseAllBranches() }
