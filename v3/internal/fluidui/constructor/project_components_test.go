package constructor

import (
	"encoding/json"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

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

func tile(t *testing.T) viewdoc.ProjectComponents {
	t.Helper()
	component, err := viewdoc.ParseProjectComponent("stat-tile", []byte(statTile))
	if err != nil {
		t.Fatal(err)
	}
	return viewdoc.ProjectComponents{"stat-tile": component}
}

func use(t *testing.T, source string) *viewdoc.Node {
	t.Helper()
	var node viewdoc.Node
	if err := json.Unmarshal([]byte(source), &node); err != nil {
		t.Fatal(err)
	}
	return &node
}

func TestBindingTargetsFollowWhatAPropertyFeeds(t *testing.T) {
	component, err := viewdoc.ParseProjectComponent("switch-row", []byte(switchRow))
	if err != nil {
		t.Fatal(err)
	}
	useComponents(t, viewdoc.ProjectComponents{"switch-row": component})
	targets := map[string]viewdoc.BindingTarget{}
	for _, target := range viewdoc.BindingTargetsFor("switch-row") {
		targets[target.Name] = target
	}
	for name, want := range map[string]struct {
		kind   string
		twoWay bool
	}{
		"caption": {viewdoc.KindString, false},
		"enabled": {viewdoc.KindBool, false},
		"on":      {viewdoc.KindBool, true},
		"count":   {viewdoc.KindNumber, true},
		"shown":   {viewdoc.KindBool, false},
		"total":   {viewdoc.KindNumber, false},
		"both":    {viewdoc.KindBool, false},
	} {
		if got := targets[name]; got.Kind != want.kind || got.TwoWay != want.twoWay {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
	spec, _ := viewdoc.Component("switch-row")
	for _, property := range spec.Props {
		if viewdoc.BindingKind(property.Type) != targets[property.Key].Kind {
			t.Errorf("%s is a %s in the Inspector and a %s to bind", property.Key, property.Type, targets[property.Key].Kind)
		}
	}
}

func TestDeclaredTypeOverridesWhatItFeeds(t *testing.T) {
	component, err := viewdoc.ParseProjectComponent("odd", []byte(`{"version": 1, "props": [{"name": "on", "type": "string"}],
	  "root": {"id": "s", "type": "switch", "props": {"checked": "{on}"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	useComponents(t, viewdoc.ProjectComponents{"odd": component})
	if got := viewdoc.BindingTargetsFor("odd")[0]; got.Kind != viewdoc.KindString {
		t.Fatalf("%+v", got)
	}
}

func TestPropertyKindPassesThroughAnInnerComponent(t *testing.T) {
	inner, err := viewdoc.ParseProjectComponent("inner", []byte(`{"version": 1, "props": [{"name": "on"}],
	  "root": {"id": "s", "type": "switch", "props": {"checked": "{on}"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	outer, err := viewdoc.ParseProjectComponent("outer", []byte(`{"version": 1, "props": [{"name": "active"}],
	  "root": {"id": "i", "type": "inner", "props": {"on": "{active}"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	useComponents(t, viewdoc.ProjectComponents{"inner": inner, "outer": outer})
	if got := viewdoc.BindingTargetsFor("outer")[0]; got.Kind != viewdoc.KindBool || !got.TwoWay {
		t.Fatalf("%+v", got)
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
