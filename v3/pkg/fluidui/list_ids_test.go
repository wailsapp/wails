package fluidui

import (
	"slices"
	"strings"
	"testing"
)

// rowsView mounts a list of one row for each key, and fails on any error in the rows.
func rowsView(t *testing.T, keys *Property[[]string], row func(string) Element) *UI {
	t.Helper()
	view := NewUI()
	view.OnActionError = func(err *ActionError) bool {
		t.Error(err)
		return true
	}
	renderer, err := newTestRenderer(800, 600, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	view.MeasureWidget = renderer.MeasureWidget
	view.Viewport = Rect{W: 800, H: 600}
	if err := view.AddTree(idFlexColumn("page", List(keys, row).ID("l").Element).Size(800, 600)); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	return view
}

func TestControlsWhosePartsNameTheirParentMountInARow(t *testing.T) {
	controls := map[string]func() Element{
		"number": func() Element { return NewNumberInput(NumberInputOptions{}) },
		"tags":   func() Element { return NewTagInput(TagInputOptions{Tags: []string{"go"}}) },
		"color":  func() Element { return NewColorPicker(ColorPickerOptions{}).Element(placeholderID()) },
		"swatch": func() Element { return NewColorPicker(ColorPickerOptions{Compact: true}).Element(placeholderID()) },
	}
	shapes := map[string]func(Element) Element{
		"row itself":     func(control Element) Element { return control },
		"named":          func(control Element) Element { return control.ID("amount") },
		"nested":         func(control Element) Element { return FlexRow(Text("Amount"), control) },
		"nested, named":  func(control Element) Element { return idFlexRow("row", control.ID("amount")) },
		"in a Field":     func(control Element) Element { return Field(control.ID("amount")).Label("Amount") },
		"in a named one": func(control Element) Element { return Field(control).Label("Amount").ID("field") },
	}
	for name, control := range controls {
		for shape, in := range shapes {
			t.Run(name+"/"+shape, func(t *testing.T) {
				view := rowsView(t, NewProperty([]string{"a", "b"}), func(string) Element { return in(control()) })
				pool := view.mustPool("l")
				mounted := 0
				for _, slot := range pool.slots {
					if slot.index < 0 {
						continue
					}
					mounted++
					for _, w := range slot.live {
						if view.byID[w.ID] != w {
							t.Errorf("%q is not in the window", w.ID)
						}
					}
				}
				if mounted != 2 {
					t.Fatalf("%d rows, want 2", mounted)
				}
				for _, w := range view.widgets {
					if strings.Contains(w.ID, placeholderPrefix) || strings.Count(w.ID, "l:row:") > 1 {
						t.Errorf("ID %q", w.ID)
					}
				}
			})
		}
	}
}

func TestControlsInARowStillWork(t *testing.T) {
	var tags *TagInput
	var number *NumberInput
	var menu *NavigationMenu
	picker := NewColorPicker(ColorPickerOptions{Compact: true})
	view := rowsView(t, NewProperty([]string{"a"}), func(string) Element {
		return FlexColumn(
			NewTagInput(TagInputOptions{Tags: []string{"go"}}).ID("tags").Into(&tags),
			NewNumberInput(NumberInputOptions{}).ID("amount").Into(&number),
			picker.Element("color"),
			NewNavigationMenu(NavigationMenuOptions{Items: []NavigationItem{
				{ID: "docs", Label: "Docs", Content: []Element{Text("Guide")}},
			}}).Into(&menu),
		)
	})

	if err := tags.AddTag("wails"); err != nil {
		t.Fatal(err)
	}
	if err := number.SetValue(NumberValue{Number: 3}); err != nil {
		t.Fatal(err)
	}
	picker.Open()
	layoutTwice(t, view)
	if got := tags.Tags(); !slices.Equal(got, []string{"go", "wails"}) {
		t.Errorf("tags %q", got)
	}
	if got := number.Value().Number; got != 3 {
		t.Errorf("number %v, want 3", got)
	}
	if popover := view.byID["l:row:0:color:popover"]; popover == nil || !popover.Open {
		t.Errorf("the picker did not open: %+v", popover)
	}
	if len(menu.triggers) != 1 || menu.triggers[0] == nil || menu.popups[0] == nil {
		t.Errorf("the menu did not find its items: %v %v", menu.triggers, menu.popups)
	}
}

func TestOnlyIDsAreScopedToARow(t *testing.T) {
	var text *TextView
	var dot *StatusDot
	var number *NumberInput
	var hold *HoldToConfirm
	var drawer *Drawer
	keywords := []string{"auto", "amount"}
	keys := NewProperty([]string{"a"})
	view := rowsView(t, keys, func(string) Element {
		return FlexColumn(
			// The text of each is also an ID in the row.
			NewTextView(TextViewOptions{Text: "text"}).ID("text").Into(&text),
			NewStatusDot(StatusDotProps{Label: "text"}).Into(&dot),
			NewNumberInput(NumberInputOptions{Placeholder: "amount", Suffix: "text", Keywords: keywords}).ID("amount").Into(&number),
			NewHoldToConfirm("Delete", HoldToConfirmProps{Variant: Destructive, Description: "text"}).Into(&hold),
			NewDrawer(DrawerOptions{Title: "text", Side: SheetRight}).ID("drawer").Into(&drawer),
		)
	})
	check := func() {
		t.Helper()
		for _, test := range []struct{ name, got, want string }{
			{"text", text.Text(), "text"},
			{"label", dot.Label(), "text"},
			{"placeholder", number.options.Placeholder, "amount"},
			{"suffix", number.options.Suffix, "text"},
			{"number ID", number.id, "l:row:0:amount"},
			{"variant", string(hold.props.Variant), string(Destructive)},
			{"description", hold.props.Description, "text"},
			{"drawer title", drawer.options.Title, "text"},
			{"drawer side", string(drawer.options.Side), string(SheetRight)},
			{"drawer ID", drawer.options.ID, "l:row:0:drawer"},
		} {
			if test.got != test.want {
				t.Errorf("%s is %q, want %q", test.name, test.got, test.want)
			}
		}
		if want := []string{"auto", "amount"}; !slices.Equal(keywords, want) || !slices.Equal(number.options.Keywords, want) {
			t.Errorf("keywords %q, the caller's %q, want %q", number.options.Keywords, keywords, want)
		}
	}
	check()

	// The row is built again from the same options.
	keys.Set([]string{"b"})
	layoutTwice(t, view)
	check()
}

func TestIDLeavesTextAlone(t *testing.T) {
	var view *TextView
	NewTextView(TextViewOptions{Text: "notes"}).ID("notes").ID("log").Into(&view)
	if got := view.Text(); got != "notes" {
		t.Errorf("text is %q, want %q", got, "notes")
	}
}

func TestRenamedSlicesAreCopies(t *testing.T) {
	held := struct{ cardIDs, titles []string }{[]string{"a", "b"}, []string{"a"}}
	callers := held.cardIDs
	renameHeld(&held, func(id string) string { return "row:" + id })
	if want := []string{"row:a", "row:b"}; !slices.Equal(held.cardIDs, want) {
		t.Errorf("IDs %q, want %q", held.cardIDs, want)
	}
	if !slices.Equal(callers, []string{"a", "b"}) || !slices.Equal(held.titles, []string{"a"}) {
		t.Errorf("the caller's slice is %q and the titles are %q", callers, held.titles)
	}
}
