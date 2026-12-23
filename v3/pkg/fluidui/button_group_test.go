package fluidui

import (
	"reflect"
	"testing"
)

func testButtonGroup(t *testing.T, vertical bool) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	group := &Widget{ID: "group", Kind: ButtonGroupKind, Bounds: Rect{10, 20, 0, 0}, ButtonGroup: &ButtonGroupOptions{Vertical: vertical}}
	addWidget(t, ui, group)
	for _, id := range []string{"first", "middle", "last"} {
		addWidget(t, ui, &Widget{ID: id, Parent: group.ID, Kind: ButtonKind, Bounds: Rect{W: 60, H: 36}, Text: id, Variant: Outline})
	}
	if err := ui.Layout(Rect{0, 0, 500, 300}); err != nil {
		t.Fatal(err)
	}
	return ui, group
}

func TestButtonGroupLayoutAndResizeBothOrientations(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(map[bool]string{false: "horizontal", true: "vertical"}[vertical], func(t *testing.T) {
			ui, group := testButtonGroup(t, vertical)
			want := Rect{10, 20, 180, 36}
			if vertical {
				want.W, want.H = 60, 108
			}
			if group.Bounds != want {
				t.Fatalf("group bounds = %+v, want %+v", group.Bounds, want)
			}
			for i, id := range []string{"first", "middle", "last"} {
				wantChild := Rect{float64(i) * 60, 0, 60, 36}
				if vertical {
					wantChild.X, wantChild.Y = 0, float64(i)*36
				}
				if got := ui.byID[id].Bounds; got != wantChild {
					t.Fatalf("%s bounds = %+v, want %+v", id, got, wantChild)
				}
			}
			if err := ui.Layout(Rect{0, 0, 900, 700}); err != nil {
				t.Fatal(err)
			}
			if group.Bounds != want {
				t.Fatalf("window resize stretched fit-content group: %+v", group.Bounds)
			}
			middle := ui.buttonGroupShape(ui.byID["middle"])
			if !middle.SquareTopLeft || !middle.SquareTopRight || !middle.SquareBottomLeft || !middle.SquareBottomRight {
				t.Fatalf("middle corners are not square: %+v", middle)
			}
			if middle.NoTopBorder != vertical || middle.NoLeftBorder == vertical {
				t.Fatalf("wrong omitted leading border: %+v", middle)
			}
		})
	}
}

func TestButtonGroupNestedGapAndHiddenEdge(t *testing.T) {
	ui := NewUI()
	outer := &Widget{ID: "outer", Kind: ButtonGroupKind}
	addWidget(t, ui, outer)
	for _, id := range []string{"a", "b"} {
		addWidget(t, ui, &Widget{ID: id, Parent: outer.ID, Kind: ButtonGroupKind})
		for _, suffix := range []string{"first", "last"} {
			addWidget(t, ui, &Widget{ID: id + suffix, Parent: id, Kind: ButtonKind, Bounds: Rect{W: 40, H: 36}})
		}
	}
	if err := ui.Layout(Rect{0, 0, 300, 200}); err != nil {
		t.Fatal(err)
	}
	if outer.Bounds.W != 168 || ui.byID["b"].Bounds.X != 88 {
		t.Fatalf("nested groups did not receive 8px gap: %+v, %+v", outer.Bounds, ui.byID["b"].Bounds)
	}
	ui.byID["afirst"].Hidden = true
	if err := ui.Layout(Rect{0, 0, 300, 200}); err != nil {
		t.Fatal(err)
	}
	if shape := ui.buttonGroupShape(ui.byID["alast"]); shape != (controlShape{}) {
		t.Fatalf("only visible child lost its outside corners: %+v", shape)
	}
	if outer.Bounds.W != 128 {
		t.Fatalf("hidden child retained layout width: %+v", outer.Bounds)
	}
}

func TestButtonGroupPointerKeyboardAndCancellation(t *testing.T) {
	ui, group := testButtonGroup(t, false)
	ui.byID["middle"].Disabled = true
	var clicks []string
	ui.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks = append(clicks, e.ID)
		}
	}
	ui.PointerDown(30, 35)
	ui.CancelPointer()
	ui.PointerUp(30, 35)
	ui.PointerDown(30, 35)
	ui.PointerUp(150, 35)
	if len(clicks) != 0 {
		t.Fatalf("cancelled or cross-button release activated: %v", clicks)
	}
	ui.PointerDown(150, 35)
	ui.PointerUp(150, 35)
	ui.KeyDown(KeyTab, true)
	if ui.focused != "first" {
		t.Fatalf("Tab did not skip disabled sibling/group: %s", ui.focused)
	}
	ui.KeyDown(KeySpace, false)
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyEnter, false)
	if !reflect.DeepEqual(clicks, []string{"last", "first", "last"}) {
		t.Fatalf("individual button events = %v", clicks)
	}
	group.Disabled = true
	ui.KeyDown(KeyEnter, false)
	ui.PointerDown(30, 35)
	ui.PointerUp(30, 35)
	if len(clicks) != 3 {
		t.Fatalf("disabled ancestor still permits activation: %v", clicks)
	}
}

func TestButtonGroupCompositionPreservesInputEditing(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "group", Kind: ButtonGroupKind, Flex: &FlexStyle{Width: Px(260)}})
	addWidget(t, ui, &Widget{ID: "prefix", Parent: "group", Kind: ButtonGroupTextKind, Text: "$", Bounds: Rect{W: 30, H: 22}})
	input := &Widget{ID: "input", Parent: "group", Kind: InputKind, Text: "12", Bounds: Rect{W: 80, H: 36}}
	addWidget(t, ui, input)
	addWidget(t, ui, &Widget{ID: "separator", Parent: "group", Kind: ButtonGroupSeparatorKind})
	addWidget(t, ui, &Widget{ID: "apply", Parent: "group", Kind: ButtonKind, Text: "Apply", Bounds: Rect{W: 50, H: 36}})
	if err := ui.Layout(Rect{0, 0, 300, 200}); err != nil {
		t.Fatal(err)
	}
	if input.Bounds.W != 179 || ui.byID["prefix"].Bounds.H != 36 || ui.byID["separator"].Bounds != (Rect{209, 0, 1, 36}) {
		t.Fatalf("composition did not stretch input and separator: input=%+v, prefix=%+v, separator=%+v", input.Bounds, ui.byID["prefix"].Bounds, ui.byID["separator"].Bounds)
	}
	ui.KeyDown(KeyTab, false)
	if ui.focused != input.ID {
		t.Fatalf("text part consumed keyboard focus: %s", ui.focused)
	}
	ui.KeyDown(KeyEnd, false)
	ui.TextInput("3")
	if input.Text != "123" {
		t.Fatalf("group intercepted text editing: %q", input.Text)
	}
	ui.KeyDown(KeyTab, false)
	if ui.focused != "apply" {
		t.Fatalf("separator consumed keyboard focus: %s", ui.focused)
	}
}

func TestButtonGroupSelectCompositionRetainsPopupKeyboardAndEvents(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "group", Kind: ButtonGroupKind, Bounds: Rect{X: 12, Y: 16}})
	addWidget(t, ui, &Widget{ID: "action", Parent: "group", Kind: ButtonKind, Bounds: Rect{W: 48, H: 36}})
	choice := &Widget{ID: "format", Parent: "group", Kind: SelectKind, Bounds: Rect{W: 100, H: 36}, Choice: "png", Options: []SelectOption{
		{Value: "png", Label: "PNG"}, {Value: "jpeg", Label: "JPEG", Disabled: true}, {Value: "svg", Label: "SVG"},
	}}
	addWidget(t, ui, choice)
	if err := ui.Layout(Rect{0, 0, 320, 240}); err != nil {
		t.Fatal(err)
	}
	var changes []Event
	ui.OnEvent = func(e Event) {
		if e.Type == Change {
			changes = append(changes, e)
		}
	}
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyTab, false)
	if ui.focused != choice.ID {
		t.Fatalf("grouped select missing from Tab order: %s", ui.focused)
	}
	ui.KeyDown(KeyEnter, false)
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyEnter, false)
	if choice.Choice != "svg" || ui.focused != choice.ID || ui.selectMenu != nil {
		t.Fatalf("grouped select failed commit: choice=%s focus=%s menu=%+v", choice.Choice, ui.focused, ui.selectMenu)
	}
	if !reflect.DeepEqual(changes, []Event{{Type: Change, ID: choice.ID, Value: "svg"}}) {
		t.Fatalf("grouped select events: %+v", changes)
	}
	ui.KeyDown(KeyEnter, false)
	ui.KeyDown(KeyHome, false)
	ui.KeyDown(KeyEscape, false)
	if choice.Choice != "svg" {
		t.Fatal("Escape committed grouped select's tentative choice")
	}
	ui.PointerDown(80, 32)
	ui.PointerUp(80, 32)
	if ui.selectMenu == nil || ui.selectMenu.owner != choice.ID {
		t.Fatal("joined select bounds did not receive pointer activation")
	}
}
