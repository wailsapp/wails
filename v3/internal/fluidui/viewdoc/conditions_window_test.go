package viewdoc

import "testing"

// TestAWindowConditionNamesItsViewAsTheAppDoes: the canvas and Preview's first frame
// give a view's own window the name the application does, its view's, and leave the
// window's ID to a project of several windows.
func TestAWindowConditionNamesItsViewAsTheAppDoes(t *testing.T) {
	window := &Window{ID: "main", Width: 400, Height: 300, Root: &Node{ID: "page", Type: "page", Children: []*Node{
		{ID: "here", Type: "text", Props: map[string]any{"text": "Here", PropVisibleWhen: map[string]any{"window": "settings", "open": true}}},
		{ID: "away", Type: "text", Props: map[string]any{"text": "Away", PropVisibleWhen: map[string]any{"window": "main", "open": true}}},
		{ID: "other", Type: "text", Props: map[string]any{"text": "Other", PropVisibleWhen: map[string]any{"window": "help", "open": true}}},
	}}}
	holds := func(options RenderOptions) map[string]bool {
		widgets, _, err := BuildWidgetsWithOptions(window, "", options)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, state := range EvaluateConditions(window, widgets, options) {
			got[state.Node] = state.Holds
		}
		return got
	}
	if got := holds(RenderOptions{View: "settings"}); !got["here"] || got["away"] || got["other"] {
		t.Errorf("as settings.view.json: %v, want only here", got)
	}
	if got := holds(RenderOptions{}); got["here"] || !got["away"] || got["other"] {
		t.Errorf("as a window of a project: %v, want only away", got)
	}
	if got := ViewOfFile("views/settings.view.json"); got != "settings" {
		t.Errorf("ViewOfFile = %q", got)
	}
}
