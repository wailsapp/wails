package stage

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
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
	// queue holds the -test.run patterns still to run, one per game frame.
	queue []string
	// drawn is set by Draw, which the game loop calls once per frame after Update. The
	// loop may call Update several times in a frame to catch up after a long test; only
	// a frame that has finished releases the GPU command queue.
	drawn bool
}

// The GPU command queue is released when a frame completes, and a test that does not read
// pixels back never completes one. Running every test of a package inside a single Update
// therefore piled up each test's vertices and uniforms until the process was OOM-killed.
// Instead each top-level test runs in a frame of its own: the loop returns from Update
// between tests, the frame ends, and the queue (and disposed images) are released.
func (g *presentationTestLoop) Update() error {
	if g.ran && len(g.queue) == 0 {
		return gpu.Termination
	}
	if !g.ran {
		device, err := g.policy.Verify()
		if err != nil {
			return err
		}
		fmt.Println(device.String())
		g.ran = true
		g.queue = perTestRunPatterns()
		if len(g.queue) == 0 {
			g.code = g.tests.Run()
			return nil
		}
		// m.Run runs once per test, so the repeats of -test.count are queued above.
		if f := flag.Lookup("test.count"); f != nil {
			f.Value.Set("1")
		}
		return nil // Start the first test in a fresh frame.
	}
	if !g.drawn {
		return nil
	}
	g.drawn = false
	pattern := g.queue[0]
	g.queue = g.queue[1:]
	flag.Lookup("test.run").Value.Set(pattern)
	if code := g.tests.Run(); code != 0 {
		g.code = code
	}
	// Let the frame finish before terminating so deferred graphics-driver
	// errors cannot turn unsuccessful readbacks into matching blank images.
	return nil
}

// perTestRunPatterns returns one -test.run pattern per top-level test selected by the
// command line, or nil when the tests should run in a single pass (listing, shuffling,
// benchmarks, fuzzing). A pattern selects exactly one test and keeps the subtest part of the
// original -test.run, repeated -test.count times.
func perTestRunPatterns() []string {
	if !flag.Parsed() {
		flag.Parse() // The testing flags are registered; m.Run has not parsed them yet.
	}
	value := func(name string) string {
		if f := flag.Lookup(name); f != nil {
			return f.Value.String()
		}
		return ""
	}
	if value("test.list") != "" || value("test.bench") != "" || value("test.fuzz") != "" ||
		(value("test.shuffle") != "" && value("test.shuffle") != "off") {
		return nil
	}
	executable, err := os.Executable()
	if err != nil {
		return nil
	}
	// A child that is not asked for native tests lists the tests without touching the GPU.
	list := exec.Command(executable, "-test.list", ".")
	list.Env = append(os.Environ(), "FLUIDUI_NATIVE_TESTS=")
	out, err := list.Output()
	if err != nil {
		return nil
	}
	first, rest := splitRunPattern(value("test.run"))
	match := func(string) bool { return true }
	if first != "" {
		re, err := regexp.Compile(first)
		if err != nil {
			return nil
		}
		match = re.MatchString
	}
	var patterns []string
	for _, name := range strings.Fields(string(out)) {
		if strings.HasPrefix(name, "Test") && match(name) {
			patterns = append(patterns, "^"+name+"$"+rest)
		}
	}
	count, _ := strconv.Atoi(value("test.count"))
	var all []string
	for i := 0; i < max(count, 1); i++ {
		all = append(all, patterns...)
	}
	return all
}

// splitRunPattern splits a -test.run value at its first slash outside brackets and
// parentheses, as the testing package does, and returns the top-level pattern and the
// remainder starting at the slash.
func splitRunPattern(pattern string) (first, rest string) {
	depth := 0
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '\\':
			i++
		case '[', '(':
			depth++
		case ']', ')':
			depth--
		case '/':
			if depth == 0 {
				return pattern[:i], pattern[i:]
			}
		}
	}
	return pattern, ""
}

func (g *presentationTestLoop) Draw(*gpu.Image)          { g.drawn = true }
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
