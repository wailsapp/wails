package gputarget

import (
	"image"
	"testing"
)

func TestTargetCapacityIsBoundedAndAmortizesResize(t *testing.T) {
	for _, tc := range []struct{ size, previous, want image.Point }{
		{image.Pt(333, 257), image.Point{}, image.Pt(384, 384)},
		{image.Pt(350, 300), image.Pt(384, 384), image.Pt(384, 384)},
		{image.Pt(390, 300), image.Pt(384, 384), image.Pt(512, 384)},
		{image.Pt(100, 100), image.Pt(2048, 2048), image.Pt(128, 128)},
		{image.Pt(8192, 4320), image.Point{}, image.Pt(8192, 4320)},
		{image.Pt(16384, 2048), image.Pt(2048, 16384), image.Pt(16384, 2048)},
	} {
		got := Capacity(tc.size.X, tc.size.Y, tc.previous)
		if got != tc.want || !ValidSize(got.X, got.Y) {
			t.Fatalf("capacity for %v after %v = %v, want %v", tc.size, tc.previous, got, tc.want)
		}
	}
}
