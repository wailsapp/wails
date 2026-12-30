package constructor

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func paletteFound(e *Editor, search string) []string {
	var types []string
	for _, spec := range e.paletteMatches(search) {
		types = append(types, spec.Type)
	}
	return types
}

func TestASearchFindsWhatIsNamedThat(t *testing.T) {
	e := editorFixture(t)
	buttons := paletteFound(e, "button")
	if len(buttons) == 0 || buttons[0] != "button" {
		t.Fatalf("button finds %v", buttons)
	}
	for _, kind := range []string{"form", "popover", "collapsible"} {
		if slices.Contains(buttons, kind) {
			t.Fatalf("button finds %s, which only mentions one: %v", kind, buttons)
		}
	}
	if got := paletteFound(e, "count"); slices.Contains(got, "badge") {
		t.Fatalf("count finds %v", got)
	}
}

func TestADescriptionIsReadForAWholeWordWhenNoNameMatches(t *testing.T) {
	spec := viewdoc.ComponentSpec{Label: "Badge", Type: "badge", Description: "A small count or status label"}
	if searchRank(spec, "count") != searchDescribed {
		t.Fatal("a whole word in the description is a match of last resort")
	}
	if searchRank(spec, "coun") != searchMissed {
		t.Fatal("part of a word in a description is no match")
	}
	if searchRank(spec, "badge") != searchExact || searchRank(spec, "bad") != searchStart {
		t.Fatal("a name comes first")
	}
}

func TestTheSearchCanBeCleared(t *testing.T) {
	e := editorFixture(t)
	if !e.widgets[searchClear].Hidden {
		t.Fatal("nothing to clear")
	}
	typeSearch(t, e, "button")
	if e.widgets[searchClear].Hidden {
		t.Fatal("no way to clear it")
	}
	editorClick(t, e, searchClear)
	if e.filter != "" || e.widgets["editor:search"].Text != "" || !e.widgets[searchClear].Hidden {
		t.Fatalf("filter %q, text %q", e.filter, e.widgets["editor:search"].Text)
	}
}

func TestTheLibraryIsAnEvenGrid(t *testing.T) {
	e := editorFixture(t)
	long := viewdoc.ComponentSpec{Label: "Collapsible with a long name"}
	short := viewdoc.ComponentSpec{Label: "Form"}
	if got := e.paletteRows([]viewdoc.ComponentSpec{short, short, long, short, short}, 206); !slices.Equal(got, []int{2, 2, 1}) {
		t.Fatalf("rows %v, want pairs whatever their labels", got)
	}
	if got := e.paletteRows([]viewdoc.ComponentSpec{short, short}, 150); !slices.Equal(got, []int{1, 1}) {
		t.Fatalf("rows %v, want one column where two cells would not fit", got)
	}
}

func layerRowDrag(y float64) fluidui.DragEvent { return fluidui.DragEvent{Target: "layer:x", Y: y} }

func TestADropBetweenLayersMeansBetweenThem(t *testing.T) {
	b := fluidui.Rect{W: 200, Y: 100, H: 32}
	page := &viewdoc.Node{ID: "page", Type: "page", Children: []*viewdoc.Node{{ID: "a", Type: "text"}, {ID: "b", Type: "text"}}}
	row := &viewdoc.Node{ID: "row", Type: "row", Children: []*viewdoc.Node{{ID: "c", Type: "text"}}}
	empty := &viewdoc.Node{ID: "column", Type: "column"}
	host := &viewdoc.Node{ID: "page", Type: "page", Children: []*viewdoc.Node{page.Children[0], row, empty}}
	for _, test := range []struct {
		name       string
		target     *viewdoc.Node
		parent     *viewdoc.Node
		container  bool
		y          float64
		wantParent string
		wantIndex  int
		wantInside bool
	}{
		{"just under the page", page, nil, true, 122, "page", 0, false},
		{"on the page", page, nil, true, 105, "page", -1, true},
		{"above a container", row, host, true, 102, "page", 1, false},
		{"into a container", row, host, true, 116, "row", -1, true},
		{"under a container with children", row, host, true, 130, "row", 0, false},
		{"under an empty container", empty, host, true, 130, "page", 3, false},
		{"under a leaf", page.Children[0], host, false, 125, "page", 1, false},
		{"over a leaf", page.Children[0], host, false, 105, "page", 0, false},
	} {
		t.Run(strings.ReplaceAll(test.name, " ", "-"), func(t *testing.T) {
			got := layerDrop(test.target, test.parent, test.target.ID, test.container, b, layerRowDrag(test.y))
			if got.parent != test.wantParent || got.index != test.wantIndex || got.inside != test.wantInside {
				t.Fatalf("got %+v", got)
			}
		})
	}
}
