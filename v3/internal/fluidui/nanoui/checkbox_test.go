package nanoui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/skinkit"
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

func paintCheckboxElement(t *testing.T, theme fluidui.Theme, element fluidui.Element, state fluidui.ControlState) *checkboxRecordingGPU {
	t.Helper()
	gpu := &checkboxRecordingGPU{}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 120, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	element.Widget.Bounds = fluidui.Rect{X: 10, Y: 20, W: 220, H: CheckboxSize}
	if element.Widget.PaintControl == nil {
		t.Fatal("checkbox has no custom painter")
	}
	if !element.Widget.PaintControl(r, element.Widget, state) {
		t.Fatal("checkbox painter declined the control")
	}
	return gpu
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

func TestCheckboxPaintMatchesReferenceStates(t *testing.T) {
	theme := Light()
	element := NewCheckbox("check", CheckboxProps{Label: "Notifications"})
	box := fluidui.Rect{X: 10, Y: 20, W: 18, H: 18}

	t.Run("normal", func(t *testing.T) {
		gpu := paintCheckboxElement(t, theme, element, fluidui.ControlState{})
		if len(gpu.fills) != 1 {
			t.Fatalf("fills = %d, want one box", len(gpu.fills))
		}
		if got := gpu.fills[0]; got.bounds != box || got.radius != CheckboxRadius || got.ink != theme.Card {
			t.Fatalf("normal fill = %+v, want a card-coloured 18 px box", got)
		}
		if len(gpu.borders) != 1 || gpu.borders[0].ink != theme.Border ||
			gpu.borders[0].width != 1 || gpu.borders[0].radius != CheckboxRadius {
			t.Fatalf("normal border = %+v, want the theme border", gpu.borders)
		}
		if len(gpu.texts) != 1 {
			t.Fatalf("texts = %d, want only the label", len(gpu.texts))
		}
		label := gpu.texts[0]
		if label.text != "Notifications" || label.size != CheckboxLabelSize ||
			label.weight != CheckboxLabelWeight || label.center ||
			label.bounds.X != box.X+CheckboxSize+CheckboxGap ||
			label.ink != theme.Foreground {
			t.Fatalf("label = %+v, want an aligned 13 px regular label", label)
		}
	})

	t.Run("hover", func(t *testing.T) {
		gpu := paintCheckboxElement(t, theme, element, fluidui.ControlState{State: fluidui.State{Hovered: true}})
		if got := gpu.fills[0].ink; got != theme.Secondary {
			t.Fatalf("hover fill = %v, want the secondary surface %v", got, theme.Secondary)
		}
		if gpu.borders[0].ink != theme.Border {
			t.Fatalf("hover border = %v, want the calm border", gpu.borders[0].ink)
		}
	})

	t.Run("checked", func(t *testing.T) {
		gpu := paintCheckboxElement(t, theme, element, fluidui.ControlState{State: fluidui.State{Checked: true}})
		if got := gpu.fills[0].ink; got != theme.Primary {
			t.Fatalf("checked fill = %v, want the accent %v", got, theme.Primary)
		}
		if gpu.borders[0].ink != theme.Primary {
			t.Fatalf("checked border = %v, want the accent", gpu.borders[0].ink)
		}
		glyph, ok := findRecordedText(gpu, "✓")
		if !ok {
			t.Fatalf("checked texts = %+v, want the checkmark", gpu.texts)
		}
		if glyph.size != CheckboxGlyphSize || glyph.weight != CheckboxGlyphWeight ||
			!glyph.center || glyph.ink != theme.PrimaryForeground ||
			glyph.bounds.Y != box.Y-0.5 {
			t.Fatalf("checkmark = %+v, want the reference's bold, nudged glyph", glyph)
		}
	})

	t.Run("progress interpolates the check", func(t *testing.T) {
		gpu := paintCheckboxElement(t, theme, element, fluidui.ControlState{State: fluidui.State{
			Progress: &fluidui.InteractionProgress{Checked: 0.5},
		}})
		if got, want := gpu.fills[0].ink, skinkit.Mix(theme.Card, theme.Primary, 0.5); got != want {
			t.Fatalf("half-checked fill = %v, want %v", got, want)
		}
		if _, ok := findRecordedText(gpu, "✓"); !ok {
			t.Fatal("half-checked state should ease in a partial checkmark")
		}
	})

	t.Run("invalid", func(t *testing.T) {
		gpu := paintCheckboxElement(t, theme, NewCheckbox("invalid", CheckboxProps{
			Label: "Accept terms", Invalid: true,
		}), fluidui.ControlState{State: fluidui.State{Invalid: true}})
		if got := gpu.borders[0].ink; got != theme.Destructive {
			t.Fatalf("invalid border = %v, want destructive %v", got, theme.Destructive)
		}
	})

	t.Run("focus ring", func(t *testing.T) {
		gpu := paintCheckboxElement(t, theme, element, fluidui.ControlState{State: fluidui.State{Focused: true}})
		if len(gpu.borders) != 2 {
			t.Fatalf("borders = %+v, want focus ring plus box border", gpu.borders)
		}
		ring := gpu.borders[0]
		if ring.ink != theme.Ring || ring.width != CheckboxFocusWidth ||
			ring.radius != CheckboxRadius+CheckboxFocusOffset ||
			ring.bounds != box.Inset(-CheckboxFocusOffset) {
			t.Fatalf("focus ring = %+v, want the outward system-accent ring", ring)
		}
	})

	t.Run("disabled", func(t *testing.T) {
		gpu := paintCheckboxElement(t, theme, NewCheckbox("disabled", CheckboxProps{
			Label: "Background sync", Checked: true, Disabled: true,
		}), fluidui.ControlState{State: fluidui.State{
			Checked: true, Hovered: true, Focused: true, Disabled: true,
		}})
		if len(gpu.opacities) != 1 || gpu.opacities[0] != CheckboxDisabledOpacity {
			t.Fatalf("disabled opacity = %+v, want %g", gpu.opacities, CheckboxDisabledOpacity)
		}
		if len(gpu.borders) != 1 || gpu.borders[0].ink != theme.Primary {
			t.Fatalf("disabled should not paint hover or focus: %+v", gpu.borders)
		}
	})

	t.Run("dark", func(t *testing.T) {
		dark := Dark()
		gpu := paintCheckboxElement(t, dark, NewCheckbox("dark", CheckboxProps{
			Label: "Include diagnostics", Checked: true,
		}), fluidui.ControlState{State: fluidui.State{Checked: true}})
		if gpu.fills[0].ink != dark.Primary {
			t.Fatalf("dark checked fill = %v, want the dark accent", gpu.fills[0].ink)
		}
		glyph, ok := findRecordedText(gpu, "✓")
		if !ok || glyph.ink != dark.PrimaryForeground {
			t.Fatalf("dark checkmark = %+v", glyph)
		}
	})
}

func findRecordedText(gpu *checkboxRecordingGPU, want string) (recordedText, bool) {
	for _, text := range gpu.texts {
		if text.text == want {
			return text, true
		}
	}
	return recordedText{}, false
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

func TestCheckboxRendersThemeFill(t *testing.T) {
	cases := []struct {
		name    string
		theme   fluidui.Theme
		checked bool
		want    color.NRGBA
	}{
		{"light unchecked", Light(), false, Light().Card},
		{"light checked", Light(), true, Light().Primary},
		{"dark unchecked", Dark(), false, Dark().Card},
		{"dark checked", Dark(), true, Dark().Primary},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			element := NewCheckbox("check", CheckboxProps{
				Label: "Notifications", Checked: tc.checked,
			}).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(180), Height: fluidui.Px(CheckboxSize)})
			view, image := draw(t, tc.theme, element)
			bounds, ok := view.Bounds("check")
			if !ok {
				t.Fatal("missing checkbox bounds")
			}
			got := pixelAt(image, int(bounds.X+3), int(bounds.Y+bounds.H/2))
			if got != tc.want {
				t.Fatalf("box fill = %v, want %v at %+v", got, tc.want, bounds)
			}
		})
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
