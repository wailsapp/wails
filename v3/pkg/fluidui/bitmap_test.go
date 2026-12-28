//go:build linux || darwin || windows

package fluidui

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"
)

type bitmapClipGPU struct {
	*recordingGPU
	bitmapClips [][]Rect
}

func (g *bitmapClipGPU) Bitmap(pixels *image.RGBA, source, destination Rect) {
	g.bitmapClips = append(g.bitmapClips, append([]Rect(nil), g.recordingGPU.clips...))
	g.recordingGPU.Bitmap(pixels, source, destination)
}

func TestDrawBitmapClippedKeepsFitAndAddsDestinationClip(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 40, 20))
	draw.Draw(source, source.Bounds(), image.NewUniform(color.RGBA{R: 255, A: 255}), image.Point{}, draw.Src)
	bitmap, err := NewBitmap(source)
	if err != nil {
		t.Fatal(err)
	}
	backend := &bitmapClipGPU{recordingGPU: &recordingGPU{width: 200, height: 100, scale: 1, opacity: 1}}
	r, err := newGPURenderer(200, 100, 1, NeutralLight(), backend)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	bounds := Rect{X: 10, Y: 10, W: 120, H: 60}
	clip := Rect{X: 45, Y: 10, W: 35, H: 60}
	if err = r.DrawBitmapClipped(bounds, clip, bitmap, ImageContain, 6); err != nil {
		t.Fatal(err)
	}
	if len(backend.bitmapClips) != 1 || len(backend.bitmapClips[0]) != 2 || backend.bitmapClips[0][0] != clip || backend.bitmapClips[0][1] != bounds {
		t.Fatalf("bitmap clips = %+v, want destination clip %+v inside image bounds %+v", backend.bitmapClips, clip, bounds)
	}
	if err = r.DrawBitmapClipped(bounds, Rect{X: 10, Y: 10, W: 0, H: 60}, bitmap, ImageContain, 6); err != nil {
		t.Fatal(err)
	}
	if len(backend.bitmapClips) != 1 {
		t.Fatal("empty clip painted a bitmap")
	}
	if err = r.DrawBitmapClipped(bounds, Rect{X: math.NaN(), Y: 10, W: 20, H: 20}, bitmap, ImageContain, 6); err == nil {
		t.Fatal("nonfinite clip accepted")
	}
}
