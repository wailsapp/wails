//go:build windows && !server

package application

import (
	"image"
	"image/color"
	"syscall"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

var ptInRegion = syscall.NewLazyDLL("gdi32.dll").NewProc("PtInRegion")

// A swap chain ignores what a layered window would draw, so the mask has to be a
// region, and at the window's scale.
func TestMaskRegionLeavesOutWhatIsTransparent(t *testing.T) {
	mask := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := range 8 {
			if x < 4 || y >= 4 {
				mask.SetRGBA(x, y, color.RGBA{A: 255})
			}
		}
	}
	region := maskRegion(mask, 1.25)
	defer w32.DeleteObject(w32.HGDIOBJ(region))
	for _, tt := range []struct {
		x, y int
		want bool
	}{{1, 1, true}, {7, 1, false}, {9, 9, true}, {9, 2, false}, {4, 2, true}} {
		inside, _, _ := ptInRegion.Call(uintptr(region), uintptr(tt.x), uintptr(tt.y))
		if (inside != 0) != tt.want {
			t.Errorf("point %d,%d: inside = %v", tt.x, tt.y, inside != 0)
		}
	}
}
