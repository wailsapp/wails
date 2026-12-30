package stage

import (
	"bytes"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestScrollNativePixelsBounceClipAndSettle(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, scale := range []float64{1, 2} {
		backend, err := gpudraw.New(int(160*scale), int(120*scale), scale, "")
		if err != nil {
			t.Fatal(err)
		}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, int(160*scale), int(120*scale), scale, fluidui.NeutralLight(), backend)
		if err != nil {
			t.Fatal(err)
		}
		app := fluidui.NewUI()
		area := &fluidui.Widget{ID: "scroll", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{X: 10, Y: 10, W: 120, H: 90}, ContentHeight: 300}
		red := color.NRGBA{R: 240, G: 20, B: 40, A: 255}
		for _, w := range []*fluidui.Widget{area, {ID: "row", Parent: "scroll", Kind: fluidui.CustomKind, Bounds: fluidui.Rect{X: 8, Y: 8, W: 60, H: 24}, Paint: func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 0, red) }}} {
			if err := app.Add(w); err != nil {
				t.Fatal(err)
			}
		}
		draw := func() []byte {
			r.Clear()
			app.Draw(r)
			pix := make([]byte, int(160*scale)*int(120*scale)*4)
			backend.Image().ReadPixels(pix)
			return pix
		}
		original := draw()
		backend.ResetStats()
		app.HandleScroll(fluidui.ScrollInput{X: 20, Y: 20, DeltaY: -100, Phase: fluidui.ScrollBegin, Precise: true})
		pulled := draw()
		state, _ := app.ScrollState(area.ID)
		row, _ := app.Bounds("row")
		if state.Overscroll.Y >= 0 || row.Y != 18-state.Overscroll.Y {
			t.Fatalf("render layout lost bounce: %+v", state)
		}
		pixel := func(pix []byte, x, y float64) []byte {
			i := (int(y*scale)*int(160*scale) + int(x*scale)) * 4
			return pix[i : i+4]
		}
		want := []byte{red.R, red.G, red.B, 255}
		if !bytes.Equal(pixel(original, 30, 25), want) || bytes.Equal(pixel(pulled, 30, 25), want) || !bytes.Equal(pixel(pulled, 30, row.Y+10), want) {
			t.Fatalf("scale %g: GPU pixels did not follow overscroll", scale)
		}
		app.HandleScroll(fluidui.ScrollInput{X: 20, Y: 20, DeltaY: -1000, Phase: fluidui.ScrollUpdate, Precise: true})
		clipped := draw()
		if bytes.Equal(pixel(clipped, 30, 105), want) {
			t.Fatal("overscroll escaped viewport clip")
		}
		app.HandleScroll(fluidui.ScrollInput{X: 20, Y: 20, Phase: fluidui.ScrollEnd, Precise: true})
		for i := 0; i < 120; i++ {
			app.StepScroll(1. / 60)
		}
		if !bytes.Equal(original, draw()) {
			t.Fatal("GPU did not return to the initial pixels after settling")
		}
		if backend.Stats().TextureUploads != 0 {
			t.Fatal("scrolling uploaded CPU pixel textures")
		}
		r.Close()
	}
}
