package fluidui

import (
	"reflect"
	"strings"
	"testing"
)

// a Select's options can hold submenus; a submenu's row chooses its
// own option and the closed Select shows the chosen option's path.

func nestedSelectFixture(t *testing.T, filter bool) (*UI, *Widget, *[]string) {
	t.Helper()
	ui := NewUI()
	var changes []string
	w := &Widget{ID: "group", Kind: SelectKind, FilterMenu: filter, Bounds: Rect{20, 20, 240, 36}, Choice: "whole", Options: []SelectOption{
		{Value: "whole", Label: "The whole table"},
		{Value: "qty", Label: "qty · integer"},
		{Value: "invoice.issued", Label: "invoice ▸ issued · date"},
		{Value: "through:invoice.customer", Label: "invoice ▸ customer", Children: []SelectOption{
			{Value: "invoice.customer.id", Label: "id · integer"},
			{Value: "invoice.customer.name", Label: "name · text"},
			{Value: "invoice.customer.region", Label: "region · text"},
		}},
	}}
	w.OnEvent = func(ev Event) {
		if ev.Type == Change {
			changes = append(changes, ev.Value.(string))
		}
	}
	addWidget(t, ui, w)
	if err := ui.Focus(w.ID); err != nil {
		t.Fatal(err)
	}
	return ui, w, &changes
}

func TestNestedSelectValidatesItsTree(t *testing.T) {
	w := &Widget{Kind: SelectKind, Options: []SelectOption{{Value: "a", Label: "A", Children: []SelectOption{{Value: "b", Label: "B"}}}}}
	if err := validateSelect(w); err != nil {
		t.Fatalf("a nested select was refused: %v", err)
	}
	w.Choice = "b"
	if err := validateSelect(w); err != nil {
		t.Fatalf("a nested choice was refused: %v", err)
	}
	w.Choice = "a"
	if err := validateSelect(w); err == nil || !strings.Contains(err.Error(), "opens a submenu") {
		t.Fatalf("a submenu row as the value: %v", err)
	}
	w.Choice = ""
	w.Options[0].Children = append(w.Options[0].Children, SelectOption{Value: "a", Label: "again"})
	if err := validateSelect(w); err == nil {
		t.Fatal("a child repeating its parent's value was accepted")
	}
	w.Options[0].Children = []SelectOption{{Value: "b", Label: "B"}}
	w.Options[0].Kind = MenuCheckbox
	if err := validateSelect(w); err == nil {
		t.Fatal("a checkbox row with a submenu was accepted")
	}
}

// The keyboard: Right opens the submenu, Left closes it, typeahead jumps on
// the level it is on, and Enter picks the submenu's own row.
func TestNestedSelectKeyboardChoosesInASubmenu(t *testing.T) {
	ui, w, changes := nestedSelectFixture(t, false)
	ui.KeyDown(KeyDown, false) // opens on "The whole table"
	if row, _ := ui.OpenMenuRow(); row.Value != "whole" {
		t.Fatalf("opened on %+v", row)
	}
	ui.KeyDown(KeyEnd, false)
	ui.KeyDown(KeyRight, false)
	if row, _ := ui.OpenMenuRow(); row.Depth != 1 || row.Value != "invoice.customer.id" {
		t.Fatalf("Right moved to %+v", row)
	}
	ui.KeyDown(KeyLeft, false)
	if row, _ := ui.OpenMenuRow(); row.Depth != 0 || row.Value != "through:invoice.customer" || len(ui.selectMenu.levels) != 0 {
		t.Fatalf("Left moved to %+v, %d levels open", row, len(ui.selectMenu.levels))
	}
	// Enter on a submenu row opens it rather than choosing it.
	ui.KeyDown(KeyEnter, false)
	if row, _ := ui.OpenMenuRow(); row.Depth != 1 || w.Choice != "whole" || ui.selectMenu == nil {
		t.Fatalf("Enter on the submenu row: %+v, choice %q", row, w.Choice)
	}
	ui.TextInput("r") // typeahead on the submenu's own rows
	if row, _ := ui.OpenMenuRow(); row.Value != "invoice.customer.region" {
		t.Fatalf("typeahead moved to %+v", row)
	}
	ui.KeyDown(KeyUp, false)
	ui.KeyDown(KeyEnter, false)
	if w.Choice != "invoice.customer.name" || ui.selectMenu != nil || !reflect.DeepEqual(*changes, []string{"invoice.customer.name"}) {
		t.Fatalf("Enter chose %q (changes %v, menu open %v)", w.Choice, *changes, ui.selectMenu != nil)
	}
	if got := selectLabel(w); got != "invoice ▸ customer ▸ name · text" {
		t.Fatalf("the closed select shows %q", got)
	}
	// Reopened, the keyboard is on the row the choice is under.
	ui.KeyDown(KeyDown, false)
	if row, _ := ui.OpenMenuRow(); row.Value != "through:invoice.customer" {
		t.Fatalf("reopened on %+v", row)
	}
	ui.KeyDown(KeyEscape, false)
	// Closed typeahead passes over the submenu row: "i" reaches
	// "invoice ▸ issued", never the row that chooses nothing.
	ui.TextInput("i")
	if w.Choice != "invoice.issued" {
		t.Fatalf("closed typeahead chose %q", w.Choice)
	}
	ui.TextInput("i")
	if w.Choice != "invoice.issued" {
		t.Fatalf("closed typeahead moved on to %q", w.Choice)
	}
}

// The pointer: hovering a submenu row opens it, and a click on the
// submenu's row chooses that row, not the top level's row at its index.
func TestNestedSelectPointerChoosesTheSubmenusRow(t *testing.T) {
	ui, w, _ := nestedSelectFixture(t, false)
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.selectMenu.focusDepth = 0
	ui.openSubmenu(0, 3, false)
	box := ui.menuPanelBounds(1)
	options := ui.selectMenu.options(w, 1)
	row := menuOptionRow(box, options, 0, 0) // "id", at the index of "The whole table"
	ui.PointerDown(row.X+row.W/2, row.Y+row.H/2)
	ui.PointerUp(row.X+row.W/2, row.Y+row.H/2)
	if w.Choice != "invoice.customer.id" || ui.selectMenu != nil {
		t.Fatalf("the click chose %q (menu open %v)", w.Choice, ui.selectMenu != nil)
	}
}

// A filtered level keeps the submenu row that holds a match and the submenu
// opens filtered by the same text; the header row moves indexes and the
// choice is still the row the keyboard is on.
func TestNestedSelectFiltersEachLevel(t *testing.T) {
	ui, w, _ := nestedSelectFixture(t, true)
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("reg")
	if got, want := openMenuLabels(ui), []string{"Filter: reg", "invoice ▸ customer"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("filtered top level %q", got)
	}
	ui.KeyDown(KeyRight, false)
	if got, want := openMenuLabels(ui), []string{"Filter: reg", "region · text"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("filtered submenu %q", got)
	}
	ui.KeyDown(KeyEnter, false)
	if w.Choice != "invoice.customer.region" {
		t.Fatalf("Enter chose %q", w.Choice)
	}
}
