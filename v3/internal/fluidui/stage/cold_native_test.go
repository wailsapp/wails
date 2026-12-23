package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The first frame a backend draws can differ from the same frame drawn again by a step of a
// colour channel at antialiased edges (the images move between Ebitengine's atlases as they are
// first used, and the positions round differently); retained frames verify against that.
func TestColdFrameDiffersOnlyByPrecision(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	const width, height, scale = 1360, 880, 1
	d, err := gallery.NewMotionDemo(fluidui.NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	b, err := gpudraw.New(width*scale, height*scale, scale, "")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, width*scale, height*scale, scale, fluidui.NeutralDark(), b)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	d.UI.MeasureWidget = r.MeasureWidget
	if err := d.UI.Layout(fluidui.Rect{W: width, H: height}); err != nil {
		t.Fatal(err)
	}
	frames := make([][]byte, 3)
	for i := range frames {
		r.Clear()
		d.PaintPrepared(r)
		d.UI.DrawPrepared(r)
		frames[i] = make([]byte, 4*width*scale*height*scale)
		b.Image().ReadPixels(frames[i])
	}
	for i := 1; i < len(frames); i++ {
		n, worst := 0, 0
		for k := range frames[0] {
			if delta := abs(int(frames[i][k]) - int(frames[i-1][k])); delta > 0 {
				n++
				worst = max(worst, delta)
			}
		}
		t.Logf("immediate frame %d vs %d: %d bytes differ, by at most %d", i, i-1, n, worst)
		if worst > 1 {
			t.Errorf("frames drawn alike differ by %d", worst)
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
