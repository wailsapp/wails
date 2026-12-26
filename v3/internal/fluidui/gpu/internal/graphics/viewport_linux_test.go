//go:build !android

package graphics

import "testing"

func TestTargetsShareAViewport(t *testing.T) {
	for size, want := range map[int]int{16: 4096, 576: 4096, 4096: 4096, 4160: 8192, 8256: 16384, 16384: 16384, 16448: 16448} {
		if got := ViewportSize(size); got != want {
			t.Errorf("ViewportSize(%d) = %d, want %d", size, got, want)
		}
	}
}

func TestViewportSizeXYRespectsMaxViewportDims(t *testing.T) {
	t.Cleanup(func() { SetMaxViewportDims(0, 0) })

	SetMaxViewportDims(2048, 4096)
	if w, h := ViewportSizeXY(576, 576); w != 576 || h != 4096 {
		t.Errorf("ViewportSizeXY(576, 576) with max (2048, 4096) = (%d, %d), want (576, 4096)", w, h)
	}

	SetMaxViewportDims(4096, 4096)
	if w, h := ViewportSizeXY(4096, 4160); w != 4096 || h != 4160 {
		t.Errorf("ViewportSizeXY(4096, 4160) with max (4096, 4096) = (%d, %d), want (4096, 4160)", w, h)
	}

	SetMaxViewportDims(8192, 8192)
	if w, h := ViewportSizeXY(4160, 8256); w != 8192 || h != 8256 {
		t.Errorf("ViewportSizeXY(4160, 8256) with max (8192, 8192) = (%d, %d), want (8192, 8256)", w, h)
	}

	SetMaxViewportDims(0, 0)
	if w, h := ViewportSizeXY(576, 4160); w != 4096 || h != 8192 {
		t.Errorf("ViewportSizeXY(576, 4160) with unbounded max = (%d, %d), want (4096, 8192)", w, h)
	}
}
