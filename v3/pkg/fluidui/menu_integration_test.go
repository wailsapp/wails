package fluidui

import (
	"fmt"
	"testing"
)

func TestContextMenuKeysPrecedeResizableHandleKeys(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			ui, split := resizableFixture(t, &ResizableOptions{Vertical: vertical, KeyboardStep: 10}, 2)
			context := &Widget{ID: "context", Kind: ContextMenuKind, Bounds: Rect{0, 0, 800, 500}, Options: []SelectOption{
				{Value: "sub", Label: "Submenu", Children: []SelectOption{{Value: "child", Label: "Child"}}},
				{Value: "action", Label: "Action"},
			}}
			addWidget(t, ui, context)
			split.Parent = context.ID
			handle := ui.byID[resizableHandleID(split, 0)]
			ui.setFocus(handle, true)
			ui.KeyDown(KeyContextMenu, false)
			if ui.selectMenu == nil || ui.focused != handle.ID {
				t.Fatal("context menu failed to preserve the invoking separator's focus")
			}
			ui.KeyDown(KeyDown, false)
			if ui.selectMenu.active != 1 {
				t.Fatal("Down did not navigate the open menu")
			}
			checkPanelShares(t, ui, split, 50, 50)
			ui.KeyDown(KeyUp, false)
			if ui.selectMenu.active != 0 {
				t.Fatal("Up did not navigate the open menu")
			}
			checkPanelShares(t, ui, split, 50, 50)
			ui.KeyDown(KeyRight, false)
			if len(ui.selectMenu.levels) != 1 || ui.selectMenu.focusDepth != 1 {
				t.Fatal("Right did not enter the submenu")
			}
			checkPanelShares(t, ui, split, 50, 50)
			ui.KeyDown(KeyLeft, false)
			if len(ui.selectMenu.levels) != 0 || ui.selectMenu.focusDepth != 0 {
				t.Fatal("Left did not return to the root menu")
			}
			checkPanelShares(t, ui, split, 50, 50)
			ui.KeyDown(KeyEnd, false)
			if ui.selectMenu.active != 1 {
				t.Fatal("End did not select the last menu action")
			}
			ui.KeyDown(KeyHome, false)
			if ui.selectMenu.active != 0 {
				t.Fatal("Home did not select the first menu action")
			}
			checkPanelShares(t, ui, split, 50, 50)
			ui.KeyDown(KeyEscape, false)
			if ui.selectMenu != nil || ui.focused != handle.ID {
				t.Fatal("Escape did not dismiss the menu and retain separator focus")
			}
			if vertical {
				ui.KeyDown(KeyDown, false)
			} else {
				ui.KeyDown(KeyRight, false)
			}
			checkPanelShares(t, ui, split, 60, 40)
		})
	}
}

func TestContextMenuSpacePrecedesDraggableDescendantKeys(t *testing.T) {
	ui, context := contextFixture(t)
	context.Options = []SelectOption{{Value: "inspect", Label: "Inspect"}}
	child := &Widget{ID: "draggable-child", Parent: context.ID, Kind: ButtonKind, Bounds: Rect{10, 10, 120, 36}, Draggable: true, DragType: "card"}
	addWidget(t, ui, child)
	ui.setFocus(child, true)
	ui.KeyDown(KeyContextMenu, false)
	if ui.selectMenu == nil || ui.focused != child.ID {
		t.Fatal("context menu failed to preserve draggable child focus")
	}
	var actions, drags int
	ui.OnEvent = func(e Event) {
		if e.Type == Click && e.ID == context.ID && e.Value == "inspect" {
			actions++
		}
		if e.Type == DragStart {
			drags++
		}
	}
	ui.KeyDown(KeySpace, false)
	if _, dragging := ui.DragState(); dragging || drags != 0 || actions != 1 || ui.selectMenu != nil || ui.focused != child.ID {
		t.Fatalf("Space failed to choose the menu action: actions=%d drags=%d menu=%+v focus=%q", actions, drags, ui.selectMenu, ui.focused)
	}
	ui.KeyDown(KeySpace, false)
	if _, dragging := ui.DragState(); !dragging || drags != 1 {
		t.Fatal("Space stopped starting a drag after the menu closed")
	}
}

func TestStepMenusReportsDelayedOpening(t *testing.T) {
	ui, context := contextFixture(t)
	if ui.StepMenus() {
		t.Fatal("an absent menu reported a change")
	}
	if err := ui.OpenContextMenu(context.ID, 292, 112); err != nil {
		t.Fatal(err)
	}
	if ui.StepMenus() {
		t.Fatal("a stable menu reported a change")
	}
	ui.PointerMove(500, 270)
	ui.AnimationTime = .099
	if ui.StepMenus() || len(ui.selectMenu.levels) != 0 {
		t.Fatal("hover delay changed the visible menu before its deadline")
	}
	ui.AnimationTime = .1
	if !ui.StepMenus() || len(ui.selectMenu.levels) != 1 {
		t.Fatal("opening the delayed submenu did not report a change")
	}
	ui.AnimationTime = .2
	if ui.StepMenus() {
		t.Fatal("an already open submenu reported a change")
	}
}

func TestStepMenusReportsInvalidSubmenuRemoval(t *testing.T) {
	for _, mutation := range []string{"removed", "disabled", "children removed"} {
		t.Run(mutation, func(t *testing.T) {
			ui, context := contextFixture(t)
			context.Options = []SelectOption{{Value: "sub", Label: "Submenu", Children: []SelectOption{{Value: "child", Label: "Child"}}}}
			if err := ui.OpenContextMenu(context.ID, 292, 112); err != nil {
				t.Fatal(err)
			}
			ui.openSubmenu(0, 0, true)
			switch mutation {
			case "removed":
				context.Options = nil
			case "disabled":
				context.Options[0].Disabled = true
			case "children removed":
				context.Options[0].Children = nil
			}
			if !ui.StepMenus() || len(ui.selectMenu.levels) != 0 || ui.selectMenu.focusDepth != 0 {
				t.Fatal("removing the invalid submenu did not report a change")
			}
			if ui.StepMenus() {
				t.Fatal("an already trimmed menu reported a change")
			}
		})
	}
}

func TestStepMenusReportsScrollClamp(t *testing.T) {
	for _, nested := range []bool{false, true} {
		t.Run(fmt.Sprintf("nested=%v", nested), func(t *testing.T) {
			ui, context := contextFixture(t)
			ui.Viewport = Rect{0, 0, 400, 120}
			options := make([]SelectOption, 12)
			for i := range options {
				options[i] = SelectOption{Value: fmt.Sprint(i), Label: fmt.Sprintf("Action %02d", i)}
			}
			context.Options = options
			if nested {
				context.Options = []SelectOption{{Value: "sub", Label: "Submenu", Children: options}}
			}
			if err := ui.OpenContextMenu(context.ID, 32, 40); err != nil {
				t.Fatal(err)
			}
			depth := 0
			if nested {
				ui.openSubmenu(0, 0, true)
				depth = 1
			}
			ui.KeyDown(KeyEnd, false)
			if ui.selectMenu.panel(depth).scroll <= 0 {
				t.Fatal("fixture did not overflow its viewport")
			}
			if ui.StepMenus() {
				t.Fatal("a stable scrolled menu reported a change")
			}
			ui.Viewport = Rect{0, 0, 800, 600}
			if !ui.StepMenus() || ui.selectMenu.panel(depth).scroll != 0 {
				t.Fatal("clamping menu scroll after viewport growth did not report a change")
			}
			if ui.StepMenus() {
				t.Fatal("an already clamped menu reported a change")
			}
		})
	}
}

func TestStepMenusReportsUnavailableOwnerDismissal(t *testing.T) {
	ui, context := contextFixture(t)
	if err := ui.OpenContextMenu(context.ID, 292, 112); err != nil {
		t.Fatal(err)
	}
	var closed int
	ui.OnEvent = func(e Event) {
		if e.Type == OpenChange && e.ID == context.ID && e.Value == false {
			closed++
		}
	}
	context.Disabled = true
	if !ui.StepMenus() || ui.selectMenu != nil || closed != 1 {
		t.Fatal("dismissing a disabled menu owner did not report one change and close event")
	}
	if ui.StepMenus() || closed != 1 {
		t.Fatal("an already dismissed menu reported another change or close event")
	}
}

func TestMenuOpeningCancelsTextSelection(t *testing.T) {
	for _, invocation := range []string{"keyboard", "context API", "dropdown API"} {
		t.Run(invocation, func(t *testing.T) {
			ui, context := contextFixture(t)
			edit := &Widget{ID: "edit", Parent: context.ID, Kind: InputKind, Bounds: Rect{10, 10, 200, 36}, Text: "selection text"}
			addWidget(t, ui, edit)
			addWidget(t, ui, &Widget{ID: "dropdown", Kind: DropdownKind, Bounds: Rect{400, 20, 100, 36}, Options: []SelectOption{{Value: "action", Label: "Action"}}})
			b := ui.worldBounds(edit)
			ui.PointerDown(b.X+15, b.Y+18)
			if ui.textSelecting != edit.ID {
				t.Fatal("input press failed to start text selection")
			}
			switch invocation {
			case "keyboard":
				ui.KeyDown(KeyContextMenu, false)
			case "context API":
				if err := ui.OpenContextMenu(context.ID, 292, 112); err != nil {
					t.Fatal(err)
				}
			case "dropdown API":
				if err := ui.OpenMenu("dropdown"); err != nil {
					t.Fatal(err)
				}
			}
			if ui.selectMenu == nil {
				t.Fatal("menu failed to open")
			}
			anchor, caret, _ := ui.Selection(edit.ID)
			ui.PointerMove(b.X+150, b.Y+18)
			gotAnchor, gotCaret, _ := ui.Selection(edit.ID)
			if ui.textSelecting != "" || ui.captured != "" || anchor != gotAnchor || caret != gotCaret {
				t.Fatalf("open menu retained text capture or changed selection: capture=%q selecting=%q selection=(%d,%d) -> (%d,%d)", ui.captured, ui.textSelecting, anchor, caret, gotAnchor, gotCaret)
			}
		})
	}
}

func TestMenuOpeningCancelsOtherPointerCaptures(t *testing.T) {
	for _, dropdown := range []bool{false, true} {
		for _, capture := range []string{"button", "scrollbar", "drag", "textarea resize", "separator"} {
			t.Run(fmt.Sprintf("dropdown=%v/%s", dropdown, capture), func(t *testing.T) {
				ui, split := resizableFixture(t, nil, 2)
				context := &Widget{ID: "context", Kind: ContextMenuKind, Bounds: Rect{0, 350, 300, 130}, Options: []SelectOption{{Value: "action", Label: "Action"}}}
				addWidget(t, ui, context)
				addWidget(t, ui, &Widget{ID: "dropdown", Kind: DropdownKind, Bounds: Rect{650, 20, 100, 36}, Options: []SelectOption{{Value: "action", Label: "Action"}}})
				var verify func()
				var cancelledDrags, clicks int
				ui.OnEvent = func(e Event) {
					if e.Type == Click {
						clicks++
					}
					if e.Type == DragEnd && e.Value.(DragEvent).Cancelled {
						cancelledDrags++
					}
				}
				x, y := 30., 370.
				switch capture {
				case "button", "drag":
					button := &Widget{ID: "pressed", Parent: context.ID, Kind: ButtonKind, Bounds: Rect{10, 10, 100, 36}, Draggable: capture == "drag"}
					addWidget(t, ui, button)
					ui.PointerDown(x, y)
					if capture == "drag" {
						ui.PointerMove(x+10, y)
						if _, active := ui.DragState(); !active {
							t.Fatal("fixture did not start dragging")
						}
						verify = func() {
							if cancelledDrags != 1 {
								t.Fatalf("drag cancellation events=%d", cancelledDrags)
							}
						}
					} else if ui.captured != button.ID {
						t.Fatal("fixture did not capture button press")
					}
				case "scrollbar":
					scroll := &Widget{ID: "scroll", Parent: context.ID, Kind: ScrollAreaKind, Bounds: Rect{10, 10, 200, 100}, ContentHeight: 500}
					addWidget(t, ui, scroll)
					_, thumb, _ := ui.scrollBar(scroll, false)
					x, y = thumb.X+thumb.W/2, thumb.Y+thumb.H/2
					ui.PointerDown(x, y)
					if ui.scrollDrag == nil {
						t.Fatal("fixture did not capture scrollbar")
					}
					offset := scroll.ScrollY
					verify = func() {
						if scroll.ScrollY != offset {
							t.Fatal("menu pointer movement scrolled the underlying area")
						}
					}
				case "textarea resize":
					edit := &Widget{ID: "textarea", Parent: context.ID, Kind: TextareaKind, AllowResize: true, Bounds: Rect{10, 10, 200, 100}, Text: "Resize me"}
					addWidget(t, ui, edit)
					b := ui.worldBounds(edit)
					x, y = b.X+b.W-4, b.Y+b.H-4
					ui.PointerDown(x, y)
					if !ui.resizing {
						t.Fatal("fixture did not capture textarea resize")
					}
					verify = func() {
						if edit.Bounds.H != 100 {
							t.Fatal("menu pointer movement resized the underlying textarea")
						}
					}
				case "separator":
					b, _ := ui.Bounds(resizableHandleID(split, 0))
					x, y = b.X+b.W/2, b.Y+b.H/2
					ui.PointerDown(x, y)
					ui.PointerMove(x+60, y)
					checkPanelShares(t, ui, split, 60, 40)
					if ui.resizableDrag == nil {
						t.Fatal("fixture did not capture separator")
					}
					verify = func() { checkPanelShares(t, ui, split, 50, 50) }
				}
				if dropdown {
					if err := ui.OpenMenu("dropdown"); err != nil {
						t.Fatal(err)
					}
				} else if err := ui.OpenContextMenu(context.ID, 400, 360); err != nil {
					t.Fatal(err)
				}
				if ui.selectMenu == nil || ui.captured != "" || ui.textSelecting != "" || ui.scrollDrag != nil || ui.drag != nil || ui.resizableDrag != nil || ui.resizing {
					t.Fatal("opening a menu retained an underlying pointer capture")
				}
				ui.PointerMove(x+70, y+70)
				ui.PointerUp(x+70, y+70)
				if clicks != 0 {
					t.Fatal("opening a menu activated the captured widget")
				}
				if verify != nil {
					verify()
				}
			})
		}
	}
}

func TestMenuOpeningPreservesMenuOpenedByCancellationCallback(t *testing.T) {
	for _, capture := range []string{"drag", "separator"} {
		t.Run(capture, func(t *testing.T) {
			ui, split := resizableFixture(t, nil, 2)
			addWidget(t, ui, &Widget{ID: "requested", Kind: ContextMenuKind, Bounds: Rect{0, 350, 300, 130}, Options: []SelectOption{{Value: "requested", Label: "Requested"}}})
			addWidget(t, ui, &Widget{ID: "replacement", Kind: DropdownKind, Bounds: Rect{650, 20, 100, 36}, Options: []SelectOption{{Value: "replacement", Label: "Replacement"}}})
			if capture == "drag" {
				addWidget(t, ui, &Widget{ID: "source", Kind: ButtonKind, Bounds: Rect{10, 360, 100, 36}, Draggable: true})
				ui.PointerDown(20, 370)
				ui.PointerMove(30, 370)
			} else {
				b, _ := ui.Bounds(resizableHandleID(split, 0))
				x, y := b.X+b.W/2, b.Y+b.H/2
				ui.PointerDown(x, y)
				ui.PointerMove(x+60, y)
				checkPanelShares(t, ui, split, 60, 40)
			}
			var requestedOpened, replacementOpened int
			ui.OnEvent = func(e Event) {
				if e.Type == OpenChange && e.Value == true {
					if e.ID == "requested" {
						requestedOpened++
					} else if e.ID == "replacement" {
						replacementOpened++
					}
				}
				if capture == "drag" && e.Type == DragEnd || capture == "separator" && e.Type == Change && e.ID == split.ID {
					if err := ui.OpenMenu("replacement"); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err := ui.OpenContextMenu("requested", 400, 360); err != nil {
				t.Fatal(err)
			}
			if ui.selectMenu == nil || ui.selectMenu.owner != "replacement" || requestedOpened != 0 || replacementOpened != 1 {
				t.Fatalf("older request overwrote cancellation callback's menu: menu=%+v requested opens=%d replacement opens=%d", ui.selectMenu, requestedOpened, replacementOpened)
			}
			if ui.drag != nil || ui.resizableDrag != nil {
				t.Fatal("cancellation callback retained old pointer capture")
			}
		})
	}
}

func TestContextMenuPointerOpenedArrowUpSelectsLastEnabledItem(t *testing.T) {
	ui, context := contextFixture(t)
	context.Options = []SelectOption{
		{Value: "first", Label: "First"},
		{Value: "last", Label: "Last enabled"},
		{Value: "disabled", Label: "Unavailable", Disabled: true},
		{Kind: MenuSeparator},
		{Kind: MenuLabel, Label: "Section label"},
	}
	ui.SecondaryPointerDown(60, 120)
	if ui.selectMenu == nil || ui.selectMenu.active != -1 {
		t.Fatal("pointer invocation should start without a highlighted item")
	}
	ui.KeyDown(KeyUp, false)
	if ui.selectMenu.active != 1 {
		t.Fatalf("Up did not highlight the final enabled item: active=%d", ui.selectMenu.active)
	}
	var selected any
	ui.OnEvent = func(e Event) {
		if e.Type == Click {
			selected = e.Value
		}
	}
	ui.KeyDown(KeyEnter, false)
	if selected != "last" || ui.selectMenu != nil {
		t.Fatalf("keyboard selection from pointer-opened menu failed: selected=%v menu=%+v", selected, ui.selectMenu)
	}
}
