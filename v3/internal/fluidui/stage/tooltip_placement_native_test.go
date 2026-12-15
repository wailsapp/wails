package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"math"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type tooltipPlacementNativeCase struct {
	name    string
	anchor  fluidui.Rect
	options fluidui.TooltipOptions
	want    fluidui.Rect
	side    fluidui.TooltipSide
	arrow   bool
}

func tooltipPlacementNativeCases(width float64) []tooltipPlacementNativeCase {
	anchor := fluidui.Rect{X: 150, Y: 150, W: 40, H: 30}
	return []tooltipPlacementNativeCase{
		{"top", anchor, fluidui.TooltipOptions{Side: fluidui.TooltipTop}, fluidui.Rect{X: 170 - width/2, Y: 112, W: width, H: 28}, fluidui.TooltipTop, true},
		{"bottom", anchor, fluidui.TooltipOptions{Side: fluidui.TooltipBottom}, fluidui.Rect{X: 170 - width/2, Y: 190, W: width, H: 28}, fluidui.TooltipBottom, true},
		{"left", anchor, fluidui.TooltipOptions{Side: fluidui.TooltipLeft}, fluidui.Rect{X: 140 - width, Y: 151, W: width, H: 28}, fluidui.TooltipLeft, true},
		{"right", anchor, fluidui.TooltipOptions{Side: fluidui.TooltipRight}, fluidui.Rect{X: 200, Y: 151, W: width, H: 28}, fluidui.TooltipRight, true},
		{"top-flips-bottom", fluidui.Rect{X: 150, Y: 4, W: 40, H: 30}, fluidui.TooltipOptions{}, fluidui.Rect{X: 170 - width/2, Y: 44, W: width, H: 28}, fluidui.TooltipBottom, true},
		{"shift-keeps-arrow", fluidui.Rect{X: 8, Y: 150, W: 40, H: 30}, fluidui.TooltipOptions{CollisionPadding: 8}, fluidui.Rect{X: 8, Y: 112, W: width, H: 28}, fluidui.TooltipTop, true},
		// The attachment limit at the tiny trigger's right edge takes precedence
		// over padding; its centre can no longer anchor an arrow inside the panel.
		{"shift-hides-arrow", fluidui.Rect{X: 0, Y: 150, W: 4, H: 30}, fluidui.TooltipOptions{CollisionPadding: 8}, fluidui.Rect{X: 4, Y: 112, W: width, H: 28}, fluidui.TooltipTop, false},
	}
}

func TestTooltipPlacementNativeSidesCollisionsAndArrows(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native tooltip placement pixel checks")
	}
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t/%gx", theme.Dark, scale), func(t *testing.T) {
				backend, err := gpudraw.New(int(400*scale), int(320*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(400*scale), int(320*scale), scale, theme, backend)
				if err != nil {
					backend.Close()
					t.Fatal(err)
				}
				t.Cleanup(r.Close)
				width, _ := r.Measure("Placement help", 12, 400)
				for _, tc := range tooltipPlacementNativeCases(width + 24) {
					t.Run(tc.name, func(t *testing.T) {
						checkTooltipPlacementNative(t, r, backend, tc, scale)
					})
				}
			})
		}
	}
}

func checkTooltipPlacementNative(t *testing.T, r *fluidui.Renderer, backend *gpudraw.Backend, tc tooltipPlacementNativeCase, scale float64) {
	t.Helper()
	app := newTooltipNativeUI()
	if err := app.Add(&fluidui.Widget{ID: "trigger", Kind: fluidui.ButtonKind, Bounds: tc.anchor, Tooltip: "Placement help", TooltipOptions: &tc.options}); err != nil {
		t.Fatal(err)
	}
	app.PointerMove(tc.anchor.X+tc.anchor.W/2, tc.anchor.Y+tc.anchor.H/2)
	before := tooltipPlacementNativeFrame(app, r, backend)
	app.AnimationTime = 1
	after := tooltipPlacementNativeFrame(app, r, backend)
	if after.RGBAAt(399*int(scale), 319*int(scale)).A != 255 {
		t.Fatal("GPU readback did not contain the opaque background")
	}
	writeTooltipPlacementNativeCapture(t, r.Theme.Dark, scale, tc.name, after)
	// The bubble is the text colour on a light theme and the popover surface on a dark one,
	// so that it is not a bright flash there (see tooltipFill).
	fill := r.Theme.Foreground
	if r.Theme.Dark {
		fill = r.Theme.Popover
	}
	assertTooltipPlacementNativeBody(t, after, tc.want, fill, scale)
	for _, side := range []fluidui.TooltipSide{fluidui.TooltipTop, fluidui.TooltipBottom, fluidui.TooltipLeft, fluidui.TooltipRight} {
		band := tooltipPlacementNativeBand(tc.want, side, 1, 6, scale)
		changed := tooltipPlacementNativeChanged(before, after, band)
		if want := tc.arrow && side == tc.side; (changed > 0) != want {
			t.Errorf("%s arrow band changed %d pixels; want arrow=%t", side, changed, want)
		}
		if tc.arrow && side == tc.side && tooltipPlacementNativeChanged(before, after, tooltipPlacementNativeBand(tc.want, side, 3, 4, scale)) == 0 {
			t.Error("directional arrow did not extend beyond the legacy 2px triangle")
		}
		if tooltipPlacementNativeChanged(before, after, tooltipPlacementNativeBand(tc.want, side, 6, 9, scale)) != 0 {
			t.Errorf("%s arrow escaped its rounded-square envelope or crossed the trigger gap", side)
		}
	}
}

func tooltipPlacementNativeFrame(app *fluidui.UI, r *fluidui.Renderer, backend *gpudraw.Backend) *image.RGBA {
	app.StepTooltips()
	r.Clear()
	app.Draw(r)
	frame := image.NewRGBA(backend.Image().Bounds())
	backend.Image().ReadPixels(frame.Pix)
	return frame
}

func assertTooltipPlacementNativeBody(t *testing.T, frame *image.RGBA, bounds fluidui.Rect, foreground color.NRGBA, scale float64) {
	t.Helper()
	// Sample the four padded edges, clear of the label and rounded corners.
	for _, point := range [][2]float64{{bounds.X + 4, bounds.Y + 14}, {bounds.X + bounds.W - 4, bounds.Y + 14}, {bounds.X + bounds.W/2, bounds.Y + 3}, {bounds.X + bounds.W/2, bounds.Y + 25}} {
		pixel := frame.RGBAAt(int(point[0]*scale), int(point[1]*scale))
		if pixel != (color.RGBA{R: foreground.R, G: foreground.G, B: foreground.B, A: 255}) {
			t.Errorf("expected tooltip fill at logical %v, got %v", point, pixel)
		}
	}
}

func tooltipPlacementNativeBand(bounds fluidui.Rect, side fluidui.TooltipSide, near, far, scale float64) image.Rectangle {
	var band fluidui.Rect
	switch side {
	case fluidui.TooltipTop:
		band = fluidui.Rect{X: bounds.X, Y: bounds.Y + bounds.H + near, W: bounds.W, H: far - near}
	case fluidui.TooltipBottom:
		band = fluidui.Rect{X: bounds.X, Y: bounds.Y - far, W: bounds.W, H: far - near}
	case fluidui.TooltipLeft:
		band = fluidui.Rect{X: bounds.X + bounds.W + near, Y: bounds.Y, W: far - near, H: bounds.H}
	case fluidui.TooltipRight:
		band = fluidui.Rect{X: bounds.X - far, Y: bounds.Y, W: far - near, H: bounds.H}
	}
	return image.Rect(int(math.Ceil(band.X*scale)), int(math.Ceil(band.Y*scale)), int(math.Floor((band.X+band.W)*scale)), int(math.Floor((band.Y+band.H)*scale)))
}

func tooltipPlacementNativeChanged(before, after *image.RGBA, area image.Rectangle) int {
	changed := 0
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				changed++
			}
		}
	}
	return changed
}

func writeTooltipPlacementNativeCapture(t *testing.T, dark bool, scale float64, name string, frame *image.RGBA) {
	t.Helper()
	writeNativePNG(t, os.Getenv("FLUIDUI_TOOLTIP_CAPTURE"), fmt.Sprintf("placement-dark-%t-%gx-%s.png", dark, scale, name), frame)
}
