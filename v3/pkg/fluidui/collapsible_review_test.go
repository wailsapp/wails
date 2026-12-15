package fluidui

import "testing"

func TestCollapsibleReviewCancelsSpecializedPointerCaptures(t *testing.T) {
	for _, kind := range []Kind{ScrollAreaKind, CarouselKind, ResizableKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui, root, _ := testCollapsible(t)
			child := &Widget{ID: "interactive", Kind: kind, Parent: "content", Bounds: Rect{W: 280, H: 100}, Flex: &FlexStyle{Height: Px(100), NoShrink: true}}
			if kind == ScrollAreaKind {
				child.ContentHeight = 800
			}
			addWidget(t, ui, child)
			if kind == CarouselKind || kind == ResizableKind {
				addWidget(t, ui, &Widget{ID: "a", Kind: FlexKind, Parent: child.ID})
				addWidget(t, ui, &Widget{ID: "b", Kind: FlexKind, Parent: child.ID})
			}
			if err := ui.Layout(ui.Viewport); err != nil {
				t.Fatal(err)
			}
			b := ui.worldBounds(child)
			x, y := b.X+b.W/2, b.Y+b.H/2
			switch kind {
			case ScrollAreaKind:
				_, thumb, ok := ui.scrollBar(child, false)
				if !ok {
					t.Fatal("missing fixture scrollbar")
				}
				x, y = thumb.X+thumb.W/2, thumb.Y+thumb.H/2
			case ResizableKind:
				handle, _ := ui.Bounds(resizableHandleID(child, 0))
				x, y = handle.X+handle.W/2, handle.Y+handle.H/2
			}
			ui.PointerDown(x, y)
			captured := func() bool {
				switch kind {
				case ScrollAreaKind:
					return ui.scrollDrag != nil
				case CarouselKind:
					return ui.carouselDrag != nil
				default:
					return ui.resizableDrag != nil
				}
			}
			if !captured() {
				t.Fatal("fixture did not start specialized capture")
			}
			if err := ui.SetCollapsibleOpen(root.ID, false); err != nil {
				t.Fatal(err)
			}
			if captured() {
				t.Fatal("closing content retained its specialized pointer capture")
			}
		})
	}
}

func TestCollapsibleReviewCallbackReopenDoesNotEmitStaleState(t *testing.T) {
	ui, root, field := testCollapsible(t)
	addWidget(t, ui, &Widget{ID: "owned", Kind: PopoverKind, Bounds: Rect{330, 30, 150, 100}})
	addWidget(t, ui, &Widget{ID: "owned-input", Kind: InputKind, Parent: "owned", Bounds: Rect{10, 10, 100, 36}})
	ui.setFocus(field, true)
	if err := ui.OpenOverlay("owned"); err != nil {
		t.Fatal(err)
	}
	var events []bool
	root.OnEvent = func(e Event) {
		if e.Type == OpenChange {
			events = append(events, e.Value.(bool))
		}
	}
	ui.byID["owned"].OnEvent = func(e Event) {
		if e.Type == OpenChange && !e.Value.(bool) {
			if err := ui.SetCollapsibleOpen(root.ID, true); err != nil {
				t.Error(err)
			}
		}
	}
	if err := ui.SetCollapsibleOpen(root.ID, false); err != nil {
		t.Fatal(err)
	}
	if !root.Open {
		t.Fatal("close callback did not reopen collapsible")
	}
	if len(events) == 0 || events[len(events)-1] != root.Open {
		t.Fatalf("final OpenChange is stale: actual Open=%v events=%v", root.Open, events)
	}
}

func TestCollapsibleReviewCallbackOpenedPopupKeepsFocus(t *testing.T) {
	ui, root, field := testCollapsible(t)
	for _, id := range []string{"owned", "other"} {
		addWidget(t, ui, &Widget{ID: id, Kind: PopoverKind, Bounds: Rect{330, 30, 150, 100}})
		addWidget(t, ui, &Widget{ID: id + "-input", Kind: InputKind, Parent: id, Bounds: Rect{10, 10, 100, 36}})
	}
	ui.setFocus(field, true)
	if err := ui.OpenOverlay("owned"); err != nil {
		t.Fatal(err)
	}
	ui.byID["owned"].OnEvent = func(e Event) {
		if e.Type == OpenChange && !e.Value.(bool) {
			if err := ui.OpenOverlay("other"); err != nil {
				t.Error(err)
			}
		}
	}
	if err := ui.SetCollapsibleOpen(root.ID, false); err != nil {
		t.Fatal(err)
	}
	if !ui.byID["other"].Open || ui.focused != "other-input" {
		t.Fatalf("closing content overwrote callback-created popup focus: other Open=%v focus=%q", ui.byID["other"].Open, ui.focused)
	}
}
