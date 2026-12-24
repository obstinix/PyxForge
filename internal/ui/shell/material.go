package shell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"

	"github.com/obstinix/PyxForge/internal/ui/ambience"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Settings › Appearance › Material chooses what the panes and floating surfaces are made of:
// Liquid Glass, the default, or Flat.
const (
	prefMaterial  = "appearance.material"  // "flat" or "glass"
	prefGlassBlur = "appearance.glassBlur" // blur strength: 0 Subtle, 1 Normal, 2 Strong
)

const (
	materialFlat  = "Flat"
	materialGlass = "Liquid Glass"
)

// blurRadii are the blur strengths, Subtle to Strong.
var blurRadii = []float32{theme.BlurSubtle, theme.BlurNormal, theme.BlurStrong}

var blurNames = []string{"Subtle", "Normal", "Strong"}

// glassBlurStep is the saved blur strength, 0…2.
func glassBlurStep(p fyne.Preferences) int {
	return min(max(p.IntWithFallback(prefGlassBlur, 1), 0), len(blurRadii)-1)
}

// loadMaterial gives the theme the material in the user's preferences.
// Glass is the default: a preference with no material set gets Glass; an
// explicit Flat is kept.
func loadMaterial(p fyne.Preferences) {
	m := theme.Glass
	if p.String(prefMaterial) == "flat" {
		m = theme.Flat
	}
	theme.SetMaterial(m, blurRadii[glassBlurStep(p)])
	loadGlassLook(p)
}

// setMaterial saves a material and blur strength and redraws everything that floats.
func (s *Shell) setMaterial(glass bool, step int) {
	p := s.app.Preferences()
	v := "flat"
	if glass {
		v = "glass"
	}
	p.SetString(prefMaterial, v)
	p.SetInt(prefGlassBlur, step)
	loadMaterial(p)
	s.content.Refresh()
	for _, o := range s.win.Canvas().Overlays().List() {
		o.Refresh()
	}
	s.appearanceChanged()
	s.logf("Appearance: material %s, blur %s", v, blurNames[step])
}

// materialRows are Appearance's Material, Blur strength and preview rows.
func (m *settingsModal) materialRows(p *settingsPage) []*kit.SettingRow {
	s := m.s
	pr := s.app.Preferences()
	glass := theme.GlassOn()
	step := glassBlurStep(pr)
	var follow func()
	material := kit.NewDropdown([]string{materialFlat, materialGlass}, map[bool]string{false: materialFlat, true: materialGlass}[glass],
		func(v string) {
			s.setMaterial(v == materialGlass, glassBlurStep(pr))
			follow()
		})
	material.Label = "Material"
	blur := kit.NewSlider("Blur strength", 0, 2, 1, float64(step), func(v float64) {
		s.setMaterial(theme.GlassOn(), int(v))
	})
	blur.Format = func(v float64) string { return blurNames[int(v)] }
	tint := kit.NewSlider("Glass intensity", float64(theme.GlassIntensityMin), float64(theme.GlassIntensityMax), 0.01,
		float64(theme.GlassIntensity()), func(v float64) {
			pr.SetFloat(prefGlassTint, v)
			s.applyGlassLook()
		})
	edge := kit.NewSlider("Highlight", 0, 1, 0.05, float64(theme.GlassHighlight()), func(v float64) {
		pr.SetFloat(prefGlassEdge, v)
		s.applyGlassLook()
	})
	for _, sl := range []*kit.Slider{blur, tint, edge} {
		sl.Bare = true
	}
	names := []string{}
	for _, a := range ambience.Presets {
		names = append(names, a.Name)
	}
	custom := "Custom image"
	names = append(names, custom)
	current := ambience.ByID(pr.StringWithFallback(prefAmbience, ambience.Default)).Name
	if pr.String(prefAmbienceImage) != "" {
		current = custom
	}
	amb := kit.NewDropdown(names, current, func(v string) {
		if v == custom {
			s.chooseAmbienceImage()
			return
		}
		for _, a := range ambience.Presets {
			if a.Name == v {
				pr.SetString(prefAmbience, a.ID)
			}
		}
		pr.SetString(prefAmbienceImage, "")
		s.backdrop.redraw()
	})
	amb.Label = "Ambience"
	drift := kit.NewSwitch(pr.Bool(prefAmbienceDrift), func(on bool) {
		pr.SetBool(prefAmbienceDrift, on)
		s.backdrop.setDrift(on)
	})
	drift.Label = "Drift"
	lowPoly := kit.NewSwitch(pr.Bool(prefLowPoly), func(on bool) {
		s.SetLowPoly(on)
		follow()
		s.logf("Appearance: low-poly background %s", map[bool]string{true: "on", false: "off"}[on])
	})
	lowPoly.Label = "Low-poly background"
	wall := kit.NewSwitch(pr.BoolWithFallback(prefWallpaper, true), func(on bool) {
		pr.SetBool(prefWallpaper, on)
		s.backdrop.redraw()
	})
	wall.Label = "Wallpaper behind glass"
	// What the glass is made of shows only on glass, and Ambience and Drift are the low-poly
	// background's own settings.
	follow = func() {
		glass, facets := theme.GlassOn(), pr.Bool(prefLowPoly)
		const needsGlass = "Choose Liquid Glass as the material first"
		blur.Allow(glass, needsGlass)
		tint.Allow(glass, needsGlass)
		edge.Allow(glass, needsGlass)
		wall.Allow(glass, needsGlass)
		lowPoly.Allow(glass, needsGlass)
		why := needsGlass
		if glass {
			why = "Turn on the low-poly background first"
		}
		amb.Allow(glass && facets, why)
		drift.Allow(glass && facets, why)
	}
	follow()
	return []*kit.SettingRow{
		m.row(p, prefMaterial, "Material", "Liquid Glass, the default, makes the sidebars, dock, header, tab rows and editor glass, and blurs what is behind floating surfaces; code, the terminal, lists and descriptions keep a near-solid plate. Flat makes everything opaque.",
			material, "glass", "liquid", "blur", "translucent", "flat"),
		m.row(p, prefGlassBlur, "Blur strength", "How much the glass blurs what is behind it.", blur, "glass", "blur"),
		m.row(p, prefGlassTint, "Glass intensity", "How much of each pane's own colour covers the backdrop: more is calmer.", tint, "glass", "opacity", "tint"),
		m.row(p, prefGlassEdge, "Highlight", "The fine light and shade on the edges of each glass pane.", edge, "glass", "edge", "border"),
		m.row(p, prefWallpaper, "Wallpaper behind glass", "The glass panels show your desktop through them as frosted glass: the picture's light and dark only, blurred, never its colours, so the theme stays as it is. Text keeps its contrast whatever the picture. Off, or with no picture set, the glass is over the theme's own colour.",
			wall, "wallpaper", "desktop", "mica", "background", "glass", "transparency"),
		m.row(p, prefLowPoly, "Low-poly background", "A decorative background of soft low-poly facets behind the glass, in the theme's own colour, lighter and darker. It takes the place of the wallpaper. Off by default; it needs Liquid Glass to show.",
			lowPoly, "low poly", "background", "backdrop", "geometric", "decorative", "wallpaper"),
		m.row(p, prefAmbience, "Ambience", "What the low-poly background draws: its facets, nothing, or a picture of your own, shown in light and dark only and blurred the same way.",
			amb, "background", "backdrop", "facets", "image"),
		m.row(p, prefAmbienceDrift, "Drift", "The backdrop's facets move very slowly, at most ten times a second, never while PyxForge is in the background or with “Reduce motion” on. Off by default.",
			drift, "animation", "motion"),
		kit.NewSettingRow("Preview", "Glass over a sample of code, as the current setting draws it.", newMaterialPreview(s)),
	}
}

// newMaterialPreview is a card of sample code with a small floating surface over it, drawn in
// the current material.
func newMaterialPreview(s *Shell) fyne.CanvasObject {
	t := theme.Current()
	code := []struct {
		text string
		c    color.NRGBA
	}{
		{"; print a greeting over the serial port", t.Syntax.Comment},
		{"start:  mov si, greeting", t.Syntax.Keyword},
		{"        call serial_puts", t.Syntax.Function},
		{"        jmp $", t.Syntax.Keyword},
		{"greeting: db \"PyxForge\", 13, 10, 0", t.Syntax.String},
		{"times 510-($-$$) db 0", t.Syntax.Number},
		{"dw 0xaa55", t.Syntax.Constant},
	}
	lines := container.New(layout.NewCustomPaddedVBoxLayout(theme.Space1 / 2))
	for _, l := range code {
		tx := canvas.NewText(l.text, l.c)
		tx.TextStyle.Monospace = true
		tx.TextSize = theme.TextSmall
		lines.Add(tx)
	}
	card := kit.NewGlassFloat(container.NewVBox(
		kit.NewText("Go to file", kit.Strong, kit.Primary),
		kit.NewPlate(container.NewPadded(kit.NewText("boot.asm  ·  src", kit.Body, kit.Secondary))),
	))
	card.Padding = theme.Space3
	floating := container.New(&previewLayout{}, card)
	bg := kit.NewSurface(kit.Base, nil)
	frame := canvas.NewRectangle(color.Transparent)
	frame.StrokeColor, frame.StrokeWidth, frame.CornerRadius = t.Border.Hairline, 1, theme.RadiusPanel
	preview := container.NewStack(bg, container.New(layout.NewCustomPaddedLayout(theme.Space2, theme.Space2, theme.Space3, theme.Space3), lines), floating, frame)
	s.onAppearance(func() {
		card.Refresh()
		bg.Refresh()
	})
	return container.NewGridWrap(fyne.NewSize(420, 150), preview)
}

// previewLayout floats the preview's card over the middle of the sample code, so the code
// shows through the glass.
type previewLayout struct{}

func (previewLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	c := objs[0]
	ms := c.MinSize()
	w := max(ms.Width, 200)
	c.Resize(fyne.NewSize(w, ms.Height))
	c.Move(fyne.NewPos(s.Width*0.3, (s.Height-ms.Height)/2))
}

func (previewLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

// SetMaterial chooses Flat or Liquid Glass and the blur strength (0 Subtle, 1 Normal, 2
// Strong), as Settings › Appearance does.
func (s *Shell) SetMaterial(glass bool, step int) {
	s.setMaterial(glass, min(max(step, 0), len(blurRadii)-1))
}

// applyGlassLook puts the saved glass intensity and highlight in force and redraws the panes.
func (s *Shell) applyGlassLook() {
	loadGlassLook(s.app.Preferences())
	s.content.Refresh()
	s.appearanceChanged()
}

// chooseAmbienceImage asks for a picture to use as the backdrop.
func (s *Shell) chooseAmbienceImage() {
	d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil || r == nil {
			return
		}
		r.Close()
		s.app.Preferences().SetString(prefAmbienceImage, r.URI().Path())
		s.backdrop.redraw()
	}, s.win)
	d.SetFilter(storage.NewExtensionFileFilter([]string{".png", ".jpg", ".jpeg"}))
	d.Show()
}
