package fluidui

import "testing"

func TestRestoreFocusKeepsHowFocusArrived(t *testing.T) {
	build := func() *Widget {
		return &Widget{ID: "item", Kind: ButtonKind, Bounds: Rect{120, 130, 80, 30}, Tooltip: "Help", Draggable: true}
	}
	fixture := func(t *testing.T) *UI {
		ui := NewUI()
		ui.Viewport = Rect{W: 400, H: 400}
		ui.TooltipTiming.OpenDelay = 0
		addWidget(t, ui, build())
		return ui
	}
	t.Run("a drag from the pointer leaves no ring or tooltip", func(t *testing.T) {
		ui := fixture(t)
		ui.PointerMove(150, 145)
		ui.PointerDown(150, 145)
		ui.PointerMove(300, 300)
		if _, dragging := ui.DragState(); !dragging {
			t.Fatal("the drag did not start")
		}
		ui.PointerUp(300, 300)
		if ui.Focused() != "item" {
			t.Fatalf("focused %q", ui.Focused())
		}
		if err := ui.Replace("item", build()); err != nil {
			t.Fatal(err)
		}
		ui.RestoreFocus("item")
		ui.AnimationTime += 2
		ui.StepTooltips()
		if ui.Focused() != "item" || ui.focusVisible {
			t.Fatalf("focused %q, ring %v", ui.Focused(), ui.focusVisible)
		}
		if ui.tooltipOwner() != nil {
			t.Fatal("the tooltip hangs on with the pointer far away")
		}
	})
	t.Run("keyboard focus keeps its ring and tooltip", func(t *testing.T) {
		ui := fixture(t)
		if !ui.FocusWidget("item") {
			t.Fatal("no focus")
		}
		if err := ui.Replace("item", build()); err != nil {
			t.Fatal(err)
		}
		ui.RestoreFocus("item")
		ui.StepTooltips()
		if !ui.focusVisible || ui.tooltipOwner() == nil {
			t.Fatalf("ring %v, tooltip %v", ui.focusVisible, ui.tooltipOwner())
		}
	})
}
