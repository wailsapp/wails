package maps

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"

	xdraw "golang.org/x/image/draw"
)

// Render composites a scene into an RGBA image using the same placement list as
// the native painter and HTML serializer. It is the software reference path for
// static previews, offline exports and pixel tests; it deliberately draws no
// text (renderers that can shape text own labels and attribution).
func Render(scene Scene, options HTMLOptions) *image.RGBA {
	options = options.normalized(scene)
	theme := options.Theme
	img := image.NewRGBA(image.Rect(0, 0, options.Width, options.Height))
	fillRGBA(img, theme.Background)
	for _, tile := range scene.Tiles {
		source := options.Tiles[tile.ID]
		if source == nil {
			placeholder := Rect{
				X: math.Floor(tile.Rect.X), Y: math.Floor(tile.Rect.Y),
				W: math.Ceil(tile.Rect.W) + 1, H: math.Ceil(tile.Rect.H) + 1,
			}
			fillBox(img, placeholder, theme.Placeholder)
			drawHairline(img, placeholder, theme.PlaceholderBorder)
			continue
		}
		destination := image.Rect(
			int(math.Floor(tile.Rect.X)),
			int(math.Floor(tile.Rect.Y)),
			int(math.Ceil(tile.Rect.Right())),
			int(math.Ceil(tile.Rect.Bottom())),
		)
		xdraw.ApproxBiLinear.Scale(img, destination, source, source.Bounds(), draw.Over, nil)
	}
	for _, marker := range scene.Markers {
		if !marker.Visible {
			continue
		}
		radius := 9.0
		if marker.Marker.Kind == MarkerSelected {
			radius = 11
		}
		fillCircle(img, marker.Point, radius, theme.MarkerBorder)
		ink := theme.Marker
		if marker.Marker.Kind == MarkerSelected {
			ink = theme.MarkerSelected
		}
		fillCircle(img, marker.Point, radius-3, ink)
	}
	return img
}

// EncodePNG encodes a rendered map image.
func EncodePNG(img image.Image) ([]byte, error) {
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func fillRGBA(img *image.RGBA, c color.NRGBA) {
	draw.Draw(img, img.Bounds(), &image.Uniform{C: c}, image.Point{}, draw.Src)
}

func fillBox(img *image.RGBA, rect Rect, c color.NRGBA) {
	box := image.Rect(int(rect.X), int(rect.Y), int(math.Ceil(rect.Right())), int(math.Ceil(rect.Bottom()))).Intersect(img.Bounds())
	if box.Empty() {
		return
	}
	draw.Draw(img, box, &image.Uniform{C: c}, image.Point{}, draw.Src)
}

func drawHairline(img *image.RGBA, rect Rect, c color.NRGBA) {
	box := image.Rect(int(rect.X), int(rect.Y), int(math.Ceil(rect.Right())), int(math.Ceil(rect.Bottom()))).Intersect(img.Bounds())
	if box.Empty() {
		return
	}
	for x := box.Min.X; x < box.Max.X; x++ {
		img.Set(x, box.Min.Y, c)
	}
	for y := box.Min.Y; y < box.Max.Y; y++ {
		img.Set(box.Min.X, y, c)
	}
}

func fillCircle(img *image.RGBA, center Point, radius float64, c color.NRGBA) {
	if radius <= 0 {
		return
	}
	minX := int(math.Floor(center.X - radius))
	maxX := int(math.Ceil(center.X + radius))
	minY := int(math.Floor(center.Y - radius))
	maxY := int(math.Ceil(center.Y + radius))
	r2 := radius * radius
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			dx, dy := float64(x)+.5-center.X, float64(y)+.5-center.Y
			if dx*dx+dy*dy > r2 {
				continue
			}
			if image.Pt(x, y).In(img.Bounds()) {
				img.Set(x, y, c)
			}
		}
	}
}
