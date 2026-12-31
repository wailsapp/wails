package constructor

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// styledHeading is an editor on the Style page of the heading, which sets two properties.
func styledHeading(t *testing.T) *Editor {
	t.Helper()
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	if err := e.Document.Update("heading", "Style it", func(n *viewdoc.Node) {
		n.Style = map[string]string{"width": "200px", "font-size": "18px"}
	}); err != nil {
		t.Fatal(err)
	}
	e.selectNode("heading")
	e.inspectorTab, e.inspectorDirty = "Style", true
	e.Tick()
	return e
}

// styleFieldsShown are the style properties the page has a field for, in order.
func styleFieldsShown(e *Editor) []string {
	var keys []string
	for _, w := range e.UI.Inspect() {
		key, ok := strings.CutPrefix(w.ID, "style:")
		if !ok || strings.Contains(key, ":") || strings.HasPrefix(w.ID, styleSetOnly) {
			continue
		}
		keys = append(keys, key)
	}
	if _, fill := e.UI.Lookup("inspector:fill:label"); fill && !slices.Contains(keys, "background") {
		keys = append(keys, "background")
	}
	return keys
}

func TestTheStyleGroupsHoldEveryProperty(t *testing.T) {
	var all []string
	for _, group := range styleGroups {
		for _, key := range group.keys {
			if slices.Contains(all, key) {
				t.Errorf("%s is in two groups", key)
			}
			all = append(all, key)
		}
	}
	e := styledHeading(t)
	shown := styleFieldsShown(e)
	slices.Sort(shown)
	slices.Sort(all)
	if !slices.Equal(shown, all) {
		t.Fatalf("the page shows %v, and the groups hold %v", shown, all)
	}
	for _, group := range styleGroups {
		if _, ok := e.UI.Lookup(styleGroupID(group.name)); !ok {
			t.Errorf("no heading for %s", group.name)
		}
	}
}

func TestAStyleGroupFoldsAndSaysWhatItHides(t *testing.T) {
	e := styledHeading(t)
	editorClick(t, e, styleGroupID("Size"))
	for _, key := range []string{"width", "height", "min-width"} {
		if slices.Contains(styleFieldsShown(e), key) {
			t.Fatalf("%s is shown in a folded group", key)
		}
	}
	heading := editorInfo(e, styleGroupID("Size"))
	if heading.Text != "Size · 1 set" {
		t.Fatalf("the folded heading says %q", heading.Text)
	}
	if !slices.Contains(styleFieldsShown(e), "padding") {
		t.Fatal("folding Size folded Spacing too")
	}
	if e.UI.Focused() != styleGroupID("Size") {
		t.Fatalf("%q has the keyboard after folding", e.UI.Focused())
	}
	// It stays folded for another component, and through a rebuild, until it is opened.
	e.selectNode(e.Document.CurrentWindow().Root.ID)
	e.inspectorDirty = true
	e.Tick()
	if slices.Contains(styleFieldsShown(e), "width") {
		t.Fatal("Size opened again for another component")
	}
	editorClick(t, e, styleGroupID("Size"))
	if !slices.Contains(styleFieldsShown(e), "width") {
		t.Fatal("Size did not open")
	}
}

func TestShowOnlySetStyleProperties(t *testing.T) {
	e := styledHeading(t)
	editorClick(t, e, styleGroupID("Text")) // folded, but the switch opens everything
	editorClick(t, e, styleSetOnly)
	shown := styleFieldsShown(e)
	slices.Sort(shown)
	if !slices.Equal(shown, []string{"font-size", "width"}) {
		t.Fatalf("only set shows %v", shown)
	}
	if editorInfo(e, styleGroupID("Spacing")).ID != "" {
		t.Fatal("a group with nothing set has its heading")
	}
	if w, _ := e.UI.Lookup(styleGroupID("Size")); w == nil || w.Kind != fluidui.TextKind {
		t.Fatal("a heading that cannot fold is still a button")
	}
	// A field cleared while it is listed stays, so the keyboard is not lost with it.
	if err := e.Document.Update("heading", "Clear width", func(n *viewdoc.Node) { delete(n.Style, "width") }); err != nil {
		t.Fatal(err)
	}
	e.inspectorDirty = true
	e.Tick()
	if !slices.Contains(styleFieldsShown(e), "width") {
		t.Fatal("clearing width took its field away")
	}
	// Another selection starts the list again.
	e.selectNode(e.Document.CurrentWindow().Root.ID)
	e.inspectorDirty = true
	e.Tick()
	if empty := editorInfo(e, styleSetOnly+":empty"); !strings.Contains(empty.Text, "No style properties are set") {
		t.Fatalf("an unstyled component's list says %q, and shows %v", empty.Text, styleFieldsShown(e))
	}
	editorClick(t, e, styleSetOnly)
	if !slices.Contains(styleFieldsShown(e), "padding") {
		t.Fatal("turning the switch off did not bring back every property")
	}
}

func TestStyleGroupHeadingsSayWhetherTheyAreOpen(t *testing.T) {
	e := styledHeading(t)
	expanded := func() fluidui.AccessibilityBoolean {
		for _, node := range e.UI.AccessibilityTree() {
			if node.WidgetID == styleGroupID("Size") {
				return node.Expanded
			}
		}
		t.Fatal("the Size heading is not in the accessibility tree")
		return fluidui.AccessibilityBoolean("")
	}
	if expanded() != fluidui.AccessibilityTrue {
		t.Fatalf("an open group is announced as %v", expanded())
	}
	editorClick(t, e, styleGroupID("Size"))
	if expanded() != fluidui.AccessibilityFalse {
		t.Fatalf("a folded group is announced as %v", expanded())
	}
}
