package fluidui

import "testing"

func TestLayoutAnimationUsesSeparateTargetsAndCurrentHitBounds(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	root := &Widget{ID: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 10}}
	addWidget(t, ui, root)
	a := &Widget{ID: "a", Parent: "root", Kind: ButtonKind, Flex: &FlexStyle{Height: Px(40), NoShrink: true}}
	b := &Widget{ID: "b", Parent: "root", Kind: ButtonKind, Flex: &FlexStyle{Height: Px(40), NoShrink: true}}
	addWidget(t, ui, a)
	addWidget(t, ui, b)
	view := Rect{W: 300, H: 200}
	if err := ui.Layout(view); err != nil {
		t.Fatal(err)
	}
	a.Flex.Height = Px(80)
	if err := ui.Layout(view); err != nil {
		t.Fatal(err)
	}
	target := b.Bounds
	if ui.worldBounds(b).Y != 50 || target.Y != 90 {
		t.Fatal("layout overwrote presentation instead of recording a target")
	}
	ui.AnimationTime = .1
	ui.StepEffects()
	box := ui.worldBounds(b)
	if box.Y <= 50 || box.Y >= 90 || ui.hit(10, box.Y+10) != b {
		t.Fatalf("animated hit bounds incorrect: %+v", box)
	}
	if err := ui.Layout(view); err != nil {
		t.Fatal(err)
	}
	if b.Bounds != target {
		t.Fatal("intermediate frame fed back into target layout")
	}
	ui.AnimationTime = 1
	ui.StepEffects()
	if ui.worldBounds(b) != target || ui.StepEffects() {
		t.Fatal("layout failed to settle")
	}
	a.Flex.Height = Px(30)
	if err := ui.Layout(Rect{W: 400, H: 200}); err != nil {
		t.Fatal(err)
	}
	if ui.worldBounds(b) != b.Bounds {
		t.Fatal("viewport resize retained stale presentation geometry")
	}
}

func TestCollapsibleAnimatesClipAndRemovesInputImmediately(t *testing.T) {
	ui, root, field := testCollapsible(t)
	ui.Motion = DefaultMotion()
	ui.StepEffects()
	content := ui.byID["content"]
	height := ui.worldBounds(content).H
	if err := ui.SetCollapsibleOpen(root.ID, false); err != nil {
		t.Fatal(err)
	}
	if ui.available(field) || !ui.paintVisible(field) {
		t.Fatal("closing content did not retain inert painting")
	}
	ui.AnimationTime = .1
	ui.StepEffects()
	if h := ui.worldBounds(content).H; h <= 0 || h >= height {
		t.Fatalf("clip did not collapse: %g", h)
	}
	before := ui.worldBounds(content).H
	if err := ui.SetCollapsibleOpen(root.ID, true); err != nil {
		t.Fatal(err)
	}
	if ui.worldBounds(content).H != before {
		t.Fatal("expansion reversal jumped")
	}
	ui.ReducedMotion = true
	ui.StepEffects()
	if ui.worldBounds(content).H != height {
		t.Fatal("reduced motion did not finish expansion")
	}
	_ = ui.SetCollapsibleOpen(root.ID, false)
	if ui.paintVisible(field) {
		t.Fatal("reduced motion retained closed content")
	}
}
