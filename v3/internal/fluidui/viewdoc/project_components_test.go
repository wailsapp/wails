package viewdoc

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
)

func TestParseProjectComponentRejectsBadFiles(t *testing.T) {
	for name, test := range map[string]struct{ file, data, want string }{
		"built-in name":  {"button", `{"version":1,"root":{"type":"card"}}`, "built-in"},
		"bad name":       {"My_Card", `{"version":1,"root":{"type":"card"}}`, "lowercase"},
		"version":        {"a", `{"root":{"type":"card"}}`, "version"},
		"no root":        {"a", `{"version":1}`, "root"},
		"slot root":      {"a", `{"version":1,"root":{"type":"slot"}}`, "slot"},
		"duplicate":      {"a", `{"version":1,"props":[{"name":"x"},{"name":"x"}],"root":{"type":"card"}}`, "twice"},
		"unknown key":    {"a", `{"version":1,"prop":[],"root":{"type":"card"}}`, "unknown key"},
		"bad json":       {"a", `{`, "invalid JSON"},
		"misspelt prop":  {"a", `{"version":1,"props":[{"name":"x"}],"root":{"type":"card","props":{"title":"{y}"}}}`, "{y}"},
		"misspelt event": {"a", `{"version":1,"root":{"type":"button","events":{"click":"{y}"}}}`, "{y}"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseProjectComponent(test.file, []byte(test.data))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}

func TestAMisspeltReferenceSuggestsTheDeclaredName(t *testing.T) {
	for name, source := range map[string]string{
		"property": `{"version": 1, "props": [{"name": "title"}], "root": {"id": "t", "type": "text", "props": {"text": "{titel}"}}}`,
		"style":    `{"version": 1, "props": [{"name": "title"}], "root": {"id": "t", "type": "text", "style": {"color": "{titel}"}}}`,
		"event":    `{"version": 1, "events": ["title"], "root": {"id": "t", "type": "button", "events": {"click": "{titel}"}}}`,
	} {
		_, err := ParseProjectComponent("thing", []byte(source))
		if err == nil || !strings.Contains(err.Error(), "{titel} does not name a declared property or event; did you mean title?") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func find(t *testing.T, root *Node, id string) *Node {
	t.Helper()
	var found *Node
	root.Walk(func(node *Node) bool {
		if node.ID == id {
			found = node
		}
		return true
	})
	if found == nil {
		t.Fatalf("node %q is missing", id)
	}
	return found
}

func TestExpandSubstitutesPropertiesAndSlots(t *testing.T) {
	root := use(t, `{"id":"page","type":"page","children":[
		{"id":"a","type":"stat-tile","props":{"value":"42","columns":3},"children":[{"id":"inner","type":"text"}]},
		{"id":"b","type":"stat-tile","props":{"caption":"Users"}}]}`)
	expanded, err := tile(t).Expand(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := find(t, expanded, "a").Type; got != "card" {
		t.Fatalf("a is a %s", got)
	}
	if got := find(t, expanded, "a").Style["background"]; got != "muted" {
		t.Fatalf("style = %v", got)
	}
	if got := find(t, expanded, "a/caption").Props["text"]; got != "Total:" {
		t.Fatalf("default caption = %v", got)
	}
	if got := find(t, expanded, "b/caption").Props["text"]; got != "Users:" {
		t.Fatalf("caption = %v", got)
	}
	if got := find(t, expanded, "a/value").Props["text"]; got != "42" {
		t.Fatalf("value = %v", got)
	}
	if got := find(t, expanded, "a/grid").Props["columns"]; got != float64(3) {
		t.Fatalf("a whole reference should keep its type: %#v", got)
	}
	if children := find(t, expanded, "a/grid").Children; len(children) != 1 || children[0].ID != "inner" {
		t.Fatalf("slot children = %+v", children)
	}
	if root.Children[0].Type != "stat-tile" {
		t.Fatal("expanding changed the document")
	}
}

func TestExpandForwardsBindingsAndEvents(t *testing.T) {
	root := use(t, `{"id":"a","type":"stat-tile",
		"bindings":{"value":{"source":"stats.total","mode":"oneWay"},"visible":{"source":"stats.show","mode":"oneWay"}},
		"events":{"press":"stats.open"}}`)
	expanded, err := tile(t).Expand(root)
	if err != nil {
		t.Fatal(err)
	}
	value := find(t, expanded, "a/value")
	if !strings.Contains(string(value.Extra["bindings"]), `"text":{"source":"stats.total"`) {
		t.Fatalf("value bindings = %s", value.Extra["bindings"])
	}
	if !strings.Contains(string(expanded.Extra["bindings"]), `"visible"`) {
		t.Fatalf("root bindings = %s", expanded.Extra["bindings"])
	}
	if got := string(find(t, expanded, "a/open").Extra["events"]); got != `{"click":"stats.open"}` {
		t.Fatalf("events = %s", got)
	}
	unconnected, err := tile(t).Expand(use(t, `{"id":"b","type":"stat-tile"}`))
	if err != nil {
		t.Fatal(err)
	}
	open := find(t, unconnected, "b/open")
	if _, ok := open.Extra["events"]; ok {
		t.Fatal("an unconnected event has no action")
	}
	if got := string(open.Extra[EmitsKey]); got != `{"click":[{"component":"stat-tile","node":"b","event":"press"}]}` {
		t.Fatalf("an unconnected event should still fire: %s", got)
	}
}

func TestExpandRejectsMistakes(t *testing.T) {
	loop, err := ParseProjectComponent("loop", []byte(`{"version":1,"root":{"type":"card","children":[{"type":"loop"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	components := tile(t)
	components["loop"] = loop
	for name, test := range map[string]struct{ node, want string }{
		"cycle":            {`{"id":"a","type":"loop"}`, "contains itself"},
		"unknown property": {`{"id":"a","type":"stat-tile","props":{"nope":1}}`, `no property "nope"`},
		"unknown event":    {`{"id":"a","type":"stat-tile","events":{"nope":"x.y"}}`, `no event "nope"`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := components.Expand(use(t, test.node))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}

func TestLoadProjectComponents(t *testing.T) {
	components, err := LoadProjectComponents(fstest.MapFS{
		"views/components/stat-tile.component.json": {Data: []byte(statTile)},
		"views/components/notes.txt":                {Data: []byte("ignored")},
	}, "views")
	if err != nil || len(components) != 1 || components["stat-tile"].Type != "stat-tile" {
		t.Fatalf("%v %v", components, err)
	}
	if components, err := LoadProjectComponents(fstest.MapFS{}, "views"); err != nil || len(components) != 0 {
		t.Fatalf("no folder: %v %v", components, err)
	}
	spec := components["stat-tile"].Spec()
	if !spec.Container || spec.Label != "Stat tile" || spec.Category != "project" || spec.Defaults["caption"] != "Total" {
		t.Fatalf("spec = %+v", spec)
	}
}

func TestNestedComponentEventsReachEveryLevel(t *testing.T) {
	components := tile(t)
	outer, err := ParseProjectComponent("panel", []byte(`{"version":1,"events":["choose"],
		"root":{"id":"box","type":"column","children":[{"id":"inner","type":"stat-tile","events":{"press":"{choose}"}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	components["panel"] = outer
	expanded, err := components.Expand(use(t, `{"id":"p","type":"panel","events":{"choose":"app.pick"}}`))
	if err != nil {
		t.Fatal(err)
	}
	button := find(t, expanded, "p/inner/open")
	if got := string(button.Extra["events"]); got != `{"click":"app.pick"}` {
		t.Fatalf("events = %s", got)
	}
	want := `{"click":[{"component":"stat-tile","node":"p/inner","event":"press"},{"component":"panel","node":"p","event":"choose"}]}`
	if got := string(button.Extra[EmitsKey]); got != want {
		t.Fatalf("emits = %s", got)
	}
}

const switchRow = `{
  "version": 1,
  "props": [
    {"name": "caption"},
    {"name": "enabled"},
    {"name": "on"},
    {"name": "count"},
    {"name": "lines"},
    {"name": "shown", "type": "bool"},
    {"name": "total", "type": "number"},
    {"name": "both"}
  ],
  "root": {"id": "row", "type": "row", "children": [
    {"id": "caption", "type": "text", "props": {"text": "{caption}"}},
    {"id": "go", "type": "button", "props": {"label": "{caption}", "enabled": "{enabled}"}},
    {"id": "toggle", "type": "switch", "props": {"checked": "{on}"}},
    {"id": "level", "type": "slider", "props": {"value": "{count}"}},
    {"id": "pick", "type": "select", "props": {"items": "{lines}"}},
    {"id": "progress", "type": "progress", "props": {"value": "{total}"}},
    {"id": "one", "type": "switch", "props": {"checked": "{both}"}},
    {"id": "two", "type": "text", "props": {"visible": "{both}"}}
  ]}}`

func TestAPropertyThatOnlyBindsNeedsNoValue(t *testing.T) {
	components := ProjectComponents{}
	var err error
	if components["save-button"], err = ParseProjectComponent("save-button", []byte(`{"version": 1, "props": [{"name": "enabled"}],
	  "root": {"id": "go", "type": "button", "props": {"label": "Save", "enabled": "{enabled}"}}}`)); err != nil {
		t.Fatal(err)
	}
	for name, source := range map[string]string{
		"unbound": `{"id": "a", "type": "save-button"}`,
		"bound":   `{"id": "a", "type": "save-button", "bindings": {"enabled": {"source": "a.b", "mode": "oneWay"}}}`,
	} {
		expanded, issues, err := components.ExpandAll(use(t, source))
		if err != nil || len(issues) > 0 {
			t.Fatalf("%s: %v, %v", name, issues, err)
		}
		if found := ValidateNode(expanded); len(found) > 0 {
			t.Fatalf("%s: %+v", name, found)
		}
		if _, set := expanded.Props["enabled"]; set {
			t.Fatalf("%s: %+v", name, expanded.Props)
		}
		_, bound := expanded.Extra["bindings"]
		if bound != (name == "bound") {
			t.Fatalf("%s: %s", name, expanded.Extra["bindings"])
		}
	}
}

func TestABindOnlyPropertyWithADefault(t *testing.T) {
	load := func(fallback string) ProjectComponents {
		component, err := ParseProjectComponent("save-button", []byte(`{"version": 1, "props": [{"name": "enabled", "default": `+fallback+`}],
		  "root": {"id": "go", "type": "button", "props": {"label": "Save", "enabled": "{enabled}"}}}`))
		if err != nil {
			t.Fatal(err)
		}
		return ProjectComponents{"save-button": component}
	}
	const plain = `{"id": "a", "type": "save-button"}`
	expanded, _, err := load("true").ExpandAll(use(t, plain))
	if err != nil {
		t.Fatal(err)
	}
	if issues := ValidateNode(expanded); len(issues) > 0 {
		t.Fatalf("true is what a control does anyway: %+v", issues)
	}
	expanded, _, err = load("false").ExpandAll(use(t, plain))
	if err != nil {
		t.Fatal(err)
	}
	if issues := ValidateNode(expanded); len(issues) != 1 || issues[0].Property != "enabled" {
		t.Fatalf("false cannot be honoured, so it must not pass quietly: %+v", issues)
	}
	expanded, _, err = load("false").ExpandAll(use(t, `{"id": "a", "type": "save-button", "bindings": {"enabled": {"source": "a.b", "mode": "oneWay"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if issues := ValidateNode(expanded); len(issues) > 0 {
		t.Fatalf("a binding supplies the value: %+v", issues)
	}
}

func TestAnUnknownBindingNamesTheComponentAndWhatItCanBind(t *testing.T) {
	bad := `{"id": "use", "type": "stat-tile", "bindings": {"captoin": {"source": "a.b", "mode": "oneWay"}}}`
	expanded, issues, err := tile(t).ExpandAll(use(t, bad))
	if err != nil || len(issues) != 1 {
		t.Fatalf("%v, %v", issues, err)
	}
	want := `component "stat-tile" cannot bind this property; use one of caption, value, columns, tint, visible, state; did you mean caption?`
	if issues[0].Message != want || issues[0].NodeID != "use" || issues[0].Property != "captoin" {
		t.Fatalf("%+v", issues[0])
	}
	if _, bound := expanded.Extra["bindings"]; bound {
		t.Fatal("the root was given a binding it would report in its own words")
	}
	whole := `{"id": "use", "type": "stat-tile", "bindings": {"visible": {"source": "a.b", "mode": "oneWay"}}}`
	if expanded, issues, err = tile(t).ExpandAll(use(t, whole)); err != nil || len(issues) > 0 {
		t.Fatalf("%v, %v", issues, err)
	}
	if !strings.Contains(string(expanded.Extra["bindings"]), "visible") {
		t.Fatal("visible no longer applies to the component as a whole")
	}
}

func TestAnUnknownBindingStillDrawsInTheEditor(t *testing.T) {
	bad := `{"id": "use", "type": "stat-tile", "bindings": {"nope": {"source": "a.b", "mode": "oneWay"}}}`
	if _, err := tile(t).Expand(use(t, bad)); err != nil {
		t.Fatal(err)
	}
}

func TestComponentNodesAndUsesHaveTheirKeysChecked(t *testing.T) {
	component, err := ParseProjectComponent("card-row", []byte(`{"version": 1,
	  "root": {"id": "box", "type": "row", "prop": {}, "children": [{"type": "slot", "chidren": []}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	components := ProjectComponents{"card-row": component}
	found := map[string]bool{}
	for _, issue := range components.CheckComponent(component) {
		found[issue.Message] = true
	}
	for _, want := range []string{`"prop" is not a node key; did you mean props?`, `"chidren" is not a node key; did you mean children?`} {
		if !found[want] {
			t.Errorf("%v lacks %q", found, want)
		}
	}
	expanded, issues, err := components.ExpandAll(use(t, `{"id": "use", "type": "card-row", "prop": {}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].NodeID != "use" || !strings.Contains(issues[0].Message, "did you mean props?") {
		t.Fatalf("%+v", issues)
	}
	if issues := ValidateNode(expanded); len(issues) != 1 || !strings.Contains(issues[0].Message, `"prop"`) {
		t.Fatalf("the inner node's own key: %+v", issues)
	}
}

const statTile = `{
  "version": 1,
  "description": "A number with a caption",
  "props": [
    {"name": "caption", "default": "Total"},
    {"name": "value"},
    {"name": "columns", "type": "number", "default": 2},
    {"name": "tint", "default": "muted"}
  ],
  "events": ["press"],
  "root": {
    "id": "tile", "type": "card", "props": {"padding": "12px"},
    "style": {"background": "{tint}"},
    "children": [
      {"id": "caption", "type": "text", "props": {"text": "{caption}:"}},
      {"id": "value", "type": "heading", "props": {"text": "{value}"}},
      {"id": "grid", "type": "grid", "props": {"columns": "{columns}"}, "children": [{"type": "slot"}]},
      {"id": "open", "type": "button", "props": {"label": "Open"}, "events": {"click": "{press}"}}
    ]
  }
}`

func tile(t *testing.T) ProjectComponents {
	t.Helper()
	component, err := ParseProjectComponent("stat-tile", []byte(statTile))
	if err != nil {
		t.Fatal(err)
	}
	return ProjectComponents{"stat-tile": component}
}

func use(t *testing.T, source string) *Node {
	t.Helper()
	var node Node
	if err := json.Unmarshal([]byte(source), &node); err != nil {
		t.Fatal(err)
	}
	return &node
}

func TestAComponentChoosesItsLibrarySection(t *testing.T) {
	data := []byte(`{"version": 1, "category": "inputs", "root": {"id": "box", "type": "row"}}`)
	component, err := ParseProjectComponent("tile", data)
	if err != nil {
		t.Fatal(err)
	}
	if got := component.Spec().Category; got != "inputs" {
		t.Fatalf("category %q", got)
	}
	component.Category = "somewhere-new"
	if got := component.Spec().Category; got != ProjectCategory {
		t.Fatalf("a section nothing lists hides the component: %q", got)
	}
}

func TestAComponentNameIsCheckedOnItsOwn(t *testing.T) {
	for name, wanted := range map[string]string{"stat-tile": "", "Stat": "lowercase", "button": "built-in", "slot": "built-in"} {
		err := CheckComponentName(name)
		if wanted == "" && err != nil || wanted != "" && (err == nil || !strings.Contains(err.Error(), wanted)) {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

func TestDesignRootKeepsIDsAndFillsInDefaults(t *testing.T) {
	component, err := ParseProjectComponent("tile", []byte(`{"version": 1,
		"props": [{"name": "title", "default": "Hello"}, {"name": "count", "default": 3}, {"name": "gap", "default": "8px"}],
		"root": {"id": "box", "type": "card", "style": {"gap": "{gap}"}, "children": [
			{"id": "caption", "type": "text", "props": {"text": "{title}: {count}"}},
			{"id": "number", "type": "text", "props": {"text": "{count}"}},
			{"id": "place", "type": "slot"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	root := component.DesignRoot()
	if root.ID != "box" || root.Style["gap"] != "8px" {
		t.Fatalf("root %+v", root)
	}
	if got := root.Children[0].Props["text"]; got != "Hello: 3" {
		t.Fatalf("mixed text %v", got)
	}
	if got := root.Children[1].Props["text"]; got != "3" {
		t.Fatalf("a number shown as text %#v", got)
	}
	if slot := root.Children[2]; slot.ID != "place" || slot.Type != "text" {
		t.Fatalf("slot %+v", slot)
	}
	if component.Root.Children[0].Props["text"] != "{title}: {count}" || component.Root.Children[2].Type != SlotType {
		t.Fatal("the component itself changed")
	}
}

func TestExpandedNamesNodesBeneathTheGivenID(t *testing.T) {
	component, err := ParseProjectComponent("tile", []byte(`{"version": 1, "root": {"id": "box", "type": "card", "children": [
		{"id": "caption", "type": "text", "props": {"text": "Hi"}}, {"id": "place", "type": "slot"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	one, err := component.Expanded("one")
	if err != nil {
		t.Fatal(err)
	}
	if one.ID != "one" || one.Children[0].ID != "one/caption" || len(one.Children) != 2 {
		t.Fatalf("%+v", one)
	}
}
