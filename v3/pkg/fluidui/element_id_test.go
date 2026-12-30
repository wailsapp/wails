package fluidui

import (
	"slices"
	"strings"
	"testing"
)

func windowIDs(t *testing.T, tree Element) (*UI, []string) {
	t.Helper()
	view := NewUI()
	view.SetSkin(sizedSkin{})
	if err := view.AddTree(tree); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 600}); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for id := range view.byID {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return view, ids
}

func notes() Element {
	return FlexColumn(
		Text("Notes"),
		Input().ID("title"),
		FlexRow(Button("Save"), Button("Cancel")),
		Field(Textarea()).Label("Body"),
	)
}

// An element nobody named is named by its place in the tree, so the same tree, made
// again, has the same IDs: that is what lets its state come back after a rebuild.
func TestElementsWithoutAnIDAreNamedByTheirPlace(t *testing.T) {
	_, first := windowIDs(t, notes())
	_, second := windowIDs(t, notes())
	if !slices.Equal(first, second) {
		t.Fatalf("the same tree was named differently:\n%v\n%v", first, second)
	}
	if !slices.Contains(first, "title") {
		t.Fatalf("an ID that was set is not kept: %v", first)
	}
	for _, id := range first {
		if strings.HasPrefix(id, placeholderPrefix) {
			t.Fatalf("a placeholder reached the window: %v", first)
		}
		if id != "title" && !strings.HasPrefix(id, autoIDPrefix) && !strings.Contains(id, "::") {
			t.Fatalf("%q is neither set nor given by place: %v", id, first)
		}
	}
	// Two buttons in one row are told apart.
	var buttons int
	for _, id := range first {
		if strings.Contains(id, "/button") && !strings.Contains(id, "::") {
			buttons++
		}
	}
	if buttons != 2 {
		t.Fatalf("%d buttons named: %v", buttons, first)
	}
}

// ID renames a compound element's parts and what its parts hold of each other: a
// field's label is for its input, whatever either is called.
func TestIDRenamesPartsAndReferences(t *testing.T) {
	field := Field(Input().ID("title-input")).ID("title").Label("Title")
	view, ids := windowIDs(t, field)
	for _, id := range ids {
		if strings.HasPrefix(id, placeholderPrefix) {
			t.Fatalf("a placeholder survived ID: %v", ids)
		}
	}
	if _, ok := view.Lookup("title"); !ok {
		t.Fatalf("no title: %v", ids)
	}
	if _, ok := view.Lookup("title-input"); !ok {
		t.Fatalf("no title-input: %v", ids)
	}
	var parts int
	for _, id := range ids {
		if strings.HasPrefix(id, "title::") {
			parts++
		}
	}
	if parts == 0 {
		t.Fatalf("the field's parts did not take its ID: %v", ids)
	}

	// A dialog closed by a button inside it, both named after they were made.
	dialog := Dialog(Button("Close").ID("close").CloseTarget("rename")).ID("rename")
	view, ids = windowIDs(t, FlexColumn(Button("Open").Trigger("rename"), dialog))
	if _, ok := view.Lookup("rename"); !ok {
		t.Fatalf("no dialog: %v", ids)
	}
	if w, _ := view.Lookup("close"); w == nil || w.CloseTarget != "rename" {
		t.Fatalf("the close button lost its target: %+v", w)
	}
}

func TestAnIDCannotBeEmptyOrLookGiven(t *testing.T) {
	for _, id := range []string{"", "@mine", "@@1"} {
		view := NewUI()
		if err := view.AddTree(Text("x").ID(id)); err == nil {
			t.Errorf("ID(%q) was taken", id)
		}
	}
}

// Rows made from one function have unnamed elements too: each row's are its own.
func TestUnnamedElementsInRowsAreUnique(t *testing.T) {
	items := NewProperty([]string{"a", "b", "c"})
	list := List(items, func(s string) Element {
		return FlexRow(Text(s), Button("Open"))
	}).ID("things")
	_, ids := windowIDs(t, list.Element)
	seen := map[string]bool{}
	var rows int
	for _, id := range ids {
		if seen[id] {
			t.Fatalf("%q twice: %v", id, ids)
		}
		seen[id] = true
		if strings.HasPrefix(id, placeholderPrefix) {
			t.Fatalf("a placeholder reached a row: %v", ids)
		}
		if strings.HasPrefix(id, "things") && strings.HasSuffix(id, "button1") {
			rows++
		}
	}
	if rows != 3 {
		t.Fatalf("%d row buttons under the list's ID: %v", rows, ids)
	}
}

// A scene pairs what two pages have in the same place, named or not: an unnamed page's
// IDs carry the page's name, as named ones like home-title do.
func TestScenesPairUnnamedElementsByPlace(t *testing.T) {
	page := func(title, body string) Element { return FlexColumn(Text(title), Text(body)).Gap(8) }
	nav := NewNav("home")
	view, ids := windowIDs(t, FlexColumn(Pages(nav).Page("home", page("Home", "a")).Page("projects", page("Projects", "b"))))
	var from, to string
	for _, id := range ids {
		switch {
		case strings.HasSuffix(id, "::home"):
			from = id
		case strings.HasSuffix(id, "::projects"):
			to = id
		}
	}
	links := view.SuggestSceneLinks(from, to)
	if len(links) != 2 {
		t.Fatalf("%s to %s paired %+v", from, to, links)
	}
	for _, l := range links {
		if strings.TrimPrefix(l.From, from) != strings.TrimPrefix(l.To, to) {
			t.Fatalf("%s paired with %s", l.From, l.To)
		}
	}
}
