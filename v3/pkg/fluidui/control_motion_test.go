package fluidui

import (
	"image/color"
	"math"
	"testing"
)

func TestDisabledTransitionPreservesImmediateInputAndSemantics(t *testing.T) {
	for _, source := range []string{"control", "ancestor"} {
		t.Run(source, func(t *testing.T) {
			ui := NewUI()
			ui.Motion = &MotionTheme{Control: Transition{Duration: .2, Easing: EaseLinear}}
			parent := &Widget{ID: "parent", Kind: FlexKind}
			field := &Widget{ID: "field", Parent: parent.ID, Kind: InputKind, Text: "Original", Bounds: Rect{W: 160, H: 36}, Accessibility: &AccessibilityOptions{Role: AccessibilityText}}
			caption := &Widget{ID: "caption", Kind: LabelKind, Text: "Name", labelFor: field.ID, Bounds: Rect{Y: 50, W: 80, H: 20}}
			for _, w := range []*Widget{parent, field, caption} {
				addWidget(t, ui, w)
			}
			r, _ := gpuRoutingRenderer(t, 200, 100, 1, NeutralLight())
			var state ControlState
			field.PaintControl = func(_ *Renderer, _ *Widget, s ControlState) bool { state = s; return true }
			if err := ui.Focus(field.ID); err != nil {
				t.Fatal(err)
			}
			ui.StepEffects()
			disabled := field
			if source == "ancestor" {
				disabled = parent
			}
			disabled.Disabled = true
			ui.TextInput("must not edit")
			if field.Text != "Original" || !accessibleNode(t, ui, field.ID).Disabled || ui.enabled(caption) {
				t.Fatal("disable waited for the appearance transition")
			}
			ui.StepEffects()
			ui.drawControl(r, field)
			if !state.Disabled || state.Progress != nil || state.DisabledProgress == nil || *state.DisabledProgress != 0 {
				t.Fatalf("initial disable paint state: %+v", state)
			}
			ui.AnimationTime = .1
			ui.StepEffects()
			ui.drawControl(r, field)
			if state.DisabledOpacity(.45) != .725 || caption.effects.disabled.value != .5 || !ui.HasPendingTimers() {
				t.Fatalf("field and associated label did not fade together: opacity=%g caption=%g", state.DisabledOpacity(.45), caption.effects.disabled.value)
			}
			disabled.Disabled = false
			ui.TextInput("!")
			if field.Text != "Original!" || accessibleNode(t, ui, field.ID).Disabled || !ui.enabled(caption) {
				t.Fatal("re-enable did not immediately restore native input")
			}
			ui.StepEffects()
			if field.effects.disabled.value != .5 {
				t.Fatal("reversing the disabled fade jumped")
			}
			ui.AnimationTime = .2
			ui.StepEffects()
			if field.effects.disabled.value != .25 {
				t.Fatal("reversed fade did not continue from its displayed opacity")
			}
			ui.ReducedMotion = true
			if !ui.StepEffects() || field.effects.disabled.value != 0 || ui.StepEffects() || ui.HasPendingTimers() {
				t.Fatal("reduced motion did not repaint the endpoint once and settle")
			}
		})
	}
}

func TestDisabledTransitionInitialStateAndLegacyDefault(t *testing.T) {
	for _, motion := range []bool{false, true} {
		ui := NewUI()
		if motion {
			ui.Motion = DefaultMotion()
		}
		w := &Widget{ID: "disabled", Kind: ButtonKind, Disabled: true, Bounds: Rect{W: 100, H: 36}}
		addWidget(t, ui, w)
		r, _ := gpuRoutingRenderer(t, 200, 100, 1, NeutralLight())
		var state ControlState
		w.PaintControl = func(_ *Renderer, _ *Widget, s ControlState) bool { state = s; return true }
		ui.StepEffects()
		ui.drawControl(r, w)
		if state.DisabledOpacity(.45) != .45 || ui.HasPendingTimers() || ui.StepEffects() {
			t.Fatal("initially disabled control animated an entrance or missed the exact endpoint")
		}
		if !motion && (w.effects != nil || state.DisabledProgress != nil || ui.Motion != nil) {
			t.Fatal("nil motion default acquired animation state")
		}
	}
	invalid := math.NaN()
	if got := (State{Disabled: true, DisabledProgress: &invalid}).DisabledOpacity(.45); got != .45 {
		t.Fatalf("invalid supplied amount lost the boolean endpoint: %g", got)
	}
}

func TestAssociatedLabelDisabledInheritanceDoesNotRecurse(t *testing.T) {
	ui := NewUI()
	a := &Widget{ID: "a", Kind: LabelKind, labelFor: "b"}
	b := &Widget{ID: "b", Kind: LabelKind, labelFor: "a"}
	addWidget(t, ui, a)
	addWidget(t, ui, b)
	if !ui.enabled(a) || !ui.enabled(b) {
		t.Fatal("cyclic label references should not recurse or disable available labels")
	}
	b.Disabled = true
	if ui.enabled(a) {
		t.Fatal("associated label ignored its disabled target")
	}
	a.labelFor = "missing"
	if !ui.enabled(a) {
		t.Fatal("a missing label target disabled an otherwise available label")
	}
}

func TestMixedSelectionTransitionKeepsImmediateSemantics(t *testing.T) {
	for _, checked := range []bool{false, true} {
		ui := NewUI()
		ui.Motion = &MotionTheme{Selection: Transition{Duration: .2, Easing: EaseLinear}}
		w := &Widget{ID: "all", Kind: CheckboxKind, Indeterminate: true, Bounds: Rect{W: 16, H: 16}}
		addWidget(t, ui, w)
		ui.StepEffects()
		w.Indeterminate, w.Checked = false, checked
		ui.StepEffects()
		if accessibleNode(t, ui, w.ID).Checked != accessibilityBoolean(checked) {
			t.Fatal("checkbox semantics waited for the mark transition")
		}
		ui.AnimationTime = .1
		ui.StepEffects()
		p, _ := ui.InteractionProgress(w.ID)
		if w.effects.indeterminate.value != .5 || !ui.HasPendingTimers() {
			t.Fatal("mixed mark did not crossfade")
		}
		wantCheck := 0.
		if checked {
			wantCheck = .5
		}
		if p.Checked-w.effects.indeterminate.value != wantCheck {
			t.Fatalf("mixed transition painted an unexpected checkmark: %+v", p)
		}
		ui.ReducedMotion = true
		if !ui.StepEffects() || ui.StepEffects() || ui.HasPendingTimers() {
			t.Fatal("mixed transition did not snap and stop with reduced motion")
		}
		p, _ = ui.InteractionProgress(w.ID)
		if w.effects.indeterminate.value != 0 || p.Checked != boolFloat(checked) {
			t.Fatalf("mixed transition endpoint: %+v", p)
		}
	}
}

type editorOpacityGPU struct {
	*recordingGPU
	textOpacity float64
}

func (g *editorOpacityGPU) Text(_ Rect, label string, _ float64, _ int, _ color.Color, _ bool, _ float64) {
	if label == "Native text" {
		g.textOpacity = g.opacity
	}
}

type editorFrameSkin struct{ DefaultSkin }

func (editorFrameSkin) PaintFrame(*Renderer, *Widget, ControlState) bool { return true }

func TestNativeEditorTextFollowsDisabledFade(t *testing.T) {
	for _, mode := range []string{"default", "skin-frame", "input-group"} {
		t.Run(mode, func(t *testing.T) {
			g := &editorOpacityGPU{recordingGPU: &recordingGPU{width: 240, height: 100, scale: 1, opacity: 1}}
			r, err := newGPURenderer(240, 100, 1, NeutralLight(), g)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(r.Close)
			ui := NewUI()
			ui.Motion = &MotionTheme{Control: Transition{Duration: .2, Easing: EaseLinear}}
			w := &Widget{ID: "editor", Kind: InputKind, Text: "Native text", Bounds: Rect{W: 200, H: 36}}
			if mode == "skin-frame" {
				ui.SetSkin(editorFrameSkin{})
			}
			if mode == "input-group" {
				addWidget(t, ui, &Widget{ID: "group", Kind: InputGroupKind, Bounds: w.Bounds})
				w.Parent = "group"
			}
			addWidget(t, ui, w)
			ui.StepEffects()
			w.Disabled = true
			ui.StepEffects()
			ui.AnimationTime = .1
			ui.StepEffects()
			ui.drawControl(r, w)
			if g.textOpacity != .75 {
				t.Fatalf("native text snapped or faded twice: opacity=%g", g.textOpacity)
			}
			ui.AnimationTime = 1
			ui.StepEffects()
			ui.drawControl(r, w)
			if g.textOpacity != .5 {
				t.Fatalf("native text disabled endpoint changed: %g", g.textOpacity)
			}
		})
	}
}

func TestControlTransitionInvalidatesRetainedReuseUntilSettled(t *testing.T) {
	for _, state := range []string{"disabled", "mixed"} {
		t.Run(state, func(t *testing.T) {
			ui := NewUI()
			ui.Motion = &MotionTheme{Control: Transition{Duration: .2, Easing: EaseLinear}}
			w := &Widget{ID: "control", Kind: CheckboxKind, Checked: true, Bounds: Rect{W: 16, H: 16}}
			addWidget(t, ui, w)
			r, _ := gpuRoutingRenderer(t, 100, 100, 1, NeutralLight())
			ui.StepEffects()
			if state == "disabled" {
				w.Disabled = true
			} else {
				w.Indeterminate = true
			}
			ui.StepEffects()
			before := ui.computeReuseKey(r, w)
			ui.AnimationTime = .1
			ui.StepEffects()
			if after := ui.computeReuseKey(r, w); before == 0 || after == 0 || before == after {
				t.Fatal("retained control reused paint while its visual state changed")
			}
			ui.AnimationTime = 1
			ui.StepEffects()
			// A changed retained node first receives a one-frame invalidation
			// key; the subsequent key is the reusable settled presentation.
			ui.computeReuseKey(r, w)
			settled := ui.computeReuseKey(r, w)
			ui.AnimationTime = 2
			if ui.StepEffects() || ui.HasPendingTimers() || ui.computeReuseKey(r, w) != settled {
				t.Fatal("settled control did not return to reusable, idle paint")
			}
		})
	}
}
