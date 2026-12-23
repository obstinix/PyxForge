package graphview

import (
	"image"
	"image/color"
	"math"
	"path"
	"runtime"
	"slices"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/obstinix/PyxForge/internal/crash"
	"github.com/obstinix/PyxForge/internal/graph"
	"github.com/obstinix/PyxForge/internal/ui/kit"
	"github.com/obstinix/PyxForge/internal/ui/theme"
)

// View is the graph: nodes and links in one raster, labels as text, the layout running on a
// goroutine of its own.
type View struct {
	widget.BaseWidget

	// OnOpen opens a node's file; other is true for Ctrl+click (another editor group).
	OnOpen func(id string, other bool)
	// Dispatch runs a function on the UI goroutine; fyne.Do when nil.
	Dispatch func(func())
	// OnSettings is told when the settings change (the controls), for presets and state.
	OnSettings func(Settings)

	mu       sync.Mutex      // guards pos, running and todo; held for a copy, never for a layout step
	full     *graph.Graph    // the whole graph
	expanded map[string]bool // folders opened past the node cap
	seed     uint64
	g        *graph.Graph // the graph shown
	m        graph.Metrics
	lay      *graph.Layout // the layout goroutine's while it runs, else the UI thread's
	pos      places        // where the nodes are, as last published by the layout
	running  bool
	todo     []func(*graph.Layout) // changes for the layout goroutine's next step
	stop     chan struct{}
	stopped  chan struct{} // closed when the layout goroutine has ended

	s     Settings
	cols  Colours
	vis   []bool
	group []int
	names []string // the groups'
	// packages are the Go files other files import a package by.
	packages map[int]bool
	adj      [][]int
	byRank   []int
	radius   []float64 // a node's radius in graph units

	zoom       float64 // pixels per graph unit
	panX, panY float64 // the graph point at the view's centre
	fitted     bool
	follow     bool // keep the graph fitted while its layout moves, until the user moves the view

	hover    int // the node under the pointer, -1 none
	focus    int // the keyboard's node, -1 none
	focusAt  int // its place in byRank
	focused  bool
	dragNode int // the node being dragged, -1 the background
	press    kit.Press
	waiting  *time.Timer // a click on a pinned node, until no second one can come
	mods     fyne.KeyModifier

	raster *canvas.Raster
	// Synchronous draws each frame on the UI thread, for review renders that capture once.
	Synchronous bool
	version     int // counts changes to what is drawn
	drawing     bool
	frameMu     sync.Mutex
	lastImg     *image.RGBA
	spare       *image.RGBA // the frame before it, drawn over next
	blankImg    *image.RGBA // the background shown before the first frame
	lastKey     [3]int      // width, height, version
	labels      []*label
}

// places are the nodes' positions.
type places struct {
	x, y   []float64
	pinned []bool
}

func (p *places) set(l *graph.Layout) {
	p.x, p.y, p.pinned = append(p.x[:0], l.X...), append(p.y[:0], l.Y...), append(p.pinned[:0], l.Pinned...)
}

// label is a node's name on a plate of the background, so that links do not run through it.
type label struct {
	plate *canvas.Rectangle
	text  *canvas.Text
}

// New is an empty graph view.
func New() *View {
	v := &View{s: DefaultSettings(), zoom: 1, hover: -1, focus: -1, dragNode: -1}
	v.raster = canvas.NewRaster(v.rasterFor)
	v.ExtendBaseWidget(v)
	return v
}

// SetGraph shows a graph, laid out from the start with seed, and starts its layout.
func (v *View) SetGraph(g *graph.Graph, seed uint64) {
	v.full, v.seed, v.expanded = g, seed, map[string]bool{}
	v.show()
}

// show lays out the graph as shown: the full graph, or, above the node cap, its files gathered
// into folders (graph.Collapse), with the folders the user expanded open.
func (v *View) show() {
	g, _ := v.full.Collapse(v.nodeCap(), v.expanded)
	seed := v.seed
	v.StopLayout()
	v.mu.Lock()
	v.g = g
	v.m = g.Compute()
	v.lay = graph.NewLayout(g, seed)
	v.lay.F = v.s.Forces
	v.pos.set(v.lay)
	v.todo = nil
	v.adj = g.Adjacency()
	v.byRank = g.ByPageRank(v.m)
	v.packages = map[int]bool{}
	for _, e := range g.Edges {
		if g.Nodes[e.To].Ext == "go" && e.Kind == "import" {
			v.packages[e.To] = true
		}
	}
	v.mu.Unlock()
	v.hover, v.focus, v.fitted, v.follow = -1, -1, false, true
	v.apply()
	v.StartLayout()
}

// Graph is the graph shown (collapsed into folders above the node cap).
func (v *View) Graph() *graph.Graph { return v.g }

// Full is the whole graph, before any folder is collapsed.
func (v *View) Full() *graph.Graph { return v.full }

// DefaultNodeCap is how many nodes the graph shows before it gathers files into folders.
const DefaultNodeCap = 2000

func (v *View) nodeCap() int {
	if v.s.NodeCap <= 0 {
		return DefaultNodeCap
	}
	return v.s.NodeCap
}

// Expand opens a collapsed folder node into its files.
func (v *View) Expand(dir string) {
	v.expanded[dir] = true
	v.show()
}

// CollapseAll gathers every expanded folder again.
func (v *View) CollapseAll() {
	if len(v.expanded) == 0 {
		return
	}
	v.expanded = map[string]bool{}
	v.show()
}

// Metrics are the graph's metrics.
func (v *View) Metrics() graph.Metrics { return v.m }

// Settings are the view's settings.
func (v *View) Settings() Settings { return v.s }

// SetSettings applies settings (the controls, a preset).
func (v *View) SetSettings(s Settings) {
	forces := s.Forces != v.s.Forces
	recap := s.NodeCap != v.s.NodeCap && v.full != nil
	v.s = s
	if recap {
		v.show()
		if v.OnSettings != nil {
			v.OnSettings(s)
		}
		return
	}
	if v.lay != nil && forces {
		v.change(func(l *graph.Layout) {
			l.F = s.Forces
			l.Reheat(0.5)
		})
	}
	v.apply()
	if v.OnSettings != nil {
		v.OnSettings(s)
	}
}

// apply works out visibility, colours and sizes from the settings.
func (v *View) apply() {
	v.cols = Resolve(v.s.Scheme, theme.Current())
	if v.g == nil {
		v.Refresh()
		return
	}
	v.vis = visible(v.g, v.m, v.s)
	v.group, v.names = grouping(v.g, v.m, v.s)
	v.radius = make([]float64, len(v.g.Nodes))
	maxPR := 0.0
	for _, p := range v.m.PageRank {
		maxPR = math.Max(maxPR, p)
	}
	for i := range v.g.Nodes {
		r := 5.0
		switch v.s.NodeSize {
		case "degree":
			r = 4 + 2.2*math.Sqrt(float64(v.m.Degree[i]))
		case "pagerank":
			if maxPR > 0 {
				r = 4 + 16*math.Sqrt(v.m.PageRank[i]/maxPR)
			}
		}
		v.radius[i] = r * math.Max(v.s.SizeFactor, 0.2)
	}
	v.Refresh()
}

// The layout runs on a goroutine that has the graph.Layout to itself: it steps, copies the
// positions out under the lock and asks for a redraw. The UI thread reads the copy and hands
// over its changes (change), so it waits for a copy at most and never for a step.

// MaxLayout is how long the layout runs before it stops where it is, settled or not: a graph
// that never quite settles must not keep a core busy.
var MaxLayout = 20 * time.Second

const (
	layoutFrame  = time.Second / 60       // how often positions are published
	layoutBudget = 9 * time.Millisecond   // how much of a frame the layout may compute for
	layoutHead   = 120 * time.Millisecond // how long it runs before the first frame shows
)

// StartLayout runs the layout until it settles, StopLayout is called, or MaxLayout passes.
func (v *View) StartLayout() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.lay == nil || v.running {
		return
	}
	v.running = true
	v.stop, v.stopped = make(chan struct{}), make(chan struct{})
	go v.runLayout(v.lay, v.stop, v.stopped)
}

func (v *View) runLayout(l *graph.Layout, stop, stopped chan struct{}) {
	defer close(stopped)
	defer func() {
		if r := recover(); r != nil {
			crash.Handle("Graph layout", r)
			v.mu.Lock()
			v.running = false
			v.mu.Unlock()
			v.redraw()
		}
	}()
	began := time.Now()
	budget := layoutHead
	for {
		frame := time.Now()
		for !l.Settled() && time.Since(frame) < budget {
			select {
			case <-stop:
				return
			default:
			}
			l.Tick()
		}
		budget = layoutBudget
		v.mu.Lock()
		for _, f := range v.todo {
			f(l)
		}
		v.todo = v.todo[:0]
		v.pos.set(l)
		done := l.Settled() || time.Since(began) > MaxLayout
		v.running = !done
		v.mu.Unlock()
		v.redraw()
		if done {
			return
		}
		select {
		case <-stop:
			return
		case <-time.After(layoutFrame - time.Since(frame)):
		}
	}
}

// change changes the layout, on its goroutine when it runs, and has it run.
func (v *View) change(f func(*graph.Layout)) {
	if v.lay == nil {
		return
	}
	v.mu.Lock()
	if v.running {
		v.todo = append(v.todo, f)
		v.mu.Unlock()
		return
	}
	f(v.lay)
	v.pos.set(v.lay)
	v.mu.Unlock()
	v.StartLayout()
}

// redraw redraws on the UI goroutine.
func (v *View) redraw() {
	do := v.Dispatch
	if do == nil {
		do = fyne.Do
	}
	do(v.Refresh)
}

// StopLayout stops the layout goroutine, waiting for the step it is in.
func (v *View) StopLayout() {
	if v.stop != nil {
		close(v.stop)
		<-v.stopped
		v.stop = nil
	}
	v.mu.Lock()
	v.running = false
	v.mu.Unlock()
}

// Settle runs the layout to rest on this goroutine; for tests and review renders.
func (v *View) Settle(max int) {
	v.StopLayout()
	if v.lay == nil {
		return
	}
	v.lay.Run(max)
	v.mu.Lock()
	v.pos.set(v.lay)
	v.mu.Unlock()
	v.Refresh()
}

// Reform lays the graph out again from a new start (Forces > Re-form).
func (v *View) Reform(seed uint64) {
	if v.g == nil {
		return
	}
	v.StopLayout()
	v.lay = graph.NewLayout(v.g, seed)
	v.lay.F = v.s.Forces
	v.mu.Lock()
	v.pos.set(v.lay)
	v.todo = nil
	v.mu.Unlock()
	v.fitted, v.follow = false, true
	v.StartLayout()
}

// Geometry

// fit centres and scales the view on the visible nodes.
func (v *View) fit(size fyne.Size) {
	if v.lay == nil || size.Width <= 0 {
		return
	}
	v.mu.Lock()
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for i := range v.pos.x {
		if v.vis != nil && !v.vis[i] {
			continue
		}
		minX, maxX = math.Min(minX, v.pos.x[i]), math.Max(maxX, v.pos.x[i])
		minY, maxY = math.Min(minY, v.pos.y[i]), math.Max(maxY, v.pos.y[i])
	}
	v.mu.Unlock()
	if math.IsInf(minX, 0) {
		minX, minY, maxX, maxY = -1, -1, 1, 1
	}
	w, h := math.Max(maxX-minX, 60), math.Max(maxY-minY, 60)
	// Labels are centred under their nodes, so the outermost reach past them: leave room for
	// half a label each side and one line below (labels were cropped).
	mx := math.Min(80, float64(size.Width)*0.18)
	my := 24.0
	availW := math.Max(float64(size.Width)-2*mx, float64(size.Width)*0.4)
	availH := math.Max(float64(size.Height)-2*my, float64(size.Height)*0.4)
	v.zoom = math.Min(availW/(w*1.08), availH/(h*1.08))
	// Never so close that the largest node is more than 24 px across its radius: a graph of
	// one or two nodes would otherwise fill the view.
	maxR := 1.0
	for _, r := range v.radius {
		maxR = math.Max(maxR, r)
	}
	v.zoom = math.Max(0.02, math.Min(v.zoom, math.Min(6, 24/maxR)))
	v.panX, v.panY = (minX+maxX)/2, (minY+maxY)/2
	v.fitted = true
}

// Fit fits the view to the visible nodes.
func (v *View) Fit() {
	v.fit(v.Size())
	v.follow = true
	v.Refresh()
}

// toScreen maps a graph point to the view.
func (v *View) toScreen(x, y float64) (float32, float32) {
	s := v.Size()
	return float32((x-v.panX)*v.zoom + float64(s.Width)/2), float32((y-v.panY)*v.zoom + float64(s.Height)/2)
}

// toGraph maps a point on the view to the graph.
func (v *View) toGraph(p fyne.Position) (float64, float64) {
	s := v.Size()
	return (float64(p.X)-float64(s.Width)/2)/v.zoom + v.panX, (float64(p.Y)-float64(s.Height)/2)/v.zoom + v.panY
}

// nodeAt is the visible node under a point, the nearest one inside its radius (with a few
// pixels' grace), or -1.
func (v *View) nodeAt(p fyne.Position) int {
	if v.lay == nil {
		return -1
	}
	gx, gy := v.toGraph(p)
	best, bestD := -1, math.Inf(1)
	v.mu.Lock()
	defer v.mu.Unlock()
	for i := range v.pos.x {
		if !v.vis[i] {
			continue
		}
		dx, dy := v.pos.x[i]-gx, v.pos.y[i]-gy
		d := math.Hypot(dx, dy)
		if d <= v.radius[i]+4/v.zoom && d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

// NodePos is a node's position on the view; for tests.
func (v *View) NodePos(id string) (fyne.Position, bool) {
	i, ok := v.g.Index(id)
	if !ok {
		return fyne.Position{}, false
	}
	v.mu.Lock()
	x, y := v.toScreen(v.pos.x[i], v.pos.y[i])
	v.mu.Unlock()
	return fyne.NewPos(x, y), true
}

// Zoom is the view's scale, pixels per graph unit.
func (v *View) Zoom() float64 { return v.zoom }

// Pan is the graph point at the view's centre.
func (v *View) Pan() (float64, float64) { return v.panX, v.panY }

// Hovered is the node under the pointer, "" none.
func (v *View) Hovered() string {
	if v.hover < 0 {
		return ""
	}
	return v.g.Nodes[v.hover].ID
}

// FocusedNode is the keyboard's node, "" none.
func (v *View) FocusedNode() string {
	if v.focus < 0 {
		return ""
	}
	return v.g.Nodes[v.focus].ID
}

// Pinned reports whether a node is pinned.
func (v *View) Pinned(id string) bool {
	i, ok := v.g.Index(id)
	v.mu.Lock()
	defer v.mu.Unlock()
	return ok && v.pos.pinned[i]
}

// Drawing

// dimmed reports whether node i is dimmed: something is hovered and i is neither it nor a
// neighbour.
func (v *View) dimmed(i int) bool {
	if v.hover < 0 || i == v.hover {
		return false
	}
	for _, n := range v.adj[v.hover] {
		if n == i {
			return false
		}
	}
	return true
}

// DimAlpha is how much of a dimmed node or link shows while another is hovered.
const DimAlpha = 0.15

func fade(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(math.Round(float64(c.A) * math.Max(0, math.Min(a, 1))))
	return c
}

// frame is what one drawing of the graph needs, copied on the UI thread, so the drawing can run
// on a worker without touching the view (a dense graph's frame must never
// stall the UI).
type frame struct {
	g                *graph.Graph
	m                graph.Metrics
	xs, ys           []float64
	pinned           []bool
	vis              []bool
	radius           []float64
	group            []int
	adj              [][]int
	byRank           []int
	cols             Colours
	s                Settings
	hover, focus     int
	focused          bool
	zoom, panX, panY float64
	size             fyne.Size
}

// snapshot copies the view's drawing state; call it on the UI thread.
func (v *View) snapshot() *frame {
	f := &frame{g: v.g, m: v.m, vis: v.vis, radius: v.radius, group: v.group, adj: v.adj, byRank: v.byRank,
		cols: v.cols, s: v.s, hover: v.hover, focus: v.focus, focused: v.focused, zoom: v.zoom,
		panX: v.panX, panY: v.panY, size: v.Size()}
	if v.lay != nil {
		v.mu.Lock()
		f.xs, f.ys, f.pinned = slices.Clone(v.pos.x), slices.Clone(v.pos.y), slices.Clone(v.pos.pinned)
		v.mu.Unlock()
	}
	return f
}

// rasterFor is the raster's generator, called on the UI thread when Fyne paints. It returns the
// last finished frame at once; when the view has changed since, a worker draws the new frame
// from a snapshot and asks for a repaint when it is done. A dense graph's slow frame therefore
// never stalls the UI; the picture catches up a frame later.
func (v *View) rasterFor(w, h int) image.Image {
	if v.Synchronous {
		return v.draw(w, h)
	}
	want := [3]int{w, h, v.version}
	v.frameMu.Lock()
	img, key := v.lastImg, v.lastKey
	v.frameMu.Unlock()
	if img != nil && key == want {
		return img
	}
	if !v.drawing {
		v.drawing = true
		f := v.snapshot()
		over := v.spare // no longer shown: the frame after it has been handed to the driver
		v.spare = nil
		do := v.Dispatch
		if do == nil {
			do = fyne.Do
		}
		go func() {
			defer func() {
				if r := recover(); r != nil { // a drawing bug must not take the app down
					crash.Handle("Graph drawing", r)
					do(func() { v.drawing = false })
				}
			}()
			out := f.drawOver(over, w, h)
			v.frameMu.Lock()
			old := v.lastImg
			v.lastImg, v.lastKey = out, want
			v.frameMu.Unlock()
			do(func() {
				v.drawing, v.spare = false, old
				v.raster.Refresh()
			})
		}()
	}
	if img == nil { // nothing drawn yet: the background, the view's size (image.Uniform's bounds
		// are infinite, and a painter that scales the raster's image would try to fill them)
		return v.blank(w, h)
	}
	return img // the last frame, until the new one is ready
}

// blank is a w×h image of the background, made once per size.
func (v *View) blank(w, h int) image.Image {
	if b := v.blankImg; b != nil && b.Rect.Dx() == w && b.Rect.Dy() == h {
		return b
	}
	b := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	fill(b, v.cols.Background)
	v.blankImg = b
	return b
}

// draw draws the view now, on the calling goroutine; for tests.
func (v *View) draw(w, h int) *image.RGBA { return v.snapshot().draw(w, h) }

func (f *frame) toScreen(x, y float64) (float32, float32) {
	return float32((x-f.panX)*f.zoom + float64(f.size.Width)/2), float32((y-f.panY)*f.zoom + float64(f.size.Height)/2)
}

// lit says for each node whether it shows in full: with a node hovered, only it and its neighbours.
func (f *frame) litNodes() []bool {
	lit := make([]bool, len(f.g.Nodes))
	for i := range lit {
		lit[i] = f.hover < 0
	}
	if f.hover >= 0 {
		lit[f.hover] = true
		for _, n := range f.adj[f.hover] {
			lit[n] = true
		}
	}
	return lit
}

func (f *frame) nodeColour(i int) color.NRGBA { return f.cols.group(f.group[i]) }

// draw paints links, halos and nodes into one image (canvas.Raster's generator), at the
// device pixel size it is given. Every shape costs only the pixels it covers (raster.go), and
// shapes off the image cost nothing.
func (f *frame) draw(w, h int) *image.RGBA { return f.drawOver(nil, w, h) }

// drawOver is draw into an image no longer used, when it has the size. The picture is an *image.RGBA
// because Fyne hands that to the graphics driver as it is; any other kind it converts pixel by
// pixel on the UI thread, 20 ms a frame at 2560x1440.
func (f *frame) drawOver(img *image.RGBA, w, h int) *image.RGBA {
	if img == nil || img.Rect.Dx() != w || img.Rect.Dy() != h {
		img = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	if f.g == nil || f.xs == nil || w == 0 || h == 0 {
		fill(img, f.cols.Background)
		return img
	}
	shapes := f.shapes(w)
	// Drawn in bands on several cores: the shapes clip themselves to the band they are drawn in.
	bands := min(max(runtime.GOMAXPROCS(0)/2, 1), 8, h)
	var wg sync.WaitGroup
	for k := range bands {
		band := img.SubImage(image.Rect(0, h*k/bands, w, h*(k+1)/bands)).(*image.RGBA)
		wg.Go(func() {
			defer func() {
				if r := recover(); r != nil {
					crash.Handle("Graph drawing", r)
				}
			}()
			fill(band, f.cols.Background)
			for _, sh := range shapes {
				if sh.y1 >= float64(band.Rect.Min.Y) && sh.y0 <= float64(band.Rect.Max.Y) {
					sh.draw(band)
				}
			}
		})
	}
	wg.Wait()
	return img
}

// shape is one thing to draw and the rows it covers.
type shape struct {
	y0, y1 float64
	draw   func(*image.RGBA)
}

// shapes lists what a frame of width w draws, back to front.
func (f *frame) shapes(w int) []shape {
	sc := float64(w) / math.Max(float64(f.size.Width), 1)
	n := len(f.g.Nodes)
	px, py, pr := make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range n {
		x, y := f.toScreen(f.xs[i], f.ys[i])
		px[i], py[i], pr[i] = float64(x)*sc, float64(y)*sc, math.Max(f.radius[i]*f.zoom, 1.5)*sc
	}
	lit := f.litNodes()
	out := make([]shape, 0, len(f.g.Edges)+2*n)
	add := func(y0, y1 float64, d func(*image.RGBA)) {
		out = append(out, shape{math.Min(y0, y1) - 3, math.Max(y0, y1) + 3, d})
	}

	// Links, in a quiet mix of the colour of the node they come from: a group's own links read as
	// one. Those dimmed under a hover come first and the hovered node's last, in full colour.
	lw := math.Max(f.s.LinkWidth*sc, 0.75)
	for pass := 0; pass < 2; pass++ {
		if pass == 0 && f.hover < 0 {
			continue
		}
		for _, e := range f.g.Edges {
			if !f.vis[e.From] || !f.vis[e.To] {
				continue
			}
			mine := f.hover < 0 || e.From == f.hover || e.To == f.hover
			if (pass == 1) != mine {
				continue
			}
			width := lw
			col := fade(mix(f.cols.Edge, f.nodeColour(e.From), 0.55), f.s.LinkOpacity)
			switch {
			case f.hover < 0:
			case mine:
				width, col = lw*1.6, fade(f.nodeColour(f.hover), math.Max(f.s.LinkOpacity, 0.8))
			default:
				col = fade(col, DimAlpha)
			}
			x1, y1, x2, y2 := px[e.From], py[e.From], px[e.To], py[e.To]
			add(y1, y2, func(img *image.RGBA) { drawLine(img, x1, y1, x2, y2, width, col) })
			if !f.s.Arrows {
				continue
			}
			dx, dy := x2-x1, y2-y1
			if d := math.Hypot(dx, dy); d > pr[e.To]+6*sc {
				ux, uy := dx/d, dy/d
				tx, ty := x2-ux*pr[e.To], y2-uy*pr[e.To]
				s := 5 * sc
				add(ty-2*s, ty+2*s, func(img *image.RGBA) {
					fillTriangle(img, tx, ty, tx-ux*s*1.6-uy*s, ty-uy*s*1.6+ux*s, tx-ux*s*1.6+uy*s, ty-uy*s*1.6-ux*s, col)
				})
			}
		}
	}
	// Halos (glow, D23: data, not decoration): a soft ring that grows with a node's PageRank.
	glowCut := 1.0
	switch f.s.Glow {
	case "all":
		glowCut = 0
	case "hubs":
		if n > 0 {
			glowCut = f.m.PageRank[f.byRank[min(n-1, max(n/40, 3))]]
		}
	}
	// Nodes, dimmed ones first, then small to large by rank so that hubs lie on top.
	for pass := 0; pass < 2; pass++ {
		for k := n - 1; k >= 0; k-- {
			i := f.byRank[k]
			if !f.vis[i] || lit[i] != (pass == 1) {
				continue
			}
			x, y, r := px[i], py[i], pr[i]
			if x+r*3 < 0 || x-r*3 > float64(w) {
				continue // off the view
			}
			c := f.nodeColour(i)
			if !lit[i] {
				add(y-r, y+r, func(img *image.RGBA) { f.shape(img, i, x, y, r, fade(c, DimAlpha)) })
				continue
			}
			glow := f.s.Glow != "none" && f.m.PageRank[i] >= glowCut
			add(y-r*2.6-7*sc, y+r*2.6+7*sc, func(img *image.RGBA) {
				if glow {
					fillGlow(img, x, y, r, r*2.6, fade(c, 0.34))
				}
				if r > 2.5*sc { // a rim of the background, so that nodes stand clear of links and of each other
					f.shape(img, i, x, y, r+1.25*sc, f.cols.Background)
				}
				f.shape(img, i, x, y, r, c)
				if i == f.hover {
					strokeRing(img, x, y, r+3*sc, 1.5*sc, c)
				}
				if i == f.focus && f.focused {
					strokeRing(img, x, y, r+4*sc, 2*sc, f.cols.Halo)
				}
				if f.pinned[i] {
					fillDisc(img, x, y, math.Max(r*0.35, 1.2*sc), f.cols.Background)
				}
			})
		}
	}
	return out
}

// shape fills a node: a disc for a file, a rounded square for a note (D25).
func (f *frame) shape(img *image.RGBA, i int, x, y, r float64, c color.NRGBA) {
	switch f.g.Nodes[i].Kind {
	case graph.Note:
		s := r * 0.9 // the square's half side: about the disc's area
		fillRoundSquare(img, x, y, s, s*0.4, c)
		return
	case graph.Folder: // a ring around a smaller disc: several files in one
		strokeRing(img, x, y, r, math.Max(r*0.22, 1.5), c)
		fillDisc(img, x, y, r*0.55, c)
		return
	}
	fillDisc(img, x, y, r, c)
}

// nodeColour is a node's group colour.
func (v *View) nodeColour(i int) color.NRGBA { return v.cols.group(v.group[i]) }

// NodeColour is a node's colour; for tests.
func (v *View) NodeColour(id string) color.NRGBA {
	i, _ := v.g.Index(id)
	return v.nodeColour(i)
}

// Shown reports whether a node shows under the filters.
func (v *View) Shown(id string) bool {
	i, ok := v.g.Index(id)
	return ok && v.vis[i]
}

// Labels are the label texts drawn; for tests.
func (v *View) Labels() []string {
	var out []string
	for _, l := range v.labels {
		if l.text.Visible() {
			out = append(out, l.text.Text)
		}
	}
	return out
}

// CreateRenderer implements fyne.Widget.
func (v *View) CreateRenderer() fyne.WidgetRenderer { return &renderer{v: v} }

type renderer struct{ v *View }

func (r *renderer) Layout(s fyne.Size) {
	r.v.raster.Resize(s)
	if !r.v.fitted {
		r.v.fit(s)
	}
	r.Refresh()
}

func (r *renderer) MinSize() fyne.Size { return fyne.NewSize(120, 120) }

func (r *renderer) Refresh() {
	v := r.v
	v.version++ // what is drawn may have changed
	v.cols = Resolve(v.s.Scheme, theme.Current())
	if (!v.fitted || v.follow) && v.Size().Width > 0 {
		v.fit(v.Size())
	}
	v.raster.Refresh()
	r.labels()
}

// title is a node's name on the graph. A Go file that stands for its package, which is what other
// files import, goes by the package's folder.
func (v *View) title(i int) string {
	n := v.g.Nodes[i]
	if v.packages[i] && n.Dir != "" {
		return path.Base(n.Dir)
	}
	return n.Name()
}

// AlwaysNamed is how many of the most linked-to nodes are named at any zoom.
const AlwaysNamed = 14

// labels names the nodes that matter most, those big enough on screen, and the hovered and focused
// ones with the hovered one's neighbours. A name that would lie over one already placed is left
// out, the more linked-to node keeping its own: zooming in makes room for more.
func (r *renderer) labels() {
	v := r.v
	k := 0
	defer func() {
		for _, l := range v.labels[k:] {
			l.text.Hide()
			l.plate.Hide()
		}
	}()
	if v.g == nil || v.lay == nil {
		return
	}
	near := map[int]bool{}
	if v.hover >= 0 {
		for _, n := range v.adj[v.hover] {
			near[n] = true
		}
	}
	first := func(i int) bool { return i == v.hover || i == v.focus && v.focused }
	order := make([]int, 0, len(v.byRank)+2)
	for _, i := range []int{v.hover, v.focus} {
		if i >= 0 && first(i) {
			order = append(order, i)
		}
	}
	order = append(order, v.byRank...)
	size := v.Size()
	plate := v.cols.Background
	plate.A = 0xcc
	type box struct{ x0, y0, x1, y1 float32 }
	var placed []box
	done := map[int]bool{}
	ranked := 0
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, i := range order {
		if k >= 80 { // no more than the screen can read
			break
		}
		if !v.vis[i] || done[i] {
			continue
		}
		ranked++
		want := first(i) || near[i]
		if v.hover < 0 {
			want = want || v.radius[i]*v.zoom >= v.s.LabelAt || ranked <= AlwaysNamed && v.m.Degree[i] > 0
		}
		if !want {
			continue
		}
		x, y := v.toScreen(v.pos.x[i], v.pos.y[i])
		if x < 0 || y < 0 || x > size.Width || y > size.Height {
			continue
		}
		if k == len(v.labels) {
			l := &label{plate: canvas.NewRectangle(plate), text: canvas.NewText("", v.cols.Label)}
			l.plate.CornerRadius = theme.RadiusControl
			l.text.TextSize = theme.TextSmall
			v.labels = append(v.labels, l)
		}
		l := v.labels[k]
		name, bold, col := v.title(i), first(i), v.cols.Label
		if first(i) {
			col = v.cols.Strong
		}
		if l.text.Text != name || l.text.TextStyle.Bold != bold || l.text.Color != col {
			l.text.Text, l.text.TextStyle.Bold, l.text.Color = name, bold, col
			l.text.Refresh()
		}
		ms := l.text.MinSize()
		at := fyne.NewPos(x-ms.Width/2, y+float32(math.Max(v.radius[i]*v.zoom, 1.5))+4)
		b := box{at.X - 4, at.Y - 1, at.X + ms.Width + 4, at.Y + ms.Height + 1}
		if !first(i) && slices.ContainsFunc(placed, func(o box) bool { return b.x0 < o.x1 && o.x0 < b.x1 && b.y0 < o.y1 && o.y0 < b.y1 }) {
			continue
		}
		placed, done[i] = append(placed, b), true
		k++
		l.text.Move(at)
		l.text.Resize(ms)
		l.plate.Move(fyne.NewPos(b.x0, b.y0))
		l.plate.Resize(fyne.NewSize(b.x1-b.x0, b.y1-b.y0))
		if l.plate.FillColor != plate {
			l.plate.FillColor = plate
			l.plate.Refresh()
		}
		l.text.Show()
		l.plate.Show()
	}
}

func (r *renderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, 1+2*len(r.v.labels))
	objs = append(objs, r.v.raster)
	for _, l := range r.v.labels {
		objs = append(objs, l.plate)
	}
	for _, l := range r.v.labels {
		objs = append(objs, l.text)
	}
	return objs
}

func (r *renderer) Destroy() { r.v.StopLayout() }

// Interaction

// Scrolled zooms around the pointer.
func (v *View) Scrolled(e *fyne.ScrollEvent) {
	f := math.Pow(1.0015, float64(e.Scrolled.DY))
	v.zoomAround(e.Position, f)
}

func (v *View) zoomAround(p fyne.Position, f float64) {
	v.follow = false
	gx, gy := v.toGraph(p)
	v.zoom = math.Max(0.02, math.Min(v.zoom*f, 12))
	// Keep the graph point under the pointer where it was.
	nx, ny := v.toGraph(p)
	v.panX += gx - nx
	v.panY += gy - ny
	v.Refresh()
}

// MouseDown remembers the modifiers (Ctrl+click opens in another group) and what a drag
// would move.
func (v *View) MouseDown(e *desktop.MouseEvent) {
	v.press.Down(e)
	v.mods = e.Modifier
	v.dragNode = v.nodeAt(e.Position)
	v.takeFocus()
}

func (v *View) MouseUp(*desktop.MouseEvent) {}

// Dragged pans on the background and moves (and pins) a node.
func (v *View) Dragged(e *fyne.DragEvent) {
	if !v.press.Drag(e) {
		return
	}
	if v.dragNode >= 0 {
		gx, gy := v.toGraph(e.Position)
		i := v.dragNode
		v.mu.Lock()
		v.pos.x[i], v.pos.y[i] = gx, gy // under the pointer at once, whatever the layout is doing
		v.mu.Unlock()
		v.change(func(l *graph.Layout) {
			l.Move(i, gx, gy)
			l.Pin(i, true)
			l.Reheat(0.3)
		})
		v.follow = false
		v.Refresh()
		return
	}
	v.follow = false
	v.panX -= float64(e.Dragged.DX) / v.zoom
	v.panY -= float64(e.Dragged.DY) / v.zoom
	v.Refresh()
}

// DragEnd ends a drag, or clicks when the press was none after all.
func (v *View) DragEnd() {
	if at, click := v.press.End(); click {
		v.Tapped(&fyne.PointEvent{Position: at})
		return
	}
	v.takeFocus() // Fyne takes it when the pointer is let go outside
}

// Tapped opens the node clicked, Ctrl+click in another editor group. It acts at once. Only on a
// pinned node, which a double click lets go, does it wait for the second click that may come.
func (v *View) Tapped(e *fyne.PointEvent) {
	v.takeFocus()
	i := v.nodeAt(e.Position)
	if i < 0 {
		return
	}
	mods := v.mods
	v.mods = 0
	id := v.g.Nodes[i].ID
	if !v.Pinned(id) {
		v.openNode(i, mods)
		return
	}
	if t := v.waiting; t != nil {
		v.waiting = nil
		if t.Stop() {
			v.unpin(i)
			return
		}
	}
	do := v.Dispatch
	if do == nil {
		do = fyne.Do
	}
	var t *time.Timer
	t = time.AfterFunc(fyne.CurrentApp().Driver().DoubleTapDelay(), func() {
		do(func() {
			if v.waiting != t {
				return // the second click came
			}
			v.waiting = nil
			if j, ok := v.g.Index(id); ok {
				v.openNode(j, mods)
			}
		})
	})
	v.waiting = t
}

// openNode opens a node's file, or a gathered folder into its files.
func (v *View) openNode(i int, mods fyne.KeyModifier) {
	if v.g.Nodes[i].Kind == graph.Folder {
		v.Expand(v.g.Nodes[i].Dir)
		return
	}
	if v.OnOpen != nil {
		v.OnOpen(v.g.Nodes[i].ID, mods&(fyne.KeyModifierControl|fyne.KeyModifierSuper) != 0)
	}
}

// unpin lets a node go where the layout takes it.
func (v *View) unpin(i int) {
	v.change(func(l *graph.Layout) {
		l.Pin(i, false)
		l.Reheat(0.3)
	})
	v.Refresh()
}

func (v *View) takeFocus() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(v); c != nil {
		c.Focus(v)
	}
}

func (v *View) MouseIn(e *desktop.MouseEvent)    { v.setHover(v.nodeAt(e.Position)) }
func (v *View) MouseMoved(e *desktop.MouseEvent) { v.setHover(v.nodeAt(e.Position)) }
func (v *View) MouseOut()                        { v.setHover(-1) }

func (v *View) setHover(i int) {
	if i != v.hover {
		v.hover = i
		v.Refresh()
	}
}

// HoverAt moves the pointer over a point; for tests and review renders.
func (v *View) HoverAt(p fyne.Position) { v.setHover(v.nodeAt(p)) }

func (v *View) Cursor() desktop.Cursor {
	if v.hover >= 0 {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

// Keyboard: arrows pan, + and - zoom, Tab cycles nodes in PageRank order, Enter opens.

func (v *View) FocusGained() { v.focused = true; v.Refresh() }
func (v *View) FocusLost()   { v.focused = false; v.Refresh() }
func (v *View) AcceptsTab() bool {
	return true
}

func (v *View) TypedRune(r rune) {
	switch r {
	case '+', '=':
		v.zoomAround(fyne.NewPos(v.Size().Width/2, v.Size().Height/2), 1.25)
	case '-', '_':
		v.zoomAround(fyne.NewPos(v.Size().Width/2, v.Size().Height/2), 0.8)
	case '0':
		v.Fit()
	}
}

// PanStep is how far an arrow key pans, in pixels.
const PanStep = 60

func (v *View) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyLeft:
		v.panX -= PanStep / v.zoom
	case fyne.KeyRight:
		v.panX += PanStep / v.zoom
	case fyne.KeyUp:
		v.panY -= PanStep / v.zoom
	case fyne.KeyDown:
		v.panY += PanStep / v.zoom
	case fyne.KeyTab:
		v.cycle(1)
		return
	case fyne.KeyReturn, fyne.KeyEnter:
		switch {
		case v.focus >= 0 && v.g.Nodes[v.focus].Kind == graph.Folder:
			v.Expand(v.g.Nodes[v.focus].Dir)
		case v.focus >= 0 && v.OnOpen != nil:
			v.OnOpen(v.g.Nodes[v.focus].ID, false)
		}
		return
	case fyne.KeyEscape:
		v.focus = -1
	default:
		return
	}
	v.follow = false
	v.Refresh()
}

// cycle moves the keyboard to the next visible node in PageRank order and centres on it.
func (v *View) cycle(step int) {
	if v.g == nil || len(v.byRank) == 0 {
		return
	}
	n := len(v.byRank)
	for k := 1; k <= n; k++ {
		at := ((v.focusAt+step*k)%n + n) % n
		if v.focus < 0 {
			at = ((step*(k-1))%n + n) % n
		}
		if i := v.byRank[at]; v.vis[i] {
			v.focus, v.focusAt = i, at
			v.mu.Lock()
			v.panX, v.panY = v.pos.x[i], v.pos.y[i]
			v.mu.Unlock()
			v.follow = false
			v.Refresh()
			return
		}
	}
}

// TypedShortcut takes Shift+Tab (the previous node).
func (v *View) TypedShortcut(s fyne.Shortcut) {
	if cs, ok := s.(*desktop.CustomShortcut); ok && cs.KeyName == fyne.KeyTab && cs.Modifier == fyne.KeyModifierShift {
		v.cycle(-1)
	}
}

// Pick shows the neighbourhood of a node (Local Graph) or centres on it.
func (v *View) Pick(id string) {
	if v.g == nil {
		return
	}
	if i, ok := v.g.Index(id); ok {
		v.focus = i
		for k, j := range v.byRank {
			if j == i {
				v.focusAt = k
			}
		}
		v.Refresh()
	}
}
