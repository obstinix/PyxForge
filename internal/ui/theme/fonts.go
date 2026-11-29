package theme

import (
	_ "embed"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
)

// Fonts are bundled, never fetched (Section 11.3, Section 12). Licenses sit next to the files
// and are listed in docs/design/FONT_LICENSES.md and docs/THIRD_PARTY.md. Phase 9 (owner review
// F11): Inter is the interface's face, Geist SemiBold its display face, JetBrains Mono the
// code's; Settings › Appearance › Fonts picks others, including any TTF dropped into
// PyxForge's fonts folder.

//go:embed fonts/Inter-Regular.ttf
var interRegular []byte

//go:embed fonts/Inter-Medium.ttf
var interMedium []byte

//go:embed fonts/Inter-SemiBold.ttf
var interSemiBold []byte

//go:embed fonts/Inter-Bold.ttf
var interBold []byte

//go:embed fonts/Inter-Italic.ttf
var interItalic []byte

//go:embed fonts/Geist-Regular.ttf
var geistRegular []byte

//go:embed fonts/Geist-Medium.ttf
var geistMedium []byte

//go:embed fonts/Geist-SemiBold.ttf
var geistSemiBold []byte

//go:embed fonts/JetBrainsMono-Regular.ttf
var monoRegular []byte

//go:embed fonts/JetBrainsMono-Bold.ttf
var monoBold []byte

//go:embed fonts/JetBrainsMono-Italic.ttf
var monoItalic []byte

// FontFamily is one typeface: a resource per weight and style. A weight the family lacks
// falls back to the nearest one it has.
type FontFamily struct {
	ID, Name                                string
	Regular, Medium, SemiBold, Bold, Italic fyne.Resource
	Mono                                    bool // listed for the editor and the terminal
	User                                    bool // loaded from the fonts folder
}

func res(name string, data []byte) fyne.Resource { return fyne.NewStaticResource(name, data) }

// The bundled families.
var (
	Inter = &FontFamily{ID: "inter", Name: "Inter",
		Regular: res("Inter-Regular.ttf", interRegular), Medium: res("Inter-Medium.ttf", interMedium),
		SemiBold: res("Inter-SemiBold.ttf", interSemiBold), Bold: res("Inter-Bold.ttf", interBold),
		Italic: res("Inter-Italic.ttf", interItalic)}
	Geist = &FontFamily{ID: "geist", Name: "Geist",
		Regular: res("Geist-Regular.ttf", geistRegular), Medium: res("Geist-Medium.ttf", geistMedium),
		SemiBold: res("Geist-SemiBold.ttf", geistSemiBold)}
	JetBrainsMono = &FontFamily{ID: "jetbrains-mono", Name: "JetBrains Mono", Mono: true,
		Regular: res("JetBrainsMono-Regular.ttf", monoRegular), Bold: res("JetBrainsMono-Bold.ttf", monoBold),
		Italic: res("JetBrainsMono-Italic.ttf", monoItalic)}
)

// Default faces (Phase 9).
const (
	DefaultUIFont   = "inter"
	DefaultCodeFont = "jetbrains-mono"
)

var (
	fontsMu  sync.Mutex
	families = []*FontFamily{Inter, Geist, JetBrainsMono}
)

// Families lists the typefaces for the interface (mono false) or for code (mono true): the
// bundled ones first, then those from the fonts folder.
func Families(mono bool) []*FontFamily {
	fontsMu.Lock()
	defer fontsMu.Unlock()
	var out []*FontFamily
	for _, f := range families {
		if f.Mono == mono || f.User {
			out = append(out, f)
		}
	}
	return out
}

// FamilyByID is a typeface by ID, or nil.
func FamilyByID(id string) *FontFamily {
	fontsMu.Lock()
	defer fontsMu.Unlock()
	for _, f := range families {
		if f.ID == id {
			return f
		}
	}
	return nil
}

// LoadFontDir adds the TTF and OTF files in dir as families, grouped by the name before the
// last "-" ("Iosevka-Bold.ttf" is Iosevka's bold). A family whose name says Mono or Code is
// offered for code; every one is offered for the interface too. It returns the IDs added.
func LoadFontDir(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	byName := map[string]*FontFamily{}
	for _, e := range entries {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if e.IsDir() || (ext != ".ttf" && ext != ".otf") {
			continue
		}
		base := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		family, style := base, "regular"
		if i := strings.LastIndex(base, "-"); i > 0 {
			family, style = base[:i], strings.ToLower(base[i+1:])
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		f := byName[family]
		if f == nil {
			lower := strings.ToLower(family)
			f = &FontFamily{ID: "user:" + lower, Name: family, User: true,
				Mono: strings.Contains(lower, "mono") || strings.Contains(lower, "code")}
			byName[family] = f
		}
		r := res(e.Name(), data)
		switch style {
		case "medium":
			f.Medium = r
		case "semibold", "demibold":
			f.SemiBold = r
		case "bold":
			f.Bold = r
		case "italic", "oblique":
			f.Italic = r
		default:
			if f.Regular == nil || style == "regular" {
				f.Regular = r
			}
		}
	}
	var ids []string
	fontsMu.Lock()
	defer fontsMu.Unlock()
	names := make([]string, 0, len(byName))
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		f := byName[n]
		if f.Regular == nil {
			continue // a family without an upright regular cannot set text
		}
		families = append(families, f)
		ids = append(ids, f.ID)
	}
	if len(ids) > 0 {
		fontsSet = [3]string{} // an ID that was unknown may name one of these now
	}
	return ids
}

// pick is the nearest weight a family has.
func pick(rs ...fyne.Resource) fyne.Resource {
	for _, r := range rs {
		if r != nil {
			return r
		}
	}
	return nil
}

// Font resources in use. Fyne's theme maps text styles to the UI and mono families; the display
// face and the medium and semibold weights are applied per text object through
// canvas.Text.FontSource. SetFonts changes them; the shell then sets the theme again so every
// widget redraws.
var (
	FontUI, FontUIMedium, FontUIStrong, FontUIBold, FontUIItalic fyne.Resource
	FontMono, FontMonoBold, FontMonoItalic                       fyne.Resource
	FontDisplay                                                  fyne.Resource
	termRegular, termBold, termItalic                            fyne.Resource
)

func init() { SetFonts(DefaultUIFont, DefaultCodeFont, DefaultCodeFont) }

// fontsSet are the IDs SetFonts last put in force.
var fontsSet [3]string

// SetFonts chooses the interface's, the editor's and the terminal's typefaces by ID; an
// unknown ID keeps the default. The display face stays Geist SemiBold. Asking for the faces
// already in force changes nothing: a new window does that on every start.
func SetFonts(ui, editor, terminal string) {
	if want := [3]string{ui, editor, terminal}; want == fontsSet {
		return
	} else {
		fontsSet = want
	}
	u := FamilyByID(ui)
	if u == nil {
		u = Inter
	}
	FontUI = u.Regular
	FontUIMedium = pick(u.Medium, u.Regular)
	FontUIStrong = pick(u.SemiBold, u.Bold, u.Medium, u.Regular)
	FontUIBold = pick(u.Bold, u.SemiBold, u.Regular)
	FontUIItalic = pick(u.Italic, u.Regular)
	FontDisplay = Geist.SemiBold
	e := FamilyByID(editor)
	if e == nil {
		e = JetBrainsMono
	}
	FontMono, FontMonoBold, FontMonoItalic = e.Regular, pick(e.Bold, e.SemiBold, e.Regular), pick(e.Italic, e.Regular)
	t := FamilyByID(terminal)
	if t == nil {
		t = e
	}
	termRegular, termBold, termItalic = t.Regular, pick(t.Bold, t.SemiBold, t.Regular), pick(t.Italic, t.Regular)
}

// TerminalFont is the terminal's typeface for a cell's style.
func TerminalFont(bold, italic bool) fyne.Resource {
	switch {
	case bold:
		return termBold
	case italic:
		return termItalic
	}
	return termRegular
}
