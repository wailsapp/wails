package constructor

import (
	"context"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func measureFixed(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*8 + 20, 24 }

// The preview is the running form: Constructor adds nothing of its own to it.
func TestValidationWorksInThePreview(t *testing.T) {
	document, err := NewDocument(&viewdoc.Project{Version: 1, Name: "Notes", Windows: []*viewdoc.Window{{ID: "main", Name: "Main", Title: "Notes", Width: 600, Height: 400,
		Root: &viewdoc.Node{ID: "page", Type: "page", Children: []*viewdoc.Node{{ID: "form", Type: "form", Children: []*viewdoc.Node{
			field("title", "input", map[string]any{"label": "Title", "required": true}), button("save", "Save", nil),
		}}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(document, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.Preview = true
	e.UI.MeasureWidget = measureFixed
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	bounds := fluidui.Rect{W: 1400, H: 900}
	input := uitest.App{Driver: uitest.Headless{UI: e.UI, Settle: func() error { return e.UI.Layout(bounds) }}}
	if err := input.Press(context.Background(), viewdoc.WidgetID("save")); err != nil {
		t.Fatal(err)
	}
	message := func() string {
		label, ok := e.UI.Lookup(viewdoc.WidgetID("title") + "::error")
		if !ok {
			t.Fatal("title has no error")
		}
		if label.Hidden {
			return ""
		}
		return label.Text
	}
	if got := message(); got != "Title is required." {
		t.Fatalf("message %q", got)
	}
	if e.UI.Focused() != viewdoc.WidgetID("title")+"::control" {
		t.Fatalf("focus on %q", e.UI.Focused())
	}
	if err := input.Driver.Input(context.Background(), automation.InputEvent{Type: "text", Text: "Hello"}); err != nil {
		t.Fatal(err)
	}
	if got := message(); got != "" {
		t.Fatalf("fixing it left %q", got)
	}
}

func field(id, typeName string, props map[string]any) *viewdoc.Node {
	return &viewdoc.Node{ID: id, Type: typeName, Props: props}
}

func button(id, label string, props map[string]any) *viewdoc.Node {
	merged := map[string]any{"label": label}
	for key, value := range props {
		merged[key] = value
	}
	return &viewdoc.Node{ID: id, Type: "button", Props: merged}
}
