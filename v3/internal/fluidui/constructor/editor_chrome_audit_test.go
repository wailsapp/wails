package constructor

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// arrowRoles are the parts of a composite control that Tab reaches as one stop and the
// arrows move between: a tab strip, a tree, a list, a radio group, a menu, a grid.
var arrowRoles = []fluidui.AccessibilityRole{fluidui.AccessibilityTab, fluidui.AccessibilityTreeItem, fluidui.AccessibilityListItem,
	fluidui.AccessibilityRadio, fluidui.AccessibilityMenuItem, fluidui.AccessibilityMenuItemCheckbox, fluidui.AccessibilityMenuItemRadio, fluidui.AccessibilityCell, fluidui.AccessibilityRow}

// dockOwned are the docking workspace's own parts (the workspace, each panel's
// content, a group's tab strip and page, a split's handle), which FluidUI's dock names
// or not for every application that docks panels. They are left to it.
func dockOwned(id string) bool { return id == "workspace" || strings.HasPrefix(id, "workspace::") }

// chromeProblems lists what a screen reader or the keyboard cannot use in the editor's
// own chrome as it stands: a control a person can focus that has no name, or one that
// Tab does not stop at and that is not part of a composite the arrows move through.
// The design on the canvas is the person's own and Problems checks it.
func chromeProblems(e *Editor) []string {
	stops := e.UI.TabStops()
	var found []string
	for _, n := range e.UI.AccessibilityTree() {
		if n.Actions&fluidui.AccessibilityFocus == 0 || n.Disabled || n.Offscreen || e.canvasNodes[n.WidgetID] != nil || dockOwned(n.WidgetID) {
			continue
		}
		if strings.TrimSpace(n.Name) == "" {
			found = append(found, fmt.Sprintf("%s (%s) has no name", n.WidgetID, n.Role))
		}
		if n.Role == "" {
			found = append(found, fmt.Sprintf("%s has no role", n.WidgetID))
		}
		if !slices.Contains(stops, n.WidgetID) && !slices.Contains(arrowRoles, n.Role) {
			found = append(found, fmt.Sprintf("%s (%s) is not reached by Tab", n.WidgetID, n.Role))
		}
	}
	return found
}

// TestTheEditorsChromeIsNamedAndReachable walks the editor's own surfaces: the toolbar,
// the Library's components and Layers, each page of the Inspector, the Problems panel
// and the command palette. Every control there that takes focus has a name and a role,
// and Tab stops at it, or it is part of a tab strip, tree, list, group or menu that the
// arrows move through once Tab has reached it. The Inspector's own controls are held to
// more than this, a name of their own, by TestInspectorControlsHaveTheirOwnNames.
func TestTheEditorsChromeIsNamedAndReachable(t *testing.T) {
	skipSlow(t)
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	problems := map[string][]string{}
	look := func(surface string) {
		e.Tick()
		if err := e.UI.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
		for _, p := range chromeProblems(e) {
			problems[p] = append(problems[p], surface)
		}
	}
	look("design")
	e.Document.Select("display-name", false)
	for _, tab := range []string{"Properties", "Style", "Motion", "Project", "History", "Database"} {
		e.inspectorTab, e.inspectorDirty = tab, true
		look("Inspector " + tab)
	}
	e.libraryTab, e.libraryDirty = "Layers", true
	look("Layers")
	e.ShowProblems()
	look("Problems")
	if err := e.OpenCommandPalette(); err != nil {
		t.Fatal(err)
	}
	look("command palette")
	e.CloseCommandPalette()
	var lines []string
	for p, surfaces := range problems {
		lines = append(lines, fmt.Sprintf("%s (on %s)", p, strings.Join(surfaces, ", ")))
	}
	sort.Strings(lines)
	if len(lines) > 0 {
		t.Fatalf("%d problems in the editor's chrome:\n%s", len(lines), strings.Join(lines, "\n"))
	}
}

// The audit finds what it is for: a control that takes focus with nothing to call it,
// and one Tab passes by.
func TestTheChromeAuditCatchesAnUnnamedControl(t *testing.T) {
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	if got := chromeProblems(e); len(got) > 0 {
		t.Skipf("the chrome has problems of its own: %v", got)
	}
	if err := e.UI.Add(&fluidui.Widget{ID: "audit:nameless", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{X: 600, Y: 400, W: 30, H: 30}}); err != nil {
		t.Fatal(err)
	}
	if err := e.UI.Add(&fluidui.Widget{ID: "audit:skipped", Kind: fluidui.ButtonKind, Text: "Skipped", SkipTab: true, Bounds: fluidui.Rect{X: 640, Y: 400, W: 80, H: 30}}); err != nil {
		t.Fatal(err)
	}
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(chromeProblems(e), "\n")
	if !strings.Contains(got, "audit:nameless (button) has no name") || !strings.Contains(got, "audit:skipped (button) is not reached by Tab") {
		t.Fatalf("the audit found:\n%s", got)
	}
}
