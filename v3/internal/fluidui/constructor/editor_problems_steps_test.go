package constructor

import (
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// hiddenProblemsEditor is a view open in Design as it opens, with Problems hidden, and
// components of kind added to its window.
func hiddenProblemsEditor(t *testing.T, kind string, props map[string]any, n int) (*Editor, []string) {
	t.Helper()
	e := consoleEditor(t)
	e.ShowStage(stageDesign)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 860})
	var ids []string
	for range n {
		id, err := e.Document.Add(e.Document.CurrentWindow().Root.ID, -1, kind)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.Document.Update(id, "Set up", func(node *viewdoc.Node) {
			for k, v := range props {
				node.Props[k] = v
			}
		}); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	e.refresh()
	e.Tick()
	e.Tick()
	if e.Workspace.Showing(problemsPanel) {
		t.Fatal("Design opened with Problems showing")
	}
	return e, ids
}

func commandNamed(e *Editor, id string) (EditorCommand, bool) {
	for _, c := range e.Commands() {
		if c.ID == id {
			return c, true
		}
	}
	return EditorCommand{}, false
}

// View › Show Problems puts the panel under the canvas, and the same command hides it
// again. It is a command like any other, so the palette and an agent have it too.
func TestTheViewMenuShowsAndHidesProblems(t *testing.T) {
	e, _ := hiddenProblemsEditor(t, "image", map[string]any{"src": "", "alt": ""}, 1)
	if got := e.MenuStates()[problemsToggleID]; got.Label != "Show Problems" || got.Disabled {
		t.Fatalf("menu state %+v", got)
	}
	inView := false
	for _, menu := range AppMenus() {
		for _, c := range menu.Commands {
			inView = inView || menu.Label == "View" && c.ID == problemsToggleID
		}
	}
	if !inView {
		t.Fatal("Show Problems is not in the View menu")
	}
	if c, ok := commandNamed(e, problemsToggleID); !ok || c.Title != "Show Problems" || c.Interactive != "" || c.Hidden {
		t.Fatalf("command %+v (listed %t)", c, ok)
	}
	e.RunMenuCommand(problemsToggleID)
	e.Tick()
	if !e.Workspace.Showing(problemsPanel) || !e.designProblems.checked {
		t.Fatalf("Problems is not showing and checked: %v", showing(e))
	}
	if got := e.MenuStates()[problemsToggleID].Label; got != "Hide Problems" {
		t.Fatalf("menu says %q", got)
	}
	if err := e.RunCommand(problemsToggleID); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if e.Workspace.Showing(problemsPanel) {
		t.Fatal("the command did not hide Problems again")
	}
}

// The canvas's Problems button counts the window on the canvas while the panel is
// hidden, without checking the rest of the design, and pressing it shows the panel.
func TestTheCanvasProblemsButtonCountsTheWindow(t *testing.T) {
	e, _ := hiddenProblemsEditor(t, "image", map[string]any{"src": "", "alt": ""}, 2)
	info := editorInfo(e, problemsButtonID)
	if info.ID == "" {
		t.Fatal("the canvas has no Problems button")
	}
	count, whole := e.problemsCount()
	if count < 2 || whole {
		t.Fatalf("count %d, whole %t", count, whole)
	}
	if want := "Problems: "; !strings.HasPrefix(info.Text, want) || !strings.Contains(e.widgets[problemsButtonID].Tooltip, "in this window") {
		t.Fatalf("button %q, tooltip %q", info.Text, e.widgets[problemsButtonID].Tooltip)
	}
	if e.designProblems.checked {
		t.Fatal("the whole design was checked for the button")
	}
	header := e.Workspace.HeaderID("canvas")
	if e.widgets[problemsButtonID].Parent != header {
		t.Fatalf("the button is in %q, not the canvas's header %q", e.widgets[problemsButtonID].Parent, header)
	}
	editorClick(t, e, problemsButtonID)
	e.Tick()
	if !e.Workspace.Showing(problemsPanel) {
		t.Fatal("pressing the button did not show Problems")
	}
	if n, whole := e.problemsCount(); !whole || n < count {
		t.Fatalf("with the panel showing the button counts %d (whole %t)", n, whole)
	}
}

// F8 goes to the next problem and Shift+F8 to the previous, round the list, selecting
// each one's component as pressing its row does. Problems shows, to see where it is.
func TestF8StepsThroughTheProblems(t *testing.T) {
	e, photos := hiddenProblemsEditor(t, "image", map[string]any{"src": "", "alt": ""}, 2)
	steps := e.problemSteps()
	if len(steps) < 2 {
		t.Fatalf("steps %+v", steps)
	}
	expect := func(i int) {
		t.Helper()
		if e.designProblems.cursor != steps[i].key {
			t.Fatalf("at %q, want %q", e.designProblems.cursor, steps[i].key)
		}
		if !strings.HasPrefix(e.Status, "Problem ") {
			t.Fatalf("status %q", e.Status)
		}
	}
	if !e.key(fluidui.KeyF8, fluidui.Modifiers{}) {
		t.Fatal("F8 was not taken")
	}
	e.Tick()
	expect(0)
	if !e.Workspace.Showing(problemsPanel) {
		t.Fatal("F8 did not show Problems")
	}
	e.key(fluidui.KeyF8, fluidui.Modifiers{})
	expect(1)
	e.key(fluidui.KeyF8, fluidui.Modifiers{Shift: true})
	expect(0)
	e.key(fluidui.KeyF8, fluidui.Modifiers{Shift: true})
	expect(len(steps) - 1)
	// The menu's Next Problem is the same key.
	e.RunMenuCommand(problemNextID)
	expect(0)
	selected := false
	for _, photo := range photos {
		selected = selected || e.Document.Selected == photo
	}
	if p := e.designProblems.cursor; strings.Contains(p, viewdoc.CodeAccessibleName) && !selected {
		t.Fatalf("selected %q, not a photo", e.Document.Selected)
	}
	e.Tick()
	if got := editorInfo(e, "problems:design:0:go"); got.ID == "" {
		t.Fatal("the panel shows no rows")
	}
}

// With nothing wrong, F8 says so and goes nowhere.
func TestF8WithNoProblems(t *testing.T) {
	e, _ := hiddenProblemsEditor(t, "heading", map[string]any{"text": "Title", "level": 1.}, 1)
	if steps := e.problemSteps(); len(steps) != 0 {
		t.Skipf("the blank project has problems of its own: %+v", steps)
	}
	before := e.Document.Selected
	e.key(fluidui.KeyF8, fluidui.Modifiers{})
	if e.Status != "There are no problems to go to" || e.Document.Selected != before {
		t.Fatalf("status %q, selected %q", e.Status, e.Document.Selected)
	}
}

// Contrast depends on the appearance, so a switch between light and dark checks the
// design again: dark text that reads on light does not on dark.
func TestContrastIsCheckedAgainWhenTheAppearanceSwitches(t *testing.T) {
	e, text := designProblemsEditor(t, "text", map[string]any{"text": "Read me"})
	if err := e.Document.Update(text, "Colour", func(n *viewdoc.Node) {
		n.Style = map[string]string{"color": "#333333"}
	}); err != nil {
		t.Fatal(err)
	}
	contrast := func() bool {
		for _, p := range e.DesignProblems() {
			if p.Node == text && p.Code == viewdoc.CodeContrast {
				return true
			}
		}
		return false
	}
	e.ChooseAppearance(false)
	e.refresh()
	e.Tick()
	if contrast() {
		t.Fatal("dark grey text is reported on light")
	}
	checks := e.designProblems.checks
	e.ChooseAppearance(true)
	e.refresh()
	e.Tick()
	if !contrast() {
		t.Fatalf("dark grey text is not reported on dark: %+v", e.DesignProblems())
	}
	if e.designProblems.checks == checks {
		t.Fatal("the switch did not check the design again")
	}
	shown, _ := e.shownDesignProblems()
	found := false
	for i, p := range shown {
		if p.Node == text && p.Code == viewdoc.CodeContrast {
			found = editorInfo(e, rowID(i)+":go").ID != ""
		}
	}
	if !found {
		t.Fatal("the panel does not list the contrast problem after the switch")
	}
}

func rowID(i int) string { return "problems:design:" + strconv.Itoa(i) }
