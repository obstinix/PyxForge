package shell

import (
	"fmt"
	"path"
	"path/filepath"

	"github.com/obstinix/PyxForge/internal/crash"
	"github.com/obstinix/PyxForge/internal/ui/commandpalette"
	"github.com/obstinix/PyxForge/internal/ui/explorer"
	"github.com/obstinix/PyxForge/internal/ui/icons"
)

// ShowCommands opens the command palette over every registered command.
func (s *Shell) ShowCommands() {
	items := commandpalette.FromCommands(s.cmds.All())
	for i, c := range s.cmds.All() {
		items[i].Why = s.whyNot(c.ID).title
	}
	s.palette.Show("Run a command", items)
}

// QuickOpen opens the palette over the workspace's files.
// The files are listed on a worker (the walk ran on the UI thread, which in a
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

// Palette exposes the command palette, for tests and renders.
func (s *Shell) Palette() *commandpalette.Palette { return s.palette }
