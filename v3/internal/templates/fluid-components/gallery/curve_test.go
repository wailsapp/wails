package gallery

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestToneCurveControls(t *testing.T) {
	c := &toneCurve{gamma: 2, gain: 1, blend: 1}
	if c.sample(.5) != .25 {
		t.Fatal("gamma did not change the transfer function")
	}
	c.blend = 0
	if c.sample(.5) != .5 {
		t.Fatal("zero blend should restore the identity")
	}
	c.blend, c.gain = 1, 1.5
	if c.sample(1) != 1 || math.IsNaN(c.sample(0)) {
		t.Fatal("curve exceeded its display range")
	}
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Layout(fluidui.Rect{W: 900, H: 680}); err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Focus("curve-gamma"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyRight, false)
	value, _ := d.UI.Lookup("curve-gamma-value")
	if value.Text != "0.66" {
		t.Fatalf("dial/readout out of sync: %s", value.Text)
	}
}
