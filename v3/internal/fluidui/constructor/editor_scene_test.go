package constructor

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// sceneEditor has a pages node with two pages, named as Constructor names nodes, chosen
// in the Inspector's Motion tab.
func sceneEditor(t *testing.T) (*Editor, string) {
	t.Helper()
	var pages viewdoc.Node
	if err := json.Unmarshal([]byte(`{"id": "pages_9", "type": "pages", "children": [
	  {"id": "column_8", "type": "column", "name": "Home", "children": [
	    {"id": "heading_8", "type": "heading", "props": {"text": "Good morning"}},
	    {"id": "card_8", "type": "card", "children": [{"id": "text_8", "type": "text", "props": {"text": "Recent"}}]},
	    {"id": "text_7", "type": "text", "props": {"text": "Only on home"}}]},
	  {"id": "column_9", "type": "column", "name": "Projects", "children": [
	    {"id": "heading_9", "type": "heading", "props": {"text": "Projects"}},
	    {"id": "card_9", "type": "card", "children": [{"id": "text_9", "type": "text", "props": {"text": "Open"}}]},
	    {"id": "text_6", "type": "text", "props": {"text": "Only on projects"}}]}]}`), &pages); err != nil {
		t.Fatal(err)
	}
	project := viewdoc.NewProject()
	root := project.Windows[0].Root
	root.Children = append(root.Children, &pages)
	d, err := NewDocument(project)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(d, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	e.inspectorTab = "Motion"
	e.Document.Select("pages_9", false)
	e.inspectorDirty, e.sceneDirty = true, true
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	return e, "pages_9"
}

func sceneOf(t *testing.T, e *Editor, id string) *viewdoc.MotionScene {
	t.Helper()
	motion, err := e.Document.Node(id).Motion()
	if err != nil {
		t.Fatal(err)
	}
	if motion == nil {
		return nil
	}
	return motion.Scene
}

func TestTheSceneSectionShowsTheSuggestedPairs(t *testing.T) {
	e, id := sceneEditor(t)
	fields := motionFields(t, e, id)
	if from, to := fields[sceneID+":from"], fields[sceneID+":to"]; from == nil || to == nil || from.Choice != "column_8" || to.Choice != "column_9" {
		t.Fatalf("the scene is edited from the page showing to the next: %+v %+v", from, to)
	}
	if fields[sceneID+":play"] == nil || fields[sceneID+":back"] == nil || fields[sceneID+":scrub"] == nil {
		t.Fatal("Play, Back and the scrub bar")
	}
	var pairs []string
	for i := 0; fields[sceneID+":pair:"+string(rune('0'+i))+":name"] != nil; i++ {
		key := sceneID + ":pair:" + string(rune('0'+i))
		pairs = append(pairs, fields[key+":name"].Text+" "+fields[key+":partner"].Text)
	}
	got := strings.Join(pairs, " | ")
	if len(pairs) != 2 || !strings.Contains(got, `heading “Good morning” → heading “Projects” · same place`) || !strings.Contains(got, `card “Recent” → card “Open” · same place`) {
		t.Fatalf("pairs: %s", got)
	}
	if sceneOf(t, e, id) != nil {
		t.Fatal("looking changes nothing: the suggestion is not written to the file")
	}
}

func TestTheFileKeepsOnlyWhatChangesTheSuggestion(t *testing.T) {
	e, id := sceneEditor(t)
	before := e.Document.History().Total
	change(t, motionFields(t, e, id)[sceneID+":pair:0:on"], false)
	if got := e.Document.History().Total; got != before+1 {
		t.Fatalf("one change, %d undo steps", got-before)
	}
	scene := sceneOf(t, e, id)
	if scene == nil || len(scene.Links) != 1 || !scene.Links[0].Off || scene.Links[0].From != "heading_8" {
		t.Fatalf("switching a pair off writes a link that says so: %+v", scene)
	}
	change(t, motionFields(t, e, id)[sceneID+":pair:0:on"], true)
	if scene := sceneOf(t, e, id); scene != nil {
		t.Fatalf("back on, there is nothing left to say: %+v", scene)
	}
	change(t, motionFields(t, e, id)[sceneID+":pair:1:fit"], "position")
	change(t, motionFields(t, e, id)[sceneID+":pair:1:fade"], "through")
	scene = sceneOf(t, e, id)
	if scene == nil || len(scene.Links) != 1 || scene.Links[0].Fit != "position" || scene.Links[0].Fade != "through" {
		t.Fatalf("%+v", scene)
	}
}

func TestAPairCanBeAddedAndRemoved(t *testing.T) {
	e, id := sceneEditor(t)
	change(t, motionFields(t, e, id)[sceneID+":add:from"], "text_7")
	if sceneOf(t, e, id) != nil {
		t.Fatal("one half chosen adds nothing yet")
	}
	change(t, motionFields(t, e, id)[sceneID+":add:to"], "text_6")
	scene := sceneOf(t, e, id)
	if scene == nil || len(scene.Links) != 1 || scene.Links[0].From != "text_7" || scene.Links[0].To != "text_6" {
		t.Fatalf("%+v", scene)
	}
	fields := motionFields(t, e, id)
	if fields[sceneID+":pair:2:partner"] == nil || !strings.Contains(fields[sceneID+":pair:2:partner"].Text, "added") {
		t.Fatal("the added pair is listed, as added")
	}
	fields[sceneID+":pair:2:remove"].OnEvent(fluidui.Event{Type: fluidui.Click})
	if scene := sceneOf(t, e, id); scene != nil {
		t.Fatalf("removed: %+v", scene)
	}
}

func TestAComponentCanHaveItsOwnEntrance(t *testing.T) {
	e, id := sceneEditor(t)
	change(t, motionFields(t, e, id)[sceneID+":parts:add"], "text_6")
	scene := sceneOf(t, e, id)
	if scene == nil || len(scene.Parts) != 1 || scene.Parts[0].ID != "text_6" || scene.Parts[0].Effect != "slide" {
		t.Fatalf("%+v", scene)
	}
	change(t, motionFields(t, e, id)[sceneID+":part:0:effect"], "scale")
	if scene := sceneOf(t, e, id); scene.Parts[0].Effect != "scale" {
		t.Fatalf("%+v", scene.Parts)
	}
	motionFields(t, e, id)[sceneID+":part:0:remove"].OnEvent(fluidui.Event{Type: fluidui.Click})
	if scene := sceneOf(t, e, id); scene != nil {
		t.Fatalf("%+v", scene)
	}
}

func TestAComponentSaysWhatItPairsWith(t *testing.T) {
	e, _ := sceneEditor(t)
	e.Document.Select("heading_8", false)
	e.inspectorDirty = true
	e.Tick()
	fields := motionFields(t, e, "heading_8")
	var said string
	for id, w := range fields {
		if strings.HasPrefix(id, sceneID+":mine:") {
			said += w.Text
		}
	}
	if !strings.Contains(said, `Flies to heading “Projects” on Projects (same place)`) {
		t.Fatalf("%q", said)
	}
	key := fields[sceneID+":key"]
	key.OnEvent(fluidui.Event{Type: fluidui.Commit, Value: "title"})
	motion, _ := e.Document.Node("heading_8").Motion()
	if motion == nil || motion.SceneKey != "title" {
		t.Fatalf("%+v", motion)
	}
}

func TestPlayRunsTheSceneOnTheCanvas(t *testing.T) {
	e, id := sceneEditor(t)
	container := viewdoc.WidgetID(id)
	e.playScene(id, "column_8", "column_9", -1)
	for range 3 {
		e.Tick()
		if err := e.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
	}
	if !e.UI.ScenePlaying(container) {
		t.Fatal("Play should start the scene once the canvas shows the first page")
	}
	e.UI.StepEffects() // the first frame starts it
	e.UI.AnimationTime += 5
	e.UI.StepEffects()
	e.Tick()
	if e.UI.ScenePlaying(container) || e.scenePreview != nil {
		t.Fatal("the scene ends")
	}
	if e.designPanes[id] != "column_9" {
		t.Fatalf("the canvas stays on the page it ended on: %q", e.designPanes[id])
	}
}

func TestTheScrubBarHoldsTheScene(t *testing.T) {
	e, id := sceneEditor(t)
	container := viewdoc.WidgetID(id)
	e.holdScene(id, "column_8", "column_9", .5)
	for range 3 {
		e.Tick()
		if err := e.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
	}
	e.UI.AnimationTime += 5
	e.UI.StepEffects()
	e.Tick()
	if !e.UI.ScenePlaying(container) {
		t.Fatal("a held scene stays")
	}
	e.holdScene(id, "column_8", "column_9", .9)
	if e.scenePreview.hold != .9 {
		t.Fatal("moving the bar moves the scene")
	}
}

func TestLettingGoOfTheScrubBarPlaysOn(t *testing.T) {
	e, id := sceneEditor(t)
	e.holdScene(id, "column_8", "column_9", .5)
	for range 3 {
		e.Tick()
		if err := e.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
	}
	for range 30 { // what the canvas rebuild set moving settles
		e.UI.AnimationTime += .1
		e.UI.StepEffects()
	}
	if !e.UI.ScenePlaying(viewdoc.WidgetID(id)) {
		t.Fatal("the scene is held")
	}
	// (A toast may still be counting down: the scene is what has to be still.)
	if e.UI.StepEffects() {
		t.Fatal("a held scene asks for no frames")
	}
	motionFields(t, e, id)[sceneID+":scrub"].OnEvent(fluidui.Event{Type: fluidui.Commit})
	e.UI.StepEffects()
	e.UI.AnimationTime += 5
	e.UI.StepEffects()
	e.Tick()
	if e.UI.ScenePlaying(viewdoc.WidgetID(id)) || e.scenePreview != nil {
		t.Fatal("let go, the scene plays to its end")
	}
}

func TestAPageLeadsToItsScene(t *testing.T) {
	e, id := sceneEditor(t)
	e.Document.Select("column_8", false)
	e.inspectorDirty = true
	e.Tick()
	open := motionFields(t, e, "column_8")[sceneID+":open"]
	if open == nil {
		t.Fatal("a page offers its scene")
	}
	open.OnEvent(fluidui.Event{Type: fluidui.Click})
	if e.Document.Selected != id {
		t.Fatalf("selected %q", e.Document.Selected)
	}
}
