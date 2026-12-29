package textinput

import (
	"image"
	"math"
)

type browserViewport struct{ Left, Top, Width, Height, Scale float64 }
type browserCanvas struct {
	Left, Top, Width, Height float64
	Pixels                   image.Point
}

// browserVisibleRegion intersects the visual viewport with the canvas, then
// converts CSS pixels to its actual backing pixels. Existing browser panning is
// already included in both origins; the engine lifts only the remaining hidden
// part of the caret. Pinch zoom stays under browser control.
func browserVisibleRegion(view browserViewport, canvas browserCanvas) (image.Rectangle, bool) {
	for _, value := range [...]float64{view.Left, view.Top, view.Width, view.Height, view.Scale,
		canvas.Left, canvas.Top, canvas.Width, canvas.Height} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return image.Rectangle{}, false
		}
	}
	if math.Abs(view.Scale-1) > 0.001 || view.Width <= 0 || view.Height <= 0 ||
		canvas.Width <= 0 || canvas.Height <= 0 || canvas.Pixels.X <= 0 || canvas.Pixels.Y <= 0 {
		return image.Rectangle{}, false
	}
	left, top := math.Max(0, view.Left-canvas.Left), math.Max(0, view.Top-canvas.Top)
	right := math.Min(canvas.Width, view.Left+view.Width-canvas.Left)
	bottom := math.Min(canvas.Height, view.Top+view.Height-canvas.Top)
	if right <= left || bottom <= top {
		return image.Rectangle{}, false
	}
	sx, sy := float64(canvas.Pixels.X)/canvas.Width, float64(canvas.Pixels.Y)/canvas.Height
	region := image.Rectangle{Min: image.Pt(int(math.Ceil(left*sx)), int(math.Ceil(top*sy))), Max: image.Pt(int(math.Floor(right*sx)), int(math.Floor(bottom*sy)))}
	if region.Empty() {
		return image.Rectangle{}, false
	}
	return region, true
}
