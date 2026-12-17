//go:build linux || darwin || windows

package fluidui

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"testing"
)

func TestBitmapSnapshotsSubimageWithNonzeroBounds(t *testing.T) {
	parent := image.NewRGBA(image.Rect(10, 20, 30, 30))
	source := parent.SubImage(image.Rect(14, 23, 18, 25)).(*image.RGBA)
	draw.Draw(source, image.Rect(14, 23, 18, 24), image.NewUniform(color.RGBA{255, 0, 0, 255}), image.Point{}, draw.Src)
	draw.Draw(source, image.Rect(14, 24, 18, 25), image.NewUniform(color.RGBA{0, 0, 255, 255}), image.Point{}, draw.Src)
	bitmap, err := NewBitmap(source)
	if err != nil {
		t.Fatal(err)
	}
	if width, height := bitmap.Size(); width != 4 || height != 2 {
		t.Fatalf("bitmap size = %dx%d, want 4x2", width, height)
	}
	// Reuse the caller's image before either native backend first sees the bitmap.
	draw.Draw(parent, parent.Bounds(), image.NewUniform(color.RGBA{0, 255, 0, 255}), image.Point{}, draw.Src)
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		if err := r.DrawBitmap(Rect{8, 8, 40, 20}, bitmap, ImageFill, 0); err != nil {
			t.Fatal(err)
		}
		wantOpacityPixel(t, r, 12, 10, color.RGBA{255, 0, 0, 255})
		wantOpacityPixel(t, r, 12, 25, color.RGBA{0, 0, 255, 255})
	})
}

func TestDecodeBitmapPNGPreservesAlpha(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 3, 1))
	source.SetNRGBA(0, 0, color.NRGBA{200, 50, 100, 128})
	source.SetNRGBA(1, 0, color.NRGBA{10, 20, 30, 255})
	source.SetNRGBA(2, 0, color.NRGBA{255, 0, 0, 0})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	bitmap, err := DecodeBitmap(&encoded)
	if err != nil {
		t.Fatal(err)
	}
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		// Odd magnification puts source pixel centres on destination pixel
		// centres, so these samples test decoded alpha without interpolation.
		if err := r.DrawBitmap(Rect{8, 8, 63, 21}, bitmap, ImageFill, 0); err != nil {
			t.Fatal(err)
		}
		wantOpacityPixel(t, r, 18, 18, color.RGBA{227, 152, 177, 255})
		wantOpacityPixel(t, r, 39, 18, color.RGBA{10, 20, 30, 255})
		wantOpacityPixel(t, r, 60, 18, color.RGBA{255, 255, 255, 255})
	})
}

func TestBitmapFitsRenderCenteredContent(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 60, 20))
	red, green, blue, white := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}, color.RGBA{0, 0, 255, 255}, color.RGBA{255, 255, 255, 255}
	for i, c := range []color.RGBA{red, green, blue} {
		draw.Draw(source, image.Rect(i*20, 0, (i+1)*20, 20), image.NewUniform(c), image.Point{}, draw.Src)
	}
	bitmap, err := NewBitmap(source)
	if err != nil {
		t.Fatal(err)
	}
	type sample struct {
		x, y int
		want color.RGBA
	}
	// A wide image fills a square, letterboxes, or crops its centre depending
	// on object-fit. Samples are deliberately inside colour bands, away from AA.
	for _, test := range []struct {
		name    string
		fit     ImageFit
		samples []sample
	}{
		{"fill", ImageFill, []sample{{12, 12, red}, {28, 28, green}, {44, 44, blue}}},
		{"contain", ImageContain, []sample{{12, 12, white}, {12, 28, red}, {28, 28, green}, {44, 28, blue}, {28, 44, white}}},
		{"cover", ImageCover, []sample{{12, 12, green}, {28, 28, green}, {44, 44, green}}},
		{"none", ImageNone, []sample{{28, 12, white}, {12, 20, red}, {28, 28, green}, {44, 36, blue}, {28, 44, white}}},
		{"scale-down", ImageScaleDown, []sample{{12, 12, white}, {12, 28, red}, {28, 28, green}, {44, 28, blue}, {28, 44, white}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			opacityBackends(t, func(t *testing.T, r *Renderer) {
				if err := r.DrawBitmap(Rect{8, 8, 40, 40}, bitmap, test.fit, 0); err != nil {
					t.Fatal(err)
				}
				for _, point := range test.samples {
					wantOpacityPixel(t, r, point.x, point.y, point.want)
				}
				wantOpacityPixel(t, r, 4, 28, white)
				wantOpacityPixel(t, r, 52, 28, white)
			})
		})
	}
}

func TestBitmapScaleDownDoesNotEnlargeSmallImages(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 20, 10))
	green := color.RGBA{0, 255, 0, 255}
	draw.Draw(source, source.Bounds(), image.NewUniform(green), image.Point{}, draw.Src)
	bitmap, err := NewBitmap(source)
	if err != nil {
		t.Fatal(err)
	}
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		if err := r.DrawBitmap(Rect{8, 8, 40, 40}, bitmap, ImageScaleDown, 0); err != nil {
			t.Fatal(err)
		}
		wantOpacityPixel(t, r, 28, 28, green)
		for _, p := range []image.Point{{12, 28}, {44, 28}, {28, 18}, {28, 38}} {
			wantOpacityPixel(t, r, p.X, p.Y, color.RGBA{255, 255, 255, 255})
		}
	})
}

func TestBitmapRoundedClipOpacityAndDrawState(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	draw.Draw(source, source.Bounds(), image.NewUniform(color.NRGBA{0, 0, 255, 128}), image.Point{}, draw.Src)
	bitmap, err := NewBitmap(source)
	if err != nil {
		t.Fatal(err)
	}
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		r.clip(Rect{0, 0, 32, 64}, 0, func() {
			r.WithOpacity(.5, func() {
				if err := r.DrawBitmap(Rect{8, 8, 40, 40}, bitmap, ImageFill, 20); err != nil {
					t.Fatal(err)
				}
			})
		})
		wantOpacityPixel(t, r, 25, 28, color.RGBA{191, 191, 255, 255})
		for _, p := range []image.Point{{9, 9}, {40, 28}, {4, 28}} {
			wantOpacityPixel(t, r, p.X, p.Y, color.RGBA{255, 255, 255, 255})
		}
		// Neither the source's image transform, rounded clip nor group opacity
		// may leak into subsequent image or primitive drawing.
		if err := r.DrawBitmap(Rect{64, 8, 24, 24}, bitmap, ImageFill, 0); err != nil {
			t.Fatal(err)
		}
		wantOpacityPixel(t, r, 76, 20, color.RGBA{127, 127, 255, 255})
		r.Fill(Rect{100, 8, 24, 24}, 0, color.NRGBA{255, 0, 0, 255})
		wantOpacityPixel(t, r, 112, 20, color.RGBA{255, 0, 0, 255})
	})
}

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
