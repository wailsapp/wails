package ui

import (
	"errors"
	"testing"
)

func TestLinuxLayoutUsesOneResizeSnapshot(t *testing.T) {
	for _, size := range [][2]int{{800, 480}, {480, 480}, {640, 600}, {640, 360}} {
		calls := 0
		w, h, err := layoutWindowSize("linux", 640, 480, func() (int, int, error) {
			calls++
			return size[0], size[1], nil
		})
		if err != nil || calls != 0 {
			t.Fatalf("second native size query: calls=%d err=%v", calls, err)
		}
		c := context{screenWidth: 640, screenHeight: 480, offscreenWidth: float64(w), offscreenHeight: float64(h)}
		scale, x, y := c.letterboxScaleAndOffsets()
		if scale != 1 || x != 0 || y != 0 {
			t.Fatalf("resize %v moved the origin: scale=%g offset=(%g,%g)", size, scale, x, y)
		}
		// Show that the same interleaving through the old second query causes
		// an offset even for horizontal-only or vertical-only resizing.
		c.offscreenWidth, c.offscreenHeight = float64(size[0]), float64(size[1])
		_, x, y = c.letterboxScaleAndOffsets()
		if x == 0 && y == 0 {
			t.Fatalf("fixture %v does not reproduce the old offset", size)
		}
	}
}

func TestOtherPlatformsRetainWindowCoordinateUnits(t *testing.T) {
	for _, goos := range []string{"darwin", "windows"} {
		w, h, err := layoutWindowSize(goos, 1280, 960, func() (int, int, error) { return 640, 480, nil })
		if err != nil || w != 640 || h != 480 {
			t.Fatalf("%s lost window units: %d,%d %v", goos, w, h, err)
		}
		want := errors.New("window query failed")
		_, _, err = layoutWindowSize(goos, 1280, 960, func() (int, int, error) { return 0, 0, want })
		if !errors.Is(err, want) {
			t.Fatalf("%s hid window query error: %v", goos, err)
		}
	}
}
