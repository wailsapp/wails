package viewdoc

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// The compiler's output must also pass the engine's validation under each skin.
func TestLayoutComponentsMountUnderEverySkin(t *testing.T) {
	australis, _ := skins.Lookup(skins.Australis)
	for name, skin := range map[string]fluidui.Skin{"borealis": borealis.Skin(), "australis": australis.Skin} {
		t.Run(name, func(t *testing.T) {
			page := &Node{ID: "page", Type: "page"}
			for _, typeName := range []string{"aspect-ratio", "collapsible", "carousel", "resizable", "chart", "menubar", "navigation-menu"} {
				node, err := NewNode(typeName, typeName)
				if err != nil {
					t.Fatal(err)
				}
				page.Children = append(page.Children, node)
			}
			view := fluidui.NewUI()
			view.SetSkin(skin)
			theme := fluidui.NeutralLight()
			widgets, issues, err := BuildWidgetsWithOptions(&Window{Width: 900, Height: 900, Root: page}, "", RenderOptions{Theme: &theme, UI: view})
			if err != nil || len(issues) > 0 {
				t.Fatal(err, issues)
			}
			if err := view.AddWidgets(widgets...); err != nil {
				t.Fatal(err)
			}
			if err := view.Layout(fluidui.Rect{W: 900, H: 900}); err != nil {
				t.Fatal(err)
			}
			ratio, _ := view.Bounds(WidgetID("aspect-ratio"))
			if want := ratio.W * 9 / 16; ratio.H < want-1 || ratio.H > want+1 {
				t.Fatalf("a 16/9 box is %g by %g", ratio.W, ratio.H)
			}
		})
	}
}

func TestVerticalCarouselKeepsRoomForItsControls(t *testing.T) {
	carousel, err := NewNode("carousel", "c")
	if err != nil {
		t.Fatal(err)
	}
	carousel.Props["orientation"], carousel.Props["height"] = "vertical", "60px"
	page := &Node{ID: "page", Type: "page", Children: []*Node{carousel, {ID: "after", Type: "text", Props: map[string]any{"text": "After"}}}}
	view := fluidui.NewUI()
	theme := fluidui.NeutralLight()
	widgets, _, err := BuildWidgetsWithOptions(&Window{Width: 500, Height: 500, Root: page}, "", RenderOptions{Theme: &theme, UI: view})
	if err != nil {
		t.Fatal(err)
	}
	if err := view.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 500, H: 500}); err != nil {
		t.Fatal(err)
	}
	next, _ := view.Bounds(WidgetID("c") + "::control::next")
	after, _ := view.Bounds(WidgetID("after"))
	if after.Y < next.Y+next.H {
		t.Fatalf("what follows starts at %g, over the button ending at %g", after.Y, next.Y+next.H)
	}
}

func TestChartDataReadsLabelsAndNumbers(t *testing.T) {
	labels, rows := chartRows([]string{"Jan: 1, 2", "7", "Feb"})
	if len(labels) != 3 || labels[0] != "Jan" || labels[1] != "2" || labels[2] != "Feb" {
		t.Fatalf("labels = %q", labels)
	}
	if rows[0][1] != 2 || rows[1][0] != 7 || rows[2] != nil {
		t.Fatalf("rows = %v", rows)
	}
	for _, test := range []struct{ highest, want float64 }{{305, 400}, {90, 100}, {7, 8}, {1000, 1000}} {
		if top := RoundedScale([][]float64{{test.highest}}); *top != test.want {
			t.Errorf("scale for %g = %g, want %g", test.highest, *top, test.want)
		}
	}
	if RoundedScale([][]float64{{-1, 4}}) != nil {
		t.Error("negative data keeps the chart's own scale")
	}
}

func TestChartReportsDataItCannotShow(t *testing.T) {
	root := &Node{ID: "page", Type: "page", Children: []*Node{{ID: "c", Type: "chart", Props: map[string]any{"items": []any{"Jan: lots"}}}}}
	_, issues, err := BuildWidgets(&Window{Width: 400, Height: 400, Root: root}, "", false)
	if err != nil || len(issues) != 1 || issues[0].Property != "items" {
		t.Fatal(err, issues)
	}
}
