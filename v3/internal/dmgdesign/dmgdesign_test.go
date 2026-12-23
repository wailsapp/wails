package dmgdesign

import (
	"bytes"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultIsTheWindowADiskImageAlwaysHad(t *testing.T) {
	d := Default()
	if d.WindowWidth != 540 || d.WindowHeight != 380 || d.IconSize != 96 || d.TextSize != 12 {
		t.Fatalf("default is %+v", d)
	}
	if d.App != (Point{151, 164}) || d.Applications != (Point{388, 164}) {
		t.Fatalf("icons at %v and %v", d.App, d.Applications)
	}
	if app, folder := DefaultPositions(700, 500); app != (Point{196, 224}) || folder != (Point{504, 224}) {
		t.Fatalf("a 700 × 500 window has them at %v and %v", app, folder)
	}
}

func TestADesignReadsBackAsItWasWritten(t *testing.T) {
	root := t.TempDir()
	d := Default()
	d.WindowWidth, d.WindowHeight, d.IconSize, d.TextSize = 640, 420, 128, 14
	d.App, d.Applications = Point{170, 190}, Point{470, 200}
	d.Look = Look{Type: Gradient, From: "#102030", To: "#f0e0d0", Direction: Across, Color: "#ffffff"}
	if err := d.Save(root, File); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, File))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"background": "build/darwin/dmg-gradient.png"`) || strings.Contains(string(data), "background_color") {
		t.Fatalf("a gradient is a picture to packaging:\n%s", data)
	}
	back, err := Load(filepath.Join(root, File))
	if err != nil {
		t.Fatal(err)
	}
	want := d.Settle()
	if back.App != want.App || back.Applications != want.Applications || back.Look != want.Look || back.WindowWidth != 640 || back.IconSize != 128 || back.TextSize != 14 || back.Background != GradientPicture {
		t.Fatalf("read back %+v, wrote %+v", back, want)
	}
}

func TestASolidColourHasNoPictureAndWhatElseTheFileSaysIsKept(t *testing.T) {
	d, err := Parse([]byte(`{"window_width": 600, "volume_icon": "art/volume.icns", "design": {"background": {"type": "solid", "color": "#336699"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if app, folder := DefaultPositions(600, 380); d.App != app || d.Applications != folder {
		t.Fatalf("icons a file does not place are at %v and %v", d.App, d.Applications)
	}
	data, err := d.Encode()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"background_color": "#336699"`, `"volume_icon": "art/volume.icns"`, `"window_width": 600`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("no %s in:\n%s", want, data)
		}
	}
	if strings.Contains(string(data), `"background":`+" \"") {
		t.Errorf("a colour is not a picture:\n%s", data)
	}
}

func TestAGradientIsTheWindowsSizeAndEndsWithTheContent(t *testing.T) {
	root := t.TempDir()
	d := Default()
	d.WindowWidth, d.WindowHeight = 600, 400
	d.Look = Look{Type: Gradient, From: "#ff0000", To: "#0000ff", Direction: Down}
	if err := d.Save(root, File); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, GradientPicture))
	if err != nil {
		t.Fatal(err)
	}
	picture, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if size := picture.Bounds().Size(); size.X != 600 || size.Y != 400 {
		t.Fatalf("the picture is %v", size)
	}
	at := func(x, y int) color.NRGBA { return color.NRGBAModel.Convert(picture.At(x, y)).(color.NRGBA) }
	red, blue := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}
	if at(0, 0) != red || at(599, 0) != red {
		t.Errorf("the top is %v", at(0, 0))
	}
	// The last colour is reached at the foot of the content and goes on under it.
	if at(300, 400-TitleBar-1) != blue || at(300, 399) != blue {
		t.Errorf("the foot is %v then %v", at(300, 400-TitleBar-1), at(300, 399))
	}
	d.Look.Direction = Across
	across := d.GradientImage()
	if got := color.NRGBAModel.Convert(across.At(0, 200)); got != red {
		t.Errorf("left is %v", got)
	}
	if got := color.NRGBAModel.Convert(across.At(599, 200)); got != blue {
		t.Errorf("right is %v", got)
	}
}

func TestIconsStayInsideTheWindowAndSnapIntoLine(t *testing.T) {
	d := Default()
	if got := d.Clamp(Point{-50, 9000}); got != (Point{48, 380 - TitleBar - 48 - d.LabelHeight()}) {
		t.Fatalf("clamped to %v", got)
	}
	if got := d.Clamp(Point{9000, -5}); got != (Point{540 - 48, 48}) {
		t.Fatalf("clamped to %v", got)
	}
	got, vertical, horizontal := d.Snap(Point{273, 160}, Point{388, 164}, 6)
	if got != (Point{270, 164}) || !vertical || !horizontal {
		t.Fatalf("snapped to %v (%v, %v)", got, vertical, horizontal)
	}
	if got, vertical, horizontal := d.Snap(Point{100, 100}, Point{388, 164}, 6); got != (Point{100, 100}) || vertical || horizontal {
		t.Fatalf("snapped with nothing in reach: %v", got)
	}
}

func TestReferencesAreTheFilesADesignNames(t *testing.T) {
	got := References([]byte(`{"background": "a.png", "volume_icon": "v.icns", "files": "Read Me=README.md, Licence = LICENSE", "window_width": 1}`))
	if strings.Join(got, " ") != "a.png v.icns README.md LICENSE" {
		t.Fatalf("got %v", got)
	}
}
