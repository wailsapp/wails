package fluidui

import (
	"math"
	"testing"
)

func TestLayoutGroupCoordinatesCollapseAndInterruption(t *testing.T) {
	app := NewUI()
	left := idNewFlex("left", FlexStyle{Width: Px(200), NoShrink: true})
	input := idNewInput("edit", InputProps{Value: "retained draft"}).WithFlex(FlexStyle{Grow: 1, MinWidth: Px(0)})
	root := idNewFlex("root", FlexStyle{}, left, input).WithLayoutGroup(Transition{Duration: .2, Easing: EaseLinear})
	if err := app.AddTree(root); err != nil {
		t.Fatal(err)
	}
	view := Rect{W: 600, H: 80}
	if err := app.Layout(view); err != nil {
		t.Fatal(err)
	}
	if err := app.Focus("edit"); err != nil {
		t.Fatal(err)
	}
	left.Widget.Flex.Width = Px(0)
	if err := app.Layout(view); err != nil {
		t.Fatal(err)
	}
	app.AnimationTime = .1
	app.StepEffects()
	a, _ := app.Bounds("left")
	b, _ := app.Bounds("edit")
	if math.Abs(a.W-100) > .01 || math.Abs(b.X-a.W) > .01 || math.Abs(b.X+b.W-600) > .01 {
		t.Fatalf("pane and editor lost their common edge: %v %v", a, b)
	}
	if got := app.hit(b.X+10, 20); got != input.Widget {
		t.Fatalf("displayed input misses: %v", got)
	}
	left.Widget.Flex.Width = Px(200)
	if err := app.Layout(view); err != nil {
		t.Fatal(err)
	}
	after, _ := app.Bounds("left")
	if after != a {
		t.Fatal("reversal jumped")
	}
	app.AnimationTime = .15
	app.StepEffects()
	after, _ = app.Bounds("left")
	if after.W <= a.W || after.W >= 200 {
		t.Fatalf("not reversing smoothly: %v", after)
	}
	app.ReducedMotion = true
	app.StepEffects()
	after, _ = app.Bounds("left")
	if after.W != 200 || app.Focused() != "edit" || input.Widget.Text != "retained draft" {
		t.Fatal("snap lost geometry or editor state")
	}
	app.AnimationTime = 2
	app.StepEffects()
	if app.StepEffects() {
		t.Fatal("settled group still requests frames")
	}
}

func TestLayoutGroupOverridesReorderAndResize(t *testing.T) {
	app := NewUI()
	a := idNewButton("a", "A", ButtonProps{}).WithFlex(FlexStyle{Height: Px(30), NoShrink: true})
	b := idNewButton("b", "B", ButtonProps{}).WithFlex(FlexStyle{Height: Px(30), NoShrink: true})
	group := idNewFlex("group", FlexStyle{Direction: Column}, a, b).WithLayoutGroup(Transition{Duration: .2, Easing: EaseLinear})
	if err := app.AddTree(group); err != nil {
		t.Fatal(err)
	}
	view := Rect{W: 200, H: 100}
	if err := app.Layout(view); err != nil {
		t.Fatal(err)
	}
	a.Widget.Flex.Order = 1
	if err := app.Layout(view); err != nil {
		t.Fatal(err)
	}
	app.AnimationTime = .05
	app.StepEffects()
	ab, _ := app.Bounds("a")
	bb, _ := app.Bounds("b")
	if ab.Y <= 0 || ab.Y >= 30 || bb.Y <= 0 || bb.Y >= 30 {
		t.Fatalf("reorder snapped: %v %v", ab, bb)
	}
	if err := app.Layout(Rect{W: 220, H: 100}); err != nil {
		t.Fatal(err)
	}
	ab, _ = app.Bounds("a")
	if ab.Y != 30 || ab.W != 220 {
		t.Fatalf("resize should snap: %v", ab)
	}
	b.Widget.LayoutTransition = &Transition{}
	a.Widget.Flex.Order = 0
	if err := app.Layout(Rect{W: 220, H: 100}); err != nil {
		t.Fatal(err)
	}
	bb, _ = app.Bounds("b")
	if bb.Y != 30 {
		t.Fatal("explicit zero override did not snap")
	}
	// Newly mounted children participate without rewriting their options.
	child := idNewButton("new", "New", ButtonProps{}).WithFlex(FlexStyle{Height: Px(20)})
	if err := app.AddChildTree("group", child); err != nil {
		t.Fatal(err)
	}
	if app.layoutTransition(child.Widget).Duration != .2 {
		t.Fatal("new child missed group")
	}
	child.Widget.LayoutGroup = &Transition{Duration: .4}
	if app.layoutTransition(child.Widget).Duration != .4 {
		t.Fatal("nested group did not override")
	}
}

func TestLayoutGroupValidationAndPortalBoundary(t *testing.T) {
	app := NewUI()
	if err := app.AddTree(idNewFlex("bad", FlexStyle{}).WithLayoutGroup(Transition{Duration: math.NaN()})); err == nil {
		t.Fatal("invalid group accepted")
	}
	parent := &Widget{ID: "parent", Kind: FlexKind, LayoutGroup: &Transition{Duration: .2}}
	addWidget(t, app, parent)
	portal := &Widget{ID: "portal", Kind: PopoverKind, Parent: "parent"}
	if app.layoutGroup(portal) != nil {
		t.Fatal("portal inherited parent layout motion")
	}
}
