package constructor

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestPaletteGroupsUseTwoColumnsAndKeyboardDisclosure(t *testing.T) {
	e := editorFixture(t)
	var first, second fluidui.WidgetInfo
	for _, w := range e.UI.Inspect() {
		if parent := editorInfo(e, w.Parent); parent.Parent == "palette:section:layout:content:row:0" && w.Kind == fluidui.ButtonKind && !strings.HasPrefix(w.ID, "palette:info:") {
			if first.ID == "" {
				first = w
			} else {
				second = w
			}
		}
	}
	if first.ID == "" || second.ID == "" || first.Bounds.Y != second.Bounds.Y || second.Bounds.X <= first.Bounds.X+first.Bounds.W {
		t.Fatalf("palette is not a two-column grid: %+v %+v", first.Bounds, second.Bounds)
	}
	activateInspectorAction(t, e, "palette:category:layout")
	if !e.paletteFolded["layout"] || !editorInfo(e, first.ID).Hidden || !editorInfo(e, "palette:category:layout").Focused {
		t.Fatal("keyboard disclosure did not collapse or retain focus")
	}
	e.UI.KeyDown(fluidui.KeySpace, false)
	e.Tick()
	if e.paletteFolded["layout"] || editorInfo(e, first.ID).Hidden {
		t.Fatal("space did not reopen palette category")
	}
}

func TestPaletteSearchExpandsAndRestoresFoldedGroups(t *testing.T) {
	e := editorFixture(t)
	activateInspectorAction(t, e, "palette:category:inputs")
	if !e.paletteFolded["inputs"] {
		t.Fatal("inputs did not fold")
	}
	if !e.UI.FocusWidget("editor:search") {
		t.Fatal("search missing")
	}
	e.UI.TextInput("button")
	e.Tick()
	if editorInfo(e, "palette:button").Hidden || editorInfo(e, "palette:button").ID == "" || !editorInfo(e, "editor:search").Focused {
		t.Fatal("search did not reveal folded result or keep input focus")
	}
	activateInspectorAction(t, e, "palette:category:inputs")
	if !e.paletteFolded["inputs"] || editorInfo(e, "palette:button").Hidden {
		t.Fatal("search disclosure changed saved fold state")
	}
	e.UI.FocusWidget("editor:search")
	_ = e.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Control: true})
	e.UI.KeyDown(fluidui.KeyBackspace, false)
	e.Tick()
	if !editorInfo(e, "palette:button").Hidden {
		t.Fatal("clearing search did not restore folded state")
	}
}

func TestEditorPanelTabsSupportArrowKeys(t *testing.T) {
	e := editorFixture(t)
	// What the Library shows is chosen from its header, by the keyboard as well.
	if !e.UI.FocusWidget(panelViewID("library")) {
		t.Fatal("the Library's view cannot be focused")
	}
	for _, key := range []fluidui.Key{fluidui.KeyEnter, fluidui.KeyDown, fluidui.KeyEnter} {
		e.UI.KeyDown(key, false)
		e.Tick()
	}
	if e.libraryTab != "Layers" || editorInfo(e, layersTree).ID == "" {
		t.Fatalf("the keyboard did not show Layers: %q", e.libraryTab)
	}
	if !e.UI.FocusWidget("inspector:tab:Properties") {
		t.Fatal("properties tab is not selected")
	}
	e.UI.KeyDown(fluidui.KeyRight, false)
	e.Tick()
	if e.inspectorTab != "Style" || !editorInfo(e, "inspector:tab:Style").Focused || editorInfo(e, "style:background").ID == "" {
		t.Fatal("arrow key did not select Style and retain tab focus")
	}
	e.UI.KeyDown(fluidui.KeyLeft, false)
	e.Tick()
	if e.inspectorTab != "Properties" || !editorInfo(e, "inspector:tab:Properties").Focused {
		t.Fatal("arrow key did not return to Properties")
	}
}
