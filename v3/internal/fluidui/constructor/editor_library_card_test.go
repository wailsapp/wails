package constructor

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// cardFixture has a window, so that the Library's rows are where a pointer can reach.
func cardFixture(t *testing.T) *Editor {
	t.Helper()
	e := editorFixture(t)
	e.UI.MeasureWidget = measureFixed
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.refresh()
	e.Tick()
	return e
}

// cardShown is what the Library's card is showing, by what is on screen.
func cardShown(t *testing.T, e *Editor) string {
	t.Helper()
	w, ok := e.UI.Lookup(libraryCardID)
	if !ok {
		t.Fatal("the card is not mounted")
	}
	if !w.Open {
		return ""
	}
	return e.libraryCard.shown
}

func pointAt(t *testing.T, e *Editor, id string) {
	t.Helper()
	b := editorBounds(t, e, id)
	e.UI.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	e.Tick()
}

func clickInfo(t *testing.T, e *Editor, typeName string) {
	t.Helper()
	pointAt(t, e, "palette:"+typeName)
	pointAt(t, e, paletteInfoPrefix+typeName)
	editorClick(t, e, paletteInfoPrefix+typeName)
	e.Tick()
}

func TestLibraryRowsHaveNoTooltip(t *testing.T) {
	e := cardFixture(t)
	for _, spec := range e.paletteMatches("") {
		w, ok := e.UI.Lookup("palette:" + spec.Type)
		if !ok {
			t.Fatalf("%s has no row", spec.Type)
		}
		if w.Tooltip != "" {
			t.Fatalf("%s has a tooltip: %q", spec.Type, w.Tooltip)
		}
	}
}

// A built-in component's tile is half the panel wide, which holds about twelve letters,
// so a longer name has a shorter tile label; the hover card gives the name in full.
func TestLibraryTileNamesFit(t *testing.T) {
	e := cardFixture(t)
	for _, spec := range e.paletteMatches("") {
		if viewdoc.CurrentProjectComponents()[spec.Type] != nil {
			continue
		}
		w, ok := e.UI.Lookup("palette:" + spec.Type)
		if !ok {
			t.Fatalf("%s has no row", spec.Type)
		}
		if n := len([]rune(w.Text)); n > 12 {
			t.Errorf("%s: tile label %q is %d letters; give it a shorter one in paletteLabels", spec.Type, w.Text, n)
		}
	}
}

// Every component in the Library has to show something a person can see, and what
// shows is the real thing: the widgets its own node compiles to, in the project's theme.
func TestEveryLibraryComponentHasAPreview(t *testing.T) {
	skipSlow(t)
	e := cardFixture(t)
	specs := e.paletteMatches("")
	if len(specs) < 50 {
		t.Fatalf("only %d components", len(specs))
	}
	for _, spec := range specs {
		assertPreview(t, e, spec.Type)
	}
}

func TestAProjectComponentHasAPreview(t *testing.T) {
	e := tileEditor(t)
	e.refresh()
	e.Tick()
	assertPreview(t, e, "stat-tile")
}

func assertPreview(t *testing.T, e *Editor, typeName string) {
	t.Helper()
	e.ShowLibraryCard(typeName)
	e.Tick()
	if got := cardShown(t, e); got != typeName {
		t.Fatalf("%s: the card shows %q; status %s", typeName, got, e.Status)
	}
	node, ok := e.UI.Bounds(viewdoc.WidgetID(previewNodeID))
	if !ok || node.W < 1 || node.H < 1 {
		t.Fatalf("%s has an empty preview: %+v", typeName, node)
	}
	root, _ := e.UI.Lookup(viewdoc.WidgetID(previewRootID))
	if root.Theme == nil || *root.Theme != e.canvasTheme() {
		t.Fatalf("%s is not in the project's theme", typeName)
	}
	stage := editorBounds(t, e, libraryCardStage)
	if node.X < stage.X-.5 || node.Y < stage.Y-.5 || node.X+node.W > stage.X+stage.W+.5 || node.Y+node.H > stage.Y+stage.H+.5 {
		t.Fatalf("%s runs off the stage: %+v on %+v", typeName, node, stage)
	}
	parts := 0
	for _, w := range e.UI.Inspect() {
		if strings.HasPrefix(w.ID, viewdoc.WidgetID(previewNodeID)) && !w.Hidden && w.Bounds.W > 0 && w.Bounds.H > 0 {
			parts++
			if strings.Contains(w.Text, "Unsupported component") {
				t.Fatalf("%s has no renderer", typeName)
			}
		}
	}
	if parts == 0 {
		t.Fatalf("%s drew nothing", typeName)
	}
}

func TestMovingThroughTheLibraryOpensNothing(t *testing.T) {
	e := cardFixture(t)
	for _, name := range []string{"row", "column", "grid", "card"} {
		pointAt(t, e, "palette:"+name)
		if editorInfo(e, paletteInfoPrefix+name).Hidden {
			t.Fatalf("the row %s offers no preview", name)
		}
		for range 5 {
			e.UI.AnimationTime += 1
			e.UI.StepHoverCards()
			e.Tick()
		}
		if got := cardShown(t, e); got != "" {
			t.Fatalf("resting on %s opened %q", name, got)
		}
	}
	if !editorInfo(e, paletteInfoPrefix+"column").Hidden {
		t.Fatal("a row the pointer has left still offers its preview")
	}
}

func TestLibraryCardOpensSwitchesAndCloses(t *testing.T) {
	e := cardFixture(t)
	clickInfo(t, e, "row")
	if got := cardShown(t, e); got != "row" {
		t.Fatalf("the button opened %q", got)
	}
	if e.widgets[libraryCardName].Text != "Row" || e.widgets[libraryCardAbout].Text == "" {
		t.Fatalf("the card says %q, %q", e.widgets[libraryCardName].Text, e.widgets[libraryCardAbout].Text)
	}
	pointAt(t, e, "editor:search")
	if editorInfo(e, paletteInfoPrefix+"row").Hidden || cardShown(t, e) != "row" {
		t.Fatal("the row the card is about lost its button")
	}
	card, library := editorBounds(t, e, libraryCardID), editorBounds(t, e, e.Workspace.ContentID("library"))
	if card.X < library.X+library.W {
		t.Fatalf("the card covers the Library: %+v over %+v", card, library)
	}
	pointAt(t, e, "palette:column")
	if got := cardShown(t, e); got != "column" {
		t.Fatalf("moving to the column row left %q", got)
	}
	if moved := editorBounds(t, e, libraryCardID); moved.Y != card.Y {
		t.Fatalf("the card jumped from %+v to %+v", card, moved)
	}
	// Its own button closes it, and the press must not open it again.
	clickInfo(t, e, "column")
	if got := cardShown(t, e); got != "" {
		t.Fatalf("the button left %q open", got)
	}
	if _, ok := e.UI.Lookup(viewdoc.WidgetID(previewRootID)); ok {
		t.Fatal("the preview outlived the card")
	}
	clickInfo(t, e, "column")
	if got := cardShown(t, e); got != "column" {
		t.Fatalf("the button did not open it again: %q", got)
	}
}

func TestEscapeClosesTheLibraryCard(t *testing.T) {
	e := cardFixture(t)
	if !e.UI.FocusWidget("palette:row") {
		t.Fatal("no focus on the row")
	}
	e.Tick()
	if editorInfo(e, paletteInfoPrefix+"row").Hidden {
		t.Fatal("the focused row offers no preview, so the keyboard cannot reach it")
	}
	e.UI.KeyDown(fluidui.KeyTab, false)
	e.Tick()
	if e.UI.Focused() != paletteInfoPrefix+"row" {
		t.Fatalf("Tab went to %q", e.UI.Focused())
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if got := cardShown(t, e); got != "row" {
		t.Fatalf("Enter opened %q", got)
	}
	if e.UI.Focused() != paletteInfoPrefix+"row" {
		t.Fatalf("the card took the focus to %q", e.UI.Focused())
	}
	e.UI.KeyDown(fluidui.KeyTab, false)
	e.Tick()
	next := paletteRow(e.UI.Focused())
	if next == "" || next == "row" {
		t.Fatalf("Tab went to %q", e.UI.Focused())
	}
	if got := cardShown(t, e); got != next {
		t.Fatalf("moving the focus to %s left %q", next, got)
	}
	e.UI.KeyDown(fluidui.KeyEscape, false)
	e.Tick()
	if got := cardShown(t, e); got != "" {
		t.Fatalf("Escape left %q open", got)
	}
	if paletteRow(e.UI.Focused()) != next {
		t.Fatalf("Escape moved the focus to %q", e.UI.Focused())
	}
}

// The press that closes the card is the press that starts what the person came for.
func TestPressingARowClosesTheCardAndStillActs(t *testing.T) {
	e := cardFixture(t)
	clickInfo(t, e, "card")
	before := e.Document.Revision
	editorClick(t, e, "palette:card")
	if got := cardShown(t, e); got != "" {
		t.Fatalf("a press on the row left %q open", got)
	}
	if e.Document.Revision == before {
		t.Fatal("the click that closed the card did not insert")
	}
}

func TestDraggingARowClosesTheCardAndStillDrops(t *testing.T) {
	e := cardFixture(t)
	clickInfo(t, e, "card")
	if got := cardShown(t, e); got != "card" {
		t.Fatalf("the card did not open: %q", got)
	}
	nodes := len(e.Document.CurrentWindow().Root.Children)
	page := editorBounds(t, e, "design-hit:page")
	dragTo(t, e, "palette:card", page.X+page.W/2, page.Y+page.H-20)
	if got := cardShown(t, e); got != "" {
		t.Fatalf("a drag left %q open", got)
	}
	if len(e.Document.CurrentWindow().Root.Children) != nodes+1 {
		t.Fatal("the drag that closed the card did not place the component")
	}
}

func TestLibraryCardLeavesTheDocumentAlone(t *testing.T) {
	e := cardFixture(t)
	e.selectNode(e.Document.CurrentWindow().Root.Children[0].ID)
	e.Tick()
	revision, selected, canUndo, unsaved := e.Document.Revision, e.Document.Selected, e.Document.CanUndo(), e.Unsaved()
	nodes := len(e.Document.CurrentWindow().Root.Children)
	for _, name := range []string{"button", "table", "chart", "dialog", "sheet", "tab"} {
		e.ShowLibraryCard(name)
		e.Tick()
		if got := cardShown(t, e); got != name {
			t.Fatalf("%s: the card shows %q", name, got)
		}
	}
	e.reportBuild(e.UI.CloseHoverCard(libraryCardID))
	e.Tick()
	if e.Document.Revision != revision || e.Document.Selected != selected || e.Document.CanUndo() != canUndo || e.Unsaved() != unsaved || len(e.Document.CurrentWindow().Root.Children) != nodes {
		t.Fatal("previewing changed the document")
	}
	if _, ok := e.canvasNodes[viewdoc.WidgetID(previewNodeID)]; ok {
		t.Fatal("the preview got onto the canvas")
	}
}

func TestLibraryCardClosesWithItsRow(t *testing.T) {
	e := cardFixture(t)
	e.ShowLibraryCard("button")
	e.Tick()
	if !e.UI.FocusWidget("editor:search") {
		t.Fatal("search missing")
	}
	e.UI.TextInput("table")
	e.Tick()
	e.Tick()
	if got := cardShown(t, e); got != "" {
		t.Fatalf("the card outlived its row: %q", got)
	}
}

func TestLibraryCardFollowsTheAppearance(t *testing.T) {
	e := cardFixture(t)
	e.ShowLibraryCard("button")
	e.Tick()
	light := e.canvasTheme()
	e.themeTarget.Dark = !e.themeTarget.Dark
	e.refresh()
	e.Tick()
	if e.canvasTheme() == light {
		t.Skip("this project has one look")
	}
	root, ok := e.UI.Lookup(viewdoc.WidgetID(previewRootID))
	if !ok || *root.Theme != e.canvasTheme() || cardShown(t, e) != "button" {
		t.Fatal("the preview kept the old appearance")
	}
}

func TestRightClickingAProjectComponentOffersWhatItsCardDoes(t *testing.T) {
	skipSlow(t)
	open := func(t *testing.T, e *Editor, name string) {
		t.Helper()
		e.Tick()
		b := editorBounds(t, e, "palette:"+name)
		e.UI.SecondaryPointerDown(b.X+b.W/2, b.Y+b.H/2)
		e.Tick()
	}
	choose := func(e *Editor, steps int) {
		for range steps {
			e.UI.KeyDown(fluidui.KeyDown, false)
		}
		e.UI.KeyDown(fluidui.KeyEnter, false)
		e.Tick()
	}
	t.Run("delete", func(t *testing.T) {
		e, _ := deleteFixture(t)
		open(t, e, "stat-tile")
		choose(e, 3)
		if !e.widgets[deleteDialog].Open || !strings.Contains(e.widgets[deleteDialog].Text, "stat-tile") {
			t.Fatalf("Delete asked nothing: %+v, status %q", e.widgets[deleteDialog].Text, e.Status)
		}
	})
	t.Run("clone", func(t *testing.T) {
		e, _ := deleteFixture(t)
		open(t, e, "stat-tile")
		choose(e, 2)
		if !e.wizard.open || e.wizard.start != startClone || e.wizard.source != "stat-tile" || e.wizard.step != stepDetails {
			t.Fatalf("wizard %+v", e.wizard)
		}
		if e.wizard.componentName() != "stat-tile-copy" {
			t.Fatalf("offered %q", e.wizard.componentName())
		}
	})
	t.Run("a clone stays in the section of what it copies", func(t *testing.T) {
		e, dir := deleteFixture(t)
		writeComponent(t, e, dir, "shown", strings.Replace(usedTile, `{"version": 1,`, `{"version": 1, "category": "display",`, 1))
		e.wizard.showClone("shown")
		e.Tick()
		if e.wizard.category != "display" || e.widgets[wizardCategory].Choice != "display" {
			t.Fatalf("the copy goes in %q, and the field says %q", e.wizard.category, e.widgets[wizardCategory].Choice)
		}
	})
	t.Run("edit", func(t *testing.T) {
		e, _ := deleteFixture(t)
		open(t, e, "stat-tile")
		choose(e, 1)
		if e.component == nil || e.component.name != "stat-tile" {
			t.Fatalf("not editing it: %+v, status %q", e.component, e.Status)
		}
	})
	t.Run("a built-in component has no menu", func(t *testing.T) {
		e, _ := deleteFixture(t)
		open(t, e, "button")
		if w, ok := e.UI.Lookup(paletteCell + "button"); !ok || w.Kind == fluidui.ContextMenuKind {
			t.Fatalf("built-in row %+v", w)
		}
	})
}
