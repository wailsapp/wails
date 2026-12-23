package gpudraw

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/measure"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Tests lay UIs out with the measure package, which draws nothing. Its numbers must be
// the ones this backend gives an application, or those tests check a layout no one sees.
func TestTheMeasuringBackendMeasuresAsThisOneDoes(t *testing.T) {
	b := &Backend{text: testFontCache(t), scale: 1}
	m, err := measure.New[fluidui.Rect, fluidui.FontFamily, fluidui.Direction](320, 240)
	if err != nil {
		t.Fatal(err)
	}
	labels := []string{"", "Save", "Hello, world", "Wire the button", "fi ffl -> --- WAVE", "1,234.56 kr", "مرحبا بالعالم"}
	compare := func(context string) {
		for _, label := range labels {
			for _, size := range []float64{9, 12, 13, 14.5, 20, 32} {
				for _, weight := range []int{300, 400, 600, 700} {
					gw, gh := b.Measure(label, size, weight)
					mw, mh := m.Measure(label, size, weight)
					if gw != mw || gh != mh {
						t.Errorf("%s %q at %g/%d: GPU %gx%g, measure %gx%g", context, label, size, weight, gw, gh, mw, mh)
					}
					for _, line := range []float64{size, size * 1.5, 40} {
						if g, got := b.TextBaseline(size, weight, line), m.TextBaseline(size, weight, line); g != got {
							t.Errorf("%s baseline at %g/%d in %g: GPU %g, measure %g", context, size, weight, line, g, got)
						}
					}
				}
			}
		}
	}
	compare("sans")
	b.WithFontFamily(fluidui.MonospaceFont, func() {
		m.WithFontFamily(fluidui.MonospaceFont, func() { compare("monospace") })
	})
	b.WithTextDirection(fluidui.RightToLeft, func() {
		m.WithTextDirection(fluidui.RightToLeft, func() { compare("right to left") })
	})
}
