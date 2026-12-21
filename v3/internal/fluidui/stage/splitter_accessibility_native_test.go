package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"math"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSplitterAccessibilityNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			for _, vertical := range []bool{false, true} {
				t.Run(fmt.Sprintf("dark-%t-%gx-vertical-%t", dark, scale, vertical), func(t *testing.T) { checkSplitterAccessibilityNative(t, dark, scale, vertical) })
			}
		}
	}
}

func checkSplitterAccessibilityNative(t *testing.T, dark bool, scale float64, vertical bool) {
	t.Helper()
	theme := borealis.Light()
	if dark {
		theme = borealis.Dark()
	}
	b, err := gpudraw.New(int(520*scale), int(320*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(520*scale), int(320*scale), scale, theme, b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	defer r.Close()
	app := fluidui.NewUI()
	app.SetSkin(borealis.Skin())
	app.ReducedMotion = true
	app.MeasureWidget = r.MeasureWidget
	changes, commits := 0, 0
	left := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(12)}, fluidui.NewText("Editor", fluidui.TextProps{}).ID("editor-label"), fluidui.NewInput(fluidui.InputProps{Value: "unchanged"}).ID("retained-input")).ID("editor")
	right := fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)}, fluidui.NewText("Properties", fluidui.TextProps{}).ID("properties-label")).ID("properties")
	split := fluidui.NewResizable(fluidui.ResizableProps{Options: fluidui.ResizableOptions{Vertical: vertical, WithHandle: true, Panels: map[string]fluidui.ResizablePanelOptions{"editor": {Size: 50, MinSize: 20, MaxSize: 80, Collapsible: true}, "properties": {Size: 50, MinSize: 20}}}, OnChange: func([]fluidui.ResizablePanelSize) { changes++ }, OnCommit: func([]fluidui.ResizablePanelSize) { commits++ }}, left, right).ID("split").WithBounds(fluidui.Rect{X: 20, Y: 20, W: 480, H: 280})
	if err := app.AddTree(split); err != nil {
		t.Fatal(err)
	}
	find := func() fluidui.AccessibilityNode {
		for _, node := range app.AccessibilityTree() {
			if node.WidgetID == "split::handle:0" {
				return node
			}
		}
		t.Fatal("generated splitter is missing from native semantics")
		return fluidui.AccessibilityNode{}
	}
	frame := 0
	draw := func(name string) {
		t.Helper()
		if err := app.Layout(fluidui.Rect{W: 520, H: 320}); err != nil {
			t.Fatal(err)
		}
		b.BeginFrame()
		r.Clear()
		app.DrawPrepared(r)
		b.EndFrame()
		if recording, _ := b.Retained(); recording == nil || len(recording.Entries) == 0 {
			t.Fatal("splitter produced no retained drawing")
		}
		if x, y, count, _ := b.VerifyFrame(); count != 0 {
			t.Fatalf("%s: %d retained/full differences at %d,%d", name, count, x, y)
		}
		saveEffectFrame(t, b, fmt.Sprintf("splitter-dark-%t-%gx-vertical-%t-%02d-%s.png", dark, scale, vertical, frame, name))
		frame++
	}
	draw("rest")
	node := find()
	if node.Role != fluidui.AccessibilitySeparator || node.Name == "" || node.Range == nil || *node.Range != (fluidui.AccessibilityRange{Min: 0, Max: 80, Value: 50}) || node.VisibleBounds.W <= 0 || node.VisibleBounds.H <= 0 {
		t.Fatalf("invalid native separator: %+v", node)
	}
	if !app.PerformAccessibilityAction(node.ID, fluidui.AccessibilityFocus) || !app.PerformAccessibilityAction(node.ID, fluidui.AccessibilityIncrement) || find().Range.Value != 55 {
		t.Fatal("native focus/increment failed")
	}
	draw("increment")
	if !app.PerformAccessibilityRequest(fluidui.AccessibilityRequest{ID: node.ID, Action: fluidui.AccessibilitySetValue, Value: 65}) || math.Abs(find().Range.Value-65) > 1e-7 {
		t.Fatal("native position request failed")
	}
	draw("set-position")
	if !app.FocusWidget("retained-input") {
		t.Fatal("could not focus panel editor before collapsing it")
	}
	if !app.PerformAccessibilityAction(node.ID, fluidui.AccessibilityCollapse) || find().Expanded != fluidui.AccessibilityFalse || find().Range.Value != 0 || app.Focused() != node.WidgetID {
		t.Fatal("native collapse failed")
	}
	draw("collapse")
	if !app.PerformAccessibilityAction(node.ID, fluidui.AccessibilityExpand) || find().Expanded != fluidui.AccessibilityTrue || find().Range.Value != 65 {
		t.Fatal("native expand did not restore prior panel share")
	}
	draw("expand")
	if changes != 4 || commits != 4 || find().ID != node.ID || app.Focused() != node.WidgetID || left.Children[1].Widget.Text != "unchanged" {
		t.Fatal("native resizing changed identity, focus, panel content or event counts")
	}
	split.Widget.Disabled = true
	if find().Actions != 0 || app.PerformAccessibilityAction(node.ID, fluidui.AccessibilityIncrement) {
		t.Fatal("disabled owner accepted a queued resize")
	}
	draw("disabled")
	t.Logf("verified %d native splitter retained/full frames", frame)
}
