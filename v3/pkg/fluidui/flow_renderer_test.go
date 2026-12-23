package fluidui

import (
	"image/color"
	"math"
	"testing"
)

func TestRendererStrokeAndClipPrimitives(t *testing.T) {
	r, gpu := gpuRoutingRenderer(t, 200, 100, 1, NeutralDark())
	r.Stroke([][2]float64{{0, 0}, {50, 20}, {80, 10}}, 2, color.NRGBA{R: 255, A: 255})
	if gpu.lines != 1 {
		t.Fatalf("stroke calls = %d", gpu.lines)
	}
	r.Stroke([][2]float64{{0, 0}, {math.NaN(), 20}}, 2, color.NRGBA{A: 255})
	r.Stroke([][2]float64{{0, 0}, {10, 10}}, 0, color.NRGBA{A: 255})
	r.Stroke(nil, 2, color.NRGBA{A: 255})
	if gpu.lines != 1 {
		t.Fatalf("invalid strokes painted: %d", gpu.lines)
	}
	called := false
	r.Clip(Rect{X: 1, Y: 2, W: 30, H: 20}, 4, func() { called = true })
	if !called || len(gpu.clips) != 0 {
		t.Fatalf("clip callback=%v stack=%d", called, len(gpu.clips))
	}
	called = false
	r.Clip(Rect{X: 1, Y: 2, W: 0, H: 20}, 4, func() { called = true })
	if called {
		t.Fatal("invalid clip callback ran")
	}
}
