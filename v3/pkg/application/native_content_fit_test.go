package application

import "testing"

func TestFittedSizeKeepsTheFrameInsideTheWorkArea(t *testing.T) {
	area := Rect{Width: 1024, Height: 668}
	for _, test := range []struct {
		name                                   string
		width, height, frameWidth, frameHeight int
		wantWidth, wantHeight                  int
	}{
		{"fits", 800, 600, 800, 632, 800, 600},
		{"wider than the screen", 1440, 600, 1440, 632, 1024, 600},
		{"taller, with its title bar", 800, 660, 800, 692, 800, 636},
		{"both", 1440, 900, 1440, 932, 1024, 636},
		{"limited by GDK to the area, with a frame on top", 1024, 668, 1034, 702, 1014, 634},
	} {
		width, height := fittedSize(test.width, test.height, test.frameWidth, test.frameHeight, area)
		if width != test.wantWidth || height != test.wantHeight {
			t.Errorf("%s: %dx%d, want %dx%d", test.name, width, height, test.wantWidth, test.wantHeight)
		}
	}
	if width, height := fittedSize(1440, 900, 1440, 900, Rect{}); width != 1440 || height != 900 {
		t.Errorf("no work area known: %dx%d", width, height)
	}
}
