package fluidui

import (
	"math"
	"reflect"
	"testing"
)

func TestScrollClippingAndUpdatedEventCoordinates(t *testing.T) {
	ui := NewUI()
	area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{10, 20, 200, 100}, Variant: Outline, ContentHeight: 400}
	addWidget(t, ui, area)
	button := &Widget{ID: "button", Kind: ButtonKind, Parent: "area", Bounds: Rect{10, 150, 80, 36}}
	addWidget(t, ui, button)
	clicks := 0
	button.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	area.OnEvent = func(e Event) {
		if e.Type == Scroll && e.Value != (ScrollOffset{area.ScrollX, area.ScrollY}) {
			t.Fatal("scroll callback saw stale offsets")
		}
	}
	// A child outside its ancestor's viewport cannot receive pointer input.
	ui.PointerDown(30, 180)
	ui.PointerUp(30, 180)
	if clicks != 0 {
		t.Fatal("clipped child was clickable")
	}
	ui.Wheel(30, 30, 0, 120)
	ui.StepScroll(1)
	b, ok := ui.Bounds("button")
	if !ok || b != (Rect{21, 51, 80, 36}) {
		t.Fatalf("scrolled bounds: %+v", b)
	}
	ui.PointerDown(30, 60)
	ui.PointerUp(30, 60)
	if clicks != 1 {
		t.Fatalf("visible child clicks: %d", clicks)
	}
	if err := ui.ScrollTo("area", math.Inf(1), 0); err == nil {
		t.Fatal("accepted infinite offset")
	}
	if err := ui.ScrollTo("area", 900, 900); err != nil {
		t.Fatal(err)
	}
	if area.ScrollX != 0 || area.ScrollY != 302 {
		t.Fatalf("unclamped offsets: %g,%g", area.ScrollX, area.ScrollY)
	}
}

func TestNestedWheelAndScrollbarCapture(t *testing.T) {
	ui := NewUI()
	outer := &Widget{ID: "outer", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 220, 180}, ContentHeight: 500}
	inner := &Widget{ID: "inner", Kind: ScrollAreaKind, Parent: "outer", Bounds: Rect{10, 10, 180, 100}, ContentHeight: 400}
	addWidget(t, ui, outer)
	addWidget(t, ui, inner)
	ui.Wheel(20, 20, 0, 500)
	ui.StepScroll(1)
	if inner.ScrollY != 300 || outer.ScrollY != 0 {
		t.Fatal("wheel did not prioritize inner area")
	}
	ui.Wheel(20, 20, 0, 40)
	ui.StepScroll(1)
	if outer.ScrollY != 40 {
		t.Fatal("wheel did not bubble at inner edge")
	}
	_ = ui.ScrollTo("outer", 0, 0)
	_ = ui.ScrollTo("inner", 0, 0)
	_, thumb, ok := ui.scrollBar(inner, false)
	if !ok {
		t.Fatal("missing scrollbar")
	}
	ui.PointerDown(thumb.X+3, thumb.Y+3)
	ui.PointerMove(1000, 1000)
	ui.PointerUp(1000, 1000)
	if inner.ScrollY != 300 {
		t.Fatal("thumb drag stopped outside area")
	}
	ui.KeyDown(KeyHome, false)
	ui.KeyDown(KeyPageDown, false)
	ui.StepScroll(1)
	if inner.ScrollY != 100 {
		t.Fatalf("keyboard scroll %g", inner.ScrollY)
	}
}

func TestFocusScrollsChildIntoViewAndInheritsAvailability(t *testing.T) {
	ui := NewUI()
	area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 200, 100}, ContentHeight: 400}
	addWidget(t, ui, area)
	addWidget(t, ui, &Widget{ID: "child", Kind: ButtonKind, Parent: "area", Bounds: Rect{10, 250, 80, 36}})
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyTab, false)
	if ui.focused != "child" || area.ScrollY != 190 {
		t.Fatalf("focus=%s scroll=%g", ui.focused, area.ScrollY)
	}
	area.Disabled = true
	if ui.available(ui.byID["child"]) {
		t.Fatal("child ignored disabled parent")
	}
	area.Disabled = false
	area.Hidden = true
	if ui.available(ui.byID["child"]) {
		t.Fatal("child ignored hidden parent")
	}
	if err := ui.Add(&Widget{ID: "bad", Kind: ButtonKind, Parent: "missing", Bounds: Rect{0, 0, 80, 36}}); err == nil {
		t.Fatal("missing parent accepted")
	}
}

func TestDialogTrapDismissalAndFocusRestoration(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "trigger", Kind: ButtonKind, Bounds: Rect{0, 0, 80, 36}, Trigger: "dialog"})
	d := &Widget{ID: "dialog", Kind: DialogKind, Bounds: Rect{100, 100, 300, 200}}
	addWidget(t, ui, d)
	addWidget(t, ui, &Widget{ID: "field", Kind: InputKind, Parent: "dialog", Bounds: Rect{20, 40, 200, 36}})
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyEnter, false)
	if !d.Open || ui.focused != "field" {
		t.Fatalf("open=%v focus=%s", d.Open, ui.focused)
	}
	for i := 0; i < 5; i++ {
		ui.KeyDown(KeyTab, false)
		if !ui.descendant(ui.byID[ui.focused], "dialog") {
			t.Fatal("modal focus escaped")
		}
	}
	ui.KeyDown(KeyEscape, false)
	if d.Open || ui.focused != "trigger" {
		t.Fatal("Escape did not dismiss and restore focus")
	}
	_ = ui.OpenOverlay("dialog")
	ui.PointerDown(20, 20)
	ui.PointerUp(20, 20)
	if d.Open {
		t.Fatal("outside click activated underlying trigger")
	}
}

func TestPopoverChildrenAndDropdownCheckableEvents(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "p", Kind: PopoverKind, Bounds: Rect{100, 50, 250, 180}})
	field := &Widget{ID: "field", Kind: InputKind, Parent: "p", Bounds: Rect{10, 20, 200, 36}}
	addWidget(t, ui, field)
	_ = ui.OpenOverlay("p")
	ui.TextInput("Go")
	if field.Text != "Go" {
		t.Fatal("popover child did not receive editing")
	}
	_ = ui.CloseOverlay("p")
	if ui.available(field) {
		t.Fatal("closed popover child remains available")
	}
	menu := &Widget{ID: "menu", Kind: DropdownKind, Bounds: Rect{0, 0, 150, 36}, Options: []SelectOption{{Kind: MenuLabel, Label: "Settings"}, {Kind: MenuCheckbox, Value: "enabled", Label: "Enabled"}, {Kind: MenuRadio, Group: "plan", Value: "one", Label: "One", Checked: true}, {Kind: MenuRadio, Group: "plan", Value: "two", Label: "Two"}}}
	addWidget(t, ui, menu)
	var changes []any
	menu.OnEvent = func(e Event) {
		if e.Type == Change {
			changes = append(changes, e.Value)
		}
	}
	_ = ui.OpenMenu("menu")
	ui.KeyDown(KeyEnter, false)
	if !menu.Options[1].Checked || ui.selectMenu == nil {
		t.Fatal("checkbox did not toggle and keep its menu open")
	}
	ui.KeyDown(KeyEnd, false)
	ui.KeyDown(KeyEnter, false)
	if menu.Options[2].Checked || !menu.Options[3].Checked {
		t.Fatal("radio selection was not exclusive")
	}
	want := []any{MenuChange{Value: "enabled", Checked: true}, MenuChange{Value: "two", Group: "plan", Checked: true}}
	if !reflect.DeepEqual(changes, want) {
		t.Fatalf("menu changes: %#v", changes)
	}
}

func TestTooltipEscapeAndHiddenOverlayParent(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "tip", Kind: ButtonKind, Bounds: Rect{0, 0, 100, 36}, Tooltip: "Help"})
	ui.PointerMove(10, 10)
	ui.AnimationTime += tooltipHoverDelay
	if ui.tooltipOwner() == nil {
		t.Fatal("hover did not show tooltip")
	}
	ui.KeyDown(KeyEscape, false)
	ui.PointerMove(10, 10)
	if ui.tooltipOwner() != nil {
		t.Fatal("stationary pointer reopened dismissed tooltip")
	}
	ui.PointerMove(200, 200)
	ui.PointerMove(10, 10)
	ui.AnimationTime += tooltipHoverDelay
	if ui.tooltipOwner() == nil {
		t.Fatal("new hover did not restore tooltip")
	}
	addWidget(t, ui, &Widget{ID: "parent", Kind: DialogKind, Bounds: Rect{100, 100, 300, 200}})
	addWidget(t, ui, &Widget{ID: "child", Kind: PopoverKind, Parent: "parent", Bounds: Rect{10, 10, 100, 100}})
	if err := ui.OpenOverlay("child"); err == nil {
		t.Fatal("opened overlay beneath closed parent")
	}
}

func TestToggleGroupAndPaginationValues(t *testing.T) {
	ui := NewUI()
	for i, id := range []string{"bold", "italic"} {
		addWidget(t, ui, &Widget{ID: id, Kind: ToggleGroupKind, Group: "format", Multiple: true, Choice: id, Bounds: Rect{float64(i) * 100, 0, 90, 36}})
	}
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeySpace, false)
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeySpace, false)
	if !reflect.DeepEqual(ui.ToggleValues("format"), []string{"bold", "italic"}) {
		t.Fatal("multiple toggles did not retain both choices")
	}
	for i, id := range []string{"one", "two"} {
		addWidget(t, ui, &Widget{ID: id, Kind: PaginationKind, Group: "pages", Choice: id, Bounds: Rect{float64(i) * 100, 50, 36, 36}, Checked: i == 0})
	}
	ui.PointerDown(110, 60)
	ui.PointerUp(110, 60)
	value, ok := ui.GroupValue("pages")
	if !ok || value != "two" || ui.byID["one"].Checked {
		t.Fatal("pagination did not select one page")
	}
}

func TestLongMenuCollisionScrollAndKeyboardReveal(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{0, 0, 320, 200}
	options := make([]SelectOption, 20)
	for i := range options {
		options[i] = SelectOption{Value: string(rune('a' + i)), Label: string(rune('A' + i))}
	}
	w := &Widget{ID: "menu", Kind: SelectKind, Bounds: Rect{240, 150, 80, 36}, Options: options}
	addWidget(t, ui, w)
	if err := ui.OpenSelect("menu"); err != nil {
		t.Fatal(err)
	}
	b := ui.selectBounds(w)
	if b.Y < 0 || b.Y+b.H > 200 || b.X+b.W > 320 {
		t.Fatalf("menu escaped viewport: %+v", b)
	}
	ui.KeyDown(KeyEnd, false)
	row := ui.selectRow(b, 19)
	if row.Y < b.Y || row.Y+row.H > b.Y+b.H {
		t.Fatalf("last option was not revealed: %+v in %+v", row, b)
	}
	ui.KeyDown(KeyEnter, false)
	if w.Choice != "t" {
		t.Fatalf("committed choice %q", w.Choice)
	}
}
