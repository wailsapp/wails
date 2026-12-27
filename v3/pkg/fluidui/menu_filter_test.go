package fluidui

import (
	"reflect"
	"testing"
)

// a FilterMenu Select or Dropdown filters its open menu as the person
// types instead of jumping.

func filterSelectFixture(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	w := &Widget{ID: "jump", Kind: SelectKind, FilterMenu: true, Bounds: Rect{20, 20, 200, 36}, Options: []SelectOption{
		{Value: "bind", Label: "Bind"},
		{Value: "fields", Label: "Fields", Kind: MenuLabel},
		{Value: "columns", Label: "Columns"},
		{Value: "highlights", Label: "Highlights"},
		{Value: "row-buttons", Label: "Row buttons"},
		{Value: "rules", Label: "Rules"},
		{Kind: MenuSeparator},
		{Value: "number-formats", Label: "Number formats", Disabled: true},
		{Value: "rows", Label: "Rows per page"},
	}}
	addWidget(t, ui, w)
	if err := ui.Focus(w.ID); err != nil {
		t.Fatal(err)
	}
	return ui, w
}

func openMenuLabels(ui *UI) []string {
	menu := ui.selectMenu
	var labels []string
	for _, o := range menu.options(ui.byID[menu.owner], menu.focusDepth) {
		labels = append(labels, o.Label)
	}
	return labels
}

func TestFilterMenuFiltersInsteadOfJumping(t *testing.T) {
	ui, w := filterSelectFixture(t)
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("r")
	ui.TextInput("o")
	ui.TextInput("w")
	if got, want := openMenuLabels(ui), []string{"Filter: row", "Row buttons", "Rows per page"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("filtered rows %q, want %q", got, want)
	}
	if row, ok := ui.OpenMenuRow(); !ok || row.Label != "Row buttons" || row.Filter != "row" || row.Index != 1 {
		t.Fatalf("keyboard on %+v (ok %v), want the first match", row, ok)
	}
	// The filter has no time-out: a pause doesn't start a new search.
	ui.TextInput(" b")
	if got, want := openMenuLabels(ui), []string{"Filter: row b", "Row buttons"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("after a space: %q", got)
	}
	ui.KeyDown(KeyBackspace, false)
	ui.KeyDown(KeyBackspace, false)
	if got := openMenuLabels(ui); len(got) != 3 || got[0] != "Filter: row" {
		t.Fatalf("Backspace: %q", got)
	}
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyEnter, false)
	if w.Choice != "rows" || ui.selectMenu != nil {
		t.Fatalf("Enter on the second match chose %q (menu open %v)", w.Choice, ui.selectMenu != nil)
	}
}

func TestFilterMenuEscapeClearsThenCloses(t *testing.T) {
	ui, w := filterSelectFixture(t)
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("zz")
	if got, want := openMenuLabels(ui), []string{"No matches for “zz”"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("no matches: %q", got)
	}
	ui.KeyDown(KeyEnter, false) // nothing to choose
	if ui.selectMenu == nil || w.Choice != "" {
		t.Fatal("Enter with no matches chose or closed")
	}
	ui.KeyDown(KeyEscape, false)
	if ui.selectMenu == nil {
		t.Fatal("the first Escape closed the menu instead of clearing the filter")
	}
	if got := openMenuLabels(ui); len(got) != len(w.Options) {
		t.Fatalf("after Escape the menu shows %q", got)
	}
	ui.KeyDown(KeyEscape, false)
	if ui.selectMenu != nil || ui.Focused() != w.ID {
		t.Fatal("the second Escape did not close the menu and keep focus")
	}
}

func TestFilterSelectOpensOnTypingWhenClosed(t *testing.T) {
	ui, w := filterSelectFixture(t)
	changes := 0
	w.OnEvent = func(e Event) {
		if e.Type == Change {
			changes++
		}
	}
	ui.TextInput("h")
	if ui.selectMenu == nil {
		t.Fatal("typing into a closed searchable select did not open it")
	}
	if row, ok := ui.OpenMenuRow(); !ok || row.Label != "Highlights" || row.Filter != "h" {
		t.Fatalf("keyboard on %+v", row)
	}
	if changes != 0 || w.Choice != "" {
		t.Fatal("typing changed the value before Enter")
	}
	ui.KeyDown(KeyEnter, false)
	if w.Choice != "highlights" || changes != 1 {
		t.Fatalf("Enter chose %q (%d changes)", w.Choice, changes)
	}
}

func TestFilterMenuSubmenusMatchByTheirEntries(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "value-of", Kind: DropdownKind, FilterMenu: true, Bounds: Rect{20, 20, 120, 32}, Options: []SelectOption{
		{Value: "fields", Label: "This form's fields", Children: []SelectOption{{Value: "${form.name}", Label: "name"}, {Value: "${form.email}", Label: "email"}}},
		{Value: "components", Label: "Components", Children: []SelectOption{
			{Value: "agents", Label: "Agents list", Children: []SelectOption{{Value: "${node.agents.value}", Label: "value"}}},
			{Value: "tickets", Label: "Tickets table", Children: []SelectOption{{Value: "${node.tickets.value}", Label: "value"}}},
		}},
		{Value: "clock", Label: "Clock", Children: []SelectOption{{Value: "${now}", Label: "now"}}},
	}}
	addWidget(t, ui, w)
	if err := ui.OpenMenu(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("agent")
	if got, want := openMenuLabels(ui), []string{"Filter: agent", "Components"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("top level %q, want %q", got, want)
	}
	// Components matched by an entry under it, so its submenu opens filtered too.
	ui.KeyDown(KeyRight, false)
	if got, want := openMenuLabels(ui), []string{"Filter: agent", "Agents list"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("submenu %q, want %q", got, want)
	}
	if row, ok := ui.OpenMenuRow(); !ok || row.Label != "Agents list" || row.Depth != 1 || row.Filter != "agent" {
		t.Fatalf("submenu keyboard on %+v", row)
	}
	// Agents list matches by its own label: its entries are all shown.
	ui.KeyDown(KeyRight, false)
	if got := openMenuLabels(ui); !reflect.DeepEqual(got, []string{"value"}) {
		t.Fatalf("third level %q", got)
	}
	var clicked any
	w.OnEvent = func(e Event) {
		if e.Type == Click {
			clicked = e.Value
		}
	}
	ui.KeyDown(KeyEnter, false)
	if clicked != "${node.agents.value}" {
		t.Fatalf("chose %v", clicked)
	}
}

func TestPlainSelectStillJumps(t *testing.T) {
	ui, w := filterSelectFixture(t)
	w.FilterMenu = false
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("r")
	if got := openMenuLabels(ui); len(got) != len(w.Options) {
		t.Fatalf("a plain select filtered: %q", got)
	}
	if row, _ := ui.OpenMenuRow(); row.Label != "Row buttons" {
		t.Fatalf("typeahead jumped to %+v", row)
	}
}

func TestMenuFilterMatches(t *testing.T) {
	sub := SelectOption{Label: "Components", Children: []SelectOption{{Label: "Agents list"}}}
	for _, c := range []struct {
		o      SelectOption
		filter string
		want   bool
	}{
		{SelectOption{Label: "Row buttons"}, "BUTT", true},
		{sub, "agents", true},
		{sub, "comp", true},
		{sub, "tickets", false},
		{SelectOption{Label: "Fields", Kind: MenuLabel}, "fie", false},
	} {
		if got := MenuFilterMatches(c.o, c.filter); got != c.want {
			t.Errorf("%q / %q: %v", c.o.Label, c.filter, got)
		}
	}
}

func TestFilterMenuStartsOnTheBestMatch(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "jump", Kind: SelectKind, FilterMenu: true, Bounds: Rect{20, 20, 200, 36}, Options: []SelectOption{
		{Value: "props", Label: "Properties"},
		{Value: "buttons", Label: "Row buttons"},
		{Value: "brow", Label: "Browse"},
	}}
	addWidget(t, ui, w)
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("ro")
	if row, _ := ui.OpenMenuRow(); row.Label != "Row buttons" {
		t.Fatalf("\"ro\" started on %+v, not the entry starting with it", row)
	}
	ui.KeyDown(KeyEscape, false)
	ui.TextInput("butt")
	if row, _ := ui.OpenMenuRow(); row.Label != "Row buttons" {
		t.Fatalf("\"butt\" started on %+v, not the entry with a word starting with it", row)
	}
	ui.KeyDown(KeyEscape, false)
	ui.TextInput("ow")
	if row, _ := ui.OpenMenuRow(); row.Label != "Row buttons" || row.Index != 1 {
		t.Fatalf("\"ow\" started on %+v, not the first match", row)
	}
}

// A real Space is a key and then the text: mid-filter the key is the
// filter's, so "row b" filters to Row buttons rather than picking a row.
func TestFilterMenuTakesASpaceAsText(t *testing.T) {
	ui, w := filterSelectFixture(t)
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("row")
	ui.KeyDown(KeySpace, false)
	ui.TextInput(" ")
	ui.TextInput("b")
	row, ok := ui.OpenMenuRow()
	if !ok || row.Filter != "row b" || row.Label != "Row buttons" {
		t.Fatalf("row, Space, b left %+v (open %v)", row, ok)
	}
}
