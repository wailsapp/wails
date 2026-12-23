package fluidui

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestAddTreePreservesParentIdentityAndTypedCallbacks(t *testing.T) {
	ui := NewUI()
	var text string
	var checked bool
	clicks := 0
	input := idInput("name").OnChange(func(value string) { text = value }).Height(Px(36))
	checkbox := idCheckbox("enabled").OnChange(func(value bool) { checked = value }).Width(Px(16)).Height(Px(16))
	button := idButton("save", "Save").OnClick(func() { clicks++ }).Height(Px(36))
	card := idCard("form", input, checkbox, button).WithBounds(Rect{W: 300, H: 220})
	if err := ui.AddTree(card); err != nil {
		t.Fatal(err)
	}
	if ui.byID["form"] != card.Widget || ui.byID["name"] != input.Widget || input.Widget.parent != card.Widget {
		t.Fatal("registration lost retained widget identity or tree ownership")
	}
	if err := ui.Layout(Rect{W: 300, H: 220}); err != nil {
		t.Fatal(err)
	}
	clickElement(t, ui, "name")
	ui.TextInput("Ada")
	clickElement(t, ui, "enabled")
	clickElement(t, ui, "save")
	if text != "Ada" || !checked || clicks != 1 {
		t.Fatalf("typed callbacks: text=%q checked=%v clicks=%d", text, checked, clicks)
	}
}

func TestAddTreeValidationIsAtomic(t *testing.T) {
	ui := NewUI()
	group := idNewResizable("panels", ResizableProps{Options: ResizableOptions{Panels: map[string]ResizablePanelOptions{
		"first": {Size: 100}, "second": {MinSize: 20},
	}}}, idFlexRow("first"))
	if err := ui.AddTree(group); err != nil {
		t.Fatal(err)
	}
	before := cloneElementWidget(group.Widget)
	count := len(ui.widgets)
	second := idFlexRow("second")
	second.Widget.Parent = "panels"
	invalid := idSlider("invalid").Range(10, 1)
	if err := ui.AddTree(second, invalid); err == nil {
		t.Fatal("invalid slider should reject the entire collection")
	}
	if len(ui.widgets) != count || ui.byID["second"] != nil || ui.byID["panels::handle:0"] != nil || ui.byID["panels"] != group.Widget {
		t.Fatal("failed registration changed the live registry")
	}
	if !reflect.DeepEqual(group.Widget.Resizable, before.Resizable) {
		t.Fatalf("trial registration mutated existing panel options: %#v", group.Widget.Resizable)
	}
	if second.Widget.parent != nil || second.Widget.preferred != (Rect{}) {
		t.Fatal("trial registration mutated caller's widget")
	}
}

func TestAddTreeRejectsGeneratedIDCollisionsAndCycles(t *testing.T) {
	for _, generatedFirst := range []bool{false, true} {
		ui := NewUI()
		picker := idNewDatePicker("date", DatePickerProps{})
		conflict := idNewLabel("date::calendar", "collision")
		elements := []Element{picker, conflict}
		if generatedFirst {
			elements = []Element{conflict, picker}
		}
		if err := ui.AddTree(elements...); err == nil || !strings.Contains(err.Error(), "date::calendar") {
			t.Fatalf("expected generated ID collision, got %v", err)
		}
		if len(ui.widgets) != 0 || picker.Widget.DatePicker.Calendar.Mode != "" {
			t.Fatal("collision left initialised widgets or modified options")
		}
	}
	ui := NewUI()
	cycle := idFlexRow("cycle")
	cycle.Children = []Element{cycle}
	if err := ui.AddTree(cycle); err == nil {
		t.Fatal("repeated widget must be rejected")
	}
	child := idNewLabel("child", "x")
	child.Widget.Parent = "elsewhere"
	if err := ui.AddTree(idFlexRow("parent", child)); err == nil {
		t.Fatal("conflicting parent must be rejected")
	}
}

func TestAddTreeGeneratedCallbacksBindToLiveUI(t *testing.T) {
	ui := NewUI()
	var query string
	var selection CalendarSelection
	command := idNewCommand("command", CommandProps{Options: CommandOptions{Items: []CommandItem{{ID: "one", Text: "One"}, {ID: "two", Text: "Two"}}},
		OnChange: func(state CommandState) { query = state.Query }}).WithBounds(Rect{W: 300, H: 240})
	picker := idNewDatePicker("date", DatePickerProps{OnChange: func(value CalendarSelection) { selection = value }}).WithBounds(Rect{Y: 250, W: 240, H: 36})
	if err := ui.AddTree(command, picker); err != nil {
		t.Fatal(err)
	}
	ui.setFocus(ui.byID["command::input"], true)
	ui.TextInput("Two")
	state, err := ui.CommandState("command")
	if err != nil || state.Query != "Two" || query != "Two" || !reflect.DeepEqual(state.VisibleIDs, []string{"two"}) {
		t.Fatalf("generated command callback used detached state: %#v %q %v", state, query, err)
	}
	if err := ui.OpenDatePicker("date"); err != nil {
		t.Fatal(err)
	}
	if ui.focused != "date::calendar" || !picker.Widget.Open {
		t.Fatal("date picker generated callbacks did not update live focus/open state")
	}
	date := time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC)
	if err := ui.SetDatePickerSelection("date", date); err != nil {
		t.Fatal(err)
	}
	if len(selection.Dates) != 1 || !selection.Dates[0].Equal(date) {
		t.Fatalf("generated calendar callback did not reach owner: %#v", selection)
	}
	if err := ui.CloseDatePicker("date"); err != nil || picker.Widget.Open {
		t.Fatalf("date picker failed to close: %v", err)
	}
}

func TestAddTreeDefersCallbacksUntilWholeTreeExists(t *testing.T) {
	ui := NewUI()
	events := 0
	picker := idNewDatePicker("date", DatePickerProps{OnOpenChange: func(open bool) {
		if ui.byID["last"] == nil {
			t.Error("callback ran before registration completed")
		}
		if open {
			events++
		}
	}}).WithBounds(Rect{W: 200, H: 36})
	picker.Widget.Open = true
	if err := ui.AddTree(picker, idNewLabel("last", "last")); err != nil {
		t.Fatal(err)
	}
	if events != 1 {
		t.Fatalf("initial open callback count=%d, want one", events)
	}
}

func clickElement(t *testing.T, ui *UI, id string) {
	t.Helper()
	bounds, ok := ui.Bounds(id)
	if !ok {
		t.Fatalf("missing widget %q", id)
	}
	x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
}
