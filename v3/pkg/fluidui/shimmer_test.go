package fluidui

import (
	"testing"
	"time"
)

func TestShimmerSweepsAcrossTheLine(t *testing.T) {
	// Early in a sweep the start of the line is lit and its end is dim; late
	// in the sweep it is the other way round. Nothing ever vanishes.
	if early, late := shimmerOpacity(0, .2), shimmerOpacity(0, .8); early <= late {
		t.Fatalf("start of line: early %.2f, late %.2f", early, late)
	}
	if early, late := shimmerOpacity(1, .2), shimmerOpacity(1, .8); early >= late {
		t.Fatalf("end of line: early %.2f, late %.2f", early, late)
	}
	for x := 0.; x <= 1; x += .1 {
		for p := 0.; p <= 1; p += .05 {
			if o := shimmerOpacity(x, p); o < .45 || o > 1 {
				t.Fatalf("opacity %.2f at x=%.1f phase=%.2f", o, x, p)
			}
		}
	}
	// The highlight is off the line at both ends of a sweep, so it restarts without a jump.
	if a, b := shimmerOpacity(0, 0), shimmerOpacity(1, 1); a > .5 || b > .5 {
		t.Fatalf("the sweep starts at %.2f and ends at %.2f; want both near the base", a, b)
	}
}

func TestShimmerAsksForFramesOnlyWhileOnAndMotionIsAllowed(t *testing.T) {
	ui := NewUI()
	text := idNewText("status", "Thinking…", TextProps{}).Shimmer(true)
	if err := ui.AddTree(text.WithBounds(Rect{W: 120, H: 20})); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 200, H: 100}); err != nil {
		t.Fatal(err)
	}
	if !ui.HasPendingTimers() || !ui.Update(time.Second) {
		t.Fatal("a shimmer asked for no frames")
	}
	if ui.textEffect(text.Widget) == nil {
		t.Fatal("a shimmering text has no text effect")
	}
	ui.ReducedMotion = true
	ui.Update(1100 * time.Millisecond)
	if ui.HasPendingTimers() || ui.textEffect(text.Widget) != nil {
		t.Fatal("with reduced motion the text should be plain and still")
	}
	ui.ReducedMotion = false
	ui.Update(1200 * time.Millisecond)
	text.Widget.setShimmer(false)
	if ui.HasPendingTimers() || ui.Update(2*time.Second) || ui.textEffect(text.Widget) != nil {
		t.Fatal("a shimmer that stopped still asks for frames")
	}
	text.Widget.setShimmer(true)
	if !ui.HasPendingTimers() {
		t.Fatal("turning the shimmer back on did not ask for frames")
	}
}
