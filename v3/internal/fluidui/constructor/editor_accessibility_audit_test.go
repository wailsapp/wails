package constructor

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// surfaceProblems lists what a screen reader or the keyboard cannot use among the
// controls of one of the editor's surfaces, the widgets in says belong to it:
//
//   - a control a person can focus that has no name, or no role;
//   - a choice named only by the value it shows, which reads as "Default" and no more;
//   - two controls of one kind with one name, which neither a screen reader nor an
//     agent can tell apart;
//   - a control Tab does not stop at that is not part of a tab strip, tree, list,
//     group or menu the arrows move through;
//   - a Tab stop that comes before one above it, or before one to its left on its own
//     row, so Tab does not go the way the surface reads.
//
// A disabled control still needs its name, as a screen reader still reads it, but
// Tab passes it by.
func surfaceProblems(e *Editor, in func(id string) bool) []string {
	shown := map[string]string{}
	for _, w := range e.UI.Inspect() {
		shown[w.ID] = strings.TrimSpace(w.Text)
	}
	stops := e.UI.TabStops()
	var found []string
	named := map[string][]string{}
	bounds := map[string]fluidui.Rect{}
	for _, n := range e.UI.AccessibilityTree() {
		if n.Actions&fluidui.AccessibilityFocus == 0 || !in(n.WidgetID) || e.canvasNodes[n.WidgetID] != nil || dockOwned(n.WidgetID) {
			continue
		}
		bounds[n.WidgetID] = n.Bounds
		name := strings.Join(strings.Fields(n.Name), " ")
		switch {
		case name == "":
			found = append(found, fmt.Sprintf("%s (%s) has no name", n.WidgetID, n.Role))
		case n.Role == fluidui.AccessibilityComboBox && name == shown[n.WidgetID]:
			found = append(found, fmt.Sprintf("%s (%s) is named only by its value %q", n.WidgetID, n.Role, name))
		}
		if n.Role == "" {
			found = append(found, fmt.Sprintf("%s has no role", n.WidgetID))
		}
		if name != "" {
			key := fmt.Sprintf("%q (%s)", name, n.Role)
			named[key] = append(named[key], n.WidgetID)
		}
		if !n.Disabled && !slices.Contains(stops, n.WidgetID) && !slices.Contains(arrowRoles, n.Role) {
			found = append(found, fmt.Sprintf("%s (%s) is not reached by Tab", n.WidgetID, n.Role))
		}
	}
	for key, ids := range named {
		if len(ids) > 1 {
			sort.Strings(ids)
			found = append(found, fmt.Sprintf("%s names %d controls: %s", key, len(ids), strings.Join(ids, ", ")))
		}
	}
	// The toolkit's own parts of a control, such as a dialog's close button, keep
	// the order the toolkit gives them.
	var previous string
	for _, id := range stops {
		b, ok := bounds[id]
		if !ok || strings.Contains(id, "::") {
			continue
		}
		if previous != "" && readsBefore(b, bounds[previous]) {
			found = append(found, fmt.Sprintf("Tab goes from %s to %s, which reads before it", previous, id))
		}
		previous = id
	}
	return found
}

// readsBefore says whether b reads before a: it is on a's row and wholly to its left,
// or wholly above a, in a's column or one to its left. Controls side by side whose tops
// differ a little are on one row. Going up into a column to the right is how a page in
// columns reads, as from the foot of a list of projects to the templates beside it.
func readsBefore(b, a fluidui.Rect) bool {
	const slack = 2
	overlap := min(a.Y+a.H, b.Y+b.H) - max(a.Y, b.Y)
	if overlap >= min(a.H, b.H)/2 {
		return b.X+b.W <= a.X+slack
	}
	return b.Y+b.H <= a.Y+slack && b.X < a.X+a.W-slack
}

// inside says whether a widget is, or is inside, one of roots.
func inside(e *Editor, roots ...string) func(string) bool {
	parent := map[string]string{}
	for _, w := range e.UI.Inspect() {
		parent[w.ID] = w.Parent
	}
	return func(id string) bool {
		for at, seen := id, 0; at != "" && seen < 64; at, seen = parent[at], seen+1 {
			if slices.Contains(roots, at) {
				return true
			}
		}
		return false
	}
}

// prefixed says whether a widget's ID begins with one of prefixes.
func prefixed(prefixes ...string) func(string) bool {
	return func(id string) bool {
		for _, p := range prefixes {
			if strings.HasPrefix(id, p) {
				return true
			}
		}
		return false
	}
}

// auditLog gathers what surfaceProblems finds on each surface.
type auditLog map[string][]string

func (a auditLog) look(t *testing.T, e *Editor, surface string, in func(*Editor) func(string) bool) {
	t.Helper()
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	for _, p := range surfaceProblems(e, in(e)) {
		a[p] = append(a[p], surface)
	}
}

func (a auditLog) report(t *testing.T, what string) {
	t.Helper()
	var lines []string
	for p, surfaces := range a {
		lines = append(lines, fmt.Sprintf("%s (on %s)", p, strings.Join(surfaces, ", ")))
	}
	sort.Strings(lines)
	if len(lines) > 0 {
		t.Fatalf("%d problems in %s:\n%s", len(lines), what, strings.Join(lines, "\n"))
	}
}

// TestTheDockPartsAreNamedReachableAndInReadingOrder walks Layers, each page of the
// Inspector a constructor.json project has, and the Problems panel.
func TestTheDockPartsAreNamedReachableAndInReadingOrder(t *testing.T) {
	skipSlow(t)
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	found := auditLog{}
	e.libraryTab, e.libraryDirty = "Layers", true
	found.look(t, e, "Layers", func(*Editor) func(string) bool { return prefixed("layers:") })
	e.Document.Select("display-name", false)
	// The Logic page with an event and a rule of two conditions, so its condition
	// editor and the simulator's event show.
	e.logicDraft = map[string]string{
		"services": "[]",
		"events":   `[{"name":"changed"}]`,
		"rules":    `[{"id":"filtered","name":"Filtered","enabled":true,"trigger":{"type":"event","params":{"name":"changed"}},"conditions":[{"type":"equals","left":"${event.kind}","right":"created"},{"type":"platform","left":"linux"}],"actions":[]}]`,
	}
	if !e.applyLogicDraft() {
		t.Fatalf("the logic was not applied: %s", e.Status)
	}
	for _, tab := range []string{"Properties", "Style", "Motion", "Logic", "Database", "Project", "History"} {
		e.inspectorTab, e.inspectorDirty = tab, true
		found.look(t, e, "Inspector "+tab, func(e *Editor) func(string) bool { return inside(e, inspectorBody, inspectorHeadRoot) })
		if tab == "Logic" {
			for _, id := range []string{"logic:condition:0:1:platform", "logic:simulation:event"} {
				if _, ok := e.UI.Lookup(id); !ok {
					t.Errorf("the audit did not reach %s", id)
				}
			}
		}
	}
	e.ShowProblems()
	found.look(t, e, "Problems", func(*Editor) func(string) bool { return prefixed("problems:") })
	found.report(t, "the dock")
}

// TestTheDataAndRulesTabsAreNamedReachableAndInReadingOrder walks a views project's
// Data tab with every field open, so its checks, defaults, money and suggested values
// show, a new object's suggested fields, and the Rules tab with a rule open.
func TestTheDataAndRulesTabsAreNamedReachableAndInReadingOrder(t *testing.T) {
	skipSlow(t)
	views := copyFolder(t, stockViews)
	mustChange(t)(viewgen.NewObject(views, "line", []viewgen.FieldSpec{{Name: "Qty", Type: "int"}, {Name: "Price", Type: "money"}, {Name: "DueOn", Type: "time"}, {Name: "Opens", Type: "timeOfDay"}, {Name: "Done", Type: "bool"}, {Name: "Stage", Type: "string"}}))
	stages := []string{"Open", "Doing", "Done"}
	mustChange(t)(viewgen.UpdateObject(views, "line", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "stage", viewgen.FieldSettings{Choices: &stages})
	}))
	// A line holds a product's record, a product a supplier's by its name alone, and
	// a product picks many lines through a link, so the reference and link controls show.
	mustChange(t)(viewgen.NewObject(views, "supplier", []viewgen.FieldSpec{{Name: "Name", Type: "string"}}))
	mustChange(t)(viewgen.AddField(views, "line", viewgen.FieldSpec{Name: "Product", Type: "string"}))
	mustChange(t)(viewgen.AddField(views, "product", viewgen.FieldSpec{Name: "Supplier", Type: "string"}))
	product := "product"
	mustChange(t)(viewgen.UpdateObject(views, "line", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "product", viewgen.FieldSettings{References: &product})
	}))
	mustChange(t)(viewgen.NewLink(views, "stocking", "product", "supplier"))
	view := filepath.Join(views, "stock"+viewdoc.ViewFileSuffix)
	found := auditLog{}
	data := func(*Editor) func(string) bool { return prefixed("data:") }
	e := openDataTab(t, view)
	found.look(t, e, "Data", data)
	for _, object := range []string{"product", "line"} {
		if !e.dataObjects.open[object] {
			pressWidget(t, e, "data:object:"+object)
		}
		for _, info := range e.UI.Inspect() {
			if strings.HasPrefix(info.ID, "data:object:"+object+":field:") && strings.Count(info.ID, ":") == 4 {
				pressWidget(t, e, info.ID)
			}
		}
	}
	found.look(t, e, "Data, every field open", data)
	// What each section adds is there to be read: checks, a default, money, the
	// suggested computed values, and a flow through a field's choices.
	for _, id := range []string{"data:object:line:field:qty:checks:min", "data:object:line:field:due_on:fill:default-of", "data:object:line:field:price:currency:code",
		"data:object:line:computed-preset", "data:object:line:field:stage:flow:forward", "data:object:product:field:qty:required",
		"data:object:line:field:product:reference:object", "data:object:line:field:product:reference:display", "data:object:product:field:supplier:reference:suggested",
		"data:object:product:links:picks:stocking", "data:object:product:links:new"} {
		if _, ok := e.UI.Lookup(id); !ok {
			t.Errorf("the audit did not reach %s", id)
		}
	}
	typeText(t, e, "data:new", "booking")
	if _, ok := e.UI.Lookup("data:new:suggested:use"); !ok {
		t.Error("the audit did not reach a new object's suggested fields")
	}
	found.look(t, e, "Data, a new object's suggested fields", data)
	r := openRulesTab(t, view)
	rules := func(*Editor) func(string) bool { return prefixed("rules:") }
	found.look(t, r, "Rules", rules)
	chooseOption(t, r, "rules:new:on", "create")
	rule := strings.TrimSuffix(r.UI.Focused(), ":name")
	if !strings.HasPrefix(rule, "rules:") {
		t.Fatalf("a new rule put the keyboard on %q", r.UI.Focused())
	}
	pressWidget(t, r, rule+":condition:add")
	chooseOption(t, r, rule+":action:add", "set")
	found.look(t, r, "Rules, a rule open", rules)
	found.report(t, "the Data and Rules tabs")
}

// TestTheStartScreenIsNamedReachableAndInReadingOrder walks wails' Start screen as a
// first run shows it and as a person with recent projects sees it.
func TestTheStartScreenIsNamedReachableAndInReadingOrder(t *testing.T) {
	skipSlow(t)
	found := auditLog{}
	start := func(e *Editor) func(string) bool { return inside(e, startPage) }
	for _, window := range []float64{1100, 1600} {
		f := startEditor(t)
		layoutEditor(t, f.e, fluidui.Rect{W: window, H: 900})
		found.look(t, f.e, fmt.Sprintf("first run at %.0f", window), start)
		f.e.RecentProjects = []string{t.TempDir(), t.TempDir()}
		f.e.start.built = ""
		found.look(t, f.e, fmt.Sprintf("with recent projects at %.0f", window), start)
	}
	found.report(t, "the Start screen")
}

// TestTheMenusAndCommandPaletteAreNamedAndReachable opens each of the editor's menus,
// with every submenu of the menu a window without a frame has, Layers' menu, and the
// command palette, and reads what each holds.
func TestTheMenusAndCommandPaletteAreNamedAndReachable(t *testing.T) {
	skipSlow(t)
	e := editorFixture(t)
	e.SetTopBar(TopBar{Height: 48, Drag: true, Menu: true, Controls: true})
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	found := auditLog{}
	menuOf := func(menu string) func(*Editor) func(string) bool {
		return func(*Editor) func(string) bool { return prefixed(menu + "::a11y:menu") }
	}
	for _, menu := range []string{"editor:more", "editor:theme", appMenuButton} {
		if err := e.UI.OpenMenu(menu); err != nil {
			t.Fatalf("%s: %v", menu, err)
		}
		found.look(t, e, menu, menuOf(menu))
		// Each submenu opens as the pointer rests on what opens it.
		for _, n := range e.UI.AccessibilityTree() {
			if !strings.HasPrefix(n.WidgetID, menu+"::a11y:menu:0:") || n.Popup == "" {
				continue
			}
			e.UI.PointerMove(n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2)
			found.look(t, e, menu+" "+n.Name, menuOf(menu))
		}
		e.UI.KeyDown(fluidui.KeyEscape, false)
		e.Tick()
	}
	e.libraryTab, e.libraryDirty = "Layers", true
	e.Tick()
	if err := e.UI.OpenContextMenu(layersMenu, 40, 200); err != nil {
		t.Fatalf("Layers' menu: %v", err)
	}
	found.look(t, e, "Layers' menu", menuOf(layersMenu))
	e.UI.KeyDown(fluidui.KeyEscape, false)
	if err := e.OpenCommandPalette(); err != nil {
		t.Fatal(err)
	}
	found.look(t, e, "command palette", func(e *Editor) func(string) bool { return inside(e, commandPaletteDialog) })
	e.CloseCommandPalette()
	found.report(t, "the menus")
}

// The audit finds what it is for: a control with no name, two with one name, one Tab
// passes by, and Tab going up the page.
func TestTheSurfaceAuditCatchesWhatItLooksFor(t *testing.T) {
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	for _, w := range []*fluidui.Widget{
		{ID: "audit:low", Kind: fluidui.ButtonKind, Text: "Low", Bounds: fluidui.Rect{X: 600, Y: 500, W: 60, H: 30}},
		{ID: "audit:nameless", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{X: 600, Y: 400, W: 30, H: 30}},
		{ID: "audit:twin-a", Kind: fluidui.ButtonKind, Text: "Twin", Bounds: fluidui.Rect{X: 600, Y: 600, W: 60, H: 30}},
		{ID: "audit:twin-b", Kind: fluidui.ButtonKind, Text: "Twin", Bounds: fluidui.Rect{X: 700, Y: 600, W: 60, H: 30}},
		{ID: "audit:skipped", Kind: fluidui.ButtonKind, Text: "Skipped", SkipTab: true, Bounds: fluidui.Rect{X: 600, Y: 700, W: 80, H: 30}},
	} {
		if err := e.UI.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(surfaceProblems(e, prefixed("audit:")), "\n")
	for _, want := range []string{
		"audit:nameless (button) has no name",
		`"Twin" (button) names 2 controls: audit:twin-a, audit:twin-b`,
		"audit:skipped (button) is not reached by Tab",
		"Tab goes from audit:low to audit:nameless, which reads before it",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the audit did not find %q; it found:\n%s", want, got)
		}
	}
}
