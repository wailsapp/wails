package fluidui

import (
	"reflect"
	"testing"
)

func TestAccessibilityEvalExternalPresenceAnchorCallbackFreshness(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 500, H: 300}
	anchor := &Widget{ID: "anchor", Kind: ButtonKind, Bounds: Rect{180, 20, 40, 20}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	popup := &Widget{ID: "popup", Kind: PopoverKind, Open: true, Bounds: Rect{100, 60, 200, 100}, Presence: &Transition{Duration: 1}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	target := &Widget{ID: "target", Parent: popup.ID, Kind: ButtonKind, Text: "Target", Bounds: Rect{0, 0, 200, 100}}
	for _, w := range []*Widget{anchor, popup, target} {
		addWidget(t, app, w)
	}
	popup.returnFocus = anchor.ID
	popup.effects = &widgetEffects{presence: tween{initialized: true, value: .5}}
	app.overlays = []string{popup.ID}
	var trace []string
	// An entering popover reads its external anchor while computing presence
	// offsets and scale origins. Later reads make the target inert, so
	// skipping those reads changes both callbacks and advertised actions.
	anchor.PresentationBounds = func() Rect {
		trace = append(trace, "anchor-bounds")
		target.Inert = len(trace) >= 6
		return anchor.Bounds
	}
	tree := app.AccessibilityTree()
	var got AccessibilityNode
	for _, n := range tree {
		if n.WidgetID == target.ID {
			got = n
			break
		}
	}
	want := AccessibilityNode{ID: target.accessibilityID, WidgetID: target.ID, Role: AccessibilityButton, Name: "Target", Bounds: Rect{102.5, 57, 195, 97.5}, VisibleBounds: Rect{102.5, 57, 195, 97.5}}
	wantTrace := []string{"anchor-bounds", "anchor-bounds", "anchor-bounds", "anchor-bounds", "anchor-bounds", "anchor-bounds", "anchor-bounds", "anchor-bounds"}
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(trace, wantTrace) {
		t.Fatalf("presence anchor callback freshness: got=%+v want=%+v trace=%v wantTrace=%v", got, want, trace, wantTrace)
	}
}
