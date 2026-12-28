package gallery

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestDynamicControlsAvailableInApplicationAndGallery(t *testing.T) {
	for _, build := range []struct {
		name string
		fn   func(bool) (*Demo, error)
	}{{"gallery", New}} {
		t.Run(build.name, func(t *testing.T) {
			d, err := build.fn(false)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			studyWidget(t, d, "dynamic-controls")
			if build.name == "application" {
				if err := d.UI.SetTabsValue("studio-navigation", "dynamic"); err != nil {
					t.Fatal(err)
				}
			} else {
				studyWidget(t, d, "nav-dynamic-controls")
			}
			if err := d.UI.Layout(fluidui.Rect{W: 1280, H: 820}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
