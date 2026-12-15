package fluidui

import (
	"reflect"
	"testing"
	"time"
)

func typeaheadFixture(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	w := &Widget{ID: "select", Kind: SelectKind, Choice: "black", Bounds: Rect{20, 20, 200, 36}, Options: []SelectOption{
		{Value: "black", Label: "Black"},
		{Value: "blue", Label: "Blue"},
		{Value: "blue-gray", Label: "Blue gray"},
		{Value: "brown", Label: "Brown", Disabled: true},
		{Value: "green", Label: "Green"},
		{Value: "new-york", Label: "New York"},
		{Value: "new-zealand", Label: "New Zealand"},
		{Value: "japanese", Label: "日本語"},
	}}
	addWidget(t, ui, w)
	if err := ui.Focus(w.ID); err != nil {
		t.Fatal(err)
	}
	return ui, w
}

func TestClosedSelectTypeaheadCyclesWithoutOpening(t *testing.T) {
	ui, w := typeaheadFixture(t)
	var values []string
	w.OnEvent = func(e Event) {
		if e.Type == OpenChange {
			t.Fatal("closed typeahead opened the menu")
		}
		if e.Type == Change {
			if e.Value != w.Choice || ui.selectMenu != nil {
				t.Fatal("callback observed an uncommitted or open select")
			}
			values = append(values, e.Value.(string))
		}
	}
	for _, want := range []string{"blue", "blue-gray", "black"} {
		ui.TextInput("b")
		if w.Choice != want || ui.Focused() != w.ID {
			t.Fatalf("choice=%s focus=%s want=%s", w.Choice, ui.Focused(), want)
		}
	}
	if !reflect.DeepEqual(values, []string{"blue", "blue-gray", "black"}) {
		t.Fatalf("change events=%v", values)
	}
}

func TestSelectTypeaheadSpaceExtendsMultiwordSearch(t *testing.T) {
	for _, open := range []bool{false, true} {
		t.Run(map[bool]string{false: "closed", true: "open"}[open], func(t *testing.T) {
			ui, w := typeaheadFixture(t)
			if open {
				if err := ui.OpenSelect(w.ID); err != nil {
					t.Fatal(err)
				}
			}
			ui.TextInput("new")
			ui.KeyDown(KeySpace, false)
			ui.TextInput(" ") // Native adapters send key and text events separately.
			ui.TextInput("z")
			if (ui.selectMenu != nil) != open {
				t.Fatal("Space changed visibility while typing a prefix")
			}
			if open {
				if w.Choice != "black" || ui.selectMenu.active != 6 {
					t.Fatal("open typeahead committed or selected the wrong item")
				}
				ui.KeyDown(KeyEnter, false)
			}
			if w.Choice != "new-zealand" {
				t.Fatalf("multiword match=%s", w.Choice)
			}
		})
	}
}

func TestSelectOpeningSpaceDoesNotPolluteTypeahead(t *testing.T) {
	ui, w := typeaheadFixture(t)
	ui.KeyDown(KeySpace, false)
	ui.TextInput(" ")
	ui.TextInput("b")
	if ui.selectMenu == nil || ui.selectMenu.active != 1 || w.Choice != "black" {
		t.Fatal("opening Space prevented the first menu typeahead match")
	}
}

func TestClosedSelectTypeaheadUnicodeAndUnavailableControls(t *testing.T) {
	ui, w := typeaheadFixture(t)
	ui.TextInput("日本")
	if w.Choice != "japanese" || ui.selectMenu != nil {
		t.Fatal("closed Unicode typeahead failed")
	}
	w.Disabled = true
	ui.TextInput("b")
	if w.Choice != "japanese" {
		t.Fatal("disabled select accepted typeahead")
	}
	other := &Widget{ID: "menu", Kind: DropdownKind, Bounds: Rect{20, 80, 200, 36}, Options: []SelectOption{{Value: "action", Label: "Action"}}}
	addWidget(t, ui, other)
	if err := ui.Focus(other.ID); err != nil {
		t.Fatal(err)
	}
	other.OnEvent = func(e Event) {
		if e.Type == Click {
			t.Fatal("typing activated a closed dropdown action")
		}
	}
	ui.TextInput("a")
	if ui.selectMenu != nil {
		t.Fatal("typing opened a closed dropdown")
	}
}

func TestClosedSelectTypeaheadCallbackOwnsFollowingState(t *testing.T) {
	for _, action := range []string{"open", "open-close", "remove", "refocus"} {
		t.Run(action, func(t *testing.T) {
			ui, w := typeaheadFixture(t)
			addWidget(t, ui, &Widget{ID: "field", Kind: InputKind, Bounds: Rect{20, 80, 200, 36}})
			changes := 0
			w.OnEvent = func(e Event) {
				if e.Type != Change {
					return
				}
				changes++
				var err error
				switch action {
				case "open":
					err = ui.OpenSelect(w.ID)
				case "open-close":
					err = ui.OpenSelect(w.ID)
					ui.CloseSelect()
				case "remove":
					err = ui.Remove(w.ID)
				case "refocus":
					err = ui.Focus("field")
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			ui.TextInput("blue g")
			if changes != 1 || w.Choice != "blue" || ui.byID["field"].Text != "" {
				t.Fatalf("old text batch outlived its callback: changes=%d choice=%s", changes, w.Choice)
			}
			if action == "open" && (ui.selectMenu == nil || ui.selectMenu.active != 1) {
				t.Fatal("typeahead callback's menu was changed by the old text batch")
			}
		})
	}
}

func TestSelectTypeaheadTimeoutAndOpeningReset(t *testing.T) {
	ui, w := typeaheadFixture(t)
	ui.TextInput("n")
	w.selectSearch.typed = time.Now().Add(-2 * time.Second)
	ui.TextInput("b")
	if w.Choice != "black" {
		t.Fatalf("expired prefix was retained: %q", w.Choice)
	}
	ui.KeyDown(KeyEnter, false)
	if w.selectSearch != nil || ui.selectMenu == nil {
		t.Fatal("opening did not reset the closed trigger search")
	}
	ui.TextInput("n")
	ui.selectMenu.typed = time.Now().Add(-2 * time.Second)
	ui.KeyDown(KeySpace, false)
	if ui.selectMenu != nil || w.Choice != "new-york" {
		t.Fatal("Space after an expired search did not commit")
	}
	ui.KeyDown(KeySpace, false)
	ui.TextInput(" ")
	ui.TextInput("b")
	if ui.selectMenu == nil || ui.selectMenu.active != 0 {
		t.Fatal("reopening retained a previous menu search")
	}
}

func TestSelectTypeaheadDoesNotEmitForSameOrUnmatchedValue(t *testing.T) {
	ui, w := typeaheadFixture(t)
	w.Choice = "green"
	changes := 0
	w.OnEvent = func(e Event) {
		if e.Type == Change {
			changes++
		}
	}
	ui.TextInput("green")
	ui.TextInput("zz")
	if w.Choice != "green" || changes != 0 {
		t.Fatalf("unmatched/current option emitted changes=%d choice=%s", changes, w.Choice)
	}
	w.selectSearch.typed = time.Now().Add(-2 * time.Second)
	w.Choice = ""
	ui.TextInput("b")
	if w.Choice != "black" || changes != 1 {
		t.Fatal("placeholder selection skipped the first matching option")
	}
}
