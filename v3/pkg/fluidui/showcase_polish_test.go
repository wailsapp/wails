package fluidui

import "testing"

func TestToggleGroupSegmentsAttachByDefault(t *testing.T) {
	build := func(spaced bool) *UI {
		ui := NewUI()
		root := idNewToggleGroup("g", ToggleGroupProps{Spaced: spaced, Options: []Choice{{Value: "a", Text: "A"}, {Value: "b", Text: "B"}, {Value: "c", Text: "C"}}})
		if err := ui.AddTree(root); err != nil {
			t.Fatal(err)
		}
		return ui
	}
	ui := build(false)
	first, middle, last := ui.toggleGroupShape(ui.byID["g::a"]), ui.toggleGroupShape(ui.byID["g::b"]), ui.toggleGroupShape(ui.byID["g::c"])
	if first.SquareTopLeft || !first.SquareTopRight || !middle.SquareTopLeft || !middle.SquareTopRight || !last.SquareTopLeft || last.SquareTopRight {
		t.Fatalf("only the outer ends may be rounded: %+v %+v %+v", first, middle, last)
	}
	if got := build(true); got.toggleGroupShape(got.byID["g::b"]) != (controlShape{}) {
		t.Fatal("a spaced group keeps every segment fully rounded")
	}
}

func TestLabelForTogglesCheckbox(t *testing.T) {
	ui := NewUI()
	r, _ := gpuRoutingRenderer(t, 480, 400, 1, NeutralDark())
	ui.MeasureWidget = r.MeasureWidget
	if err := ui.AddTree(idNewFlex("row", FlexStyle{Direction: Row, Gap: 8},
		idNewCheckbox("box", CheckboxProps{}), idNewLabel("text", "Accept").For("box"))); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 100)
	clickElement(t, ui, "text")
	if !ui.byID["box"].Checked {
		t.Fatal("pressing the label did not check the checkbox")
	}
}

func TestLabelForShowsPointerUnlessDisabled(t *testing.T) {
	ui := NewUI()
	r, _ := gpuRoutingRenderer(t, 480, 400, 1, NeutralDark())
	ui.MeasureWidget = r.MeasureWidget
	if err := ui.AddTree(idNewFlex("row", FlexStyle{Direction: Row, Gap: 8},
		idNewCheckbox("box", CheckboxProps{}), idNewLabel("linked", "Accept").For("box"), idNewLabel("plain", "Plain"))); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 100)
	hover := func(id string) Cursor {
		b := ui.worldBounds(ui.byID[id])
		ui.PointerMove(b.X+b.W/2, b.Y+b.H/2)
		return ui.Cursor()
	}
	if got := hover("linked"); got != CursorPointer {
		t.Fatalf("linked label cursor = %v", got)
	}
	if got := hover("plain"); got != CursorDefault {
		t.Fatalf("plain label cursor = %v", got)
	}
	ui.byID["box"].Disabled = true
	if got := hover("linked"); got != CursorDefault {
		t.Fatalf("label of a disabled control cursor = %v", got)
	}
}

func TestTextareaResizeIsOptIn(t *testing.T) {
	if idNewTextarea("a", TextareaProps{}).Widget.AllowResize {
		t.Fatal("textareas must not be resizable by default")
	}
	if !idNewTextarea("b", TextareaProps{Resizable: true}).Widget.AllowResize || !idTextarea("c").Resizable().Widget.AllowResize {
		t.Fatal("Resizable did not enable the grip")
	}
}

func TestToneRecoloursBadgeAndRestoresTheme(t *testing.T) {
	r, _ := gpuRoutingRenderer(t, 200, 100, 1, NeutralLight())
	ui := NewUI()
	w := idNewBadge("b", "ok", Default).Tone(ToneSuccess).Widget
	before := r.Theme
	restore := ui.applyTone(r, w)
	if r.Theme.Primary != toneColors[ToneSuccess][0] {
		t.Fatalf("badge primary %v is not the success tone", r.Theme.Primary)
	}
	restore()
	if r.Theme != before {
		t.Fatal("theme was not restored after painting a toned widget")
	}
	custom := idNewBadge("c", "x", Default).Tone(ToneSuccess).Color(RGB(0x123456)).Widget
	if c, _ := custom.accent(Theme{}); c != RGB(0x123456) {
		t.Fatal("Color must override Tone")
	}
}

func TestSnapLayoutSkipsTweensOnce(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "w"}
	ui.SnapLayout()
	if got := ui.layoutTransition(w); got != (Transition{}) {
		t.Fatal("SnapLayout must remove layout tweening for the pass")
	}
}
