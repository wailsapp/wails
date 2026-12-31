package fluidui

import "testing"

// Layout builds a child's style straight into the item that keeps it, so nothing
// already in the destination may show through.
func TestFlexStyleIntoReplacesTheDestination(t *testing.T) {
	for _, w := range []*Widget{
		{Kind: TextKind},
		{Kind: CollapsibleKind},
		{Kind: ButtonGroupKind},
		{Kind: TextKind, Flex: &FlexStyle{Grow: 1, Position: Absolute, Width: Px(20)}},
	} {
		style := FlexStyle{Grow: 9, Gap: 9, Order: 9, Position: Absolute, Height: Px(9), Padding: AllEdges(9)}
		flexStyleInto(w, &style)
		if want := flexStyle(w); style != want {
			t.Errorf("kind %v: got %+v, want %+v", w.Kind, style, want)
		}
		if got := absolutelyPositioned(w); got != (style.Position == Absolute) {
			t.Errorf("kind %v: absolutelyPositioned = %v, position %v", w.Kind, got, style.Position)
		}
	}
}
