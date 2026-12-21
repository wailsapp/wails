package fluidui

import (
	"math"
	"testing"
)

func TestPopupPoseEndpointsAndDirection(t *testing.T) {
	for _, style := range PopupAnimations() {
		for _, side := range []popupSide{popupBelow, popupAbove, popupRight, popupLeft} {
			o1, t1, w1 := popupPose(style, side, 1)
			if o1 != 1 || w1 != nil && w1.Progress != 1 {
				t.Errorf("%s/%d: fully open should be opaque and unclipped: opacity %g wipe %+v", style, side, o1, w1)
			}
			if t1.X != 0 || t1.Y != 0 || (t1.ScaleX != 1 && t1.ScaleX != 0) || (t1.ScaleY != 1 && t1.ScaleY != 0) {
				t.Errorf("%s/%d: fully open should be at rest: %+v", style, side, t1)
			}
			o0, _, _ := popupPose(style, side, 0)
			if style == PopupNone {
				if o0 != 1 {
					t.Errorf("none should never fade: %g", o0)
				}
				continue
			}
			if o0 >= 1 {
				t.Errorf("%s/%d: closed panel should not be fully opaque: %g", style, side, o0)
			}
			oh, _, _ := popupPose(style, side, .5)
			if oh <= o0 || oh >= 1 {
				t.Errorf("%s/%d: halfway opacity %g not between %g and 1", style, side, oh, o0)
			}
		}
	}
	// Slides head away from the trigger: below moves down into place, above moves up.
	if _, tr, _ := popupPose(PopupSlideDown, popupBelow, .5); tr.Y >= 0 {
		t.Errorf("a menu below its trigger should still be above its resting place: Y=%g", tr.Y)
	}
	if _, tr, _ := popupPose(PopupSlideDown, popupAbove, .5); tr.Y <= 0 {
		t.Errorf("a menu above its trigger should still be below its resting place: Y=%g", tr.Y)
	}
	if _, tr, _ := popupPose(PopupSlideDown, popupRight, .5); tr.X >= 0 {
		t.Errorf("a right-hand submenu should still be left of its resting place: X=%g", tr.X)
	}
	if _, tr, _ := popupPose(PopupScale, popupBelow, .5); tr.ScaleX >= 1 || tr.ScaleX <= .85 || tr.OriginY != 0 {
		t.Errorf("scale should grow from the trigger edge: %+v", tr)
	}
	if _, _, w := popupPose(PopupReveal, popupBelow, .5); w == nil || w.Progress != .5 || w.Angle != 90 {
		t.Errorf("reveal below should wipe top to bottom: %+v", w)
	}
}

func TestPopupStylePriorityAndNone(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "d", Kind: DropdownKind}
	if ui.popupStyle(w) != PopupSlideFade {
		t.Fatal("default style")
	}
	ui.Motion = DefaultMotion()
	ui.Motion.Popup = PopupScale
	if ui.popupStyle(w) != PopupScale {
		t.Fatal("theme style")
	}
	w.PopupAnimation = PopupFade
	if ui.popupStyle(w) != PopupFade {
		t.Fatal("a widget's own style wins over the theme")
	}
	w.PopupAnimation = PopupNone
	if ui.popupTransition(w) != (Transition{}) {
		t.Fatal("none must be instant")
	}
	if PopupAnimation("bogus").Valid() || !PopupAnimation("").Valid() {
		t.Fatal("unknown styles are invalid")
	}
}

func openDropdown(t *testing.T, style PopupAnimation) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	ui.Motion = DefaultMotion()
	menu := idNewDropdownMenu("dd", "Open", DropdownMenuProps{PopupAnimation: style, Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}}).
		WithFlex(FlexStyle{Width: Px(120), Height: Px(36)})
	if err := ui.AddTree(idNewFlex("root", FlexStyle{Direction: Column, Padding: AllEdges(40)}, menu)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 600, H: 500}); err != nil {
		t.Fatal(err)
	}
	ui.StepEffects()
	b, _ := ui.Bounds("dd")
	x, y := b.X+b.W/2, b.Y+b.H/2
	ui.PointerMove(x, y)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	return ui, ui.byID["dd"]
}

func TestDropdownOpensAndClosesThroughItsEntrance(t *testing.T) {
	for _, style := range []PopupAnimation{PopupSlideFade, PopupScale, PopupReveal} {
		t.Run(string(style), func(t *testing.T) {
			ui, _ := openDropdown(t, style)
			if _, ok := ui.PopupPresence("dd"); !ok {
				t.Fatal("the menu did not open")
			}
			var samples []float64
			for i := 1; i <= 8; i++ {
				ui.AnimationTime = float64(i) / 60
				ui.StepEffects()
				a, _ := ui.PopupPresence("dd")
				samples = append(samples, a)
			}
			if samples[0] <= 0 || samples[0] >= 1 {
				t.Fatalf("not mid-flight on the first frames: %v", samples)
			}
			for i := 1; i < len(samples); i++ {
				if samples[i] < samples[i-1] {
					t.Fatalf("presence went backwards: %v", samples)
				}
			}
			ui.AnimationTime = 2
			ui.StepEffects()
			if a, _ := ui.PopupPresence("dd"); math.Abs(a-1) > 1e-9 {
				t.Fatalf("did not finish opening: %g", a)
			}
			// Closing animates too: Escape leaves an exit snapshot that fades out.
			ui.KeyDown(KeyEscape, false)
			ui.AnimationTime = 2.03
			ui.StepEffects()
			if a, ok := ui.PopupPresence("dd"); !ok || a <= 0 || a >= 1 {
				t.Fatalf("closing should be mid-flight: %g, %v", a, ok)
			}
			ui.AnimationTime = 4
			ui.StepEffects()
			if _, ok := ui.PopupPresence("dd"); ok {
				t.Fatal("the exit snapshot should be gone once closed")
			}
		})
	}
}

func TestDropdownEntranceIsInstantWhenNoneOrReducedMotion(t *testing.T) {
	ui, _ := openDropdown(t, PopupNone)
	ui.AnimationTime = 1.0 / 60
	ui.StepEffects()
	if a, _ := ui.PopupPresence("dd"); a != 1 {
		t.Fatalf("PopupNone should be open at once: %g", a)
	}
	ui, _ = openDropdown(t, PopupSlideDown)
	ui.ReducedMotion = true
	ui.AnimationTime = 1.0 / 60
	ui.StepEffects()
	if a, _ := ui.PopupPresence("dd"); a != 1 {
		t.Fatalf("reduced motion should be open at once: %g", a)
	}
}
