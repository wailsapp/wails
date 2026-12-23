package fluidui

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func inertFixture(t *testing.T) (*UI, *Widget, *Widget, *Widget) {
	t.Helper()
	app := NewUI()
	root := &Widget{ID: "design", Kind: ContextMenuKind, Bounds: Rect{20, 20, 300, 250}, Options: []SelectOption{{Value: "edit", Label: "Edit"}}}
	input := &Widget{ID: "input", Parent: root.ID, Kind: InputKind, Text: "original", Bounds: Rect{10, 10, 200, 36}}
	scroll := &Widget{ID: "scroll", Parent: root.ID, Kind: ScrollAreaKind, Bounds: Rect{10, 60, 200, 140}, ContentHeight: 600}
	for _, widget := range []*Widget{root, input, scroll, {ID: "outside", Kind: ButtonKind, Bounds: Rect{400, 20, 100, 36}}} {
		addWidget(t, app, widget)
	}
	layoutAt(t, app, 600, 400)
	return app, root, input, scroll
}

func TestInertAncestorExcludesPointerFocusAndTextWithoutDisablingAppearance(t *testing.T) {
	app, root, input, _ := inertFixture(t)
	app.PointerDown(45, 45)
	app.PointerUp(45, 45)
	if app.focused != input.ID {
		t.Fatal("fixture input could not receive focus")
	}
	root.Inert = true
	app.TextInput("forbidden")
	app.KeyDown(KeyBackspace, false)
	if input.Text != "original" {
		t.Fatal("an existing focus edited an inert descendant")
	}
	app.KeyDown(KeyTab, false)
	if app.focused != "outside" {
		t.Fatalf("Tab included the inert subtree: %s", app.focused)
	}
	app.PointerDown(45, 45)
	app.PointerUp(45, 45)
	if app.focused == input.ID {
		t.Fatal("pointer focused an inert descendant")
	}
	if !app.enabled(input) || input.Disabled {
		t.Fatal("inert changed enabled appearance")
	}
	for _, item := range app.Inspect() {
		if item.ID == input.ID && (item.Disabled || item.Hidden) {
			t.Fatal("inert input became disabled or hidden")
		}
	}
	root.Inert = false
	app.PointerDown(45, 45)
	app.PointerUp(45, 45)
	app.TextInput("!")
	if input.Text == "original" {
		t.Fatal("removing inert did not restore input")
	}
}

func TestInertAncestorExcludesScrollingAndContextMenus(t *testing.T) {
	app, root, _, scroll := inertFixture(t)
	root.Inert = true
	if app.HandleScroll(ScrollInput{X: 50, Y: 110, DeltaY: 80, Precise: true}) {
		t.Fatal("inert scroller consumed input")
	}
	if scroll.ScrollY != 0 {
		t.Fatal("inert scroller moved")
	}
	app.SecondaryPointerDown(45, 45)
	if app.selectMenu != nil {
		t.Fatal("secondary pointer opened an inert context menu")
	}
	app.focused = root.ID
	app.KeyDownWithModifiers(KeyF10, Modifiers{Shift: true})
	if app.selectMenu != nil {
		t.Fatal("keyboard opened an inert context menu")
	}
	if err := app.OpenContextMenu(root.ID, 45, 45); err == nil {
		t.Fatal("programmatic menu opened an inert region")
	}
	root.Inert = false
	if !app.HandleScroll(ScrollInput{X: 50, Y: 110, DeltaY: 80, Precise: true}) || scroll.ScrollY != 80 {
		t.Fatal("removing inert did not restore scrolling")
	}
	app.SecondaryPointerDown(45, 45)
	if app.selectMenu == nil {
		t.Fatal("removing inert did not restore context menu")
	}
}

func TestInertSubtreeStillPaintsAndIconKindCanBeMounted(t *testing.T) {
	app := NewUI()
	addWidget(t, app, &Widget{ID: "root", Kind: FlexKind, Inert: true, Flex: &FlexStyle{Width: Px(100), Height: Px(100)}})
	addWidget(t, app, &Widget{ID: "icon", Parent: "root", Kind: IconKind, Glyph: lucide.Search, Flex: &FlexStyle{Width: Px(24), Height: Px(24)}})
	layoutAt(t, app, 100, 100)
	gpu := &recordingIconGPU{}
	r, err := newGPURenderer(100, 100, 1, NeutralLight(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	app.Draw(r)
	if gpu.calls != 1 || gpu.glyph != lucide.Search || gpu.ink != r.Theme.Foreground {
		t.Fatalf("inert icon was not drawn normally: %+v", gpu)
	}
}
