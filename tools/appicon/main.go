// Command appicon writes PyxForge's brand assets from the one definition in brand.go: the
// vector files (the icon; the mark, the name and both together, for dark and light backgrounds
// and in one colour), the PNG of the icon, the Windows .ico (16 to 256 pixels, each size
// drawn for its own pixels) that tools/winpkg puts into PyxForge.exe and the installer, and the
// installer's own pictures.
// TestIconsAreCurrent checks that the files in the repository match what this writes.
//
//	go run ./tools/appicon
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

const (
	appPNG = markFolder + "icon.png"          // 256 pixels, the window's icon and the Linux packages'
	winICO = "packaging/windows/pyxforge.ico" // every size Windows asks for: shell, taskbar, Start menu, high-DPI displays
	appICO = markFolder + "icon.ico"          // the same, for the running window
)

func main() {
	out := flag.String("out", "", "write under this folder instead of the repository")
	flag.Parse()
	files, err := render()
	if err != nil {
		fmt.Fprintln(os.Stderr, "appicon:", err)
		os.Exit(1)
	}
	for path, data := range files {
		path = filepath.Join(*out, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "appicon:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "appicon:", err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	}
}

// rasterize draws an SVG to a PNG, width pixels wide, keeping its proportions.
func rasterize(svg string, width int) ([]byte, error) {
	icon, err := oksvg.ReadIconStream(strings.NewReader(svg), oksvg.StrictErrorMode)
	if err != nil {
		return nil, err
	}
	height := int(float64(width)*icon.ViewBox.H/icon.ViewBox.W + 0.5)
	icon.SetTarget(0, 0, float64(width), float64(height))
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	icon.Draw(rasterx.NewDasher(width, height, rasterx.NewScannerGV(width, height, img, img.Bounds())), 1)
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// render returns the files appicon writes, by path.
func render() (map[string][]byte, error) {
	files := map[string][]byte{}
	for path, svg := range brandSVGs() {
		files[path] = []byte(svg)
	}
	var images [][]byte
	for _, f := range fits {
		b, err := rasterize(iconSVG(f), int(f.size))
		if err != nil {
			return nil, err
		}
		images = append(images, b)
	}
	pictures, err := wizardPictures()
	if err != nil {
		return nil, err
	}
	maps.Copy(files, pictures)
	files[appPNG] = images[len(images)-1]
	files[winICO] = ico(images)
	files[appICO] = files[winICO]
	return files, nil
}

// ico packs PNG images into an .ico file: a header, one directory entry per image, then the
// images. Windows Vista and later read PNG entries at every size.
func ico(images [][]byte) []byte {
	var b bytes.Buffer
	le := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	le(uint16(0))           // reserved
	le(uint16(1))           // type: icon
	le(uint16(len(images))) // count
	offset := 6 + 16*len(images)
	for i, img := range images {
		dim := uint8(int(fits[i].size) % 256) // 0 means 256
		le(dim)
		le(dim)
		le(uint8(0))  // no palette
		le(uint8(0))  // reserved
		le(uint16(1)) // colour planes
		le(uint16(32))
		le(uint32(len(img)))
		le(uint32(offset))
		offset += len(img)
	}
	for _, img := range images {
		b.Write(img)
	}
	return b.Bytes()
}
