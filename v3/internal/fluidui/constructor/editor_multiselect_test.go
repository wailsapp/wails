package constructor

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Choosing a second component, and going back to one, are both a change of
// Inspector, and neither may leave the other's widgets behind.
func TestTwoSelectedComponentsShareAnInspector(t *testing.T) {
	e := editorFixture(t)
	editorClick(t, e, "design-hit:heading")
	for _, step := range []struct {
		id       string
		additive bool
	}{{"intro", true}, {"heading", false}, {"intro", true}, {"intro", false}} {
		e.Document.Select(step.id, step.additive)
		if err := e.buildInspector(); err != nil {
			t.Fatalf("selecting %s (additive %v): %v", step.id, step.additive, err)
		}
	}
}

// A field every selected component leaves empty is empty, not mixed.
func TestOnlyDifferingValuesAreCalledMixed(t *testing.T) {
	e := editorFixture(t)
	e.Document.Select("heading", false)
	e.Document.Select("intro", true)
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.UI.Bounds("style:width"); !ok {
		t.Fatalf("no width field for two components: selected %v, tab %q, status %q", e.Document.SelectedIDs(), e.inspectorTab, e.Status)
	}
	if got := editorInfo(e, "style:width").Placeholder; got != "" {
		t.Fatalf("an unset width says %q", got)
	}
}

// The note about locked components is for a selection that has one.
func TestTheLockedNoteWaitsForALockedComponent(t *testing.T) {
	e := editorFixture(t)
	e.Document.Select("heading", false)
	e.Document.Select("intro", true)
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if _, shown := e.UI.Bounds("inspector:multi:locked-note"); shown {
		t.Fatal("nothing is locked, and the Inspector says something is")
	}
	if err := e.Document.Update("intro", "Lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	e.Document.Select("heading", false)
	e.Document.Select("intro", true)
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if _, shown := e.UI.Bounds("inspector:multi:locked-note"); !shown {
		t.Fatal("a locked component in the selection goes unmentioned")
	}
}

// groupFixture has the two components every test here selects.
func groupFixture(t *testing.T) *Editor {
	t.Helper()
	e := editorFixture(t)
	e.Document.Select("heading", false)
	e.Document.Select("intro", true)
	e.Tick()
	return e
}

// openMenuRows right-clicks the middle of b, and gives the rows of the menu that opens.
func openMenuRows(t *testing.T, e *Editor, b fluidui.Rect) []fluidui.WidgetInfo {
	t.Helper()
	e.UI.SecondaryPointerDown(b.X+b.W/2, b.Y+b.H/2)
	e.Tick()
	var rows []fluidui.WidgetInfo
	for _, w := range e.UI.Inspect() {
		if w.Kind == fluidui.MenuRowKind {
			rows = append(rows, w)
		}
	}
	return rows
}

func rowTexts(rows []fluidui.WidgetInfo) []string {
	texts := make([]string, len(rows))
	for i, row := range rows {
		texts[i] = row.Text
	}
	return texts
}

var groupMenu = []string{"Edit properties", "Cut", "Copy", "Paste", "Duplicate", "Move earlier", "Move later", "Align start", "Align center", "Align end", "Delete"}

// A right-click on one of several selected components is about all of them.
func TestRightClickingASelectedGroupKeepsItAndOpensItsMenu(t *testing.T) {
	e := groupFixture(t)
	b, _ := e.UI.Bounds("design-hit:intro")
	rows := openMenuRows(t, e, b)
	if got := e.Document.SelectedIDs(); !slices.Equal(got, []string{"heading", "intro"}) {
		t.Fatalf("the right-click left %v selected", got)
	}
	if got := rowTexts(rows); !slices.Equal(got, groupMenu) {
		t.Fatalf("the group's menu is %v", got)
	}
	for _, row := range rows {
		if row.Disabled != (row.Text == "Paste") { // nothing has been copied yet
			t.Fatalf("%q: disabled is %v for two unlocked siblings", row.Text, row.Disabled)
		}
	}
	// The menu's own row, to show that it reaches the document.
	duplicate := rows[4].Bounds
	e.UI.PointerDown(duplicate.X+duplicate.W/2, duplicate.Y+duplicate.H/2)
	e.UI.PointerUp(duplicate.X+duplicate.W/2, duplicate.Y+duplicate.H/2)
	e.Tick()
	if got := len(e.Document.SelectedIDs()); got != 2 || e.Document.Node("heading") == nil || slices.Contains(e.Document.SelectedIDs(), "heading") {
		t.Fatalf("Duplicate from the menu selected %v", e.Document.SelectedIDs())
	}
}

func TestRightClickingALayerOfASelectedGroupKeepsIt(t *testing.T) {
	e := groupFixture(t)
	chooseLibraryView(t, e, "Layers")
	if got := e.Document.SelectedIDs(); len(got) != 2 {
		t.Fatalf("showing Layers left %v selected", got)
	}
	b, ok := e.layerBounds("heading")
	if !ok {
		t.Fatal("heading layer missing")
	}
	rows := openMenuRows(t, e, b)
	if got := e.Document.SelectedIDs(); !slices.Equal(got, []string{"heading", "intro"}) {
		t.Fatalf("the right-click left %v selected", got)
	}
	if got := rowTexts(rows); !slices.Equal(got, groupMenu) {
		t.Fatalf("the group's menu is %v", got)
	}
}

// A component outside the selection is chosen alone, with its own menu.
func TestRightClickingOutsideAGroupSelectsThatComponent(t *testing.T) {
	e := groupFixture(t)
	other := e.Document.CurrentWindow().Root.Children[2].ID
	b, ok := e.UI.Bounds("design-hit:" + other)
	if !ok {
		t.Fatalf("no hit for %s", other)
	}
	rows := openMenuRows(t, e, b)
	if got := e.Document.SelectedIDs(); !slices.Equal(got, []string{other}) {
		t.Fatalf("the right-click left %v selected", got)
	}
	if got := rowTexts(rows); !slices.Contains(got, "Make component…") || slices.Contains(got, "Align start") {
		t.Fatalf("one component's menu is %v", got)
	}
}

// Every entry changes each selected component, as one step to undo.
func TestEachGroupMenuEntryActsOnEverySelectedComponentInOneStep(t *testing.T) {
	skipSlow(t)
	siblings := func(e *Editor) []string {
		var ids []string
		for _, child := range e.Document.Parent("heading").Children {
			ids = append(ids, child.ID)
		}
		return ids
	}
	for _, test := range []struct {
		action string
		done   func(e *Editor, before []string) bool
	}{
		{"duplicate", func(e *Editor, before []string) bool {
			after := siblings(e)
			return len(after) == len(before)+2 && e.Document.Node(after[2]).Type == "heading" && e.Document.Node(after[3]).Type == "text"
		}},
		{"down", func(e *Editor, before []string) bool {
			return slices.Equal(siblings(e)[:3], []string{before[2], "heading", "intro"})
		}},
		{"up", func(e *Editor, before []string) bool {
			return slices.Equal(siblings(e)[:3], []string{"heading", "intro", before[0]})
		}},
		{alignAction + "start", func(e *Editor, _ []string) bool {
			return e.Document.Node("heading").Style["align-self"] == "start" && e.Document.Node("intro").Style["align-self"] == "start"
		}},
		{alignAction + "center", func(e *Editor, _ []string) bool {
			return e.Document.Node("heading").Style["align-self"] == "center" && e.Document.Node("intro").Style["align-self"] == "center"
		}},
		{alignAction + "end", func(e *Editor, _ []string) bool {
			return e.Document.Node("heading").Style["align-self"] == "end" && e.Document.Node("intro").Style["align-self"] == "end"
		}},
		{"delete", func(e *Editor, _ []string) bool {
			return e.Document.Node("heading") == nil && e.Document.Node("intro") == nil
		}},
	} {
		t.Run(test.action, func(t *testing.T) {
			e := groupFixture(t)
			if test.action == "up" { // the fixture's two are first already
				e.contextAction("heading", "down")
				e.Document.Select("heading", false)
				e.Document.Select("intro", true)
			}
			if _, offered := option(e.contextOptions("heading"), test.action); !offered {
				t.Fatal("the group's menu has no such entry")
			}
			before, order := treeJSON(t, e), siblings(e)
			e.contextAction("heading", test.action)
			if !test.done(e, order) {
				t.Fatalf("not done to both: %v, status %q", siblings(e), e.Status)
			}
			if !e.undo() {
				t.Fatal("nothing to undo")
			}
			if after := treeJSON(t, e); after != before {
				t.Fatalf("one undo left\n%s\nfor\n%s", after, before)
			}
		})
	}
}

func treeJSON(t *testing.T, e *Editor) string {
	t.Helper()
	data, err := json.Marshal(e.Document.CurrentWindow().Root)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Edit properties shows the Inspector for the group, and changes nothing.
func TestEditPropertiesForAGroupShowsWhatTheyShare(t *testing.T) {
	e := groupFixture(t)
	e.contextAction("intro", "properties")
	e.Tick()
	if got := e.Document.SelectedIDs(); !slices.Equal(got, []string{"heading", "intro"}) {
		t.Fatalf("%v selected", got)
	}
	if _, ok := e.UI.Bounds("inspector:multi:align:start"); !ok || e.Document.CanUndo() {
		t.Fatalf("no Inspector for the group, or a change: tab %q, status %q", e.inspectorTab, e.Status)
	}
}

// What this selection cannot have is disabled, not taken out.
func TestAGroupMenuDisablesWhatTheSelectionCannotHave(t *testing.T) {
	e := groupFixture(t)
	inner, err := e.Document.Add(e.Document.CurrentWindow().Root.Children[2].ID, -1, "text")
	if err != nil {
		t.Skipf("the fixture's third component takes no child: %v", err)
	}
	e.Document.Select("heading", false)
	e.Document.Select(inner, true)
	options := e.contextOptions("heading")
	for value, disabled := range map[string]bool{"properties": false, "duplicate": true, "up": true, "down": true, alignAction + "start": true, "delete": false} {
		if o, ok := option(options, value); !ok || o.Disabled != disabled {
			t.Errorf("%s across two parents: offered %v, disabled %v", value, ok, o.Disabled)
		}
	}
	e.Document.Select(e.Document.Parent(inner).ID, true)
	if o, _ := option(e.contextOptions("heading"), "delete"); !o.Disabled {
		t.Error("Delete is offered for a component and one inside it")
	}
}
