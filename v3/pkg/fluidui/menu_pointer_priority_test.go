package fluidui

import (
	"fmt"
	"testing"
)

func TestMenuPointerTakesPriorityOverUnderlyingLabel(t *testing.T) {
	for _, kind := range []Kind{SelectKind, DropdownKind, ContextMenuKind} {
		for _, releaseOnly := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/release-only-%t", kind, releaseOnly), func(t *testing.T) {
				app := NewUI()
				menu := &Widget{ID: "menu", Kind: kind, Bounds: Rect{20, 20, 140, 32}, Choice: "first", Options: []SelectOption{{Value: "first", Label: "First"}, {Value: "second", Label: "Second"}}}
				addWidget(t, app, menu)
				checkbox := &Widget{ID: "under", Kind: CheckboxKind, Bounds: Rect{300, 20, 16, 16}}
				addWidget(t, app, checkbox)
				label := idNewLabel("under-label", "Underlying control").For(checkbox.ID)
				if err := app.AddTree(label); err != nil {
					t.Fatal(err)
				}
				var err error
				open := func() {
					t.Helper()
					switch kind {
					case SelectKind:
						err = app.OpenSelect(menu.ID)
					case DropdownKind:
						err = app.OpenMenu(menu.ID)
					case ContextMenuKind:
						err = app.OpenContextMenu(menu.ID, 20, 60)
					}
					if err != nil {
						t.Fatal(err)
					}
				}
				open()
				row := menuOptionRow(app.menuPanelBounds(0), menu.Options, 1, 0)
				label.Widget.Bounds = row
				if releaseOnly {
					label.Widget.Bounds.X += row.W / 2
					label.Widget.Bounds.W /= 2
				}
				changes := 0
				menu.OnEvent = func(e Event) {
					if e.Type == Change || e.Type == Click {
						changes++
					}
				}
				x, y := row.X+8, row.Y+row.H/2
				app.PointerMove(x, y)
				if app.selectMenu.active != 1 {
					t.Fatal("underlying label stole menu hover")
				}
				app.PointerDown(x, y)
				app.Update(0)
				if releaseOnly {
					x = row.X + row.W - 8
					app.PointerMove(x, y)
				}
				app.PointerUp(x, y)
				if app.selectMenu != nil || changes != 1 {
					t.Fatalf("menu click lost: open=%t events=%d", app.selectMenu != nil, changes)
				}
				if checkbox.Checked {
					t.Fatal("menu click activated the underlying label")
				}
				if kind == SelectKind && menu.Choice != "second" {
					t.Fatal("select did not commit")
				}

				// An outside press dismisses the menu without activating an underlying label.
				open()
				label.Widget.Bounds = Rect{350, 100, 100, 24}
				app.PointerDown(360, 110)
				app.PointerUp(360, 110)
				if app.selectMenu != nil || checkbox.Checked {
					t.Fatal("outside dismissal leaked through to label")
				}

				// A cancelled menu press cannot become a label release.
				open()
				label.Widget.Bounds = row
				app.PointerDown(row.X+8, y)
				app.CancelPointer()
				app.PointerUp(row.X+8, y)
				if app.selectMenu == nil || changes != 1 || checkbox.Checked {
					t.Fatal("cancelled menu press activated a control")
				}
			})
		}
	}
}

// A popover over a label linked to a switch takes a press on it, as it does one
// anywhere else, and stays open.
func TestPopoverOverALinkedLabelTakesThePress(t *testing.T) {
	app := NewUI()
	addWidget(t, app, &Widget{ID: "dialog", Kind: DialogKind, Bounds: Rect{0, 0, 400, 300}})
	addWidget(t, app, &Widget{ID: "switch", Parent: "dialog", Kind: SwitchKind, Bounds: Rect{340, 100, 40, 24}})
	label := idNewLabel("label", "Values beside the code").For("switch")
	label.Widget.Parent, label.Widget.Bounds = "dialog", Rect{20, 100, 300, 24}
	if err := app.AddTree(label); err != nil {
		t.Fatal(err)
	}
	if err := app.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	pressed := 0
	addWidget(t, app, &Widget{ID: "pop", Parent: "dialog", Kind: PopoverKind, Bounds: Rect{10, 60, 200, 120}})
	addWidget(t, app, &Widget{ID: "pad", Parent: "pop", Kind: CustomKind, Bounds: Rect{10, 30, 180, 60}, OnPointer: func(e PointerEvent) bool {
		if e.Phase == PointerPress {
			pressed++
		}
		return true
	}})
	if err := app.OpenOverlay("pop"); err != nil {
		t.Fatal(err)
	}
	app.Update(0)
	app.PointerDown(60, 112)
	app.PointerUp(60, 112)
	if app.byID["switch"].Checked {
		t.Fatal("the label under the popover turned its switch on")
	}
	if pressed != 1 || !app.byID["pop"].Open {
		t.Fatalf("the popover lost the press: pressed=%d open=%t", pressed, app.byID["pop"].Open)
	}
	// Where nothing covers it, the label still turns its switch on.
	app.PointerDown(260, 112)
	app.PointerUp(260, 112)
	if !app.byID["switch"].Checked {
		t.Fatal("the label no longer turns its switch on")
	}
}
