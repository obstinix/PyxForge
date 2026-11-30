// Command msixpkg packages PyxForge for the Microsoft Store as an MSIX: the files tools/winpkg
// stages for the installer (PyxForge.exe, pyxforge.com, the bundled MinGit, licenses and
// notices), an AppxManifest.xml, and the tile and Store logos drawn from the brand icon.
//
//	go run ./tools/winpkg -version 3.1.0 -no-installer
//	go run ./tools/msixpkg -version 3.1.0 -identity-name <Package/Identity/Name> \
//	    -publisher "<Package/Identity/Publisher>" -publisher-display-name "<Publisher display name>"
//
// The three identity values come from Partner Center (the app's Product identity page) once the
// name is reserved; until then the package carries placeholders that say so, which Partner Center
// rejects, as it should. The Store signs the package it distributes, so this writes it unsigned;
// -layout-only stops at the folder, which Windows in Developer Mode installs with
// Add-AppxPackage -Register for testing.
//
// It writes dist/msix/layout (the package's files) and dist/msix/PyxForge-<version>-x64.msix,
// built with the Windows SDK's makeappx.exe.
package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// Placeholders for what only Partner Center can give. They are valid in a manifest, so the layout
// installs for testing, and plainly not a real identity.
const (
	placeholderName      = "PLACEHOLDER.PyxForge"
	placeholderPublisher = "CN=PLACEHOLDER-FROM-PARTNER-CENTER"
	placeholderDisplay   = "PLACEHOLDER publisher display name"
)

// The oldest Windows the package installs on: 10 1809, the first with ConPTY, which the
// terminal needs; and the newest it was tested on.
const (
	minWindows    = "10.0.17763.0"
	testedWindows = "10.0.26100.0"
)

const description = "A native development environment for systems work: editor, terminal, builds, QEMU and GDB debugging, Git and a project graph in one window."

// consoleExe is the console build's name in the package.
const consoleExe = "pyxforge-cli.exe"

var versionRE = regexp.MustCompile(`^([0-9]+)\.([0-9]+)\.([0-9]+)(-[0-9A-Za-z.-]+)?$`)

// logos are the images the manifest names, in Assets/, at the sizes Windows and the Store use.
var logos = []struct {
	name          string
	width, height int
}{
	{"StoreLogo.png", 50, 50},
	{"Square44x44Logo.png", 44, 44},
	{"Square150x150Logo.png", 150, 150},
	{"Wide310x150Logo.png", 310, 150},
}

func main() {
	version := flag.String("version", "", "the release version, such as 3.1.0 or 3.1.0-rc.1")
	in := flag.String("in", "", "the staged files from tools/winpkg; default dist/windows/PyxForge-<version>")
	out := flag.String("out", filepath.Join("dist", "msix"), "the folder for the layout and the package")
	name := flag.String("identity-name", placeholderName, "Package/Identity/Name from Partner Center")
	publisher := flag.String("publisher", placeholderPublisher, "Package/Identity/Publisher from Partner Center (CN=…)")
	display := flag.String("publisher-display-name", placeholderDisplay, "Package/Properties/PublisherDisplayName from Partner Center")
	icon := flag.String("icon", filepath.Join("internal", "ui", "brand", "icon.svg"), "the icon the logos are drawn from")
	makeappx := flag.String("makeappx", "", "the Windows SDK's makeappx.exe; found in the usual places when empty")
	layoutOnly := flag.Bool("layout-only", false, "write the layout folder, not the .msix")
	flag.Parse()
	if *in == "" {
		*in = filepath.Join("dist", "windows", "PyxForge-"+*version)
	}
	err := run(config{version: *version, in: *in, out: *out, name: *name, publisher: *publisher,
		display: *display, icon: *icon, makeappx: *makeappx, layoutOnly: *layoutOnly})
	if err != nil {
		fmt.Fprintln(os.Stderr, "msixpkg:", err)
		os.Exit(1)
	}
}

type config struct {
	version, in, out, name, publisher, display, icon, makeappx string
	layoutOnly                                                 bool
}

// packageVersion is the four-part version MSIX needs. The Store keeps the fourth number for
// itself, so it is 0; a pre-release suffix has no place in it (3.1.0-rc.1 is 3.1.0.0).
func packageVersion(v string) (string, error) {
	m := versionRE.FindStringSubmatch(v)
	if m == nil {
		return "", fmt.Errorf("-version %q is not a version such as 3.1.0 or 3.1.0-rc.1", v)
	}
	return m[1] + "." + m[2] + "." + m[3] + ".0", nil
}

var identityName = regexp.MustCompile(`^[A-Za-z0-9.-]{3,50}$`)

func (c config) check() error {
	if !identityName.MatchString(c.name) {
		return fmt.Errorf("-identity-name %q: 3 to 50 letters, digits, dots or hyphens", c.name)
	}
	if !strings.HasPrefix(c.publisher, "CN=") {
		return fmt.Errorf("-publisher %q: a distinguished name such as CN=…, as Partner Center shows it", c.publisher)
	}
	if strings.TrimSpace(c.display) == "" {
		return errors.New("-publisher-display-name is empty")
	}
	return nil
}

func (c config) placeholders() bool {
	return c.name == placeholderName || c.publisher == placeholderPublisher || c.display == placeholderDisplay
}

func run(c config) error {
	pv, err := packageVersion(c.version)
	if err != nil {
		return err
	}
	if err := c.check(); err != nil {
		return err
	}
	for _, f := range []string{"PyxForge.exe", "pyxforge.com"} {
		if _, err := os.Stat(filepath.Join(c.in, f)); err != nil {
			return fmt.Errorf("%s: run go run ./tools/winpkg -version %s -no-installer first", filepath.Join(c.in, f), c.version)
		}
	}
	layout := filepath.Join(c.out, "layout")
	if err := os.RemoveAll(layout); err != nil {
		return err
	}
	if err := copyTree(c.in, layout); err != nil {
		return err
	}
	// An MSIX names only .exe programs, so the console build, pyxforge.com, is pyxforge-cli.exe
	// here: the same program, which the `pyxforge` command runs (the execution alias).
	if err := os.Rename(filepath.Join(layout, "pyxforge.com"), filepath.Join(layout, consoleExe)); err != nil {
		return err
	}
	if err := writeLogos(c.icon, filepath.Join(layout, "Assets")); err != nil {
		return err
	}
	manifest, err := renderManifest(c, pv)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(layout, "AppxManifest.xml"), manifest, 0o644); err != nil {
		return err
	}
	fmt.Println("layout:", layout)
	if c.placeholders() {
		fmt.Println("note: the package identity is a placeholder; Partner Center gives the real values when the name is reserved")
	}
	if c.layoutOnly {
		return nil
	}
	tool := c.makeappx
	if tool == "" {
		if tool, err = findMakeAppx(); err != nil {
			return err
		}
	}
	msix := filepath.Join(c.out, "PyxForge-"+c.version+"-x64.msix")
	os.Remove(msix)
	cmd := exec.Command(tool, "pack", "/o", "/h", "SHA256", "/d", layout, "/p", msix)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		os.Remove(msix)
		return fmt.Errorf("makeappx: %w", err)
	}
	fmt.Println("package:", msix)
	return nil
}

// manifest is AppxManifest.xml for a full-trust desktop app: PyxForge.exe in the Start menu, and
// `pyxforge` as a command (an execution alias to pyxforge-cli.exe, the console build).
const manifest = `<?xml version="1.0" encoding="utf-8"?>
<Package
  xmlns="http://schemas.microsoft.com/appx/manifest/foundation/windows10"
  xmlns:uap="http://schemas.microsoft.com/appx/manifest/uap/windows10"
  xmlns:uap3="http://schemas.microsoft.com/appx/manifest/uap/windows10/3"
  xmlns:desktop="http://schemas.microsoft.com/appx/manifest/desktop/windows10"
  xmlns:rescap="http://schemas.microsoft.com/appx/manifest/foundation/windows10/restrictedcapabilities"
  IgnorableNamespaces="uap uap3 desktop rescap">
  <Identity Name="{{name}}" Publisher="{{publisher}}" Version="{{version}}" ProcessorArchitecture="x64" />
  <Properties>
    <DisplayName>PyxForge</DisplayName>
    <PublisherDisplayName>{{display}}</PublisherDisplayName>
    <Logo>Assets\StoreLogo.png</Logo>
    <Description>{{description}}</Description>
  </Properties>
  <Dependencies>
    <TargetDeviceFamily Name="Windows.Desktop" MinVersion="{{min}}" MaxVersionTested="{{tested}}" />
  </Dependencies>
  <Resources>
    <Resource Language="en-us" />
  </Resources>
  <Applications>
    <Application Id="PyxForge" Executable="PyxForge.exe" EntryPoint="Windows.FullTrustApplication">
      <uap:VisualElements DisplayName="PyxForge" Description="{{description}}" BackgroundColor="transparent"
        Square150x150Logo="Assets\Square150x150Logo.png" Square44x44Logo="Assets\Square44x44Logo.png">
        <uap:DefaultTile Wide310x150Logo="Assets\Wide310x150Logo.png" />
      </uap:VisualElements>
      <Extensions>
        <uap3:Extension Category="windows.appExecutionAlias" Executable="pyxforge-cli.exe" EntryPoint="Windows.FullTrustApplication">
          <uap3:AppExecutionAlias>
            <desktop:ExecutionAlias Alias="pyxforge.exe" />
          </uap3:AppExecutionAlias>
        </uap3:Extension>
      </Extensions>
    </Application>
  </Applications>
  <Capabilities>
    <rescap:Capability Name="runFullTrust" />
  </Capabilities>
</Package>
`

func renderManifest(c config, version string) ([]byte, error) {
	esc := func(s string) string {
		var b bytes.Buffer
		xml.EscapeText(&b, []byte(s))
		return strings.ReplaceAll(b.String(), `"`, "&#34;")
	}
	r := strings.NewReplacer("{{name}}", esc(c.name), "{{publisher}}", esc(c.publisher), "{{version}}", version,
		"{{display}}", esc(c.display), "{{description}}", esc(description), "{{min}}", minWindows, "{{tested}}", testedWindows)
	out := []byte(r.Replace(manifest))
	// What is written must be well-formed: a value with a quote or an ampersand is escaped above.
	if err := xml.Unmarshal(out, new(struct{ XMLName xml.Name })); err != nil {
		return nil, fmt.Errorf("the manifest is not well-formed: %w", err)
	}
	return out, nil
}

// writeLogos draws the brand icon into each logo: square logos fill their square, the wide tile
// has the icon centred at the tile's height.
func writeLogos(iconPath, dir string) error {
	data, err := os.ReadFile(iconPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, l := range logos {
		side := min(l.width, l.height)
		icon, err := rasterize(data, side)
		if err != nil {
			return err
		}
		img := image.NewNRGBA(image.Rect(0, 0, l.width, l.height))
		at := image.Pt((l.width-side)/2, (l.height-side)/2)
		draw.Draw(img, icon.Bounds().Add(at), icon, image.Point{}, draw.Over)
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, l.name), b.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func rasterize(svg []byte, side int) (*image.NRGBA, error) {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(svg))
	if err != nil {
		return nil, err
	}
	icon.SetTarget(0, 0, float64(side), float64(side))
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	icon.Draw(rasterx.NewDasher(side, side, rasterx.NewScannerGV(side, side, img, img.Bounds())), 1)
	return img, nil
}

func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		dst := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		src, err := os.Open(p)
		if err != nil {
			return err
		}
		defer src.Close()
		w, err := os.Create(dst)
		if err != nil {
			return err
		}
		if _, err := io.Copy(w, src); err != nil {
			w.Close()
			return err
		}
		return w.Close()
	})
}

// findMakeAppx finds makeappx.exe in the newest Windows SDK installed.
func findMakeAppx() (string, error) {
	if runtime.GOOS != "windows" {
		return "", errors.New("makeappx.exe is a Windows SDK tool: pack on Windows, or use -layout-only")
	}
	if p, err := exec.LookPath("makeappx.exe"); err == nil {
		return p, nil
	}
	root := filepath.Join(os.Getenv("ProgramFiles(x86)"), "Windows Kits", "10", "bin")
	found, _ := filepath.Glob(filepath.Join(root, "10.*", "x64", "makeappx.exe"))
	if len(found) == 0 {
		return "", fmt.Errorf("makeappx.exe is not on PATH or in %s: install the Windows SDK, or pass -makeappx", root)
	}
	sort.Strings(found)
	return found[len(found)-1], nil
}
