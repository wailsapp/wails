//go:build linux || darwin || windows

package skia

import (
	"fmt"
	"math"
	"runtime"
)

// DrawSurface samples a sibling's pinned RGBA pixels directly, without an Image
// snapshot or channel conversion. Both surfaces must be open and distinct; no
// source pointer is retained after this synchronous draw.
func (s *Surface) DrawSurface(source *Surface, sourceBox, destination Box) error {
	if source == nil || source.native == 0 || !source.rgbaPixels {
		return fmt.Errorf("Skia surface draw requires an open RGBA sibling")
	}
	if source == s {
		return fmt.Errorf("Skia surface cannot draw itself")
	}
	b := source.pixels.Bounds()
	err := s.DrawRGBA(source.pixels.Pix, b.Dx(), b.Dy(), source.pixels.Stride, sourceBox, destination)
	runtime.KeepAlive(source)
	return err
}

// DrawRGBA synchronously draws premultiplied, sRGB RGBA pixels using bilinear
// sampling. Source coordinates are pixels; destination coordinates use the
// surface's current transform. The source must be contained within the bitmap.
// Pixels are borrowed only during this call and must not change concurrently.
func (s *Surface) DrawRGBA(pixels []byte, width, height, stride int, source, destination Box) error {
	if s == nil || s.native == 0 {
		return fmt.Errorf("Skia image draw requires an open surface")
	}
	// Skia's raster image dimensions must each fit within 29 bits.
	if width <= 0 || height <= 0 || width >= 1<<29 || height >= 1<<29 {
		return fmt.Errorf("invalid Skia image dimensions")
	}
	rowBytes := width * 4
	if stride < rowBytes || stride%4 != 0 || len(pixels) < rowBytes || height-1 > (len(pixels)-rowBytes)/stride {
		return fmt.Errorf("invalid Skia image buffer or stride")
	}
	if !validImageBox(source) || source.X < 0 || source.Y < 0 || source.X+source.W > float64(width) || source.Y+source.H > float64(height) {
		return fmt.Errorf("invalid Skia image source rectangle")
	}
	if !validImageBox(destination) {
		return fmt.Errorf("invalid Skia image destination rectangle")
	}
	src, dst := source.native(), destination.native()
	var pin runtime.Pinner
	pin.Pin(&pixels[0])
	defer pin.Unpin()
	ok := s.api.DrawRGBA(s.canvas, &pixels[0], int32(width), int32(height), uintptr(stride), &src, &dst)
	runtime.KeepAlive(pixels)
	if !ok {
		return fmt.Errorf("Skia raster image creation failed")
	}
	return nil
}

func validImageBox(b Box) bool {
	if b.W <= 0 || b.H <= 0 {
		return false
	}
	for _, value := range [...]float64{b.X, b.Y, b.X + b.W, b.Y + b.H} {
		if math.IsNaN(value) || math.IsInf(value, 0) || math.Abs(value) > math.MaxFloat32 {
			return false
		}
	}
	return true
}
