package fluidui

import "testing"

func pressCentre(t *testing.T, view *UI, id string) {
	t.Helper()
	w, ok := view.Lookup(id)
	if !ok {
		t.Fatalf("no widget %q", id)
	}
	bounds := view.screenBounds(w)
	x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
	view.PointerDown(x, y)
	view.PointerUp(x, y)
}

func fieldInARow(n listNote) Element {
	return idField("field", idInput("edit").Value(n.Title)).Label("Title")
}

func TestPressingAFieldsLabelInARowFocusesItsControl(t *testing.T) {
	notes := NewProperty(someNotes(10))
	view := listView(t, idList("l", notes, fieldInARow).Key(noteKey).Element)
	pool := view.mustPool("l")
	press := func(row int, when string) {
		t.Helper()
		slot := pool.slotAt(row)
		pressCentre(t, view, slot.root.ID+":field::label")
		if want := slot.root.ID + ":edit"; view.Focused() != want {
			t.Fatalf("%s: focus is on %q, not %q", when, view.Focused(), want)
		}
	}
	press(0, "the first row")
	press(2, "a row Tab would not reach")
	changed := someNotes(10)
	changed[1].Title = "patched"
	notes.Set(changed)
	layoutTwice(t, view)
	press(1, "a row given new values")
	notes.Set(append([]listNote{{ID: "new", Title: "New"}}, someNotes(10)...))
	layoutTwice(t, view)
	press(0, "a slot given another row")
}

func TestPressingAFieldsLabelInARowActivatesACheckbox(t *testing.T) {
	notes := NewProperty(someNotes(3))
	view := listView(t, idList("l", notes, func(listNote) Element {
		return idField("field", idCheckbox("done")).Label("Finished")
	}).Key(noteKey).Element)
	slot := view.mustPool("l").slotAt(1)
	pressCentre(t, view, slot.root.ID+":field::label")
	box, _ := view.Lookup(slot.root.ID + ":done")
	if !box.Checked {
		t.Fatal("the label should act as a press of the checkbox")
	}
}

func TestPressingAForLabelInARowFocusesItsControl(t *testing.T) {
	notes := NewProperty(someNotes(3))
	view := listView(t, idList("l", notes, func(n listNote) Element {
		return idFlexRow("row", idNewLabel("caption", "Title").For("edit"), idInput("edit").Value(n.Title))
	}).Key(noteKey).Element)
	slot := view.mustPool("l").slotAt(1)
	pressCentre(t, view, slot.root.ID+":caption")
	if want := slot.root.ID + ":edit"; view.Focused() != want {
		t.Fatalf("focus is on %q, not %q", view.Focused(), want)
	}
}

func TestSetFieldErrorInARow(t *testing.T) {
	notes := NewProperty(someNotes(3))
	view := listView(t, idList("l", notes, fieldInARow).Key(noteKey).Element)
	slot := view.mustPool("l").slotAt(1)
	if err := view.SetFieldError(slot.root.ID+":field", "Too long"); err != nil {
		t.Fatal(err)
	}
	control, _ := view.Lookup(slot.root.ID + ":edit")
	if !control.Invalid {
		t.Fatal("the control should show the error")
	}
}
