package constructor

import (
	"errors"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// faultInspector makes the page for node's tab fail with fault, until the test ends.
func faultInspector(t *testing.T, node, tab string, fault func(e *Editor) error) {
	t.Helper()
	saved := inspectorPageBuild
	t.Cleanup(func() { inspectorPageBuild = saved })
	inspectorPageBuild = func(e *Editor) error {
		if e.Document.Selected == node && e.inspectorTab == tab {
			return fault(e)
		}
		return saved(e)
	}
}

func consoleLinesWith(e *Editor, text string) int {
	n := 0
	for _, line := range e.console.lines {
		if strings.Contains(line, text) {
			n++
		}
	}
	return n
}

// failingEditor is an editor with a second component selected after the first one's
// Properties page was shown, so that the page left over from it would show if the
// second's failed to build and nothing replaced it.
func failingEditor(t *testing.T, fault func(e *Editor) error) (e *Editor, other string) {
	t.Helper()
	e = editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	for _, child := range e.Document.CurrentWindow().Root.Children {
		if child.ID != "heading" {
			other = child.ID
			break
		}
	}
	if other == "" {
		t.Fatal("the fixture has one component")
	}
	e.inspectorTab = "Properties"
	e.selectNode("heading")
	e.Tick()
	if _, ok := e.UI.Lookup("property:$name"); !ok {
		t.Fatalf("no Properties page for the heading; status %q", e.Status)
	}
	faultInspector(t, other, "Properties", fault)
	e.selectNode(other)
	e.inspectorDirty = true
	e.Tick()
	return e, other
}

func TestAnInspectorPageThatFailsShowsWhy(t *testing.T) {
	for name, fault := range map[string]func(e *Editor) error{
		"an error": func(*Editor) error { return errors.New("the binding list is broken\nsecond line") },
		"a panic":  func(*Editor) error { panic("index out of range") },
		"a widget the toolkit refuses": func(e *Editor) error {
			// Two widgets with one ID: Replace refuses the page and keeps what it had.
			root := &fluidui.Widget{ID: "editor:inspector", Parent: inspectorBody, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column}}
			twice := &fluidui.Widget{ID: "property:twice", Parent: root.ID, Kind: fluidui.TextKind, Text: "one"}
			return e.UI.Replace(root.ID, root, twice, &fluidui.Widget{ID: "property:twice", Parent: root.ID, Kind: fluidui.TextKind, Text: "two"})
		},
	} {
		t.Run(name, func(t *testing.T) {
			e, other := failingEditor(t, fault)
			message, ok := e.UI.Lookup(inspectorFailureMessage)
			if !ok {
				t.Fatalf("no failure panel; status %q", e.Status)
			}
			node := e.Document.Node(other)
			if !strings.Contains(message.Text, "("+node.Type+" · "+other+")") {
				t.Errorf("the panel says %q, which does not name %s", message.Text, other)
			}
			if strings.Contains(message.Text, "second line") {
				t.Errorf("the panel says the whole failure: %q", message.Text)
			}
			if _, stale := e.UI.Lookup("property:$name"); stale {
				t.Error("the heading's page is still shown, as though it were this component's")
			}
			if !strings.HasPrefix(e.Status, "Couldn't show the Properties page of") || !strings.Contains(e.Status, other) {
				t.Errorf("the status says %q", e.Status)
			}
			if _, ok := e.UI.Lookup("inspector:tab:Style"); !ok {
				t.Error("the panel has no tabs to leave it by")
			}
			if got := consoleLinesWith(e, "The Inspector couldn't build"); got != 1 {
				t.Errorf("the Console has %d lines about it", got)
			}
			// Built again with the same failure, it is not written again.
			e.inspectorDirty = true
			e.Tick()
			if got := consoleLinesWith(e, "The Inspector couldn't build"); got != 1 {
				t.Errorf("after a rebuild the Console has %d lines about it", got)
			}
			// Another tab is one press away, and it builds.
			editorClick(t, e, "inspector:tab:Style")
			if _, ok := e.UI.Lookup(inspectorFailureMessage); ok {
				t.Fatalf("the Style page did not replace the panel; status %q", e.Status)
			}
		})
	}
}

func TestTheFailureDetailsCopy(t *testing.T) {
	e, other := failingEditor(t, func(*Editor) error { panic("nil map") })
	clip := &fakeClipboard{}
	e.UI.Clipboard = clip
	editorClick(t, e, inspectorFailureCopy)
	for _, want := range []string{"Page: the Properties page of", other, "Error: panic: nil map", "goroutine"} {
		if !strings.Contains(clip.text, want) {
			t.Errorf("the details do not say %q:\n%s", want, clip.text)
		}
	}
	if e.Status != "Copied what failed" {
		t.Errorf("the status says %q", e.Status)
	}
}

func TestTheFailurePanelStandsWithoutItsTabs(t *testing.T) {
	// When the strip is what fails, the panel is built again without it.
	e, _ := failingEditor(t, func(*Editor) error { return errors.New("broken") })
	defs := e.inspectorFailureWidgets(inspectorBody, e.panelWidth("inspector"), inspectorFailure{Page: "the Properties page", Message: "broken"}, false)
	for _, w := range defs {
		if strings.HasPrefix(w.ID, "inspector:tab") {
			t.Fatalf("a panel without its tabs has %s", w.ID)
		}
	}
	if err := e.installInspector(defs); err != nil {
		t.Fatal(err)
	}
	if message, ok := e.UI.Lookup(inspectorFailureMessage); !ok || !strings.Contains(message.Text, "broken") {
		t.Fatalf("no panel, or it says %q", message.Text)
	}
}
