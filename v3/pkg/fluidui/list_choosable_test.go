package fluidui

import (
	"strings"
	"testing"
)

// A list whose rows include headings, as a grouped table's do, can say which rows can
// be chosen. Tab lands on the first of those, the arrow keys, Home, End and typing
// pass over the headings, a press on a heading chooses nothing, and a heading is not
// announced as a row that can be selected.
func TestAListPassesOverTheRowsThatCannotBeChosen(t *testing.T) {
	notes := NewProperty([]listNote{
		{ID: "h:A", Title: "Heading A"}, {ID: "a1", Title: "Apple"}, {ID: "a2", Title: "Apricot"},
		{ID: "h:B", Title: "Heading B"}, {ID: "b1", Title: "Banana"},
	})
	chosen := NewProperty(listNote{})
	heading := func(n listNote) bool { return strings.HasPrefix(n.ID, "h:") }
	view := listView(t, idList("l", notes, noteRow).Key(noteKey).Select(chosen).Choosable(func(n listNote) bool { return !heading(n) }).Element)
	pool := view.mustPool("l")
	press := func(key Key) {
		t.Helper()
		if err := view.KeyDownWithModifiers(key, Modifiers{}); err != nil {
			t.Fatal(err)
		}
		layoutTwice(t, view)
	}
	focused := func() string {
		t.Helper()
		slot := pool.focusedSlot()
		if slot == nil {
			t.Fatalf("no row has focus: %q", view.Focused())
		}
		return notes.Get()[slot.index].ID
	}
	press(KeyTab)
	if got := focused(); got != "a1" {
		t.Fatalf("Tab went to %s, not the first row that can be chosen", got)
	}
	for _, step := range []struct {
		key        Key
		want, says string
	}{
		{KeyDown, "a2", "Down"},
		{KeyDown, "b1", "Down past the heading"},
		{KeyDown, "b1", "Down at the end"},
		{KeyUp, "a2", "Up past the heading"},
		{KeyUp, "a1", "Up"},
		{KeyUp, "a1", "Up below the first heading"},
		{KeyEnd, "b1", "End"},
		{KeyHome, "a1", "Home past the first heading"},
	} {
		press(step.key)
		if got := focused(); got != step.want || chosen.Get().ID != step.want {
			t.Fatalf("%s: focus on %s and %q chosen, want %s", step.says, got, chosen.Get().ID, step.want)
		}
	}
	view.TextInput("h")
	layoutTwice(t, view)
	if chosen.Get().ID != "a1" {
		t.Fatalf("typing a heading's first letter chose %q", chosen.Get().ID)
	}

	// A press on a heading chooses nothing; a press on a row chooses it.
	slotOf := func(id string) *rowSlot {
		t.Helper()
		for i, note := range notes.Get() {
			if note.ID == id {
				if slot := pool.slotAt(i); slot != nil {
					return slot
				}
			}
		}
		t.Fatalf("no slot shows %s", id)
		return nil
	}
	pressOn := func(id string) {
		t.Helper()
		bounds, ok := view.Bounds(slotOf(id).root.ID)
		if !ok {
			t.Fatalf("%s has no bounds", id)
		}
		view.PointerDown(bounds.X+bounds.W-4, bounds.Y+bounds.H/2)
		view.PointerUp(bounds.X+bounds.W-4, bounds.Y+bounds.H/2)
		layoutTwice(t, view)
	}
	pressOn("h:B")
	if chosen.Get().ID != "a1" {
		t.Fatalf("a press on a heading chose %q", chosen.Get().ID)
	}
	pressOn("b1")
	if chosen.Get().ID != "b1" {
		t.Fatalf("a press on Banana chose %q", chosen.Get().ID)
	}

	for _, id := range []string{"h:A", "a1"} {
		node, ok := view.accessibilityNode(slotOf(id).root)
		if !ok {
			t.Fatalf("%s has no accessibility node", id)
		}
		if selectable := node.Actions&AccessibilitySelect != 0; selectable == heading(listNote{ID: id}) {
			t.Fatalf("%s is announced selectable %v", id, selectable)
		}
	}
}
