package fluidui

import (
	"reflect"
	"testing"
)

type evalModalTextSource struct {
	read func() AccessibilityTextSnapshot
}

func (s evalModalTextSource) AccessibilityText() AccessibilityTextSnapshot              { return s.read() }
func (s evalModalTextSource) PerformAccessibilityTextRequest(AccessibilityRequest) bool { return false }

func TestAccessibilityEvalProjectedModalCallbackFreshness(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 500, H: 300}
	lower := &Widget{ID: "lower", Kind: DialogKind, Open: true, Bounds: Rect{10, 20, 200, 100}}
	target := &Widget{ID: "target", Parent: lower.ID, Kind: ButtonKind, Text: "Target", Bounds: Rect{5, 6, 80, 24}}
	var trace []string
	armed, modalReads := false, 0
	var source *Widget
	source = &Widget{ID: "source", Parent: lower.ID, Kind: TextKind, Bounds: Rect{5, 2, 80, 4}, Accessibility: &AccessibilityOptions{TextSource: evalModalTextSource{read: func() AccessibilityTextSnapshot {
		trace = append(trace, "text")
		armed = true
		target.Inert = false
		// Prevent later source edit checks from querying the modal again.
		source.Inert = true
		return AccessibilityTextSnapshot{Value: "reset", ReadOnly: true}
	}}}}
	upper := &Widget{ID: "upper", Kind: DialogKind, Open: true, Bounds: Rect{250, 20, 200, 100}, Transform: &Transform{RotationY: .2, Perspective: 400}}
	for _, w := range []*Widget{lower, source, target, upper} {
		addWidget(t, app, w)
	}
	app.overlays = []string{lower.ID, upper.ID}
	// The projected upper modal is empty, so topModal must fall through to
	// lower. Its first projection query makes the target inert. A later query
	// releases it, making an unintended extra query observable in Actions.
	upper.PresentationBounds = func() Rect {
		trace = append(trace, "upper-bounds")
		if armed {
			modalReads++
			target.Inert = modalReads <= 2
		}
		return Rect{}
	}
	trace = nil
	tree := app.AccessibilityTree()
	var got AccessibilityNode
	for _, n := range tree {
		if n.WidgetID == target.ID {
			got = n
			break
		}
	}
	want := AccessibilityNode{ID: target.accessibilityID, Parent: lower.accessibilityID, WidgetID: target.ID, Role: AccessibilityButton, Name: "Target", Bounds: Rect{16, 27, 80, 24}, VisibleBounds: Rect{16, 27, 80, 24}}
	// Preserve the unoptimised snapshot's callback count and order as well
	// as its target node: 26 reads before TextSource, then four afterwards.
	wantTrace := make([]string, 26, 31)
	for i := range wantTrace {
		wantTrace[i] = "upper-bounds"
	}
	wantTrace = append(wantTrace, "text", "upper-bounds", "upper-bounds", "upper-bounds", "upper-bounds")
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(trace, wantTrace) {
		t.Fatalf("modal callback freshness: got=%+v want=%+v trace=%v wantTrace=%v", got, want, trace, wantTrace)
	}
}
