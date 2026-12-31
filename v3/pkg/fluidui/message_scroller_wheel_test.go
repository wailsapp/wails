package fluidui

import (
	"fmt"
	"testing"
)

// TestMessageScrollerKeepsAWheelGoingWhenHistoryIsAdded adds and removes older messages in the
// middle of a wheel burst.
func TestMessageScrollerKeepsAWheelGoingWhenHistoryIsAdded(t *testing.T) {
	ui := NewUI()
	message := func(id string) Element { return FlexColumn().ID(id).Height(Px(100)) }
	var messages []Element
	for i := range 40 {
		messages = append(messages, message(fmt.Sprintf("m%d", i)))
	}
	s, err := ui.AddMessageScroller(MessageScrollerOptions{ID: "list", Flex: &FlexStyle{Width: Percent(100), Height: Percent(100)}, Messages: messages})
	if err != nil {
		t.Fatal(err)
	}
	layout := func() {
		t.Helper()
		if err := ui.Layout(Rect{W: 400, H: 500}); err != nil {
			t.Fatal(err)
		}
	}
	layout()
	if err := ui.ScrollTo("list::viewport", 0, 2000); err != nil {
		t.Fatal(err)
	}
	layout()
	place := func() float64 {
		b, _ := ui.PartBounds("m20", Rect{})
		return b.Y
	}
	step := func() float64 {
		before := place()
		ui.Wheel(200, 200, 0, -40)
		ui.StepScroll(1. / 60)
		layout()
		return place() - before
	}
	for range 5 {
		step()
	}
	moving := step()
	for _, change := range []func() error{
		func() error { return s.Prepend(message("older0"), message("older1")) },
		func() error { return ui.Remove("older0") },
	} {
		before := place()
		if err := change(); err != nil {
			t.Fatal(err)
		}
		layout()
		if at := place(); at != before {
			t.Errorf("the reader went from %v to %v", before, at)
		}
		if next := step(); next < moving/2 {
			t.Errorf("the scroll went on by %v, and by %v before", next, moving)
		}
	}
}
