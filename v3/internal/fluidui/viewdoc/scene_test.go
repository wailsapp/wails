package viewdoc

import (
	"encoding/json"
	"go/format"
	"strings"
	"testing"
)

// scenePagesNode is two pages as Constructor names their nodes: nothing in an ID says
// which page it is on.
func scenePagesNode(t *testing.T, motion string) *Node {
	t.Helper()
	source := `{"id": "pages_1", "type": "pages", "children": [
	  {"id": "column_1", "type": "column", "name": "Home", "children": [
	    {"id": "heading_1", "type": "heading", "props": {"text": "Good morning"}},
	    {"id": "row_1", "type": "row", "children": [
	      {"id": "stat_1", "type": "stat"}, {"id": "stat_2", "type": "stat"}]},
	    {"id": "card_1", "type": "card", "children": [{"id": "text_1", "type": "text", "props": {"text": "FluidUI"}}]},
	    {"id": "text_2", "type": "text", "props": {"text": "Only here"}}]},
	  {"id": "column_2", "type": "column", "name": "Projects", "children": [
	    {"id": "heading_2", "type": "heading", "props": {"text": "Projects"}},
	    {"id": "card_2", "type": "card", "children": [{"id": "text_3", "type": "text", "props": {"text": "FluidUI"}}]},
	    {"id": "stat_3", "type": "stat"},
	    {"id": "text_4", "type": "text", "props": {"text": "Elsewhere"}}]}]` + motion + `}`
	var n Node
	if err := json.Unmarshal([]byte(source), &n); err != nil {
		t.Fatal(err)
	}
	return &n
}

func pairs(links []SceneSuggestion) map[string]SceneSuggestion {
	m := map[string]SceneSuggestion{}
	for _, l := range links {
		m[l.From] = l
	}
	return m
}

func TestAScenePairsComponentsByWhatTheyAre(t *testing.T) {
	n := scenePagesNode(t, "")
	got := pairs(SceneLinks(nil, n.Children[0], n.Children[1]))
	// The first heading, card and stat on each page pair; text and layout do not, and
	// the text inside a card goes with it.
	want := map[string]string{"heading_1": "heading_2", "card_1": "card_2", "stat_1": "stat_3"}
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for from, to := range want {
		if got[from].To != to || got[from].Reason != "place" {
			t.Fatalf("%s should pair with %s: %+v", from, to, got)
		}
	}
}

func TestASceneKeyAndLinksTakeOver(t *testing.T) {
	n := scenePagesNode(t, `, "motion": {"scene": {"links": [
	  {"from": "card_2", "to": "card_1", "off": true},
	  {"from": "text_2", "to": "text_4", "fit": "position"}]}}`)
	motion, err := n.Motion()
	if err != nil {
		t.Fatal(err)
	}
	// stat_2 carries a key that matches stat_3's, so they pair rather than the first.
	n.Children[0].Children[1].Children[1].Extra = map[string]json.RawMessage{"motion": json.RawMessage(`{"sceneKey": "visits"}`)}
	n.Children[1].Children[2].Extra = map[string]json.RawMessage{"motion": json.RawMessage(`{"sceneKey": "visits"}`)}
	got := pairs(SceneLinks(motion.Scene, n.Children[0], n.Children[1]))
	if got["stat_2"].To != "stat_3" || got["stat_2"].Reason != "key" {
		t.Fatalf("the key should pair them: %+v", got)
	}
	if _, ok := got["stat_1"]; ok {
		t.Fatalf("stat_3 is taken: %+v", got)
	}
	if !got["card_1"].Off {
		t.Fatalf("a link written either way round switches a pair off: %+v", got)
	}
	if got["text_2"].To != "text_4" || got["text_2"].Reason != "link" || got["text_2"].Fit != "position" {
		t.Fatalf("a link adds a pair: %+v", got)
	}
	// And the scene the engine plays has the pairs that are on, as widget IDs.
	scene := motion.Scene.Between(n.Children[0], n.Children[1])
	if !scene.NoMorph {
		t.Fatal("the engine is told the pairs, rather than guessing from IDs")
	}
	var links []string
	for _, l := range scene.Links {
		links = append(links, l.From+">"+l.To)
	}
	if strings.Contains(strings.Join(links, " "), WidgetID("card_1")) || !strings.Contains(strings.Join(links, " "), WidgetID("text_2")+">"+WidgetID("text_4")) {
		t.Fatalf("%v", links)
	}
}

func TestAProjectComponentPairsAsOneThing(t *testing.T) {
	from := &Node{ID: "a", Type: "column", Children: []*Node{{ID: "tile_1", Type: "stat-tile", Children: []*Node{{ID: "tile_1::heading", Type: "heading"}}}}}
	to := &Node{ID: "b", Type: "column", Children: []*Node{{ID: "heading_9", Type: "heading"}, {ID: "tile_2", Instance: "stat-tile", Type: "card"}}}
	got := pairs(SceneLinks(nil, from, to))
	if len(got) != 1 || got["tile_1"].To != "tile_2" || got["tile_1"].Reason != "component" {
		t.Fatalf("an instance pairs with an instance of the same component, and nothing inside it pairs alone: %+v", got)
	}
}

func TestASceneIsChecked(t *testing.T) {
	n := scenePagesNode(t, `, "motion": {"scene": {"effect": "wobble", "transition": {"ease": "bounceOut"},
	  "links": [{"from": "card_1", "to": "nowhere", "fit": "squash", "fade": "sideways"}],
	  "parts": [{"id": "text_2", "effect": "spin", "delay": -1}]}}`)
	inside := map[string]bool{}
	n.Walk(func(d *Node) bool { inside[d.ID] = d != n; return true })
	issues := validateMotion(n, func(id string) bool { return inside[id] })
	var said []string
	for _, issue := range issues {
		said = append(said, issue.Property+": "+issue.Message)
	}
	all := strings.Join(said, "\n")
	for _, want := range []string{"motion.scene.effect: no scene effect", "motion.scene.transition.ease", `motion.scene.links[0].to: no node "nowhere"`,
		"motion.scene.links[0].fit", "motion.scene.links[0].fade", "motion.scene.parts[0].effect", "motion.scene.parts[0].delay"} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in\n%s", want, all)
		}
	}
	card := &Node{ID: "c", Type: "card", Extra: map[string]json.RawMessage{"motion": json.RawMessage(`{"scene": {}}`)}}
	if issues := validateMotion(card, func(string) bool { return false }); len(issues) == 0 || !strings.Contains(issues[0].Message, "only a pages node") {
		t.Fatalf("%+v", issues)
	}
}

func TestAPageIsNamedByIDOrName(t *testing.T) {
	n := scenePagesNode(t, "")
	if PaneValue(n, "column_2") != n.Children[1] || PaneValue(n, "projects") != n.Children[1] || PaneValue(n, "nothing") != nil {
		t.Fatal("a page is named by its ID, or its name in any case")
	}
}

func TestEjectWritesPagesWithTheirPairs(t *testing.T) {
	n := scenePagesNode(t, `, "bindings": {"value": {"source": "app.page", "mode": "oneWay"}},
	  "motion": {"scene": {"effect": "slide", "angle": 90, "transition": {"spring": "gentle"},
	    "links": [{"from": "text_2", "to": "text_4", "fade": "through", "delay": 0.1}],
	    "parts": [{"id": "row_1", "effect": "fade", "delay": 0.2, "transition": {"duration": 0.3}}]}}`)
	code, _, err := Eject(&Window{Root: &Node{ID: "root", Type: "page", Children: []*Node{n}}}, "app.view.json", "views", "App",
		EjectTypes{Properties: map[string]string{"app.page": "string"}})
	if err != nil {
		t.Fatal(err)
	}
	if code, err = format.Source(code); err != nil {
		t.Fatal(err)
	}
	text := string(code)
	for _, want := range []string{
		`fluidui.Pages(&app.Page).ID("pages_1")`,
		`Scene(fluidui.SceneTransition{Effect: fluidui.TransitionEffect("slide"), Timing: fluidui.Transition{Spring: &[]animations.Spring{animations.SpringGentle()}[0]}, Angle: 90, NoMorph: true`,
		`{From: "heading_1", To: "heading_2"}`,
		`{From: "text_2", To: "text_4", Fade: fluidui.SceneFade("through"), Delay: 0.1}`,
		`{ID: "row_1", Effect: fluidui.TransitionEffect("fade"), Delay: 0.2, Timing: &fluidui.Transition{Duration: 0.3, Easing: fluidui.EaseInOut}}`,
		`Page("Home", fluidui.FlexColumn(`,
		`.ID("column_1")`,
		`Page("Projects", fluidui.FlexColumn(`,
		`.ID("column_2")`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %s in\n%s", want, text)
		}
	}
	if strings.Contains(text, `BindValue(&app.Page)`) {
		t.Errorf("fluidui.Pages takes the value itself:\n%s", text)
	}
}
