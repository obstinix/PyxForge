package asciiart

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/ui/ambience"
	"github.com/obstinix/PyxForge/internal/ui/brand"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// TestPicture: the grid is as small as it has to be, and the compass is where it is said to be:
// its rose is brighter than the sky.
func TestPicture(t *testing.T) {
	if n := len(compassPNG); n > 60<<10 {
		t.Errorf("the grid is %d bytes", n)
	}
	p := compass()
	if float64(p.w)/float64(p.h) != pictureW/pictureH {
		t.Errorf("the grid is %d by %d, not in the picture's proportion", p.w, p.h)
	}
	w, h := float64(p.w), float64(p.h)
	rose := p.light((middleX-0.05)*w, (middleY-0.08)*h, (middleX+0.05)*w, (middleY+0.08)*h)
	if sky := p.light(0.02*w, 0.02*h, 0.12*w, 0.2*h); rose < 0.3 || sky > 0.09 {
		t.Errorf("the rose has the light %.2f, the sky %.2f", rose, sky)
	}
	if v := p.light(-20, -20, -10, -10); v != 0 {
		t.Errorf("beyond the picture there is light: %.2f", v)
	}
}

// TestCharactersHaveTheShapeOfTheLight: a cell that is lit in one place takes a character with its
// ink there; an even one takes a denser character the brighter it is; the night stays empty.
func TestCharactersHaveTheShapeOfTheLight(t *testing.T) {
	is := func(c six) byte { i, _ := choose(c, 0.5); return all[i] }
	for name, c := range map[string]struct {
		in   six
		want string
	}{
		"dark":           {six{}, " "},
		"night":          {six{0.05, 0.05, 0.05, 0.05, 0.05, 0.05}, " "},
		"the foot":       {six{0, 0, 0.9, 0, 0, 0.9}, "_."},
		"the top":        {six{0.9, 0, 0, 0.9, 0, 0}, "\"'^`T7"},
		"rising":         {six{0, 0.4, 0.9, 0.9, 0.4, 0}, "/"},
		"falling":        {six{0.9, 0.4, 0, 0, 0.4, 0.9}, "\\"},
		"evenly bright":  {six{1, 1, 1, 1, 1, 1}, "@#%&"},
		"evenly dim":     {six{0.2, 0.2, 0.2, 0.2, 0.2, 0.2}, ".:-~"},
		"the left side":  {six{0.9, 0.9, 0.9, 0, 0, 0}, "[({<}"},
		"the right side": {six{0, 0, 0, 0.9, 0.9, 0.9}, "])}>J"},
	} {
		if got := is(c.in); !bytes.ContainsRune([]byte(c.want), rune(got)) {
			t.Errorf("%s is %q, want one of %q", name, got, c.want)
		}
	}
}

// TestInkKeepsContrast: at rest, in every theme, on glass over any desktop and on Flat, the primary
// text keeps 4.5:1 over the brightest character, and the secondary where the page makes room for
// words.
func TestInkKeepsContrast(t *testing.T) {
	defer theme.SetMaterial(theme.CurrentMaterial(), 0)
	for _, m := range []theme.Material{theme.Flat, theme.Glass} {
		theme.SetMaterial(m, 0)
		for _, p := range theme.Palettes {
			tk := theme.Resolve(p, theme.ThemeAccent)
			for _, surface := range []color.NRGBA{tk.Surface.Base, tk.Surface.Raised, tk.Surface.Sunken} {
				grounds := ambience.Grounds(tk, surface)
				k := InkFor(tk, grounds...)
				if k.Rest < 0.05 {
					t.Errorf("%s, material %d: the page cannot be seen at all (%.2f)", p.Name, m, k.Rest)
				}
				for _, bg := range grounds {
					for name, text := range map[string]struct {
						fg    color.NRGBA
						there float32
					}{"primary": {tk.Text.Primary, 1}, "secondary": {tk.Text.Secondary, underAt}} {
						c := k.Color
						c.A = uint8(k.level(1, 0)*text.there*255 + 0.5)
						if r := theme.Contrast(text.fg, theme.Over(c, bg)); r < textAA {
							t.Errorf("%s, material %d: %s text over the page is %.2f:1", p.Name, m, name, r)
						}
					}
				}
			}
		}
	}
}

func testSheet() *sheet {
	tk := theme.Resolve(theme.SmokedKraft, theme.ThemeAccent)
	return newSheet(request{w: 800, h: 560, scale: 1, ink: InkFor(tk, tk.Surface.Base)}, View{X: 0.7, Y: 0.5}, nil)
}

func swap(ts []*tile) {
	for _, t := range ts {
		t.front, t.back = t.back, t.front
	}
}

func pixels(s *sheet) (out []byte) {
	for _, t := range s.tiles {
		out = append(out, t.front.Pix...)
	}
	return out
}

// TestLight: the light changes what is near the pointer and nothing else; a pointer that rests
// costs nothing more; when the light has faded the page is what it was, to the last point.
func TestLight(t *testing.T) {
	s := testSheet()
	before := pixels(s)
	now := time.Now()
	at := []spot{{x: 560, y: 280, at: now, stays: true}}
	changed := s.light(at, now)
	if len(changed) == 0 || len(changed) > len(s.tiles)/2 {
		t.Fatalf("%d of %d tiles changed", len(changed), len(s.tiles))
	}
	for i, l := range s.lit {
		x, y := (float64(i%s.Cols)+0.5)*float64(PageCellW), (float64(i/s.Cols)+0.5)*float64(PageCellH)
		if far := math.Hypot(x-560, y-280); l > 0 && far > reach {
			t.Errorf("a cell %.0f away is lit", far)
		}
	}
	swap(changed)
	if again := s.light(at, now.Add(time.Second)); len(again) != 0 {
		t.Errorf("a resting pointer changes %d tiles", len(again))
	}
	at[0].stays = false
	mid := s.light(at, now.Add(fadeTime/2))
	if len(mid) == 0 {
		t.Error("the light does not fade")
	}
	swap(mid)
	swap(s.light(nil, now.Add(fadeTime)))
	if !bytes.Equal(before, pixels(s)) {
		t.Error("the page is not what it was once the light has faded")
	}
	if s.on || len(s.light(nil, now.Add(2*fadeTime))) != 0 {
		t.Error("with no light left there is still something to draw")
	}
}

// TestWordsStayDark: where there are words the page is fainter and takes no light.
func TestWordsStayDark(t *testing.T) {
	tk := theme.Resolve(theme.SmokedKraft, theme.ThemeAccent)
	words := Box{X: 480, Y: 220, W: 160, H: 100}
	s := newSheet(request{w: 800, h: 560, scale: 1, ink: InkFor(tk, tk.Surface.Base)}, View{X: 0.7, Y: 0.5}, []Box{words})
	now := time.Now()
	s.light([]spot{{x: 560, y: 270, at: now, stays: true}}, now)
	for i, l := range s.lit {
		x, y := (float32(i%s.Cols)+0.5)*PageCellW, (float32(i/s.Cols)+0.5)*PageCellH
		if in := x > words.X && x < words.X+words.W && y > words.Y && y < words.Y+words.H; in && (l > 0 || s.fade[i] > 80) {
			t.Fatalf("on the words, at %v, %v, the light is %d and the page %d of 255", x, y, l, s.fade[i])
		}
	}
}

// TestBackdrop: the page is printed on a worker and comes up; the pointer lights it; once the
// pointer has gone and the light has faded no worker is left; and where nothing may move nothing
// does.
func TestBackdrop(t *testing.T) {
	test.NewTempApp(t)
	b := NewBackdrop(View{X: 0.7, Y: 0.5})
	queue := make(chan func(), 64)
	b.Dispatch = func(f func()) { queue <- f }
	moves := true
	b.Moves = func() bool { return moves }
	w := test.NewTempWindow(t, b)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(640, 420))
	rest := func() {
		t.Helper()
		for end := time.After(10 * time.Second); !b.Drawn(); {
			select {
			case f := <-queue:
				f()
			case <-time.After(5 * time.Millisecond):
			case <-end:
				t.Fatal("it did not come to rest")
			}
		}
	}
	rest()
	if len(test.WidgetRenderer(b).Objects()) == 0 {
		t.Fatal("there is no page")
	}
	before := pixels(b.sheet)
	move := func(x, y float32) {
		b.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, y)}})
	}
	move(300, 200)
	move(420, 210)
	rest0 := time.Now()
	rest()
	if time.Since(rest0) > 5*time.Second || !b.sheet.on {
		t.Error("the pointer does not light the page")
	}
	b.MouseOut()
	rest()
	if b.sheet.on || !bytes.Equal(before, pixels(b.sheet)) {
		t.Error("the light stays when the pointer has gone")
	}
	moves = false
	move(300, 200)
	if b.running || len(b.trail) != 0 {
		t.Error("the light follows the pointer where nothing may move")
	}
	// In the light when the window goes to the back: it goes out at once, and nothing runs on.
	moves = true
	move(300, 200)
	moves = false
	rest()
	if b.sheet.on {
		t.Error("the light stays in a window at the back")
	}
	gen := b.gen
	b.Refresh()
	if b.gen != gen {
		t.Error("the page is printed again although nothing changed")
	}
}

// TestBackdropShownLater: a page that got its size before a window had it, as the Welcome page does
// when PyxForge starts, is printed once the window draws it.
func TestBackdropShownLater(t *testing.T) {
	test.NewTempApp(t)
	b := NewBackdrop(View{X: 0.7, Y: 0.5})
	queue := make(chan func(), 64)
	b.Dispatch = func(f func()) { queue <- f }
	b.Resize(fyne.NewSize(640, 420))
	r := test.WidgetRenderer(b)
	for len(queue) > 0 {
		<-queue
	}
	b.asked, b.gen = request{}, b.gen+1 // laid out with no window: Fyne's test driver always has one
	r.Objects()                         // as the window does when it draws it
	for end := time.After(10 * time.Second); b.sheet == nil; {
		select {
		case f := <-queue:
			f()
		case <-end:
			t.Fatal("the page is not printed")
		}
	}
	if len(r.Objects()) == 0 {
		t.Error("there is no page")
	}
}

// TestBlock: the block stands as the logo does, turns once when told to and ends as it was; where
// nothing may move it stays.
func TestBlock(t *testing.T) {
	test.NewTempApp(t)
	b := NewBlock(230, 208, "mov ax, 0x7c00")
	queue := make(chan func(), 64)
	b.Dispatch = func(f func()) { queue <- f }
	moves := false
	b.Moves = func() bool { return moves }
	img := b.draw(230, 208).(*image.RGBA)
	before := bytes.Clone(img.Pix)
	b.Turn()
	if b.turning.Load() {
		t.Fatal("it turns where nothing may move")
	}
	moves = true
	b.Tapped(nil)
	different := false
	for end := time.After(10 * time.Second); b.turning.Load(); {
		select {
		case f := <-queue:
			f()
			different = different || !bytes.Equal(before, b.print.front.Pix)
		case <-time.After(5 * time.Millisecond):
		case <-end:
			t.Fatal("it does not stop turning")
		}
	}
	if !different || !bytes.Equal(before, b.print.front.Pix) {
		t.Errorf("turned %v; it ends as it was: %v", different, bytes.Equal(before, b.print.front.Pix))
	}
	var sides [4]int
	for _, c := range b.print.shown {
		sides[c.side]++
	}
	if sides[brand.SideP] < 60 || sides[brand.SideF] < 60 || sides[brand.SideTop] < 30 {
		t.Errorf("cells by side: %v", sides)
	}
}

// BenchmarkPage prints the page behind the Welcome page of a large window.
func BenchmarkPage(b *testing.B) {
	tk := theme.Resolve(theme.SmokedKraft, theme.ThemeAccent)
	q := request{w: 1386, h: 800, scale: 1, ink: InkFor(tk, tk.Surface.Base)}
	for b.Loop() {
		newSheet(q, View{X: 0.78, Y: 0.46}, nil)
	}
}

// BenchmarkLight draws one picture of the light following the pointer across that page.
func BenchmarkLight(b *testing.B) {
	tk := theme.Resolve(theme.SmokedKraft, theme.ThemeAccent)
	s := newSheet(request{w: 1386, h: 800, scale: 1, ink: InkFor(tk, tk.Surface.Base)}, View{X: 0.78, Y: 0.46}, nil)
	now := time.Now()
	var trail []spot
	for i := 0; b.Loop(); i++ {
		now = now.Add(frameTime)
		a := float64(i) / 9
		trail = alive(append([]spot{{x: 800 + 260*math.Cos(a), y: 400 + 200*math.Sin(a), at: now}}, trail...), now)
		swap(s.light(trail, now))
	}
}

// BenchmarkTurn draws one picture of the block turning.
func BenchmarkTurn(b *testing.B) {
	p := newBlockPrint(345, 312, 1.5, "MOVAX,0X7C00", theme.Resolve(theme.SmokedKraft, theme.ThemeAccent))
	yaw := 0.0
	for b.Loop() {
		yaw += 0.14
		p.turn(yaw)
		p.swap()
	}
}

// TestHiddenBackdrop: switched off, the page is not printed; shown again, it is asked for.
func TestHiddenBackdrop(t *testing.T) {
	test.NewTempApp(t)
	b := NewBackdrop(View{X: 0.7, Y: 0.5})
	b.Dispatch = func(func()) {}
	b.Hidden = true
	w := test.NewTempWindow(t, b)
	w.Resize(fyne.NewSize(300, 200))
	b.Refresh()
	if b.asked != (request{}) {
		t.Error("a hidden page was printed")
	}
	b.Hidden = false
	b.Refresh()
	if b.asked == (request{}) {
		t.Error("the page was not asked for when it was shown")
	}
}
