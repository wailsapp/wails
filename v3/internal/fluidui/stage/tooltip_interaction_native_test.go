package stage

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestTooltipNativeHoverableContentAndDismissal(t *testing.T) {
	for _, theme := range []struct {
		name  string
		value fluidui.Theme
	}{{"light", fluidui.NeutralLight()}, {"dark", fluidui.NeutralDark()}} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("%s/%gx", theme.name, scale), func(t *testing.T) {
				f := newTooltipInteractionNative(t, theme.value, scale)
				f.ui.PointerMove(90, 90)
				f.ui.AnimationTime = .69
				hidden := f.pixels(t)
				f.ui.AnimationTime = .71
				visible := f.pixels(t)
				if bytes.Equal(hidden, visible) {
					t.Fatal("tooltip did not appear after the default open delay")
				}
				f.capture(t, "visible")
				assertTooltipNativeTravel(t, f, visible)
				assertTooltipNativeClickProtection(t, f, hidden, visible)
				assertTooltipNativeScrollDismissal(t, f, hidden, visible)
			})
		}
	}
}

func TestTooltipNativeSharedDelayAndNonHoverableOverride(t *testing.T) {
	f := newTooltipInteractionNative(t, fluidui.NeutralLight(), 1)
	f.ui.TooltipTiming = fluidui.TooltipTiming{OpenDelay: 100 * time.Millisecond, SkipDelay: 200 * time.Millisecond}
	if err := f.ui.Add(&fluidui.Widget{ID: "second", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{X: 165, Y: 76, W: 65, H: 32}, Text: "More", Tooltip: f.trigger.Tooltip, TooltipBounds: f.trigger.TooltipBounds}); err != nil {
		t.Fatal(err)
	}
	f.ui.PointerMove(90, 90)
	hidden := f.pixels(t)
	f.ui.AnimationTime = .099
	if !bytes.Equal(hidden, f.pixels(t)) {
		t.Fatal("custom open delay was ignored")
	}
	f.ui.AnimationTime = .101
	visible := f.pixels(t)
	if bytes.Equal(hidden, visible) {
		t.Fatal("custom open delay did not reveal tooltip")
	}
	f.ui.AnimationTime = .11
	f.ui.PointerMove(190, 90)
	if !bytes.Equal(visible, f.pixels(t)) {
		t.Fatal("second trigger did not immediately inherit shared skip delay")
	}
	f.ui.AnimationTime = .12
	f.ui.PointerMove(0, 0)
	if !bytes.Equal(hidden, f.pixels(t)) {
		t.Fatal("leaving the second trigger did not dismiss its tooltip")
	}
	f.ui.AnimationTime = .321
	f.ui.PointerMove(90, 90)
	if !bytes.Equal(hidden, f.pixels(t)) {
		t.Fatal("expired skip delay bypassed the normal open delay")
	}
	f.ui.AnimationTime = .422
	if !bytes.Equal(visible, f.pixels(t)) {
		t.Fatal("tooltip failed to open after the post-skip dwell")
	}
	assertTooltipNativeNonHoverableOverride(t, f, hidden, visible)
}

func assertTooltipNativeNonHoverableOverride(t *testing.T, f *tooltipInteractionNative, hidden, visible []byte) {
	t.Helper()
	f.ui.AnimationTime = 1
	f.ui.PointerMove(0, 0)
	f.pixels(t)
	instant := time.Duration(0)
	f.trigger.TooltipOptions = &fluidui.TooltipOptions{OpenDelay: &instant, DisableHoverableContent: true}
	f.ui.AnimationTime = 1.3 // Expire shared skip state before testing the override.
	f.ui.PointerMove(90, 90)
	if !bytes.Equal(visible, f.pixels(t)) {
		t.Fatal("explicit zero open delay did not override shared timing")
	}
	f.ui.PointerMove(90, 70)
	if !bytes.Equal(hidden, f.pixels(t)) {
		t.Fatal("DisableHoverableContent kept the tooltip open across the gap")
	}
}

func assertTooltipNativeTravel(t *testing.T, f *tooltipInteractionNative, visible []byte) {
	t.Helper()
	// These are logical coordinates at both densities. The gap is outside both
	// trigger and content, but lies on the direct pointer path between them.
	for i, point := range [][2]float64{{90, 70}, {90, 50}, {90, 70}, {90, 90}} {
		f.ui.AnimationTime = .72 + float64(i)*.01
		f.ui.PointerMove(point[0], point[1])
		if !bytes.Equal(visible, f.pixels(t)) {
			t.Fatalf("tooltip pixels changed at travel point %v", point)
		}
		if i == 1 { // The pointer has entered the tooltip content.
			f.capture(t, "content")
		}
	}
}

func assertTooltipNativeClickProtection(t *testing.T, f *tooltipInteractionNative, hidden, visible []byte) {
	t.Helper()
	f.ui.PointerMove(90, 50)
	f.ui.PointerDown(90, 50)
	if !bytes.Equal(visible, f.pixels(t)) {
		t.Fatal("pressing tooltip content changed or dismissed its pixels")
	}
	f.ui.PointerUp(90, 50)
	if !bytes.Equal(visible, f.pixels(t)) {
		t.Fatal("releasing tooltip content changed or dismissed its pixels")
	}
	f.ui.SecondaryPointerDown(90, 50)
	if !bytes.Equal(visible, f.pixels(t)) {
		t.Fatal("secondary press on tooltip content changed or dismissed its pixels")
	}
	if f.coveredClicks != 0 {
		t.Fatal("clicking tooltip content activated the covered button")
	}
	// Leaving the content opens a pointer-grace polygon toward the trigger, as in Radix; the
	// next move that falls outside it closes the tooltip.
	f.ui.PointerMove(0, 0)
	f.ui.PointerMove(0, 1)
	if !bytes.Equal(hidden, f.pixels(t)) {
		t.Fatal("moving outside the trigger, content and gap did not dismiss the tooltip")
	}
	f.capture(t, "dismissed")
	// The covered control is a real, enabled hit target. Once the tooltip has
	// gone, the same click must reach it rather than passing vacuously above.
	f.ui.PointerMove(90, 50)
	f.ui.PointerDown(90, 50)
	f.ui.PointerUp(90, 50)
	if f.coveredClicks != 1 {
		t.Fatal("covered button did not become clickable after tooltip dismissal")
	}
}

func assertTooltipNativeScrollDismissal(t *testing.T, f *tooltipInteractionNative, hidden, visible []byte) {
	t.Helper()
	f.ui.AnimationTime = 2
	f.ui.PointerMove(0, 0)
	f.ui.PointerMove(90, 90)
	f.ui.AnimationTime = 2.71
	if !bytes.Equal(visible, f.pixels(t)) {
		t.Fatal("tooltip failed to reopen for scroll dismissal check")
	}
	f.ui.Wheel(90, 90, 0, 40)
	if !bytes.Equal(hidden, f.pixels(t)) {
		t.Fatal("wheel did not dismiss tooltip pixels")
	}
	// A tooltip dismissed by scrolling stays dismissed while the pointer rests on its
	// trigger, however long that is; it comes back when the pointer leaves and returns.
	f.ui.AnimationTime = 3.5
	if !bytes.Equal(hidden, f.pixels(t)) {
		t.Fatal("dismissed tooltip reopened under a resting pointer")
	}
	f.ui.PointerMove(0, 0)
	f.ui.PointerMove(0, 1)
	f.ui.AnimationTime = 4
	f.ui.PointerMove(90, 90)
	f.ui.AnimationTime = 4.71
	if !bytes.Equal(visible, f.pixels(t)) {
		t.Fatal("tooltip did not recover after the pointer left and returned")
	}
}

// newTooltipNativeUI is a UI with the 700ms tooltip open delay these tests are written
// around (Radix's default). The library's own default is no delay, so it is set here, and
// the tests advance AnimationTime and step tooltips themselves before each frame.
func newTooltipNativeUI() *fluidui.UI {
	ui := fluidui.NewUI()
	ui.TooltipTiming.OpenDelay = 700 * time.Millisecond
	return ui
}

type tooltipInteractionNative struct {
	ui            *fluidui.UI
	renderer      *fluidui.Renderer
	backend       *gpudraw.Backend
	trigger       *fluidui.Widget
	scale         float64
	coveredClicks int
}

func newTooltipInteractionNative(t *testing.T, theme fluidui.Theme, scale float64) *tooltipInteractionNative {
	t.Helper()
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native tooltip interaction pixel checks")
	}
	width, height := int(240*scale), int(150*scale)
	backend, err := gpudraw.New(width, height, scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, width, height, scale, theme, backend)
	if err != nil {
		backend.Close()
		t.Fatal(err)
	}
	t.Cleanup(renderer.Close)
	f := &tooltipInteractionNative{ui: newTooltipNativeUI(), renderer: renderer, backend: backend, scale: scale}
	f.trigger = &fluidui.Widget{ID: "trigger", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{X: 40, Y: 76, W: 100, H: 32}, Text: "Hover", Tooltip: "Tooltip help", TooltipBounds: fluidui.Rect{X: 20, Y: 36, W: 140, H: 28}}
	covered := &fluidui.Widget{ID: "covered", Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Bounds: f.trigger.TooltipBounds, Text: "Covered button", OnEvent: func(e fluidui.Event) {
		if e.Type == fluidui.Click {
			f.coveredClicks++
		}
	}}
	for _, w := range []*fluidui.Widget{covered, f.trigger} {
		if err := f.ui.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *tooltipInteractionNative) pixels(t *testing.T) []byte {
	t.Helper()
	f.ui.StepTooltips()
	f.renderer.Clear()
	f.ui.Draw(f.renderer)
	frame := image.NewRGBA(f.backend.Image().Bounds())
	f.backend.Image().ReadPixels(frame.Pix)
	if frame.RGBAAt(0, 0).A != 255 {
		t.Fatal("native GPU readback did not contain the opaque background")
	}
	// Compare the tooltip rather than the trigger: normal button hover may
	// change while the pointer crosses the gap. Include rounded edges and text.
	b := f.trigger.TooltipBounds
	crop := image.Rect(int(b.X*f.scale), int(b.Y*f.scale), int((b.X+b.W)*f.scale), int((b.Y+b.H)*f.scale))
	result := image.NewRGBA(image.Rectangle{Max: crop.Size()})
	draw.Draw(result, result.Bounds(), frame, crop.Min, draw.Src)
	return result.Pix
}

// FLUIDUI_TOOLTIP_CAPTURE optionally saves complete native frames for visual
// review. Each theme/density case writes visible, content and dismissed PNGs.
func (f *tooltipInteractionNative) capture(t *testing.T, state string) {
	t.Helper()
	dir := os.Getenv("FLUIDUI_TOOLTIP_CAPTURE")
	if dir == "" {
		return
	}
	frame := image.NewRGBA(f.backend.Image().Bounds())
	f.backend.Image().ReadPixels(frame.Pix)
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, frame); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	theme := "light"
	if f.renderer.Theme.Dark {
		theme = "dark"
	}
	name := fmt.Sprintf("%s-%gx-%s.png", theme, f.scale, state)
	if err := os.WriteFile(filepath.Join(dir, name), encoded.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
}
