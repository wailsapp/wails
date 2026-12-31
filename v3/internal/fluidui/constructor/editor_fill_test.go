package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func fillEditor(t *testing.T) (*Editor, *viewdoc.Node) {
	t.Helper()
	e := canvasEditor(t, fluidui.Rect{W: 1280, H: 800})
	node := e.Document.CurrentWindow().Root
	e.inspectorTab = "Style"
	e.Document.Select(node.ID, false)
	return e, node
}

func fillStyle(e *Editor, id, key string) string { return e.Document.Node(id).Style[key] }

func TestFillChangesOnePartAndKeepsTheRest(t *testing.T) {
	e, node := fillEditor(t)
	id := node.ID
	if err := e.Document.Update(id, "write", func(n *viewdoc.Node) {
		setStyle(n, "background", "#102030 url(paper.png)")
	}); err != nil {
		t.Fatal(err)
	}
	before := e.Document.History().Total
	e.setFill(id, "Set image", func(b *viewdoc.Background) { b.Image = "leaf.png" })
	if got := fillStyle(e, id, "background"); !strings.Contains(got, "#102030") || !strings.Contains(got, "url(leaf.png)") {
		t.Fatalf("background is %q", got)
	}
	if got := e.Document.History().Total; got != before+1 {
		t.Fatalf("one edit made %d undo steps", got-before)
	}
}

func TestFillColourLeavesAGradientAlone(t *testing.T) {
	node := &viewdoc.Node{Style: map[string]string{"background": "linear-gradient(to right, #000, #fff)"}}
	setColorProperty(node, "background", "#112233", true)
	got := node.Style["background"]
	if !strings.Contains(got, "linear-gradient(to right, #000, #fff)") || !strings.Contains(got, "#112233") {
		t.Fatalf("background is %q", got)
	}
	setColorProperty(node, "background", "", true)
	if got := node.Style["background"]; got != "linear-gradient(to right, #000, #fff)" {
		t.Fatalf("clearing the colour left %q", got)
	}
}

func TestFillOffersAControlOnlyColour(t *testing.T) {
	e, _ := fillEditor(t)
	y := 0.
	defs := e.fillWidgets("inspector:body", &viewdoc.Node{ID: "b", Type: "button"}, 280, &y)
	for _, w := range defs {
		if strings.HasPrefix(w.ID, "inspector:fill:tab:") {
			t.Fatalf("a control was offered %s", w.ID)
		}
	}
	y = 0
	defs = e.fillWidgets("inspector:body", &viewdoc.Node{ID: "c", Type: "column"}, 280, &y)
	tabs := 0
	for _, w := range defs {
		if strings.HasPrefix(w.ID, "inspector:fill:tab:") {
			tabs++
		}
	}
	if tabs != 3 {
		t.Fatalf("a container has %d tabs", tabs)
	}
}

func TestFillShowsWhatTheNodeHasAndWhatWasChosen(t *testing.T) {
	e, _ := fillEditor(t)
	node := &viewdoc.Node{ID: "c", Type: "column"}
	if got := e.fillTab(node, viewdoc.Background{Image: "a.png", Color: "#000"}); got != fillImage {
		t.Fatalf("an image shows %s", got)
	}
	if got := e.fillTab(node, viewdoc.Background{Gradient: &viewdoc.BackgroundGradient{}}); got != fillGradient {
		t.Fatalf("a gradient shows %s", got)
	}
	e.fillNode, e.fillChoice = "c", fillColour
	if got := e.fillTab(node, viewdoc.Background{Image: "a.png"}); got != fillColour {
		t.Fatalf("the choice was ignored: %s", got)
	}
	if got := e.fillTab(&viewdoc.Node{ID: "other", Type: "column"}, viewdoc.Background{Image: "a.png"}); got != fillImage {
		t.Fatalf("the choice followed to another node: %s", got)
	}
}

func TestFillShowsAValueItCannotReadAndKeepsIt(t *testing.T) {
	e, _ := fillEditor(t)
	y := 0.
	defs := e.fillWidgets("inspector:body", &viewdoc.Node{ID: "c", Type: "column", Style: map[string]string{"background": "url(a.png) url(b.png)"}}, 280, &y)
	var text, problem bool
	for _, w := range defs {
		text = text || w.ID == "inspector:fill:text" && w.Text == "url(a.png) url(b.png)"
		problem = problem || w.ID == "inspector:fill:problem"
	}
	if !text || !problem {
		t.Fatalf("text %v, problem %v", text, problem)
	}
}

func TestFillCopiesAnImageFromOutsideTheProject(t *testing.T) {
	e, _ := fillEditor(t)
	project, away := t.TempDir(), t.TempDir()
	e.Path = filepath.Join(project, "main.view.json")
	picked := filepath.Join(away, "leaf.png")
	if err := os.WriteFile(picked, []byte("leaf"), 0o644); err != nil {
		t.Fatal(err)
	}
	name, err := e.projectFile(picked)
	if err != nil || name != "leaf.png" {
		t.Fatalf("got %q, %v", name, err)
	}
	if data, _ := os.ReadFile(filepath.Join(project, "leaf.png")); string(data) != "leaf" {
		t.Fatal("the copy is not there")
	}
	inside := filepath.Join(project, "art", "a.png")
	if err := os.MkdirAll(filepath.Dir(inside), 0o755); err != nil {
		t.Fatal(err)
	}
	if name, err := e.projectFile(inside); err != nil || name != "art/a.png" {
		t.Fatalf("got %q, %v", name, err)
	}
	if err := os.WriteFile(picked, []byte("different"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := e.projectFile(picked); err == nil {
		t.Fatal("a different file of the same name was overwritten")
	}
}

func TestMotionKeepsWhatItDoesNotShow(t *testing.T) {
	e, node := fillEditor(t)
	id := node.ID
	if err := e.Document.Update(id, "write", func(n *viewdoc.Node) {
		if n.Extra == nil {
			n.Extra = map[string]json.RawMessage{}
		}
		n.Extra[viewdoc.MotionKey] = json.RawMessage(`{"enter":{"opacity":0},"states":{"open":{"style":{"opacity":"1"}}},"hover":{"y":-2}}`)
	}); err != nil {
		t.Fatal(err)
	}
	e.setMotion(id, "Set Enter", func(m *viewdoc.NodeMotion) { m.Hover = withScale(m.Hover, 1.1) })
	motion, err := e.Document.Node(id).Motion()
	if err != nil {
		t.Fatal(err)
	}
	if motion.Enter.Props["opacity"] != 0 || len(motion.Enter.Props) != 1 || motion.States["open"].Style == nil {
		t.Fatalf("something went: %+v", motion)
	}
	if motion.Hover["y"] != -2 || motion.Hover["scale"] != 1.1 {
		t.Fatalf("hover is %+v", motion.Hover)
	}
}

func TestMotionWithNothingInItGoes(t *testing.T) {
	e, node := fillEditor(t)
	id := node.ID
	e.setMotion(id, "Set Duration", func(m *viewdoc.NodeMotion) { motionTiming(m).Duration = .3 })
	if _, ok := e.Document.Node(id).Extra[viewdoc.MotionKey]; !ok {
		t.Fatal("it was not written")
	}
	e.setMotion(id, "Set Duration", func(m *viewdoc.NodeMotion) { motionTiming(m).Duration = 0 })
	if _, ok := e.Document.Node(id).Extra[viewdoc.MotionKey]; ok {
		t.Fatal("an empty motion stayed")
	}
}

// What a button writes has to be what the document accepts.
func TestAddingAGradientWritesAGoodValue(t *testing.T) {
	e, node := fillEditor(t)
	y := 0.
	e.fillNode, e.fillChoice = node.ID, fillGradient
	var add *fluidui.Widget
	for _, w := range e.fillWidgets("inspector:body", e.Document.Node(node.ID), 280, &y) {
		if w.ID == "inspector:fill:gradient:add" {
			add = w
		}
	}
	if add == nil {
		t.Fatal("no Add a gradient")
	}
	add.OnEvent(fluidui.Event{Type: fluidui.Click})
	got := fillStyle(e, node.ID, "background")
	parsed, err := viewdoc.ParseBackground(got)
	if err != nil || parsed.Gradient == nil {
		t.Fatalf("it wrote %q: %v", got, err)
	}
}

func TestARebuildLeavesTheFieldBeingEditedAlone(t *testing.T) {
	e, node := fillEditor(t)
	if err := e.Document.Update(node.ID, "write", func(n *viewdoc.Node) {
		setStyle(n, "background", "linear-gradient(to right, #000, #fff)")
	}); err != nil {
		t.Fatal(err)
	}
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	const id = "inspector:fill:gradient:direction"
	if !e.UI.RestoreFocus(id) {
		t.Fatal("the field takes no focus")
	}
	if err := e.UI.SetSelection(id, 0, 8); err != nil {
		t.Fatal(err)
	}
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if e.UI.Focused() != id {
		t.Fatalf("focus went to %q", e.UI.Focused())
	}
	if anchor, caret, _ := e.UI.Selection(id); anchor != 0 || caret != 8 {
		t.Fatalf("the selection became %d to %d", anchor, caret)
	}
}
