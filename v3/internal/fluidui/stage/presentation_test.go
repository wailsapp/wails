package stage

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestPresentationUsesCombinedScaleAndScreenFilterPolicy(t *testing.T) {
	previous := gpu.IsScreenFilterEnabled()
	t.Cleanup(func() { gpu.SetScreenFilterEnabled(previous) })
	g := &Stage{Width: 640, Height: 360, frameState: frameState{frameSize: image.Pt(640, 360)}}
	for _, enabled := range []bool{true, false} {
		gpu.SetScreenFilterEnabled(enabled)
		for _, tc := range []struct {
			target, display float64
			filter          gpu.Filter
		}{
			{1, 1, gpu.FilterNearest}, {1, 1.25, gpu.FilterPixelated},
			{1, 1.5, gpu.FilterPixelated}, {1, 2, gpu.FilterNearest},
			{2, 2, gpu.FilterNearest}, {2, 1, gpu.FilterLinear},
			{2, 1.5, gpu.FilterLinear}, {1.5, 1.25, gpu.FilterLinear},
			{1.25, 1.25, gpu.FilterNearest}, {.5, 1.25, gpu.FilterPixelated},
		} {
			var final gpu.GeoM
			final.Scale(tc.display, tc.display)
			final.Translate(13, -7)
			op := g.presentationOptions(int(float64(g.Width)*tc.target), int(float64(g.Height)*tc.target), final)
			want := tc.filter
			if !enabled {
				want = gpu.FilterNearest
			}
			if op.Filter != want {
				t.Fatalf("target=%gx display=%gx filtering=%t: filter=%v, want %v", tc.target, tc.display, enabled, op.Filter, want)
			}
			for _, point := range [][2]float64{{0, 0}, {40, 60}, {640, 360}} {
				x, y := op.GeoM.Apply(point[0]*tc.target, point[1]*tc.target)
				if math.Abs(x-(point[0]*tc.display+13)) > 1e-8 || math.Abs(y-(point[1]*tc.display-7)) > 1e-8 {
					t.Fatalf("target=%gx display=%gx moved marker %v to %g,%g", tc.target, tc.display, point, x, y)
				}
			}
		}
	}
}

// Native pixel tests need a running graphics context on the main thread. Keep
// ordinary unit tests window-free; opt in with FLUIDUI_NATIVE_TESTS=1.
func TestMain(m *testing.M) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		os.Exit(m.Run())
	}
	if os.Getenv("FLUIDUI_TEST_RETAINED_PIXELS") == "1" {
		fmt.Fprintln(os.Stderr, "run retained-frame and Retina pixel tests in separate processes")
		os.Exit(1)
	}
	// Verify a software device on Linux and Windows before reading pixels.
	// macOS retains the published Metal regression.
	policy, err := gpudevice.Configure(runtime.GOOS != "darwin")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	gpu.SetRunnableOnUnfocused(true)
	gpu.SetWindowSize(160, 120)
	gpu.SetWindowTitle("fluidui presentation tests")
	g := &presentationTestLoop{tests: m, policy: policy}
	if err := gpu.RunGameWithOptions(g, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary(), InitUnfocused: true}); err != nil {
		panic(err)
	}
	os.Exit(g.code)
}

type presentationTestLoop struct {
	tests  *testing.M
	policy *gpudevice.Policy
	code   int
	ran    bool
}

func (g *presentationTestLoop) Update() error {
	if g.ran {
		return gpu.Termination
	}
	device, err := g.policy.Verify()
	if err != nil {
		return err
	}
	fmt.Println(device.String())
	g.ran = true
	g.code = g.tests.Run()
	// Let the frame finish before terminating so deferred graphics-driver
	// errors cannot turn unsuccessful readbacks into matching blank images.
	return nil
}

func (*presentationTestLoop) Draw(*gpu.Image)            {}
func (*presentationTestLoop) Layout(int, int) (int, int) { return 160, 120 }

func TestFinalPresentationPreservesRetinaPixels(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 to run the native GPU pixel check")
	}
	// Adjacent physical pixels within one logical pixel must remain distinct.
	// The old texture -> logical offscreen -> final screen path lost half of
	// these alternating columns and duplicated each remaining column.
	source := image.NewRGBA(image.Rect(0, 0, 8, 4))
	for i := 0; i < 8*4; i++ {
		source.Pix[4*i+i%2], source.Pix[4*i+3] = 255, 255
	}
	texture := gpu.NewImageFromImage(source)
	defer texture.Deallocate()
	background := color.NRGBA{R: 23, G: 31, B: 47, A: 255}
	g := &Stage{Width: 4, Height: 2, Renderer: &fluidui.Renderer{Theme: fluidui.Theme{Background: background}}, frameState: frameState{frameSize: image.Pt(4, 2), texture: texture}}
	for _, tc := range []struct {
		viewport image.Point
		offset   float64
	}{
		{image.Pt(6, 4), 0},
		{image.Pt(6, 4), 2},
		{image.Pt(2, 2), 2}, // Cached frame during a horizontal logical shrink.
		{image.Pt(4, 1), 2}, // Vertical shrink clips at the final screen edge.
		{image.Pt(2, 1), 2},
	} {
		final := gpu.NewImage(tc.viewport.X*2, tc.viewport.Y*2)
		g.Width, g.Height = tc.viewport.X, tc.viewport.Y
		var matrix gpu.GeoM
		matrix.Scale(2, 2)
		matrix.Translate(tc.offset, tc.offset)
		// Direct-screen presentation receives an unused 1x1 placeholder,
		// independent of the viewport and the retained frame size.
		offscreen := gpu.NewImage(1, 1)
		g.DrawFinalScreen(final, offscreen, matrix)
		want := image.NewRGBA(final.Bounds())
		draw.Draw(want, want.Bounds(), &image.Uniform{C: background}, image.Point{}, draw.Src)
		draw.Draw(want, source.Bounds().Add(image.Pt(int(tc.offset), int(tc.offset))), source, image.Point{}, draw.Src)
		got := make([]byte, len(want.Pix))
		final.ReadPixels(got)
		if !bytes.Equal(got, want.Pix) {
			t.Fatalf("viewport %v offset %g presentation did not preserve physical pixels and background", tc.viewport, tc.offset)
		}
		final.Deallocate()
		offscreen.Deallocate()
	}
}
