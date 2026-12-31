package fluidui

import (
	"fmt"
	"math"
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

// TestMessageScrollerScrollsPastAnEdgeThatMovedAway adds messages at an edge that a fast wheel
// already pulls at. The wheel goes on into the new ones.
func TestMessageScrollerScrollsPastAnEdgeThatMovedAway(t *testing.T) {
	for _, test := range []struct {
		name  string
		start float64
		turn  float64
		add   func(*MessageScroller, ...Element) error
	}{
		{"older messages", 600, -200, (*MessageScroller).Prepend},
		{"newer messages", 2900, 200, (*MessageScroller).Append},
	} {
		t.Run(test.name, func(t *testing.T) {
			ui := NewUI()
			messages := func(prefix string) []Element {
				var all []Element
				for i := range 40 {
					all = append(all, FlexColumn().ID(fmt.Sprintf("%s%d", prefix, i)).Height(Px(100)))
				}
				return all
			}
			s, err := ui.AddMessageScroller(MessageScrollerOptions{ID: "list", Flex: &FlexStyle{Width: Percent(100), Height: Percent(100)}, Messages: messages("m")})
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
			if err := ui.ScrollTo("list::viewport", 0, test.start); err != nil {
				t.Fatal(err)
			}
			layout()
			place := func() float64 {
				b, _ := ui.PartBounds("m20", Rect{})
				return b.Y
			}
			step := func() float64 {
				before := place()
				ui.Wheel(200, 200, 0, test.turn)
				ui.StepScroll(1. / 60)
				layout()
				return math.Abs(place() - before)
			}
			for range 6 {
				step()
			}
			if at, _ := ui.ScrollState("list::viewport"); at.Overscroll.Y == 0 {
				t.Fatalf("the wheel does not pull at the edge yet: %+v", at)
			}
			before := place()
			if err := test.add(s, messages("new")...); err != nil {
				t.Fatal(err)
			}
			layout()
			if at := place(); math.Abs(at-before) > 0.01 {
				t.Errorf("the reader went from %v to %v", before, at)
			}
			for i := range 12 {
				if moved := step(); moved < 40 {
					t.Fatalf("turn %d after the new messages moved the list by %v", i, moved)
				}
			}
		})
	}
}

// TestMessageScrollerKeepsTheRestOfAScrollWhenHistoryIsRemoved removes an old message while the
// wheel scrolls down close to the end, where the shorter list no longer reaches as far.
func TestMessageScrollerKeepsTheRestOfAScrollWhenHistoryIsRemoved(t *testing.T) {
	for _, test := range []struct{ offset, turn float64 }{{3700, 100}, {3700, 200}, {3900, 50}} {
		ui := NewUI()
		var messages []Element
		for i := range 40 {
			messages = append(messages, FlexColumn().ID(fmt.Sprintf("m%d", i)).Height(Px(100)))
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
		if err := ui.ScrollTo("list::viewport", 0, test.offset); err != nil {
			t.Fatal(err)
		}
		layout()
		ui.Wheel(200, 200, 0, test.turn)
		ui.StepScroll(1. / 60)
		left := func() float64 { return s.viewport.scrollMotion.y.target - s.viewport.ScrollY }
		rest, speed := left(), s.viewport.scrollMotion.y.velocity
		if rest <= 0 || speed <= 0 {
			t.Fatalf("from %v, the wheel does not scroll: %v pixels left at %v", test.offset, rest, speed)
		}
		if err := ui.Remove("m0"); err != nil {
			t.Fatal(err)
		}
		layout()
		if now := s.viewport.scrollMotion.y.velocity; math.Abs(left()-rest) > 0.01 || now != speed {
			t.Errorf("from %v by %v: %v pixels left at %v, and %v at %v before", test.offset, test.turn, left(), now, rest, speed)
		}
	}
}
