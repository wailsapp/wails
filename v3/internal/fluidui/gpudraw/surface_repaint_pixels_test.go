//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestDrawSurfaceMatchesAFullDraw plays a page that changes every frame in an interface that does
// not, as stage.Stage does with a PartialSurface, and compares every repainted frame with
// the full draw of the same state, pixel by pixel over the whole target.
func TestDrawSurfaceMatchesAFullDraw(t *testing.T) {
	for _, scale := range []float64{1, 2} {
		t.Run(fmt.Sprintf("scale-%g", scale), func(t *testing.T) {
			const w, h = 420, 300
			b, err := New(int(w*scale), int(h*scale), scale, "../assets/Inter.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, int(w*scale), int(h*scale), scale, fluidui.NeutralLight(), b)
			if err != nil {
				b.Close()
				t.Fatal(err)
			}
			defer r.Close()
			u := fluidui.NewUI()
			u.MeasureWidget = r.MeasureWidget
			u.TrackInk(true)

			step := 0
			// the page: a texture at a fractional rectangle (its edges are half covered), drawn over an
			// opaque canvas, with a rounded translucent card and text on it
			texture := gpu.NewImage(240, 170)
			defer texture.Dispose()
			page := fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{Paint: func(r *fluidui.Renderer, bounds fluidui.Rect) {
				shade := uint8(40 + step*23)
				texture.Fill(color.NRGBA{R: shade, G: 200 - shade/2, B: uint8(90 + step*7), A: 255})
				_ = r.WithGPU(uihost.Key{}, func(g uihost.Backend[fluidui.Rect]) error {
					return g.(*Backend).DrawTexture(texture, fluidui.Rect{W: 240, H: 170}, bounds)
				})
				card := fluidui.Rect{X: bounds.X + 10 + float64(step%7)*6.3, Y: bounds.Y + 12.4, W: 90.7, H: 40}
				r.Fill(card, 8, color.NRGBA{R: 255, G: 255, B: 255, A: 150})
				r.Border(card, 8, 1, color.NRGBA{A: 90})
				r.Text(fluidui.Rect{X: card.X + 6, Y: card.Y + 6, W: 80, H: 20}, fmt.Sprintf("frame %d", step), 14, 500, color.NRGBA{A: 255}, false)
			}}).ID("page").
				WithBounds(fluidui.Rect{X: 100.4, Y: 40.3, W: 240.6, H: 170.35})

			err = u.AddTree(
				fluidui.NewLabel("FluidUI browser").ID("title").WithBounds(fluidui.Rect{X: 8, Y: 8, W: 200, H: 24}),
				fluidui.NewButton("Back", fluidui.ButtonProps{}).ID("back").WithBounds(fluidui.Rect{X: 8, Y: 40, W: 80, H: 32}),
				fluidui.NewButton("Forward", fluidui.ButtonProps{}).ID("forward").WithBounds(fluidui.Rect{X: 8, Y: 80, W: 80, H: 32}),
				fluidui.NewLabel("Sidebar text\nthat is not\nthe page").ID("left").WithBounds(fluidui.Rect{X: 8, Y: 130, W: 88, H: 80}),
				page,
				// over the page's right edge, painted after it: a button with the keyboard's focus ring and
				// a card with a soft shadow that spreads onto the page
				fluidui.NewButton("Over", fluidui.ButtonProps{}).ID("over").WithBounds(fluidui.Rect{X: 330, Y: 60, W: 70, H: 30}),
				fluidui.NewCustom(func(r *fluidui.Renderer, bb fluidui.Rect) {
					r.Shadow(bb, 10, 24, color.NRGBA{A: 110})
					r.Fill(bb, 10, color.NRGBA{R: 250, G: 250, B: 250, A: 255})
				}).ID("shadow").
					WithBounds(fluidui.Rect{X: 336, Y: 140, W: 70, H: 50}),
				fluidui.NewLabel("Ready").ID("status").WithBounds(fluidui.Rect{X: 8, Y: 270, W: 300, H: 20}),
			)
			if err != nil {
				t.Fatal(err)
			}
			u.KeyDown(fluidui.KeyTab, false) // (focus ring on the first button)
			viewport := fluidui.Rect{W: w, H: h}
			full := func() []byte {
				r.Clear()
				u.DrawViewport(r, viewport)
				return textImagePixels(b.Image())
			}
			full()
			var mismatches []string
			for step = 1; step <= 9; step++ {
				if why := u.SurfaceBlocker(r, "page"); why != "" {
					t.Fatalf("step %d: %s", step, why)
				}
				if !u.DrawSurface(r, "page") {
					t.Fatalf("step %d: DrawSurface refused", step)
				}
				got := textImagePixels(b.Image())
				want := full()
				if !bytes.Equal(got, want) {
					n, first := 0, -1
					for i := range got {
						if got[i] != want[i] {
							if first < 0 {
								first = i / 4
							}
							n++
						}
					}
					mismatches = append(mismatches, fmt.Sprintf("step %d: %d bytes differ, first at (%d,%d)", step, n, first%int(w*scale), first/int(w*scale)))
				}
			}
			if len(mismatches) > 0 {
				t.Fatalf("a partial frame is not the full frame:\n%v", mismatches)
			}
			// the comparison can tell: a partial frame of one step against the full frame of the next
			step++
			if !u.DrawSurface(r, "page") {
				t.Fatal("DrawSurface refused")
			}
			got := textImagePixels(b.Image())
			step++
			if bytes.Equal(got, full()) {
				t.Fatal("the comparison cannot tell two different frames apart")
			}
		})
	}
}
