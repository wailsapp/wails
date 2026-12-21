package gpudraw

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

func inkBackend(t *testing.T, scale float64) *Backend {
	t.Helper()
	b, err := New(400, 300, scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b
}

// contains reports whether outer holds inner, allowing for a pixel of antialiasing fringe.
func contains(outer, inner fluidui.Rect, slack float64) bool {
	return inner.X >= outer.X-slack && inner.Y >= outer.Y-slack &&
		inner.X+inner.W <= outer.X+outer.W+slack && inner.Y+inner.H <= outer.Y+outer.H+slack
}

func TestInkIsTheUnionOfWhatWasDrawnAndNests(t *testing.T) {
	b := inkBackend(t, 2)
	red := color.NRGBA{R: 255, A: 255}
	a, c := fluidui.Rect{X: 10, Y: 10, W: 20, H: 10}, fluidui.Rect{X: 100, Y: 60, W: 30, H: 40}
	b.Fill(fluidui.Rect{X: 1, Y: 1, W: 5, H: 5}, 0, red) // (before any measure: nobody's)
	b.InkBegin()
	b.Fill(a, 0, red)
	b.InkBegin()
	b.Fill(c, 0, red)
	inner := b.InkEnd()
	outer := b.InkEnd()
	if !contains(c.Inset(-1), inner, 0) || !contains(inner, c, 0) {
		t.Fatalf("inner ink %v for %v", inner, c)
	}
	union := fluidui.Rect{X: 10, Y: 10, W: 120, H: 90}
	if !contains(union.Inset(-1), outer, 0) || !contains(outer, union, 0) {
		t.Fatalf("the outer measure should hold what the inner one drew: %v want %v", outer, union)
	}
	b.InkBegin()
	if got := b.InkEnd(); got.W != 0 || got.H != 0 {
		t.Fatalf("a measure of nothing: %v", got)
	}
	if got := b.InkEnd(); got != (fluidui.Rect{}) {
		t.Fatalf("an unmatched InkEnd: %v", got)
	}
}

func TestInkStaysWithinTheClips(t *testing.T) {
	b := inkBackend(t, 1)
	clip := fluidui.Rect{X: 50, Y: 50, W: 40, H: 30}
	b.InkBegin()
	b.Clip(clip, 0, func() {
		b.Fill(fluidui.Rect{X: 0, Y: 0, W: 400, H: 300}, 0, color.NRGBA{A: 255})
		b.Clip(fluidui.Rect{X: 60, Y: 0, W: 400, H: 60}, 0, func() {
			b.Fill(fluidui.Rect{X: 0, Y: 0, W: 400, H: 300}, 0, color.NRGBA{A: 255})
		})
	})
	got := b.InkEnd()
	if !contains(clip, got, 0) || !contains(got, clip, 0) {
		t.Fatalf("ink %v, want the clip %v", got, clip)
	}
	// a draw wholly outside its clip leaves none
	b.InkBegin()
	b.Clip(clip, 0, func() { b.Fill(fluidui.Rect{X: 200, Y: 200, W: 10, H: 10}, 0, color.NRGBA{A: 255}) })
	if got := b.InkEnd(); got.W != 0 {
		t.Fatalf("a clipped-away draw left ink %v", got)
	}
}

func TestLimitKeepsPortalsInside(t *testing.T) {
	b := inkBackend(t, 1)
	region := fluidui.Rect{X: 20, Y: 20, W: 100, H: 80}
	b.InkBegin()
	b.Limit(region, func() {
		b.Clip(fluidui.Rect{X: 30, Y: 30, W: 10, H: 10}, 0, func() {
			b.Portal(func() { b.Fill(fluidui.Rect{X: 0, Y: 0, W: 400, H: 300}, 0, color.NRGBA{A: 255}) })
		})
	})
	got := b.InkEnd()
	if !contains(region, got, 0) || !contains(got, region, 0) {
		t.Fatalf("a portal inside Limit drew %v, want it held to %v", got, region)
	}
	// outside Limit a portal still escapes
	b.InkBegin()
	b.Clip(fluidui.Rect{X: 30, Y: 30, W: 10, H: 10}, 0, func() {
		b.Portal(func() { b.Fill(fluidui.Rect{X: 0, Y: 0, W: 400, H: 300}, 0, color.NRGBA{A: 255}) })
	})
	if got := b.InkEnd(); got.W < 400 {
		t.Fatalf("a portal outside Limit was held: %v", got)
	}
}

func TestGlassReadsTheTarget(t *testing.T) {
	b := inkBackend(t, 1)
	if b.ReadsTarget() {
		t.Fatal("a fresh backend reads its target")
	}
	b.Fill(fluidui.Rect{W: 10, H: 10}, 0, color.NRGBA{A: 255})
	if b.ReadsTarget() {
		t.Fatal("a fill read the target")
	}
	b.DrawLiquidGlass(fluidui.Rect{X: 50, Y: 50, W: 100, H: 60}, fluidui.GlassOptions{Radius: 12})
	if !b.ReadsTarget() {
		t.Fatal("glass blurs what is behind it: it reads the target")
	}
	b.Clear(color.NRGBA{A: 255})
	if b.ReadsTarget() {
		t.Fatal("Clear did not start a new frame")
	}
}

// An opacity group draws back only where what it holds drew: its ink is that, however
// deep the groups nest, and not the whole target the group was composed on.
func TestOpacityGroupInkIsWhatItHolds(t *testing.T) {
	b := inkBackend(t, 2)
	small := fluidui.Rect{X: 40, Y: 30, W: 12, H: 8}
	b.InkBegin()
	b.Opacity(.5, func() {
		b.Opacity(.5, func() {
			b.Fill(small, 0, color.NRGBA{R: 255, A: 255})
		})
	})
	got := b.InkEnd()
	if !contains(small.Inset(-1), got, 0) || !contains(got, small, 0) {
		t.Fatalf("nested opacity groups' ink %v, want about %v", got, small)
	}
}
