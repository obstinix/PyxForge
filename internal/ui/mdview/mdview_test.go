package mdview

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/ui/theme"
)

const note = "# Boot hang\n\nThe **stage 1** loader *hangs* at `int 0x13`; see [[boot.asm#read_disk|the reader]] and [the spec](docs/spec.md).\n\n" +
	"## Steps\n\n- one\n- [ ] check the CHS maths\n- [x] read the BIOS table\n\n1. first\n2. second\n\n> A quote\n\n---\n\n```nasm\nmov ah, 0x02 ; read\nint 0x13\n```\n\n![diagram](d.png)\n"

func segs(t *testing.T) []widget.RichTextSegment {
	t.Helper()
	test.NewTempApp(t).Settings().SetTheme(theme.NewFyne(theme.Default))
	return Render(note, nil)
}

// flatten lists every segment, paragraphs and lists opened up.
func flatten(ss []widget.RichTextSegment) []widget.RichTextSegment {
	var out []widget.RichTextSegment
	for _, s := range ss {
		out = append(out, s)
		switch x := s.(type) {
		case *widget.ParagraphSegment:
			out = append(out, flatten(x.Texts)...)
		case *widget.ListSegment:
			out = append(out, flatten(x.Items)...)
		}
	}
	return out
}

func TestHeadingsAndText(t *testing.T) {
	all := flatten(segs(t))
	var h1, h2, bold, em, code bool
	for _, s := range all {
		ts, ok := s.(*widget.TextSegment)
		if !ok {
			continue
		}
		switch {
		case ts.Text == "Boot hang" && ts.Style.SizeName == widget.RichTextStyleHeading.SizeName && !ts.Inline():
			h1 = true
		case ts.Text == "Steps" && ts.Style.SizeName == widget.RichTextStyleSubHeading.SizeName && !ts.Inline():
			h2 = true
		case ts.Text == "stage 1" && ts.Style == widget.RichTextStyleStrong:
			bold = true
		case ts.Text == "hangs" && ts.Style == widget.RichTextStyleEmphasis:
			em = true
		case ts.Text == "int 0x13" && ts.Style == widget.RichTextStyleCodeInline:
			code = true
		}
	}
	if !h1 || !h2 || !bold || !em || !code {
		t.Errorf("heading %v, subheading %v, bold %v, italic %v, inline code %v", h1, h2, bold, em, code)
	}
}

func TestListsAndChecks(t *testing.T) {
	var lists []*widget.ListSegment
	var checks []*CheckSegment
	for _, s := range segs(t) {
		switch x := s.(type) {
		case *widget.ListSegment:
			lists = append(lists, x)
		case *CheckSegment:
			checks = append(checks, x)
		}
	}
	if len(lists) != 2 || lists[0].Ordered || !lists[1].Ordered || len(lists[1].Items) != 2 {
		t.Fatalf("lists %+v", lists)
	}
	if len(checks) != 2 || checks[0].Done || !checks[1].Done || checks[0].Text != "check the CHS maths" {
		t.Errorf("checkboxes %+v", checks)
	}
}

// TestLinks: wikilinks and Markdown links are clickable and say where they go.
func TestLinks(t *testing.T) {
	test.NewTempApp(t)
	var got []Link
	all := flatten(Render(note, func(l Link) { got = append(got, l) }))
	var labels []string
	for _, s := range all {
		if h, ok := s.(*widget.HyperlinkSegment); ok {
			labels = append(labels, h.Text)
			h.OnTapped()
		}
	}
	if strings.Join(labels, "|") != "the reader|the spec" {
		t.Fatalf("links %v", labels)
	}
	if len(got) != 2 || got[0] != (Link{Target: "boot.asm#read_disk|the reader", Wiki: true}) || got[1] != (Link{Target: "docs/spec.md"}) {
		t.Errorf("clicked %+v", got)
	}
}

// TestCodeBlockColours: a fenced block is drawn in the editor's syntax colours, one text run
// per token.
func TestCodeBlockColours(t *testing.T) {
	var code *CodeSegment
	for _, s := range segs(t) {
		if c, ok := s.(*CodeSegment); ok {
			code = c
		}
	}
	if code == nil || code.Lang != "nasm" || !strings.HasPrefix(code.Code, "mov ah, 0x02") {
		t.Fatalf("code block %+v", code)
	}
	colours := map[color.Color]bool{}
	var walk func(fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		if tx, ok := o.(*canvas.Text); ok {
			colours[tx.Color] = true
		}
		if c, ok := o.(*fyne.Container); ok {
			for _, ch := range c.Objects {
				walk(ch)
			}
		}
	}
	walk(code.Visual())
	if len(colours) < 3 {
		t.Errorf("the block has %d colours; a highlighted block has several", len(colours))
	}
}

func TestRulesQuotesImages(t *testing.T) {
	var rule, quote, image bool
	for _, s := range flatten(segs(t)) {
		switch x := s.(type) {
		case *widget.SeparatorSegment:
			rule = true
		case *widget.TextSegment:
			quote = quote || x.Style.TextStyle.Italic && !x.Inline() && x.Text == "A quote"
			image = image || x.Text == "[image: diagram]"
		}
	}
	if !rule || !quote || !image {
		t.Errorf("rule %v, quote %v, image %v", rule, quote, image)
	}
}

func TestView(t *testing.T) {
	test.NewTempApp(t)
	v := New()
	w := test.NewTempWindow(t, v)
	w.Resize(fyne.NewSize(600, 400))
	v.SetText("# Title\n\nbody")
	if len(v.Segments()) != 3 { // the heading, the paragraph, its line end
		t.Errorf("%d segments", len(v.Segments()))
	}
}

// words are a segment's texts, those inside it too.
func words(ss ...widget.RichTextSegment) string {
	var out []string
	for _, s := range flatten(ss) {
		if t := s.Textual(); t != "" {
			out = append(out, t)
		}
	}
	return strings.Join(out, "")
}

// TestListItemsGoOn: an item written over two lines is one item, an empty line between items does not end the
// list, and the numbers go on after a code block. The second line of every entry of the changelog stood outside
// its list.
func TestListItemsGoOn(t *testing.T) {
	test.NewTempApp(t)
	var lists []*widget.ListSegment
	for _, s := range Render("- first line\n  and its second\n- another\n\n- after a gap\n\nA paragraph.\n\n1. one\n\n   ```sh\n   run\n   ```\n2. two\n", nil) {
		if l, ok := s.(*widget.ListSegment); ok {
			lists = append(lists, l)
		}
	}
	if len(lists) != 3 || len(lists[0].Items) != 3 {
		t.Fatalf("%d lists, the first with %d items", len(lists), len(lists[0].Items))
	}
	if got := words(lists[0].Items[0]); got != "first line and its second" {
		t.Errorf("the first item reads %q", got)
	}
	if n := lists[2].StartNumber(); n != 2 {
		t.Errorf("after the code block the list counts from %d", n)
	}
}

// TestTables: a table's cells wrap, its columns share the width by their need, and a bar in a text is kept.
func TestTables(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(theme.NewFyne(theme.Default))
	v := New()
	w := test.NewTempWindow(t, v)
	w.Resize(fyne.NewSize(500, 400))
	v.SetText("| Key | What it does |\n|---|---|\n| `a \\| b` | " + strings.Repeat("many words ", 20) + "|\n| c |\n\nAfter.")
	var table *TableSegment
	for _, s := range v.Segments() {
		if x, ok := s.(*TableSegment); ok {
			table = x
		}
	}
	if table == nil || len(table.Rows) != 3 || len(table.Rows[2]) != 2 {
		t.Fatalf("table %+v", table)
	}
	if got := words(table.Rows[1][0]...); got != "a | b" {
		t.Errorf("the first cell reads %q", got)
	}
	o := table.Visual().(*fyne.Container)
	narrow := o.MinSize().Height
	v.width = 2000
	if wide := o.MinSize().Height; wide >= narrow || narrow < 100 {
		t.Errorf("%v high where the text wraps and %v where it does not", narrow, wide)
	}
	if got := columns([]float32{40, 1000, 200}, 500); got[0] != 40 || got[1] <= got[2] || got[1]+got[2] > 461 || got[2] < 40 {
		t.Errorf("columns %v", got)
	}
}

// TestJump: a link to a heading scrolls to it.
func TestJump(t *testing.T) {
	test.NewTempApp(t)
	v := New()
	w := test.NewTempWindow(t, v)
	w.Resize(fyne.NewSize(500, 200))
	v.SetText("# Top\n\n" + strings.Repeat("Text.\n\n", 40) + "## Where things are, and why\n\n" + strings.Repeat("More.\n\n", 40))
	if !v.Jump("where-things-are-and-why") || v.scroll.Offset.Y < 500 {
		t.Errorf("scrolled to %v", v.scroll.Offset.Y)
	}
	if v.Jump("nowhere") {
		t.Error("a heading that is not there was found")
	}
}

// TestPageKeys: a page is read with the keyboard alone.
func TestPageKeys(t *testing.T) {
	test.NewTempApp(t)
	v := New()
	w := test.NewTempWindow(t, v)
	w.Resize(fyne.NewSize(500, 200))
	v.SetText(strings.Repeat("Text.\n\n", 80))
	w.Canvas().Focus(v)
	at := func(k fyne.KeyName) float32 {
		w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: k})
		return v.scroll.Offset.Y
	}
	down := at(fyne.KeyDown)
	page := at(fyne.KeyPageDown)
	end := at(fyne.KeyEnd)
	if down <= 0 || page <= down+50 || end <= page || at(fyne.KeyPageDown) != end || at(fyne.KeyPageUp) >= end || at(fyne.KeyHome) != 0 || at(fyne.KeyUp) != 0 {
		t.Errorf("down %v, page %v, end %v, then %v", down, page, end, v.scroll.Offset.Y)
	}
	test.Type(v, " ")
	if v.scroll.Offset.Y == 0 {
		t.Error("Space does not turn the page")
	}
}
