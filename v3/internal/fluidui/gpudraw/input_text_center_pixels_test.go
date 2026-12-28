//go:build gpu_pixels

package gpudraw

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// inkCentre paints element alone and returns how far its dark ink sits from the
// middle of the widget, in logical pixels, and how far the ink sits from each edge.
func inkCentre(t *testing.T, b *Backend, r *fluidui.Renderer, skin fluidui.Skin, element fluidui.Element, width, height, scale float64) float64 {
	t.Helper()
	app := fluidui.NewUI()
	defer app.Close()
	app.SetSkin(skin)
	app.MeasureWidget = r.MeasureWidget
	if err := app.AddTree(fluidui.FlexColumn(element).ID("root").Size(width, height)); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: width, H: height}); err != nil {
		t.Fatal(err)
	}
	r.Clear()
	app.Draw(r)
	pixels := textImagePixels(b.Image())
	w, ok := app.Lookup("c::control")
	if !ok {
		w, _ = app.Lookup("c")
	}
	bounds := w.Bounds
	stride := b.Image().Bounds().Dx()
	at := func(x, y int) [3]int {
		i := (y*stride + x) * 4
		return [3]int{int(pixels[i]), int(pixels[i+1]), int(pixels[i+2])}
	}
	left, right := int((bounds.X+8)*scale), int((bounds.X+bounds.W-8)*scale)
	top, bottom := int((bounds.Y+3)*scale), int((bounds.Y+bounds.H-3)*scale)
	background := at(right-2, (top+bottom)/2)
	first, last := -1, -1
	for y := top; y < bottom; y++ {
		for x := left; x < right-4; x++ {
			c := at(x, y)
			if abs(c[0]-background[0])+abs(c[1]-background[1])+abs(c[2]-background[2]) > 110 {
				if first < 0 {
					first = y
				}
				last = y
				break
			}
		}
	}
	if first < 0 {
		t.Fatal("no ink found")
	}
	return (float64(first)+float64(last+1))/2/scale - (bounds.Y + bounds.H/2)
}

// Capitals have the same height in both controls, so they compare how the line sits
// without a word's descenders pulling the answer. A text field and a button side by
// side must not disagree by a pixel.
func TestInputTextSitsLevelWithButtonText(t *testing.T) {
	borealis, ok := skins.Lookup(skins.Borealis)
	if !ok {
		t.Fatal("no Borealis")
	}
	australis, ok := skins.Lookup(skins.Australis)
	if !ok {
		t.Fatal("no Australis")
	}
	for _, scale := range []float64{1, 2} {
		for _, width := range []float64{360, 900} {
			for name, family := range map[string]skins.Family{"borealis": borealis, "australis": australis} {
				height := 80.
				b, err := New(int(width*scale), int(height*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, b.width, b.height, scale, family.Light, b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				input := inkCentre(t, b, r, family.Skin, fluidui.Input().ID("c").Value("HHHHHH"), width, height, scale)
				placeholder := inkCentre(t, b, r, family.Skin, fluidui.Input().ID("c").Placeholder("HHHHHH"), width, height, scale)
				button := inkCentre(t, b, r, family.Skin, fluidui.Button("HHHHHH").ID("c"), width, height, scale)
				t.Logf("%s %gx %g wide: input %+.2f placeholder %+.2f button %+.2f", name, scale, width, input, placeholder, button)
				if math.Abs(input) > .75 || math.Abs(placeholder) > .75 {
					t.Errorf("%s %gx %g wide: input text is %+.2f px from centre, placeholder %+.2f", name, scale, width, input, placeholder)
				}
				if math.Abs(input-button) > .75 {
					t.Errorf("%s %gx %g wide: input text %+.2f and button text %+.2f disagree", name, scale, width, input, button)
				}
				r.Close()
			}
		}
	}
}
