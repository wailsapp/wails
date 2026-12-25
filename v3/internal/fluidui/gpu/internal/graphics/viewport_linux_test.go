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
