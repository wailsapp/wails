package fluidui

import (
	"image/color"
	"reflect"
	"testing"
)

func TestMixedCheckboxActivation(t *testing.T) {
	for _, method := range []string{"pointer", "space", "enter", "accessibility"} {
		t.Run(method, func(t *testing.T) {
			for _, checked := range []bool{false, true} {
				view := NewUI()
				var changes []bool
				control := idNewCheckbox("all", CheckboxProps{Checked: checked, Indeterminate: true, OnChange: func(v bool) { changes = append(changes, v) }})
				control.Widget.Bounds = Rect{10, 10, 16, 16}
				addWidget(t, view, control.Widget)
				before := accessibleNode(t, view, "all")
				inspection := view.Inspect()[0]
				if before.Checked != AccessibilityMixed {
					t.Fatalf("initial checked=%v was not exposed as mixed: %+v", checked, before)
				}
				activateMixedCheckbox(t, view, method)
				if !control.Widget.Checked || control.Widget.Indeterminate || !reflect.DeepEqual(changes, []bool{true}) {
					t.Fatalf("mixed activation: checked=%v mixed=%v changes=%v", control.Widget.Checked, control.Widget.Indeterminate, changes)
				}
				after := accessibleNode(t, view, "all")
				if !inspection.Indeterminate || view.Inspect()[0].Indeterminate {
					t.Fatal("inspection lost mixed state or retained live state")
				}
				if before.Checked != AccessibilityMixed || after.Checked != AccessibilityTrue || after.ID != before.ID {
					t.Fatal("snapshot was not detached or activation changed semantic identity")
				}
				activateMixedCheckbox(t, view, method)
				if control.Widget.Checked || control.Widget.Indeterminate || !reflect.DeepEqual(changes, []bool{true, false}) {
					t.Fatalf("checked activation did not return to unchecked: %v", changes)
				}
			}
		})
	}
}

func activateMixedCheckbox(t *testing.T, view *UI, method string) {
	t.Helper()
	switch method {
	case "pointer":
		view.PointerDown(18, 18)
		view.PointerUp(18, 18)
	case "space", "enter":
		if err := view.Focus("all"); err != nil {
			t.Fatal(err)
		}
		key := KeySpace
		if method == "enter" {
			key = KeyEnter
		}
		view.KeyDown(key, false)
	case "accessibility":
		if !view.PerformAccessibilityAction(accessibleNode(t, view, "all").ID, AccessibilityActivate) {
			t.Fatal("mixed checkbox accessibility activation rejected")
		}
	}
}

func TestMixedCheckboxAccessibilityRoleOverride(t *testing.T) {
	for _, checked := range []bool{false, true} {
		view := NewUI()
		control := idNewCheckbox("all", CheckboxProps{Checked: checked, Indeterminate: true}).Widget
		control.Accessibility = &AccessibilityOptions{Role: AccessibilitySwitch}
		addWidget(t, view, control)
		n := accessibleNode(t, view, control.ID)
		if n.Role != AccessibilitySwitch || n.Checked != accessibilityBoolean(checked) {
			t.Fatalf("role override received checkbox-only mixed state: %+v", n)
		}
		if !control.Indeterminate {
			t.Fatal("semantic override changed the retained checkbox state")
		}
	}
}

func TestDisabledMixedCheckboxRetainsState(t *testing.T) {
	for _, inherited := range []bool{false, true} {
		view := NewUI()
		parent := &Widget{ID: "parent", Kind: FlexKind}
		control := &Widget{ID: "all", Parent: "parent", Kind: CheckboxKind, Indeterminate: true, Bounds: Rect{10, 10, 16, 16}}
		addWidget(t, view, parent)
		addWidget(t, view, control)
		if err := view.Focus(control.ID); err != nil {
			t.Fatal(err)
		}
		view.PointerDown(18, 18)
		if inherited {
			parent.Disabled = true
		} else {
			control.Disabled = true
		}
		changes := 0
		view.OnEvent = func(e Event) {
			if e.Type == Change || e.Type == Click {
				changes++
			}
		}
		view.PointerUp(18, 18)
		view.PointerDown(18, 18)
		view.PointerUp(18, 18)
		view.KeyDown(KeySpace, false)
		view.KeyDown(KeyEnter, false)
		n := accessibleNode(t, view, control.ID)
		if !n.Disabled || n.Checked != AccessibilityMixed || n.Actions != 0 || view.PerformAccessibilityAction(n.ID, AccessibilityActivate) {
			t.Fatalf("disabled mixed semantics/actions: %+v", n)
		}
		if control.Checked || !control.Indeterminate || changes != 0 {
			t.Fatal("disabled mixed checkbox changed or emitted an activation")
		}
	}
}

func TestMixedCheckboxPainterState(t *testing.T) {
	for _, skin := range []bool{false, true} {
		r, _ := gpuRoutingRenderer(t, 100, 100, 1, NeutralDark())
		view := NewUI()
		probe := &controlStateSkin{}
		control := idNewCheckbox("all", CheckboxProps{Indeterminate: true, Invalid: true}).Widget
		control.Bounds = Rect{10, 10, 16, 16}
		if skin {
			view.SetSkin(probe)
		} else {
			control.PaintControl = probe.PaintControl
		}
		addWidget(t, view, control)
		for _, disabled := range []bool{false, true} {
			control.Disabled = disabled
			view.drawControl(r, control)
			if !probe.state.Indeterminate || probe.state.Checked || !probe.state.Invalid || probe.state.Disabled != disabled {
				t.Fatalf("painter lost mixed state: %+v", probe.state)
			}
		}
	}
	if idNewSwitch("switch", SwitchProps{Indeterminate: true}).Widget.Indeterminate {
		t.Fatal("switch constructor retained a checkbox-only state")
	}
}

type mixedCheckboxGPU struct {
	*recordingGPU
	strokes [][][2]float64
	ink     color.Color
	fill    color.Color
}

func (g *mixedCheckboxGPU) Line(points [][2]float64, _ float64, ink color.Color) {
	g.strokes = append(g.strokes, append([][2]float64(nil), points...))
	g.ink = ink
}

func (g *mixedCheckboxGPU) Fill(b Rect, radius float64, fill color.Color) {
	g.recordingGPU.Fill(b, radius, fill)
	g.fill = fill
}

func TestMixedCheckboxDrawsDashWithSelectedFill(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		r, base := gpuRoutingRenderer(t, 100, 100, 1, theme)
		gpu := &mixedCheckboxGPU{recordingGPU: base}
		r.gpu = gpu
		r.Checkbox(Rect{10, 10, 16, 16}, State{Indeterminate: true})
		if len(gpu.strokes) != 1 || len(gpu.strokes[0]) != 2 || gpu.strokes[0][0][1] != gpu.strokes[0][1][1] {
			t.Fatalf("mixed checkbox did not draw one horizontal dash: %v", gpu.strokes)
		}
		if argb(gpu.ink) != argb(theme.PrimaryForeground) || argb(gpu.fill) != argb(theme.Primary) {
			t.Fatal("mixed checkbox did not use selected fill and contrasting ink")
		}
		gpu.strokes = nil
		r.Checkbox(Rect{10, 10, 16, 16}, State{Checked: true})
		if len(gpu.strokes) != 1 || len(gpu.strokes[0]) != 3 {
			t.Fatal("ordinary checked checkbox lost its check mark")
		}
		gpu.strokes = nil
		r.Checkbox(Rect{10, 10, 16, 16}, State{})
		if len(gpu.strokes) != 0 {
			t.Fatal("ordinary unchecked checkbox gained a mark")
		}
	}
}

func TestDefaultMixedCheckboxTransitionNeverFlashesCheckWhenClearing(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		for _, checked := range []bool{false, true} {
			r, base := gpuRoutingRenderer(t, 100, 100, 1, theme)
			gpu := &mixedCheckboxGPU{recordingGPU: base}
			r.gpu = gpu
			ui := NewUI()
			ui.Motion = &MotionTheme{Selection: Transition{Duration: .2, Easing: EaseLinear}}
			w := idNewCheckbox("all", CheckboxProps{Indeterminate: true}).Widget
			w.Bounds = Rect{10, 10, 16, 16}
			addWidget(t, ui, w)
			ui.StepEffects()
			w.Indeterminate, w.Checked = false, checked
			ui.StepEffects()
			ui.AnimationTime = .1
			ui.StepEffects()
			ui.drawControl(r, w)
			wantMarks := 1
			if checked {
				wantMarks = 2
			}
			if len(gpu.strokes) != wantMarks || len(gpu.strokes[0]) != 2 || gpu.strokes[0][0][1] != gpu.strokes[0][1][1] {
				t.Fatalf("checked=%v mixed transition lost its fading dash: %v", checked, gpu.strokes)
			}
			if checked && len(gpu.strokes[1]) != 3 {
				t.Fatal("mixed-to-checked transition did not crossfade the checkmark")
			}
			if argb(gpu.ink) != argb(alpha(theme.PrimaryForeground, .5)) {
				t.Fatal("mark did not use the shared transition amount")
			}
			gpu.strokes = nil
			ui.AnimationTime = 1
			ui.StepEffects()
			ui.drawControl(r, w)
			if checked && (len(gpu.strokes) != 1 || len(gpu.strokes[0]) != 3) || !checked && len(gpu.strokes) != 0 {
				t.Fatal("settled checkbox did not restore its exact mark endpoint")
			}
		}
	}
}

func TestMixedCheckboxTransitionAndReuse(t *testing.T) {
	r, _ := gpuRoutingRenderer(t, 100, 100, 1, NeutralLight())
	view := NewUI()
	view.Motion = DefaultMotion()
	control := idNewCheckbox("all", CheckboxProps{Indeterminate: true}).Widget
	control.Bounds = Rect{10, 10, 16, 16}
	addWidget(t, view, control)
	view.StepEffects()
	if progress, _ := view.InteractionProgress("all"); progress.Checked != 1 {
		t.Fatal("mixed checkbox started with unselected animated fill")
	}
	mixedKey := view.computeReuseKey(r, control)
	activateMixedCheckbox(t, view, "accessibility")
	view.StepEffects()
	if progress, _ := view.InteractionProgress("all"); progress.Checked != 1 {
		t.Fatal("mixed-to-checked transition flashed through unselected fill")
	}
	checkedKey := view.computeReuseKey(r, control)
	control.Indeterminate = true // Checked is deliberately unchanged.
	if key := view.computeReuseKey(r, control); key == checkedKey || key == 0 || mixedKey == 0 {
		t.Fatal("retained drawing reused a check mark for an indeterminate checkbox")
	}
	control.Indeterminate, control.Checked = false, false
	view.StepEffects()
	view.AnimationTime = 1
	view.StepEffects()
	if progress, _ := view.InteractionProgress("all"); progress.Checked != 0 {
		t.Fatal("clearing mixed selection did not settle to unchecked")
	}
}
