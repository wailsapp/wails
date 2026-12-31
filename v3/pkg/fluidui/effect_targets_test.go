package fluidui

import (
	"math"
	"testing"
)

func TestInputGroupEffectFocusMatchesSubtreeState(t *testing.T) {
	app := NewUI()
	outer := &Widget{ID: "outer", Kind: FlexKind}
	group := &Widget{ID: "group", Parent: "outer", Kind: InputGroupKind}
	nested := &Widget{ID: "nested", Parent: "group", Kind: FlexKind}
	field := &Widget{ID: "field", Parent: "nested", Kind: InputKind, Bounds: Rect{W: 100, H: 32}}
	outside := &Widget{ID: "outside", Kind: InputKind, Bounds: Rect{W: 100, H: 32}}
	for _, w := range []*Widget{outer, group, nested, field, outside} {
		addWidget(t, app, w)
	}
	changes := []struct {
		name   string
		change func()
	}{
		{"unfocused", func() {}},
		{"nested input", func() { app.focused = field.ID }},
		{"hidden ancestor", func() { nested.Hidden = true }},
		{"disabled ancestor", func() { nested.Hidden = false; outer.Disabled = true }},
		{"loading ancestor", func() { outer.Disabled = false; outer.Loading = &LoadingOptions{Active: true} }},
		{"textarea", func() { outer.Loading = nil; field.Kind = TextareaKind }},
		{"unsupported control", func() { field.Kind = ButtonKind }},
		{"outside", func() { field.Kind = InputKind; app.focused = outside.ID }},
		{"raw reparent inside", func() { outside.Parent = group.ID }},
		{"raw reparent outside", func() { outside.Parent = "" }},
		{"projected away", func() {
			app.focused = field.ID
			nested.Transform = &Transform{RotationY: math.Pi, BackfaceHidden: true}
		}},
		{"projection removed", func() { nested.Transform = nil }},
		{"registry removal", func() { app.Remove(field.ID) }},
		{"replacement", func() { addWidget(t, app, &Widget{ID: "field", Parent: "group", Kind: InputKind}) }},
	}
	for _, c := range changes {
		t.Run(c.name, func(t *testing.T) {
			c.change()
			app.stepWidgetEffects(group)
			if got, want := group.effects.focus.target == 1, app.inputGroupState(group).Focused; got != want {
				t.Fatalf("focused=%t subtree=%t", got, want)
			}
		})
	}
}

func TestHiddenInteractionTargetsSettleWithoutLosingDisabledMotion(t *testing.T) {
	app := NewUI()
	app.Motion = &MotionTheme{Control: Transition{Duration: .2, Easing: EaseLinear}}
	parent := &Widget{ID: "parent", Kind: FlexKind}
	field := &Widget{ID: "field", Parent: parent.ID, Kind: InputKind, Bounds: Rect{W: 120, H: 32}}
	addWidget(t, app, parent)
	addWidget(t, app, field)
	app.hover, app.focused, app.captured = field.ID, field.ID, field.ID
	app.pointerPressed = true
	app.StepEffects()
	if field.effects.progress != (InteractionProgress{Hover: 1, Focus: 1, Pressed: 1}) {
		t.Fatal("initial targets missing")
	}
	parent.Hidden = true
	app.StepEffects()
	app.AnimationTime = .1
	app.StepEffects()
	if field.effects.progress != (InteractionProgress{Hover: .5, Focus: .5, Pressed: .5}) || field.effects.disabled.value != 0 {
		t.Fatalf("hidden fade=%+v disabled=%g", field.effects.progress, field.effects.disabled.value)
	}
	parent.Disabled = true
	app.hover, app.focused, app.captured = "", "", ""
	app.StepEffects()
	app.AnimationTime = .2
	app.StepEffects()
	if field.effects.progress != (InteractionProgress{}) || math.Abs(field.effects.disabled.value-.5) > 1e-9 {
		t.Fatalf("settling=%+v disabled=%g", field.effects.progress, field.effects.disabled.value)
	}
	app.ReducedMotion = true
	if !app.StepEffects() || field.effects.disabled.value != 1 || app.StepEffects() {
		t.Fatal("reduced motion did not settle exactly once")
	}
	parent.Hidden, parent.Disabled = false, false
	app.hover = field.ID
	app.StepEffects()
	if field.effects.progress.Hover != 1 || field.effects.disabled.value != 0 {
		t.Fatal("public visibility/disabled mutation was not observed")
	}
}

func BenchmarkEffectTargetsSmall(b *testing.B) {
	for _, focused := range []bool{false, true} {
		name := "idle"
		if focused {
			name = "focused"
		}
		b.Run(name, func(b *testing.B) {
			app := NewUI()
			app.Motion = DefaultMotion()
			for _, w := range []*Widget{{ID: "group", Kind: InputGroupKind}, {ID: "field", Parent: "group", Kind: InputKind}} {
				if err := app.Add(w); err != nil {
					b.Fatal(err)
				}
			}
			if focused {
				app.focused = "field"
			}
			app.StepEffects()
			app.AnimationTime = 10
			app.StepEffects()
			b.ReportAllocs()
			for b.Loop() {
				app.AnimationTime += 1.0 / 60
				app.StepEffects()
			}
		})
	}
}
