package stage

import (
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"math"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type tooltipTextNativeFixture struct {
	ui       *fluidui.UI
	trigger  *fluidui.Widget
	renderer *fluidui.Renderer
	backend  *gpudraw.Backend
	scale    float64
	clicks   int
}

func TestTooltipTextNativeReflowPaddingAndInput(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native wrapped tooltip pixel checks")
	}
	texts := tooltipTextNativeSamples(t)
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t/%gx", theme.Dark, scale), func(t *testing.T) {
				f := newTooltipTextNativeFixture(t, theme, scale, texts["wrapped"])
				assertTooltipTextNativeReflow(t, f)
				assertTooltipTextNativeShortBody(t, f, texts["short"])
				assertTooltipTextNativeSoftHyphen(t, f)
			})
		}
	}
}

func tooltipTextNativeSamples(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile("../../../pkg/fluidui/testdata/tooltip-text.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ Name, Text string }
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	texts := make(map[string]string)
	for _, tc := range cases {
		texts[tc.Name] = tc.Text
	}
	if texts["wrapped"] == "" || texts["short"] == "" {
		t.Fatal("shared tooltip text fixtures lack wrapped or short text")
	}
	return texts
}

func newTooltipTextNativeFixture(t *testing.T, theme fluidui.Theme, scale float64, text string) *tooltipTextNativeFixture {
	t.Helper()
	backend, err := gpudraw.New(int(400*scale), int(360*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(400*scale), int(360*scale), scale, theme, backend)
	if err != nil {
		backend.Close()
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	f := &tooltipTextNativeFixture{ui: newTooltipNativeUI(), renderer: r, backend: backend, scale: scale}
	f.trigger = &fluidui.Widget{ID: "trigger", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{X: 30, Y: 24, W: 80, H: 32}, Text: "Help", Tooltip: text,
		TooltipOptions: &fluidui.TooltipOptions{Side: fluidui.TooltipBottom, MaxWidth: 220, CollisionPadding: 8}}
	covered := &fluidui.Widget{ID: "covered", Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Bounds: fluidui.Rect{X: 8, Y: 66, W: 384, H: 250}, OnEvent: func(e fluidui.Event) {
		if e.Type == fluidui.Click {
			f.clicks++
		}
	}}
	for _, w := range []*fluidui.Widget{covered, f.trigger} {
		if err := f.ui.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *tooltipTextNativeFixture) frame(width int) *image.RGBA {
	f.ui.StepTooltips()
	f.renderer.Clear()
	f.ui.StepTooltips() // as the game loop does before each draw
	f.ui.DrawViewport(f.renderer, fluidui.Rect{W: float64(width), H: 360})
	frame := image.NewRGBA(f.backend.Image().Bounds())
	f.backend.Image().ReadPixels(frame.Pix)
	return frame
}

func assertTooltipTextNativeReflow(t *testing.T, f *tooltipTextNativeFixture) {
	t.Helper()
	var wide *image.RGBA
	var wideBounds image.Rectangle
	for step, width := range []int{400, 180, 160, 400} {
		f.ui.AnimationTime = float64(step * 2)
		f.ui.PointerMove(70, 40)
		f.ui.AnimationTime += .8
		frame := f.frame(width)
		writeTooltipPlacementNativeCapture(t, f.renderer.Theme.Dark, f.scale, fmt.Sprintf("text-%d-%dpx", step, width), frame)
		bounds := tooltipTextNativeBody(t, frame, f.scale)
		assertTooltipTextNativeMetrics(t, f, frame, bounds, width)
		if step == 0 {
			wide, wideBounds = frame, bounds
			continue
		}
		if width < 400 {
			if bounds.Dy() <= wideBounds.Dy() {
				t.Fatal("narrow viewport did not increase wrapped tooltip height")
			}
			assertTooltipTextNativeReflowInput(t, f, frame, bounds, width, wideBounds.Max.Y)
		} else if bounds != wideBounds || tooltipPlacementNativeChanged(wide, frame, bounds) != 0 {
			t.Fatal("restored viewport retained stale wrapped text or geometry")
		}
	}
}

func tooltipTextNativeBody(t *testing.T, frame *image.RGBA, scale float64) image.Rectangle {
	t.Helper()
	background := frame.RGBAAt(frame.Bounds().Max.X-1, frame.Bounds().Max.Y-1)
	if background.A != 255 {
		t.Fatal("native readback has no opaque background")
	}
	top, left, right := int(66*scale), frame.Bounds().Max.X, 0
	for x := range frame.Bounds().Max.X {
		if frame.RGBAAt(x, top+int(8*scale)) != background {
			left, right = min(left, x), x+1
		}
	}
	bottom := top
	for y := top; y < frame.Bounds().Max.Y; y++ {
		if frame.RGBAAt(left+int(9*scale), y) != background {
			bottom = y + 1
		}
	}
	if right <= left || bottom <= top {
		t.Fatal("wrapped tooltip has no visible body")
	}
	return image.Rect(left, top, right, bottom)
}

func assertTooltipTextNativeMetrics(t *testing.T, f *tooltipTextNativeFixture, frame *image.RGBA, body image.Rectangle, width int) {
	t.Helper()
	if got, want := float64(body.Dx())/f.scale, float64(min(220, width-16)); math.Abs(got-want) > 1 {
		t.Fatalf("tooltip body width=%g, want capped width %g", got, want)
	}
	lines, ink := tooltipTextNativeInkRows(frame, body, f.scale)
	if lines < 2 || body.Dy() != int((12+16*float64(lines))*f.scale) {
		t.Fatalf("body height=%g with %d visible glyph rows; want 12+16*rows", float64(body.Dy())/f.scale, lines)
	}
	if ink.Min.X < body.Min.X+int(12*f.scale)-1 || ink.Max.X > body.Max.X-int(12*f.scale)+1 || ink.Min.Y < body.Min.Y+int(6*f.scale)-1 || ink.Max.Y > body.Max.Y-int(6*f.scale)+1 {
		t.Fatalf("text ink %v escaped horizontal 12px / vertical 6px padding of %v", ink, body)
	}
}

func tooltipTextNativeInkRows(frame *image.RGBA, body image.Rectangle, scale float64) (int, image.Rectangle) {
	fill := frame.RGBAAt(body.Min.X+int(9*scale), body.Min.Y+int(3*scale))
	ink := image.Rectangle{Min: body.Max, Max: body.Min}
	lines, previous := 0, false
	// Stay clear of rounded corners, but include three pixels of the expected
	// horizontal padding so text that overflows the content box is observable.
	// A dark popover has a 1px outline along its edge: it is not text.
	edge := int(math.Ceil(scale))
	for y := body.Min.Y + edge; y < body.Max.Y-edge; y++ {
		active := false
		for x := body.Min.X + int(9*scale); x < body.Max.X-int(9*scale); x++ {
			if frame.RGBAAt(x, y) != fill {
				active = true
				ink.Min.X, ink.Min.Y = min(ink.Min.X, x), min(ink.Min.Y, y)
				ink.Max.X, ink.Max.Y = max(ink.Max.X, x+1), max(ink.Max.Y, y+1)
			}
		}
		if active && !previous {
			lines++
		}
		previous = active
	}
	return lines, ink
}

func assertTooltipTextNativeReflowInput(t *testing.T, f *tooltipTextNativeFixture, before *image.RGBA, body image.Rectangle, width, oldBottom int) {
	t.Helper()
	x, y := float64(body.Min.X+body.Dx()/2)/f.scale, float64(body.Max.Y)/f.scale-12
	if y <= float64(oldBottom)/f.scale {
		t.Fatal("test point does not exercise content exposed by reflow")
	}
	f.ui.PointerMove(x, y)
	f.ui.PointerDown(x, y)
	f.ui.PointerUp(x, y)
	if tooltipPlacementNativeChanged(before, f.frame(width), body) != 0 || f.clicks != 0 {
		t.Fatal("reflowed tooltip content lost visibility or activated the covered button")
	}
	// The first move out of the content opens a pointer-grace polygon (as in Radix); the next
	// move outside it closes the tooltip.
	// The leaving move keeps the tooltip for its grace area, as in the browser
	// fixtures (testdata/tooltip-interaction.json); the next one closes it.
	f.ui.PointerMove(0, 350)
	f.ui.PointerMove(0, 349)
	f.ui.PointerMove(0, 351)
	f.ui.PointerDown(x, y)
	f.ui.PointerUp(x, y)
	if f.clicks != 1 {
		t.Fatal("covered button was not a live hit target after dismissal")
	}
	f.clicks = 0
}

func assertTooltipTextNativeShortBody(t *testing.T, f *tooltipTextNativeFixture, text string) {
	t.Helper()
	f.trigger.Tooltip = text
	textWidth, _ := f.renderer.Measure(text, 12, 400)
	bounds := fluidui.Rect{X: 70 - (textWidth+24)/2, Y: 66, W: textWidth + 24, H: 28}
	crop := tooltipTextNativePixelBounds(bounds, f.scale, f.renderer.Theme.Dark)
	for _, maxWidth := range []float64{0, 220} {
		f.trigger.TooltipOptions.MaxWidth = maxWidth
		f.ui.AnimationTime = 10
		f.ui.PointerMove(70, 40)
		f.ui.AnimationTime = 10.8
		automatic := f.frame(400)
		writeTooltipPlacementNativeCapture(t, f.renderer.Theme.Dark, f.scale, fmt.Sprintf("text-short-max%g", maxWidth), automatic)
		f.renderer.Clear()
		f.renderer.Tooltip(bounds, text)
		legacy := image.NewRGBA(f.backend.Image().Bounds())
		f.backend.Image().ReadPixels(legacy.Pix)
		writeTooltipPlacementNativeCapture(t, f.renderer.Theme.Dark, f.scale, fmt.Sprintf("text-legacy-max%g", maxWidth), legacy)
		if tooltipPlacementNativeChanged(automatic, legacy, crop) != 0 {
			t.Errorf("short tooltip body differs from legacy manual rendering at MaxWidth=%g; bounds=%+v", maxWidth, bounds)
		}
	}
}

func assertTooltipTextNativeSoftHyphen(t *testing.T, f *tooltipTextNativeFixture) {
	t.Helper()
	f.trigger.Tooltip = "encyclo\u00adpedia"
	wordWidth, _ := f.renderer.Measure("encyclopedia", 12, 400)
	prefixWidth, _ := f.renderer.Measure("encyclo\u2010", 12, 400)
	for i, broken := range []bool{false, true} {
		width, height := wordWidth+24, 28.
		if broken {
			width, height = prefixWidth+24, 44
		}
		f.trigger.TooltipOptions.MaxWidth = width
		f.ui.AnimationTime = float64(20 + i*2)
		f.ui.PointerMove(70, 40)
		f.ui.AnimationTime += .8
		actual := f.frame(400)
		writeTooltipPlacementNativeCapture(t, f.renderer.Theme.Dark, f.scale, fmt.Sprintf("text-soft-hyphen-broken-%t", broken), actual)
		bounds := fluidui.Rect{X: 70 - width/2, Y: 66, W: width, H: height}
		crop := tooltipTextNativePixelBounds(bounds, f.scale, f.renderer.Theme.Dark)
		expected := tooltipTextNativeHyphenReference(f, bounds, broken, true)
		if tooltipPlacementNativeChanged(actual, expected, crop) != 0 {
			t.Errorf("soft-hyphen rendering differs from explicit Inter glyphs, broken=%t", broken)
		}
		if broken && tooltipPlacementNativeChanged(actual, tooltipTextNativeHyphenReference(f, bounds, true, false), crop) == 0 {
			t.Error("selected soft-hyphen break did not paint a visible hyphen glyph")
		}
	}
}

func tooltipTextNativeHyphenReference(f *tooltipTextNativeFixture, bounds fluidui.Rect, broken, showHyphen bool) *image.RGBA {
	f.renderer.Clear()
	if !broken {
		f.renderer.Tooltip(bounds, "encyclopedia")
	} else {
		f.renderer.Tooltip(bounds, "")
		// The text colour of a tooltip: the page's on a light theme, the popover's on a dark one.
		ink := f.renderer.Theme.Background
		if f.renderer.Theme.Dark {
			ink = f.renderer.Theme.PopoverForeground
		}
		first := "encyclo"
		if showHyphen {
			first += "\u2010"
		}
		for i, line := range []string{first, "pedia"} {
			f.renderer.Text(fluidui.Rect{X: bounds.X + 12, Y: bounds.Y + 6 + float64(16*i), W: bounds.W - 24, H: 16}, line, 12, 400, ink, false)
		}
	}
	frame := image.NewRGBA(f.backend.Image().Bounds())
	f.backend.Image().ReadPixels(frame.Pix)
	return frame
}

// tooltipTextNativePixelBounds is the physical pixel box compared against the legacy manual
// tooltip. That one paints its bottom arrow over the last 3px of the body; on a dark theme the
// body has an outline, which the arrow covers there and the attached tooltip keeps (its arrow
// is drawn apart), so a dark comparison stops short of it.
func tooltipTextNativePixelBounds(bounds fluidui.Rect, scale float64, dark bool) image.Rectangle {
	if dark {
		bounds.H -= 3
	}
	return image.Rect(int(math.Ceil(bounds.X*scale)), int(math.Ceil(bounds.Y*scale)), int(math.Floor((bounds.X+bounds.W)*scale)), int(math.Floor((bounds.Y+bounds.H)*scale)))
}
