package main

import (
	"encoding/xml"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackageVersion(t *testing.T) {
	for in, want := range map[string]string{"3.1.0": "3.1.0.0", "3.1.0-rc.1": "3.1.0.0", "10.20.30": "10.20.30.0"} {
		if got, err := packageVersion(in); err != nil || got != want {
			t.Errorf("packageVersion(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "3.1", "v3.1.0", "3.1.0.4"} {
		if _, err := packageVersion(bad); err == nil {
			t.Errorf("packageVersion(%q) took it", bad)
		}
	}
}

// manifestDoc is the part of AppxManifest.xml the Store checks against Partner Center.
type manifestDoc struct {
	Identity struct {
		Name      string `xml:"Name,attr"`
		Publisher string `xml:"Publisher,attr"`
		Version   string `xml:"Version,attr"`
		Arch      string `xml:"ProcessorArchitecture,attr"`
	} `xml:"Identity"`
	Properties struct {
		DisplayName          string `xml:"DisplayName"`
		PublisherDisplayName string `xml:"PublisherDisplayName"`
		Logo                 string `xml:"Logo"`
	} `xml:"Properties"`
	Family struct {
		Min string `xml:"MinVersion,attr"`
	} `xml:"Dependencies>TargetDeviceFamily"`
	App struct {
		Executable string `xml:"Executable,attr"`
		EntryPoint string `xml:"EntryPoint,attr"`
	} `xml:"Applications>Application"`
	Capabilities []struct {
		Name string `xml:"Name,attr"`
	} `xml:"Capabilities>Capability"`
}

// TestManifest: the identity is what was given, escaped; the app is a full-trust desktop app
// with runFullTrust and no other capability; the version is four parts.
func TestManifest(t *testing.T) {
	c := config{name: "Obstinix.PyxForge", publisher: `CN=A & B "Co"`, display: "Obstinix <dev>"}
	data, err := renderManifest(c, "3.1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	var m manifestDoc
	if err := xml.Unmarshal(data, &m); err != nil {
		t.Fatalf("not well-formed: %v\n%s", err, data)
	}
	if m.Identity.Name != c.name || m.Identity.Publisher != c.publisher || m.Identity.Version != "3.1.0.0" || m.Identity.Arch != "x64" {
		t.Errorf("identity %+v", m.Identity)
	}
	if m.Properties.DisplayName != "PyxForge" || m.Properties.PublisherDisplayName != c.display {
		t.Errorf("properties %+v", m.Properties)
	}
	if m.App.Executable != "PyxForge.exe" || m.App.EntryPoint != "Windows.FullTrustApplication" || m.Family.Min != minWindows {
		t.Errorf("application %+v, min %s", m.App, m.Family.Min)
	}
	if len(m.Capabilities) != 1 || m.Capabilities[0].Name != "runFullTrust" {
		t.Errorf("capabilities %+v: only runFullTrust, which every desktop app needs", m.Capabilities)
	}
}

func TestIdentityChecks(t *testing.T) {
	good := config{name: placeholderName, publisher: placeholderPublisher, display: placeholderDisplay}
	if err := good.check(); err != nil {
		t.Errorf("the placeholders are refused: %v", err)
	}
	if !good.placeholders() {
		t.Error("the placeholders are not recognised as such")
	}
	for _, bad := range []config{
		{name: "Py", publisher: "CN=x", display: "x"},
		{name: "has space", publisher: "CN=x", display: "x"},
		{name: "Good.Name", publisher: "O=x", display: "x"},
		{name: "Good.Name", publisher: "CN=x", display: " "},
	} {
		if bad.check() == nil {
			t.Errorf("%+v was taken", bad)
		}
	}
}

// TestLayout builds the layout from a stand-in staged folder: the files are copied, the manifest
// is written, and each logo is a real PNG of the size the manifest's slot asks for.
func TestLayout(t *testing.T) {
	in := t.TempDir()
	for _, f := range []string{"PyxForge.exe", "pyxforge.com", filepath.Join("git", "cmd", "git.exe")} {
		os.MkdirAll(filepath.Dir(filepath.Join(in, f)), 0o755)
		if err := os.WriteFile(filepath.Join(in, f), []byte(f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := t.TempDir()
	c := config{version: "3.1.0-rc.1", in: in, out: out, name: placeholderName, publisher: placeholderPublisher,
		display: placeholderDisplay, icon: filepath.Join("..", "..", "internal", "ui", "brand", "icon.svg"), layoutOnly: true}
	if err := run(c); err != nil {
		t.Fatal(err)
	}
	layout := filepath.Join(out, "layout")
	if b, err := os.ReadFile(filepath.Join(layout, "git", "cmd", "git.exe")); err != nil || string(b) != filepath.Join("git", "cmd", "git.exe") {
		t.Errorf("the staged files were not copied: %v", err)
	}
	// The console build under an .exe name, which a manifest can name.
	if b, err := os.ReadFile(filepath.Join(layout, consoleExe)); err != nil || string(b) != "pyxforge.com" {
		t.Errorf("the console build is not %s: %v", consoleExe, err)
	}
	if _, err := os.Stat(filepath.Join(layout, "pyxforge.com")); err == nil {
		t.Error("pyxforge.com is still in the layout")
	}
	m, err := os.ReadFile(filepath.Join(layout, "AppxManifest.xml"))
	if err != nil || !strings.Contains(string(m), `Version="3.1.0.0"`) {
		t.Fatalf("manifest: %v\n%s", err, m)
	}
	for _, l := range logos {
		f, err := os.Open(filepath.Join(layout, "Assets", l.name))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s is not a PNG: %v", l.name, err)
		}
		if b := img.Bounds(); b.Dx() != l.width || b.Dy() != l.height {
			t.Errorf("%s is %dx%d, want %dx%d", l.name, b.Dx(), b.Dy(), l.width, l.height)
		}
		if !strings.Contains(string(m), `Assets\`+l.name) {
			t.Errorf("the manifest does not use %s", l.name)
		}
	}
}
