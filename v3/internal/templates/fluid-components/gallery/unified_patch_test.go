package gallery

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestUnifiedPatchEditorsRemainInsidePanel(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d, err := New(dark)
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		for _, width := range []float64{1440, 680, 412} {
			if err := d.UI.Layout(fluidui.Rect{W: width, H: 960}); err != nil {
				t.Fatal(err)
			}
			panel, _ := d.UI.Bounds("unified-patch")
			for _, id := range []string{"patch-diff", "patch-source"} {
				bounds, ok := d.UI.Bounds(id)
				if !ok || bounds.Y+bounds.H > panel.Y+panel.H-16+.01 {
					t.Fatalf("%s exceeds panel content at width %g, dark=%t: editor=%+v panel=%+v", id, width, dark, bounds, panel)
				}
			}
		}
	}
}
