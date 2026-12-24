package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// PyxForge's identity, drawn once.
//
// The mark is one solid block that reads as a P from the left and as an F from the right. Its
// shapes and the lettering of the name are the ones on PyxForge's website, number for number.
// Three flat colours, one for each way a face looks, so it holds from a 16-pixel icon to the
// start-up screen; where there is only one colour, a gap parts the two letters.
//
// Every asset below is written from these shapes, so there is one logo, not several.

// The block, sixteen units wide: a letter is four cells across and six down, a cell is two units,
// and the lines fall by a quarter. topShape lies under the other two, so no seam shows between them.
const (
	topShape = "M-0 0L0 0L0 12L2 12.5L2 12.5L4 12L4 9L2 8.5L2 8.5L8 10L8 2L1.498 0.374L8 2L16 0L8 -2ZM2 2.5L6 3.5L6 7.5L2 6.5L2 6.5L2 2.5ZM10 4.5L10 5.5L14 4.5L12 4ZM14 4.5L10 5.5L10 3.5L16 2L16 0L8 2L8 10L10 9.5L10 7.5L14 6.5Z"
	fShape   = "M10 9.5L10 7.5L14 6.5L14 4.5L10 5.5L10 3.5L16 2L16 0L8 2L8 10ZM4 12L4 9L2 8.5L2 12.5Z"
	pShape   = "M0 12L2 12.5L2 8.5L8 10L8 2L0 -0ZM2 2.5L6 3.5L6 7.5L2 6.5Z"
	// The F again, a little apart from the P, for the mark in one colour.
	fApart = "M10 7.5L14 6.5L14 4.5L10 5.5L10 3.5L16 2L16 0L8.45 1.888L8.45 9.887L10 9.5ZM4 9.464L2.45 9.076L2.45 12.387L4 12Z"
	// The mark's frame is square; the block stands in its middle.
	frameSide, frameTop = 16.0, 2.75
)

// The name's lettering, a hundred units high, the first three letters in the P's colour and the
// rest in the F's.
const (
	wordP = "M-0 100H26.7V73.9H51.3Q69.7 73.9 74.5 62.8Q79.3 51.8 79.3 36.8Q79.3 22 74.5 11Q69.8 0 51.3 0H-0ZM26.7 55.6V18.3H42.9Q48.4 18.3 50.5 22.5Q52.7 26.6 52.7 36.9Q52.7 47.3 50.6 51.4Q48.4 55.6 42.9 55.6ZM105.2 100H146.3L167.3 12H139.6L125.8 82.1H125.6L111.5 12H84ZM90.5 134.4Q113.3 134.4 127.2 128Q141 121.5 146.3 100L122 100Q119.6 110.4 112.5 113.3Q105.4 116.3 90.5 116.3ZM170.4 100H199.7L213.2 66.5L227.3 100H256.8L233.1 56L256.4 12H227.1L214.2 45.4L200.7 12H171.2L194.4 56Z"
	wordF = "M262.4 100H289.1V63.8H322.1V46.2H289.1V18.3H325V0H262.4ZM373.6 100.6Q398.5 100.6 406.9 88.7Q415.2 76.7 415.2 55.7Q415.2 34.5 406.9 22.7Q398.5 11 373.6 11Q348.8 11 340.5 22.7Q332.1 34.5 332.1 55.7Q332.1 76.7 340.5 88.7Q348.8 100.6 373.6 100.6ZM373.6 82.5Q366.8 82.5 362.7 77.7Q358.5 72.9 358.5 55.7Q358.5 38.6 362.7 33.8Q366.8 29.1 373.6 29.1Q380.5 29.1 384.7 33.8Q388.8 38.6 388.8 55.7Q388.8 72.9 384.7 77.7Q380.5 82.5 373.6 82.5ZM474.6 55.9H501Q501 33.2 495.9 22.2Q490.9 11.2 473.9 11.2Q459.2 11.2 449.7 19.2Q440.3 27.2 440.3 40.3L450.4 45.3Q450.4 39.3 453.9 34.4Q457.5 29.5 463.5 29.5Q468.9 29.5 471.7 34.2Q474.6 38.8 474.6 55.9ZM424.1 100H450.5V26L444.3 12H424.1ZM550.4 134.7Q563.5 134.7 571.9 131.3Q580.2 128 585.9 119.5Q591.6 110.9 591.6 95.7V12H572.2L565.1 28.1V98Q565.1 111.7 561.2 114.7Q557.4 117.6 551.2 117.6Q547.4 117.6 544.5 116.3Q541.5 115 539.8 111.9Q538.1 108.8 537.7 104.1H512Q513.3 121 524.3 127.8Q535.3 134.7 550.4 134.7ZM540.9 100.5Q555.3 100.5 566.2 93.7Q577 86.9 577 76.9L565 65.9Q565 73.4 560.7 77.9Q556.3 82.4 550.3 82.4Q543.7 82.4 540.3 77.5Q536.9 72.6 536.9 55.9Q536.9 39.3 540.3 34.4Q543.7 29.5 550.3 29.5Q556.3 29.5 560.7 34Q565 38.4 565 45.8L576.9 35.7Q576.9 25.8 566 18.5Q555.1 11.3 540.7 11.3Q523.3 11.3 516.8 23.6Q510.3 35.9 510.3 55.8Q510.3 75.7 516.9 88.1Q523.6 100.5 540.9 100.5ZM642.9 100.8V83.4Q635.5 83.4 631.2 78.2Q626.8 73.2 626.8 55.9Q626.8 38.6 631.2 33.5Q635.5 28.4 642.6 28.4Q649.9 28.4 653.8 33.1Q656.5 37 657.2 47.8H624.5V63.9H683.4Q683.9 60.3 683.9 55.9Q683.9 35.5 676.1 23.2Q668.2 11 642.6 11Q617.6 11 609.4 23.1Q601.1 35.1 601.1 55.9Q601.1 76.1 609.4 88.5Q617.5 100.8 642.9 100.8ZM642.9 83.4V100.8Q656 100.8 663.3 98.2Q670.4 95.6 675.3 90.2Q680.2 85 681.5 75.4L657.4 69.8Q656.1 74.3 654.5 77.6Q652.9 80.8 650.1 82.1Q647.3 83.4 642.9 83.4Z"
	// Its box, with the capitals' top ten units below the box's and the foot of the y on its edge.
	wordTop, wordWide, wordHigh = 10.0, 684.0, 145.0
)

// inks are the mark's three colours.
type inks struct{ p, f, top string }

var (
	onDark  = inks{p: "#f3ecdf", f: "#ec5f74", top: "#7a2734"} // bone, crimson, maroon
	onLight = inks{p: "#1b1815", f: "#d13a55", top: "#eb9aa6"} // ink, a deeper crimson, rose
	oneInk  = inks{p: "#000000", f: "#000000"}
)

const (
	tileInk    = "#0f0d0b" // the icon's tile
	markFolder = "internal/ui/brand/"
)

// note is the comment every file starts with.
func note(what string) string {
	return "  <!-- Written by tools/appicon (brand.go): " + what + ". Do not edit by hand. -->\n"
}

func path(fill, d string) string { return fmt.Sprintf("  <path fill=%q d=%q/>\n", fill, d) }

// block is the mark's shapes as SVG paths, with their numbers changed by m.
func (c inks) block(m func(d string) string) string {
	if c.top == "" {
		return path(c.p, m(pShape)) + path(c.f, m(fApart))
	}
	return path(c.top, m(topShape)) + path(c.f, m(fShape)) + path(c.p, m(pShape))
}

// fit draws the block for a pixel grid: a letter's strokes are stem pixels wide and the room
// between them gap pixels, so every upright edge stands on a whole pixel, and a cell is row
// pixels high. x and y are where the block's left corner stands.
type fit struct{ size, stem, gap, row, x, y float64 }

// fits are the sizes Windows asks for. The smallest is the website's favicon; from 64 pixels on
// the shapes fall on the grid by themselves.
var fits = []fit{
	{16, 2, 3, 1.931, 1, 2.931},
	{20, 2, 4, 2, 2, 5},
	{24, 3, 4, 2.5, 2, 5.5},
	{32, 3, 6, 3, 4, 8},
	{40, 4, 8, 4, 4, 10},
	{48, 5, 8, 4.5, 6, 12},
	{64, 6, 12, 6, 8, 16},
	{128, 12, 24, 12, 16, 32},
	{256, 24, 48, 24, 32, 64},
}

// place moves the numbers of a shape's outline onto the grid: across, cell by cell; down, by one
// scale.
func (f fit) place(d string) string {
	half := f.gap / 2
	at := []float64{0, f.stem, f.stem + half, f.stem + f.gap, 2*f.stem + f.gap} // the edges of a letter's four cells
	across := func(x float64) float64 {
		turn := 0.0
		if x > 8 {
			x, turn = x-8, at[4]
		}
		i := min(int(x/2), 3)
		return f.x + turn + at[i] + (at[i+1]-at[i])*(x-float64(2*i))/2
	}
	return remap(d, func(x, y float64) (float64, float64) { return across(x), f.y + y*f.row/2 })
}

// remap changes every point of an outline made of M, L and Z.
func remap(d string, to func(x, y float64) (float64, float64)) string {
	num := func(v float64) string { return strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64) }
	var b strings.Builder
	for _, part := range strings.FieldsFunc(strings.NewReplacer("M", "|M", "L", "|L", "Z", "|Z").Replace(d), func(r rune) bool { return r == '|' }) {
		b.WriteByte(part[0])
		if part[0] == 'Z' {
			continue
		}
		var x, y float64
		if _, err := fmt.Sscan(part[1:], &x, &y); err != nil {
			panic("appicon: outline " + part)
		}
		x, y = to(x, y)
		b.WriteString(num(x) + " " + num(y))
	}
	return b.String()
}

// iconSVG is the application icon: the mark on a dark tile, drawn for one size.
func iconSVG(f fit) string {
	s := strconv.Itoa(int(f.size))
	return `<svg xmlns="http://www.w3.org/2000/svg" width="` + s + `" height="` + s + `" viewBox="0 0 ` + s + " " + s + "\">\n" +
		note("PyxForge's application icon") +
		fmt.Sprintf("  <rect width=%q height=%q rx=\"%g\" ry=\"%g\" fill=%q/>\n", s, s, f.size*3/16, f.size*3/16, tileInk) +
		onDark.block(f.place) + "</svg>\n"
}

// markSVG is the mark alone.
func markSVG(what string, c inks) string {
	down := func(d string) string {
		return remap(d, func(x, y float64) (float64, float64) { return x, y + frameTop })
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"256\" height=\"256\" viewBox=\"0 0 %g %g\">\n", frameSide, frameSide) +
		note("PyxForge's mark, "+what) + c.block(down) + "</svg>\n"
}

// wordSVG is the name in its lettering.
func wordSVG(what string, c inks) string {
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%g\" height=\"%g\" viewBox=\"0 0 %g %g\">\n", wordWide, wordHigh, wordWide, wordHigh) +
		note("PyxForge's name, "+what) + fmt.Sprintf("  <g transform=\"translate(0 %g)\">\n", wordTop) + path(c.p, wordP) + path(c.f, wordF) + "  </g>\n</svg>\n"
}

// logoSVG is the logo: the mark and the name beside it. The block stands a little higher than the
// letters and as deep as the y.
func logoSVG(what string, c inks) string {
	const scale, gap, top = 10.3448, 30.0, 25.0
	left := 16*scale + gap
	w := left + wordWide
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%.0f\" height=\"160\" viewBox=\"0 0 %.0f 160\">\n", w, w) +
		note("PyxForge's logo, "+what) +
		fmt.Sprintf("  <g transform=\"translate(0 %g) scale(%g)\">\n", top-4.31, scale) + c.block(func(d string) string { return d }) + "  </g>\n" +
		fmt.Sprintf("  <g transform=\"translate(%.2f %g)\">\n", left, top) + path(c.p, wordP) + path(c.f, wordF) + "  </g>\n</svg>\n"
}

// brandSVGs are the vector assets, by path.
func brandSVGs() map[string]string {
	out := map[string]string{markFolder + "icon.svg": iconSVG(fits[len(fits)-1])}
	for _, v := range []struct {
		suffix, what string
		c            inks
	}{{"", "for a dark background", onDark}, {"-light", "for a light background", onLight}, {"-mono", "in one colour", oneInk}} {
		out[markFolder+"mark"+v.suffix+".svg"] = markSVG(v.what, v.c)
		out[markFolder+"word"+v.suffix+".svg"] = wordSVG(v.what, v.c)
		out[markFolder+"logo"+v.suffix+".svg"] = logoSVG(v.what, v.c)
	}
	return out
}
