package shell

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/obstinix/PyxForge/internal/config"
	"github.com/obstinix/PyxForge/internal/gdb"
	"github.com/obstinix/PyxForge/internal/inspect"
	"github.com/obstinix/PyxForge/internal/ui/commandpalette"
	"github.com/obstinix/PyxForge/internal/ui/hexview"
	"github.com/obstinix/PyxForge/internal/ui/icons"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/notifications"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// machineViews are the inspector's tabs: the machine's registers, flags and memory while a
// debug session is paused, and the boot image's bytes and code at any time.
type machineViews struct {
	s *Shell

	regs   *rowsView
	flags  *rowsView
	hex    *rowsView
	disasm *rowsView
	stack  *rowsView // the call stack at the last stop
	sector *mapView
	// Memory: guest memory in the hex view, read through GDB 64 KB at a time.
	memSrc    *gdbMemory
	memView   *hexview.View
	memPanel  *hexview.Panel
	memHead   *kit.Text
	memFollow *widget.Check // move to the stack at each stop
	memBody   *fyne.Container
	memEmpty  fyne.CanvasObject
	showMSR   bool         // Registers lists the model-specific registers GDB reports
	stackAt   uint64       // the stack's address at the last stop
	mode      inspect.Mode // the image listing's mode chosen with Disassemble As…; 0 follows [gdb]
	prev      map[string]uint64

	busy, again bool
}

// row is a line in an inspector view: a name, a value, and how to draw it.
type row struct {
	name, value string
	role        kit.Role // the value's colour
	mark        bool     // the current instruction
	heading     bool     // a group's title (Registers: General purpose, Segment, …)
	changed     bool     // changed at the last stop: tinted, the tint fading out
}

// changedFade is how long a changed register's tint takes to fade.
const changedFade = 1500 * time.Millisecond

// rowsView is a list of rows with a message in its place when there is nothing to show.
type rowsView struct {
	body *fyne.Container
	list *widget.List
	rows []row
	rowH float32
	top  *fyne.Container // what stands above the rows
	// swapped is told when the rows take the message's place, or the other way, and when their
	// number changes: they need different heights, so what holds the view lays it out again.
	swapped func()
	head    *kit.Note // a summary above the rows
	// onTap, when set, runs for a click on a row (Registers: copy the value).
	onTap  func(row)
	fadeAt time.Time // when the changed rows' tint began
	fade   *fyne.Animation
	frame  fyne.CanvasObject
	empty  fyne.CanvasObject
}

func newRowsView(empty fyne.CanvasObject, nameWidth float32, top fyne.CanvasObject) *rowsView {
	v := &rowsView{empty: empty}
	v.head = kit.NewNote("").Small()
	v.head.Wrapping = fyne.TextWrapWord
	v.list = widget.NewList(func() int { return len(v.rows) },
		func() fyne.CanvasObject {
			mark := kit.NewText("", kit.Mono, kit.Accent)
			name := kit.NewText("", kit.Mono, kit.Tertiary)
			value := kit.NewText("", kit.Mono, kit.Primary)
			for _, t := range []*kit.Text{mark, name, value} {
				t.TextSize = theme.TextSmall
			}
			value.Fit = true
			tint := canvas.NewRectangle(color.Transparent)
			tint.CornerRadius = theme.RadiusControl
			return container.New(&valueRow{nameWidth: nameWidth}, tint, mark, name, value)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			r := v.rows[i]
			c := o.(*fyne.Container)
			tint := c.Objects[0].(*canvas.Rectangle)
			mark, name, value := c.Objects[1].(*kit.Text), c.Objects[2].(*kit.Text), c.Objects[3].(*kit.Text)
			if r.mark {
				mark.SetText("▶")
			} else {
				mark.SetText(" ")
			}
			name.Face, name.Role = kit.Mono, kit.Tertiary
			if r.heading { // a group's title, in the interface face
				name.Face, name.Role = kit.Label, kit.Secondary
			}
			name.SetText(r.name)
			value.Role = r.role
			value.SetText(r.value)
			tint.FillColor = color.Transparent
			if r.changed {
				c := theme.Current().Accent.Selection
				left := 1 - float64(time.Since(v.fadeAt))/float64(changedFade)
				if kit.ReduceMotion != nil && kit.ReduceMotion() {
					left = 1 // no fade: the tint stays until the next stop
				}
				c.A = uint8(float64(c.A) * max(left, 0))
				tint.FillColor = c
			}
			tint.Refresh()
		})
	v.list.HideSeparators = true
	v.list.OnSelected = func(i widget.ListItemID) {
		v.list.UnselectAll()
		if v.onTap != nil && i < len(v.rows) && !v.rows[i].heading {
			v.onTap(v.rows[i])
		}
	}
	head := container.New(layout.NewCustomPaddedLayout(theme.Space1, theme.Space1, panelInset, panelInset), flushText(v.head))
	if top != nil {
		head = container.New(topFill{}, top, head)
	}
	v.top, v.rowH = head, v.list.CreateItem().MinSize().Height
	v.frame = container.New(topFill{}, head, v.list)
	v.body = container.NewStack(empty)
	return v
}

// full is the height of the summary and all rows, 0 while the message shows.
func (v *rowsView) full() float32 {
	if len(v.rows) == 0 {
		return 0
	}
	return v.top.MinSize().Height + float32(len(v.rows))*(v.rowH+listGap)
}

// set shows rows under a summary; with no rows the message returns.
func (v *rowsView) set(head string, rows []row) {
	before := len(v.rows)
	v.rows = rows
	v.head.SetText(head)
	if slices.ContainsFunc(rows, func(r row) bool { return r.changed }) {
		v.fadeAt = time.Now()
		if v.fade != nil {
			v.fade.Stop()
		}
		if kit.ReduceMotion == nil || !kit.ReduceMotion() {
			v.fade = fyne.NewAnimation(changedFade, func(float32) { v.list.Refresh() })
			v.fade.Start()
		}
	}
	v.list.Refresh()
	if len(v.body.Objects) != 1 || v.body.Objects[0] != v.frame {
		v.body.Objects = []fyne.CanvasObject{v.frame}
		v.body.Refresh()
		before = -1
	}
	if v.swapped != nil && len(rows) != before {
		v.swapped()
	}
}

// clear brings the message back.
func (v *rowsView) clear() {
	v.rows = nil
	if len(v.body.Objects) != 1 || v.body.Objects[0] != v.empty {
		v.body.Objects = []fyne.CanvasObject{v.empty}
		v.body.Refresh()
		if v.swapped != nil {
			v.swapped()
		}
	}
}

// fixedWidth gives its one object a fixed width.
type fixedWidth struct{ w float32 }

func (l *fixedWidth) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	objs[0].Resize(fyne.NewSize(l.w, s.Height))
}

func (l *fixedWidth) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(l.w, objs[0].MinSize().Height)
}

// valueRow places a row's tint, its mark, in the space before the text, its name, whose width is
// fixed so that the values line up, and its value.
type valueRow struct{ nameWidth float32 }

func (l *valueRow) Layout(o []fyne.CanvasObject, s fyne.Size) {
	o[0].Resize(s)
	place := func(o fyne.CanvasObject, x, w float32) {
		h := o.MinSize().Height
		o.Move(fyne.NewPos(x, (s.Height-h)/2))
		o.Resize(fyne.NewSize(max(w, 0), h))
	}
	place(o[1], (panelInset-o[1].MinSize().Width)/2, panelInset)
	x := panelInset
	place(o[2], x, l.nameWidth)
	if l.nameWidth > 0 {
		x += l.nameWidth + theme.Space1
	}
	place(o[3], x, s.Width-panelInset-x)
}

func (l *valueRow) MinSize(o []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(2*panelInset+l.nameWidth, o[3].MinSize().Height)
}

func (s *Shell) buildMachineViews() []*container.TabItem {
	v := &machineViews{s: s, prev: map[string]uint64{}}
	s.mviews = v
	// Each debug view says what it would show; the one Debug in QEMU is the right sidebar's
	// banner (debugbanner.go), not a button in every view.
	noSession := func(icon icons.Name, title string) fyne.CanvasObject {
		return placeholder(icon, title, "Shown when a debug session stops.")
	}
	noImage := func(icon icons.Name, title, detail string) fyne.CanvasObject {
		return placeholder(icon, title, detail)
	}
	v.regs = newRowsView(noSession(icons.CPU, "No registers"), 56, nil)
	v.flags = newRowsView(noSession(icons.Flag, "No flags"), 40, nil)
	v.hex = newRowsView(noImage(icons.Binary, "No image bytes", "Build the project to see the image it boots."), 0, nil)
	v.disasm = newRowsView(noImage(icons.List, "Nothing to disassemble", "Build the project to disassemble its image."), 64, nil)
	v.sector = newMapView(v.seekHex)
	v.regs.onTap = func(r row) {
		s.app.Clipboard().SetContent(r.value)
		s.Notify(notifications.Info, "Copied "+r.name, r.value)
	}
	v.memSrc = &gdbMemory{} // the hex view itself is made at the first stop: before one there is nothing to read
	v.memHead = kit.NewText("", kit.Body, kit.Secondary)
	v.memHead.TextSize = theme.TextSmall
	v.memFollow = widget.NewCheck("Follow the stack", func(on bool) {
		if on {
			v.followStack()
		}
	})
	v.memFollow.Checked = true
	v.memEmpty = noSession(icons.MemoryStick, "No debug session")
	v.memBody = container.NewStack(v.memEmpty)
	v.stack = newRowsView(noSession(icons.ListTree, "No call stack"), 28, nil)
	for _, r := range []*rowsView{v.regs, v.flags, v.hex, v.disasm, v.stack} {
		r.swapped = s.restack
	}
	return []*container.TabItem{
		container.NewTabItem("Registers", v.regs.body),
		container.NewTabItem("Flags", v.flags.body),
		container.NewTabItem("Hex", v.hex.body),
		container.NewTabItem("Map", v.sector.body),
		container.NewTabItem("Disasm", v.disasm.body),
		container.NewTabItem("Memory", v.memBody),
		container.NewTabItem("Stack", v.stack.body),
	}
}

// seekHex shows the Hex tab at the line holding offset, marked.
func (v *machineViews) seekHex(offset int) {
	// Select the tab first: selecting it reloads the image, which rebuilds the rows.
	v.s.showMachineTools()
	v.s.showPanel("hex")
	line := offset / 16
	if line >= len(v.hex.rows) {
		return
	}
	for i := range v.hex.rows {
		v.hex.rows[i].mark = i == line
	}
	v.hex.list.Refresh()
	v.hex.list.ScrollTo(line)
}

// gdbMemory reads the stopped machine's memory through GDB, for the hex view. The session is
// set on the UI thread at each stop and read by the view's workers.
type gdbMemory struct{ dbg atomic.Pointer[gdb.Session] }

func (g *gdbMemory) ReadAt(b []byte, off int64) (int, error) {
	d := g.dbg.Load()
	if d == nil {
		return 0, errors.New("no paused debug session")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	data, err := d.ReadMemory(ctx, uint64(off), len(b))
	n := copy(b, data)
	if err != nil && n == 0 {
		return 0, err
	}
	return n, nil
}

// stackLin is the stack's address at the last stop.
func (v *machineViews) followStack() {
	if v.memView != nil && v.stackAt > 0 && v.memFollow.Checked {
		v.memView.GoTo(int64(v.stackAt))
	}
}

// running is called when the machine runs again or stops: values read while paused go stale,
// and with no machine the session views clear.
func (v *machineViews) running() {
	if v.s.mach.inst != nil {
		if len(v.regs.rows) > 0 {
			v.regs.head.SetText("Running: values are from the last stop")
		}
		return
	}
	v.regs.clear()
	v.flags.clear()
	v.memSrc.dbg.Store(nil)
	v.memBody.Objects = []fyne.CanvasObject{v.memEmpty}
	v.memBody.Refresh()
	v.stack.clear()
	v.prev = map[string]uint64{}
	v.loadImage()
}

// machineRead is what one stop reads from GDB.
type machineRead struct {
	mode   inspect.Mode // the processor's, read from its control registers
	regs   map[string]uint64
	order  []string
	code   []byte
	start  uint64
	mem    []byte
	memAt  uint64
	memWhy string
	frames []gdb.Frame
	err    error
}

// refresh reads the stopped machine in the background and redraws the views.
func (v *machineViews) refresh() {
	m := v.s.mach
	if m.dbg == nil {
		return
	}
	if v.busy {
		v.again = true
		return
	}
	v.busy = true
	d, mode, pc := m.dbg, m.mode, m.pc
	go func() {
		snap := readSnapshot(d, mode, pc)
		for i, f := range snap.frames { // a flat binary's frames get their lines from its listing
			if f.File == "" {
				if file, line, ok := m.listingLine(f.Addr); ok {
					snap.frames[i].File, snap.frames[i].Line = file, line
				}
			}
		}
		v.s.dispatch(func() {
			v.busy = false
			if m.dbg == d && m.paused { // else it ran on, or ended, while this was read
				v.apply(snap, pc)
			}
			if v.again {
				v.again = false
				v.refresh()
			}
		})
	}()
}

func readSnapshot(d *gdb.Session, mode inspect.Mode, pc uint64) machineRead {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	snap := machineRead{regs: map[string]uint64{}}
	regs, err := d.Registers(ctx)
	if err != nil {
		snap.err = err
		return snap
	}
	for _, r := range regs {
		if n, err := strconv.ParseUint(strings.TrimPrefix(r.Value, "0x"), 16, 64); err == nil {
			snap.regs[r.Name] = n
			snap.order = append(snap.order, r.Name)
		}
	}
	mode = cpuMode(snap.regs, mode)
	snap.mode = mode
	lin := linearPC(snap.regs, mode, pc)
	snap.start, snap.code = lin, nil
	n := 96
	if mode == 16 && lin >= 0x7c00 && lin < 0x7e00 {
		snap.start, n = 0x7c00, 512 // the whole boot sector, decoded from its start
	}
	snap.code, _ = d.ReadMemory(ctx, snap.start, n)
	snap.memAt, snap.memWhy = stackAddr(snap.regs, mode), "the stack"
	snap.mem, _ = d.ReadMemory(ctx, snap.memAt, 128) // for snapshots; the Memory panel reads its own
	snap.frames, _ = d.Frames(ctx, 32)
	return snap
}

// cpuMode is the mode the processor is in, from CR0 and EFER when GDB reports them (QEMU's x86
// targets do), so the views follow a boot sector into protected mode and a Multiboot kernel
// from its 32-bit entry into long mode; without them it is the [gdb] architecture's mode.
// Long mode is taken as 64-bit code: a compatibility-mode segment would need the CS descriptor.
func cpuMode(regs map[string]uint64, configured inspect.Mode) inspect.Mode {
	cr0, ok := regs["cr0"]
	switch {
	case !ok:
		return configured
	case cr0&1 == 0: // PE clear: real mode
		return 16
	}
	if efer, ok := regs["efer"]; ok && efer&(1<<10) != 0 { // LMA: long mode active
		return 64
	}
	return 32
}

// reg reads a register by its widest name, so x86-64 and i386 targets both work.
func reg(regs map[string]uint64, names ...string) (uint64, bool) {
	for _, n := range names {
		if v, ok := regs[n]; ok {
			return v, true
		}
	}
	return 0, false
}

// linearPC is the address of the next instruction: CS*16+IP in real mode.
func linearPC(regs map[string]uint64, mode inspect.Mode, pc uint64) uint64 {
	if mode != 16 {
		return pc
	}
	ip, _ := reg(regs, "rip", "eip", "pc")
	cs, _ := reg(regs, "cs")
	return cs<<4 + ip&0xffff
}

func stackAddr(regs map[string]uint64, mode inspect.Mode) uint64 {
	sp, _ := reg(regs, "rsp", "esp", "sp")
	if mode == 16 {
		ss, _ := reg(regs, "ss")
		return ss<<4 + sp&0xffff
	}
	return sp
}

// registerSets are the registers each mode shows, as label and the GDB names to read it from.
var registerSets = map[inspect.Mode][][2]string{
	16: {{"ax", "rax eax"}, {"bx", "rbx ebx"}, {"cx", "rcx ecx"}, {"dx", "rdx edx"}, {"si", "rsi esi"}, {"di", "rdi edi"},
		{"bp", "rbp ebp"}, {"sp", "rsp esp"}, {"ip", "rip eip"}, {"flags", "eflags"}, {"cs", "cs"}, {"ds", "ds"},
		{"es", "es"}, {"ss", "ss"}, {"fs", "fs"}, {"gs", "gs"}},
	32: {{"eax", "rax eax"}, {"ebx", "rbx ebx"}, {"ecx", "rcx ecx"}, {"edx", "rdx edx"}, {"esi", "rsi esi"},
		{"edi", "rdi edi"}, {"ebp", "rbp ebp"}, {"esp", "rsp esp"}, {"eip", "rip eip"}, {"eflags", "eflags"},
		{"cs", "cs"}, {"ds", "ds"}, {"es", "es"}, {"ss", "ss"}, {"fs", "fs"}, {"gs", "gs"}, {"cr0", "cr0"}},
	64: {{"rax", "rax"}, {"rbx", "rbx"}, {"rcx", "rcx"}, {"rdx", "rdx"}, {"rsi", "rsi"}, {"rdi", "rdi"}, {"rbp", "rbp"},
		{"rsp", "rsp"}, {"r8", "r8"}, {"r9", "r9"}, {"r10", "r10"}, {"r11", "r11"}, {"r12", "r12"}, {"r13", "r13"},
		{"r14", "r14"}, {"r15", "r15"}, {"rip", "rip"}, {"eflags", "eflags"}, {"cs", "cs"}, {"ss", "ss"},
		{"cr0", "cr0"}, {"cr3", "cr3"}, {"cr4", "cr4"}, {"efer", "efer"}},
}

func (v *machineViews) apply(snap machineRead, pc uint64) {
	if snap.err != nil {
		v.regs.set("Registers could not be read: "+snap.err.Error(), nil)
		return
	}
	mode := snap.mode
	width := map[inspect.Mode]int{16: 4, 32: 8, 64: 16}[mode]
	mask := uint64(1)<<(uint(width)*4) - 1
	if width == 16 {
		mask = ^uint64(0)
	}
	flags, _ := reg(snap.regs, "eflags")
	regRows := v.registerRows(snap.regs, mode, mask, width, flags)
	lin := linearPC(snap.regs, mode, pc)
	head := fmt.Sprintf("%s mode · next instruction 0x%x · click a value to copy it", modeName(mode), lin)
	v.regs.set(head, regRows)

	var flagRows []row
	for _, f := range eflagBits {
		set := flags>>f.bit&1 == 1
		r := row{name: f.name, value: "0  " + f.what, role: kit.Tertiary}
		if set {
			r.value, r.role = "1  "+f.what, kit.Primary
		}
		flagRows = append(flagRows, r)
	}
	flagRows = append(flagRows, row{name: "IOPL", value: strconv.FormatUint(flags>>12&3, 10) + "  I/O privilege level", role: kit.Secondary})
	v.flags.set(fmt.Sprintf("EFLAGS %08x", flags), flagRows)

	var codeRows []row
	for _, in := range inspect.Disassemble(snap.code, snap.start, mode, true) {
		codeRows = append(codeRows, row{name: fmt.Sprintf("%08x", in.Addr), value: in.Text, role: kit.Secondary, mark: in.Addr == lin})
		if in.Addr == lin {
			codeRows[len(codeRows)-1].role = kit.Primary
		}
	}
	v.disasm.set(fmt.Sprintf("Live code from 0x%x, %s mode", snap.start, modeName(mode)), codeRows)

	v.applyStack(snap.frames)

	// Memory: the hex view reads the stopped machine afresh, at the stack if it follows it. With
	// no debugger there is nothing to read.
	v.stackAt = snap.memAt
	if v.s.mach.dbg == nil {
		return
	}
	v.memSrc.dbg.Store(v.s.mach.dbg)
	if v.memView == nil {
		v.memView = hexview.New(v.memSrc, 1<<32)
		v.memView.Dispatch = v.s.dispatch
		v.memPanel = hexview.NewPanel(v.memView)
	}
	v.memPanel.Mode = mode
	if want := int64(1) << 32; mode == 64 {
		v.memView.SetSize(1 << 48)
	} else {
		v.memView.SetSize(want)
	}
	v.memHead.SetText(fmt.Sprintf("Stack at 0x%x", snap.memAt))
	if len(v.memBody.Objects) != 1 || v.memBody.Objects[0] == v.memEmpty {
		head := container.New(layout.NewCustomPaddedLayout(theme.Space1, 0, dockInset, dockInset),
			container.NewBorder(nil, nil, nil, v.memFollow, container.NewVBox(layout.NewSpacer(), v.memHead, layout.NewSpacer())))
		v.memBody.Objects = []fyne.CanvasObject{container.NewBorder(head, nil, nil, nil, v.memPanel.Widget())}
		v.memBody.Refresh()
	}
	v.memView.Reload()
	v.followStack()
}

// applyStack lists the call stack, innermost first: each frame's function and source line,
// from GDB's debug information or, for a flat binary, the project's NASM listing (refresh).
func (v *machineViews) applyStack(frames []gdb.Frame) {
	var rows []row
	for _, f := range frames {
		fn := f.Func
		if fn == "" || fn == "??" {
			fn = "?"
		}
		at := fmt.Sprintf("0x%x", f.Addr)
		if f.File != "" {
			at = fmt.Sprintf("%s:%d · %s", filepath.Base(f.File), f.Line, at)
		}
		r := row{name: fmt.Sprintf("#%d", f.Level), value: fn + "  " + at, role: kit.Secondary}
		if f.Level == 0 {
			r.role, r.mark = kit.Primary, true
		}
		rows = append(rows, r)
	}
	head := "Call stack, innermost first"
	if len(rows) == 0 {
		head = "GDB gives no call stack here"
	}
	v.stack.set(head, rows)
}

func modeName(m inspect.Mode) string {
	switch m {
	case 32:
		return "Protected"
	case 64:
		return "Long"
	}
	return "Real"
}

var eflagBits = []struct {
	name string
	bit  uint
	what string
}{
	{"CF", 0, "carry"}, {"PF", 2, "parity"}, {"AF", 4, "adjust"}, {"ZF", 6, "zero"}, {"SF", 7, "sign"},
	{"TF", 8, "trap (single step)"}, {"IF", 9, "interrupts enabled"}, {"DF", 10, "direction"}, {"OF", 11, "overflow"},
}

// loadImage shows the image [qemu] boots: hex and boot-sector checks for a raw image, the
// header, sections and symbols for an ELF kernel, and its code in the Disasm tab when no
// session is paused.
func (v *machineViews) loadImage() {
	c, err := config.Load(v.s.root)
	if err != nil || c.Qemu == nil {
		v.hex.clear()
		v.sector.clear()
		if !v.s.mach.paused {
			v.disasm.clear()
		}
		return
	}
	rel := c.Qemu.BootImage
	if rel == "" {
		rel = c.Qemu.Kernel
	}
	data, err := os.ReadFile(filepath.Join(v.s.root, filepath.FromSlash(rel)))
	if err != nil {
		v.hex.clear()
		v.sector.clear()
		if !v.s.mach.paused {
			v.disasm.clear()
		}
		return
	}
	mode := inspect.ModeOf(c.GdbFor("").Architecture)
	if v.mode != 0 {
		mode = v.mode // Disassemble As… chose one
	}
	live := v.s.mach.paused && v.s.mach.dbg != nil
	if f := inspect.Format(data); f == "pe" || f == "mach-o" {
		v.sector.clear()
		v.hex.set(fmt.Sprintf("%s · a %s executable, not a boot image; its first bytes", rel, strings.ToUpper(f)), dumpRows(data[:min(len(data), 512)]))
		if !live {
			v.disasm.clear()
		}
		return
	}
	if strings.HasPrefix(string(data), "\x7fELF") {
		v.sector.clear() // an ELF kernel has no boot sector of its own
		v.showELF(rel, data, live)
		return
	}
	v.sector.set(rel, data)
	b := inspect.BootSector(data)
	head := fmt.Sprintf("%s · %d bytes", rel, b.Size)
	switch {
	case b.Size < 512:
		head += " · shorter than a sector: not bootable"
	case b.Signature:
		head += fmt.Sprintf(" · signature 55 aa · %d of 510 bytes used, %d free", b.Used, b.Free)
	default:
		head += " · no 55 aa signature at 510: not bootable"
	}
	const shown = 64 * 1024
	if len(data) > shown {
		head += " · first 64 KiB shown"
	}
	rows := dumpRows(data[:min(len(data), shown)])
	if b.Size >= 512 {
		rows[0x1f0/16].role = kit.Primary // the line with the signature
	}
	v.hex.set(head, rows)
	if !live {
		var code []row
		for _, in := range inspect.Disassemble(data[:min(len(data), max(b.Used, 1))], 0x7c00, mode, true) {
			code = append(code, row{name: fmt.Sprintf("%08x", in.Addr), value: in.Text, role: kit.Secondary})
		}
		v.disasm.set(fmt.Sprintf("%s at 0x7c00, %s mode (not running)", rel, modeName(mode)), code)
	}
}

func dumpRows(data []byte) []row {
	var rows []row
	for _, l := range inspect.Dump(data, 0) {
		rows = append(rows, row{value: l.String(), role: kit.Secondary})
	}
	return rows
}

// disassembleAs offers the x86 modes for the image's listing; the choice holds until another.
func (v *machineViews) disassembleAs() {
	items := []commandpalette.Item{{Title: "As configured", Detail: "the [gdb] architecture in pyxforge.toml", Icon: icons.List,
		Run: func() { v.mode = 0; v.loadImage() }}}
	for _, m := range []inspect.Mode{16, 32, 64} {
		items = append(items, commandpalette.Item{Title: modeName(m) + " mode", Detail: fmt.Sprintf("%d-bit", m), Icon: icons.List,
			Run: func() {
				v.mode = m
				v.loadImage()
				v.s.showMachineTools()
				v.s.showPanel("disasm")
			}})
	}
	v.s.palette.Show("Disassemble the image as", items)
}

func (v *machineViews) showELF(rel string, data []byte, live bool) {
	e, err := inspect.ReadELF(strings.NewReader(string(data)))
	if err != nil {
		v.hex.set(rel+": "+err.Error(), nil)
		return
	}
	var rows []row
	add := func(name, value string) { rows = append(rows, row{name: name, value: value, role: kit.Secondary}) }
	for _, s := range e.Sections {
		add("", fmt.Sprintf("%-14s %08x %7d  %s", s.Name, s.Addr, s.Size, s.Flags))
	}
	for _, s := range e.Symbols {
		add("", fmt.Sprintf("%08x  %-6s %s", s.Addr, s.Kind, s.Name))
	}
	head := fmt.Sprintf("%s · %s %s · entry 0x%x", rel, e.Class, e.Machine, e.Entry)
	mode := e.Mode
	if mb := inspect.Multiboot(data); mb != 0 {
		head += fmt.Sprintf(" · Multiboot %d", mb)
		if mode == 64 && v.mode == 0 {
			mode = 32 // a Multiboot loader enters the kernel in protected mode
		}
	}
	if v.mode != 0 {
		mode = v.mode // Disassemble As… chose one
	}
	v.hex.set(head, rows)
	if !live && mode != 0 {
		if code, start, err := inspect.CodeAt(strings.NewReader(string(data)), e.Entry); err == nil {
			off := e.Entry - start
			var crow []row
			for _, in := range inspect.Disassemble(code[off:min(off+128, uint64(len(code)))], e.Entry, mode, true) {
				crow = append(crow, row{name: fmt.Sprintf("%08x", in.Addr), value: in.Text, role: kit.Secondary})
			}
			v.disasm.set(fmt.Sprintf("%s from its entry, %s mode (not running)", rel, modeName(mode)), crow)
		}
	}
}

// registerRows are the Registers panel's rows: general purpose, segment and
// control registers, the flags with each bit decoded, and on request the model-specific ones
// GDB reports. A value that changed at the last stop is marked, and its tint fades.
func (v *machineViews) registerRows(regs map[string]uint64, mode inspect.Mode, mask uint64, width int, flags uint64) []row {
	var out []row
	add := func(name string, val uint64, w int) {
		r := row{name: name, value: fmt.Sprintf("%0*x", w, val), role: kit.Primary}
		if old, seen := v.prev[name]; seen && old != val {
			r.changed = true
		}
		v.prev[name] = val
		out = append(out, r)
	}
	heading := func(t string) { out = append(out, row{name: t, heading: true}) }
	special := map[string]bool{"flags": true, "eflags": true, "cs": true, "ds": true, "es": true, "ss": true,
		"fs": true, "gs": true, "cr0": true, "cr3": true, "cr4": true, "efer": true}
	heading("General purpose")
	for _, rs := range registerSets[mode] {
		if special[rs[0]] {
			continue
		}
		if val, ok := reg(regs, strings.Fields(rs[1])...); ok {
			add(rs[0], val&mask, width)
		}
	}
	heading("Segment")
	for _, n := range []string{"cs", "ds", "es", "ss", "fs", "gs"} {
		if val, ok := regs[n]; ok {
			add(n, val&0xffff, 4)
		}
	}
	crWidth := 8
	if mode == 64 {
		crWidth = 16
	}
	var crs []string
	for _, n := range []string{"cr0", "cr2", "cr3", "cr4"} {
		if _, ok := regs[n]; ok {
			crs = append(crs, n)
		}
	}
	if len(crs) > 0 {
		heading("Control")
		for _, n := range crs {
			add(n, regs[n], crWidth)
		}
	}
	heading(fmt.Sprintf("Flags %08x", flags))
	for _, f := range eflagBits {
		bit := flags >> f.bit & 1
		r := row{name: f.name, value: fmt.Sprintf("%d  %s", bit, f.what), role: kit.Tertiary}
		if bit == 1 {
			r.role = kit.Primary
		}
		key := "flag." + f.name
		if old, seen := v.prev[key]; seen && old != bit {
			r.changed = true
		}
		v.prev[key] = bit
		out = append(out, r)
	}
	if v.showMSR {
		heading("Model-specific")
		n := 0
		for _, m := range []string{"efer", "fs_base", "gs_base", "k_gs_base"} {
			if val, ok := regs[m]; ok {
				add(m, val, 16)
				n++
			}
		}
		if n == 0 {
			out = append(out, row{name: "", value: "GDB reports none for this target", role: kit.Tertiary})
		}
	}
	return out
}

// toggleMSR shows or hides the model-specific registers and reads the machine again.
func (v *machineViews) toggleMSR() {
	v.showMSR = !v.showMSR
	if v.s.mach.paused && v.s.mach.dbg != nil {
		v.refresh()
		return
	}
	does := "Registers leaves the model-specific ones out"
	if v.showMSR {
		does = "Registers lists the model-specific ones at the next stop"
	}
	v.s.flashStatus(notifications.Info, does)
}
