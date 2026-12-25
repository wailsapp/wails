package fluidui

import (
	"math"
	"testing"
)

func testFlex(t *testing.T, style FlexStyle, children ...*Widget) *UI {
	t.Helper()
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "root", Kind: FlexKind, Flex: &style})
	for _, w := range children {
		w.Parent = "root"
		addWidget(t, ui, w)
	}
	return ui
}
func flexLeaf(id string, width, height float64, style *FlexStyle) *Widget {
	return &Widget{ID: id, Kind: ButtonKind, Bounds: Rect{W: width, H: height}, Flex: style}
}
func layoutAt(t *testing.T, ui *UI, width, height float64) {
	t.Helper()
	if err := ui.Layout(Rect{W: width, H: height}); err != nil {
		t.Fatal(err)
	}
}
func checkRect(t *testing.T, ui *UI, id string, want Rect) {
	t.Helper()
	got, ok := ui.Bounds(id)
	if !ok || math.Abs(got.X-want.X) > 1e-7 || math.Abs(got.Y-want.Y) > 1e-7 || math.Abs(got.W-want.W) > 1e-7 || math.Abs(got.H-want.H) > 1e-7 {
		t.Fatalf("%s: %+v, want %+v", id, got, want)
	}
}

func TestFlexGrowFreezeAndPartialFactors(t *testing.T) {
	ui := testFlex(t, FlexStyle{Gap: 10, AlignItems: AlignStart}, flexLeaf("a", 100, 20, &FlexStyle{Grow: 1, MaxWidth: Px(120)}), flexLeaf("b", 100, 20, &FlexStyle{Grow: 1}))
	layoutAt(t, ui, 400, 60)
	checkRect(t, ui, "a", Rect{0, 0, 120, 20})
	checkRect(t, ui, "b", Rect{130, 0, 270, 20})
	partial := testFlex(t, FlexStyle{Justify: JustifyCenter, AlignItems: AlignStart}, flexLeaf("a", 50, 20, &FlexStyle{Grow: .25}), flexLeaf("b", 50, 20, &FlexStyle{Grow: .25}))
	layoutAt(t, partial, 300, 60)
	checkRect(t, partial, "a", Rect{50, 0, 100, 20})
	checkRect(t, partial, "b", Rect{150, 0, 100, 20})
}
func TestFlexScaledShrinkAndMinimumFreeze(t *testing.T) {
	ui := testFlex(t, FlexStyle{AlignItems: AlignStart}, flexLeaf("a", 200, 20, &FlexStyle{MinWidth: Px(180), Shrink: 1}), flexLeaf("b", 100, 20, &FlexStyle{Shrink: 1}))
	layoutAt(t, ui, 240, 60)
	checkRect(t, ui, "a", Rect{0, 0, 180, 20})
	checkRect(t, ui, "b", Rect{180, 0, 60, 20})
	layoutAt(t, ui, 360, 60)
	checkRect(t, ui, "a", Rect{0, 0, 200, 20})
	checkRect(t, ui, "b", Rect{200, 0, 100, 20})
	// Every calculation starts from preferred sizes, rather than the prior layout.
	layoutAt(t, ui, 240, 60)
	checkRect(t, ui, "b", Rect{180, 0, 60, 20})
}
func TestFlexWrapReverseAndColumn(t *testing.T) {
	ui := testFlex(t, FlexStyle{Wrap: WrapReverse, Gap: 10, AlignContent: AlignStart, AlignItems: AlignStart}, flexLeaf("a", 100, 20, nil), flexLeaf("b", 100, 30, nil), flexLeaf("c", 100, 20, nil))
	layoutAt(t, ui, 220, 100)
	checkRect(t, ui, "a", Rect{0, 80, 100, 20})
	checkRect(t, ui, "b", Rect{110, 70, 100, 30})
	checkRect(t, ui, "c", Rect{0, 40, 100, 20})
	ui.byID["root"].Flex.Direction = ColumnReverse
	ui.byID["root"].Flex.Wrap = NoWrap
	layoutAt(t, ui, 220, 100)
	checkRect(t, ui, "a", Rect{0, 80, 100, 20})
	checkRect(t, ui, "b", Rect{0, 40, 100, 30})
	checkRect(t, ui, "c", Rect{0, 10, 100, 20})
}
func TestFlexPaddingPercentageAutoMarginsAndAbsolute(t *testing.T) {
	ui := testFlex(t, FlexStyle{Padding: AllEdges(10), Gap: 8, AlignItems: AlignCenter}, flexLeaf("a", 10, 20, &FlexStyle{Width: Percent(50), Height: Px(20)}), flexLeaf("b", 40, 20, &FlexStyle{AutoMargin: AutoLeft, Height: Px(20)}), flexLeaf("absolute", 10, 10, &FlexStyle{Position: Absolute, Left: Px(20), Right: Px(20), Top: Px(5), Height: Px(10)}))
	layoutAt(t, ui, 220, 80)
	checkRect(t, ui, "a", Rect{10, 30, 100, 20})
	checkRect(t, ui, "b", Rect{170, 30, 40, 20})
	checkRect(t, ui, "absolute", Rect{20, 5, 180, 10})
}
func TestFlexHiddenOrderHitTestingAndDOMFocus(t *testing.T) {
	a, b, c := flexLeaf("a", 80, 36, &FlexStyle{Order: 2}), flexLeaf("b", 80, 36, &FlexStyle{Order: 1}), flexLeaf("c", 80, 36, nil)
	c.Hidden = true
	ui := testFlex(t, FlexStyle{Gap: 10, AlignItems: AlignStart}, a, b, c)
	layoutAt(t, ui, 300, 100)
	checkRect(t, ui, "b", Rect{0, 0, 80, 36})
	checkRect(t, ui, "a", Rect{90, 0, 80, 36})
	var clicked string
	ui.OnEvent = func(e Event) {
		if e.Type == Click {
			clicked = e.ID
		}
	}
	ui.PointerDown(10, 10)
	ui.PointerUp(10, 10)
	if clicked != "b" {
		t.Fatalf("wrong visual hit: %s", clicked)
	}
	ui.setFocus(nil, false)
	ui.KeyDown(KeyTab, false)
	if ui.focused != "a" {
		t.Fatal("visual order changed logical Tab order")
	}
}
func TestNestedFlexIntrinsicWrapAndScrolledCoordinates(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 200, 80}, Variant: Outline})
	addWidget(t, ui, &Widget{ID: "content", Kind: FlexKind, Parent: "scroll", Flex: &FlexStyle{Width: Percent(100), Wrap: Wrap, Gap: 10, Padding: AllEdges(10)}})
	for _, id := range []string{"a", "b", "c"} {
		addWidget(t, ui, &Widget{ID: id, Kind: ButtonKind, Parent: "content", Flex: &FlexStyle{Width: Px(80), Height: Px(36), NoShrink: true}})
	}
	layoutAt(t, ui, 200, 80)
	checkRect(t, ui, "content", Rect{1, 1, 198, 102})
	_ = ui.ScrollTo("scroll", 0, 24)
	checkRect(t, ui, "c", Rect{11, 33, 80, 36})
	ui.byID["scroll"].Bounds.H = 150
	layoutAt(t, ui, 200, 150)
	if ui.byID["scroll"].ScrollY != 0 {
		t.Fatal("resizing did not clamp scroll offset")
	}
}
func TestFlexStyleValidation(t *testing.T) {
	for _, style := range []FlexStyle{{Gap: -1}, {Width: Px(math.NaN())}, {Grow: math.Inf(1)}, {Direction: 99}, {Padding: Edges{Left: -1}}, {Shrink: -1}} {
		ui := NewUI()
		if err := ui.Add(&Widget{ID: "bad", Kind: FlexKind, Flex: &style}); err == nil {
			t.Fatalf("accepted %+v", style)
		}
	}
	ui := testFlex(t, FlexStyle{})
	ui.byID["root"].Flex.Gap = -1
	if err := ui.Layout(Rect{W: 200, H: 100}); err == nil {
		t.Fatal("invalid runtime style accepted")
	}
}
func TestScrollRevealOversizedWidgetDoesNotOscillate(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "outer", Kind: ScrollAreaKind, Bounds: Rect{W: 200, H: 100}, ContentHeight: 500})
	addWidget(t, ui, &Widget{ID: "inner", Parent: "outer", Kind: ScrollAreaKind, Bounds: Rect{Y: 50, W: 180, H: 200}, ContentHeight: 600})
	_ = ui.ScrollTo("outer", 0, 100)
	for i := 0; i < 10; i++ {
		ui.scrollIntoView(ui.byID["inner"])
		if got := ui.byID["outer"].ScrollY; got != 100 {
			t.Fatalf("reveal %d moved a widget spanning the viewport: %g", i, got)
		}
	}
}

func TestFlexLineBreaksRespectMarginsGapAndExactFit(t *testing.T) {
	a, b, c := &flexItem{main: 4}, &flexItem{main: 3}, &flexItem{main: 1}
	a.margin.after = 1
	b.margin.before = 1
	items := []*flexItem{a, b, c}
	if lines := makeLines(nil, 10, 1, true); len(lines) != 0 {
		t.Fatal("empty container produced a line")
	}
	if lines := makeLines(items, 1, 1, false); len(lines) != 1 || len(lines[0].items) != 3 {
		t.Fatal("nowrap split an overflowing line")
	}
	lines := makeLines(items, 10, 1, true)
	if len(lines) != 2 || len(lines[0].items) != 2 || len(lines[1].items) != 1 || lines[1].items[0] != c {
		t.Fatal("incorrect break at exact fit")
	}
	lines[0].items = append(lines[0].items, a)
	if lines[1].items[0] != c {
		t.Fatal("extending a line overwrote the next line")
	}
}
