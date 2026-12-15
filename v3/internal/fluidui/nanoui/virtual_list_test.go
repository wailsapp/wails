package nanoui

import (
	"image/color"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func virtualListFixture(t *testing.T, props VirtualListProps, width, height float64) (*fluidui.UI, *VirtualList) {
	t.Helper()
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	host := fluidui.NewFlex("host", fluidui.FlexStyle{
		Direction: fluidui.Column,
		Width:     fluidui.Px(width),
		Height:    fluidui.Px(height),
	})
	if err := view.AddTree(host); err != nil {
		t.Fatal(err)
	}
	props.Parent = "host"
	list, err := AddVirtualList(view, "list", props)
	if err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: width, H: height}); err != nil {
		t.Fatal(err)
	}
	return view, list
}

func virtualListItems(prefix string, count int) []ListItem {
	items := make([]ListItem, count)
	for i := range items {
		items[i] = ListItem{
			ID:       prefix + "-" + string(rune('a'+i)),
			Title:    "Item " + string(rune('A'+i)),
			Icon:     lucide.FileText,
			Trailing: "#" + string(rune('0'+i)),
		}
	}
	return items
}

func TestAddVirtualListUsesNativeVirtualList(t *testing.T) {
	view, list := virtualListFixture(t, VirtualListProps{
		Items:       virtualListItems("row", 3),
		SelectedID:  "row-b",
		Empty:       "Nothing here",
		Label:       "Example list",
		Description: "Three rows",
	}, 240, 180)
	if list.Root().Kind != fluidui.ScrollAreaKind {
		t.Fatalf("root kind = %v, want a native scroll area", list.Root().Kind)
	}
	if list.Count() != 3 || list.SelectedID() != "row-b" {
		t.Fatalf("count = %d selected = %q", list.Count(), list.SelectedID())
	}
	if list.HoveredID() != "" {
		t.Fatalf("hovered = %q, want none", list.HoveredID())
	}
	if bounds, ok := view.Bounds(list.Root().ID); !ok || bounds.W != 240 || bounds.H != 180 {
		t.Fatalf("list bounds = %+v, present=%t", bounds, ok)
	}
	node := accessibilityNode(t, view, list.Root().ID)
	if node.Role != fluidui.AccessibilityGroup || node.Name != "Example list" {
		t.Fatalf("accessibility node = %+v", node)
	}
	if !strings.Contains(node.Description, "3 items") || !strings.Contains(node.Description, "selected row-b") {
		t.Fatalf("description = %q, want count and selection", node.Description)
	}
}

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

func TestVirtualListStableIdentityAcrossSetItems(t *testing.T) {
	items := virtualListItems("row", 3)
	_, list := virtualListFixture(t, VirtualListProps{Items: items, SelectedID: "row-b"}, 240, 180)
	if err := list.SetItems([]ListItem{items[2], items[1], items[0]}); err != nil {
		t.Fatal(err)
	}
	if list.SelectedID() != "row-b" {
		t.Fatalf("selection = %q after reordering", list.SelectedID())
	}
	if err := list.SetItems([]ListItem{items[0], items[2]}); err != nil {
		t.Fatal(err)
	}
	if list.SelectedID() != "" {
		t.Fatalf("selection = %q after removing the selected row", list.SelectedID())
	}
	if err := list.SetItems([]ListItem{{ID: "same"}, {ID: "same"}}); err == nil {
		t.Fatal("duplicate item IDs were accepted")
	}
	if err := list.SetItems([]ListItem{{Title: "no id"}}); err == nil {
		t.Fatal("an empty item ID was accepted")
	}
	// A failed update leaves the previous collection intact.
	if list.Count() != 2 {
		t.Fatalf("failed update changed the count to %d", list.Count())
	}
}

func TestVirtualListKeyboardSkipsDisabledRows(t *testing.T) {
	items := virtualListItems("row", 5)
	items[2].Disabled = true
	var selected, activated []string
	view, list := virtualListFixture(t, VirtualListProps{
		Items:      items,
		OnSelect:   func(id string) { selected = append(selected, id) },
		OnActivate: func(id string) { activated = append(activated, id) },
	}, 240, 180)
	if !view.FocusWidget(list.Root().ID) {
		t.Fatal("list did not accept keyboard focus")
	}
	view.KeyDown(fluidui.KeyDown, false)
	view.KeyDown(fluidui.KeyDown, false)
	view.KeyDown(fluidui.KeyDown, false)
	if got := list.SelectedID(); got != "row-d" {
		t.Fatalf("selection = %q, want row-d past the disabled row", got)
	}
	view.KeyDown(fluidui.KeyUp, false)
	if got := list.SelectedID(); got != "row-b" {
		t.Fatalf("selection = %q, want row-b above the disabled row", got)
	}
	view.KeyDown(fluidui.KeyHome, false)
	if got := list.SelectedID(); got != "row-a" {
		t.Fatalf("home selection = %q", got)
	}
	view.KeyDown(fluidui.KeyEnd, false)
	if got := list.SelectedID(); got != "row-e" {
		t.Fatalf("end selection = %q", got)
	}
	view.KeyDown(fluidui.KeyEnter, false)
	if len(activated) != 1 || activated[0] != "row-e" {
		t.Fatalf("activated = %v", activated)
	}
	if len(selected) < 4 || selected[0] != "row-a" || selected[1] != "row-b" || selected[2] != "row-d" {
		t.Fatalf("selection callbacks = %v", selected)
	}
}

func TestVirtualListPointerSelectionAndDisabledRows(t *testing.T) {
	items := virtualListItems("row", 4)
	items[1].Disabled = true
	var hovered []string
	view, list := virtualListFixture(t, VirtualListProps{
		Items:   items,
		OnHover: func(id string) { hovered = append(hovered, id) },
	}, 240, 180)
	b := list.RowBounds("row-c")
	if b.H <= 0 {
		t.Fatal("row-c has no viewport bounds")
	}
	view.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	if len(hovered) != 1 || hovered[0] != "row-c" {
		t.Fatalf("hover callbacks = %v", hovered)
	}
	view.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	view.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if list.SelectedID() != "row-c" {
		t.Fatalf("selection = %q", list.SelectedID())
	}
	disabled := list.RowBounds("row-b")
	view.PointerDown(disabled.X+disabled.W/2, disabled.Y+disabled.H/2)
	view.PointerUp(disabled.X+disabled.W/2, disabled.Y+disabled.H/2)
	if list.SelectedID() != "row-c" {
		t.Fatalf("disabled row changed selection to %q", list.SelectedID())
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

func TestVirtualListDemoMountsAndDraws(t *testing.T) {
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	if err := view.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := MountVirtualListDemo(view); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	PrepareVirtualListDemo(view)
	for _, id := range []string{
		VirtualListDemoNormalID, VirtualListDemoFocusID, VirtualListDemoDisabledID,
		VirtualListDemoEmptyID, VirtualListDemoLargeID,
	} {
		widget, ok := view.Lookup(id)
		if !ok || widget.Kind != fluidui.ScrollAreaKind {
			t.Fatalf("%s missing or not a native scroll area", id)
		}
		if bounds, ok := view.Bounds(id); !ok || bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
		}
	}
	if view.Focused() != VirtualListDemoFocusID {
		t.Fatalf("focused = %q", view.Focused())
	}
	large, ok := view.Lookup(VirtualListDemoLargeID)
	if !ok || large.ScrollY <= 0 {
		t.Fatalf("large list did not scroll to its end: %+v", large)
	}
	r, err := fluidui.NewRenderer(ShowcaseWidth, ShowcaseHeight, 1, Light())
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	r.Clear()
	view.Draw(r)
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
