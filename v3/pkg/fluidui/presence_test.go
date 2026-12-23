package fluidui

import (
	"math"
	"testing"
)

func TestOverlayPresenceRetainsPaintingWithoutInput(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	ui.Viewport = Rect{W: 400, H: 300}
	addWidget(t, ui, &Widget{ID: "trigger", Kind: ButtonKind, Bounds: Rect{10, 10, 100, 32}, Trigger: "popup"})
	popup := &Widget{ID: "popup", Kind: PopoverKind, Bounds: Rect{10, 50, 200, 120}}
	addWidget(t, ui, popup)
	child := &Widget{ID: "child", Parent: "popup", Kind: ButtonKind, Bounds: Rect{10, 10, 80, 30}}
	addWidget(t, ui, child)
	if err := ui.OpenOverlay("popup"); err != nil {
		t.Fatal(err)
	}
	ui.AnimationTime = .09
	ui.StepEffects()
	amount := ui.presenceAmount(popup)
	if amount <= 0 || amount >= 1 {
		t.Fatal("popup did not enter progressively")
	}
	box := ui.worldBounds(child)
	if ui.hit(box.X+10, box.Y+10) != child {
		t.Fatal("moving popup hit target disagrees with drawing")
	}
	if err := ui.CloseOverlay("popup"); err != nil {
		t.Fatal(err)
	}
	if ui.available(child) || len(ui.exiting) != 1 {
		t.Fatal("close did not separate input from painting")
	}
	ui.paintExit = "popup"
	if !ui.paintVisible(child) {
		t.Fatal("exit lost its children")
	}
	ui.paintExit = ""
	if err := ui.OpenOverlay("popup"); err != nil {
		t.Fatal(err)
	}
	if ui.presenceAmount(popup) != amount || len(ui.exiting) != 0 {
		t.Fatal("reopen jumped or duplicated the popup")
	}
	ui.AnimationTime = 1
	ui.StepEffects()
	if ui.presenceAmount(popup) != 1 {
		t.Fatal("reopened popup did not settle")
	}
	_ = ui.CloseOverlay("popup")
	ui.AnimationTime = 2
	ui.StepEffects()
	if len(ui.exiting) != 0 || ui.presenceAmount(popup) != 0 {
		t.Fatal("completed exit was retained")
	}
}

func TestMenuPresenceExitAndReversal(t *testing.T) {
	ui := NewUI()
	ui.Motion = DefaultMotion()
	ui.Viewport = Rect{W: 400, H: 300}
	addWidget(t, ui, &Widget{ID: "menu", Kind: DropdownKind, Bounds: Rect{10, 10, 100, 32}, Options: []SelectOption{{Value: "one", Label: "One"}}})
	if err := ui.OpenMenu("menu"); err != nil {
		t.Fatal(err)
	}
	ui.AnimationTime = .09
	ui.StepEffects()
	amount := ui.selectMenu.presence.value
	ui.CloseSelect()
	if ui.selectMenu != nil || len(ui.menuExits) != 1 {
		t.Fatal("menu close failed to retain inert snapshot")
	}
	if err := ui.OpenMenu("menu"); err != nil {
		t.Fatal(err)
	}
	if ui.selectMenu.presence.value != amount || len(ui.menuExits) != 0 {
		t.Fatal("menu did not reverse continuously")
	}
	ui.AnimationTime = 1
	ui.StepEffects()
	ui.CloseSelect()
	ui.ReducedMotion = true
	ui.StepEffects()
	if len(ui.menuExits) != 0 {
		t.Fatal("reduced motion retained menu fade")
	}
}

func TestPresenceScaleFollowsPlacementAndExplicitTransform(t *testing.T) {
	for _, tc := range []struct {
		name   string
		box    Rect
		ox, oy float64
	}{
		{"below", Rect{80, 145, 200, 100}, .4, 0},
		{"above", Rect{80, 0, 200, 100}, .4, 1},
		{"right", Rect{210, 70, 100, 140}, 0, 50.0 / 140},
		{"left", Rect{0, 70, 100, 140}, 1, 50.0 / 140},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui := NewUI()
			ui.Motion = DefaultMotion()
			ui.Viewport = Rect{W: 500, H: 400}
			addWidget(t, ui, &Widget{ID: "anchor", Kind: ButtonKind, Bounds: Rect{120, 100, 80, 40}, Trigger: "popup"})
			popup := &Widget{ID: "popup", Kind: PopoverKind, Bounds: tc.box, Transform: &Transform{Rotation: .2, ScaleX: 1.2, ScaleY: .8, OriginX: .5, OriginY: .5}}
			addWidget(t, ui, popup)
			if err := ui.OpenOverlay(popup.ID); err != nil {
				t.Fatal(err)
			}
			ui.AnimationTime = .09
			ui.StepEffects()
			b := ui.worldBounds(popup)
			presence := Transform{ScaleX: .95 + .05*ui.presenceAmount(popup), ScaleY: .95 + .05*ui.presenceAmount(popup), OriginX: tc.ox, OriginY: tc.oy}
			x, y := presence.Point(b, b.X+25, b.Y+30)
			x, y = popup.Transform.Point(b, x, y)
			actual := ui.presentationTransform(popup)
			ax, ay := actual.Point(b, b.X+25, b.Y+30)
			if math.Abs(x-ax) > 1e-8 || math.Abs(y-ay) > 1e-8 {
				t.Fatal("presence origin disagrees with placement", x, y, ax, ay)
			}
			lx, ly := ui.inputPoint(popup, x, y)
			if math.Abs(lx-b.X-25) > 1e-8 || math.Abs(ly-b.Y-30) > 1e-8 {
				t.Fatal("presence input disagrees with painting")
			}
			ui.ReducedMotion = true
			ui.StepEffects()
			if got := ui.presentationTransform(popup); got != *popup.Transform {
				t.Fatal("reduced motion retained presence scale", got)
			}
		})
	}
}
