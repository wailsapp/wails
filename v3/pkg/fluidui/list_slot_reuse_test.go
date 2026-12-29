package fluidui

import (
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
