package fluidui

import "testing"

// A Badge's Aside is muted words after its pill, in the same row. The pill keeps the
// size its text gives it, as tall as without the words; layout makes the Badge wider
// by the words and a gap, so the next item moves along, and moves back when the words
// go. In right-to-left text the pill is at the end and the words before it.
func TestBadgeAsideKeepsItsPill(t *testing.T) {
	r := testRenderer(t, 420, 60)
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	row := &Widget{ID: "row", Kind: FlexKind, Flex: &FlexStyle{Direction: Row, Gap: 12, Width: Px(420), Height: Px(60), AlignItems: AlignCenter}}
	badge := &Widget{ID: "badge", Parent: "row", Kind: BadgeKind, Text: "—", Variant: Outline}
	next := &Widget{ID: "next", Parent: "row", Kind: BadgeKind, Text: "Next"}
	for _, w := range []*Widget{row, badge, next} {
		addWidget(t, ui, w)
	}
	lay := func() {
		t.Helper()
		if err := ui.Layout(Rect{W: 420, H: 60}); err != nil {
			t.Fatal(err)
		}
	}
	lay()
	plain, nextX := badge.Bounds, next.Bounds.X
	if got := r.badgePill(badge, plain); got != plain {
		t.Fatalf("with no Aside the pill is %+v, want its bounds %+v", got, plain)
	}

	badge.Aside = "Choose a project"
	lay()
	words, _ := r.Measure(badge.Aside, badgeLabelStyle.fontSize, badgeAsideWeight)
	room := badgeAsideGap + words
	if b := badge.Bounds; b.H != plain.H || b.Y != plain.Y || b.W < plain.W+room-.5 || b.W > plain.W+room+.5 {
		t.Fatalf("with an Aside the Badge is %+v; want %+v wider by %.1f and as tall", b, plain, room)
	}
	if pill := r.badgePill(badge, badge.Bounds); pill.X != plain.X || pill.W < plain.W-.5 || pill.W > plain.W+.5 || pill.H != plain.H {
		t.Fatalf("with an Aside the pill is %+v; want the plain Badge's %+v", pill, plain)
	}
	if got := next.Bounds.X; got < nextX+room-.5 || got > nextX+room+.5 {
		t.Fatalf("the next item is at %.1f, want %.1f past its %.1f", got, room, nextX)
	}

	// Stretched wider, the pill takes the extra width, as without words; too
	// narrow, it keeps its own width and the words give way.
	wide := Rect{W: plain.W + room + 40, H: plain.H}
	if pill := r.badgePill(badge, wide); pill.W < plain.W+39.5 || pill.W > plain.W+40.5 {
		t.Fatalf("stretched to %.1f the pill is %+v", wide.W, pill)
	}
	if pill := r.badgePill(badge, Rect{W: plain.W + 4, H: plain.H}); pill.W < plain.W-.5 || pill.W > plain.W+.5 {
		t.Fatalf("too narrow for its words the pill is %+v, want %.1f wide", pill, plain.W)
	}

	badge.Direction = RightToLeft
	if pill := r.badgePill(badge, badge.Bounds); pill.X < badge.Bounds.X+badge.Bounds.W-plain.W-.5 || pill.X > badge.Bounds.X+badge.Bounds.W-plain.W+.5 {
		t.Fatalf("right to left the pill is %+v in %+v; want it at the end", pill, badge.Bounds)
	}
	badge.Direction = ""

	// Drawing it paints both, and does not fail when the words have no room.
	ui.Draw(r)
	r.badgeWidget(badge, Rect{W: plain.W, H: plain.H})

	badge.Aside = ""
	lay()
	if badge.Bounds != plain || next.Bounds.X != nextX {
		t.Fatalf("without its Aside again the Badge is %+v and the next item at %.1f; want %+v and %.1f", badge.Bounds, next.Bounds.X, plain, nextX)
	}
}

// A Badge given a 120px pill measures as the pill plus its Aside and the gap while it
// says words, draws the pill 120 wide at the start of its bounds, and measures 120
// once it says none.
func TestBadgePillWidthKeepsThePill(t *testing.T) {
	r := testRenderer(t, 400, 40)
	w := &Widget{ID: "b", Kind: BadgeKind, Text: "—", PillWidth: 120, Aside: "Choose a project"}
	width, _ := r.measureLabelWidget(w)
	room := r.badgeAsideRoom(w)
	if room <= badgeAsideGap || width < 120+room-.5 || width > 120+room+.5 {
		t.Fatalf("waiting the badge measures %.1f with %.1f of words; want 120 and the words", width, room)
	}
	if pill := r.badgePill(w, Rect{W: width, H: 22}); pill.W < 119.5 || pill.W > 120.5 || pill.X != 0 {
		t.Errorf("waiting the pill is drawn at %+v, want 120 wide at the start", pill)
	}
	w.Aside = ""
	if width, _ := r.measureLabelWidget(w); width < 119.5 || width > 120.5 {
		t.Errorf("chosen the badge measures %.1f, want 120", width)
	}
	if pill := r.badgePill(w, Rect{W: 120, H: 22}); pill.W != 120 {
		t.Errorf("chosen the pill is %.1f wide, want 120", pill.W)
	}
	plain := &Widget{ID: "p", Kind: BadgeKind, Text: "—", Aside: "Choose a project"}
	if width, _ := r.measureLabelWidget(plain); width >= 120+room {
		t.Errorf("a badge with no pill width measures %.1f", width)
	}
}
