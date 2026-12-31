package gpudraw

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestAFadedGroupIsNoLargerThanItsClip(t *testing.T) {
	b, err := New(1024, 768, 2, "")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	fade := func() {
		b.Opacity(.5, func() { b.Fill(fluidui.Rect{X: 10, Y: 20, W: 900, H: 700}, 0, color.NRGBA{R: 255, A: 255}) })
	}
	b.Clip(fluidui.Rect{X: 10, Y: 20, W: 100, H: 40}, 0, fade)
	if size := b.groups[0].Bounds(); size.Dx() > 256 || size.Dy() > 128 {
		t.Fatalf("a 200x80 clip took a group of %v", size)
	}
	// What is clipped away is still drawn, for a scroll to reveal.
	called := false
	b.Clip(fluidui.Rect{X: 10, Y: 20, W: 10, H: 10}, 0, func() {
		b.Clip(fluidui.Rect{X: 500, Y: 500, W: 10, H: 10}, 0, func() { b.Opacity(.5, func() { called = true }) })
	})
	if !called {
		t.Fatal("a group that does not show was not drawn")
	}
}

func TestTrimGivesUpTargetsAndTheNextFrameMakesThem(t *testing.T) {
	b, err := New(256, 256, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	draw := func() { b.Opacity(.5, func() { b.Fill(fluidui.Rect{W: 50, H: 50}, 0, color.NRGBA{A: 255}) }) }
	draw()
	b.Opacity(.5, func() {
		b.Trim()
		if len(b.groups) == 0 {
			t.Fatal("trimmed the group being drawn")
		}
	})
	b.Trim()
	if len(b.groups) != 0 || b.glass != nil || b.frames.scratch != nil {
		t.Fatal("kept targets at rest")
	}
	draw()
	if len(b.groups) != 1 {
		t.Fatalf("%d groups after drawing again", len(b.groups))
	}
}
