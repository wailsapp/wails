package fluidui

import "testing"

// An item that stops being pressable is only read: Enter and Space on it must not
// click it, and a list row that keeps the keyboard takes it back to itself.
func TestAnItemThatStopsBeingPressableIsNotClicked(t *testing.T) {
	rows := NewProperty(someNotes(3))
	view := listView(t, idList("notes", rows, func(n listNote) Element {
		item := idItem("note", n.Title)
		if !n.Done {
			item = item.Do(func() error { return nil })
		}
		return idFlexRow("row", item).Height(Px(60))
	}).Key(noteKey).Element)
	var clicks []string
	view.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks = append(clicks, e.ID)
		}
	}
	const item, row = "notes:row:0:note", "notes:row:0"
	tabTo(t, view, item)

	notes := someNotes(3)
	notes[0].Done = true
	rows.Set(notes)
	layoutTwice(t, view)

	if got := view.Focused(); got != row {
		t.Errorf("focused %q, want the row %q", got, row)
	}
	view.KeyDown(KeyEnter, false)
	view.KeyDown(KeySpace, false)
	for _, id := range clicks {
		if id == item {
			t.Errorf("a plain item was clicked: %v", clicks)
		}
	}
}

// The same holds outside a list, where focus stays on the item: an item that
// becomes pressable again can be used where the keyboard left it.
func TestEnterDoesNotClickAPlainItem(t *testing.T) {
	view := NewUI()
	clicks := 0
	view.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	item := idItem("item", "Report")
	item.Widget.OnEvent = func(Event) {}
	if err := view.AddTree(item); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	tabTo(t, view, "item")
	handler := item.Widget.OnEvent
	item.Widget.OnEvent = nil
	view.KeyDown(KeyEnter, false)
	view.KeyDown(KeySpace, false)
	if clicks != 0 {
		t.Errorf("a plain item was clicked %d times", clicks)
	}
	item.Widget.OnEvent = handler
	view.KeyDown(KeyEnter, false)
	if clicks != 1 {
		t.Errorf("clicked %d times once pressable again, want 1", clicks)
	}
}

func tabTo(t *testing.T, view *UI, id string) {
	t.Helper()
	for range 20 {
		if view.KeyDown(KeyTab, false); view.Focused() == id {
			return
		}
	}
	t.Fatalf("Tab never reached %q: focused %q", id, view.Focused())
}
