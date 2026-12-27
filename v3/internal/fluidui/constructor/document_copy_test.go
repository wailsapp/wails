package constructor

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func copyDocument(t *testing.T) *Document {
	t.Helper()
	d, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// addNode adds a component of kind to parent with the given properties and returns its ID.
func addNode(t *testing.T, d *Document, parent, kind string, props map[string]any) string {
	t.Helper()
	id, err := d.Add(parent, -1, kind)
	if err != nil {
		t.Fatal(err)
	}
	if len(props) > 0 {
		if err := d.Update(id, "Set", func(n *viewdoc.Node) {
			for k, v := range props {
				n.Props[k] = v
			}
		}); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func idsAreUnique(t *testing.T, d *Document) {
	t.Helper()
	seen := map[string]bool{}
	for _, w := range d.Project.Windows {
		w.Root.Walk(func(n *viewdoc.Node) bool {
			if seen[n.ID] {
				t.Fatalf("two components are called %q", n.ID)
			}
			seen[n.ID] = true
			return true
		})
	}
}

func TestDuplicateManySameKindSiblingsGetDistinctIDs(t *testing.T) {
	d := copyDocument(t)
	ids, err := d.DuplicateMany([]string{"cancel", "save"})
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] == ids[1] {
		t.Fatalf("copies %v", ids)
	}
	if got := childIDs(d.Node("actions")); !slices.Equal(got, []string{"cancel", "save", ids[0], ids[1]}) {
		t.Fatalf("the row holds %v", got)
	}
	idsAreUnique(t, d)
}

// A component inside another that is also selected goes with it, not a second time.
func TestDuplicateManyTakesASelectedContainerOnceWithWhatIsInIt(t *testing.T) {
	d := copyDocument(t)
	ids, err := d.DuplicateMany([]string{"preferences", "role", "heading"})
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 {
		t.Fatalf("copies %v: a selected child was copied again", ids)
	}
	page := childIDs(d.Node("page"))
	// The copies of one container's components go together after the last of them.
	if !slices.Equal(page, []string{"heading", "intro", "preferences", ids[0], ids[1], "actions"}) {
		t.Fatalf("the page holds %v", page)
	}
	if got := len(d.Node(ids[1]).Children); got != 3 {
		t.Fatalf("the copied card holds %d components", got)
	}
	idsAreUnique(t, d)
}

// Components of different kinds in different containers each get a copy beside them.
func TestDuplicateManyAcrossContainers(t *testing.T) {
	d := copyDocument(t)
	ids, err := d.DuplicateMany([]string{"save", "role", "intro"})
	if err != nil {
		t.Fatalf("components in different containers cannot be duplicated together: %v", err)
	}
	if len(ids) != 3 {
		t.Fatalf("copies %v", ids)
	}
	for parent, want := range map[string][]string{
		"page":        {"heading", "intro", ids[0], "preferences", "actions"},
		"preferences": {"display-name", "role", ids[1], "notifications"},
		"actions":     {"cancel", "save", ids[2]},
	} {
		if got := childIDs(d.Node(parent)); !slices.Equal(got, want) {
			t.Fatalf("%s holds %v, want %v", parent, got, want)
		}
	}
	if !slices.Equal(d.Selection, ids) {
		t.Fatalf("the selection is %v, want the copies %v", d.Selection, ids)
	}
	if !d.Undo() || d.Node(ids[0]) != nil || d.Node(ids[2]) != nil || d.CanUndo() {
		t.Fatal("duplicating across containers is not one step")
	}
}

func TestDuplicateManyRefusesALockedComponentAndChangesNothing(t *testing.T) {
	d := copyDocument(t)
	if err := d.Update("role", "Lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	before, revision := projectJSON(t, d.Project), d.Revision
	if _, err := d.DuplicateMany([]string{"save", "preferences"}); err == nil {
		t.Fatal("a card with a locked component inside was duplicated")
	}
	if projectJSON(t, d.Project) != before || d.Revision != revision {
		t.Fatal("the refused duplicate changed the document")
	}
}

// A copied Label beside a copied input describes the copy, whether it names the input
// by ID or by Name; the original Label still describes the original.
func TestACopiedLabelDescribesTheCopiedControl(t *testing.T) {
	for _, byName := range []bool{false, true} {
		d := copyDocument(t)
		target := "display-name"
		if byName {
			target = "Display name"
		}
		label := addNode(t, d, "preferences", "label", map[string]any{"text": "Name", "for": target})
		id, err := d.Duplicate("preferences")
		if err != nil {
			t.Fatal(err)
		}
		card := d.Node(id)
		copiedLabel, copiedInput := card.Children[3], card.Children[0]
		want := copiedInput.ID
		if byName {
			want = copiedInput.Name
		}
		if got := copiedLabel.Props["for"]; got != want {
			t.Fatalf("by name %v: the copied label is for %v, want %v", byName, got, want)
		}
		if got := d.Node(label).Props["for"]; got != target {
			t.Fatalf("the original label is now for %v", got)
		}
	}
}

// A reference to a component that was not copied is left alone: a Label copied without
// its input still describes the input.
func TestACopyKeepsWhatItNamesOutsideTheCopy(t *testing.T) {
	d := copyDocument(t)
	label := addNode(t, d, "preferences", "label", map[string]any{"text": "Name", "for": "display-name"})
	id, err := d.Duplicate(label)
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Node(id).Props["for"]; got != "display-name" {
		t.Fatalf("the copied label is for %v", got)
	}
}

// A Table and the Search that narrows it, copied and pasted together, are a new pair:
// the pasted Table is narrowed by the pasted Search.
func TestAPastedTableIsNarrowedByThePastedSearch(t *testing.T) {
	d := copyDocument(t)
	search := addNode(t, d, "page", "search", nil)
	filter := addNode(t, d, "page", "input", nil)
	table := addNode(t, d, "page", "table", map[string]any{"searchBox": search, "filterValueFrom": filter})
	clip, err := d.Clip([]string{search, filter, table})
	if err != nil {
		t.Fatal(err)
	}
	added, err := d.Paste(clip, "page", true)
	if err != nil {
		t.Fatal(err)
	}
	pasted := d.Node(added[2])
	if pasted.Props["searchBox"] != added[0] || pasted.Props["filterValueFrom"] != added[1] {
		t.Fatalf("the pasted table is narrowed by %v and %v, want %v and %v", pasted.Props["searchBox"], pasted.Props["filterValueFrom"], added[0], added[1])
	}
	if d.Node(table).Props["searchBox"] != search {
		t.Fatal("the original table lost its search box")
	}
	idsAreUnique(t, d)
}

// Cut and Paste moves: what was cut comes back with its ID, so what names it from
// elsewhere, here a Table's search box, still finds it.
func TestCutAndPasteKeepsWhatNamesTheComponent(t *testing.T) {
	d := copyDocument(t)
	search := addNode(t, d, "preferences", "search", nil)
	table := addNode(t, d, "page", "table", map[string]any{"searchBox": search})
	clip, err := d.Cut([]string{search})
	if err != nil {
		t.Fatal(err)
	}
	added, err := d.Paste(clip, "actions", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 1 || added[0] != search {
		t.Fatalf("the cut search box came back as %v, not %q", added, search)
	}
	if d.Node(table).Props["searchBox"] != search || d.Parent(search).ID != "actions" {
		t.Fatal("the table no longer finds its search box")
	}
	// Pasting again makes a copy, with an ID of its own.
	again, err := d.Paste(clip, "actions", true)
	if err != nil {
		t.Fatal(err)
	}
	if again[0] == search {
		t.Fatal("a second paste took the same ID")
	}
	idsAreUnique(t, d)
}

// Duplicate in the editor on a selection across containers copies each, as one step.
func TestEditorDuplicatesASelectionAcrossContainers(t *testing.T) {
	e := editorFixture(t)
	e.Document.Select("save", false)
	e.Document.Select("role", true)
	e.Tick()
	before := len(e.Document.undo)
	pressKey(t, e, fluidui.KeyD, commandKey)
	if got := childIDs(e.Document.Node("actions")); len(got) != 3 {
		t.Fatalf("the row holds %v: %s", got, e.Status)
	}
	if got := childIDs(e.Document.Node("preferences")); len(got) != 4 {
		t.Fatalf("the card holds %v: %s", got, e.Status)
	}
	if len(e.Document.undo) != before+1 {
		t.Fatalf("duplicate took %d steps", len(e.Document.undo)-before)
	}
}
