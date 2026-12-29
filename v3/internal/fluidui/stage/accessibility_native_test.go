package stage

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// This verifies the semantic seam with real GPU pixels, not OS accessibility.
func TestAccessibilityNativeSnapshotAndActivation(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native Metal pixels")
	}
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			for _, kind := range []fluidui.Kind{fluidui.SwitchKind, fluidui.SliderKind} {
				t.Run(fmt.Sprintf("%s/dark-%t/%gx", kind, theme.Dark, scale), func(t *testing.T) {
					checkAccessibilityNativeControl(t, theme, scale, kind)
				})
			}
		}
	}
}

func checkAccessibilityNativeControl(t *testing.T, theme fluidui.Theme, scale float64, kind fluidui.Kind) {
	t.Helper()
	b, err := gpudraw.New(int(200*scale), int(80*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(200*scale), int(80*scale), scale, theme, b)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	app := fluidui.NewUI()
	app.ReducedMotion = true
	control := &fluidui.Widget{Accessibility: &fluidui.AccessibilityOptions{LabelledBy: []string{"caption"}}, ID: "control", Kind: kind, Text: "Volume", Bounds: fluidui.Rect{X: 16, Y: 20, W: 160, H: 32}, Max: 100, Step: 25, Value: 50}
	if err := app.Add(control); err != nil {
		t.Fatal(err)
	}
	if err := app.Add(&fluidui.Widget{ID: "caption", Kind: fluidui.TextKind, Text: "Output volume", Bounds: fluidui.Rect{X: 16, Y: 2, W: 160, H: 16}}); err != nil {
		t.Fatal(err)
	}
	pixels := func() []byte {
		r.Clear()
		app.Draw(r)
		data := make([]byte, int(200*scale)*int(80*scale)*4)
		b.Image().ReadPixels(data)
		return data
	}
	before := pixels()
	node := app.AccessibilityTree()[0]
	if node.Name != "Output volume" || node.Bounds != control.Bounds || !bytes.Equal(before, pixels()) {
		t.Fatal("semantic snapshot changed logical bounds or GPU pixels")
	}
	action := fluidui.AccessibilityActivate
	if kind == fluidui.SliderKind {
		action = fluidui.AccessibilityIncrement
	}
	if !app.PerformAccessibilityAction(node.ID, action) || bytes.Equal(before, pixels()) {
		t.Fatal("semantic action failed to update native pixels")
	}
	if kind == fluidui.SwitchKind && !control.Checked {
		t.Fatal("switch did not toggle")
	}
	if kind == fluidui.SliderKind {
		updated := app.AccessibilityTree()[0]
		if updated.Range == nil || updated.Range.Value != 75 || control.Value != 75 {
			t.Fatal("range did not follow rendered slider")
		}
		if !app.PerformAccessibilityAction(node.ID, fluidui.AccessibilityDecrement) || !bytes.Equal(before, pixels()) {
			t.Fatal("decrement did not restore original native pixels")
		}
	}
}
