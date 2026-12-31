package fluidui

import (
	"fmt"
	"slices"
	"testing"
)

// slotReuse mounts three clickable notes, then replaces the first with a new note
// of the same shape. The new note takes the first note's slot, and its widgets are
// the first note's, patched in place.
type slotReuse struct {
	view    *UI
	rows    Ref[[]listNote]
	clicked []string
}

const reusedItem = "notes:row:0:note"

func newSlotReuse(t *testing.T) *slotReuse {
	t.Helper()
	s := &slotReuse{rows: NewProperty(someNotes(3))}
	s.view = listView(t, idList("notes", s.rows, func(n listNote) Element {
		return idFlexRow("row", idItem("note", n.Title).OnClick(func() { s.clicked = append(s.clicked, n.ID) })).Height(Px(60))
	}).Key(noteKey).Element)
	return s
}

func (s *slotReuse) replaceFirst(t *testing.T) {
	t.Helper()
	before := s.view.byID[reusedItem]
	notes := someNotes(3)
	notes[0] = listNote{ID: "new", Title: "New note"}
	s.rows.Set(notes)
	layoutTwice(t, s.view)
	if after := s.view.byID[reusedItem]; after != before || after.Text != "New note" {
		t.Fatalf("the new note did not take the first note's widgets: %p %p %q", before, after, after.Text)
	}
}

// A screen reader asks for a control by the ID it was given. A request for the
// note that went must not press the note that took its slot, and the new note
// can be pressed by its own ID.
func TestAScreenReaderRequestStaysWithTheRowItWasFor(t *testing.T) {
	s := newSlotReuse(t)
	gone := accessibleNode(t, s.view, reusedItem).ID
	s.replaceFirst(t)

	if s.view.PerformAccessibilityAction(gone, AccessibilityActivate) || len(s.clicked) != 0 {
		t.Fatalf("a request for the note that went pressed %v", s.clicked)
	}
	node := accessibleNode(t, s.view, reusedItem)
	if node.ID == gone {
		t.Fatal("the new note has the ID of the note that went")
	}
	if !s.view.PerformAccessibilityAction(node.ID, AccessibilityActivate) || !slices.Equal(s.clicked, []string{"new"}) {
		t.Fatalf("the new note's own request pressed %v", s.clicked)
	}
}

// A press on a note that goes before the button is let up is not a click on the
// note that takes its slot, though the pointer is let up over it.
func TestAPressStaysWithTheRowItWasMadeOn(t *testing.T) {
	s := newSlotReuse(t)
	b := s.view.worldBounds(s.view.byID[reusedItem])
	x, y := b.X+b.W/2, b.Y+b.H/2
	s.view.PointerDown(x, y)
	s.replaceFirst(t)
	s.view.PointerUp(x, y)
	if len(s.clicked) != 0 {
		t.Fatalf("a press on the note that went clicked %v", s.clicked)
	}

	s.view.PointerDown(x, y)
	s.view.PointerUp(x, y)
	if !slices.Equal(s.clicked, []string{"new"}) {
		t.Fatalf("a press on the new note clicked %v", s.clicked)
	}
}

// The pointer's hover on the row that went is not shown on the row that came, until
// the pointer moves over it.
func TestAHoverStaysWithTheRowItWasOn(t *testing.T) {
	s := newSlotReuse(t)
	b := s.view.worldBounds(s.view.byID[reusedItem])
	x, y := b.X+b.W/2, b.Y+b.H/2
	s.view.PointerMove(x, y)
	if s.view.hover != reusedItem {
		t.Fatalf("hovering %q, want the first note", s.view.hover)
	}
	s.replaceFirst(t)
	if s.view.hover == reusedItem {
		t.Fatal("the new note is shown hovered before the pointer moved over it")
	}
	s.view.PointerMove(x, y+1)
	if s.view.hover != reusedItem {
		t.Fatalf("hovering %q, want the new note", s.view.hover)
	}
}

// OnRemove observes one incarnation of a widget. A slot that shows another row
// ends the incarnation of the row it showed, as replacing the row would.
func TestARowThatLeavesItsSlotIsRemovedForOnRemove(t *testing.T) {
	s := newSlotReuse(t)
	removed := 0
	if _, err := s.view.OnRemove(reusedItem, func() { removed++ }); err != nil {
		t.Fatal(err)
	}
	s.replaceFirst(t)
	if removed != 1 {
		t.Fatalf("OnRemove ran %d times for the note that went, want 1", removed)
	}
}

// dragNotes mounts a source to drag outside the list, and three notes to drag or drop
// on, and records which note heard each drag event.
func dragNotes(t *testing.T) (*slotReuse, *[]string) {
	t.Helper()
	s := &slotReuse{rows: NewProperty(someNotes(3))}
	var heard []string
	s.view = NewUI()
	renderer, err := newTestRenderer(800, 600, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	s.view.MeasureWidget = renderer.MeasureWidget
	s.view.Viewport = Rect{W: 800, H: 600}
	source := idText("source", "Drag me").Height(Px(40))
	source.Widget.Draggable, source.Widget.DragType, source.Widget.DragData = true, "note", "payload"
	list := idList("notes", s.rows, func(n listNote) Element {
		item := idItem("note", n.Title)
		item.Widget.Draggable, item.Widget.DragType, item.Widget.DragData = true, "note", n.ID
		item.Widget.DropTypes = []string{"note"}
		item.Widget.OnEvent = func(e Event) {
			if drag, ok := e.Value.(DragEvent); ok && e.Type != DragOver {
				heard = append(heard, fmt.Sprintf("%s %s cancelled=%v", n.ID, e.Type, drag.Cancelled))
			}
		}
		return idFlexRow("row", item).Height(Px(60))
	}).Key(noteKey).Element
	if err := s.view.AddTree(idFlexColumn("page", source, list).Size(800, 600)); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, s.view)
	return s, &heard
}

// A slot takes another row whenever a row scrolls out of view, so a drag held over
// the list goes on when the row under it leaves its slot. The row that went hears
// the drag leave, and the row that came hears it arrive.
func TestADragOverAListOutlastsTheRowUnderIt(t *testing.T) {
	s, heard := dragNotes(t)
	from := s.view.worldBounds(s.view.byID["source"])
	over := s.view.worldBounds(s.view.byID[reusedItem])
	x, y := over.X+over.W/2, over.Y+over.H/2
	s.view.PointerDown(from.X+5, from.Y+from.H/2)
	s.view.PointerMove(x, y)
	if state, active := s.view.DragState(); !active || state.Target != reusedItem {
		t.Fatalf("the drag is not over the first note: %+v, %v", state, active)
	}
	s.replaceFirst(t)
	if _, active := s.view.DragState(); !active {
		t.Fatal("the drag ended when the note under it left its slot")
	}
	s.view.PointerMove(x, y+1)
	want := []string{"n0 drag-enter cancelled=false", "n0 drag-leave cancelled=false", "new drag-enter cancelled=false"}
	if !slices.Equal(*heard, want) {
		t.Fatalf("heard %q, want %q", *heard, want)
	}
	if state, active := s.view.DragState(); !active || state.Target != reusedItem {
		t.Fatalf("the drag is not over the new note: %+v, %v", state, active)
	}
}

// A drag from a row that goes is cancelled, as it would be if the row were removed,
// and the row that takes its slot hears nothing of it.
func TestADragFromARowThatGoesIsCancelled(t *testing.T) {
	s, heard := dragNotes(t)
	from := s.view.worldBounds(s.view.byID[reusedItem])
	s.view.PointerDown(from.X+5, from.Y+from.H/2)
	s.view.PointerMove(from.X+5, from.Y+from.H/2+100)
	if state, active := s.view.DragState(); !active || state.Source != reusedItem {
		t.Fatalf("no drag from the first note: %+v, %v", state, active)
	}
	*heard = nil
	s.replaceFirst(t)
	if _, active := s.view.DragState(); active {
		t.Fatal("the drag outlived the note it came from")
	}
	if want := []string{"n0 drag-end cancelled=true"}; !slices.Equal(*heard, want) {
		t.Fatalf("heard %q, want %q", *heard, want)
	}
}
