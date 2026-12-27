package constructor

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// notesPage is a page a feature adds from its own file: what the Inspector knows of it
// is what registerInspectorPage was given.
func notesPage(offered func(*Editor) bool, before string) inspectorPage {
	return inspectorPage{Label: "Notes", Icon: lucide.NotebookPen, Before: before, Offered: offered,
		Fields: func(e *Editor, parent string, width float64, y *float64) ([]*fluidui.Widget, error) {
			defs := []*fluidui.Widget{{ID: "notes:about", Parent: parent, Kind: fluidui.TextKind, Text: "Notes on " + e.Document.Selected, Size: 11, Flex: absolute(0, *y, width, 18)}}
			*y += 21
			field := &fluidui.Widget{ID: "notes:text", Parent: parent, Kind: fluidui.InputKind, Flex: absolute(0, *y, width, 32)}
			*y += 46
			return append(defs, field), nil
		}}
}

func TestAFeatureAddsAnInspectorPageFromItsOwnFile(t *testing.T) {
	t.Cleanup(registerInspectorPage(notesPage(nil, "")))
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.selectNode("heading")
	e.inspectorDirty = true
	e.Tick()
	tabs, _ := inspectorStrip(e)
	at := slices.Index(tabs, "Notes")
	if at < 0 || tabs[at+1] != "History" {
		t.Fatalf("the tabs are %v: Notes should be in front of History", tabs)
	}
	editorClick(t, e, "inspector:tab:Notes")
	if e.inspectorTab != "Notes" || !editorInfo(e, "inspector:tab:Notes").Checked {
		t.Fatalf("a press on Notes left the Inspector on %q", e.inspectorTab)
	}
	if title := editorInfo(e, inspectorTabTitle); title.Text != "Notes" {
		t.Fatalf("the heading says %q", title.Text)
	}
	about := editorInfo(e, "notes:about")
	if about.Text != "Notes on heading" {
		t.Fatalf("the page says %q", about.Text)
	}
	strip := editorBounds(t, e, "inspector:tab:Notes")
	field := editorBounds(t, e, "notes:text")
	panel, _ := e.Workspace.ContentBounds("inspector")
	if field.Y < strip.Y+strip.H || field.X < panel.X+inspectorInset-1 || field.X+field.W > panel.X+panel.W-inspectorInset+1 {
		t.Fatalf("the page's field is at %+v, under the strip at %+v in a panel at %+v", field, strip, panel)
	}
	if inspectorTabIcon("Notes") != lucide.NotebookPen {
		t.Fatal("the tab does not draw the page's icon")
	}
	// What has focus on the page has it again after the page is built again.
	e.inspectorFocus = "notes:text"
	e.inspectorDirty = true
	e.Tick()
	if e.UI.Focused() != "notes:text" {
		t.Fatalf("after a rebuild %q has the keyboard", e.UI.Focused())
	}
	// A page is the whole Inspector whatever is selected, as Project and History are.
	root := e.Document.CurrentWindow().Root
	e.Document.Select("heading", false)
	for _, child := range root.Children {
		if child.ID != "heading" {
			e.Document.Select(child.ID, true)
			break
		}
	}
	if len(e.Document.SelectedIDs()) < 2 {
		t.Fatalf("the fixture has only %v to select", e.Document.SelectedIDs())
	}
	e.inspectorDirty = true
	e.Tick()
	if _, ok := e.UI.Lookup("notes:about"); !ok {
		t.Fatal("a selection of several components took the page away")
	}
}

func TestAnInspectorPageIsOfferedOnlyWhereItSaysAndWhereItAsks(t *testing.T) {
	onlyViews := func(e *Editor) bool { return viewdoc.IsViewFile(e.Path) }
	t.Cleanup(registerInspectorPage(notesPage(onlyViews, "Motion")))
	e := editorFixture(t)
	if tabs := e.inspectorTabLabels(); slices.Contains(tabs, "Notes") {
		t.Fatalf("constructor.json offers %v", tabs)
	}
	e.SetPath("main" + viewdoc.ViewFileSuffix)
	tabs := e.inspectorTabLabels()
	if at := slices.Index(tabs, "Notes"); at < 0 || tabs[at+1] != "Motion" {
		t.Fatalf("a view offers %v: Notes should be in front of Motion", tabs)
	}
}

func TestAnInspectorPageThatFailsSaysSo(t *testing.T) {
	for name, fields := range map[string]func(*Editor, string, float64, *float64) ([]*fluidui.Widget, error){
		"an error": func(*Editor, string, float64, *float64) ([]*fluidui.Widget, error) {
			return nil, errors.New("the notes file cannot be read")
		},
		"a panic": func(*Editor, string, float64, *float64) ([]*fluidui.Widget, error) {
			panic("the notes file cannot be read")
		},
	} {
		t.Run(name, func(t *testing.T) {
			page := notesPage(nil, "")
			page.Fields = fields
			t.Cleanup(registerInspectorPage(page))
			e := editorFixture(t)
			layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
			e.inspectorTab, e.inspectorDirty = "Notes", true
			e.Tick()
			if !strings.HasPrefix(e.Status, "Couldn't show the Notes page: ") || !strings.HasSuffix(e.Status, "the notes file cannot be read. The details are in the Console") {
				t.Fatalf("the status says %q", e.Status)
			}
			if _, ok := e.UI.Lookup(inspectorFailureMessage); !ok {
				t.Fatal("the Inspector does not say why")
			}
			if _, ok := e.UI.Lookup("inspector:tab:Notes"); !ok {
				t.Fatal("the failed page lost its tab")
			}
		})
	}
}

func TestAnAddedPageGoesInFrontOfAnalysisWhenItAsks(t *testing.T) {
	t.Cleanup(registerInspectorPage(notesPage(nil, "Analysis")))
	e := editorFixture(t)
	e.ProjectAnalysis = &ProjectAnalysis{}
	tabs := e.inspectorTabLabels()
	if at := slices.Index(tabs, "Notes"); at < 0 || at+1 >= len(tabs) || tabs[at+1] != "Analysis" {
		t.Fatalf("the tabs are %v: Notes should be in front of Analysis", tabs)
	}
}

func TestAPageWhoseOfferPanicsIsNotOffered(t *testing.T) {
	page := notesPage(func(*Editor) bool { panic("offered broke") }, "")
	t.Cleanup(registerInspectorPage(page))
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.inspectorTab, e.inspectorDirty = "Notes", true
	e.Tick()
	if tabs, _ := inspectorStrip(e); slices.Contains(tabs, "Notes") {
		t.Fatalf("the strip offers %v", tabs)
	}
	if _, ok := e.UI.Lookup("editor:inspector"); !ok {
		t.Fatalf("the Inspector is gone; status %q", e.Status)
	}
}

func TestInspectorPagesRefuseWhatWouldCollide(t *testing.T) {
	for name, page := range map[string]inspectorPage{
		"no label":      {Fields: notesPage(nil, "").Fields},
		"no fields":     {Label: "Notes"},
		"a built-in":    {Label: "History", Fields: notesPage(nil, "").Fields},
		"a second copy": notesPage(nil, ""),
	} {
		t.Run(name, func(t *testing.T) {
			if name == "a second copy" {
				t.Cleanup(registerInspectorPage(notesPage(nil, "")))
			}
			defer func() {
				if recover() == nil {
					t.Fatal("it was registered")
				}
			}()
			registerInspectorPage(page)
		})
	}
}
