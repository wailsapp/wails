package gpudraw

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

func TestCompositionTargetsAreBoundedAndReused(t *testing.T) {
	b, err := New(1024, 768, 2, "")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	draw := func(box fluidui.Rect) {
		b.Compose(box, fluidui.Composition{Opacity: .5}, func() { b.Fill(box, 8, color.NRGBA{R: 255, A: 255}) })
	}
	draw(fluidui.Rect{X: 10, Y: 20, W: 100, H: 40})
	first := b.groups[0]
	if first.Bounds().Dx() > 256 || first.Bounds().Dy() > 128 {
		t.Fatalf("capture allocated full viewport: %v", first.Bounds())
	}
	draw(fluidui.Rect{X: 110, Y: 120, W: 100, H: 40})
	if b.groups[0] != first {
		t.Fatal("translation reallocated composition target")
	}
	if b.groupDepth != 0 || b.destination != b.target || b.origin.X != 0 || b.origin.Y != 0 {
		t.Fatal("composition state not restored")
	}
	if b.Stats().TextureUploads != 0 {
		t.Fatal("composition uploaded pixels")
	}
}

// TestAZoomDrawsAtAFewScales: zooming smoothly must not draw text at a new size every
// frame, which would fill the font caches; small and passing enlargements are not
// supersampled at all, and nothing is drawn finer than four times.
func TestAZoomDrawsAtAFewScales(t *testing.T) {
	b, err := New(256, 256, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	box := fluidui.Rect{W: 200, H: 120}
	factors := map[float64]bool{}
	for zoom := 1.0; zoom <= 6; zoom += .003 {
		k := b.supersample(box, fluidui.Composition{Opacity: 1, Transform: fluidui.Transform{ScaleX: zoom, ScaleY: zoom}})
		if k < 1 || k > 4 || zoom >= 1.12 && k < min(zoom, 4) {
			t.Fatalf("zoom %.3f draws at %v", zoom, k)
		}
		factors[k] = true
	}
	if len(factors) > 9 {
		t.Fatalf("a zoom from 1 to 6 drew at %d scales", len(factors))
	}
	if k := b.supersample(box, fluidui.Composition{Opacity: 1, Transform: fluidui.Transform{ScaleX: 1.05, ScaleY: 1.05}}); k != 1 {
		t.Fatalf("a hover's 1.05 is supersampled at %v", k)
	}
	if k := b.supersample(box, fluidui.Composition{Opacity: .5, Transform: fluidui.Transform{ScaleX: 2, ScaleY: 2}, Fade: fluidui.FadeEdges{Top: 4}}); k != 1 {
		t.Fatalf("a faded group is supersampled at %v", k)
	}
}

func TestRetainedFramesReleaseLargeCompositionTargets(t *testing.T) {
	b, err := New(1320, 900, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	frame := func(large, small bool) {
		b.BeginFrame()
		b.Clear(color.Black)
		box := fluidui.Rect{W: 60, H: 60}
		fill := func() { b.Fill(box, 0, color.NRGBA{R: 255, A: 255}) }
		if large {
			b.Opacity(.5, func() { b.Opacity(.5, fill) })
		}
		if small {
			b.Compose(box, fluidui.Composition{Opacity: .5}, fill)
		}
		b.EndFrame()
	}
	frame(true, true)
	outer, inner := b.groups[0], b.groups[1]
	outerBounds, innerBounds := outer.Bounds(), inner.Bounds()
	frame(true, true)
	if b.groups[0] != outer || b.groups[1] != inner {
		t.Fatal("a smaller sibling or a dry recording discarded an active group")
	}
	frame(false, true)
	if b.groups[0] != nil || b.groups[1] != nil || outer.SubImage(outerBounds) != nil || inner.SubImage(innerBounds) != nil {
		t.Fatal("the small sibling kept the full-window targets alive")
	}
	frame(false, true)
	small := b.groups[0]
	if small == nil || small.Bounds().Dx() != 64 {
		t.Fatal("small group did not recreate a bounded target")
	}
	frame(false, false)
	if b.groups[0] != small {
		t.Fatal("small target discarded between effects")
	}
	frame(true, false)
	if b.groups[0] == nil || b.groups[1] == nil {
		t.Fatal("nested groups did not return after eviction")
	}
	frame(false, false)
	if err := b.Resize(1600, 1000); err != nil {
		t.Fatal(err)
	}
}
