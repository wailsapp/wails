package fluidui

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/measure"
)

// newTestRenderer lays out and measures text as an application's GPU renderer does, but
// draws nothing, so the tests that use it need no GPU or native library. (Other packages
// use internal/fluidui/testrender.)
func newTestRenderer(width, height int, scale float64, theme Theme) (*Renderer, error) {
	backend, err := measure.New[Rect, FontFamily, Direction](width, height)
	if err != nil {
		return nil, err
	}
	return newGPURenderer(width, height, scale, theme, backend)
}

// testRenderer is newTestRenderer at a scale of 1, on a cleared light page.
func testRenderer(t *testing.T, width, height int) *Renderer {
	t.Helper()
	r, err := newTestRenderer(width, height, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	r.Clear()
	return r
}

// argb packs a colour as 0xAARRGGBB, straight alpha.
func argb(c color.Color) uint32 {
	if c == nil {
		return 0
	}
	v := color.NRGBAModel.Convert(c).(color.NRGBA)
	return uint32(v.A)<<24 | uint32(v.R)<<16 | uint32(v.G)<<8 | uint32(v.B)
}
