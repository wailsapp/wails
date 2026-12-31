package fluidui

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type listNote struct {
	ID, Title string
	Done      bool
}

func noteKey(n listNote) string { return n.ID }

func noteRow(n listNote) Element {
	return idFlexRow("row", idText("title", n.Title).Grow(1), idButton("act", "Open").Variant(Ghost)).Height(Px(40))
}

func someNotes(count int) []listNote {
	notes := make([]listNote, count)
	for i := range notes {
		notes[i] = listNote{ID: fmt.Sprint("n", i), Title: fmt.Sprint("Note ", i)}
	}
	return notes
}

// listView mounts a list in a window of 800 by 600 and lays it out.
func listView(t testing.TB, list Element) *UI {
	t.Helper()
	view := NewUI()
	renderer, err := newTestRenderer(800, 600, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	view.MeasureWidget = renderer.MeasureWidget
	view.Viewport = Rect{W: 800, H: 600}
	if err := view.AddTree(idFlexColumn("page", list).Size(800, 600)); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	return view
}

func layoutTwice(t testing.TB, view *UI) {
	t.Helper()
	for range 2 {
		view.Flush()
		if err := view.Layout(view.Viewport); err != nil {
			t.Fatal(err)
		}
		view.Update(0)
	}
}

// shownTitles lists the titles of the rows in slots, in row order.
func shownTitles(view *UI, list string) []string {
	type shown struct {
		y    float64
		text string
	}
	var rows []shown
	for _, w := range view.widgets {
		if strings.HasPrefix(w.ID, list+":row:") && strings.HasSuffix(w.ID, ":title") && view.Visible(w.ID) {
			rows = append(rows, shown{view.worldBounds(w).Y, w.Text})
		}
	}
	slices.SortFunc(rows, func(a, b shown) int { return int(a.y - b.y) })
	titles := make([]string, len(rows))
	for i, row := range rows {
		titles[i] = row.text
	}
	return titles
}

func slotOf(t *testing.T, view *UI, list, title string) *Widget {
	t.Helper()
	for _, w := range view.widgets {
		if strings.HasPrefix(w.ID, list+":row:") && strings.HasSuffix(w.ID, ":title") && w.Text == title && view.Visible(w.ID) {
			return view.parentOf(view.parentOf(w))
		}
	}
	t.Fatalf("no row showing %q in %v", title, shownTitles(view, list))
	return nil
}

func TestAListOnlyMountsWhatIsInView(t *testing.T) {
	notes := NewProperty(someNotes(10000))
	view := listView(t, idList("l", notes, noteRow).Key(noteKey).Element)
	mounted := len(view.widgets)
	if mounted > 200 {
		t.Fatalf("%d widgets for ten thousand rows", mounted)
	}
	titles := shownTitles(view, "l")
	if titles[0] != "Note 0" || len(titles) < 15 || len(titles) > 30 {
		t.Fatalf("%v", titles)
	}
	root := widget(t, view, "l")
	if root.ContentHeight < 10000*40 {
		t.Fatalf("content height %v", root.ContentHeight)
	}
}

func TestAListScrollsThroughItsRows(t *testing.T) {
	notes := NewProperty(someNotes(1000))
	view := listView(t, idList("l", notes, noteRow).Key(noteKey).Element)
	if err := view.ScrollTo("l", 0, view.mustPool("l").rowHeight*500); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	titles := shownTitles(view, "l")
	if !slices.Contains(titles, "Note 505") || slices.Contains(titles, "Note 0") {
		t.Fatalf("%v", titles)
	}
	mounted := len(view.widgets)
	if err := view.ScrollTo("l", 0, view.mustPool("l").rowHeight*200); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	if len(view.widgets) != mounted {
		t.Fatalf("scrolling added widgets: %d then %d", mounted, len(view.widgets))
	}
	if err := view.ScrollTo("l", 0, 1e9); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	if titles = shownTitles(view, "l"); titles[len(titles)-1] != "Note 999" {
		t.Fatalf("%v", titles)
	}
}

// An animated scroll reaches the renderer with no layout on the way.
func TestAScrollShowsItsRowsBeforeAnyLayout(t *testing.T) {
	notes := NewProperty(someNotes(1000))
	view := listView(t, idList("l", notes, noteRow).Key(noteKey).Element)
	if err := view.ScrollTo("l", 0, view.mustPool("l").rowHeight*500); err != nil {
		t.Fatal(err)
	}
	if titles := shownTitles(view, "l"); !slices.Contains(titles, "Note 505") {
		t.Fatalf("%v", titles)
	}
	if !view.Update(0) {
		t.Fatal("the rows' contents were left to no layout")
	}
	if view.Update(0) {
		t.Fatal("an update with nothing to do asked for a repaint")
	}
}

// A row of another shape removes widgets while StepScroll is going through them.
func TestASmoothScrollThroughRowsOfDifferentShapes(t *testing.T) {
	rows := make([]int, 60)
	for i := range rows {
		rows[i] = i
	}
	list := List(NewProperty(rows), func(i int) Element {
		cells := []Element{Text("row").ID("text")}
		if i%3 == 0 {
			cells = append(cells, Text("extra").ID("extra"))
		}
		return FlexRow(cells...)
	}).ID("l").Grow(1)
	view := NewUI()
	view.MeasureWidget = func(*Widget) (float64, float64) { return 16, 16 }
	if err := view.AddTree(FlexColumn(list).Height(Px(200))); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 200}); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		view.HandleScroll(ScrollInput{X: 20, Y: 100, DeltaY: 90})
		view.StepScroll(1.0 / 60)
	}
	if widget(t, view, "l").ScrollY == 0 {
		t.Fatal("the list did not scroll")
	}
}

func TestARowIsRealAndInteractive(t *testing.T) {
	notes := NewProperty(someNotes(100))
	var opened []string
	view := listView(t, idList("l", notes, func(n listNote) Element {
		return idFlexRow("row", idText("title", n.Title).Grow(1), idButton("act", "Open").OnClick(func() { opened = append(opened, n.ID) }))
	}).Key(noteKey).Element)
	clickWidget(t, view, slotOf(t, view, "l", "Note 3").ID+":act")
	if len(opened) != 1 || opened[0] != "n3" {
		t.Fatal(opened)
	}
	if err := view.ScrollTo("l", 0, 2000); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	clickWidget(t, view, slotOf(t, view, "l", shownTitles(view, "l")[6]).ID+":act")
	if len(opened) != 2 || opened[1] == "n3" {
		t.Fatalf("a reused slot acted on its old row: %v", opened)
	}
}

func TestAKeyedUpdateKeepsFocusStateAndScroll(t *testing.T) {
	notes := NewProperty(someNotes(1000))
	view := listView(t, idList("l", notes, func(n listNote) Element {
		return idFlexRow("row", idText("title", n.Title).Grow(1), idInput("edit").Value("start"), idCheckbox("done"))
	}).Key(noteKey).Element)
	if err := view.ScrollTo("l", 0, 4000); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	top := widget(t, view, "l").ScrollY
	row := shownTitles(view, "l")[8]
	slot := slotOf(t, view, "l", row)
	input, box := widget(t, view, slot.ID+":edit"), widget(t, view, slot.ID+":done")
	if err := view.Focus(input.ID); err != nil {
		t.Fatal(err)
	}
	view.TextInput("typed ")
	typed := input.Text
	box.Checked = true
	identity := input.accessibilityID

	// Rows arrive above, one changes, and the slice is replaced.
	changed := append(someNotes(3), notes.Get()...)
	for i := range changed[:3] {
		changed[i].ID = fmt.Sprint("new", i)
	}
	for i := range changed {
		if changed[i].Title == row {
			changed[i].Title = row + " edited"
		}
	}
	notes.Set(changed)
	layoutTwice(t, view)
	if view.Focused() != input.ID {
		t.Fatalf("focus went to %q", view.Focused())
	}
	if input.Text != typed || !box.Checked || input.accessibilityID != identity {
		t.Fatalf("the row lost its state: %q %v", input.Text, box.Checked)
	}
	if got := widget(t, view, "l").ScrollY; got != top+float64(3)*view.mustPool("l").rowHeight {
		t.Fatalf("scroll %v from %v", got, top)
	}
	if !slices.Contains(shownTitles(view, "l"), row+" edited") {
		t.Fatalf("the change did not show: %v", shownTitles(view, "l"))
	}
}

func (ui *UI) mustPool(id string) *rowPool { return controllerOf(ui.byID[id]).(*rowPool) }

func TestAFocusedRowSurvivesScrollingAway(t *testing.T) {
	notes := NewProperty(someNotes(1000))
	view := listView(t, idList("l", notes, noteRow).Key(noteKey).Element)
	slot := slotOf(t, view, "l", "Note 2")
	button := slot.ID + ":act"
	if err := view.Focus(button); err != nil {
		t.Fatal(err)
	}
	if err := view.ScrollTo("l", 0, 20000); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	if view.Focused() != button || widget(t, view, button) == nil {
		t.Fatalf("focus went to %q", view.Focused())
	}
	if view.mustPool("l").focusedSlot().key != "n2" {
		t.Fatal("the focused slot took another row")
	}
}

func TestDeletingTheFocusedRowMovesFocusToTheNext(t *testing.T) {
	notes := NewProperty(someNotes(5))
	selected := NewProperty(listNote{})
	view := listView(t, idList("l", notes, noteRow).Key(noteKey).Select(selected).Element)
	clickWidget(t, view, slotOf(t, view, "l", "Note 2").ID)
	if selected.Get().ID != "n2" {
		t.Fatalf("%+v", selected.Get())
	}
	view.Flush()
	notes.Set(slices.DeleteFunc(notes.Get(), func(n listNote) bool { return n.ID == "n2" }))
	layoutTwice(t, view)
	if selected.Get().ID != "" {
		t.Fatalf("a removed row stayed chosen: %+v", selected.Get())
	}
	if pool := view.mustPool("l"); pool.focusedSlot() == nil || pool.focusedSlot().key != "n3" {
		t.Fatalf("focus %q", view.Focused())
	}
	notes.Set(nil)
	layoutTwice(t, view)
	if view.Focused() != "" {
		t.Fatalf("focus %q on an empty list", view.Focused())
	}
}

func TestSelectHoldsTheValueAsADraft(t *testing.T) {
	notes := NewProperty(someNotes(100))
	draft := NewProperty(listNote{})
	view := listView(t, idList("l", notes, noteRow).Key(noteKey).Select(draft).Element)
	clickWidget(t, view, slotOf(t, view, "l", "Note 3").ID)
	if draft.Get().Title != "Note 3" {
		t.Fatalf("%+v", draft.Get())
	}
	view.Flush()
	if !view.mustPool("l").slotAt(3).selected {
		t.Fatal("the row is not marked")
	}
	FieldOf(Ref[listNote](draft), func(n *listNote) *string { return &n.Title }).Set("edited")
	layoutTwice(t, view)
	if !view.mustPool("l").slotAt(3).selected {
		t.Fatal("editing the draft lost the choice")
	}
	if notes.Get()[3].Title != "Note 3" {
		t.Fatal("the draft reached the rows")
	}
	changed := notes.Get()
	changed[3].Title = "Other"
	notes.Set(changed)
	layoutTwice(t, view)
	if draft.Get().Title != "edited" {
		t.Fatal("a change to the rows replaced the draft")
	}

	draft.Set(listNote{ID: "n90"})
	layoutTwice(t, view)
	if !slices.Contains(shownTitles(view, "l"), "Note 90") || !view.mustPool("l").slotAt(90).selected {
		t.Fatalf("setting the Ref did not bring the row into view: %v", shownTitles(view, "l"))
	}
	draft.Set(listNote{ID: "not-yet"})
	layoutTwice(t, view)
	if draft.Get().ID != "not-yet" {
		t.Fatal("a value with no row was replaced")
	}
}

func TestSelectCanHoldOnlyAKey(t *testing.T) {
	notes := NewProperty(someNotes(10))
	key := NewProperty("n2")
	byKey := Mapped(Ref[string](key), func(id string) listNote {
		for _, n := range notes.Get() {
			if n.ID == id {
				return n
			}
		}
		return listNote{}
	}, noteKey)
	view := listView(t, idList("l", notes, noteRow).Key(noteKey).Select(byKey).Element)
	if !view.mustPool("l").slotAt(2).selected {
		t.Fatal("the key did not choose its row")
	}
	clickWidget(t, view, slotOf(t, view, "l", "Note 5").ID)
	if key.Get() != "n5" {
		t.Fatal(key.Get())
	}
}

func TestSelectNeedsAKey(t *testing.T) {
	view := NewUI()
	err := view.AddTree(idFlexColumn("page", idList("l", NewProperty(someNotes(1)), noteRow).Select(NewProperty(listNote{})).Element))
	if err == nil || !strings.Contains(err.Error(), "Select needs Key") {
		t.Fatal(err)
	}
}

func TestListKeyboard(t *testing.T) {
	notes := NewProperty(someNotes(1000))
	notes.Set(append(notes.Get(), listNote{ID: "z", Title: "Zebra"}))
	chosen := NewProperty(listNote{})
	view := listView(t, idList("l", notes, noteRow).Key(noteKey).Select(chosen).Element)
	press := func(key Key) {
		t.Helper()
		if err := view.KeyDownWithModifiers(key, Modifiers{}); err != nil {
			t.Fatal(err)
		}
		layoutTwice(t, view)
	}
	press(KeyTab)
	pool := view.mustPool("l")
	if pool.focusedSlot() == nil || pool.focusedSlot().index != 0 {
		t.Fatalf("Tab went to %q", view.Focused())
	}
	press(KeyDown)
	press(KeyDown)
	if chosen.Get().ID != "n2" || pool.focusedSlot().index != 2 {
		t.Fatalf("%+v %q", chosen.Get(), view.Focused())
	}
	press(KeyUp)
	if chosen.Get().ID != "n1" {
		t.Fatalf("%+v", chosen.Get())
	}
	press(KeyEnd)
	if chosen.Get().ID != "z" || pool.focusedSlot().index != 1000 {
		t.Fatalf("%+v", chosen.Get())
	}
	if titles := shownTitles(view, "l"); titles[len(titles)-1] != "Zebra" {
		t.Fatalf("%v", titles)
	}
	press(KeyHome)
	if chosen.Get().ID != "n0" || widget(t, view, "l").ScrollY != 0 {
		t.Fatalf("%+v at %v", chosen.Get(), widget(t, view, "l").ScrollY)
	}
	press(KeyPageDown)
	if chosen.Get().ID == "n0" || chosen.Get().ID == "n1" {
		t.Fatalf("%+v", chosen.Get())
	}
	view.TextInput("z")
	layoutTwice(t, view)
	if chosen.Get().ID != "z" {
		t.Fatalf("type-ahead chose %+v", chosen.Get())
	}
	row := view.Focused()
	press(KeyTab) // to the button inside the row
	if view.Focused() != row+":act" {
		t.Fatalf("%q", view.Focused())
	}
	press(KeyTab) // and with nothing else to reach, back: no other row is a stop
	if view.Focused() != row {
		t.Fatalf("Tab went to %q", view.Focused())
	}
}

func TestArrowsInAFieldInARowStayInTheField(t *testing.T) {
	notes := NewProperty(someNotes(10))
	chosen := NewProperty(listNote{})
	view := listView(t, idList("l", notes, func(n listNote) Element { return idInput("edit").Value(n.Title) }).Key(noteKey).Select(chosen).Element)
	slot := view.mustPool("l").slotAt(1)
	if err := view.Focus(slot.root.ID + ":edit"); err != nil {
		t.Fatal(err)
	}
	if err := view.KeyDownWithModifiers(KeyDown, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if chosen.Get().ID != "" {
		t.Fatal("an arrow in a field moved the list")
	}
}

func TestARowOfAnotherShapeIsReplaced(t *testing.T) {
	notes := NewProperty([]listNote{{ID: "a", Title: "A"}, {ID: "b", Title: "B", Done: true}})
	view := listView(t, idList("l", notes, func(n listNote) Element {
		if n.Done {
			return idFlexRow("row", idText("title", n.Title), idNewBadge("done", "Done", Default))
		}
		return idFlexRow("row", idText("title", n.Title))
	}).Key(noteKey).Element)
	notes.Set([]listNote{{ID: "a", Title: "A", Done: true}, {ID: "b", Title: "B"}})
	layoutTwice(t, view)
	first := view.mustPool("l").slotAt(0)
	if _, ok := view.Lookup(first.root.ID + ":done"); !ok {
		t.Fatal("the row did not take its new shape")
	}
	if _, ok := view.Lookup(view.mustPool("l").slotAt(1).root.ID + ":done"); ok {
		t.Fatal("the old shape stayed")
	}
}

func TestAStatefulWidgetInARow(t *testing.T) {
	notes := NewProperty(someNotes(30))
	view := listView(t, idList("l", notes, func(n listNote) Element {
		return idFlexRow("row", idText("title", n.Title), idNewTabs("tabs", TabsProps{Items: []TabItem{{Value: "a", Text: n.Title}}}))
	}).Key(noteKey).Element)
	if err := view.ScrollTo("l", 0, 2000); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	if titles := shownTitles(view, "l"); len(titles) == 0 {
		t.Fatal("no rows")
	}
}

func TestBindingsInARowFollowTheRow(t *testing.T) {
	type counted struct {
		ID    string
		Count *Property[string]
	}
	rows := make([]counted, 100)
	for i := range rows {
		rows[i] = counted{ID: fmt.Sprint(i), Count: NewProperty(fmt.Sprint("count ", i))}
	}
	list := NewProperty(rows)
	view := listView(t, idList("l", list, func(c counted) Element {
		return idText("title", "").BindText(c.Count)
	}).Key(func(c counted) string { return c.ID }).Element)
	if err := view.ScrollTo("l", 0, 2000); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	first := view.mustPool("l").slotAt(view.mustPool("l").first)
	text := widget(t, view, first.root.ID+":title")
	index := first.index
	if text.Text != fmt.Sprint("count ", index) {
		t.Fatalf("%q in row %d", text.Text, index)
	}
	rows[0].Count.Set("changed")
	rows[index].Count.Set("live")
	view.Flush()
	if text.Text != "live" {
		t.Fatalf("a reused slot's binding: %q", text.Text)
	}
}

func TestDuplicateKeysAreReported(t *testing.T) {
	notes := NewProperty([]listNote{{ID: "a", Title: "1"}, {ID: "a", Title: "2"}})
	var failed *ActionError
	list := idList("l", notes, noteRow).Key(noteKey).Element
	view := NewUI()
	view.OnActionError = func(failure *ActionError) bool { failed = failure; return true }
	view.Viewport = Rect{W: 800, H: 600}
	if err := view.AddTree(idFlexColumn("page", list).Size(800, 600)); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	if failed == nil || !strings.Contains(failed.Error(), "two rows have the key") {
		t.Fatalf("%v", failed)
	}
	if len(shownTitles(view, "l")) != 2 {
		t.Fatalf("%v", shownTitles(view, "l"))
	}
}

func TestAListWithoutAKeyGoesByPosition(t *testing.T) {
	notes := NewProperty(someNotes(3))
	view := listView(t, idList("l", notes, noteRow).Element)
	notes.Set(someNotes(2))
	layoutTwice(t, view)
	if titles := shownTitles(view, "l"); len(titles) != 2 {
		t.Fatalf("%v", titles)
	}
	notes.Set(nil)
	layoutTwice(t, view)
	if titles := shownTitles(view, "l"); len(titles) != 0 {
		t.Fatalf("%v", titles)
	}
	notes.Set(someNotes(4))
	layoutTwice(t, view)
	if titles := shownTitles(view, "l"); len(titles) != 4 {
		t.Fatalf("%v", titles)
	}
}

func TestAListIsAccessible(t *testing.T) {
	notes := NewProperty(someNotes(100))
	chosen := NewProperty(listNote{ID: "n40"})
	view := listView(t, idList("l", notes, noteRow).Key(noteKey).Select(chosen).Element)
	var rows []AccessibilityNode
	var list AccessibilityNode
	for _, node := range view.AccessibilityTree() {
		switch node.Role {
		case AccessibilityList:
			list = node
		case AccessibilityListItem:
			rows = append(rows, node)
		}
	}
	if list.SetSize != 100 || len(rows) == 0 {
		t.Fatalf("%+v %d", list, len(rows))
	}
	selected := 0
	for i, row := range rows {
		if row.SetSize != 100 || i > 0 && row.PositionInSet != rows[i-1].PositionInSet+1 {
			t.Fatalf("%+v", row)
		}
		if row.Selected == AccessibilityTrue {
			selected++
			if row.PositionInSet != 41 {
				t.Fatalf("%+v", row)
			}
		}
	}
	if selected != 1 {
		t.Fatal(selected)
	}
}

func TestAChangeInTextScaleMeasuresRowsAgain(t *testing.T) {
	notes := NewProperty(someNotes(100))
	view := listView(t, idList("l", notes, func(n listNote) Element { return idText("title", n.Title) }).Element)
	before := view.mustPool("l").rowHeight
	view.SetTextScale(2)
	layoutTwice(t, view)
	if after := view.mustPool("l").rowHeight; after <= before {
		t.Fatalf("%v then %v", before, after)
	}
}

func TestATallerRowMakesRoom(t *testing.T) {
	notes := NewProperty([]listNote{{ID: "a", Title: "short"}, {ID: "b", Title: "tall", Done: true}})
	view := listView(t, idList("l", notes, func(n listNote) Element {
		if n.Done {
			return idFlexColumn("row", idText("title", n.Title), idText("more", "second line"))
		}
		return idFlexColumn("row", idText("title", n.Title))
	}).Key(noteKey).Element)
	pool := view.mustPool("l")
	single := widget(t, view, pool.slotAt(0).root.ID+":title").Bounds.H
	if pool.rowHeight < 2*single {
		t.Fatalf("rows of %v for two lines of %v", pool.rowHeight, single)
	}
	if bounds := pool.slotAt(1).root.Bounds; bounds.Y != pool.rowHeight || bounds.H != pool.rowHeight {
		t.Fatalf("%+v", bounds)
	}
}

// longNote is a title that wraps in a list as narrow as one before its first layout,
// and fits on one line in a window 800 wide.
const longNote = "A note whose title runs on for a good many words"

// Rows are measured before a list's first layout, at a stand-in width, where a long
// title wraps. The list measures them again at the width it is laid out at, and again
// whenever that changes, so a row is as tall as it is at the list's own width.
func TestRowsTakeTheHeightOfTheListsWidth(t *testing.T) {
	notes := NewProperty([]listNote{{ID: "a", Title: longNote}, {ID: "b", Title: longNote}, {ID: "c", Title: longNote}})
	view := NewUI()
	renderer, err := newTestRenderer(800, 600, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	view.MeasureWidget = renderer.MeasureWidget
	view.Viewport = Rect{W: 800, H: 600}
	if err := view.AddTree(idFlexColumn("page", idList("l", notes, func(n listNote) Element { return idText("title", n.Title) }).Key(noteKey).Element).Size(800, 600)); err != nil {
		t.Fatal(err)
	}
	view.Flush()
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
	if !view.HasPendingTimers() {
		t.Fatal("an idle window would not step to lay out again a list whose width changed")
	}
	if !view.Update(0) {
		t.Fatal("a list laid out at another width than its rows were measured at asked for no layout")
	}
	layoutTwice(t, view)
	pool := view.mustPool("l")
	line := widget(t, view, pool.slotAt(0).root.ID+":title").Bounds.H
	if want := line + 8; pool.rowHeight != want { // a List's 4 above and below
		t.Fatalf("rows of %v for one line of %v at %v wide, want %v", pool.rowHeight, line, pool.root.Bounds.W, want)
	}
	if bounds := pool.slotAt(2).root.Bounds; bounds.Y != 2*pool.rowHeight || bounds.H != pool.rowHeight {
		t.Fatalf("third row at %+v, rows %v tall", bounds, pool.rowHeight)
	}
	wide := pool.rowHeight
	view.Viewport = Rect{W: 200, H: 600}
	page := widget(t, view, "page")
	page.Flex.Width, page.Bounds.W = Px(200), 200
	layoutTwice(t, view)
	if pool.rowHeight <= wide {
		t.Fatalf("rows of %v at %v wide, as at 800", pool.rowHeight, pool.root.Bounds.W)
	}
}

// RowPadding replaces the room a List keeps around each row, so rows with their own
// padding are as far apart as they are tall.
func TestRowPaddingSetsTheRoomAroundEachRow(t *testing.T) {
	view := listView(t, idList("l", NewProperty(someNotes(10)), noteRow).Key(noteKey).RowPadding(Edges{}).Element)
	pool := view.mustPool("l")
	row, _ := view.Bounds(pool.slotAt(1).root.ID + ":row")
	slot, _ := view.Bounds(pool.slotAt(1).root.ID)
	if pool.rowHeight != 40 || row != slot {
		t.Fatalf("rows %v apart, the second row at %+v in a slot at %+v", pool.rowHeight, row, slot)
	}
}

// A slot keeps the text of the row it last showed, so finding a row by its text would
// find one that has gone.
func TestInspectLeavesOutSlotsWithNoRow(t *testing.T) {
	notes := NewProperty([]listNote{{ID: "1", Title: "stays"}, {ID: "2", Title: "goes"}})
	view := listView(t, idList("l", notes, func(n listNote) Element { return idText("title", n.Title) }).Key(noteKey).Element)
	shown := func() (texts []string) {
		for _, info := range view.Inspect() {
			if strings.HasSuffix(info.ID, ":title") {
				texts = append(texts, info.Text)
			}
		}
		return texts
	}
	if got := shown(); len(got) != 2 {
		t.Fatalf("%v", got)
	}
	notes.Set([]listNote{{ID: "1", Title: "stays"}})
	view.Flush()
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
	if got := shown(); len(got) != 1 || got[0] != "stays" {
		t.Fatalf("got %v", got)
	}
}

// Every field of a widget has to be either a property the row sets or live state.
func TestRowPatchKeepsWhatIsLive(t *testing.T) {
	live := map[string]bool{"textScale": true, "metrics": true, "surface": true, "accessibilityID": true, "preferred": true,
		"parent": true, "parentLookup": true, "componentVisual": true, "componentMorph": true, "inputGroup": true, "buttonGroup": true,
		"scrollMotion": true, "scrollbar": true, "scrollTail": true, "carouselMotion": true, "textPresentation": true, "textBoundaries": true, "syntaxPaint": true, "textWrap": true,
		"selectSearch": true, "returnFocus": true, "preferredColumn": true, "clipShape": true, "panelSkin": true, "dragResizes": true, "effects": true, "editHistory": true, "cursor": true, "selectionAnchor": true, "noCaret": true, "parked": true, "shimmerPhase": true, "svgPlay": true, "scene": true}
	row := map[string]bool{"columnRole": true, "commaBreaks": true, "fileDrop": true, "pendingBinds": true, "labelFor": true, "component": true, "mount": true, "custom": true, "honeycomb": true, "number": true, "shimmer": true, "onFrame": true}
	fields := reflect.TypeFor[Widget]()
	for i := range fields.NumField() {
		field := fields.Field(i)
		if !field.IsExported() && !live[field.Name] && !row[field.Name] {
			t.Errorf("rowPool.patch does not say what to do with Widget.%s", field.Name)
		}
	}
}

func BenchmarkSetTenThousandRows(b *testing.B) {
	notes := NewProperty(someNotes(10000))
	view := listView(b, idList("l", notes, noteRow).Key(noteKey).Element)
	next := someNotes(10000)
	for i := range next {
		next[i].Title += " edited"
	}
	first := notes.Get()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		if i%2 == 0 {
			notes.Set(next)
		} else {
			notes.Set(first)
		}
		view.Flush()
		if err := view.Layout(view.Viewport); err != nil {
			b.Fatal(err)
		}
	}
}

// A change at the end of the slice is the worst case for Property's comparison.
func BenchmarkSetTenThousandRowsChangingTheLast(b *testing.B) {
	notes := NewProperty(someNotes(10000))
	view := listView(b, idList("l", notes, noteRow).Key(noteKey).Element)
	first, next := notes.Get(), notes.Get()
	next[len(next)-1].Title = "changed"
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		if i%2 == 0 {
			notes.Set(next)
		} else {
			notes.Set(first)
		}
		view.Flush()
		if err := view.Layout(view.Viewport); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkScrollARow(b *testing.B) {
	notes := NewProperty(someNotes(10000))
	view := listView(b, idList("l", notes, noteRow).Key(noteKey).Element)
	height := view.mustPool("l").rowHeight
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		if err := view.ScrollTo("l", 0, float64(i%9000)*height); err != nil {
			b.Fatal(err)
		}
		view.Update(0)
		if err := view.Layout(view.Viewport); err != nil {
			b.Fatal(err)
		}
	}
}

func TestAListInsideAScrollAreaIsAsTallAsItsRows(t *testing.T) {
	notes := NewProperty(someNotes(3))
	view := NewUI()
	renderer, err := newTestRenderer(800, 600, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	view.MeasureWidget = renderer.MeasureWidget
	view.Viewport = Rect{W: 800, H: 600}
	list := idList("notes", notes, noteRow).Key(noteKey)
	after := idText("after", "below the list")
	if err := view.AddTree(idScrollArea("page", idFlexColumn("content", list.Element, after)).Size(800, 600)); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	bounds, _ := view.Bounds("notes")
	if bounds.H != 3*40+3*8 && bounds.H < 3*40 {
		t.Fatalf("three rows in %v", bounds)
	}
	below, _ := view.Bounds("after")
	if below.Y < bounds.Y+bounds.H {
		t.Fatalf("what follows the list is at %v, over it at %v", below, bounds)
	}
	notes.Set(someNotes(1000))
	layoutTwice(t, view)
	if bounds, _ = view.Bounds("notes"); bounds.H > 600 {
		t.Fatalf("a long list should scroll itself: %v", bounds)
	}
}

func TestAListGivenAHeightKeepsIt(t *testing.T) {
	notes := NewProperty(someNotes(3))
	view := NewUI()
	renderer, err := newTestRenderer(800, 600, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	view.MeasureWidget = renderer.MeasureWidget
	view.Viewport = Rect{W: 800, H: 600}
	list := idList("notes", notes, noteRow).Key(noteKey).Height(Px(77))
	if err := view.AddTree(idScrollArea("page", idFlexColumn("content", list)).Size(800, 600)); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	if bounds, _ := view.Bounds("notes"); bounds.H != 77 {
		t.Fatalf("height %v", bounds.H)
	}
}

func TestAFingerChoosesARowAsItLifts(t *testing.T) {
	draft := NewProperty(listNote{})
	view := listView(t, idList("l", NewProperty(someNotes(100)), noteRow).Key(noteKey).Select(draft).Element)
	at := func(title string) (float64, float64) {
		b := view.worldBounds(slotOf(t, view, "l", title))
		return b.X + 20, b.Y + b.H/2
	}

	x, y := at("Note 3")
	view.TouchDown(x, y)
	if got := draft.Get().ID; got != "" {
		t.Fatalf("a touch chose %q before it lifted", got)
	}
	view.TouchUp(x, y+2)
	if got := draft.Get().ID; got != "n3" {
		t.Fatalf("a tap chose %q", got)
	}

	x, y = at("Note 6")
	view.TouchDown(x, y)
	view.TouchMove(x, y-60)
	view.TouchUp(x, y-120)
	layoutTwice(t, view)
	if root := view.byID["l"]; root.ScrollY <= 0 {
		t.Fatalf("the drag did not scroll: %v", root.ScrollY)
	}
	if got := draft.Get().ID; got != "n3" {
		t.Fatalf("scrolling chose %q", got)
	}

	x, y = at("Note 8")
	view.TouchDown(x, y)
	view.CancelPointer()
	view.TouchUp(x, y)
	if got := draft.Get().ID; got != "n3" {
		t.Fatalf("a cancelled touch chose %q", got)
	}
}

// A list with room for all its rows does not scroll, so the finger stays a press.
func TestAFingerThatLeavesARowDoesNotChooseIt(t *testing.T) {
	draft := NewProperty(listNote{})
	view := listView(t, idList("l", NewProperty(someNotes(3)), noteRow).Key(noteKey).Select(draft).Element)
	b := view.worldBounds(slotOf(t, view, "l", "Note 0"))
	view.TouchDown(b.X+20, b.Y+b.H/2)
	view.TouchUp(b.X+20, b.Y+b.H*2.5)
	if got := draft.Get().ID; got != "" {
		t.Fatalf("a finger lifted elsewhere chose %q", got)
	}
}

func TestAMouseChoosesARowAsItPresses(t *testing.T) {
	draft := NewProperty(listNote{})
	view := listView(t, idList("l", NewProperty(someNotes(3)), noteRow).Key(noteKey).Select(draft).Element)
	b := view.worldBounds(slotOf(t, view, "l", "Note 1"))
	view.PointerDown(b.X+20, b.Y+b.H/2)
	if got := draft.Get().ID; got != "n1" {
		t.Fatalf("a press chose %q", got)
	}
}
