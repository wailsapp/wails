//go:build darwin && !ios

package wailsui

import (
	"testing"

	"github.com/ebitengine/purego/objc"
)

// A pinch reaches only what the window's own view handles, and this view is not the one
// Ebitengine makes for itself.
func TestTheContentViewTakesAPinch(t *testing.T) {
	if err := registerContentView(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"scrollWheel:", "magnifyWithEvent:"} {
		if !objc.Send[bool](objc.ID(contentClass), sel("instancesRespondToSelector:"), sel(name)) {
			t.Errorf("the content view does not handle %s", name)
		}
	}
}

func TestCommandKeyUpMonitorInstallAndRemove(t *testing.T) {
	s := &surface{}
	s.installCommandKeyUpMonitor()
	if s.keyUpMonitor == 0 {
		t.Fatal("expected local NSEvent monitor to be installed")
	}
	first := s.keyUpMonitor
	// Installing again must be idempotent.
	s.installCommandKeyUpMonitor()
	if s.keyUpMonitor != first {
		t.Fatal("installCommandKeyUpMonitor replaced an existing monitor")
	}
	objc.Send[struct{}](objc.ID(objc.GetClass("NSEvent")), sel("removeMonitor:"), s.keyUpMonitor)
	s.keyUpMonitor = 0
}

func TestTheContentViewHandlesFileDraggingSelectors(t *testing.T) {
	if err := registerContentView(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"draggingEntered:", "draggingUpdated:", "draggingExited:", "performDragOperation:"} {
		if !objc.Send[bool](objc.ID(contentClass), sel("instancesRespondToSelector:"), sel(name)) {
			t.Errorf("the content view does not handle %s", name)
		}
	}
	if op := dragEntered(0, 0, 0); op != 1 {
		t.Errorf("dragEntered returned %d, want 1 (NSDragOperationCopy)", op)
	}
	// dragExited with unregistered view must be a safe no-op.
	dragExited(0, 0, 0)
}
