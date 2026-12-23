package textinput

import (
	"image"
	"math"
	"testing"
)

func TestBrowserVisibleRegion(t *testing.T) {
	canvas := browserCanvas{Width: 750, Height: 338, Pixels: image.Pt(2250, 1014)}
	cases := []struct {
		name   string
		view   browserViewport
		canvas browserCanvas
		want   image.Rectangle
		known  bool
	}{
		{"no keyboard", browserViewport{Width: 750, Height: 338, Scale: 1}, canvas, image.Rect(0, 0, 2250, 1014), true},
		{"landscape keyboard", browserViewport{Width: 750, Height: 34, Scale: 1}, canvas, image.Rect(0, 0, 2250, 102), true},
		{"browser already panned", browserViewport{Top: 15, Width: 750, Height: 34, Scale: 1}, browserCanvas{Top: -15, Width: 750, Height: 338, Pixels: image.Pt(2250, 1014)}, image.Rect(0, 90, 2250, 192), true},
		{"nonzero canvas and backing ratio", browserViewport{Left: 15, Top: 25, Width: 40, Height: 30, Scale: 1}, browserCanvas{Left: 10, Top: 20, Width: 100, Height: 80, Pixels: image.Pt(200, 240)}, image.Rect(10, 15, 90, 105), true},
		{"fractional visible edges", browserViewport{Left: 0.2, Top: 0.2, Width: 10.2, Height: 10.2, Scale: 1}, canvas, image.Rect(1, 1, 31, 31), true},
		{"subpixel sliver", browserViewport{Left: 0.2, Top: 0.2, Width: 0.05, Height: 0.05, Scale: 1}, canvas, image.Rectangle{}, false},
		{"pinch zoom", browserViewport{Width: 500, Height: 200, Scale: 1.5}, canvas, image.Rectangle{}, false},
		{"inactive", browserViewport{}, canvas, image.Rectangle{}, false},
		{"detached canvas", browserViewport{Width: 750, Height: 338, Scale: 1}, browserCanvas{}, image.Rectangle{}, false},
		{"no intersection", browserViewport{Left: 800, Width: 100, Height: 100, Scale: 1}, canvas, image.Rectangle{}, false},
		{"nonfinite", browserViewport{Width: 750, Height: math.NaN(), Scale: 1}, canvas, image.Rectangle{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, known := browserVisibleRegion(c.view, c.canvas)
			if known != c.known || got != c.want {
				t.Fatalf("region=%v known=%v; want %v %v", got, known, c.want, c.known)
			}
		})
	}
}
