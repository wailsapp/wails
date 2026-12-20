package nanoui

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type recordedBorder struct {
	bounds fluidui.Rect
	radius float64
	width  float64
	ink    color.NRGBA
}

// checkboxRecordingGPU observes fills, borders, text and group opacity without
// requiring a native graphics device. The embedded recorder supplies the rest
// of FluidUI's backend surface.
type checkboxRecordingGPU struct {
	recordingGPU
	borders   []recordedBorder
	opacities []float64
}

func (g *checkboxRecordingGPU) Border(b fluidui.Rect, radius, width float64, ink color.Color) {
	g.borders = append(g.borders, recordedBorder{
		bounds: b, radius: radius, width: width,
		ink: color.NRGBAModel.Convert(ink).(color.NRGBA),
	})
}

func (g *checkboxRecordingGPU) Opacity(value float64, draw func()) {
	g.opacities = append(g.opacities, value)
	draw()
}

func TestNewCheckboxMatchesNanoUIReference(t *testing.T) {
	onChange := func(bool) {}
	element := NewCheckbox("check", CheckboxProps{
		Label:       "System notifications",
		Description: "Notify me about updates",
		Checked:     true,
		Disabled:    true,
		Invalid:     true,
		OnChange:    onChange,
	})
	w := element.Widget
	if w.Kind != fluidui.CheckboxKind {
		t.Fatalf("kind = %v, want CheckboxKind", w.Kind)
	}
	if w.Text != "System notifications" || !w.Checked || !w.Disabled || !w.Invalid {
		t.Fatalf("checkbox value was not preserved: %+v", w)
	}
	if w.Transition == nil || w.Transition.Duration != CheckboxAnimationDuration || w.Transition.Easing != fluidui.EaseOut {
		t.Fatalf("transition = %+v, want the reference's eased 220 ms change", w.Transition)
	}
	if w.PaintControl == nil {
		t.Fatal("checkbox should paint NanoUI's box instead of the built-in control")
	}
	style := w.Flex
	if style == nil || style.Height != fluidui.Px(CheckboxSize) || !style.NoShrink ||
		style.Width != fluidui.Percent(100) {
		t.Fatalf("labelled flex = %+v, want a full-width non-shrinking 18 px row", style)
	}
	if w.Accessibility == nil || w.Accessibility.Role != "" ||
		w.Accessibility.Description != "Notify me about updates" {
		t.Fatalf("accessibility options = %+v", w.Accessibility)
	}

	unlabelled := NewCheckbox("box", CheckboxProps{})
	if unlabelled.Widget.Flex.Width != fluidui.Px(CheckboxSize) {
		t.Fatalf("unlabelled width = %v, want the compact 18 px square", unlabelled.Widget.Flex.Width)
	}
}

func TestCheckboxPreservesNativeActivationAndAccessibility(t *testing.T) {
	var changes []bool
	view := fluidui.NewUI()
	element := NewCheckbox("check", CheckboxProps{
		Label:       "Enable diagnostics",
		Description: "Shares anonymous timing data",
		OnChange:    func(checked bool) { changes = append(changes, checked) },
	}).WithBounds(fluidui.Rect{W: 240, H: CheckboxSize})
	if err := view.AddTree(element); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 60}); err != nil {
		t.Fatal(err)
	}

	node := accessibilityNode(t, view, "check")
	if node.Role != fluidui.AccessibilityCheckbox || node.Name != "Enable diagnostics" ||
		node.Description != "Shares anonymous timing data" ||
		node.Checked != fluidui.AccessibilityFalse || node.Disabled {
		t.Fatalf("accessibility node = %+v", node)
	}
	if node.Actions&fluidui.AccessibilityActivate == 0 {
		t.Fatalf("actions = %b, want Activate", node.Actions)
	}

	if err := view.Focus("check"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeySpace, false)
	view.KeyUp(fluidui.KeySpace, false)
	if len(changes) != 1 || !changes[0] {
		t.Fatalf("Space changes = %v, want one checked change", changes)
	}

	bounds, _ := view.Bounds("check")
	view.PointerMove(bounds.X+8, bounds.Y+bounds.H/2)
	view.PointerDown(bounds.X+8, bounds.Y+bounds.H/2)
	view.PointerUp(bounds.X+8, bounds.Y+bounds.H/2)
	if len(changes) != 2 || changes[1] {
		t.Fatalf("pointer changes = %v, want a second unchecked change", changes)
	}

	if !view.PerformAccessibilityAction(node.ID, fluidui.AccessibilityActivate) {
		t.Fatal("accessibility Activate was declined")
	}
	if len(changes) != 3 || !changes[2] {
		t.Fatalf("accessibility changes = %v, want a third checked change", changes)
	}
	node = accessibilityNode(t, view, "check")
	if node.Checked != fluidui.AccessibilityTrue {
		t.Fatalf("checked accessibility state = %v", node.Checked)
	}
}

func TestCheckboxDisabledIgnoresActivation(t *testing.T) {
	var changes int
	view := fluidui.NewUI()
	element := NewCheckbox("check", CheckboxProps{
		Label: "Unavailable", Disabled: true,
		OnChange: func(bool) { changes++ },
	}).WithBounds(fluidui.Rect{W: 240, H: CheckboxSize})
	if err := view.AddTree(element); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 60}); err != nil {
		t.Fatal(err)
	}
	bounds, _ := view.Bounds("check")
	view.PointerMove(bounds.X+8, bounds.Y+bounds.H/2)
	view.PointerDown(bounds.X+8, bounds.Y+bounds.H/2)
	view.PointerUp(bounds.X+8, bounds.Y+bounds.H/2)
	if changes != 0 {
		t.Fatalf("disabled pointer changes = %d, want 0", changes)
	}
	node := accessibilityNode(t, view, "check")
	if !node.Disabled {
		t.Fatal("disabled checkbox should be exposed as disabled")
	}
	if view.PerformAccessibilityAction(node.ID, fluidui.AccessibilityActivate) {
		t.Fatal("disabled checkbox accepted an accessibility activation")
	}
}

func TestCheckboxDemoAndShowcaseSections(t *testing.T) {
	ids := []string{
		"checkbox-normal", "checkbox-checked", "checkbox-disabled",
		"checkbox-invalid", "checkbox-hover", "checkbox-long",
		"checkbox-described", "checkbox-unlabelled",
	}
	view := fluidui.NewUI()
	if err := view.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 900, H: 900}); err != nil {
		t.Fatal(err)
	}
	if w, ok := view.Lookup("nanoui-demo-checkbox-title"); !ok || w.Text != "Checkbox" {
		t.Fatalf("demo checkbox title = %#v, present=%t", w, ok)
	}
	for _, id := range ids {
		w, ok := view.Lookup(id)
		if !ok || w.Kind != fluidui.CheckboxKind || w.PaintControl == nil {
			t.Fatalf("demo %s missing or not a NanoUI checkbox", id)
		}
	}

	showcase := fluidui.NewUI()
	if err := showcase.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := showcase.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	if w, ok := showcase.Lookup("nanoui-checkbox-title"); !ok || w.Text != "Checkbox" {
		t.Fatalf("showcase checkbox title = %#v, present=%t", w, ok)
	}
	for _, id := range []string{
		"nanoui-checkbox-normal", "nanoui-checkbox-hover", "nanoui-checkbox-checked",
		"nanoui-checkbox-disabled", "nanoui-checkbox-invalid",
		"nanoui-checkbox-long", "nanoui-checkbox-described",
		"nanoui-checkbox-invalid-checked", "nanoui-checkbox-unlabelled",
	} {
		w, ok := showcase.Lookup(id)
		if !ok || w.Kind != fluidui.CheckboxKind || w.PaintControl == nil {
			t.Fatalf("showcase %s missing or not a NanoUI checkbox", id)
		}
	}
}
