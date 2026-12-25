// Package mdview is the Markdown preview (Forge Notes): a note or any Markdown file
// rendered in a widget.RichText. Headings, paragraphs with bold, italic and inline code,
// lists, task checkboxes, tables, quotes, rules, code blocks coloured as the editor colours code,
// and links: [text](target) and [[wikilinks]] are clickable and go to OnLink. Images show their
// alt text. Nothing in the file is run.
package mdview

import (
	"image/color"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/syntax"
	"github.com/obstinix/PyxForge/internal/ui/codeedit"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// Link is a link the reader clicked: a [[wikilink]]'s text, or a Markdown link's target.
type Link struct {
	Target string
	Wiki   bool
}

// Render turns Markdown into rich-text segments; onLink is told about clicked links.
func Render(src string, onLink func(Link)) []widget.RichTextSegment {
	var out []widget.RichTextSegment
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	// add puts a block under the ones before it, gap below them, or right under a heading.
	heading := false
	add := func(gap float32, block ...widget.RichTextSegment) {
		if len(out) > 0 && !heading {
			out = append(out, Gap(gap))
		}
		out, heading = append(out, block...), false
	}
	var para []string
	flush := func() {
		if len(para) > 0 {
			add(theme.Space2, inline(strings.Join(para, " "), widget.RichTextStyleParagraph, onLink)...)
			para = nil
		}
	}
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trim := strings.TrimSpace(line)
		switch {
		case trim == "":
			flush()
		case isFence(trim):
			flush()
			fenceMark := trim[:3]
			lang := strings.TrimSpace(trim[3:])
			var code []string
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), fenceMark); i++ {
				code = append(code, lines[i])
			}
			add(theme.Space2, &CodeSegment{Lang: lang, Code: strings.Join(code, "\n")})
		case headingLevel(trim) > 0:
			flush()
			n := headingLevel(trim)
			text := strings.TrimSpace(strings.TrimRight(trim[n:], "#"))
			style, gap := widget.RichTextStyleHeading, theme.Space6
			switch {
			case n == 2:
				style = widget.RichTextStyleSubHeading
			case n >= 3:
				style, gap = widget.RichTextStyleStrong, theme.Space4
			}
			style.Inline = false // Fyne's heading styles are inline: a heading ends its line
			add(gap, &widget.TextSegment{Text: text, Style: style})
			heading = true
		case isRule(trim):
			flush()
			add(theme.Space2, &widget.SeparatorSegment{})
		case strings.HasPrefix(trim, ">"):
			flush()
			var quote []string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">"); i++ {
				quote = append(quote, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")))
			}
			i--
			qs := widget.RichTextStyleBlockquote
			qs.Inline = false
			qs.ColorName = fynetheme.ColorNamePlaceHolder // quieter than body text
			add(theme.Space2, &widget.TextSegment{Text: strings.Join(quote, " "), Style: qs})
		case isTable(lines, i):
			flush()
			head := line
			var rows []string
			for i += 2; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|"); i++ {
				rows = append(rows, lines[i])
			}
			i--
			add(theme.Space2, newTable(head, rows, onLink))
		case listItem.MatchString(line):
			flush()
			var items []listEntry
			items, i = listAt(lines, i)
			add(theme.Space1, listSegments(items, onLink)...)
		default:
			para = append(para, trim)
		}
	}
	flush()
	return out
}

// listAt reads the list that begins at line i, and returns the last line that belongs to it. A line that begins
// nothing of its own goes on with the item above it, and an empty line may stand between two items.
func listAt(lines []string, i int) ([]listEntry, int) {
	var items []listEntry
	last := i
	for ; i < len(lines); i++ {
		trim := strings.TrimSpace(lines[i])
		m := listItem.FindStringSubmatch(lines[i])
		switch {
		case m != nil && (len(items) == 0 || numbered(m[2]) == numbered(items[0].marker)):
			items = append(items, listEntry{marker: m[2], text: m[3]})
		case trim == "" && last == i-1:
			continue // the list goes on if the next line is an item
		case m != nil || last != i-1 || isFence(trim) || headingLevel(trim) > 0 || isRule(trim) || strings.HasPrefix(trim, ">") || isTable(lines, i):
			return items, last
		default:
			items[len(items)-1].text += " " + trim
		}
		last = i
	}
	return items, last
}

func isFence(s string) bool { return strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~") }

// numbered says a list item's marker is a number.
func numbered(marker string) bool { return marker[0] >= '0' && marker[0] <= '9' }

// Gap is the space between two blocks.
type Gap float32

func (g Gap) Inline() bool    { return false }
func (g Gap) Textual() string { return "" }
func (g Gap) Visual() fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(0, float32(g)))
	return r
}
func (g Gap) Update(fyne.CanvasObject)  {}
func (g Gap) Select(_, _ fyne.Position) {}
func (g Gap) SelectedText() string      { return "" }
func (g Gap) Unselect()                 {}

func headingLevel(s string) int {
	n := 0
	for n < len(s) && n < 6 && s[n] == '#' {
		n++
	}
	if n > 0 && n < len(s) && s[n] == ' ' {
		return n
	}
	return 0
}

func isRule(s string) bool {
	c := strings.ReplaceAll(s, " ", "")
	return len(c) >= 3 && (strings.Count(c, "-") == len(c) || strings.Count(c, "*") == len(c) || strings.Count(c, "_") == len(c))
}

var listItem = regexp.MustCompile(`^(\s*)([-*+]|\d+[.)])\s+(.*)$`)

type listEntry struct{ marker, text string }

var taskBox = regexp.MustCompile(`^\[([ xX])\]\s+(.*)$`)

// listSegments makes a list; task items become checkbox rows.
func listSegments(items []listEntry, onLink func(Link)) []widget.RichTextSegment {
	ordered := len(items) > 0 && numbered(items[0].marker)
	var out []widget.RichTextSegment
	var plain []widget.RichTextSegment
	flushList := func() {
		if len(plain) > 0 {
			l := &widget.ListSegment{Items: plain, Ordered: ordered}
			if n, err := strconv.Atoi(strings.TrimRight(items[0].marker, ".)")); err == nil {
				l.SetStartNumber(n) // steps go on counting after a code block
			}
			out = append(out, l)
			plain = nil
		}
	}
	for _, it := range items {
		if m := taskBox.FindStringSubmatch(it.text); m != nil {
			flushList()
			out = append(out, &CheckSegment{Done: m[1] != " ", Text: m[2]})
			continue
		}
		segs := inline(it.text, widget.RichTextStyleInline, onLink)
		plain = append(plain, &widget.ParagraphSegment{Texts: segs})
	}
	flushList()
	return out
}

var inlineRe = regexp.MustCompile("\\[\\[([^\\]\\n]+)\\]\\]|!\\[([^\\]]*)\\]\\([^)]*\\)|\\[([^\\]\\n]+)\\]\\(([^)\\s]+)[^)]*\\)|`([^`]+)`|\\*\\*([^*]+)\\*\\*|__([^_]+)__|\\*([^*\\s][^*]*)\\*|_([^_\\s][^_]*)_")

// inline splits a run of text into plain, bold, italic, code and link segments.
func inline(s string, base widget.RichTextStyle, onLink func(Link)) []widget.RichTextSegment {
	var out []widget.RichTextSegment
	text := func(t string, st widget.RichTextStyle) {
		if t != "" {
			out = append(out, &widget.TextSegment{Text: t, Style: st})
		}
	}
	plain := base
	plain.Inline = true
	last := 0
	for _, m := range inlineRe.FindAllStringSubmatchIndex(s, -1) {
		text(s[last:m[0]], plain)
		g := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return s[m[2*i]:m[2*i+1]]
		}
		switch {
		case m[2] >= 0: // [[wikilink]]
			target := g(1)
			label := target
			if i := strings.Index(target, "|"); i >= 0 {
				label = strings.TrimSpace(target[i+1:])
			}
			out = append(out, link(label, Link{Target: target, Wiki: true}, onLink))
		case m[4] >= 0: // ![alt](image)
			text("[image: "+g(2)+"]", widget.RichTextStyleEmphasis)
		case m[6] >= 0: // [text](target)
			out = append(out, link(g(3), Link{Target: g(4)}, onLink))
		case m[10] >= 0:
			text(g(5), widget.RichTextStyleCodeInline)
		case m[12] >= 0 || m[14] >= 0:
			text(g(6)+g(7), widget.RichTextStyleStrong)
		default:
			text(g(8)+g(9), widget.RichTextStyleEmphasis)
		}
		last = m[1]
	}
	text(s[last:], plain)
	if !base.Inline && len(out) > 0 {
		// A paragraph ends its line (a ParagraphSegment does not, in Fyne 2.8).
		out = append(out, &widget.TextSegment{Style: widget.RichTextStyleParagraph})
	}
	return out
}

func link(label string, l Link, onLink func(Link)) widget.RichTextSegment {
	return &widget.HyperlinkSegment{Text: label, Alignment: fyne.TextAlignLeading, OnTapped: func() {
		if onLink != nil {
			onLink(l)
		}
	}}
}

// CheckSegment is a task item: a box, ticked when done, and its text.
type CheckSegment struct {
	Done bool
	Text string
}

func (c *CheckSegment) Inline() bool    { return false }
func (c *CheckSegment) Textual() string { return c.Text }
func (c *CheckSegment) Visual() fyne.CanvasObject {
	ic := kit.NewIcon(icons.Square, kit.Secondary)
	if c.Done {
		ic = kit.NewIcon(icons.SquareCheck, kit.Success)
	}
	role := kit.Primary
	if c.Done {
		role = kit.Secondary
	}
	return container.NewBorder(nil, nil, container.NewCenter(ic), nil, kit.NewText(c.Text, kit.Body, role))
}
func (c *CheckSegment) Update(fyne.CanvasObject)  {}
func (c *CheckSegment) Select(_, _ fyne.Position) {}
func (c *CheckSegment) SelectedText() string      { return "" }
func (c *CheckSegment) Unselect()                 {}

// CodeSegment is a fenced code block, coloured by its language as the editor colours code.
type CodeSegment struct {
	Lang string
	Code string
}

func (c *CodeSegment) Inline() bool    { return false }
func (c *CodeSegment) Textual() string { return c.Code }

// Visual draws the block: the sunken surface, one row per line, each token run in its colour.
func (c *CodeSegment) Visual() fyne.CanvasObject {
	t := theme.Current()
	h := syntax.ForFile("code."+langExt(c.Lang), c.Code)
	var spans [][]syntax.Span
	if h != nil {
		spans = h.Lines(c.Code)
	}
	size := theme.TextBody
	cell := fyne.MeasureText("M", size, fyne.TextStyle{Monospace: true})
	var rows []fyne.CanvasObject
	for i, line := range strings.Split(c.Code, "\n") {
		r := []rune(line)
		var objs []fyne.CanvasObject
		run := func(from, to int, col color.NRGBA) {
			if from >= to || strings.TrimSpace(string(r[from:to])) == "" {
				return
			}
			tx := canvas.NewText(string(r[from:to]), col)
			tx.TextSize, tx.TextStyle = size, fyne.TextStyle{Monospace: true}
			tx.Move(fyne.NewPos(float32(from)*cell.Width, 0))
			objs = append(objs, tx)
		}
		at := 0
		if i < len(spans) {
			for _, sp := range spans[i] {
				start, end := min(sp.Start, len(r)), min(sp.End, len(r))
				run(at, start, t.Text.Primary)
				run(start, end, codeedit.SyntaxColor(t, sp.Kind))
				at = max(at, end)
			}
		}
		run(at, len(r), t.Text.Primary)
		row := container.NewWithoutLayout(objs...)
		rows = append(rows, container.New(&fixedRow{w: float32(len(r)) * cell.Width, h: cell.Height + 2}, row))
	}
	bg := canvas.NewRectangle(t.Surface.Sunken)
	bg.CornerRadius = theme.RadiusControl
	body := container.New(layout.NewCustomPaddedLayout(theme.Space2, theme.Space2, theme.Space3, theme.Space3), container.NewVBox(rows...))
	return container.NewStack(bg, body)
}

func (c *CodeSegment) Update(fyne.CanvasObject)  {}
func (c *CodeSegment) Select(_, _ fyne.Position) {}
func (c *CodeSegment) SelectedText() string      { return "" }
func (c *CodeSegment) Unselect()                 {}

// fixedRow gives a code line its width and height.
type fixedRow struct{ w, h float32 }

func (l *fixedRow) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	for _, o := range objs {
		o.Resize(s)
	}
}
func (l *fixedRow) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(l.w, l.h) }

// langExt maps a fence's language to a file extension the highlighter knows.
func langExt(lang string) string {
	switch strings.ToLower(lang) {
	case "", "text", "txt":
		return "txt"
	case "c", "h":
		return "c"
	case "cpp", "c++", "cc":
		return "cpp"
	case "asm", "nasm", "x86", "s":
		return "asm"
	case "go", "golang":
		return "go"
	case "rust", "rs":
		return "rs"
	case "python", "py":
		return "py"
	case "sh", "bash", "shell", "console":
		return "sh"
	case "powershell", "ps1", "pwsh":
		return "ps1"
	case "toml":
		return "toml"
	case "json":
		return "json"
	case "js", "javascript":
		return "js"
	case "ts", "typescript":
		return "ts"
	}
	return strings.ToLower(lang)
}

// View is a scrolling preview of one Markdown text.
type View struct {
	widget.BaseWidget
	rich   *widget.RichText
	scroll *container.Scroll
	width  float32 // of the lines
	OnLink func(Link)
}

// lineWidth is the longest line: a page as wide as the window is hard to read.
const lineWidth = 820

// New is an empty preview.
func New() *View {
	v := &View{rich: widget.NewRichText()}
	v.rich.Wrapping = fyne.TextWrapWord
	v.scroll = container.NewVScroll(container.New(&page{v: v}, v.rich))
	v.ExtendBaseWidget(v)
	return v
}

// SetText shows a Markdown text, keeping the scroll position.
func (v *View) SetText(src string) {
	v.rich.Segments = Render(src, func(l Link) {
		if v.OnLink != nil {
			v.OnLink(l)
		}
	})
	for _, s := range v.rich.Segments {
		if t, ok := s.(*TableSegment); ok {
			t.width = &v.width
		}
	}
	v.rich.Refresh()
	v.scroll.Refresh() // the page is as high as its new text
}

// The page takes the keyboard, so that it can be read without a mouse: arrows, Page Up and Down, Space, Home
// and End scroll it.
var _ fyne.Focusable = (*View)(nil)

func (v *View) FocusGained() {}
func (v *View) FocusLost()   {}

func (v *View) TypedRune(r rune) {
	if r == ' ' {
		v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown})
	}
}

func (v *View) TypedKey(ev *fyne.KeyEvent) {
	line := 3 * theme.TextBody // two lines of text, about
	page := v.scroll.Size().Height - 2*line
	switch ev.Name {
	case fyne.KeyDown:
		v.scrollBy(line)
	case fyne.KeyUp:
		v.scrollBy(-line)
	case fyne.KeyPageDown:
		v.scrollBy(page)
	case fyne.KeyPageUp:
		v.scrollBy(-page)
	case fyne.KeyHome:
		v.scroll.ScrollToTop()
	case fyne.KeyEnd:
		v.scroll.ScrollToBottom()
	}
}

func (v *View) scrollBy(d float32) {
	end := v.scroll.Content.Size().Height - v.scroll.Size().Height
	v.scroll.ScrollToOffset(fyne.NewPos(0, max(min(v.scroll.Offset.Y+d, end), 0)))
}

// MouseDown gives the page the keyboard, as a click in the editor does.
func (v *View) MouseDown(*desktop.MouseEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(v); c != nil {
		c.Focus(v)
	}
}
func (v *View) MouseUp(*desktop.MouseEvent) {}

// Jump scrolls to the heading a link such as #known-limits names, and says whether there is one.
func (v *View) Jump(anchor string) bool {
	for i, s := range v.rich.Segments {
		t, ok := s.(*widget.TextSegment)
		if !ok || t.Inline() || !t.Style.TextStyle.Bold || slug(t.Text) != strings.ToLower(anchor) {
			continue
		}
		above := widget.NewRichText(v.rich.Segments[:i]...) // as high as what stands over the heading
		above.Wrapping = v.rich.Wrapping
		above.Resize(v.rich.Size())
		v.scroll.ScrollToOffset(fyne.NewPos(0, above.MinSize().Height))
		return true
	}
	return false
}

// slug is the name a heading has in a link, as GitHub makes it.
func slug(heading string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(heading) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// page puts the text in the middle, no wider than lineWidth.
type page struct{ v *View }

func (p *page) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	w := min(s.Width-2*theme.Space6, lineWidth)
	p.v.width = w - 2*cellInset() // a table asks before it is laid out how high it will be
	objs[0].Move(fyne.NewPos((s.Width-w)/2, theme.Space4))
	objs[0].Resize(fyne.NewSize(w, s.Height-theme.Space4-theme.Space6))
}

func (p *page) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return objs[0].MinSize().AddWidthHeight(2*theme.Space6, theme.Space4+theme.Space6)
}

// Segments are the segments shown; for tests.
func (v *View) Segments() []widget.RichTextSegment { return v.rich.Segments }

func (v *View) CreateRenderer() fyne.WidgetRenderer {
	bg := kit.NewSurface(kit.Base, nil)
	return widget.NewSimpleRenderer(container.NewStack(bg, v.scroll))
}
