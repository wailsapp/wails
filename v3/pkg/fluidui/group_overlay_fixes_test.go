package fluidui

import "testing"

// joinsSkin records the Joins each control is painted with, then leaves the
// painting to the built-in look.
type joinsSkin struct {
	sizedSkin
	seen map[string]Joins
}

func (s *joinsSkin) PaintControl(_ *Renderer, w *Widget, cs ControlState) bool {
	s.seen[w.ID] = cs.Joins
	return false
}

// TestSkinsLearnWhereGroupedControlsJoin holds that a skin painting a button
// group's buttons is told which sides meet a neighbour, so it can square them.
func TestSkinsLearnWhereGroupedControlsJoin(t *testing.T) {
	skin := &joinsSkin{seen: map[string]Joins{}}
	view := NewUI()
	view.SetSkin(skin)
	if err := view.AddTree(NewFlex("root", FlexStyle{Direction: Column, Gap: 8},
		NewButtonGroup("row", ButtonGroupOptions{},
			NewButton("a", "A", ButtonProps{}), NewButton("b", "B", ButtonProps{}), NewButton("c", "C", ButtonProps{})),
		NewButtonGroup("column", ButtonGroupOptions{Vertical: true},
			NewButton("top", "Top", ButtonProps{}), NewButton("bottom", "Bottom", ButtonProps{})),
		NewButton("alone", "Alone", ButtonProps{}))); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	r, err := newTestRenderer(400, 400, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	view.Draw(r)
	for id, want := range map[string]Joins{
		"a": {Right: true}, "b": {Left: true, Right: true}, "c": {Left: true},
		"top": {Bottom: true}, "bottom": {Top: true},
		"alone": {},
	} {
		if got, ok := skin.seen[id]; !ok || got != want {
			t.Errorf("%s: joins %+v (painted %v), want %+v", id, got, ok, want)
		}
	}
}

func TestPaintJoinedLeavesAnUnjoinedBodyAlone(t *testing.T) {
	r, err := newTestRenderer(100, 100, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	b := Rect{X: 10, Y: 10, W: 40, H: 20}
	calls := 0
	r.PaintJoined(b, 6, 4, Joins{}, func(got Rect, radius float64) {
		calls++
		if got != b || radius != 6 {
			t.Errorf("drew %+v at radius %v, want %+v at 6", got, radius, b)
		}
	})
	if calls != 1 {
		t.Fatalf("drew %d times, want once", calls)
	}
	square := 0
	r.PaintJoined(b, 6, 4, Joins{Left: true}, func(got Rect, radius float64) {
		if got.X != b.X-1 || got.W != b.W+1 {
			t.Errorf("joined on the left, the body is %+v: it should reach a pixel past %+v", got, b)
		}
		if radius == 0 {
			square++
		}
	})
	if square != 2 {
		t.Fatalf("%d corners square, want the two on the joined side", square)
	}
}

// TestAFieldWithNoErrorKeepsItsControlsInvalid holds that a field only adds
// invalidity: an input given Invalid stays invalid inside a field with no Error.
func TestAFieldWithNoErrorKeepsItsControlsInvalid(t *testing.T) {
	view := testUI(t,
		NewField("plain", FieldProps{Label: "Name"}, NewInput("own", InputProps{Invalid: true})),
		NewField("checked", FieldProps{Label: "Email", Error: "Not an address"}, NewInput("given", InputProps{})))
	for _, id := range []string{"own", "given"} {
		if w, _ := view.Lookup(id); w == nil || !w.Invalid {
			t.Errorf("%s is not invalid", id)
		}
	}
}

// TestPopoverAndSheetStackChildrenUnderTheirHeader holds that a titled popover's
// and sheet's ordinary children start below the title and description.
func TestPopoverAndSheetStackChildrenUnderTheirHeader(t *testing.T) {
	popover := NewPopover("pop", PopoverProps{Title: "Size", Description: "Set it."}, NewInput("w", InputProps{}), NewInput("h", InputProps{}))
	if len(popover.Children) != 1 || popover.Children[0].Widget.ID != "pop::content" || popover.Children[0].Widget.Bounds.Y < 70 {
		t.Fatalf("popover children %+v: want one column below the description", popover.Children)
	}
	placed := NewPopover("placed", PopoverProps{Title: "Size"}, NewInput("x", InputProps{}).WithBounds(Rect{X: 5, Y: 5}))
	if len(placed.Children) != 1 || placed.Children[0].Widget.ID != "x" {
		t.Fatalf("a child placed with Bounds was moved: %+v", placed.Children)
	}

	sheet := NewSheet("sheet", SheetProps{Title: "Settings"},
		NewInput("name", InputProps{}),
		NewFlex("footer", FlexStyle{Gap: 8}, NewButton("save", "Save", ButtonProps{})))
	if sheet.Widget.Sheet.ContentID != "sheet::content" || sheet.Widget.Sheet.FooterID != "footer" {
		t.Fatalf("sheet content %q footer %q: want the input in sheet::content and the button row as the footer",
			sheet.Widget.Sheet.ContentID, sheet.Widget.Sheet.FooterID)
	}
	view := testUI(t, sheet)
	if err := view.OpenOverlay("sheet"); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 700}); err != nil {
		t.Fatal(err)
	}
	if view.Focused() != "name" {
		t.Fatalf("focus went to %q on opening, want the first input", view.Focused())
	}
}

func TestAToastWithNoActionOutlinesItsDismiss(t *testing.T) {
	if dismissVariant(ToastOptions{}) != Outline || dismissVariant(ToastOptions{OnAction: func() {}}) != Ghost {
		t.Fatal("Dismiss should be outlined alone and quiet beside an action")
	}
}
