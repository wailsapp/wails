package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

func testDocument(t *testing.T) *Document {
	t.Helper()
	d, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func childIDs(n *viewdoc.Node) []string {
	ids := make([]string, len(n.Children))
	for i, c := range n.Children {
		ids[i] = c.ID
	}
	return ids
}

func projectJSON(t *testing.T, p *viewdoc.Project) string {
	t.Helper()
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPrototypeSettingsRoundTrip(t *testing.T) {
	// Generated unchanged from upstream templates.Get("settings-hub") at the
	// catalogue's pinned revision; it includes three windows, ten rules and menus.
	source, err := os.ReadFile("testdata/settings-hub.json")
	if err != nil {
		t.Fatal(err)
	}
	var original any
	if err := json.Unmarshal(source, &original); err != nil {
		t.Fatal(err)
	}
	d, err := Load("testdata/settings-hub.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Project.Windows) != 3 || len(d.Project.Extra["rules"]) < 100 {
		t.Fatal("prototype metadata missing")
	}
	path := filepath.Join(t.TempDir(), "constructor.json")
	if err := d.Save(path); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var roundtrip any
	if err := json.Unmarshal(encoded, &roundtrip); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(original, roundtrip) {
		t.Fatal("prototype project changed during roundtrip")
	}
	if d.Dirty() {
		t.Fatal("save left document dirty")
	}
}

func TestUnknownFieldsSurviveEditsHistoryAndSave(t *testing.T) {
	p := viewdoc.NewProject()
	p.Extra["database"] = json.RawMessage(`{"tables":[{"id":"notes","future":{"revision":9007199254740993}}]}`)
	p.Extra["services"] = json.RawMessage(`[{"name":"Notes","body":"return query()"}]`)
	p.Windows[0].Extra["macSpaces"] = json.RawMessage(`"all-spaces"`)
	p.Windows[0].Root.Children[0].Extra = map[string]json.RawMessage{"binding": json.RawMessage(`{"event":"theme:changed","opaque":[1,false,"x"]}`)}
	d, err := NewDocument(p)
	if err != nil {
		t.Fatal(err)
	}
	original := projectJSON(t, d.Project)
	if err := d.Update("heading", "Title", func(n *viewdoc.Node) { n.Props["text"] = "Changed" }); err != nil {
		t.Fatal(err)
	}
	if !d.Dirty() || !d.Undo() || projectJSON(t, d.Project) != original || d.Dirty() {
		t.Fatal("undo did not restore exact saved project")
	}
	if !d.Redo() {
		t.Fatal("redo unavailable")
	}
	path := filepath.Join(t.TempDir(), "constructor.json")
	if err := d.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if projectJSON(t, loaded.Project) != projectJSON(t, d.Project) {
		t.Fatal("unknown metadata lost on reload")
	}
	if !d.Undo() || !d.Dirty() {
		t.Fatal("undo across save must be dirty")
	}
	if !d.Redo() || d.Dirty() {
		t.Fatal("redo to saved checkpoint must be clean")
	}
}

func TestAddMoveReorderAndUndo(t *testing.T) {
	d := testDocument(t)
	id, err := d.Add("preferences", 1, "button")
	if err != nil {
		t.Fatal(err)
	}
	if got := childIDs(d.Node("preferences")); !slices.Equal(got, []string{"display-name", id, "role", "notifications"}) {
		t.Fatal(got)
	}
	if err := d.Move(id, "preferences", 4); err != nil {
		t.Fatal(err)
	}
	if got := childIDs(d.Node("preferences")); got[3] != id {
		t.Fatal(got)
	}
	if err := d.Move(id, "actions", 0); err != nil {
		t.Fatal(err)
	}
	if d.Parent(id).ID != "actions" {
		t.Fatal("move did not reparent")
	}
	if !d.Undo() || d.Parent(id).ID != "preferences" {
		t.Fatal("move undo failed")
	}
	if !d.Redo() || d.Parent(id).ID != "actions" {
		t.Fatal("move redo failed")
	}
	if err := d.Remove(id); err != nil {
		t.Fatal(err)
	}
	if d.Node(id) != nil {
		t.Fatal("remove did not remove")
	}
	if !d.Undo() || d.Parent(id).ID != "actions" {
		t.Fatal("remove undo failed")
	}
}

func TestDuplicateHasFreshDescendantIDsAndIndependentProperties(t *testing.T) {
	d := testDocument(t)
	copyID, err := d.Duplicate("preferences")
	if err != nil {
		t.Fatal(err)
	}
	copy := d.Node(copyID)
	if copy.ID == "preferences" || len(copy.Children) != 3 {
		t.Fatal("bad duplicate")
	}
	for _, child := range copy.Children {
		if slices.Contains([]string{"display-name", "role", "notifications"}, child.ID) {
			t.Fatal("duplicate reused descendant ID")
		}
	}
	if err := d.Update(copy.Children[0].ID, "Name", func(n *viewdoc.Node) { n.Props["value"] = "Copy" }); err != nil {
		t.Fatal(err)
	}
	if d.Node("display-name").Props["value"] == "Copy" {
		t.Fatal("duplicate shared property map")
	}
	if !d.Undo() || !d.Undo() || d.Node(copyID) != nil {
		t.Fatal("duplicate undo failed")
	}
	if !d.Redo() || d.Node(copyID) == nil {
		t.Fatal("duplicate redo failed")
	}
}

func TestMultiSelectionBatchEditsAreAtomicAndUndoable(t *testing.T) {
	d := testDocument(t)
	d.Select("heading", false)
	d.Select("intro", true)
	if got := d.SelectedIDs(); !reflect.DeepEqual(got, []string{"heading", "intro"}) || d.Selected != "intro" {
		t.Fatalf("selection order/primary = %v / %q", got, d.Selected)
	}
	before := projectJSON(t, d.Project)
	if err := d.UpdateMany(d.SelectedIDs(), "Set selected text", func(n *viewdoc.Node) { n.Name = "Shared" }); err != nil {
		t.Fatal(err)
	}
	if d.Node("heading").Name != "Shared" || d.Node("intro").Name != "Shared" || !d.CanUndo() {
		t.Fatal("shared property change did not apply")
	}
	if !d.Undo() || projectJSON(t, d.Project) != before || !reflect.DeepEqual(d.SelectedIDs(), []string{"heading", "intro"}) {
		t.Fatal("one undo did not restore the batch edit and selection")
	}
	if !d.Redo() || d.Node("heading").Name != "Shared" || d.Node("intro").Name != "Shared" {
		t.Fatal("one redo did not restore the batch edit")
	}
}

func TestMultiSelectionDuplicateDeleteAndMoveAreAtomic(t *testing.T) {
	d := testDocument(t)
	ids, err := d.DuplicateMany([]string{"heading", "intro"})
	if err != nil || len(ids) != 2 {
		t.Fatalf("duplicate siblings: ids=%v err=%v", ids, err)
	}
	if got := d.SelectedIDs(); !reflect.DeepEqual(got, ids) {
		t.Fatalf("duplicates were not selected: %v", got)
	}
	if !d.Undo() || d.Node(ids[0]) != nil || d.Node(ids[1]) != nil {
		t.Fatal("duplicating siblings did not produce one undo step")
	}
	before := projectJSON(t, d.Project)
	revision := d.Revision
	if err := d.MoveMany([]string{"heading", "display-name"}, "page", 0); err == nil {
		t.Fatal("mixed-parent move should fail")
	}
	if projectJSON(t, d.Project) != before || d.Revision != revision || d.CanUndo() {
		t.Fatal("rejected mixed-parent move partially mutated the document")
	}
	if err := d.MoveMany([]string{"heading", "intro"}, "display-name", -1); err == nil {
		t.Fatal("incompatible target should reject the full move")
	}
	if projectJSON(t, d.Project) != before || d.Revision != revision {
		t.Fatal("rejected target partially mutated the document")
	}
	if err := d.RemoveMany([]string{"heading", "intro"}); err != nil {
		t.Fatal(err)
	}
	if d.Node("heading") != nil || d.Node("intro") != nil || len(d.SelectedIDs()) != 1 || d.Selected != "page" {
		t.Fatal("batch delete did not remove siblings and select their parent")
	}
	if !d.Undo() || d.Node("heading") == nil || d.Node("intro") == nil {
		t.Fatal("batch delete did not undo in one step")
	}
}

func TestMultiSelectionRejectsLockedNodesAndCrossWindowSelection(t *testing.T) {
	p := viewdoc.NewProject()
	second := viewdoc.NewProject().Windows[0]
	second.ID = "other"
	second.Root.Walk(func(n *viewdoc.Node) bool { n.ID = "other-" + n.ID; return true })
	p.Windows = append(p.Windows, second)
	d, err := NewDocument(p)
	if err != nil {
		t.Fatal(err)
	}
	d.Select("heading", false)
	d.Select("other-heading", true)
	if got := d.SelectedIDs(); !reflect.DeepEqual(got, []string{"heading"}) {
		t.Fatalf("cross-window node entered selection: %v", got)
	}
	d.Node("intro").Locked = true
	before := projectJSON(t, d.Project)
	revision := d.Revision
	if err := d.RemoveMany([]string{"heading", "intro"}); err == nil {
		t.Fatal("locked selection should reject the entire delete")
	}
	if d.Node("heading") == nil || projectJSON(t, d.Project) != before || d.Revision != revision {
		t.Fatal("locked rejection partially mutated the document")
	}
	d.Node("intro").Locked = false
	d.Node("preferences").Locked = true
	before = projectJSON(t, d.Project)
	revision = d.Revision
	if err := d.RemoveMany([]string{"heading", "display-name"}); err == nil {
		t.Fatal("ancestor lock should reject the entire delete")
	}
	if d.Node("heading") == nil || d.Node("display-name") == nil || projectJSON(t, d.Project) != before || d.Revision != revision {
		t.Fatal("ancestor-lock rejection partially mutated the document")
	}
}

func TestInvalidEditsLeaveProjectHistoryAndSelectionUntouched(t *testing.T) {
	d := testDocument(t)
	operations := []struct {
		name string
		run  func() error
	}{
		{"cycle", func() error { return d.Move("preferences", "display-name", 0) }},
		{"self", func() error { return d.Move("preferences", "preferences", 0) }},
		{"root move", func() error { return d.Move("page", "preferences", 0) }},
		{"root remove", func() error { return d.Remove("page") }},
		{"root duplicate", func() error { _, e := d.Duplicate("page"); return e }},
		{"leaf add", func() error { _, e := d.Add("save", -1, "text"); return e }},
		{"nested page", func() error { _, e := d.Add("page", -1, "page"); return e }},
		{"tab placement", func() error { _, e := d.Add("page", -1, "tab"); return e }},
		{"bad index", func() error { _, e := d.Add("page", 999, "text"); return e }},
		{"identity edit", func() error { return d.Update("heading", "bad", func(n *viewdoc.Node) { n.ID = "save" }) }},
		{"structural edit", func() error { return d.Update("preferences", "bad", func(n *viewdoc.Node) { n.Children = nil }) }},
		{"invalid value", func() error {
			return d.Update("heading", "bad", func(n *viewdoc.Node) { n.Props["bad"] = make(chan int) })
		}},
	}
	for _, operation := range operations {
		t.Run(operation.name, func(t *testing.T) {
			before := projectJSON(t, d.Project)
			selected := d.Selected
			revision := d.Revision
			if err := operation.run(); err == nil {
				t.Fatal("invalid operation succeeded")
			}
			if projectJSON(t, d.Project) != before || d.Selected != selected || d.Revision != revision || d.CanUndo() {
				t.Fatal("failed operation mutated document")
			}
		})
	}
}

func TestLocksProtectSubtreesAndCanBeUndone(t *testing.T) {
	d := testDocument(t)
	if err := d.Update("preferences", "Lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	if !d.IsLocked("display-name") {
		t.Fatal("ancestor lock ignored")
	}
	if err := d.Update("display-name", "Edit", func(n *viewdoc.Node) { n.Name = "Changed" }); err == nil {
		t.Fatal("edited locked subtree")
	}
	if _, err := d.Add("preferences", -1, "text"); err == nil {
		t.Fatal("added to locked subtree")
	}
	if err := d.Remove("preferences"); err == nil {
		t.Fatal("removed locked node")
	}
	if err := d.Move("display-name", "page", -1); err == nil {
		t.Fatal("moved locked descendant")
	}
	if err := d.Update("preferences", "Unlock", func(n *viewdoc.Node) { n.Locked = false; n.Name = "Smuggled" }); err == nil {
		t.Fatal("unlock smuggled property edit")
	}
	if err := d.Update("preferences", "Unlock", func(n *viewdoc.Node) { n.Locked = false }); err != nil {
		t.Fatal(err)
	}
	if d.IsLocked("display-name") {
		t.Fatal("unlock did not release subtree")
	}
	if !d.Undo() || !d.IsLocked("preferences") {
		t.Fatal("unlock undo failed")
	}
}

func TestHistoryIsBoundedAndBranchesAfterUndo(t *testing.T) {
	d := testDocument(t)
	for i := 0; i < 205; i++ {
		if err := d.Update("heading", "Change", func(n *viewdoc.Node) { n.Props["level"] = i + 1 }); err != nil {
			t.Fatal(err)
		}
	}
	count := 0
	for d.Undo() {
		count++
	}
	if count != historyLimit {
		t.Fatalf("undo count %d", count)
	}
	if !d.Redo() {
		t.Fatal("redo missing")
	}
	if err := d.Update("heading", "Branch", func(n *viewdoc.Node) { n.Props["text"] = "A new branch" }); err != nil {
		t.Fatal(err)
	}
	if d.CanRedo() {
		t.Fatal("new edit retained old redo branch")
	}
}

func TestValidationRejectsCyclesDuplicatesAndSingletons(t *testing.T) {
	p := viewdoc.NewProject()
	p.Windows[0].Root.Children = append(p.Windows[0].Root.Children, p.Windows[0].Root)
	if _, err := NewDocument(p); err == nil {
		t.Fatal("cycle accepted")
	}
	p = viewdoc.NewProject()
	p.Windows[0].Root.Children[0].ID = "page"
	if _, err := NewDocument(p); err == nil {
		t.Fatal("duplicate ID accepted")
	}
	d := testDocument(t)
	if _, err := d.Add("page", 0, "titlebar"); err != nil {
		t.Fatal(err)
	}
	before := projectJSON(t, d.Project)
	if _, err := d.Add("page", 0, "titlebar"); err == nil {
		t.Fatal("second titlebar accepted")
	}
	if projectJSON(t, d.Project) != before {
		t.Fatal("rejected singleton add mutated project")
	}
}

func TestFailedSaveDoesNotResetDirty(t *testing.T) {
	d := testDocument(t)
	if err := d.Update("heading", "Change", func(n *viewdoc.Node) { n.Props["text"] = "Unsaved" }); err != nil {
		t.Fatal(err)
	}
	if err := d.Save(filepath.Join(t.TempDir(), "absent", "constructor.json")); err == nil {
		t.Fatal("save unexpectedly succeeded")
	}
	if !d.Dirty() {
		t.Fatal("failed save reset dirty checkpoint")
	}
}

func TestEveryPaletteComponentCanBeAdded(t *testing.T) {
	for _, spec := range viewdoc.Components() {
		if spec.RootOnly || len(spec.AllowedParents) > 0 {
			continue
		}
		d := testDocument(t)
		if _, err := d.Add("page", -1, spec.Type); err != nil {
			t.Errorf("add palette component %s: %v", spec.Type, err)
		}
	}
}

// Two of a kind are duplicated together: each copy has a name of its own.
func TestDuplicateManyOfOneKind(t *testing.T) {
	d := testDocument(t)
	first, err := d.Add("page", -1, "button")
	if err != nil {
		t.Fatal(err)
	}
	second, err := d.Add("page", -1, "button")
	if err != nil {
		t.Fatal(err)
	}
	ids, err := d.DuplicateMany([]string{first, second})
	if err != nil || len(ids) != 2 || ids[0] == ids[1] {
		t.Fatalf("duplicate two buttons: ids=%v err=%v", ids, err)
	}
	parent := d.Parent(first)
	var order []string
	for _, child := range parent.Children {
		order = append(order, child.ID)
	}
	if n := len(order); n < 4 || !reflect.DeepEqual(order[n-4:], []string{first, second, ids[0], ids[1]}) {
		t.Fatalf("the copies are not after the pair, in order: %v", order)
	}
	if !d.Undo() || d.Node(ids[0]) != nil || d.Node(ids[1]) != nil {
		t.Fatal("the pair's copies were not one step to undo")
	}
}
