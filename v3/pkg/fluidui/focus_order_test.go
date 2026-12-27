package fluidui

import (
	"slices"
	"testing"
)

func focusOrderFixture(t *testing.T) *UI {
	t.Helper()
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 300}
	for i, id := range []string{"a", "b", "c", "d"} {
		addWidget(t, ui, &Widget{ID: id, Kind: ButtonKind, Text: id, Tooltip: "About " + id, Bounds: Rect{X: 10 + float64(i)*60, Y: 10, W: 50, H: 30}})
	}
	return ui
}

func tabSequence(ui *UI, n int, reverse bool) []string {
	var got []string
	for range n {
		ui.KeyDown(KeyTab, reverse)
		got = append(got, ui.Focused())
	}
	return got
}

func TestArrangeFocusOrderRearrangesTab(t *testing.T) {
	ui := focusOrderFixture(t)
	if got := tabSequence(ui, 4, false); !slices.Equal(got, []string{"a", "b", "c", "d"}) {
		t.Fatalf("tree order %v", got)
	}
	ui.Blur()
	// d first, then b; a and c are left out and keep tree order after them.
	ui.ArrangeFocusOrder = func(ids []string) []string { return []string{"d", "missing", "b", "d"} }
	if got := tabSequence(ui, 5, false); !slices.Equal(got, []string{"d", "b", "a", "c", "d"}) {
		t.Fatalf("arranged order %v", got)
	}
	if got := tabSequence(ui, 2, true); !slices.Equal(got, []string{"c", "a"}) {
		t.Fatalf("Shift+Tab should walk the arranged order backwards: %v", got)
	}
	if got := ui.TabStops(); !slices.Equal(got, []string{"d", "b", "a", "c"}) {
		t.Fatalf("TabStops should list the arranged order: %v", got)
	}
	ui.byID["b"].Disabled = true
	if got := ui.TabStops(); !slices.Equal(got, []string{"d", "a", "c"}) {
		t.Fatalf("TabStops should leave out a disabled control: %v", got)
	}
	ui.FocusWidget("d")
	if got := tabSequence(ui, 1, false); !slices.Equal(got, []string{"a"}) {
		t.Fatalf("Tab should skip a disabled control in the arranged order: %v", got)
	}
}

func TestWidgetsGenerationChangesWithTheTree(t *testing.T) {
	ui := focusOrderFixture(t)
	gen := ui.WidgetsGeneration()
	ui.byID["a"].Text = "changed"
	if ui.WidgetsGeneration() != gen {
		t.Fatal("a property change is not a tree change")
	}
	addWidget(t, ui, &Widget{ID: "e", Kind: ButtonKind, Text: "e"})
	if ui.WidgetsGeneration() == gen {
		t.Fatal("adding a widget should change the generation")
	}
	gen = ui.WidgetsGeneration()
	if err := ui.Remove("e"); err != nil {
		t.Fatal(err)
	}
	if ui.WidgetsGeneration() == gen {
		t.Fatal("removing a widget should change the generation")
	}
}

// Code that moves focus shows the focus ring but not the tooltip; keyboard
// navigation shows both.
func TestFocusTooltipOpensOnlyForKeyboardNavigation(t *testing.T) {
	ui := focusOrderFixture(t)
	if !ui.FocusWidget("a") || ui.tooltipOwner() == nil {
		t.Fatal("by default FocusWidget opens the tooltip, as keyboard focus does")
	}
	ui.Blur()
	ui.QuietProgrammaticFocus = true
	if !ui.FocusWidget("b") || ui.tooltipOwner() != nil {
		t.Fatalf("FocusWidget opened %v's tooltip", ui.tooltipOwner())
	}
	if !ui.focusVisible {
		t.Fatal("FocusWidget should still show the focus ring")
	}
	ui.KeyDown(KeyTab, false)
	if owner := ui.tooltipOwner(); owner == nil || owner.ID != "c" {
		t.Fatalf("Tab should open the focused control's tooltip, got %v", owner)
	}
	if !ui.NavigateFocus("a") {
		t.Fatal("NavigateFocus refused a tab stop")
	}
	if owner := ui.tooltipOwner(); owner == nil || owner.ID != "a" {
		t.Fatalf("NavigateFocus should open the tooltip like Tab, got %v", owner)
	}
	ui.FocusWidget("d")
	if ui.OpenTooltip() != "" {
		t.Fatal("FocusWidget after keyboard navigation opened a tooltip")
	}
}

func TestOverlayFocusMovesQuietly(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 600, H: 400}
	ui.QuietProgrammaticFocus = true
	addWidget(t, ui, &Widget{ID: "opener", Kind: ButtonKind, Text: "Open", Tooltip: "Open the dialog", Bounds: Rect{X: 10, Y: 10, W: 80, H: 30}})
	addWidget(t, ui, &Widget{ID: "dialog", Kind: DialogKind, Text: "Dialog", Bounds: Rect{X: 100, Y: 100, W: 300, H: 160}})
	addWidget(t, ui, &Widget{ID: "field", Parent: "dialog", Kind: InputKind, Tooltip: "Type here", Bounds: Rect{X: 120, Y: 140, W: 200, H: 30}})
	ui.KeyDown(KeyTab, false)
	if ui.Focused() != "opener" {
		t.Fatalf("focus %q", ui.Focused())
	}
	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if ui.Focused() != "field" || ui.tooltipOwner() != nil {
		t.Fatalf("opening the dialog should focus its field quietly: focus %q tooltip %v", ui.Focused(), ui.tooltipOwner())
	}
	ui.KeyDown(KeyEscape, false)
	if ui.Focused() != "opener" || ui.tooltipOwner() != nil {
		t.Fatalf("Escape should return focus to the opener quietly: focus %q tooltip %v", ui.Focused(), ui.tooltipOwner())
	}
}

func TestDialogCloseButtonIsANamedButton(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 600, H: 400}
	addWidget(t, ui, &Widget{ID: "dialog", Kind: DialogKind, Text: "Settings", Bounds: Rect{X: 100, Y: 100, W: 300, H: 160}})
	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	for _, n := range ui.AccessibilityTree() {
		if n.WidgetID == "dialog::close" {
			if n.Role != AccessibilityButton || n.Name != "Close" {
				t.Fatalf("close button published as %q %q", n.Role, n.Name)
			}
			return
		}
	}
	t.Fatal("the dialog's close button is missing from the tree")
}

// A control rebuilt under keyboard focus (a tab switched with an arrow key,
// say) keeps its tooltip when code focuses it again.
func TestQuietFocusKeepsTheKeyboardTooltipOfARebuiltControl(t *testing.T) {
	ui := focusOrderFixture(t)
	ui.QuietProgrammaticFocus = true
	ui.KeyDown(KeyTab, false)
	if ui.OpenTooltip() != "a" {
		t.Fatalf("Tab opened %q", ui.OpenTooltip())
	}
	if err := ui.Replace("a", &Widget{ID: "a", Kind: ButtonKind, Text: "a", Tooltip: "About a", Bounds: Rect{X: 10, Y: 10, W: 50, H: 30}}); err != nil {
		t.Fatal(err)
	}
	ui.FocusWidget("a")
	if ui.OpenTooltip() != "a" {
		t.Fatalf("refocusing the rebuilt control lost its tooltip: %q", ui.OpenTooltip())
	}
	// Another control focused by code stays quiet.
	ui.FocusWidget("c")
	if ui.OpenTooltip() != "" {
		t.Fatalf("code focus opened %q", ui.OpenTooltip())
	}
	ui.FocusWidget("a")
	if ui.OpenTooltip() != "" {
		t.Fatal("returning to a control after focus moved on reopened its tooltip")
	}
}

func TestListEditorRowButtonsSayWhichRow(t *testing.T) {
	app, _ := listEditorFixture(t, false)
	names := map[string]string{}
	for _, n := range app.AccessibilityTree() {
		names[n.WidgetID] = n.Name
	}
	for id, want := range map[string]string{
		"list:row:0:handle": "Drag item 1 to reorder",
		"list:row:1:up":     "Move item 2 up",
		"list:row:0:down":   "Move item 1 down",
		"list:row:1:remove": "Remove item 2",
	} {
		if names[id] != want {
			t.Errorf("%s is named %q, want %q", id, names[id], want)
		}
	}
}
