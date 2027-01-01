//go:build linux && !android && !server

package application

import "testing"

func TestClipToWorkArea(t *testing.T) {
	monitor := Rect{Width: 1920, Height: 1080}
	second := Rect{X: 1920, Width: 1920, Height: 1080}
	for _, test := range []struct {
		name          string
		monitor, area Rect
		scale         float64
		want          Rect
	}{
		{"bottom panel", monitor, Rect{Width: 1920, Height: 1032}, 1, Rect{Width: 1920, Height: 1032}},
		{"bottom panel at 2x", monitor, Rect{Width: 3840, Height: 2064}, 2, Rect{Width: 1920, Height: 1032}},
		{"top panel at 1.5x", monitor, Rect{Y: 72, Width: 2880, Height: 1548}, 1.5, Rect{Y: 48, Width: 1920, Height: 1032}},
		{"desktop of two monitors", second, Rect{Width: 3840, Height: 1032}, 1, Rect{X: 1920, Width: 1920, Height: 1032}},
		{"no overlap", second, Rect{Width: 1920, Height: 1032}, 1, second},
		{"unknown scale", monitor, Rect{Width: 1920, Height: 1032}, 0, Rect{Width: 1920, Height: 1032}},
	} {
		if got := clipToWorkArea(test.monitor, test.area, test.scale); got != test.want {
			t.Errorf("%s: got %+v, want %+v", test.name, got, test.want)
		}
	}
}

func TestXwaylandScale(t *testing.T) {
	screens := []*Screen{{Size: Size{Width: 1920}}, {X: 1920, Size: Size{Width: 1280}}}
	if got := xwaylandScale(6400, screens); got != 2 {
		t.Errorf("got %v, want 2", got)
	}
	leftOfOrigin := []*Screen{{X: -1920, Size: Size{Width: 1920}}, {Size: Size{Width: 1920}}}
	if got := xwaylandScale(1920, leftOfOrigin); got != 1 {
		t.Errorf("monitor left of the origin: got %v, want 1", got)
	}
	if got := xwaylandScale(1920, nil); got != 1 {
		t.Errorf("no screens: got %v, want 1", got)
	}
}

func TestClampSpan(t *testing.T) {
	for _, test := range []struct{ position, size, start, length, want int }{
		{500, 300, 0, 1032, 500},
		{-20, 300, 0, 1032, 0},
		{900, 300, 0, 1032, 732},
		{530, 1060, 0, 1032, 0},
		{-14, 1060, 48, 1032, 48},
	} {
		if got := clampSpan(test.position, test.size, test.start, test.length); got != test.want {
			t.Errorf("%+v: got %d", test, got)
		}
	}
}
