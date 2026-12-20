package viewdoc

import (
	"fmt"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The same words take the same room whether a view draws them or the Go API does.
func TestViewTextIsAsTallAsGoText(t *testing.T) {
	for _, tc := range []struct {
		size string
		px   float64
	}{{"xs", 12}, {"sm", 13}, {"", 14}, {"lg", 18}, {"xl", 28}} {
		for _, text := range []string{"Settings", "The quick brown fox jumps over the lazy dog, and then it does it all over again for good measure."} {
			name := fmt.Sprintf("%s/%d", tc.size, len(text))
			theme := fluidui.NeutralLight()
			r, err := testrender.New(400, 600, 1, theme)
			if err != nil {
				t.Fatal(err)
			}
			build := func(width float64, widgets ...*fluidui.Widget) *fluidui.UI {
				view := fluidui.NewUI()
				view.MeasureWidget = r.MeasureWidget
				if err := view.AddWidgets(widgets...); err != nil {
					t.Fatal(err)
				}
				if err := view.Layout(fluidui.Rect{W: width, H: 600}); err != nil {
					t.Fatal(err)
				}
				return view
			}
			props := map[string]any{"text": text}
			if tc.size != "" {
				props["size"] = tc.size
			}
			drawn := fluidui.NewUI()
			widgets, issues, err := BuildWidgetsWithOptions(&Window{Width: 400, Height: 600, Root: &Node{ID: "page", Type: "page", Children: []*Node{{ID: "words", Type: "text", Props: props}}}}, "", RenderOptions{Theme: &theme, UI: drawn})
			if err != nil || len(issues) > 0 {
				t.Fatalf("%s: %v %+v", name, err, issues)
			}
			drawn.MeasureWidget = r.MeasureWidget
			if err := drawn.AddWidgets(widgets...); err != nil {
				t.Fatal(err)
			}
			if err := drawn.Layout(fluidui.Rect{W: 400, H: 600}); err != nil {
				t.Fatal(err)
			}
			viewText := bounds(t, drawn, "words")

			page := &fluidui.Widget{ID: "page", Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: viewText.W, H: 600}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, AlignItems: fluidui.AlignStart}}
			words := &fluidui.Widget{ID: "words", Parent: "page", Kind: fluidui.TextKind, Text: text, Size: tc.px}
			if live, ok := drawn.Lookup(WidgetID("words")); ok {
				words.Weight = live.Weight
			}
			goText, ok := build(viewText.W, page, words).Bounds("words")
			if !ok {
				t.Fatal("no Go text")
			}
			if viewText.H != goText.H {
				t.Errorf("%s: a view's text is %v tall and Go's is %v", name, viewText.H, goText.H)
			}
			if lines := viewText.H / fluidui.TextLineHeight(tc.px); lines != float64(int(lines)) || len(text) > 20 && lines < 2 {
				t.Errorf("%s: %v is not whole lines of %v", name, viewText.H, fluidui.TextLineHeight(tc.px))
			}
		}
	}
}
