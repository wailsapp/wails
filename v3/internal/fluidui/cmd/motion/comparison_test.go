package main

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestComparisonCaptureRequiresPausedSoftwareCapture(t *testing.T) {
	for _, c := range []struct {
		software, paused, exercise bool
		capture                    string
	}{
		{false, true, false, "frame.png"},
		{true, false, false, "frame.png"},
		{true, true, true, "frame.png"},
		{true, true, false, ""},
	} {
		if err := validateComparisonCapture(c.software, c.paused, c.exercise, c.capture); err == nil {
			t.Fatalf("invalid comparison state accepted: %+v", c)
		}
	}
	if err := validateComparisonCapture(true, true, false, "frame.png"); err != nil {
		t.Fatal(err)
	}
}

func TestComparisonCaptureKeepsInitialClockAndViewport(t *testing.T) {
	demo, err := gallery.NewMotionDemo(fluidui.NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	if err := demo.SetShape("wails"); err != nil {
		t.Fatal(err)
	}
	demo.Seek(2)
	demo.SetPlaying(false)
	demo.Advance(0)
	game := &motionGame{Stage: &stage.Stage{UI: demo.UI, Renderer: &fluidui.Renderer{}, Width: 1360, Height: 880}, demo: demo, start: time.Now().Add(-time.Hour)}
	// This unit test exercises clocks and layout without initialising a device.
	game.device.Verified = true
	game.configureComparisonCapture(1360, 880)
	for i := 0; i < 3; i++ {
		// A comparison ignores native sizing, startup time, and physical input.
		width, height := game.Layout(420, 800)
		if width != 1360 || height != 880 {
			t.Fatalf("comparison viewport changed: %dx%d", width, height)
		}
		demo.UI.AnimationTime = 100
		if err := game.Update(); err != nil {
			t.Fatal(err)
		}
		if demo.Field.Time != 2 || demo.Playing || demo.UI.AnimationTime != 0 {
			t.Fatalf("comparison state drifted: time=%g playing=%v animation=%g", demo.Field.Time, demo.Playing, demo.UI.AnimationTime)
		}
	}
}
