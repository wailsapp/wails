package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"testing"
)

func TestMotionLanesContainPlaybackAndScrubbing(t *testing.T) {
	for _, width := range []float64{980, 1360, 1920} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a, err := newApp()
			if err != nil {
				t.Fatal(err)
			}
			if err := a.ui.Layout(fluidui.Rect{W: width, H: 900}); err != nil {
				t.Fatal(err)
			}
			check := func() {
				t.Helper()
				for i, id := range a.timeline.barIDs {
					laneID := "timeline-lane-" + string(rune('a'+i))
					assertMotionLane(t, a, laneID, id)
				}
				for i, id := range a.builder.barIDs {
					assertMotionLane(t, a, fmt.Sprintf("lab-lane-%d", i), id)
				}
			}
			for _, at := range []float64{0, .01, .35, .7, 1, 1.6} {
				a.timeline.seek(at)
				a.builder.timeline.Seek(at)
				check()
			}
			a.timeline.seek(a.timeline.timeline.Duration())
			a.timeline.reverse()
			for i := 0; i < 110; i++ {
				a.timeline.timeline.Advance(1.0 / 60)
				check()
			}
			if a.timeline.timeline.Now() != 0 {
				t.Fatal("reverse did not reach zero")
			}
			a.timeline.pause()
			check()
			a.timeline.restart()
			check()
			// The sample containers must never intercept wheel scrolling by having
			// a scroll range of their own, even after large programmatic offsets.
			for _, id := range []string{"timeline-lane-a", "timeline-lane-b", "timeline-lane-c", "lab-lane-0", "lab-lane-1", "lab-lane-2", "lab-lane-3", "css-preview-viewport"} {
				if err := a.ui.ScrollTo(id, 10000, 10000); err != nil {
					t.Fatal(err)
				}
				w, _ := a.ui.Lookup(id)
				if w.Kind != fluidui.ScrollAreaKind || w.ScrollX != 0 || w.ScrollY != 0 {
					t.Errorf("%s is not a zero-range clipped viewport: %+v", id, w.Bounds)
				}
			}
		})
	}
}

func assertMotionLane(t *testing.T, a *app, laneID, id string) {
	t.Helper()
	lane, ok := a.ui.Bounds(laneID)
	if !ok {
		t.Fatalf("missing clipping lane %s", laneID)
	}
	b, _ := a.ui.Bounds(id)
	w, _ := a.ui.Lookup(id)
	dx := 0.
	if w.Transform != nil {
		dx = w.Transform.X
	}
	if b.X < lane.X-1e-6 || b.X+b.W > lane.X+lane.W+1e-6 || b.Y < lane.Y-1e-6 || b.Y+b.H > lane.Y+lane.H+1e-6 {
		t.Errorf("%s shifted by %.2f escapes %s: bar=%+v lane=%+v", id, dx, laneID, b, lane)
	}
	if math.IsNaN(dx) {
		t.Fatal("invalid transform")
	}
}
