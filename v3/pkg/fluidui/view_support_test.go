package fluidui

import "testing"

func TestStayOpenIgnoresAPressOutside(t *testing.T) {
	for name, panel := range map[string]*Widget{
		"dialog":        {Kind: DialogKind, Text: "T", Dialog: &DialogOptions{}},
		"sheet":         {Kind: SheetKind, Text: "T", Sheet: &SheetOptions{Extent: 200}},
		"staying sheet": {Kind: SheetKind, Text: "T", Sheet: &SheetOptions{Extent: 200, StayOpen: true}},
		"staying":       {Kind: DialogKind, Text: "T", Dialog: &DialogOptions{StayOpen: true}},
	} {
		t.Run(name, func(t *testing.T) {
			stays := panel.Dialog != nil && panel.Dialog.StayOpen || panel.Sheet != nil && panel.Sheet.StayOpen
			view := NewUI()
			view.Viewport = Rect{W: 800, H: 600}
			if err := view.Add(&Widget{ID: "page", Kind: FlexKind, Flex: &FlexStyle{Direction: Column}}); err != nil {
				t.Fatal(err)
			}
			panel.ID, panel.Parent = "panel", "page"
			panel.Bounds = Rect{W: 300, H: 200}
			if err := view.Add(panel); err != nil {
				t.Fatal(err)
			}
			if err := view.OpenOverlay("panel"); err != nil {
				t.Fatal(err)
			}
			if err := view.Layout(view.Viewport); err != nil {
				t.Fatal(err)
			}
			view.PointerDown(5, 5)
			view.PointerUp(5, 5)
			live := view.byID["panel"]
			if live.Open != stays {
				t.Fatalf("open = %v after a press outside, want %v", live.Open, stays)
			}
			if stays {
				if !view.overlayKey(KeyEscape) || live.Open {
					t.Fatal("escape must still close it")
				}
			}
		})
	}
}

func TestIndeterminateProgressKeepsFramesComing(t *testing.T) {
	view := NewUI()
	view.Viewport = Rect{W: 200, H: 100}
	for _, bar := range []*Widget{{ID: "bar", Kind: ProgressKind, Indeterminate: true, Bounds: Rect{W: 100, H: 8}}, {ID: "fixed", Kind: ProgressKind, Bounds: Rect{Y: 20, W: 100, H: 8}}} {
		if err := view.Add(bar); err != nil {
			t.Fatal(err)
		}
	}
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
	if !view.clockEffectPending(view.byID["bar"]) {
		t.Fatal("an indeterminate bar would freeze")
	}
	if view.clockEffectPending(view.byID["fixed"]) {
		t.Fatal("an ordinary bar would keep the window awake")
	}
	view.ReducedMotion = true
	if view.clockEffectPending(view.byID["bar"]) {
		t.Fatal("reduced motion must hold the bar still")
	}
}
