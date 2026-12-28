package constructor

import (
	"fmt"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestDesignViewportScrollsWhileControlsStayInert(t *testing.T) {
	page := &viewdoc.Node{ID: "page", Type: "page", Props: map[string]any{"padding": "0", "gap": "0", "scroll": true}}
	for i := 0; i < 20; i++ {
		page.Children = append(page.Children, &viewdoc.Node{ID: fmt.Sprintf("button%d", i), Type: "button", Props: map[string]any{"label": "Action"}})
	}
	app, _, _ := compileFixture(t, &viewdoc.Window{Width: 300, Height: 200, Root: page}, true)
	clicks := 0
	app.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Click && e.ID == viewdoc.WidgetID("button0") {
			clicks++
		}
	}
	button, _ := app.Bounds(viewdoc.WidgetID("button0"))
	app.PointerDown(button.X+8, button.Y+8)
	app.PointerUp(button.X+8, button.Y+8)
	if clicks != 0 {
		t.Fatal("design button accepted input")
	}
	if !app.HandleScroll(fluidui.ScrollInput{X: 150, Y: 100, DeltaY: 80, Precise: true}) {
		t.Fatal("design scroll area rejected wheel")
	}
	state, err := app.ScrollState(viewdoc.WidgetID("page") + "::viewport")
	if err != nil {
		t.Fatal(err)
	}
	if state.Offset.Y <= 0 {
		t.Fatalf("design content did not move: %+v", state)
	}
}

func TestPrototypeSettingsUsesRealNativeControls(t *testing.T) {
	d, err := Load("testdata/settings-hub.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, window := range d.Project.Windows {
		app, _, issues := compileFixture(t, window, true)
		for _, issue := range issues {
			t.Logf("%s: %s", issue.NodeID, issue.Message)
		}
		if len(app.Inspect()) < 10 {
			t.Fatal("prototype document did not produce a native tree")
		}
	}
}

func compileFixture(t *testing.T, window *viewdoc.Window, design bool) (*fluidui.UI, []*fluidui.Widget, []viewdoc.Issue) {
	t.Helper()
	widgets, issues, err := viewdoc.BuildWidgets(window, "", design)
	if err != nil {
		t.Fatal(err)
	}
	app := fluidui.NewUI()
	app.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return max(32, float64(len([]rune(w.Text)))*7+24), 24 }
	if err := app.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: float64(window.Width), H: float64(window.Height)}); err != nil {
		t.Fatal(err)
	}
	return app, widgets, issues
}
