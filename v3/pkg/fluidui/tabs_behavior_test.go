package fluidui

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestTabsBehaviorMatchesBrowser(t *testing.T) {
	var cases []struct {
		Orientation TabsOrientation
		Mode        TabsActivationMode
		Direction   string
		Theme       string
		Steps       []struct {
			Action, Target, Focused, Value string
			Panels                         []string
		}
	}
	data, err := os.ReadFile("testdata/tabs-behavior-browser.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	keys := map[string]Key{"Tab": KeyTab, "Shift+Tab": KeyTab, "ArrowLeft": KeyLeft, "ArrowRight": KeyRight, "ArrowUp": KeyUp, "ArrowDown": KeyDown, "Home": KeyHome, "End": KeyEnd, "Enter": KeyEnter, "Space": KeySpace}
	for _, c := range cases {
		t.Run(string(c.Orientation)+"/"+string(c.Mode)+"/"+c.Direction+"/"+c.Theme, func(t *testing.T) {
			ui := tabsBehaviorFixture(t, c.Orientation, c.Mode, c.Direction)
			for i, step := range c.Steps {
				switch step.Action {
				case "focus":
					if err := ui.Focus(step.Target); err != nil {
						t.Fatal(err)
					}
				case "press":
					key, ok := keys[step.Target]
					if !ok {
						t.Fatalf("unsupported browser key %q", step.Target)
					}
					ui.KeyDown(key, step.Target == "Shift+Tab")
				case "down", "up":
					b, _ := ui.Bounds(step.Target)
					if step.Action == "down" {
						ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
					} else {
						ui.PointerUp(b.X+b.W/2, b.Y+b.H/2)
					}
				default:
					t.Fatalf("unsupported browser action %q", step.Action)
				}
				value, _ := ui.TabsValue("tabs")
				var panels []string
				for _, id := range []string{"panel-a", "panel-b", "panel-c"} {
					if ui.visible(ui.byID[id]) {
						panels = append(panels, id)
					}
				}
				if ui.Focused() != step.Focused || value != step.Value || !reflect.DeepEqual(panels, step.Panels) {
					t.Fatalf("step %d %s %s: focus=%q value=%q panels=%v; browser focus=%q value=%q panels=%v", i, step.Action, step.Target, ui.Focused(), value, panels, step.Focused, step.Value, step.Panels)
				}
			}
		})
	}
}

func tabsBehaviorFixture(t *testing.T, orientation TabsOrientation, mode TabsActivationMode, direction string) *UI {
	t.Helper()
	ui := NewUI()
	list := Element{Widget: &Widget{ID: "list", Kind: TabsListKind}}
	for _, choice := range []string{"a", "disabled", "b", "c"} {
		list = list.WithChildren(Element{Widget: &Widget{ID: "tab-" + choice, Kind: TabKind, Choice: choice, Text: choice, Disabled: choice == "disabled", Bounds: Rect{W: 80, H: 29}}})
	}
	tabs := Element{Widget: &Widget{ID: "tabs", Kind: TabsKind, Tabs: &TabsOptions{Value: "a", Orientation: orientation, ActivationMode: mode}, Flex: &FlexStyle{Height: Px(220), NoShrink: true}}, Children: []Element{list}}
	for _, choice := range []string{"a", "b", "c"} {
		tabs = tabs.WithChildren(Element{Widget: &Widget{ID: "panel-" + choice, Kind: TabsContentKind, Choice: choice}, Children: []Element{idInput("input-" + choice).Value("Draft " + choice)}})
	}
	dir := LeftToRight
	if direction == "rtl" {
		dir = RightToLeft
	}
	root := idNewDirection("direction", dir, idButton("before", "Before"), tabs, idButton("after", "After")).WithFlex(FlexStyle{Direction: Column, Gap: 10, Padding: AllEdges(20)})
	if err := ui.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 520, H: 360}); err != nil {
		t.Fatal(err)
	}
	return ui
}
