package gallery

import (
	"fmt"
	"math"
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestMotionPaintViewportPreservesFractionalDensityBreakpoints(t *testing.T) {
	for _, tc := range []struct {
		name       string
		width      float64
		scale      float64
		themeWidth float64
		playWidth  float64
	}{
		{"stacked", 1049, .5, 108, 92},
		{"small-header", 499, .75, 88, 72},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := Rect{W: tc.width, H: 900}
			r, _ := gpuRoutingRenderer(t, int(math.Ceil(view.W*tc.scale)), int(math.Ceil(view.H*tc.scale)), tc.scale, NeutralDark())
			d := motionDemoFixture(t, view.W, view.H)
			d.UI.MeasureWidget = r.MeasureWidget
			d.PaintViewport(r, view)
			before, _ := d.UI.Bounds("motion-transport")
			d.UI.DrawViewport(r, view)
			if d.UI.Viewport != view || !byID(d.UI, "motion-studies").Hidden || byID(d.UI, "motion-shape").Hidden || byID(d.UI, "motion-workspace").Flex.Direction != Column {
				t.Fatal("backing pixel padding changed the stacked logical layout")
			}
			theme, _ := d.UI.Bounds("motion-theme")
			play, _ := d.UI.Bounds("motion-play")
			if theme.W != tc.themeWidth || play.W != tc.playWidth {
				t.Fatalf("header control widths = %g/%g, want %g/%g", theme.W, play.W, tc.themeWidth, tc.playWidth)
			}
			if after, _ := d.UI.Bounds("motion-transport"); after != before {
				t.Fatalf("widget drawing moved the painted transport surface: before=%+v after=%+v", before, after)
			}
			motionClick(t, d, "motion-play")
			if d.Playing {
				t.Fatal("painted Pause control did not respond at its logical bounds")
			}
		})
	}
}

func TestMotionPaintViewportRejectsInvalidBoundsBeforePainting(t *testing.T) {
	for _, view := range []Rect{{W: 0, H: 900}, {W: 500, H: -1}, {W: math.NaN(), H: 900}, {W: 500, H: math.Inf(1)}} {
		t.Run(fmt.Sprint(view), func(t *testing.T) {
			r, backend := gpuRoutingRenderer(t, 500, 900, 1, NeutralDark())
			d := motionDemoFixture(t, 500, 900)
			defer func() {
				if recover() == nil {
					t.Fatal("invalid logical viewport was accepted")
				}
				if backend.fills != 0 || backend.lines != 0 || backend.texts != 0 {
					t.Fatal("invalid logical viewport submitted drawing operations")
				}
			}()
			d.PaintViewport(r, view)
		})
	}
}
