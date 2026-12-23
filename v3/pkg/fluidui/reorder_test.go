package fluidui

import (
	"slices"
	"testing"
)

func reorderRow(t *testing.T, widths ...float64) (*UI, []string) {
	t.Helper()
	u := NewUI()
	if err := u.Add(&Widget{ID: "row", Kind: FlexKind, Flex: &FlexStyle{Direction: Row, Width: Px(1000), Height: Px(100)}}); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i, width := range widths {
		id := string(rune('a' + i))
		ids = append(ids, id)
		if err := u.Add(&Widget{ID: id, Parent: "row", Kind: FlexKind, Flex: &FlexStyle{Width: Px(width), Height: Px(100), NoShrink: true}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := u.Layout(Rect{W: 1000, H: 100}); err != nil {
		t.Fatal(err)
	}
	return u, ids
}

func TestReorderMovesItemsAsThePointerStartsToCrossThem(t *testing.T) {
	u, ids := reorderRow(t, 100, 100, 100)
	r, err := u.BeginReorder("a", ids, ReorderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.End()
	r.Over(50, 50)
	if r.Over(115, 50) {
		t.Fatal("b moved with the pointer 15% into it")
	}
	if !r.Over(130, 50) {
		t.Fatal("b stayed with the pointer 30% into it")
	}
	if got := r.Order(); !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Fatalf("order is %v", got)
	}
	if got := u.laidOutScreenBounds(u.byID["b"]); got.X != 0 {
		t.Fatalf("b was laid out at %v", got.X)
	}
	if r.Index() != 1 || !r.Moved() {
		t.Fatalf("index %d, moved %v", r.Index(), r.Moved())
	}
}

// Swapping with something bigger leaves the pointer over it, on the other side.
func TestReorderSettlesWithAnItemLargerThanTheOneDragged(t *testing.T) {
	u, ids := reorderRow(t, 50, 400)
	r, err := u.BeginReorder("a", ids, ReorderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.End()
	r.Over(25, 50)
	if !r.Over(160, 50) {
		t.Fatal("b stayed")
	}
	swaps := 0
	for x := 160.; x < 300; x += 3 { // and on in the same direction, a pixel at a time
		if r.Over(x, 50) {
			swaps++
		}
	}
	if swaps != 0 {
		t.Fatalf("it flipped %d times going one way", swaps)
	}
	if r.Over(294, 50) {
		t.Fatal("it flipped back within the travel distance")
	}
	if !r.Over(120, 50) {
		t.Fatal("going back did not undo the swap")
	}
}

// Nothing arrives while the pointer is over the item it is dragging, so the first event
// can already be well into the next one.
func TestReorderMovesOnTheFirstEventItHears(t *testing.T) {
	u, ids := reorderRow(t, 100, 100, 100)
	r, err := u.BeginReorder("a", ids, ReorderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.End()
	if !r.Over(135, 50) {
		t.Fatal("b stayed")
	}
}

func TestReorderIgnoresAPointerHeadingAway(t *testing.T) {
	rects := []Rect{{0, 0, 100, 100}, {100, 0, 100, 100}}
	if got := reorderTarget(rects, 0, [2]float64{150, 50}, [2]float64{190, 50}, .25, 8, nil); got != -1 {
		t.Fatalf("got %d", got)
	}
}

func TestReorderAcrossLinesUsesTheVerticalWay(t *testing.T) {
	rects := []Rect{{0, 0, 100, 40}, {110, 0, 100, 40}, {0, 50, 100, 40}}
	if got := reorderTarget(rects, 0, [2]float64{50, 55}, [2]float64{50, 20}, .25, 8, nil); got != -1 {
		t.Fatalf("12%% into the next line moved it: %d", got)
	}
	if got := reorderTarget(rects, 0, [2]float64{50, 65}, [2]float64{50, 20}, .25, 8, nil); got != 2 {
		t.Fatalf("got %d", got)
	}
}

func TestReorderGoesThroughWhatCanBeDroppedInto(t *testing.T) {
	rects := []Rect{{0, 0, 100, 100}, {100, 0, 100, 100}}
	container := func(int) bool { return true }
	from := [2]float64{50, 50}
	if got := reorderTarget(rects, 0, [2]float64{150, 50}, from, .25, 8, container); got != -1 {
		t.Fatalf("the middle of a container moved it: %d", got)
	}
	if got := reorderTarget(rects, 0, [2]float64{180, 50}, from, .25, 8, container); got != 1 {
		t.Fatalf("near the far side: %d", got)
	}
}

func TestReorderEndPutsEverythingBack(t *testing.T) {
	u, ids := reorderRow(t, 100, 100, 100)
	before := slices.Clone(u.widgets)
	r, err := u.BeginReorder("a", ids, ReorderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if u.byID["a"].Opacity == nil {
		t.Fatal("the dragged item does not show as a place")
	}
	r.Over(50, 50)
	r.Over(250, 50)
	if !r.Moved() {
		t.Fatal("nothing moved")
	}
	r.End()
	if !slices.Equal(u.widgets, before) {
		t.Fatal("the widgets stayed rearranged")
	}
	if u.byID["a"].Opacity != nil {
		t.Fatal("the dragged item stayed faint")
	}
	if r.Over(250, 50) {
		t.Fatal("an ended reorder moved")
	}
	if got, _ := u.Bounds("a"); got.X != 0 && u.byID["a"].Bounds.X != 0 {
		t.Fatalf("a is at %v", u.byID["a"].Bounds.X)
	}
}

func TestReorderRestoreCanStartAgain(t *testing.T) {
	u, ids := reorderRow(t, 100, 100, 100)
	r, err := u.BeginReorder("a", ids, ReorderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.End()
	r.Over(50, 50)
	r.Over(130, 50)
	r.Restore()
	if r.Moved() {
		t.Fatal("still moved")
	}
	r.Over(50, 50)
	if !r.Over(130, 50) {
		t.Fatal("it did not start again")
	}
}

func TestReorderTakesTheWidgetsAboutOverPresentedBounds(t *testing.T) {
	u, ids := reorderRow(t, 100, 100, 100)
	u.Motion = DefaultMotion()
	r, err := u.BeginReorder("a", ids, ReorderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.End()
	r.Over(50, 50)
	r.Over(130, 50)
	u.AnimationTime += .02
	u.StepEffects()
	b := u.byID["b"]
	if b.Bounds.X != 0 {
		t.Fatalf("b's target is %v", b.Bounds.X)
	}
	if got := u.presentationBounds(b).X; got <= 0 || got >= 100 {
		t.Fatalf("b should be on its way, and shows at %v", got)
	}
	// Its target is what decides, wherever it is showing.
	if got := u.laidOutScreenBounds(b).X; got != 0 {
		t.Fatalf("laid out at %v", got)
	}
}

func TestReducedMotionReordersInOneFrame(t *testing.T) {
	u, ids := reorderRow(t, 100, 100, 100)
	u.ReducedMotion = true
	r, err := u.BeginReorder("a", ids, ReorderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.End()
	r.Over(50, 50)
	r.Over(130, 50)
	u.AnimationTime += .016
	u.StepEffects()
	if got := u.presentationBounds(u.byID["b"]).X; got != 0 {
		t.Fatalf("b shows at %v", got)
	}
}

// A grid laid out as rows of cells, so its items have different parents.
func TestReorderMovesItemsBetweenParents(t *testing.T) {
	u := NewUI()
	add := func(w *Widget) {
		t.Helper()
		if err := u.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	add(&Widget{ID: "grid", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Px(200), Height: Px(200)}})
	add(&Widget{ID: "top", Parent: "grid", Kind: FlexKind, Flex: &FlexStyle{Direction: Row, Height: Px(100), NoShrink: true}})
	add(&Widget{ID: "bottom", Parent: "grid", Kind: FlexKind, Flex: &FlexStyle{Direction: Row, Height: Px(100), NoShrink: true}})
	for i, parent := range []string{"top", "top", "bottom", "bottom"} {
		add(&Widget{ID: string(rune('a' + i)), Parent: parent, Kind: FlexKind, Flex: &FlexStyle{Width: Px(100), Height: Px(100)}})
	}
	if err := u.Layout(Rect{W: 200, H: 200}); err != nil {
		t.Fatal(err)
	}
	r, err := u.BeginReorder("a", []string{"a", "b", "c", "d"}, ReorderOptions{})
	if err != nil {
		t.Fatal(err)
	}
	r.Over(50, 50)
	if !r.Over(50, 140) {
		t.Fatal("the cell below stayed")
	}
	if got := r.Order(); !slices.Equal(got, []string{"b", "c", "a", "d"}) {
		t.Fatalf("order is %v", got)
	}
	if u.byID["c"].Parent != "top" || u.byID["a"].Parent != "bottom" {
		t.Fatalf("parents: c in %s, a in %s", u.byID["c"].Parent, u.byID["a"].Parent)
	}
	if got := u.laidOutScreenBounds(u.byID["c"]); got.X != 100 || got.Y != 0 {
		t.Fatalf("c went to %+v", got)
	}
	r.End()
	if u.byID["c"].Parent != "bottom" || u.byID["a"].Parent != "top" {
		t.Fatal("the parents stayed changed")
	}
}

func TestBeginReorderRefusesWhatItCannotMove(t *testing.T) {
	u, ids := reorderRow(t, 100, 100)
	for name, attempt := range map[string]func() error{
		"not an item": func() error { _, err := u.BeginReorder("row", ids, ReorderOptions{}); return err },
		"unknown":     func() error { _, err := u.BeginReorder("a", []string{"a", "zz"}, ReorderOptions{}); return err },
		"twice":       func() error { _, err := u.BeginReorder("a", []string{"a", "a"}, ReorderOptions{}); return err },
	} {
		if attempt() == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
}
