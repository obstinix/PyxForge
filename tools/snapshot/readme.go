package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/obstinix/PyxForge/examples"
	"github.com/obstinix/PyxForge/internal/ui/graphview"
	"github.com/obstinix/PyxForge/internal/ui/shell"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The README's pictures: PyxForge as a new installation shows it, in Pyxis on Liquid Glass, with a real
// machine in QEMU and a real program under GDB (both, gcc and nasm are needed). The glass has a stand-in
// for a desktop picture behind it, never the machine's own.
func readmeScenarios(projects []string) []scenario {
	pyxis := theme.Selection{PaletteID: theme.Pyxis.ID, AccentID: theme.ThemeAccent.ID}
	size := fyne.NewSize(1440, 900)
	settle := func(s *shell.Shell) { // what was asked for arrives, and is drawn
		for range 20 {
			time.Sleep(20 * time.Millisecond)
			waitIdle(s)
		}
	}
	scene := func(name string, setup func(s *shell.Shell, root string)) scenario {
		return scenario{"readme-" + name, pyxis, size, func(s *shell.Shell, root string) {
			shell.WallpaperPath = standInWallpaper
			s.RefreshWallpaper()
			setup(s, root)
		}}
	}
	boot := projects[1]
	scenarioRoots["readme-welcome"] = ""
	scenarioRoots["readme-workbench"], scenarioRoots["readme-terminal"] = boot, boot
	scenarioRoots["readme-debugger"] = debugDemo()
	return []scenario{
		scene("welcome", func(s *shell.Shell, _ string) {
			s.App().Preferences().SetStringList("recent.folders", projects)
			s.Commands().Run("help.welcome")
		}),
		// The boot sector stopped at a breakpoint in the middle of its message: the serial port has the
		// letters so far.
		scene("workbench", func(s *shell.Shell, root string) {
			s.OpenFile(filepath.Join(root, "boot.asm"))
			waitIdle(s)
			s.FocusEditor()
			for range 23 { // to line 24, the end of the loop that prints a letter
				s.Window().Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
			}
			s.Commands().Run("debug.toggleBreakpoint")
			s.Commands().Run("run.debug")
			settle(s)
			for range 8 {
				s.Commands().Run("debug.continue")
				settle(s)
			}
			s.ShowSerial()
			settle(s)
		}),
		scene("terminal", func(s *shell.Shell, root string) {
			s.OpenFile(filepath.Join(root, "boot.asm"))
			s.ShowTerminalDemo(true)
			settle(s)
		}),
		scene("debugger", func(s *shell.Shell, root string) {
			s.OpenFile(filepath.Join(root, "shapes.c"))
			waitIdle(s)
			s.Commands().Run("run.debugFile")
			until(s.DebugPaused)
			for _, id := range []string{"debug.nextInstruction", "debug.stepInstruction", "debug.nextInstruction", "debug.nextInstruction", "debug.nextInstruction"} {
				s.Commands().Run(id)
				until(s.DebugPaused)
			}
			for _, path := range []string{"/s", "/s/at"} {
				s.OpenVariable(path)
				drain()
			}
		}),
		scene("graph", func(s *shell.Shell, _ string) {
			s.Commands().Run("view.graph")
			until(func() bool { v, _ := s.GraphView(); return v != nil && v.Graph() != nil })
			v, c := s.GraphView()
			v.Synchronous = true
			gs := v.Settings()
			gs.Scheme = graphview.SchemeSpectrum
			v.SetSettings(gs)
			c.Rebuild()
			v.Settle(1500)
			v.Fit()
		}),
	}
}

// readmePictures writes them, the sheet of every theme and the moving logo into the folders screenshots and
// branding of assets.
func readmePictures(assets, scratch, root, only string, scenarios []scenario) error {
	to, branding := filepath.Join(assets, "screenshots"), filepath.Join(assets, "branding")
	for _, dir := range []string{to, branding} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	for _, name := range []string{"boot.asm", "pyxforge.toml"} { // the example, as the Welcome page makes it
		b, err := examples.BootSector.ReadFile("boot-sector/" + name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(scenarioRoots["readme-workbench"], name), b, 0o644); err != nil {
			return err
		}
	}
	for _, sc := range scenarios {
		name, ok := strings.CutPrefix(sc.name, "readme-")
		if !ok || !strings.Contains(name, only) {
			continue
		}
		p := filepath.Join(to, name+".png")
		if err := render(p, root, sc, 1); err != nil {
			return fmt.Errorf("%s: %w", sc.name, err)
		}
		fmt.Println(p)
	}
	if strings.Contains("logo", only) {
		if err := logoGIF(filepath.Join(branding, "pyxforge-logo.gif")); err != nil {
			return err
		}
	}
	if !strings.Contains("themes", only) {
		return nil
	}
	return themeSheet(filepath.Join(to, "themes.png"), scratch, root, scenarios)
}

// themeSheet is a small picture of the workbench in every theme, with its name.
func themeSheet(to, scratch, root string, scenarios []scenario) error {
	const columns, wide, high, gap, label = 4, 440, 275, 16, 38
	rows := (len(theme.Palettes) + columns - 1) / columns
	t := theme.Resolve(theme.Pyxis, theme.ThemeAccent)
	sheet := image.NewNRGBA(image.Rect(0, 0, gap+columns*(wide+gap), gap+rows*(high+label)))
	draw.Draw(sheet, sheet.Rect, image.NewUniform(t.Surface.Raised), image.Point{}, draw.Src)
	f, err := opentype.Parse(theme.Inter.Medium.Content())
	if err != nil {
		return err
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 15, DPI: 72})
	if err != nil {
		return err
	}
	for i, p := range theme.Palettes {
		at := slices.IndexFunc(scenarios, func(sc scenario) bool { return sc.name == "theme-"+p.ID+"-1440" })
		file := filepath.Join(scratch, scenarios[at].name+".png")
		if err := render(file, root, scenarios[at], 1); err != nil {
			return fmt.Errorf("%s: %w", scenarios[at].name, err)
		}
		r, err := os.Open(file)
		if err != nil {
			return err
		}
		img, err := png.Decode(r)
		r.Close()
		if err != nil {
			return err
		}
		x, y := gap+i%columns*(wide+gap), gap+i/columns*(high+label)
		draw.CatmullRom.Scale(sheet, image.Rect(x, y, x+wide, y+high), img, img.Bounds(), draw.Src, nil)
		d := font.Drawer{Dst: sheet, Src: image.NewUniform(color.NRGBA(t.Text.Primary)), Face: face, Dot: fixed.P(x, y+high+22)}
		d.DrawString(p.Name)
	}
	w, err := os.Create(to)
	if err != nil {
		return err
	}
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(w, sheet); err != nil {
		w.Close()
		return err
	}
	fmt.Println(to)
	return w.Close()
}
