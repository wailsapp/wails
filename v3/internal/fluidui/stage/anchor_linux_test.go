package stage

import (
	"testing"
	"time"
)

func TestLayoutBacksOffAfterMissingX11Window(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	t.Setenv("DISPLAY", "invalid-display")
	g.Layout(320, 240)
	if g.windowAnchored || g.retryAnchorAt.IsZero() {
		t.Fatal("failed anchor should schedule a retry")
	}
	// With no DISPLAY the policy returns success immediately. Only an
	// expired retry should reach it, even if the size has changed.
	t.Setenv("DISPLAY", "")
	g.retryAnchorAt = time.Now().Add(time.Minute)
	g.Layout(340, 260)
	if g.windowAnchored || g.Width != 340 || g.Height != 260 {
		t.Fatal("a pending retry must skip the anchor but allow resizing")
	}
	g.retryAnchorAt = time.Now().Add(-time.Second)
	g.Layout(340, 260)
	if !g.windowAnchored {
		t.Fatal("did not retry the anchor")
	}
}

func TestNonX11HostSkipsAnchor(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	t.Setenv("DISPLAY", "invalid-display")
	g.SkipX11Anchor()
	g.Layout(320, 240)
	if !g.retryAnchorAt.IsZero() {
		t.Fatal("non-X11 window attempted an X11 anchor")
	}
}
