package termview

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/obstinix/PyxForge/internal/term"
	"github.com/obstinix/PyxForge/internal/ui/theme"
	"github.com/obstinix/PyxForge/internal/vt"
)

// command writes one integrated command onto a screen; exit < 0 leaves it running.
func command(s *vt.Screen, cmd, out string, exit int) {
	fmt.Fprintf(s, "\x1b]133;A\x07$ \x1b]133;B\x07%s\r\n\x1b]133;C\x07%s", cmd, out)
	if exit >= 0 {
		fmt.Fprintf(s, "\x1b]133;D;%d\x07", exit)
	}
}

func rects(v *View) []*canvas.Rectangle {
	var out []*canvas.Rectangle
	for _, o := range test.WidgetRenderer(v).Objects() {
		if r, ok := o.(*canvas.Rectangle); ok {
			out = append(out, r)
		}
	}
	return out
}

func joined(v *View) string {
	var b []string
	for _, tx := range texts(v) {
		b = append(b, tx.Text)
	}
	return strings.Join(b, "|")
}

// TestBlockBars: each block gets a bar in the gutter, success, error or accent while it runs.
func TestBlockBars(t *testing.T) {
	v, scr, _, _ := setup(t)
	v.BlocksOn = true
	command(scr, "true", "", 0)
	command(scr, "false", "", 1)
	command(scr, "sleep", "", -1)
	v.Refresh()
	tk := theme.Current()
	seen := map[string]bool{}
	for _, r := range rects(v) {
		if r.Position().X == LineX && r.Size().Width == LineW {
			switch r.FillColor {
			case tk.Status.Success:
				seen["ok"] = true
			case tk.Status.Error:
				seen["failed"] = true
			case tk.Text.Secondary:
				seen["running"] = true
			}
		}
	}
	if len(seen) != 3 || len(v.Blocks()) != 3 {
		t.Errorf("bars %v, blocks %d", seen, len(v.Blocks()))
	}
	v.BlocksOn = false
	v.Refresh()
	for _, r := range rects(v) {
		if r.Position().X == LineX && r.Size().Width == LineW {
			t.Fatal("a bar is drawn with blocks off")
		}
	}
}

// TestCollapseAndHeader: hovering a block shows its header; Collapse folds it into one summary
// line and Expand opens it; Copy Command and Copy Output copy; Rerun types the command again.
func TestCollapseAndHeader(t *testing.T) {
	v, scr, in, a := setup(t)
	v.BlocksOn = true
	command(scr, "make", "one\r\ntwo\r\n", 2)
	command(scr, "ls", "", -1)
	v.Refresh()
	cell := v.CellSize()
	v.HoverAt(origin().AddXY(cell.Width, cell.Height/2)) // the first row: make's prompt
	b, ok := v.HoveredBlock()
	if !ok || b.Command != "make" || !v.bar.shown {
		t.Fatalf("hovered %+v %v, bar shown %v", b, ok, v.bar.shown)
	}
	if got, _ := statusText(v.bar.block); !strings.HasPrefix(got, "exit 2 · ") {
		t.Errorf("the bar says %q", got)
	}
	v.CopyCommand(b)
	if a.Clipboard().Content() != "make" {
		t.Errorf("Copy Command: %q", a.Clipboard().Content())
	}
	v.CopyOutput(b)
	if a.Clipboard().Content() != "one\ntwo" {
		t.Errorf("Copy Output: %q", a.Clipboard().Content())
	}
	v.ToggleCollapse(b)
	if got := joined(v); !strings.Contains(got, "▸ make · ") || !strings.Contains(got, "exit 2") || strings.Contains(got, "one") {
		t.Errorf("collapsed: %s", got)
	}
	if v.TopLine() != b.PromptLine {
		t.Errorf("top line %d", v.TopLine())
	}
	v.ToggleCollapse(b)
	if !strings.Contains(joined(v), "one") {
		t.Error("Expand did not open the block")
	}
	v.Rerun(b)
	if (*in)[len(*in)-1] != "make\r" {
		t.Errorf("Rerun typed %q", (*in)[len(*in)-1])
	}
	var sent string
	v.OnSendToProblems = func(b term.Block, out string) { sent = b.Command + ":" + out }
	v.HoverAt(origin().AddXY(cell.Width, cell.Height/2))
	press(v, "Send to Problems")
	if sent != "make:one\ntwo" {
		t.Errorf("Send to Problems sent %q", sent)
	}
}

// press clicks an action of the bar, as the pointer does: it moves onto it, and the bar stays.
func press(v *View, label string) {
	for k := range v.bar.actions {
		if v.barLabel(k) != label {
			continue
		}
		at := v.bar.pos.AddXY((float32(k)+0.5)*barH, barH/2)
		e := &desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: at}, Button: desktop.MouseButtonPrimary}
		v.HoverAt(at)
		v.MouseDown(e)
		v.MouseUp(e)
		return
	}
}

// TestNoBlocksOnAFullScreenProgram: vim's screen shows vim, and nothing of the commands under it.
func TestNoBlocksOnAFullScreenProgram(t *testing.T) {
	v, scr, _, _ := setup(t)
	v.BlocksOn = true
	command(scr, "make", "one\r\ntwo\r\nthree\r\nfour\r\nfive\r\nsix\r\n", 2)
	command(scr, "vim", "\x1b[?1049h\x1b[2J\x1b[Hthe file", -1)
	v.Refresh()
	v.HoverAt(origin().AddXY(1, 1))
	for _, r := range rects(v) {
		if r.Position().X == LineX {
			t.Error("a command's line is drawn over vim")
		}
	}
	if len(v.Blocks()) != 0 || v.sticky != 0 || v.bar.shown {
		t.Errorf("over vim: %d commands, pinned %d, bar %v", len(v.Blocks()), v.sticky, v.bar.shown)
	}
	fmt.Fprint(scr, "\x1b[?1049l")
	v.Refresh()
	if len(v.Blocks()) != 2 {
		t.Errorf("after vim: %d commands", len(v.Blocks()))
	}
}

// TestStickyHeader: scrolled into a long block's output, its command stays pinned at the top.
func TestStickyHeader(t *testing.T) {
	v, scr, _, _ := setup(t)
	v.BlocksOn = true
	var out strings.Builder
	for i := range 30 {
		fmt.Fprintf(&out, "line %d\r\n", i)
	}
	command(scr, "seq 30", out.String(), 0)
	command(scr, "x", "", -1)
	v.ScrollBy(10)
	if v.sticky == 0 || !strings.Contains(joined(v), "$ seq 30") {
		t.Errorf("no pinned command: sticky %d, %s", v.sticky, joined(v))
	}
}

// TestJumpPrompt: Ctrl+Shift+Up and Down move between the commands' prompts.
func TestJumpPrompt(t *testing.T) {
	v, scr, _, _ := setup(t)
	v.BlocksOn = true
	for i := range 4 {
		command(scr, fmt.Sprintf("c%d", i), "a\r\nb\r\nc\r\n", 0)
	}
	command(scr, "now", "", -1)
	bs := v.Blocks()
	above := func(ln int) int { // the last prompt above line ln
		p := -1
		for _, b := range bs {
			if b.PromptLine < ln {
				p = b.PromptLine
			}
		}
		return p
	}
	start := v.TopLine()
	first := above(start)
	if !v.JumpPrompt(-1) || v.TopLine() != first {
		t.Fatalf("up from line %d: top %d, want %d", start, v.TopLine(), first)
	}
	v.JumpPrompt(-1)
	if want := above(first); v.TopLine() != want {
		t.Errorf("up twice: top %d, want %d", v.TopLine(), want)
	}
	v.JumpPrompt(1)
	if v.TopLine() != first {
		t.Errorf("down: top %d, want %d", v.TopLine(), first)
	}
}

// TestSearchOutput: matches across the history, counted, highlighted, stepped through.
func TestSearchOutput(t *testing.T) {
	v, scr, _, _ := setup(t)
	for i := range 20 {
		fmt.Fprintf(scr, "row %d error here\r\n", i)
	}
	if n := v.SetSearch("ERROR", false); n != 20 {
		t.Fatalf("%d matches", n)
	}
	if v.SetSearch("ERROR", true) != 0 {
		t.Error("Match case found ERROR in lower case")
	}
	v.SetSearch("row 3 ", false)
	if at, n := v.NextMatch(1); at != 1 || n != 1 {
		t.Errorf("match %d of %d", at, n)
	}
	if at := v.matches[0][0].Line; v.TopLine() > at || v.TopLine()+6 <= at {
		t.Errorf("the match on line %d is not on view (top %d)", at, v.TopLine())
	}
}

// TestLinks: path:line in output is a link when the resolver accepts it; Ctrl+click opens it.
func TestLinks(t *testing.T) {
	v, scr, _, _ := setup(t)
	v.BlocksOn = true
	fmt.Fprintf(scr, "\x1b]7;file://h/proj\x07")
	command(scr, "cc", "src/main.c:12:5: error\r\n/etc/passwd:1: no\r\n", 1)
	var cwds []string
	v.ResolveLink = func(cwd, p string) (string, bool) {
		cwds = append(cwds, cwd)
		return "/proj/" + p, p == "src/main.c"
	}
	var opened string
	v.OnOpenLink = func(p string, line, col int) { opened = fmt.Sprintf("%s:%d:%d", p, line, col) }
	v.Refresh()
	if got := v.Links(); len(got) != 1 || got[0] != "/proj/src/main.c:12:5" {
		t.Fatalf("links %v", got)
	}
	if len(cwds) == 0 || cwds[0] == "" {
		t.Errorf("the resolver was not given the block's folder: %v", cwds)
	}
	l := v.links[0]
	cell := v.CellSize()
	at := origin().AddXY(float32(l.from)*cell.Width+1, float32(l.row)*cell.Height+1)
	v.HoverAt(at)
	if v.Cursor() != desktop.PointerCursor {
		t.Error("no pointer over a link")
	}
	v.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: at}, Button: desktop.MouseButtonPrimary, Modifier: fyne.KeyModifierControl})
	if opened != "/proj/src/main.c:12:5" {
		t.Errorf("Ctrl+click opened %q", opened)
	}
}

func TestFormatDuration(t *testing.T) {
	for d, want := range map[string]string{"32ms": "32 ms", "400ms": "0.4 s", "2.4s": "2.4 s", "42s": "42 s", "65s": "1 m 05 s"} {
		dd, _ := parseDur(d)
		if got := FormatDuration(dd); got != want {
			t.Errorf("%s: %q", d, got)
		}
	}
}

func parseDur(s string) (d time.Duration, err error) { return time.ParseDuration(s) }

// TestCurrentBlock: keyboard actions act on the last command that ended, or, after moving up
// with Ctrl+Shift+Up, on the command at the top of the view.
func TestCurrentBlock(t *testing.T) {
	v, scr, _, _ := setup(t)
	v.BlocksOn = true
	for i := range 4 {
		command(scr, fmt.Sprintf("c%d", i), "a\r\nb\r\nc\r\n", 0)
	}
	command(scr, "running", "", -1)
	if b, ok := v.CurrentBlock(); !ok || b.Command != "c3" {
		t.Fatalf("at the end: %+v", b)
	}
	v.JumpPrompt(-1)
	v.JumpPrompt(-1)
	top := v.TopLine()
	if b, ok := v.CurrentBlock(); !ok || b.PromptLine != top {
		t.Errorf("after moving up: %q (prompt %d), top %d", b.Command, b.PromptLine, top)
	}
}

// TestStatusHidesNoText: how a command ended, and its bar, stand where nothing is written. A command
// that fills its line has no status; the bar of one whose lines are all full stands over it.
func TestStatusHidesNoText(t *testing.T) {
	v, scr, _, _ := setup(t) // 40 columns
	v.BlocksOn = true
	full := strings.Repeat("x", 36)
	command(scr, "ls", "short\r\n", 0)
	command(scr, "echo "+full[:33], full+"\r\n", 1)
	v.Refresh()
	cell := v.CellSize()
	free := func(at fyne.Position, size fyne.Size) bool { // nothing is written under it
		for _, o := range test.WidgetRenderer(v).Objects() {
			tx, ok := o.(*canvas.Text)
			if !ok || tx.TextSize != v.textSize || strings.TrimSpace(tx.Text) == "" {
				continue
			}
			p, w := tx.Position(), float32(len([]rune(strings.TrimRight(tx.Text, " "))))*cell.Width
			if at.X < p.X+w && p.X < at.X+size.Width && at.Y+2 < p.Y+cell.Height && p.Y+2 < at.Y+size.Height {
				return false
			}
		}
		return true
	}
	statuses := 0
	for _, o := range test.WidgetRenderer(v).Objects() {
		if r, ok := o.(*canvas.Rectangle); ok && r.CornerRadius == theme.RadiusControl {
			statuses++
			if !free(r.Position(), r.Size()) {
				t.Errorf("a status at %v covers text", r.Position())
			}
		}
	}
	if statuses != 1 {
		t.Errorf("%d statuses, want one: the second command fills its line", statuses)
	}
	v.HoverAt(origin().AddXY(cell.Width, 1.5*cell.Height)) // the output of ls
	if !v.bar.shown || v.bar.block.Command != "ls" || !free(v.bar.pos, v.bar.size) {
		t.Errorf("the bar of ls at %v, %v covers text", v.bar.pos, v.bar.size)
	}
	v.HoverAt(origin().AddXY(cell.Width, 3.5*cell.Height)) // the full lines
	if !v.bar.shown || v.bar.block.Exit != 1 {
		t.Errorf("no bar for the command with full lines: %+v", v.bar.block)
	}
}

// TestResizeKeepsTheView: when long lines are wrapped anew, a view scrolled back stays on its line, a
// selection and the matches of a search stay on their text, and a command's lines stay its own.
func TestResizeKeepsTheView(t *testing.T) {
	v, scr, _, a := setup(t)
	v.BlocksOn = true
	for i := range 12 {
		command(scr, fmt.Sprintf("c%d", i), strings.Repeat(fmt.Sprintf("long%d ", i), 12)+"\r\n", 0)
	}
	v.Refresh()
	v.scrollToLine(v.Blocks()[5].PromptLine, true)
	v.SetSearch("long7", false)
	n := len(v.matches)
	v.NextMatch(-1)
	at := v.matchAt
	v.scrollToLine(v.Blocks()[5].PromptLine, true)
	l := v.Blocks()[5].PromptLine
	v.selA, v.selB = vt.Pos{Line: l, Col: 2}, vt.Pos{Line: l + 1, Col: 5}
	want := v.SelectedText()
	cell := v.CellSize()
	for _, cols := range []float32{23, 61, 9, 40} {
		v.Resize(fyne.NewSize(cell.Width*cols+2*Inset+1, v.Size().Height))
		if c, _ := scr.Size(); c != int(cols) {
			t.Fatalf("%d columns, want %v", c, cols)
		}
		text, _ := scr.LineText(v.TopLine())
		if !strings.Contains(text, "c5") {
			t.Errorf("%v columns: %q is at the top", cols, text)
		}
		if got := v.SelectedText(); got != want {
			t.Errorf("%v columns: selected %q, want %q", cols, got, want)
		}
		if len(v.matches) != n || v.matchAt != at {
			t.Errorf("%v columns: match %d of %d, was %d of %d", cols, v.matchAt, len(v.matches), at, n)
		}
		for i, b := range v.Blocks() {
			if text, _ := scr.LineText(b.PromptLine); !strings.HasSuffix(text, fmt.Sprintf("c%d", i)) {
				t.Errorf("%v columns: command %d starts at %q", cols, i, text)
			}
			if out := term.OutputText(scr, b); !strings.HasPrefix(out, fmt.Sprintf("long%d ", i)) || strings.Contains(out, "\n") {
				t.Errorf("%v columns: command %d's output %q", cols, i, out)
			}
		}
	}
	_ = a
}
