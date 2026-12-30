package constructor

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A Lucide icon: strokes, arcs and a circle, drawn in currentColor.
const lucideBug = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m8 2 1.88 1.88"/><path d="M14.12 3.88 16 2"/><path d="M9 7.13v-1a3.003 3.003 0 1 1 6 0v1"/><path d="M12 20c-3.3 0-6-2.7-6-6v-3a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v3c0 3.3-2.7 6-6 6"/><path d="M12 20v-9"/><circle cx="12" cy="17" r="1"/></svg>`

// A logo: filled shapes in a group moved by a transform, one with a hole.
const filledLogo = `<svg viewBox="0 0 100 50"><rect width="100" height="50" fill="#fff"/><g transform="translate(10 5)"><circle cx="20" cy="20" r="20" fill="rgb(220, 40, 40)"/><path fill-rule="evenodd" fill="#2255cc" d="M50 0h30v40H50z M60 10h10v20H60z"/></g></svg>`

func pixel(b *fluidui.Bitmap, x, y int) color.NRGBA {
	return color.NRGBAModel.Convert(b.Pixels().At(x, y)).(color.NRGBA)
}

func saveForLooking(t *testing.T, name string, b *fluidui.Bitmap) {
	if dir := os.Getenv("SVG_PREVIEW_DIR"); dir != "" {
		file, err := os.Create(filepath.Join(dir, name))
		if err == nil {
			_ = png.Encode(file, b.Pixels())
			file.Close()
		}
	}
}

func TestAnArcBecomesCurvesOnItsCircle(t *testing.T) {
	curves := arcCurves(-10, 0, 10, 10, 0, false, true, 10, 0) // half a circle about the origin
	if len(curves) < 2 {
		t.Fatalf("half a circle came as %d curves", len(curves))
	}
	for _, c := range curves {
		if r := math.Hypot(c[4], c[5]); math.Abs(r-10) > .01 {
			t.Fatalf("a curve ends at radius %v", r)
		}
	}
	if got := withoutArcs("M0 0L10 10"); got != "M0 0L10 10" {
		t.Fatalf("path data without arcs was changed: %q", got)
	}
	if got := withoutArcs("M2 2a2 2 0 0 1 4 0"); strings.ContainsAny(got, "Aa") || !strings.Contains(got, "C") {
		t.Fatalf("an arc was left: %q", got)
	}
}

func TestAnSVGPreviewsAsThePictureItDraws(t *testing.T) {
	ink := color.NRGBA{R: 20, G: 20, B: 20, A: 255}
	icon, width, height, err := renderSVG([]byte(lucideBug), ink)
	if err != nil || width != 24 || height != 24 {
		t.Fatalf("icon: %v, %gx%g", err, width, height)
	}
	saveForLooking(t, "bug.png", icon)
	size, _ := icon.Size()
	at := func(x, y float64) color.NRGBA {
		return pixel(icon, int(x*float64(size)/24), int(y*float64(size)/24))
	}
	if c := at(12, 15); c.A < 200 { // the stroke down the middle, M12 20v-9
		t.Fatalf("no stroke at the bug's middle: %v", c)
	}
	if c := at(9, 15); c.A > 40 { // inside the body, which is not filled
		t.Fatalf("an unfilled shape was filled: %v", c)
	}
	if c := at(12, 6.1); c.A < 150 { // the head's arc
		t.Fatalf("the arc at the head is missing: %v", c)
	}

	logo, _, _, err := renderSVG([]byte(filledLogo), ink)
	if err != nil {
		t.Fatal(err)
	}
	saveForLooking(t, "logo.png", logo)
	w, h := logo.Size()
	at2 := func(x, y float64) color.NRGBA { return pixel(logo, int(x*float64(w)/100), int(y*float64(h)/50)) }
	if c := at2(30, 25); c.R < 200 || c.G > 80 { // the circle, moved by the group
		t.Fatalf("the circle is %v", c)
	}
	if c := at2(62, 10); c.B < 180 || c.R > 60 { // the blue frame
		t.Fatalf("the frame is %v", c)
	}
	if c := at2(75, 25); c.R < 240 || c.G < 240 { // its hole shows the white behind
		t.Fatalf("the hole is %v", c)
	}
}

func TestAnSVGFileOpensAsAPicture(t *testing.T) {
	e, dir := treeFixture(t)
	if err := os.WriteFile(filepath.Join(dir, "bug.svg"), []byte(lucideBug), 0o644); err != nil {
		t.Fatal(err)
	}
	e.code.moveTo = "bug.svg"
	e.Tick()
	if e.code.panel == nil || e.code.panel.image == nil || !strings.Contains(e.code.panel.title(), "SVG 24 × 24") {
		t.Fatalf("no picture; status %q", e.Status)
	}
	// One it cannot draw opens as text.
	if err := os.WriteFile(filepath.Join(dir, "empty.svg"), []byte(`<svg viewBox="0 0 10 10"><text>hi</text></svg>`), 0o644); err != nil {
		t.Fatal(err)
	}
	e.code.moveTo = "empty.svg"
	e.Tick()
	if e.code.panel == nil || !e.code.panel.plain {
		t.Fatalf("an SVG with nothing to draw did not open as text; status %q", e.Status)
	}
}

var _ = image.Rect
