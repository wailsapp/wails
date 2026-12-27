package viewdoc

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func init() {
	// A running view honours remember: it starts from the value kept at the last launch.
	for _, typeName := range RememberableTypes() {
		readLater[typeName+"."+PropRemember] = "by a running view, which starts from the value it kept"
	}
}

func rememberedWindow() *Window {
	remember := func(id, typeName string, props map[string]any) *Node {
		props[PropRemember] = true
		return &Node{ID: id, Type: typeName, Props: props}
	}
	return &Window{ID: "main", Width: 640, Height: 600, Root: &Node{ID: "page", Type: "page", Children: []*Node{
		remember("volume", "slider", map[string]any{"label": "Volume", "min": 0., "max": 10.}),
		remember("wifi", "switch", map[string]any{"label": "Wi-Fi"}),
		remember("city", "input", map[string]any{"label": "City"}),
		remember("size", "select", map[string]any{"label": "Size", "options": []any{"Small", "Large"}}),
		remember("align", "toggle-group", map[string]any{"options": []any{"Left", "Right"}}),
		remember("pin", "input", map[string]any{"label": "PIN", "inputType": "password"}),
		{ID: "loud", Type: "text", Props: map[string]any{"text": "Loud", "visibleWhen": map[string]any{"node": "volume", "value": "> 5"}}},
	}}}
}

// TestRememberedValuesStartTheComponentsAndTheirConditions: a value kept at the last
// launch is what the component is built with, so a condition that reads it holds from
// the first frame, and a value that no longer fits is left out.
func TestRememberedValuesStartTheComponentsAndTheirConditions(t *testing.T) {
	theme := fluidui.NeutralLight()
	ui := fluidui.NewUI()
	window := rememberedWindow()
	kept := map[string]any{"volume": 40., "wifi": true, "city": "Cardiff", "size": "Large", "align": "Right", "pin": "1234"}
	widgets, issues, err := BuildWidgetsWithOptions(window, "", RenderOptions{Theme: &theme, UI: ui, Remembered: kept})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	read := map[string]any{}
	for _, n := range RememberedNodes(window) {
		read[n.ID], _ = RememberedValue(ui, n)
	}
	want := map[string]any{"volume": 10., "wifi": true, "city": "Cardiff", "size": "Large", "align": "Right"}
	for id, value := range want {
		if read[id] != value {
			t.Errorf("%s starts at %v, want %v", id, read[id], value)
		}
	}
	if _, kept := read["pin"]; kept {
		t.Errorf("a password field remembers its value")
	}
	if !ui.Visible(WidgetID("loud")) {
		t.Errorf("the volume kept, the most there is, does not show Loud")
	}
	noted := false
	for _, issue := range issues {
		noted = noted || issue.NodeID == "pin" && issue.Note && strings.Contains(issue.Message, "password field doesn't remember")
	}
	if !noted {
		t.Errorf("no note that a password field does not remember: %v", issues)
	}
	for value, usable := range map[any]bool{"Medium": false, "Small": true, "": true, 3.: false} {
		if _, ok := UsableRememberedValue(window.Root.Children[3], value); ok != usable {
			t.Errorf("select keeps %v: %v, want %v", value, ok, usable)
		}
	}
	if spec, _ := Component("slider"); !strings.Contains(propKeys(spec), PropRemember) {
		t.Errorf("a slider offers no %s", PropRemember)
	}
	if spec, _ := Component("button"); strings.Contains(propKeys(spec), PropRemember) {
		t.Errorf("a button offers %s, with no value to keep", PropRemember)
	}
}

func propKeys(spec ComponentSpec) string {
	var keys []string
	for _, field := range spec.Props {
		keys = append(keys, field.Key)
	}
	return strings.Join(keys, " ")
}
