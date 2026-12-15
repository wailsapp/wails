package gallery

import (
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestMotionPreparedPaintUsesOneResponsiveLayout(t *testing.T) {
	demo, err := NewMotionDemo(NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	r, backend := gpuRoutingRenderer(t, 1360, 900, 1, demo.Theme)
	demo.UI.MeasureWidget = r.MeasureWidget
	layouts := 0
	Element{Widget: byID(demo.UI, "motion-root")}.WithBeforeLayout(func(*UI, *Widget) { layouts++ })
	for i, size := range [][2]float64{{1360, 900}, {420, 780}, {1360, 900}} {
		if err := demo.UI.Layout(Rect{W: size[0], H: size[1]}); err != nil {
			t.Fatal(err)
		}
		stacked := size[0] < 1050
		if byID(demo.UI, "motion-studies").Hidden != stacked || byID(demo.UI, "motion-shape").Hidden == stacked {
			t.Fatal("ordinary UI.Layout omitted responsive motion styles")
		}
		canvas, _ := demo.UI.Bounds("motion-canvas")
		if canvas.W <= 0 || canvas.H <= 0 || canvas.X+canvas.W > size[0] {
			t.Fatalf("responsive canvas escaped viewport: %+v", canvas)
		}
		before := backend.fills
		demo.PaintPrepared(r)
		demo.UI.DrawPrepared(r)
		if layouts != i+1 || backend.fills <= before {
			t.Fatal("prepared paint reflowed the tree or skipped application surfaces")
		}
	}
	before := layouts
	demo.Paint(r)
	if layouts != before+1 || demo.UI.Viewport != (Rect{W: 1360, H: 900}) {
		t.Fatal("compatibility Paint no longer prepares its renderer viewport")
	}
}
