package shell

import (
	"context"
	"fmt"
	"image/color"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/crash"
	"github.com/obstinix/PyxForge/internal/runfile"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// The Debugger and Variables panels show the program debugged on this machine (hostdebug.go):
// its state and controls, its call stack, GDB's own commands, and the arguments and locals of
// the chosen frame.

type debugPanels struct {
	h *hostDebugger

	state                       *kit.Text
	run                         *kit.IconButton // Continue, or Pause while it runs
	over, into, out, again, end *kit.IconButton
	stack                       *widget.List
	stackHead                   *kit.Text
	output                      *outputView
	outputBox                   *fyne.Container
	input                       *kit.Field
	above, below                *fyne.Container   // what stands over the calls and under them
	session                     fyne.CanvasObject // all of the above
	body                        *fyne.Container   // session, or why there is none

	vars     *widget.List
	detail   *kit.Text // the type of the row last chosen
	varsFull fyne.CanvasObject
	varsFoot fyne.CanvasObject
	varsBody *fyne.Container
	tree     []*varNode
	shown    []*varNode     // tree as rows
	parts    map[string]int // the open rows by path, and how many of their parts are read
	last     map[string]string
	lastFunc string
	changed  map[string]bool
	changeAt time.Time
	fade     *fyne.Animation
}

const (
	debuggerIdle = "Debug Current File runs a C, C++ or Rust program under GDB and shows its call stack here."
	varsIdle     = "The arguments and locals of the chosen call, while a C, C++ or Rust program is paused."
)

func (s *Shell) buildDebugPanels() {
	h := &hostDebugger{s: s}
	v := &debugPanels{h: h, parts: map[string]int{}}
	s.host, h.view = h, v

	v.state = kit.NewText("", kit.Strong, kit.Primary)
	v.run = headerButton(icons.Play, "", func() {
		if h.state == hostRunning {
			h.pause()
		} else {
			h.cont()
		}
	})
	v.over = headerButton(icons.StepOver, "Step Over", func() { h.stepOver() })
	v.into = headerButton(icons.StepInto, "Step Into", func() { h.stepInto() })
	v.out = headerButton(icons.StepOut, "Step Out", func() { h.stepOut() })
	v.again = headerButton(icons.Refresh, "Restart", func() { s.cmds.Run("debug.restart") })
	v.end = headerButton(icons.Square, "Stop Debugging", func() { s.cmds.Run("debug.stop") })
	bar := container.NewHBox(v.run, v.over, v.into, v.out, layout.NewSpacer(), v.again, v.end)

	v.stackHead = kit.NewText("Call stack", kit.Label, kit.Tertiary)
	v.stack = widget.NewList(func() int { return len(h.frames) }, newFrameRow, v.frameRow)
	v.stack.HideSeparators = true
	v.stack.OnSelected = func(i widget.ListItemID) {
		v.stack.UnselectAll()
		h.selectFrame(i)
	}
	v.output = newOutputView(s, 2000)
	v.outputBox = container.New(&tall{h: 96}, v.output.Widget())
	v.outputBox.Hide()
	v.input = kit.NewField()
	v.input.SetPlaceHolder("GDB command")
	v.input.OnSubmitted = func(line string) {
		v.input.SetText("")
		h.console(line)
	}
	pad := func(top, bottom float32, o fyne.CanvasObject) fyne.CanvasObject {
		return container.New(layout.NewCustomPaddedLayout(top, bottom, panelInset, panelInset), o)
	}
	rows := func(o ...fyne.CanvasObject) *fyne.Container {
		return container.New(layout.NewCustomPaddedVBoxLayout(0), o...)
	}
	// The buttons' icons begin where the text does, so the buttons themselves begin before it.
	v.above = rows(pad(theme.Space2, theme.Space1, v.state),
		container.New(layout.NewCustomPaddedLayout(0, theme.Space1, theme.Space2, theme.Space2), bar), kit.NewRule(false),
		pad(theme.Space2, theme.Space1, v.stackHead))
	v.below = rows(v.outputBox, pad(theme.Space1, theme.Space2, v.input))
	v.session = container.New(debuggerLayout{}, v.above, v.stack, v.below)
	v.body = container.NewStack(placeholder(icons.Bug, "Nothing is being debugged", debuggerIdle))

	v.vars = widget.NewList(func() int { return len(v.shown) }, newVarRow, v.varRow)
	v.vars.HideSeparators = true
	v.vars.OnSelected = func(i widget.ListItemID) {
		v.vars.UnselectAll()
		if i < len(v.shown) {
			v.choose(v.shown[i])
		}
	}
	v.detail = kit.NewText("", kit.Mono, kit.Tertiary)
	v.detail.TextSize = theme.TextSmall
	v.detail.Fit = true
	v.varsFoot = pad(theme.Space1, theme.Space1, v.detail)
	v.varsFull = container.NewBorder(container.New(&tall{h: theme.Space1}, layout.NewSpacer()), v.varsFoot, nil, nil, v.vars)
	v.varsBody = container.NewStack(placeholder(icons.Variable, "No variables", varsIdle))

	s.registerPanel(&panel{id: "debugger", icon: icons.Bug, home: areaRight, host: true,
		item: container.NewTabItem("Debugger", v.body), full: v.full}, true)
	s.registerPanel(&panel{id: "variables", icon: icons.Variable, home: areaRight, host: true,
		item: container.NewTabItem("Variables", v.varsBody), full: func() float32 {
			if len(v.shown) == 0 {
				return 0
			}
			return float32(len(v.shown))*(debugRowH+listGap) + v.varsFoot.MinSize().Height + 2*theme.Space1
		}}, true)
	v.sync()
}

// debugRowH is the height of a call and of a variable.
const debugRowH float32 = 20

// full is the height that shows the controls, every call and the GDB line, 0 with no session.
func (v *debugPanels) full() float32 {
	if len(v.body.Objects) != 1 || v.body.Objects[0] != v.session {
		return 0
	}
	return v.above.MinSize().Height + float32(max(len(v.h.frames), 1))*(debugRowH+listGap) + v.below.MinSize().Height
}

// debuggerLayout puts the calls between the controls over them and the GDB line, which stands right
// under the last call, and not at the foot of a panel with room to spare.
type debuggerLayout struct{}

func (debuggerLayout) Layout(o []fyne.CanvasObject, s fyne.Size) {
	above, stack, below := o[0], o[1].(*widget.List), o[2]
	a, b := above.MinSize().Height, below.MinSize().Height
	h := max(s.Height-a-b, 0)
	if n := stack.Length(); n > 0 {
		h = min(h, float32(n)*(debugRowH+listGap))
	}
	above.Move(fyne.NewPos(0, 0))
	above.Resize(fyne.NewSize(s.Width, a))
	stack.Move(fyne.NewPos(0, a))
	stack.Resize(fyne.NewSize(s.Width, h))
	below.Move(fyne.NewPos(0, a+h))
	below.Resize(fyne.NewSize(s.Width, b))
}

func (debuggerLayout) MinSize(o []fyne.CanvasObject) fyne.Size {
	a, b := o[0].MinSize(), o[2].MinSize()
	return fyne.NewSize(max(a.Width, b.Width), a.Height+b.Height+debugRowH+listGap)
}

// tall gives its object a height: exactly h, or at least h.
type tall struct {
	h     float32
	least bool
}

func (l *tall) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	for _, o := range objs {
		o.Resize(s)
	}
}

func (l *tall) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := objs[0].MinSize()
	if !l.least {
		m.Height = 0
	}
	return fyne.NewSize(m.Width, max(m.Height, l.h))
}

// swap shows o in a panel's box, and lays the sidebar out again: an empty state and a list take
// different heights.
func (v *debugPanels) swap(box *fyne.Container, o fyne.CanvasObject) {
	if len(box.Objects) == 1 && box.Objects[0] == o {
		return
	}
	box.Objects = []fyne.CanvasObject{o}
	box.Refresh()
	v.h.s.restack()
}

// sync shows the session's state and what can be done in it.
func (v *debugPanels) sync() {
	h := v.h
	if h.active() {
		v.swap(v.body, v.session)
	}
	if v.state.Text != h.title() {
		v.state.SetText(h.title())
	}
	keyed := h.s.withKey
	if h.state == hostRunning {
		v.run.Icon, v.run.Label = icons.Pause, keyed("Pause", "debug.pause")
	} else {
		v.run.Icon, v.run.Label = icons.Play, keyed("Continue", "debug.continue")
	}
	v.over.Label = keyed("Step Over", "debug.nextInstruction")
	v.into.Label = keyed("Step Into", "debug.stepInstruction")
	v.out.Label = keyed("Step Out", "debug.stepOut")
	why := "nothing is being debugged"
	switch h.state {
	case hostStarting:
		why = "the program is starting"
	case hostRunning:
		why = "the program is running; pause it first"
	}
	stopped := h.state == hostStopped
	v.run.Allow(stopped || h.state == hostRunning, why)
	v.run.Refresh() // its icon may have changed though whether it works has not
	for _, b := range []*kit.IconButton{v.over, v.into, v.out} {
		b.Allow(stopped, why)
	}
	v.end.Allow(h.active(), why)
	v.again.Allow(h.again != nil, "nothing was debugged yet")
	h.s.syncButtons()
	switch {
	case h.state == hostRunning:
		v.stackHead.SetText("Call stack: shown when the program pauses")
	case len(h.frames) == maxFrames:
		v.stackHead.SetText(fmt.Sprintf("Call stack: the innermost %d calls", maxFrames))
	default:
		v.stackHead.SetText("Call stack")
	}
	if h.state == hostRunning || h.state == hostStarting {
		h.frames = nil
		v.tree, v.shown = nil, nil
		v.vars.Refresh()
	}
	v.stack.Refresh()
	v.session.Refresh()
	h.s.restack()
	if h.frame < len(h.frames) {
		v.stack.ScrollTo(h.frame)
	}
}

// ended says in both panels that there is no program now, and why.
func (v *debugPanels) ended(why string) {
	if why == "" {
		return // another takes its place
	}
	text := why + " Debug Current File starts it again."
	if v.h.again == nil {
		text = why
	}
	v.swap(v.body, placeholderAction(icons.Bug, "Not debugging", text, "Debug Again", func() { v.h.s.cmds.Run("debug.restart") }))
	v.noVars(varsIdle)
	v.parts, v.last = map[string]int{}, nil
	v.output.Clear()
	v.outputBox.Hide()
}

func (v *debugPanels) noVars(why string) {
	v.tree, v.shown = nil, nil
	v.swap(v.varsBody, placeholder(icons.Variable, "No variables", why))
}

// elsewhere says that a program runs under a debugger in the Terminal, where its own commands
// go, and what they are for calls and variables.
func (v *debugPanels) elsewhere(name string, plan runfile.Plan) {
	tool, how := "its debugger", ""
	switch plan.Run.Tool {
	case "gdb":
		v.swap(v.body, placeholder(icons.Terminal, name+" runs under GDB in the Terminal",
			"Type GDB's commands there. Debug Current File shows the call stack and variables here instead."))
		v.noVars("GDB is in the Terminal for this program: info args and info locals list its values.")
		return
	case "node":
		tool, how = "node inspect", "bt lists the calls and exec name shows a value."
	case "dlv":
		tool, how = "Delve", "stack lists the calls and locals shows the values."
	case "jdb":
		tool, how = "jdb", "where lists the calls and locals shows the values."
	default:
		tool, how = "pdb", "w lists the calls and p name shows a value."
	}
	v.swap(v.body, placeholder(icons.Terminal, name+" runs under "+tool,
		"PyxForge shows calls and variables for C, C++ and Rust, not for "+plan.Language+". In the Terminal, "+how))
	v.noVars("PyxForge does not read " + plan.Language + " variables. In " + tool + ", in the Terminal, " + how)
}

// say shows a line or more of GDB's in the Debugger panel.
func (v *debugPanels) say(text string) {
	for _, l := range strings.Split(text, "\n") {
		v.output.AddNow(l)
	}
	if !v.outputBox.Visible() {
		v.outputBox.Show()
		v.session.Refresh()
	}
}

// --- The call stack

func newFrameRow() fyne.CanvasObject {
	mark := kit.NewText("", kit.Mono, kit.Accent)
	name := kit.NewText("", kit.Mono, kit.Primary)
	name.TextSize = theme.TextSmall
	at := kit.NewText("", kit.Mono, kit.Tertiary)
	at.TextSize = theme.TextSmall
	mark.TextSize, name.Fit = theme.TextSmall, true
	return container.New(frameLayout{}, name, mark, at)
}

// frameLayout places a call: its mark in the space before the text, its name, and where it is at the
// right.
type frameLayout struct{}

func (frameLayout) Layout(o []fyne.CanvasObject, s fyne.Size) {
	place := func(o fyne.CanvasObject, x, w float32) {
		h := o.MinSize().Height
		o.Move(fyne.NewPos(x, (s.Height-h)/2))
		o.Resize(fyne.NewSize(max(w, 0), h))
	}
	place(o[1], (panelInset-o[1].MinSize().Width)/2, panelInset)
	w := o[2].MinSize().Width
	place(o[2], s.Width-panelInset-w, w)
	place(o[0], panelInset, s.Width-2*panelInset-w-theme.Space2)
}

func (frameLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(2*panelInset+80, debugRowH)
}

func (v *debugPanels) frameRow(i widget.ListItemID, o fyne.CanvasObject) {
	if i >= len(v.h.frames) {
		return
	}
	f := v.h.frames[i]
	row := o.(*fyne.Container)
	name, mark, at := row.Objects[0].(*kit.Text), row.Objects[1].(*kit.Text), row.Objects[2].(*kit.Text)
	mark.SetText("")
	if i == v.h.frame {
		mark.SetText("▶")
	}
	fn := f.Func
	if fn == "" || fn == "??" {
		fn = fmt.Sprintf("0x%x", f.Addr)
	}
	name.Role = kit.Primary
	at.SetText("no source")
	if f.File != "" {
		at.SetText(fmt.Sprintf("%s:%d", filepath.Base(filepath.FromSlash(f.File)), f.Line))
	} else {
		name.Role = kit.Tertiary
	}
	name.SetText(fn)
	row.Refresh() // the texts changed width: lay the row out again
}

// --- Variables

// show replaces the variables, tinting the values that differ from the last stop's in the same
// function.
func (v *debugPanels) show(tree []*varNode, err error) {
	switch {
	case err != nil:
		v.noVars("GDB cannot read them here: " + err.Error())
		return
	case len(tree) == 0:
		v.noVars("This call has no arguments or locals GDB can show. Code built without debug information has none.")
		return
	}
	fn := ""
	if v.h.frame < len(v.h.frames) {
		fn = v.h.frames[v.h.frame].Func
	}
	now := map[string]string{}
	v.changed = map[string]bool{}
	walkVars(tree, func(n *varNode) {
		now[n.path] = n.Value
		if old, ok := v.last[n.path]; ok && old != n.Value && fn == v.lastFunc {
			v.changed[n.path] = true
		}
	})
	v.last, v.lastFunc, v.tree = now, fn, tree
	v.detail.SetText("")
	v.rows()
	v.swap(v.varsBody, v.varsFull)
	if len(v.changed) == 0 {
		return
	}
	v.changeAt = time.Now()
	if v.fade != nil {
		v.fade.Stop()
	}
	if kit.ReduceMotion == nil || !kit.ReduceMotion() {
		v.fade = fyne.NewAnimation(changedFade, func(float32) { v.vars.Refresh() })
		v.fade.Start()
	}
}

func walkVars(nodes []*varNode, f func(*varNode)) {
	for _, n := range nodes {
		f(n)
		if n.open {
			walkVars(n.kids, f)
		}
	}
}

// rows lists the tree's open rows again.
func (v *debugPanels) rows() {
	v.shown = v.shown[:0]
	var add func(nodes []*varNode)
	add = func(nodes []*varNode) {
		for _, n := range nodes {
			v.shown = append(v.shown, n)
			if !n.open {
				continue
			}
			add(n.kids)
			switch note := (&varNode{path: n.path, depth: n.depth + 1}); {
			case n.err != nil:
				note.err = n.err
				v.shown = append(v.shown, note)
			case n.more:
				note.more = true
				v.shown = append(v.shown, note)
			}
		}
	}
	add(v.tree)
	v.vars.Refresh()
	v.h.s.restack()
}

// opened is the open rows by path, and how many parts each has read.
func (v *debugPanels) opened() map[string]int {
	m := make(map[string]int, len(v.parts))
	for k, n := range v.parts {
		m[k] = n
	}
	return m
}

// choose opens or closes a row with parts, reads more parts at a "more" row, and shows the
// type of any.
func (v *debugPanels) choose(n *varNode) {
	switch {
	case n.Name == "" && n.more:
		walkVars(v.tree, func(o *varNode) {
			if o.path == n.path {
				v.parts[o.path] += partsAtOnce
				v.h.expand(o, v.parts[o.path])
			}
		})
		return
	case n.Name == "":
		return
	case n.More && n.open:
		n.open = false
		delete(v.parts, n.path)
		v.rows()
	case n.More:
		v.parts[n.path] = partsAtOnce
		v.h.expand(n, partsAtOnce)
	}
	v.detail.SetText(n.Name + ": " + n.Type)
}

func newVarRow() fyne.CanvasObject {
	tint := canvas.NewRectangle(color.Transparent)
	tint.CornerRadius = theme.RadiusControl
	indent := container.New(&fixedWidth{}, layout.NewSpacer())
	icon := kit.NewIcon(icons.ChevronRight, kit.Tertiary)
	name := kit.NewText("", kit.Mono, kit.Primary)
	name.TextSize = theme.TextSmall
	value := kit.NewText("", kit.Mono, kit.Secondary)
	value.TextSize = theme.TextSmall
	value.Fit = true
	left := container.NewHBox(indent, container.New(&fixedWidth{w: theme.Space4}, icon), name, container.New(&fixedWidth{w: theme.Space1}, layout.NewSpacer()))
	return container.New(&tall{h: debugRowH, least: true}, tint, container.New(layout.NewCustomPaddedLayout(0, 0, theme.Space1, panelInset),
		container.NewBorder(nil, nil, left, nil, value)))
}

func (v *debugPanels) varRow(i widget.ListItemID, o fyne.CanvasObject) {
	if i >= len(v.shown) {
		return
	}
	n := v.shown[i]
	st := o.(*fyne.Container)
	tint := st.Objects[0].(*canvas.Rectangle)
	b := st.Objects[1].(*fyne.Container).Objects[0].(*fyne.Container)
	value, left := b.Objects[0].(*kit.Text), b.Objects[1].(*fyne.Container)
	indent, icon, name := left.Objects[0].(*fyne.Container), left.Objects[1].(*fyne.Container).Objects[0].(*kit.Icon), left.Objects[2].(*kit.Text)
	indent.Layout.(*fixedWidth).w = float32(n.depth) * theme.Space3
	icon.Name = icons.ChevronRight
	if n.open {
		icon.Name = icons.ChevronDown
	}
	if n.More {
		icon.Show()
	} else {
		icon.Hide()
	}
	icon.Refresh()
	name.Role, value.Role = kit.Primary, kit.Secondary
	switch {
	case n.Name == "" && n.err != nil:
		name.SetText("")
		value.SetText("not readable: " + n.err.Error())
	case n.Name == "":
		name.Role = kit.Accent
		name.SetText("Show more")
		value.SetText("")
	default:
		name.SetText(n.Name)
		value.SetText(valueText(n))
	}
	left.Refresh()
	b.Refresh() // the texts changed width: lay the row out again
	tint.FillColor = color.Transparent
	if v.changed[n.path] && n.Name != "" {
		value.Role = kit.Primary
		c := theme.Current().Accent.Selection
		rest := 1 - float64(time.Since(v.changeAt))/float64(changedFade)
		if kit.ReduceMotion != nil && kit.ReduceMotion() {
			rest = 1 // no fade: the tint stays until the next stop
		}
		c.A = uint8(float64(c.A) * max(rest, 0))
		tint.FillColor = c
	}
	value.Refresh()
	tint.Refresh()
}

// valueText is a row's value: GDB's, or the type for what is only the sum of its parts, which
// GDB writes as {...} or [4].
func valueText(n *varNode) string {
	val := strings.Join(strings.Fields(n.Value), " ")
	if n.More && (val == "" || val == "{...}" || (strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]"))) {
		return n.Type
	}
	return val
}

// --- Watch

// evaluator reads expressions from what is paused: the program debugged on this machine, else
// the machine in QEMU; nil when neither is.
func (s *Shell) evaluator() func(context.Context, string) (string, error) {
	if f := s.host.evaluate(); f != nil {
		return f
	}
	if m := s.mach; m != nil && m.dbg != nil && m.paused {
		return m.dbg.Evaluate
	}
	return nil
}

// refreshWatch reads every watched expression from what is paused, on a worker; with nothing
// paused the values say so.
func (s *Shell) refreshWatch() {
	if s.watchList == nil {
		return
	}
	exprs := slices.Clone(s.watches)
	rows := make([]listRow, len(exprs))
	for i, e := range exprs {
		rows[i] = listRow{title: e, detail: "not read: no paused debug session", icon: icons.Bug}
	}
	s.watchList.set(rows)
	s.watchGen++
	gen, eval := s.watchGen, s.evaluator()
	if eval == nil || len(exprs) == 0 {
		return
	}
	crash.Go("Watch", func() {
		values := make([]string, len(exprs))
		for i, e := range exprs {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			v, err := eval(ctx, e)
			cancel()
			if err != nil {
				v = "error: " + err.Error()
			}
			values[i] = v
		}
		s.dispatch(func() {
			if s.watchGen != gen {
				return // a later stop, or another list
			}
			for i := range rows {
				rows[i].detail = values[i]
			}
			s.watchList.set(rows)
		})
	})
}
