package view

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

func TestToggleRoundTrip(t *testing.T) {
	pressed := fluidui.NewProperty(false)
	b := NewBindings()
	Bind(b, "t.on", pressed)
	h := mountNodes(t, b, `{"id": "x", "type": "toggle", "bindings": {"checked": {"source": "t.on", "mode": "twoWay"}}, "events": {"change": "t.fire"}}`)
	id := viewdoc.WidgetID("x")
	pressed.Set(true)
	h.settle()
	if !h.widget(id).Checked {
		t.Fatal("the model did not press the toggle")
	}
	h.expectQuiet()
	h.press(id)
	if pressed.Get() {
		t.Fatal("a click did not reach the model")
	}
	h.expectFired("t.fire")
}

func TestComboboxRoundTrip(t *testing.T) {
	picked := fluidui.NewProperty("b")
	options := fluidui.NewProperty([]string{"a|Alpha", "b|Beta", "c|Gamma"})
	b := NewBindings()
	Bind(b, "t.pick", picked)
	Bind(b, "t.options", options)
	h := mountNodes(t, b, `{"id": "x", "type": "combobox", "props": {"label": "Letter", "options": ["a", "b"]},
	  "bindings": {"value": {"source": "t.pick", "mode": "twoWay"}, "items": {"source": "t.options", "mode": "oneWay"}}, "events": {"change": "t.fire"}}`)
	id := h.view.control("x").ID
	view := h.native.UI
	state := func() fluidui.ComboboxState {
		t.Helper()
		value, err := view.ComboboxState(id)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	if got := state(); got.Value != "b" || got.Text != "Beta" {
		t.Fatalf("initial %+v", got)
	}
	picked.Set("c")
	h.settle()
	if got := state(); got.Value != "c" {
		t.Fatalf("model %+v", got)
	}
	h.expectQuiet()
	// Typing filters and commits nothing; only a choice reaches the model.
	if err := view.Focus(id + "::input"); err != nil {
		t.Fatal(err)
	}
	if err := view.OpenCombobox(id); err != nil {
		t.Fatal(err)
	}
	if err := view.SetComboboxQuery(id, "alp"); err != nil {
		t.Fatal(err)
	}
	if picked.Get() != "c" {
		t.Fatalf("a query reached the model: %q", picked.Get())
	}
	h.expectQuiet()
	if got := state(); !slices.Equal(got.VisibleValues, []string{"a"}) {
		t.Fatalf("filtered %+v", got)
	}
	view.KeyDown(fluidui.KeyEnter, false)
	if picked.Get() != "a" {
		t.Fatalf("choice = %q", picked.Get())
	}
	h.expectFired("t.fire")
	options.Set([]string{"a|Alpha", "z|Zeta"})
	h.settle()
	if err := view.SetComboboxQuery(id, ""); err != nil {
		t.Fatal(err)
	}
	if got := state(); !slices.Contains(got.VisibleValues, "z") {
		t.Fatalf("options did not follow the model: %+v", got)
	}
}

func TestCommandReportsOnlyWhatRuns(t *testing.T) {
	ran := fluidui.NewProperty("")
	items := fluidui.NewProperty([]string{"new|New file", "open|Open file"})
	b := NewBindings()
	Bind(b, "t.ran", ran)
	Bind(b, "t.items", items)
	h := mountNodes(t, b, `{"id": "x", "type": "command", "props": {"items": ["new|New file"]},
	  "bindings": {"value": {"source": "t.ran", "mode": "twoWay"}, "items": {"source": "t.items", "mode": "oneWay"}}, "events": {"change": "t.fire"}}`)
	id := viewdoc.WidgetID("x")
	view := h.native.UI
	if state, err := view.CommandState(id); err != nil || state.Selected != "new" {
		t.Fatalf("the first command should start active: %+v, %v", state, err)
	}
	if err := view.Focus(id + "::input"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeyDown, false)
	view.KeyDown(fluidui.KeyUp, false)
	h.expectQuiet()
	if err := view.SetCommandQuery(id, "open"); err != nil {
		t.Fatal(err)
	}
	h.expectQuiet()
	state, err := view.CommandState(id)
	if err != nil || !slices.Equal(state.VisibleIDs, []string{"open"}) {
		t.Fatalf("state %+v, %v", state, err)
	}
	view.KeyDown(fluidui.KeyEnter, false)
	if ran.Get() != "open" {
		t.Fatalf("ran = %q", ran.Get())
	}
	h.expectFired("t.fire")
	items.Set([]string{"quit|Quit"})
	h.settle()
	if err := view.SetCommandQuery(id, ""); err != nil {
		t.Fatal(err)
	}
	if state, _ := view.CommandState(id); !slices.Equal(state.VisibleIDs, []string{"quit"}) {
		t.Fatalf("items did not follow the model: %+v", state)
	}
}

func TestCalendarRoundTrip(t *testing.T) {
	day, span := fluidui.NewProperty("2026-03-04"), fluidui.NewProperty("2026-03-04,2026-03-09")
	b := NewBindings()
	Bind(b, "t.day", day)
	Bind(b, "t.span", span)
	h := mountNodes(t, b,
		`{"id": "x", "type": "calendar", "bindings": {"value": {"source": "t.day", "mode": "twoWay"}}, "events": {"change": "t.fire"}}`,
		`{"id": "y", "type": "calendar", "props": {"mode": "range"}, "bindings": {"value": {"source": "t.span", "mode": "twoWay"}}}`)
	view := h.native.UI
	x, y := viewdoc.WidgetID("x"), viewdoc.WidgetID("y")
	if selection, err := view.CalendarSelection(x); err != nil || len(selection.Dates) != 1 {
		t.Fatalf("initial %+v, %v", selection, err)
	}
	if selection, _ := view.CalendarSelection(y); !selection.To.Equal(time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("range %+v", selection)
	}
	day.Set("2026-08-20")
	h.settle()
	h.expectQuiet()
	if err := view.SetCalendarSelection(x, time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if day.Get() != "2026-08-21" {
		t.Fatalf("day = %q", day.Get())
	}
	h.expectFired("t.fire")
}

func TestInputOTPRoundTrip(t *testing.T) {
	code := fluidui.NewProperty("12")
	b := NewBindings()
	Bind(b, "t.code", code)
	h := mountNodes(t, b, `{"id": "x", "type": "input-otp", "props": {"length": 4, "groups": 2}, "bindings": {"value": {"source": "t.code", "mode": "twoWay"}}, "events": {"change": "t.fire"}}`)
	id := viewdoc.WidgetID("x")
	if h.widget(id).Text != "12" {
		t.Fatalf("initial %q", h.widget(id).Text)
	}
	if err := h.input.Type(context.Background(), id, "3"); err != nil {
		t.Fatal(err)
	}
	if code.Get() != "123" {
		t.Fatalf("typed %q", code.Get())
	}
	h.expectFired("t.fire")
	reported := make(chan error, 4)
	h.view.onError = func(err error) { reported <- err }
	code.Set("too long")
	h.settle()
	select {
	case <-reported:
	case <-time.After(5 * time.Second):
		t.Fatal("a bad value was not reported")
	}
	if got := h.widget(id).Text; got != "123" {
		t.Fatalf("a bad value shows %q", got)
	}
}

func TestContextMenuPicksAnItem(t *testing.T) {
	items := fluidui.NewProperty([]string{"cut|Cut", "-", "paste|Paste"})
	b := NewBindings()
	Bind(b, "t.items", items)
	h := mountNodes(t, b, `{"id": "x", "type": "context-menu", "props": {"items": ["a"]}, "bindings": {"items": {"source": "t.items", "mode": "oneWay"}}, "events": {"change": "t.fire"},
	  "children": [{"id": "inner", "type": "button", "props": {"label": "Target"}}]}`)
	id := viewdoc.WidgetID("x")
	bounds, ok := h.native.UI.Bounds(viewdoc.WidgetID("inner"))
	if !ok || bounds.W <= 0 || bounds.H <= 0 {
		t.Fatalf("the child was not laid out: %+v", bounds)
	}
	// A right-click on a child belongs to the region around it.
	h.native.UI.SecondaryPointerDown(bounds.X+4, bounds.Y+4)
	if !h.native.UI.SelectOpen(id) {
		t.Fatal("no menu")
	}
	h.native.UI.KeyDown(fluidui.KeyDown, false)
	h.native.UI.KeyDown(fluidui.KeyEnter, false)
	h.expectFired("t.fire")
}

func TestTriggeredPanelsOpen(t *testing.T) {
	shown, card := fluidui.NewProperty(false), fluidui.NewProperty(false)
	b := NewBindings()
	Bind(b, "t.shown", shown)
	Bind(b, "t.card", card)
	h := mountNodes(t, b,
		`{"id": "p", "type": "popover", "props": {"label": "Open", "title": "Title"}, "bindings": {"open": {"source": "t.shown", "mode": "twoWay"}}, "children": [{"id": "inside", "type": "button", "props": {"label": "Inside"}}]}`,
		`{"id": "c", "type": "hover-card", "props": {"openDelay": 0, "closeDelay": 0}, "bindings": {"open": {"source": "t.card", "mode": "twoWay"}}, "children": [{"id": "note", "type": "text"}]}`)
	popup := h.widget(viewdoc.WidgetID("p") + "::popup")
	h.press(viewdoc.WidgetID("p") + "::trigger")
	if !popup.Open || !shown.Get() {
		t.Fatalf("the trigger did not open the popover: %v, %v", popup.Open, shown.Get())
	}
	shown.Set(false)
	h.settle()
	if popup.Open {
		t.Fatal("the model did not close the popover")
	}
	preview := h.widget(viewdoc.WidgetID("c") + "::popup")
	card.Set(true)
	h.settle()
	if !preview.Open {
		t.Fatal("the model did not open the hover card")
	}
	if inner, ok := h.native.UI.Bounds(viewdoc.WidgetID("note")); !ok || inner.W <= 0 {
		t.Fatalf("hover card content: %+v", inner)
	}
	card.Set(false)
	h.settle()
	if preview.Open {
		t.Fatal("the model did not close the hover card")
	}
	// The pointer opens it too, after its delay.
	bounds, _ := h.native.UI.Bounds(viewdoc.WidgetID("c") + "::trigger")
	if err := automation.Dispatch(h.native.UI, automation.InputEvent{Type: "move", X: bounds.X + 4, Y: bounds.Y + 4}); err != nil {
		t.Fatal(err)
	}
	h.native.UI.AnimationTime += 1
	h.native.UI.StepHoverCards()
	h.native.UI.AnimationTime += 1
	h.native.UI.StepHoverCards()
	if !preview.Open || !card.Get() {
		t.Fatalf("hovering did not open it: %v, %v", preview.Open, card.Get())
	}
}

func TestReloadPutsTheToasterBackOnTop(t *testing.T) {
	h := mountFamily(t, skins.Borealis, NewBindings(), `{"id": "note", "type": "toaster"}`)
	if err := h.view.Toast(Toast{Title: "Saved"}); err != nil {
		t.Fatal(err)
	}
	h.native.Update()
	id := h.view.toaster.Root().ID
	h.view.dropToaster()
	if _, ok := h.native.UI.Lookup(id); ok || h.view.toaster != nil {
		t.Fatal("the toaster outlived the reload")
	}
	if err := h.view.Toast(Toast{Title: "Again"}); err != nil {
		t.Fatal(err)
	}
	h.native.Update()
	if toasts := h.view.toaster.State(); len(toasts) != 1 || toasts[0].Title != "Again" {
		t.Fatalf("toasts %+v", toasts)
	}
}

func TestToast(t *testing.T) {
	for _, family := range []string{skins.Borealis, skins.Australis} {
		t.Run(family, func(t *testing.T) {
			h := mountFamily(t, family, NewBindings(), `{"id": "note", "type": "toaster", "props": {"position": "top-left", "duration": 2, "maxVisible": 1}}`)
			if err := h.view.Toast(Toast{}); err == nil {
				t.Fatal("an empty toast was accepted")
			}
			if err := h.view.Toast(Toast{Title: "Saved", Description: "On disk"}); err != nil {
				t.Fatal(err)
			}
			if err := h.view.Toast(Toast{Title: "Failed", Destructive: true}); err != nil {
				t.Fatal(err)
			}
			h.native.Update()
			toasts := h.view.toaster.State()
			if len(toasts) != 2 || toasts[0].Title != "Saved" || !toasts[0].Visible || toasts[1].Visible {
				t.Fatalf("toasts %+v", toasts)
			}
			if toasts[0].Remaining != 2*time.Second {
				t.Fatalf("duration %v", toasts[0].Remaining)
			}
			if err := h.native.UI.Layout(fluidui.Rect{W: 900, H: 700}); err != nil {
				t.Fatal(err)
			}
			if bounds, ok := h.native.UI.Bounds(h.view.toaster.Root().ID); !ok || bounds.X != 16 || bounds.Y != 16 {
				t.Fatalf("a top-left toaster sits at %+v", bounds)
			}
		})
	}
	without := mountFamily(t, skins.Borealis, NewBindings(), `{"id": "plain", "type": "text"}`)
	var reported error
	without.view.onError = func(err error) { reported = err }
	if err := without.view.Toast(Toast{Title: "x"}); err != nil {
		t.Fatal(err)
	}
	without.native.Update()
	if reported == nil || !strings.Contains(reported.Error(), "toaster") {
		t.Fatalf("no toaster: %v", reported)
	}
}
