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

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestButtonHoverNativeZeroVariantMatchesDefault(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native button hover pixel checks")
	}
	var captures [][6]*image.RGBA
	for _, theme := range []struct {
		name  string
		value fluidui.Theme
	}{{"light", fluidui.NeutralLight()}, {"dark", fluidui.NeutralDark()}} {
		for _, scale := range []float64{1, 2} {
			for _, disabled := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%gx/disabled-%t", theme.name, scale, disabled), func(t *testing.T) {
					omitted := buttonHoverNativeFrames(t, theme.value, scale, "", disabled)
					explicit := buttonHoverNativeFrames(t, theme.value, scale, fluidui.Default, disabled)
					captures = append(captures, [6]*image.RGBA{omitted[0], omitted[1], omitted[2], explicit[0], explicit[1], explicit[2]})
					assertButtonHoverNativeFrames(t, omitted, explicit, scale, disabled)
				})
			}
		}
	}
	if path := os.Getenv("FLUIDUI_BUTTON_HOVER_CAPTURE"); path != "" {
		writeButtonHoverContactSheet(t, path, captures)
	}
}

func assertButtonHoverNativeFrames(t *testing.T, omitted, explicit [3]*image.RGBA, scale float64, disabled bool) {
	t.Helper()
	for i, state := range []string{"idle", "hover", "leave"} {
		if !bytes.Equal(omitted[i].Pix, explicit[i].Pix) {
			t.Errorf("%s pixels differ between omitted and explicit Default variants", state)
		}
	}
	for i, frames := range [][3]*image.RGBA{omitted, explicit} {
		if !bytes.Equal(frames[0].Pix, frames[2].Pix) {
			t.Errorf("variant %d did not restore its idle pixels after pointer leave", i)
		}
		if disabled {
			if !bytes.Equal(frames[0].Pix, frames[1].Pix) {
				t.Errorf("disabled variant %d changed pixels on pointer enter", i)
			}
		} else if !buttonHoverInteriorChanged(frames[0], frames[1], scale) {
			t.Errorf("enabled variant %d did not change its interior on pointer enter", i)
		}
	}
}

func buttonHoverNativeFrames(t *testing.T, theme fluidui.Theme, scale float64, variant fluidui.Variant, disabled bool) [3]*image.RGBA {
	t.Helper()
	width, height := int(160*scale), int(80*scale)
	backend, err := gpudraw.New(width, height, scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, width, height, scale, theme, backend)
	if err != nil {
		backend.Close()
		t.Fatal(err)
	}
	defer r.Close()
	app := fluidui.NewUI()
	button := &fluidui.Widget{ID: "button", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{X: 20, Y: 20, W: 120, H: 36}, Text: "Hover", Disabled: disabled}
	if variant != "" {
		button.Variant = variant
	}
	if err := app.Add(button); err != nil {
		t.Fatal(err)
	}
	var frames [3]*image.RGBA
	for i, pointer := range [][2]float64{{0, 0}, {80, 38}, {0, 0}} {
		app.PointerMove(pointer[0], pointer[1])
		r.Clear()
		app.Draw(r)
		frames[i] = image.NewRGBA(image.Rect(0, 0, width, height))
		backend.Image().ReadPixels(frames[i].Pix)
		background := frames[i].RGBAAt(0, 0)
		if background.A != 255 || frames[i].RGBAAt(int(32*scale), int(38*scale)) == background {
			t.Fatal("native GPU readback did not contain an opaque background and visible button")
		}
	}
	return frames
}

func buttonHoverInteriorChanged(idle, hover *image.RGBA, scale float64) bool {
	// This patch is inside the rounded fill and away from the label, border,
	// and shadow. Compare state changes without fixing a browser blend value.
	for y := int(30 * scale); y < int(46*scale); y++ {
		for x := int(28 * scale); x < int(40*scale); x++ {
			if idle.RGBAAt(x, y) != hover.RGBAAt(x, y) {
				return true
			}
		}
	}
	return false
}

func writeButtonHoverContactSheet(t *testing.T, path string, rows [][6]*image.RGBA) {
	t.Helper()
	// Columns: omitted idle/hover/leave, explicit Default idle/hover/leave.
	// Rows: light then dark; within each, 1x then 2x, enabled then disabled.
	// Keep native pixel sizes, including 1x padding inside each 320x160 cell.
	sheet := image.NewRGBA(image.Rect(0, 0, 6*320, len(rows)*160))
	for y, row := range rows {
		for x, frame := range row {
			draw.Draw(sheet, frame.Bounds().Add(image.Pt(x*320, y*160)), frame, image.Point{}, draw.Src)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(f, sheet)
	closeErr := f.Close()
	if encodeErr != nil || closeErr != nil {
		t.Fatalf("write button hover capture: encode=%v close=%v", encodeErr, closeErr)
	}
}
