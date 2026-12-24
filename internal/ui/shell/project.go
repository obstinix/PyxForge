package shell

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/obstinix/PyxForge/internal/ui/kit"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/git"
	"github.com/obstinix/PyxForge/internal/templates"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
)

// A new project is a new, explicitly named folder, empty or made from a preset with a
// pyxforge.toml that builds. Never merge into or overwrite an existing folder.
func projectDestination(parent, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\:<>"|?*`) || strings.HasSuffix(name, ".") || reservedWindowsName(name) {
		return "", errors.New("enter a project name without path separators, reserved filename characters, or reserved Windows device names")
	}
	if !filepath.IsAbs(parent) {
		return "", errors.New("select a destination directory")
	}
	info, err := os.Stat(parent)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("the destination must be a directory")
	}
	return filepath.Join(parent, name), nil
}

func reservedWindowsName(name string) bool {
	base := strings.TrimRight(strings.SplitN(name, ".", 2)[0], " .")
	if strings.EqualFold(base, "CON") || strings.EqualFold(base, "PRN") ||
		strings.EqualFold(base, "AUX") || strings.EqualFold(base, "NUL") {
		return true
	}
	for _, prefix := range []string{"COM", "LPT"} {
		for _, suffix := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "¹", "²", "³"} {
			if strings.EqualFold(base, prefix+suffix) {
				return true
			}
		}
	}
	return false
}

// createProject makes the project folder from a preset.
func createProject(parent, name string, p templates.Preset) (string, error) {
	path, err := projectDestination(parent, name)
	if err != nil {
		return "", err
	}
	if err := templates.Create(path, strings.TrimSpace(name), p); err != nil {
		return "", err
	}
	return path, nil
}

func (s *Shell) newProject() {
	s.projectDialog(false)
}

func (s *Shell) cloneRepository() {
	if s.cloneStop != nil {
		s.Notify(notifications.Info, "Clone in progress", "Wait for the current clone to finish.")
		return
	}
	s.projectDialog(true)
}

func (s *Shell) projectDialog(clone bool) {
	name, parent, remote := s.newDialogEntry(), s.newDialogEntry(), s.newDialogEntry()
	name.SetPlaceHolder("Project name")
	parent.SetPlaceHolder("Select a destination directory")
	remote.SetPlaceHolder("Repository URL or local repository path")
	browse := kit.NewButton("Browse…", func() { s.pickFolder("Select Destination", parent.SetText) })
	items := []*widget.FormItem{widget.NewFormItem("Name", name), widget.NewFormItem("Destination", container.NewBorder(nil, nil, nil, browse, parent))}
	title, verb := "New Project", "Create"
	var names []string
	var preset *kit.Dropdown
	if clone {
		title, verb = "Clone Git Repository", "Clone"
		items = append([]*widget.FormItem{widget.NewFormItem("Repository", remote)}, items...)
	} else {
		for _, p := range templates.Presets {
			names = append(names, p.Name)
		}
		about := widget.NewLabel(templates.Presets[0].Description)
		about.Wrapping = fyne.TextWrapWord
		preset = kit.NewDropdown(names, names[0], func(n string) {
			for _, p := range templates.Presets {
				if p.Name == n {
					about.SetText(p.Description)
				}
			}
		})
		preset.Label = "Template"
		items = append(items, widget.NewFormItem("Template", preset), widget.NewFormItem("", about))
	}
	name.Validator = func(v string) error { _, err := projectDestination(parent.Text, v); return err }
	parent.OnChanged = func(string) { _ = name.Validate() }
	if clone {
		remote.Validator = func(v string) error {
			if strings.TrimSpace(v) == "" {
				return errors.New("enter a repository")
			}
			return nil
		}
	}
	d := escForm(title, verb, "Cancel", items, func(ok bool) {
		if !ok {
			return
		}
		if clone {
			dest, err := projectDestination(parent.Text, name.Text)
			if err != nil {
				s.Notify(notifications.Error, title, err.Error())
				return
			}
			s.cloneAt(remote.Text, dest)
			return
		}
		path, err := createProject(parent.Text, name.Text, templates.Presets[slices.Index(names, preset.Selected)])
		if err == nil && s.opts.Trust != nil {
			// PyxForge wrote every file in it, from its own templates: nothing to ask about.
			if terr := s.opts.Trust.Trust(path); terr != nil {
				s.logf("New project %s not marked trusted: %v", path, terr)
			}
		}
		if err != nil {
			s.Notify(notifications.Error, "Could not create project", err.Error())
			return
		}
		s.openFolderAt(path)
	}, s.win)
	d.Resize(fyne.NewSize(560, d.MinSize().Height))
	s.submitForm(d, name, parent, remote)
	s.lastDialog = d
}

func (s *Shell) cloneAt(remote, dest string) {
	if s.cloneStop != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), git.CloneTimeout)
	s.cloneStop = cancel
	progress := widget.NewLabel("Preparing clone…")
	progress.Wrapping = fyne.TextWrapWord
	cancelButton := kit.NewButton("Cancel", nil)
	cancelButton.OnTapped = func() {
		cancel()
		progress.SetText("Cancelling clone…")
		cancelButton.Allow(false, "The clone is being cancelled")
	}
	d := newPyxDialog("Cloning repository", progress, s.win)
	d.SetButtons([]fyne.CanvasObject{cancelButton})
	d.SetCloseable(false) // the clone runs to its end or its error
	d.Resize(fyne.NewSize(480, 150))
	s.cloneDialog = d
	s.presentWithClosed(d, nil, func() {
		cancel()
		if s.cloneDialog == d {
			s.cloneDialog = nil
		}
	})
	s.lastDialog = d
	go func() {
		_, err := git.Clone(ctx, strings.TrimSpace(remote), dest, func(line string) {
			s.dispatch(func() {
				if s.cloneDialog == d {
					progress.SetText(line)
				}
			})
		})
		s.dispatch(func() {
			s.cloneStop = nil
			if s.cloneDialog == d {
				d.Hide()
			}
			if err != nil {
				if errors.Is(ctx.Err(), context.Canceled) {
					s.Notify(notifications.Info, "Clone cancelled", "The partial destination folder was removed.")
					return
				}
				if errors.Is(ctx.Err(), context.DeadlineExceeded) {
					s.Notify(notifications.Error, "Clone timed out", err.Error())
					return
				}
				if !s.offerMissing(err, "Cloning a repository") {
					s.Notify(notifications.Error, "Clone failed", err.Error())
				}
				return
			}
			s.choose("Repository cloned", dest, choice{label: "Open Folder", primary: true, run: func() { s.openFolderAt(dest) }})
		})
	}()
}
