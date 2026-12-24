package hexview

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"github.com/obstinix/PyxForge/internal/crash"
	"github.com/obstinix/PyxForge/internal/inspect"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Panel is a View with its tools: Go to (Ctrl+G), Find in hex or text
// (Ctrl+F), the selection's size, and an "interpret as" strip that reads the bytes at the
// cursor as integers of each width and order, as floats, and as one x86 instruction.
type Panel struct {
	View *View
	// Mode is the processor mode the instruction is decoded in.
	Mode inspect.Mode

	goTo, find *kit.Field
	status     *kit.Text
	ints       *kit.Text
	wide       *kit.Text // u32 and u64, on lines of their own so a narrow panel shows them
	wide64     *kit.Text
	floats     *kit.Text // f32, and f64 under it
	float64    *kit.Text
	insn       *kit.Text
	box        fyne.CanvasObject
	searches   atomic.Int64 // counts searches: a later one makes an earlier one stop
}

// NewPanel puts tools around v.
func NewPanel(v *View) *Panel {
	p := &Panel{View: v, Mode: 16}
	p.goTo = kit.NewField()
	p.goTo.SetPlaceHolder("Go to address (hex)")
	p.goTo.OnSubmitted = func(s string) {
		if err := p.GoTo(s); err != nil {
			p.status.SetText(err.Error())
			return
		}
		fyne.CurrentApp().Driver().CanvasForObject(v).Focus(v)
	}
	p.find = kit.NewField()
	p.find.SetPlaceHolder(`Find: 55 aa, or "text"`)
	p.find.OnSubmitted = func(s string) { p.Find(s) }
	v.OnGoTo = func() { p.focus(p.goTo) }
	v.OnFind = func() { p.focus(p.find) }
	v.OnCursor, v.OnRead = p.sync, p.sync
	small := func(r kit.Role) *kit.Text {
		t := kit.NewText("", kit.Mono, r)
		t.TextSize = theme.TextSmall
		return t
	}
	p.status, p.ints, p.wide, p.wide64 = small(kit.Secondary), small(kit.Primary), small(kit.Primary), small(kit.Primary)
	p.floats, p.float64, p.insn = small(kit.Primary), small(kit.Primary), small(kit.Primary)
	fields := container.New(layout.NewGridLayout(2), p.goTo, p.find)
	side := func(top, bottom float32, o fyne.CanvasObject) fyne.CanvasObject {
		return container.New(layout.NewCustomPaddedLayout(top, bottom, Inset, Inset), o)
	}
	head := container.New(layout.NewCustomPaddedVBoxLayout(0), side(theme.Space1, theme.Space1, fields), side(0, theme.Space1, p.status))
	strip := side(theme.Space1, theme.Space2,
		container.NewVBox(p.ints, p.wide, p.wide64, p.floats, p.float64, p.insn))
	p.box = container.NewBorder(head, nil, nil, nil, container.New(&stripLayout{v: v}, v, strip))
	p.sync()
	return p
}

// stripChars is the length of a u64 line: "u64 LE 0x… BE 0x…", sixteen digits each.
const stripChars = 48

// stripLayout puts the interpret strip beside the bytes when there is room for both at full
// width, and under them otherwise.
type stripLayout struct{ v *View }

func (l *stripLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	view, strip := objs[0], objs[1]
	sm := strip.MinSize()
	// Beside the bytes the strip has one width, for its longest usual line, so neither moves
	// nor is cut as the cursor passes other values.
	beside := max(sm.Width, stripChars*l.v.cellW+2*Inset)
	if full := l.v.widthFor(Width); s.Width >= full+beside {
		strip.Show()
		sm.Width = beside
		view.Move(fyne.NewPos(0, 0))
		view.Resize(fyne.NewSize(s.Width-sm.Width, s.Height))
		strip.Move(fyne.NewPos(s.Width-sm.Width, 0))
		strip.Resize(fyne.NewSize(sm.Width, s.Height))
		return
	}
	if s.Height-sm.Height < 8*l.v.cellH { // no room for both: the bytes come first
		strip.Hide()
		view.Move(fyne.NewPos(0, 0))
		view.Resize(s)
		return
	}
	strip.Show()
	view.Move(fyne.NewPos(0, 0))
	view.Resize(fyne.NewSize(s.Width, max(s.Height-sm.Height, 0)))
	strip.Move(fyne.NewPos(0, s.Height-sm.Height))
	strip.Resize(fyne.NewSize(s.Width, sm.Height))
}

func (l *stripLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	a, b := objs[0].MinSize(), objs[1].MinSize()
	return fyne.NewSize(max(a.Width, b.Width), a.Height+b.Height)
}

// Widget is the panel to place.
func (p *Panel) Widget() fyne.CanvasObject { return p.box }

func (p *Panel) focus(e *kit.Field) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(e); c != nil {
		c.Focus(e)
	}
}

// ParseAddress reads an address typed by the user: hexadecimal, with or without 0x or a
// trailing h; "#123" is decimal.
func ParseAddress(s string) (uint64, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if d, ok := strings.CutPrefix(s, "#"); ok {
		return strconv.ParseUint(d, 10, 64)
	}
	s = strings.TrimSuffix(strings.TrimPrefix(s, "0x"), "h")
	if s == "" {
		return 0, errors.New("type an address")
	}
	a, err := strconv.ParseUint(strings.ReplaceAll(s, "_", ""), 16, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a hexadecimal address", s)
	}
	return a, nil
}

// GoTo moves the cursor to a typed address.
func (p *Panel) GoTo(s string) error {
	a, err := ParseAddress(s)
	if err != nil {
		return err
	}
	v := p.View
	if a < v.Base || a-v.Base >= uint64(v.size) {
		return fmt.Errorf("%#x is outside %#x–%#x", a, v.Base, v.Base+uint64(max(v.size-1, 0)))
	}
	v.GoTo(int64(a - v.Base))
	return nil
}

var hexBytes = regexp.MustCompile(`^\s*([0-9a-fA-F]{2}\s*)+$`)

// Pattern is what a Find query looks for: pairs of hex digits as bytes, else the text itself
// (quotes around it are dropped).
func Pattern(q string) ([]byte, error) {
	if hexBytes.MatchString(q) {
		return hex.DecodeString(strings.Join(strings.Fields(q), ""))
	}
	q = strings.TrimSpace(q)
	if len(q) >= 2 && q[0] == '"' && q[len(q)-1] == '"' {
		q = q[1 : len(q)-1]
	}
	if q == "" {
		return nil, errors.New("type bytes or text to find")
	}
	return []byte(q), nil
}

// Find looks for a query after the cursor, wrapping round once, on a worker; the match is
// selected when found.
func (p *Panel) Find(q string) {
	pat, err := Pattern(q)
	if err != nil {
		p.status.SetText(err.Error())
		return
	}
	v := p.View
	gen := p.searches.Add(1)
	from := v.cursor + 1
	p.status.SetText("Searching…")
	crash.Go("Hex search", func() {
		at := p.search(pat, from, gen)
		v.dispatch(func() {
			if gen != p.searches.Load() {
				return
			}
			if at < 0 {
				p.status.SetText("Not found: " + q)
				return
			}
			v.Select(at, at+int64(len(pat))-1)
		})
	})
}

// search finds pat at or after from, then from the start; -1 when it is nowhere or a later
// search began.
func (p *Panel) search(pat []byte, from, gen int64) int64 {
	const chunk = 1 << 20
	v := p.View
	buf := make([]byte, chunk+len(pat)-1)
	scan := func(start, end int64) int64 {
		for off := start; off < end; off += chunk {
			if gen != p.searches.Load() {
				return -1
			}
			n, _ := v.ReadAt(buf, off)
			if i := bytes.Index(buf[:n], pat); i >= 0 && off+int64(i) < end {
				return off + int64(i)
			}
			if n < len(pat) {
				break
			}
		}
		return -1
	}
	if at := scan(from, v.size); at >= 0 {
		return at
	}
	return scan(0, min(from, v.size))
}

// sync shows the cursor, the selection and the interpretations of the bytes at the cursor, from
// the pages already read: nothing is read on the UI thread.
func (p *Panel) sync() {
	v := p.View
	a, b := v.Selection()
	at := fmt.Sprintf("%#x", v.Base+uint64(v.cursor))
	if b > a {
		p.status.SetText(fmt.Sprintf("Selected %d bytes, %#x–%#x · cursor %s", b-a+1, v.Base+uint64(a), v.Base+uint64(b), at))
	} else {
		p.status.SetText("Cursor " + at)
	}
	start := a
	var buf []byte
	for off := start; off < start+16 && off < v.size; off++ {
		c, ok, err := v.pg.at(off)
		if !ok || err != nil {
			break
		}
		buf = append(buf, c)
	}
	parts := integerParts(buf)
	p.ints.SetText(strings.Join(parts[:min(len(parts), 2)], "  ·  "))
	p.wide.SetText("")
	p.wide64.SetText("")
	if len(parts) > 2 {
		p.wide.SetText(parts[2])
	}
	if len(parts) > 3 {
		p.wide64.SetText(parts[3])
	}
	f32, f64, _ := strings.Cut(Floats(buf), "  ·  ")
	p.floats.SetText(f32)
	p.float64.SetText(f64)
	p.insn.SetText(Instruction(buf, v.Base+uint64(start), p.Mode))
}

func integerParts(b []byte) []string {
	if len(b) == 0 {
		return []string{"u8 …"}
	}
	parts := []string{fmt.Sprintf("u8 %d  i8 %d", b[0], int8(b[0]))}
	for _, n := range []int{2, 4, 8} {
		if len(b) < n {
			break
		}
		var le, be uint64
		switch n {
		case 2:
			le, be = uint64(binary.LittleEndian.Uint16(b)), uint64(binary.BigEndian.Uint16(b))
		case 4:
			le, be = uint64(binary.LittleEndian.Uint32(b)), uint64(binary.BigEndian.Uint32(b))
		case 8:
			le, be = binary.LittleEndian.Uint64(b), binary.BigEndian.Uint64(b)
		}
		parts = append(parts, fmt.Sprintf("u%d LE %#x BE %#x", 8*n, le, be))
	}
	return parts
}

// Floats reads the first bytes of b as f32 and f64, little-endian.
func Floats(b []byte) string {
	if len(b) < 4 {
		return "f32 …"
	}
	s := fmt.Sprintf("f32 LE %g", math.Float32frombits(binary.LittleEndian.Uint32(b)))
	if len(b) >= 8 {
		s += fmt.Sprintf("  ·  f64 LE %g", math.Float64frombits(binary.LittleEndian.Uint64(b)))
	}
	return s
}

// Instruction decodes one x86 instruction at the start of b.
func Instruction(b []byte, addr uint64, mode inspect.Mode) string {
	if len(b) == 0 {
		return "x86 …"
	}
	ins := inspect.Disassemble(b, addr, mode, true)
	if len(ins) == 0 {
		return "x86 (not an instruction)"
	}
	return fmt.Sprintf("x86-%d %s", int(mode), ins[0].Text)
}
