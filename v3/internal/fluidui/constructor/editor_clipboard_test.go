package constructor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var commandKey = fluidui.Modifiers{Meta: true}

// pressKey sends a key the way a keyboard does, through whatever has focus.
func pressKey(t *testing.T, e *Editor, key fluidui.Key, mods fluidui.Modifiers) {
	t.Helper()
	if err := e.UI.KeyDownWithModifiers(key, mods); err != nil {
		t.Fatal(err)
	}
	e.Tick()
}

// clipFixture has the canvas focused by a click, as a person has, and id selected.
func clipFixture(t *testing.T, id string) *Editor {
	t.Helper()
	e := editorFixture(t)
	editorClick(t, e, "design-hit:heading")
	if e.Document.Selected != "heading" || !strings.HasPrefix(e.UI.Focused(), "design-hit:") {
		t.Fatalf("the click selected %q and focused %q", e.Document.Selected, e.UI.Focused())
	}
	e.Document.Select(id, false) // some are below what this window shows
	e.Tick()
	return e
}

func childrenOf(e *Editor, parent string) []string { return childIDs(e.Document.Node(parent)) }

// allIDsDiffer fails when two components anywhere in the project share an ID.
func allIDsDiffer(t *testing.T, e *Editor) {
	t.Helper()
	seen := map[string]bool{}
	for _, w := range e.Document.Project.Windows {
		w.Root.Walk(func(n *viewdoc.Node) bool {
			if seen[n.ID] {
				t.Fatalf("two components are called %q", n.ID)
			}
			seen[n.ID] = true
			return true
		})
	}
}

func TestCopyThenPasteLeavesACopyBesideTheFirst(t *testing.T) {
	e := clipFixture(t, "heading")
	pressKey(t, e, fluidui.KeyC, commandKey)
	if e.Document.CanUndo() {
		t.Fatal("Copy changed the document")
	}
	pressKey(t, e, fluidui.KeyV, commandKey)
	got := childrenOf(e, "page")
	if len(got) != 5 || got[0] != "heading" || got[1] == "heading" || e.Document.Node(got[1]).Type != "heading" {
		t.Fatalf("after Paste the page holds %v", got)
	}
	if !slices.Equal(e.Document.SelectedIDs(), []string{got[1]}) {
		t.Fatalf("Paste selected %v, not %s", e.Document.SelectedIDs(), got[1])
	}
	if text := e.Document.Node(got[1]).Props["text"]; text != "Make yourself at home" {
		t.Fatalf("the copy says %v", text)
	}
	// Again: the clipboard is still full, and the third goes after the second.
	pressKey(t, e, fluidui.KeyV, commandKey)
	again := childrenOf(e, "page")
	if len(again) != 6 || again[1] != got[1] || e.Document.Node(again[2]).Type != "heading" {
		t.Fatalf("after a second Paste the page holds %v", again)
	}
	allIDsDiffer(t, e)
	if _, ok := e.UI.Bounds("design-hit:" + again[2]); !ok {
		t.Fatalf("the pasted heading is not on the canvas: %s", e.Status)
	}
}

func TestControlDoesWhatCommandDoes(t *testing.T) {
	e := clipFixture(t, "heading")
	pressKey(t, e, fluidui.KeyC, fluidui.Modifiers{Control: true})
	pressKey(t, e, fluidui.KeyV, fluidui.Modifiers{Control: true})
	if got := childrenOf(e, "page"); len(got) != 5 {
		t.Fatalf("after Ctrl+C and Ctrl+V the page holds %v", got)
	}
}

// Two of a kind copied together must not come out with one ID between them.
func TestAPastedGroupKeepsItsOrderAndHasNoTwoIDsAlike(t *testing.T) {
	e := clipFixture(t, "save")
	e.Document.Select("cancel", true) // chosen second, and first in the row
	e.Tick()
	pressKey(t, e, fluidui.KeyC, commandKey)
	pressKey(t, e, fluidui.KeyV, commandKey)
	pressKey(t, e, fluidui.KeyV, commandKey)
	got := childrenOf(e, "actions")
	if len(got) != 6 {
		t.Fatalf("after two Pastes of two buttons the row holds %v", got)
	}
	var labels []string
	for _, id := range got {
		labels = append(labels, e.Document.Node(id).Props["label"].(string))
	}
	if want := []string{"Cancel", "Save changes", "Cancel", "Save changes", "Cancel", "Save changes"}; !slices.Equal(labels, want) {
		t.Fatalf("the row reads %v", labels)
	}
	if !slices.Equal(e.Document.SelectedIDs(), got[4:]) {
		t.Fatalf("Paste selected %v, not %v", e.Document.SelectedIDs(), got[4:])
	}
	allIDsDiffer(t, e)
}

// A component and something inside it, both selected, are one thing to copy.
func TestCopyTakesAContainerOnceWithWhatIsInIt(t *testing.T) {
	e := clipFixture(t, "actions")
	e.Document.Select("save", true)
	e.Tick()
	pressKey(t, e, fluidui.KeyC, commandKey)
	if len(e.clip.nodes) != 1 {
		t.Fatalf("%d things were copied", len(e.clip.nodes))
	}
	pressKey(t, e, fluidui.KeyV, commandKey)
	got := childrenOf(e, "page")
	if len(got) != 5 || e.Document.Node(got[4]).Type != "row" || len(e.Document.Node(got[4]).Children) != 2 {
		t.Fatalf("after Paste the page holds %v", got)
	}
	allIDsDiffer(t, e)
}

func TestCutIsOneStepToUndoAndSoIsPaste(t *testing.T) {
	e := clipFixture(t, "heading")
	pressKey(t, e, fluidui.KeyX, commandKey)
	if got := childrenOf(e, "page"); slices.Contains(got, "heading") || len(got) != 3 {
		t.Fatalf("after Cut the page holds %v", got)
	}
	if e.Document.Selected != "page" {
		t.Fatalf("Cut left %q selected", e.Document.Selected)
	}
	pressKey(t, e, fluidui.KeyZ, commandKey)
	if got := childrenOf(e, "page"); len(got) != 4 || got[0] != "heading" || e.Document.CanUndo() {
		t.Fatalf("one Undo left %v, with more to undo: %v", got, e.Document.CanUndo())
	}
	if e.Document.Selected != "heading" {
		t.Fatalf("Undo left %q selected", e.Document.Selected)
	}
	pressKey(t, e, fluidui.KeyZ, fluidui.Modifiers{Meta: true, Shift: true})
	if got := childrenOf(e, "page"); len(got) != 3 {
		t.Fatalf("Redo left %v", got)
	}
	// The page is selected now, so what was cut goes in at its end.
	pressKey(t, e, fluidui.KeyV, commandKey)
	got := childrenOf(e, "page")
	if len(got) != 4 || e.Document.Node(got[3]).Type != "heading" {
		t.Fatalf("after Paste the page holds %v", got)
	}
	pressKey(t, e, fluidui.KeyZ, commandKey)
	if got := childrenOf(e, "page"); len(got) != 3 {
		t.Fatalf("one Undo of Paste left %v", got)
	}
	pressKey(t, e, fluidui.KeyZ, fluidui.Modifiers{Meta: true, Shift: true})
	if got := childrenOf(e, "page"); len(got) != 4 {
		t.Fatalf("Redo of Paste left %v", got)
	}
}

func TestCutGroupIsOneStep(t *testing.T) {
	e := clipFixture(t, "heading")
	e.Document.Select("save", true) // another parent: Cut does not need siblings
	e.Tick()
	pressKey(t, e, fluidui.KeyX, commandKey)
	if e.Document.Node("heading") != nil || e.Document.Node("save") != nil || len(e.clip.nodes) != 2 {
		t.Fatalf("Cut left heading or save, or took %d", len(e.clip.nodes))
	}
	pressKey(t, e, fluidui.KeyZ, commandKey)
	if e.Document.Node("heading") == nil || e.Document.Node("save") == nil || e.Document.CanUndo() {
		t.Fatal("one Undo did not bring both back")
	}
}

// Cut leaves the layout selected, and Paste puts the component back in it.
func TestCutThenPasteGoesBackIntoTheSameLayout(t *testing.T) {
	e := clipFixture(t, "cancel")
	pressKey(t, e, fluidui.KeyX, commandKey)
	pressKey(t, e, fluidui.KeyV, commandKey)
	got := childrenOf(e, "actions")
	if len(got) != 2 || got[0] != "save" || e.Document.Node(got[1]).Props["label"] != "Cancel" {
		t.Fatalf("after Cut and Paste the row holds %v", got)
	}
	if len(childrenOf(e, "page")) != 4 {
		t.Fatalf("the page holds %v", childrenOf(e, "page"))
	}
}

// A copied layout goes beside itself, as a duplicate does, however often it is pasted;
// a layout that was not copied takes the paste inside.
func TestPasteGoesIntoASelectedLayoutButNotIntoItsOwnCopy(t *testing.T) {
	e := clipFixture(t, "actions")
	pressKey(t, e, fluidui.KeyC, commandKey)
	pressKey(t, e, fluidui.KeyV, commandKey)
	pressKey(t, e, fluidui.KeyV, commandKey)
	page := childrenOf(e, "page")
	if len(page) != 6 || len(childrenOf(e, "actions")) != 2 || len(childrenOf(e, page[4])) != 2 || len(childrenOf(e, page[5])) != 2 {
		t.Fatalf("the page holds %v, and the rows %v %v %v", page, childrenOf(e, "actions"), childrenOf(e, page[4]), childrenOf(e, page[5]))
	}
	// Nor does it go into the one it was copied from, chosen again.
	e.Document.Select("actions", false)
	e.Tick()
	pressKey(t, e, fluidui.KeyV, commandKey)
	if len(childrenOf(e, "actions")) != 2 || len(childrenOf(e, "page")) != 7 {
		t.Fatalf("a third Paste left the row with %v and the page with %v", childrenOf(e, "actions"), childrenOf(e, "page"))
	}
	e.Document.Select("heading", false)
	e.Tick()
	pressKey(t, e, fluidui.KeyC, commandKey)
	e.Document.Select("preferences", false)
	e.Tick()
	pressKey(t, e, fluidui.KeyV, commandKey)
	card := childrenOf(e, "preferences")
	if len(card) != 4 || e.Document.Node(card[3]).Type != "heading" {
		t.Fatalf("the card holds %v: %s", card, e.Status)
	}
}

func TestPasteWithNothingSelectedGoesToTheEndOfTheWindow(t *testing.T) {
	e := clipFixture(t, "heading")
	pressKey(t, e, fluidui.KeyC, commandKey)
	e.Document.Selected, e.Document.Selection = "", nil
	e.Tick()
	pressKey(t, e, fluidui.KeyV, commandKey)
	got := childrenOf(e, "page")
	if len(got) != 5 || e.Document.Node(got[4]).Type != "heading" {
		t.Fatalf("the page holds %v: %s", got, e.Status)
	}
}

func TestTheWindowIsNotCopiedAndALockedComponentIsNotCut(t *testing.T) {
	e := clipFixture(t, "heading")
	e.Document.Select("page", false)
	e.Tick()
	pressKey(t, e, fluidui.KeyC, commandKey)
	pressKey(t, e, fluidui.KeyX, commandKey)
	if e.canPaste() || e.Document.CanUndo() {
		t.Fatal("the window itself was copied or cut")
	}
	if _, err := e.Document.Clip([]string{"page"}); err == nil {
		t.Fatal("the document copies a window")
	}
	if _, err := e.Document.Cut([]string{"heading", "page"}); err == nil || e.Document.Node("heading") == nil {
		t.Fatal("the document cuts a window, or half of a selection with one in it")
	}
	if err := e.Document.Update("actions", "Lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"actions", "save"} { // the locked row, and what it protects
		e.Document.Select(id, false)
		e.Tick()
		steps := len(e.Document.undo)
		pressKey(t, e, fluidui.KeyX, commandKey)
		if e.Document.Node(id) == nil || len(e.Document.undo) != steps || e.canPaste() {
			t.Fatalf("locked %s was cut", id)
		}
		if _, err := e.Document.Cut([]string{id}); err == nil {
			t.Fatalf("the document cuts locked %s", id)
		}
		if o, _ := option(e.contextOptions(id), "cut"); !o.Disabled {
			t.Fatalf("the menu offers to cut locked %s", id)
		}
	}
	// Copying changes nothing, so a locked component can be.
	pressKey(t, e, fluidui.KeyC, commandKey)
	if !e.canPaste() {
		t.Fatalf("a locked component was not copied: %s", e.Status)
	}
	// It cannot go back into the locked row it came from.
	steps := len(e.Document.undo)
	pressKey(t, e, fluidui.KeyV, commandKey)
	if len(e.Document.undo) != steps || len(childrenOf(e, "actions")) != 2 {
		t.Fatal("Paste went into a locked layout")
	}
}

func TestATextFieldKeepsCopyAndPasteForItsText(t *testing.T) {
	e := clipFixture(t, "heading")
	clipboard := &recordingClipboard{}
	e.UI.Clipboard = clipboard
	pressKey(t, e, fluidui.KeyC, commandKey)
	if !strings.Contains(clipboard.text, `"type": "heading"`) {
		t.Fatalf("the system clipboard has %q", clipboard.text)
	}
	held := len(e.clip.nodes)
	if err := e.UI.Focus("editor:search"); err != nil {
		t.Fatal(err)
	}
	e.UI.TextInput("but")
	e.Tick()
	pressKey(t, e, fluidui.KeyA, commandKey)
	pressKey(t, e, fluidui.KeyC, commandKey)
	if clipboard.text != "but" {
		t.Fatalf("Copy in a field put %q on the clipboard", clipboard.text)
	}
	pressKey(t, e, fluidui.KeyV, commandKey)
	pressKey(t, e, fluidui.KeyV, commandKey)
	if got := editorInfo(e, "editor:search").Text; got != "butbut" {
		t.Fatalf("Paste in a field left %q", got)
	}
	pressKey(t, e, fluidui.KeyA, commandKey)
	pressKey(t, e, fluidui.KeyX, commandKey)
	if got := editorInfo(e, "editor:search").Text; got != "" || clipboard.text != "butbut" {
		t.Fatalf("Cut in a field left %q, with %q on the clipboard", got, clipboard.text)
	}
	if e.Document.CanUndo() || len(childrenOf(e, "page")) != 4 || len(e.clip.nodes) != held {
		t.Fatal("keys in a field reached the components")
	}
}

func TestTheEditMenuCopiesCutsAndPastesComponents(t *testing.T) {
	e := menuEditor(t)
	e.UI.Blur()
	if states := e.MenuStates(); !states["copy"].Disabled || !states["cut"].Disabled || !states["paste"].Disabled {
		t.Fatalf("the window is selected, and the menu offers %+v", states)
	}
	e.Document.Select("heading", false)
	e.Tick()
	if states := e.MenuStates(); states["copy"].Disabled || states["cut"].Disabled || !states["paste"].Disabled {
		t.Fatalf("a component is selected and nothing copied, and the menu offers %+v", states)
	}
	e.RunMenuCommand("paste") // disabled, so nothing
	e.RunMenuCommand("copy")
	if e.MenuStates()["paste"].Disabled {
		t.Fatal("Paste is off after Copy")
	}
	e.RunMenuCommand("paste")
	e.Tick()
	got := childrenOf(e, "page")
	if len(got) != 5 || e.Document.Node(got[1]).Type != "heading" || e.Document.Selected != got[1] {
		t.Fatalf("after the menu's Copy and Paste the page holds %v", got)
	}
	e.RunMenuCommand("cut")
	e.Tick()
	if got := childrenOf(e, "page"); len(got) != 4 {
		t.Fatalf("after the menu's Cut the page holds %v", got)
	}
	e.RunMenuCommand("undo")
	if got := childrenOf(e, "page"); len(got) != 5 {
		t.Fatalf("Undo of the menu's Cut left %v", got)
	}

	// A locked component can be copied and not cut.
	if err := e.Document.Update("intro", "Lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	e.Document.Select("intro", false)
	e.Tick()
	if states := e.MenuStates(); states["copy"].Disabled || !states["cut"].Disabled {
		t.Fatalf("a locked component is selected, and the menu offers %+v", states)
	}

	// In a field the three are about its text: nothing is selected in it, so only Paste.
	e.UI.Clipboard = &recordingClipboard{}
	if err := e.UI.Focus("editor:search"); err != nil {
		t.Fatal(err)
	}
	e.Document.Select("heading", false)
	if states := e.MenuStates(); !states["copy"].Disabled || !states["cut"].Disabled || states["paste"].Disabled {
		t.Fatalf("a field has focus, and the menu offers %+v", states)
	}
	before := len(childrenOf(e, "page"))
	e.RunMenuCommand("paste")
	e.Tick()
	if len(childrenOf(e, "page")) != before {
		t.Fatal("the menu's Paste in a field pasted a component")
	}

	// Nor are they about components where the design is not showing.
	e.UI.Blur()
	e.Preview = true
	if states := e.MenuStates(); !states["copy"].Disabled || !states["paste"].Disabled {
		t.Fatalf("in Preview the menu offers %+v", states)
	}
}

func TestTheComponentMenuCopiesCutsAndPastes(t *testing.T) {
	e := clipFixture(t, "heading")
	for _, value := range []string{"cut", "copy"} {
		if o, ok := option(e.contextOptions("heading"), value); !ok || o.Disabled {
			t.Fatalf("%s is missing or off for a component", value)
		}
		if o, ok := option(e.contextOptions("page"), value); !ok || !o.Disabled {
			t.Fatalf("%s is missing or on for the window", value)
		}
	}
	if o, ok := option(e.contextOptions("heading"), "paste"); !ok || !o.Disabled {
		t.Fatal("Paste is missing, or on with nothing copied")
	}
	e.contextAction("intro", "copy") // not the selected one: the menu's component is taken
	if o, _ := option(e.contextOptions("heading"), "paste"); o.Disabled {
		t.Fatal("Paste is off after Copy")
	}
	e.contextAction("heading", "paste")
	got := childrenOf(e, "page")
	if len(got) != 5 || e.Document.Node(got[1]).Type != "text" {
		t.Fatalf("after Copy and Paste from the menu the page holds %v", got)
	}
	e.contextAction("heading", "cut")
	if e.Document.Node("heading") != nil {
		t.Fatal("Cut from the menu left the heading")
	}
	if o, _ := option(e.contextOptions("page"), "paste"); o.Disabled {
		t.Fatal("the window's menu will not paste")
	}
}

func TestAGroupsMenuCopiesCutsAndPastes(t *testing.T) {
	e := groupFixture(t)
	if o, _ := option(e.contextOptions("intro"), "paste"); !o.Disabled {
		t.Fatal("Paste is on with nothing copied")
	}
	e.contextAction("intro", "copy")
	if len(e.clip.nodes) != 2 {
		t.Fatalf("the group's Copy took %d", len(e.clip.nodes))
	}
	e.contextAction("intro", "paste")
	got := childrenOf(e, "page")
	if len(got) != 6 || e.Document.Node(got[2]).Type != "heading" || e.Document.Node(got[3]).Type != "text" {
		t.Fatalf("after the group's Copy and Paste the page holds %v", got)
	}
	if !slices.Equal(e.Document.SelectedIDs(), got[2:4]) {
		t.Fatalf("Paste selected %v", e.Document.SelectedIDs())
	}
	e.contextAction(got[2], "cut")
	if len(childrenOf(e, "page")) != 4 {
		t.Fatalf("after the group's Cut the page holds %v", childrenOf(e, "page"))
	}
	e.undo()
	if len(childrenOf(e, "page")) != 6 {
		t.Fatal("one Undo did not bring the group back")
	}
	// With the window among them there is nothing to copy.
	e.Document.Select("page", false)
	e.Document.Select("heading", true)
	e.Tick()
	for _, value := range []string{"cut", "copy"} {
		if o, _ := option(e.contextOptions("heading"), value); !o.Disabled {
			t.Fatalf("%s is on for a group with the window in it", value)
		}
	}
}

const pastedInto = `{
  "version": 1, "name": "Other",
  "windows": [
    {"id": "main", "name": "Main", "title": "Other", "width": 400, "height": 300,
     "root": {"id": "content", "type": "page", "children": [
       {"id": "title", "type": "heading", "props": {"text": "Already here"}}
     ]}}
  ]
}`

// The clipboard is the editor's, so it is still full in the next view, where the
// copy needs an ID that view does not have. Its wires come along as written, and
// one the project's code does not answer is counted.
func TestPasteIntoAnotherViewOfTheProject(t *testing.T) {
	f := followProject(t)
	e := f.e
	wired := strings.Replace(followedView, `{"id": "title", "type": "heading", "props": {"text": "Before"}}`,
		`{"id": "title", "type": "heading", "props": {"text": "Before"}, "bindings": {"text": {"source": "model.title", "mode": "oneWay"}}},
       {"id": "go", "type": "button", "props": {"label": "Go"}, "events": {"click": "model.gone"}}`, 1)
	if wired == followedView {
		t.Fatal("the fixture has changed")
	}
	f.write("stats"+viewdoc.ViewFileSuffix, wired)
	f.write("other"+viewdoc.ViewFileSuffix, pastedInto)
	f.settle()
	e.Document.Select("title", false)
	e.Document.Select("go", true)
	e.Tick()
	e.copyComponents()
	if err := e.OpenProject(filepath.Join(f.directory, "other"+viewdoc.ViewFileSuffix)); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if e.Document.Project.Name != "Other" {
		t.Fatalf("the other view did not open: %s", e.Status)
	}
	if !e.canPaste() {
		t.Fatal("the clipboard was emptied by opening another view")
	}
	e.pasteComponents() // the window is selected, so at its end
	got := childrenOf(e, "content")
	if len(got) != 3 || got[0] != "title" || got[1] == "title" || e.Document.Node(got[1]).Props["text"] != "Before" || e.Document.Node(got[2]).Type != "button" {
		t.Fatalf("the other view holds %v: %s", got, e.Status)
	}
	allIDsDiffer(t, e)
	if bindings, _ := e.Document.Node(got[1]).Bindings(); bindings["text"].Source != "model.title" {
		t.Fatalf("the heading's binding came as %+v", bindings)
	}
	if events, _ := e.Document.Node(got[2]).Events(); events["click"] != "model.gone" {
		t.Fatalf("the button's event came as %+v", events)
	}
	if !strings.Contains(e.Status, "1 of its bindings and events have a problem") {
		t.Fatalf("the status says %q", e.Status)
	}
	if !e.Document.Undo() || len(childrenOf(e, "content")) != 1 || e.Document.CanUndo() {
		t.Fatal("Paste into another view is not one step")
	}
}

func TestDocumentPasteRefusesWhatCannotGoThere(t *testing.T) {
	d, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Paste(nil, "page", true); err == nil {
		t.Fatal("an empty clipboard was pasted")
	}
	clip, err := d.Clip([]string{"save", "heading"})
	if err != nil || len(clip) != 2 || !strings.Contains(string(clip[0]), `"heading"`) {
		t.Fatalf("Clip gave %d, the first %s: %v", len(clip), clip, err)
	}
	// A heading holds nothing: all of the paste is refused, not half.
	if _, err := d.Paste(clip, "intro", true); err == nil || d.CanUndo() {
		t.Fatalf("a text took a paste inside it: %v", err)
	}
	if _, err := d.Paste(clip, "nowhere", false); err == nil {
		t.Fatal("a paste went beside nothing")
	}
	added, err := d.Paste(clip, "intro", false)
	if err != nil || len(added) != 2 {
		t.Fatalf("Paste added %v: %v", added, err)
	}
	children := d.Node("page").Children
	if children[2].ID != added[0] || children[3].ID != added[1] || children[2].Type != "heading" || children[2].Name == "Heading" {
		t.Fatalf("the paste is %s %q then %s", children[2].Type, children[2].Name, children[3].Type)
	}
	if !slices.Equal(d.SelectedIDs(), added) || d.Selected != added[1] {
		t.Fatalf("Paste selected %v", d.SelectedIDs())
	}
	if !d.Undo() || len(d.Node("page").Children) != 4 || d.CanUndo() {
		t.Fatal("Paste is not one step")
	}
}
