//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"image/color"
	"testing"
)

// svgFrame draws an SVG as it is at seconds into a transparent picture.
func svgFrame(t *testing.T, bitmap *Bitmap, width, height int, seconds float64, theme Theme) *Renderer {
	t.Helper()
	r, err := NewRenderer(width, height, 1, theme)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	if err := bitmap.svg.paint(r, Rect{W: float64(width), H: float64(height)}, seconds, false, svgInkFor(r)); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestTheWailsLogoPlaysItsTimeline(t *testing.T) {
	bitmap := wailsLogoSVG(t)
	theme := NeutralDark()
	letters := Rect{X: 380, Y: 60, W: 300, H: 60}
	mark := Rect{X: 40, Y: 40, W: 240, H: 100}
	at := func(seconds float64) *Renderer { return svgFrame(t, bitmap, 700, 170, seconds, theme) }
	if got := shown(at(0), Rect{W: 700, H: 170}); got > .001 {
		t.Fatalf("at the start %.3f is drawn, want nothing", got)
	}
	traced := at(1.3)
	if got := shown(traced, letters); got < .02 || got > .25 {
		t.Fatalf("traced, the letters are %.3f drawn: want outlines, not fills", got)
	}
	done := at(4)
	if got := shown(done, letters); got < .3 {
		t.Fatalf("finished, the letters are %.3f drawn", got)
	}
	if got := shown(done, mark); got < .2 {
		t.Fatalf("finished, the mark is %.3f drawn", got)
	}
	// Halfway through the scan, the left is filled and the right is still outlined.
	scanning := at(2.1)
	if left, right := shown(scanning, Rect{X: 380, Y: 60, W: 60, H: 60}), shown(scanning, Rect{X: 620, Y: 60, W: 60, H: 60}); left < right+.1 {
		t.Fatalf("mid-scan the left letters are %.3f drawn and the right %.3f", left, right)
	}
	// currentColor is the theme's foreground.
	img := done.Image()
	fg := color.NRGBAModel.Convert(theme.Foreground).(color.NRGBA)
	found := false
	for x := 380; x < 680 && !found; x++ {
		c := img.RGBAAt(x, 90)
		found = c.A == 255 && absDiff(c.R, fg.R) < 8 && absDiff(c.G, fg.G) < 8 && absDiff(c.B, fg.B) < 8
	}
	if !found {
		t.Fatalf("no letter is drawn in the foreground %v", fg)
	}
}

func absDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func TestTheWailsLogoWithMotionReducedIsFinished(t *testing.T) {
	bitmap := wailsLogoSVG(t)
	theme := NeutralDark()
	r, err := NewRenderer(700, 170, 1, theme)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	// Reduced, nothing moves: whatever the time, it is the finished logo.
	if err := bitmap.svg.paint(r, Rect{W: 700, H: 170}, 0, true, svgInkFor(r)); err != nil {
		t.Fatal(err)
	}
	if got := shown(r, Rect{X: 380, Y: 60, W: 300, H: 60}); got < .3 {
		t.Fatalf("the letters are %.3f drawn", got)
	}
	if got := shown(r, Rect{X: 40, Y: 40, W: 240, H: 100}); got < .2 {
		t.Fatalf("the mark is %.3f drawn", got)
	}
}
