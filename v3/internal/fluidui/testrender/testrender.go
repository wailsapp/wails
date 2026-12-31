// Package testrender gives tests a renderer that lays a UI out and measures its text as
// an application's GPU renderer does, but draws nothing. It needs no GPU, window or
// native library, so tests that use it run anywhere.
//
// A test that checks pixels needs a renderer that draws; see the reference build tag.
package testrender

import (
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/measure"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// New returns a renderer of the given size in physical pixels.
func New(width, height int, scale float64, theme fluidui.Theme) (*fluidui.Renderer, error) {
	backend, err := measure.New[fluidui.Rect, fluidui.FontFamily, fluidui.Direction](width, height)
	if err != nil {
		return nil, err
	}
	return fluidui.NewGPURenderer(uihost.Key{}, width, height, scale, theme, backend)
}

// Size is the size in physical pixels of a renderer New made, as it was made or last
// resized. It is zero for any other renderer.
func Size(r *fluidui.Renderer) image.Point {
	var size image.Point
	_ = r.WithGPU(uihost.Key{}, func(backend uihost.Backend[fluidui.Rect]) error {
		if sized, ok := backend.(interface{ Size() image.Point }); ok {
			size = sized.Size()
		}
		return nil
	})
	return size
}
