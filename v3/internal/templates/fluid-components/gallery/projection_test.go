package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSpatialDemoFlipPreservesEditingAndHasExternalRecovery(t *testing.T) {
	d := &Demo{UI: fluidui.NewUI()}
	d.UI.ReducedMotion = true
	if err := d.UI.AddTree(d.projectionSection()); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 900, H: 720}); err != nil {
		t.Fatal(err)
	}
	d.UI.Update(0)
	if err := d.UI.Focus("projection-name"); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput(" revised")
	input, _ := d.UI.Lookup("projection-name")
	saved := input.Text
	for i := 0; i < 2; i++ {
		if err := d.UI.Focus("projection-flip"); err != nil {
			t.Fatal("recovery control is inside the hidden plane", err)
		}
		d.UI.KeyDown(fluidui.KeyEnter, false)
		d.UI.KeyUp(fluidui.KeyEnter, false)
		d.UI.Update(time.Duration(i+1) * time.Millisecond)
		err := d.UI.Focus("projection-name")
		if i == 0 && err == nil || i == 1 && err != nil {
			t.Fatal("animation gate did not immediately update backface interaction", i, err)
		}
	}
	if input.Text != saved || !strings.Contains(saved, "revised") {
		t.Fatal("flip lost editing state", input.Text)
	}
}
