package uihost

import (
	"image"
	"image/color"
)

// Backend draws into a GPU render target. R is fluidui.Rect, which this package cannot
// name. Coordinates are logical pixels; layer dimensions and bitmap source
// rectangles are physical pixels. It owns its textures and must never read back a
// frame to implement these operations. Font shaping and populating a glyph cache
// may happen on the CPU. Paint colours are borrowed for the duration of each call.
// Implementations must consume or copy their components before returning, just
// like path coordinates.
type Backend[R any] interface {
	Close()
	Clear(color.Color)
	Fill(R, float64, color.Color)
	Border(R, float64, float64, color.Color)
	Clip(R, float64, func())
	Opacity(float64, func())
	Outside(R, float64, func())
	Portal(func())
	Measure(string, float64, int) (float64, float64)
	Text(R, string, float64, int, color.Color, bool, float64)
	Line([][2]float64, float64, color.Color)
	Polygon([][2]float64, color.Color)
	Shadow(R, float64, float64, color.Color)
	Bitmap(*image.RGBA, R, R)
	NewLayer(int, int) (Backend[R], error)
	DrawLayer(Backend[R], R, R) error
	Flush()
}
