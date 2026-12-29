//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestVirtualListPaintsOnlyVisibleRows(t *testing.T) {
	view, list := virtualListFixture(t, VirtualListProps{
		Items: demoVirtualListItems("large", 10000),
	}, 220, 180)
	if list.Count() != 10000 {
		t.Fatalf("count = %d", list.Count())
	}
	drawVirtualList(t, view, Light(), 220, 180)
	if list.painted == 0 || list.painted > 6 {
		t.Fatalf("painted %d rows in a 180 px viewport", list.painted)
	}
	list.painted = 0
	list.Reveal("large-item-9999")
	drawVirtualList(t, view, Light(), 220, 180)
	if list.painted == 0 || list.painted > 6 {
		t.Fatalf("painted %d rows after revealing the end", list.painted)
	}
	if list.Root().ScrollY <= 0 {
		t.Fatal("revealing the final row did not scroll the list")
	}
}

func TestVirtualListRenderingMatchesReferenceStates(t *testing.T) {
	for name, theme := range map[string]fluidui.Theme{"light": Light(), "dark": Dark()} {
		t.Run(name, func(t *testing.T) {
			items := virtualListItems("row", 6)
			items[0].Title = "Selected row"
			view, list := virtualListFixture(t, VirtualListProps{
				Items: items, SelectedID: "row-a",
			}, 240, 216)
			hover := list.RowBounds("row-b")
			view.PointerMove(hover.X+hover.W/2, hover.Y+hover.H/2)
			image := drawVirtualList(t, view, theme, 240, 216)

			selected := list.RowBounds("row-a")
			assertListPixel(t, image, selected, theme.Accent)
			assertListPixel(t, image, hover, theme.Secondary)
			normal := list.RowBounds("row-d")
			if got := image.RGBAAt(int(normal.X+normal.W/2), int(normal.Y+normal.H/2)); distance(got, color.RGBA(theme.Background)) > 4 {
				t.Fatalf("unstyled row = %v, want the transparent page background", got)
			}
		})
	}
}

func TestVirtualListDisabledRenderingAndAccessibility(t *testing.T) {
	items := virtualListItems("row", 3)
	items[1].Disabled = true
	view, list := virtualListFixture(t, VirtualListProps{
		Items: items, Disabled: true, Label: "Unavailable list",
	}, 240, 180)
	if !view.FocusWidget(list.Root().ID) {
		// Disabled lists are not focusable; this documents the native state.
	} else {
		t.Fatal("disabled list accepted focus")
	}
	node := accessibilityNode(t, view, list.Root().ID)
	if !node.Disabled {
		t.Fatalf("disabled list was not reported disabled: %+v", node)
	}
	image := drawVirtualList(t, view, Light(), 240, 180)
	row := list.RowBounds("row-b")
	if row.W <= 0 {
		t.Fatal("selected row has no bounds")
	}
	got := image.RGBAAt(int(row.X+row.W*3/4), int(row.Y+row.H/2))
	want := blend(Light().Background, Light().Accent, ListDisabledOpacity)
	if distance(got, want) > 8 {
		t.Fatalf("disabled selected row = %v, want about %v", got, want)
	}
	list.SetDisabled(false)
	if !view.FocusWidget(list.Root().ID) {
		t.Fatal("re-enabled list did not accept focus")
	}
}

func drawVirtualList(t *testing.T, view *fluidui.UI, theme fluidui.Theme, width, height int) *imageRGBA {
	t.Helper()
	r, err := fluidui.NewRenderer(width, height, 1, theme)
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	r.Clear()
	view.Draw(r)
	pix := append([]byte(nil), r.Image().Pix...)
	return &imageRGBA{Pix: pix, width: width, height: height}
}

func assertListPixel(t *testing.T, image *imageRGBA, row fluidui.Rect, want color.NRGBA) {
	t.Helper()
	if row.W <= 0 || row.H <= 0 {
		t.Fatalf("row has no bounds")
	}
	// Sample away from the title and trailing text so the surface itself is read.
	got := image.RGBAAt(int(row.X+row.W*3/4), int(row.Y+row.H/2))
	if distance(got, color.RGBA(want)) > 6 {
		t.Fatalf("row pixel = %v, want %v", got, want)
	}
}
