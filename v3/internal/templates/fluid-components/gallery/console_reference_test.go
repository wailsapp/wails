//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package gallery

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A renderer that does not apply the slide, as the CPU one wails3 shot uses does not,
// must still not show the closed console: its terminal's cursor once showed as a blue
// line at the top left of the gallery.
func TestClosedConsoleDrawsNothingWithoutItsSlide(t *testing.T) {
	d := &Demo{UI: fluidui.NewUI()}
	if err := d.addConsole(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	viewport := fluidui.Rect{W: 390, H: 800}
	d.UI.Viewport = viewport
	if err := d.UI.Layout(viewport); err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewRenderer(390, 800, 1, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	cursor := colorNRGBA(128, 174, 255, 255) // the console terminal's cursor
	count := func() (n int) {
		r.Clear()
		d.UI.DrawViewport(r, viewport)
		img := r.Image()
		for y := 0; y < 120; y++ {
			for x := 0; x < 120; x++ {
				if c := img.RGBAAt(x, y); c.R == cursor.R && c.G == cursor.G && c.B == cursor.B && c.A > 0 {
					n++
				}
			}
		}
		return n
	}
	if n := count(); n != 0 {
		t.Fatalf("closed console drew %d cursor pixels", n)
	}
	d.console.progress = 1
	d.console.applyTransform()
	if o := d.console.root.Opacity; o != nil && *o < 1 {
		t.Fatalf("open console is hidden: opacity %g", *o)
	}
}
