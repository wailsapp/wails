package stage

import (
	"bytes"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestReducedMotionSpinnerPixelsStayFixed(t *testing.T) {
	b := glassTestBackend(t, 120, 80, 1)
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 120, 80, 1, fluidui.NeutralLight(), b)
	if err != nil {
		t.Fatal(err)
	}
	app := fluidui.NewUI()
	app.ReducedMotion = true
	if err := app.Add(&fluidui.Widget{ID: "spinner", Kind: fluidui.SpinnerKind, Bounds: fluidui.Rect{X: 20, Y: 20, W: 24, H: 24}}); err != nil {
		t.Fatal(err)
	}
	r.Clear()
	app.Draw(r)
	first := glassPixels(t, b)
	app.AnimationTime = .17
	r.Clear()
	app.Draw(r)
	if !bytes.Equal(first.Pix, glassPixels(t, b).Pix) {
		t.Fatal("reduced-motion spinner rotated")
	}
	app.ReducedMotion = false
	r.Clear()
	app.Draw(r)
	if bytes.Equal(first.Pix, glassPixels(t, b).Pix) {
		t.Fatal("normal spinner did not rotate")
	}
}

func TestDemandGalleryStopsSubmittingWhenReducedAndSettled(t *testing.T) {
	b := glassTestBackend(t, 772, 636, 1)
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 772, 636, 1, fluidui.NeutralLight(), b)
	if err != nil {
		t.Fatal(err)
	}
	app, paint := gallery.FlexGallery(r.Theme)
	app.ReducedMotion = true
	g := &Stage{UI: app, Renderer: r, Width: 772, Height: 636, Paint: paint, PaintOnDemand: true, GPUFrame: func() *gpu.Image { return b.Image() }}
	g.Draw(nil)
	if g.layoutError != nil {
		// A failed frame returns before the frame observer, so a settled-frame
		// count of zero would otherwise pass without drawing anything.
		t.Fatal(g.layoutError)
	}
	// Static gallery photos upload once on the first frame. Only subsequent
	// effects/idle work must avoid texture uploads.
	b.ResetStats()
	glassPixels(t, b) // Verify the retained frame contains actual GPU output.
	b.ResetStats()
	repaints := 0
	g.FrameObserver = func(f FrameMetrics) {
		if f.Repainted {
			repaints++
		}
	}
	for i := 1; i <= 120; i++ {
		app.AnimationTime = float64(i) / 60
		g.stepAnimations()
		g.Draw(nil)
	}
	if stats := b.Stats(); repaints != 0 || stats.DrawCalls != 0 || stats.Primitives != 0 || stats.TextureUploads != 0 {
		t.Fatalf("settled GPU gallery repainted %d times: %+v", repaints, stats)
	}
	g.Invalidate()
	g.Draw(nil)
	// The scene is submitted again: its primitives reach the backend. Whether pixels are
	// drawn too (DrawCalls) is up to the retained frame, which draws only what differs from
	// the frame before, and an invalidated but unchanged scene differs nowhere.
	if stats := b.Stats(); repaints != 1 || stats.Primitives == 0 {
		t.Fatalf("explicit invalidation did not resubmit the scene: repaints=%d %+v err=%v", repaints, stats, g.layoutError)
	}
}

// This measures CPU update/submission cost, not asynchronous GPU execution or
// display latency. Both modes use the same real GPU gallery and settled state.
func BenchmarkSettledGallerySubmission(b *testing.B) {
	for _, demand := range []bool{false, true} {
		name := "every-update"
		if demand {
			name = "on-demand"
		}
		b.Run(name, func(b *testing.B) {
			backend := glassTestBackend(b, 772, 636, 1)
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 772, 636, 1, fluidui.NeutralLight(), backend)
			if err != nil {
				b.Fatal(err)
			}
			app, paint := gallery.FlexGallery(r.Theme)
			app.ReducedMotion = true
			g := &Stage{UI: app, Renderer: r, Width: 772, Height: 636, Paint: paint, PaintOnUpdate: true, PaintOnDemand: demand, GPUFrame: func() *gpu.Image { return backend.Image() }}
			g.Draw(nil)
			if g.layoutError != nil {
				b.Fatal(g.layoutError) // (a failed frame would time the error path)
			}
			backend.ResetStats()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				g.frames++
				app.AnimationTime = float64(i+1) / 60
				g.stepAnimations()
				g.Draw(nil)
			}
			b.StopTimer()
			b.ReportMetric(float64(backend.Stats().DrawCalls)/float64(b.N), "submits/op")
			b.ReportMetric(float64(backend.Stats().TextureUploads)/float64(b.N), "uploads/op")
		})
	}
}

func TestEffectsGalleryGPU(t *testing.T) {
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		name := "light"
		path := os.Getenv("FLUIDUI_EFFECTS_PNG")
		if theme.Dark {
			name = "dark"
			if path != "" {
				path = strings.TrimSuffix(path, filepath.Ext(path)) + "-dark.png"
			}
		}
		t.Run(name, func(t *testing.T) { renderEffectsGallery(t, theme, path) })
	}
}

func renderEffectsGallery(t *testing.T, theme fluidui.Theme, output string) {
	t.Helper()
	b := glassTestBackend(t, 772, 900, 1)
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 772, 900, 1, theme, b)
	if err != nil {
		t.Fatal(err)
	}
	app, paint := gallery.FlexGallery(r.Theme)
	app.MeasureWidget = r.MeasureWidget
	if err := app.Layout(fluidui.Rect{W: 772, H: 900}); err != nil {
		t.Fatal(err)
	}
	if err := app.ScrollTo("body", 0, 1e6); err != nil {
		t.Fatal(err)
	}
	r.Clear()
	paint(r)
	app.Draw(r)
	b.Image()
	b.ResetStats()
	box, ok := app.Bounds("effects-tilt")
	if !ok {
		t.Fatal("missing transform example")
	}
	app.PointerDown(box.X+box.W/2, box.Y+box.H/2)
	app.PointerUp(box.X+box.W/2, box.Y+box.H/2)
	app.StepEffects()
	app.AnimationTime = .5
	r.Clear()
	paint(r)
	app.Draw(r)
	// The interaction changes the gallery event log. Warm its new glyphs
	// before measuring the subsequent material/composition frame.
	b.Image()
	b.ResetStats()
	r.Clear()
	paint(r)
	app.Draw(r)
	pixels := glassPixels(t, b)
	if output != "" {
		f, err := os.Create(output)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, pixels)
		closeErr := f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	}
	t.Logf("steady gallery GPU submissions: %+v", b.Stats())
}

func TestSurfaceGradientBorderAndInsetPixels(t *testing.T) {
	b := glassTestBackend(t, 160, 120, 1)
	b.Clear(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	gradient := &fluidui.Gradient{X1: 1, Stops: []fluidui.ColorStop{{Offset: 0, Color: color.NRGBA{R: 255, A: 255}}, {Offset: 1, Color: color.NRGBA{B: 255, A: 255}}}}
	b.DrawSurface(fluidui.Rect{X: 20, Y: 20, W: 100, H: 60}, fluidui.SurfaceStyle{Radius: 8, Fill: fluidui.Paint{Gradient: gradient}, BorderWidth: 2, Border: fluidui.Paint{Color: color.NRGBA{G: 255, A: 255}}, Shadows: []fluidui.BoxShadow{{Y: 4, Blur: 4, Color: color.NRGBA{A: 128}, Inset: true}}})
	p := glassPixels(t, b)
	left, right := p.RGBAAt(30, 50), p.RGBAAt(110, 50)
	if left.R < 200 || left.B > 45 || right.B < 200 || right.R > 45 {
		t.Fatalf("gradient stops: %v %v", left, right)
	}
	if c := p.RGBAAt(70, 20); c.G < 240 || c.R > 10 || c.B > 10 {
		t.Fatalf("border: %v", c)
	}
	if top, middle := p.RGBAAt(70, 23), p.RGBAAt(70, 50); int(top.R)+int(top.B) >= int(middle.R)+int(middle.B)-30 {
		t.Fatalf("inset did not shade inner edge: %v %v", top, middle)
	}
	if c := p.RGBAAt(20, 20); c.R < 245 || c.G < 245 || c.B < 245 {
		t.Fatalf("rounded corner leaked: %v", c)
	}
}

func TestCompositionNestedOpacityTransformFadeAndClip(t *testing.T) {
	b := glassTestBackend(t, 160, 120, 1)
	b.Clear(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	box := fluidui.Rect{X: 20, Y: 20, W: 60, H: 60}
	b.Clip(fluidui.Rect{X: 0, Y: 0, W: 85, H: 120}, 0, func() {
		b.Compose(box, fluidui.Composition{Opacity: .5, Transform: fluidui.Transform{X: 20}, Fade: fluidui.FadeEdges{Left: 20}}, func() {
			b.Compose(box, fluidui.Composition{Opacity: .5}, func() {
				b.Fill(box, 0, color.NRGBA{R: 255, A: 255})
				b.Fill(box.Inset(5), 0, color.NRGBA{R: 255, A: 255})
			})
		})
	})
	p := glassPixels(t, b)
	if c := p.RGBAAt(70, 50); c.R != 255 || c.G < 189 || c.G > 193 || c.B != c.G {
		t.Fatalf("group alpha applied incorrectly: %v", c)
	}
	if c := p.RGBAAt(44, 50); c.G < 237 || c.G > 245 {
		t.Fatalf("fade or translation incorrect: %v", c)
	}
	for _, x := range []int{25, 90} {
		if c := p.RGBAAt(x, 50); c != (color.RGBA{255, 255, 255, 255}) {
			t.Fatalf("clip/transform leaked at %d: %v", x, c)
		}
	}
}

func TestSurfaceHardStopsAndRadialGradient(t *testing.T) {
	b := glassTestBackend(t, 160, 120, 1)
	b.Clear(color.NRGBA{A: 255})
	white, black := color.NRGBA{R: 255, G: 255, B: 255, A: 255}, color.NRGBA{A: 255}
	g := &fluidui.Gradient{X1: 1, Stops: []fluidui.ColorStop{{Offset: 0, Color: white}, {Offset: .5, Color: white}, {Offset: .5, Color: black}, {Offset: 1, Color: black}}}
	b.DrawSurface(fluidui.Rect{X: 10, Y: 10, W: 100, H: 30}, fluidui.SurfaceStyle{Fill: fluidui.Paint{Gradient: g}})
	g = &fluidui.Gradient{Kind: fluidui.RadialGradient, X0: .5, Y0: .5, X1: .5, Y1: .5, Stops: []fluidui.ColorStop{{Offset: 0, Color: white}, {Offset: 1, Color: black}}}
	b.DrawSurface(fluidui.Rect{X: 20, Y: 50, W: 60, H: 60}, fluidui.SurfaceStyle{Fill: fluidui.Paint{Gradient: g}})
	p := glassPixels(t, b)
	if p.RGBAAt(59, 25).R != 255 || p.RGBAAt(60, 25).R != 0 {
		t.Fatal("hard stop blended")
	}
	if p.RGBAAt(50, 80).R < 245 || p.RGBAAt(21, 80).R > 20 {
		t.Fatal("radial coordinates incorrect")
	}
}
