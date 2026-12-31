package stage

import (
	"bytes"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"math"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func newScaleNativeTestGame(t *testing.T, width, height int) (*Stage, *float64, *int) {
	t.Helper()
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for GPU density replacement checks")
	}
	// The provider is deliberately mocked: this verifies GPU allocation and
	// presentation at changing densities, without claiming a monitor crossing.
	density := 1.0
	var backend *gpudraw.Backend
	allocations := 0
	create := func(width, height int, scale float64) (*fluidui.Renderer, error) {
		pw, ph := int(math.Ceil(float64(width)*scale)), int(math.Ceil(float64(height)*scale))
		b, err := gpudraw.New(pw, ph, scale, "")
		if err != nil {
			return nil, err
		}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, scale, fluidui.NeutralLight(), b)
		if err != nil {
			b.Close()
			return nil, err
		}
		backend = b
		allocations++
		return r, nil
	}
	r, err := create(width, height, density)
	if err != nil {
		t.Fatal(err)
	}
	g := &Stage{UI: fluidui.NewUI(), Renderer: r, Width: width, Height: height, PaintOnDemand: true,
		DeviceScaleFactor: func() float64 { return density }, ResizeRendererWithScale: create}
	t.Cleanup(func() {
		// Close the Game, not only its renderer: the Game owns the retained
		// frame texture. Then run the GPU work this test queued, so the next
		// test that reads pixels does not pay for it.
		g.Close()
		flushNativeGPU()
	})
	g.GPUFrame = func() *gpu.Image { return backend.Image() }
	g.Paint = func(r *fluidui.Renderer) {
		scale := r.Scale()
		for x := 0; x < int(math.Ceil(float64(g.Width)*scale)); x++ {
			ink := color.NRGBA{R: 255, A: 255}
			if x%2 != 0 {
				ink = color.NRGBA{B: 255, A: 255}
			}
			r.Fill(fluidui.Rect{X: float64(x) / scale, W: 1 / scale, H: float64(g.Height) + 1}, 0, ink)
		}
	}
	return g, &density, &allocations
}

func TestScaleResizeNativeTargetsPreservePhysicalPixels(t *testing.T) {
	g, density, allocations := newScaleNativeTestGame(t, 32, 16)
	var previous *gpu.Image
	for i, scale := range []float64{1, 2, 1} {
		*density = scale

		g.layout(32, 16)
		g.layout(32, 16)
		if g.layoutError != nil {
			t.Fatal(g.layoutError)
		}
		g.Draw(nil)
		target := g.GPUFrame()
		if target == previous || target.Bounds().Size() != image.Pt(int(32*scale), int(16*scale)) || *allocations != i+1 {
			t.Fatalf("density %g did not replace target exactly once: bounds=%v allocations=%d", scale, target.Bounds(), *allocations)
		}
		previous = target
		verifyDensityPixels(t, g, scale)
		g.layout(32, 16)
		if *allocations != i+1 {
			t.Fatal("steady native density reallocated its target")
		}
	}
}

func TestScaleResizeNativeFractionalViewportAndCrop(t *testing.T) {
	g, density, _ := newScaleNativeTestGame(t, 321, 241)
	if err := g.UI.Add(&fluidui.Widget{ID: "root", Kind: fluidui.FlexKind,
		Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}}); err != nil {
		t.Fatal(err)
	}
	*density = 1.25

	g.layout(321, 241)
	g.layout(321, 241)
	if g.layoutError != nil {
		t.Fatal(g.layoutError)
	}
	g.Draw(nil)
	want := fluidui.Rect{W: 321, H: 241}
	if bounds, _ := g.UI.Bounds("root"); bounds != want || g.UI.Viewport != want {
		t.Fatalf("native Draw changed logical viewport: root=%+v viewport=%+v", bounds, g.UI.Viewport)
	}
	if g.GPUFrame().Bounds().Size() != image.Pt(402, 302) {
		t.Fatal("fractional target did not allocate its ceil pixel size")
	}
	verifyDensityPixels(t, g, 1.25)
}

func verifyDensityPixels(t *testing.T, g *Stage, scale float64) {
	t.Helper()
	pw, ph := int(math.Ceil(float64(g.Width)*scale)), int(math.Ceil(float64(g.Height)*scale))
	final := gpu.NewImage(pw+2, ph+2)
	defer final.Deallocate()
	offscreen := gpu.NewImage(g.Width, g.Height)
	defer offscreen.Deallocate()
	var transform gpu.GeoM
	transform.Scale(scale, scale)
	g.DrawFinalScreen(final, offscreen, transform)
	pixels := make([]byte, final.Bounds().Dx()*final.Bounds().Dy()*4)
	final.ReadPixels(pixels)
	background := g.Renderer.Theme.Background
	bg := []byte{background.R, background.G, background.B, background.A}
	for x := range final.Bounds().Dx() {
		want := bg
		if float64(x)+.5 < float64(g.Width)*scale {
			want = []byte{255, 0, 0, 255}
			if x%2 != 0 {
				want = []byte{0, 0, 255, 255}
			}
		}
		i := (4*final.Bounds().Dx() + x) * 4
		if !bytes.Equal(pixels[i:i+4], want) {
			t.Fatalf("density %g physical column %d blurred/stale: %v, want %v", scale, x, pixels[i:i+4], want)
		}
	}
	// The last allocated row may lie beyond the logical edge at fractional
	// scale. A bright painted target margin must not leak into final output.
	for y := int(math.Ceil(float64(g.Height)*scale - .5)); y < final.Bounds().Dy(); y++ {
		i := (y*final.Bounds().Dx() + 4) * 4
		if !bytes.Equal(pixels[i:i+4], bg) {
			t.Fatalf("density %g surplus allocation row %d was not cropped: %v", scale, y, pixels[i:i+4])
		}
	}
}
