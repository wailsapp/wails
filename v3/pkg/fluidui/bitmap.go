package fluidui

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"os"
	"runtime"
	"sync"
)

// Bitmap is an immutable copy of decoded pixels. Share it across widgets and
// renderers; it owns no native resources and needs no Close call.
type Bitmap struct {
	pixels *image.RGBA
	bgra   []byte
	once   sync.Once
	// svg is set for a bitmap read from an SVG, which draws as a vector and
	// plays its animations; pixels is then its finished picture.
	svg *svgDocument
}

func NewBitmap(source image.Image) (*Bitmap, error) {
	if source == nil {
		return nil, fmt.Errorf("bitmap requires an image")
	}
	b := source.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 || b.Dx() > 16384 || b.Dy() > 16384 {
		return nil, fmt.Errorf("invalid bitmap dimensions")
	}
	pixels := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(pixels, pixels.Bounds(), source, b.Min, draw.Src)
	return &Bitmap{pixels: pixels}, nil
}

// DecodeBitmap supports PNG, JPEG, GIF (its first frame) and SVG (see DecodeSVG),
// plus formats registered by the application with image.RegisterFormat.
func DecodeBitmap(reader io.Reader) (*Bitmap, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	if isSVG(data) {
		return DecodeSVG(data)
	}
	source, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return NewBitmap(source)
}

func LoadBitmap(path string) (*Bitmap, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return DecodeBitmap(file)
}

func (b *Bitmap) Size() (width, height int) {
	if b == nil || b.pixels == nil {
		return 0, 0
	}
	return b.pixels.Bounds().Dx(), b.pixels.Bounds().Dy()
}

// Pixels is the bitmap's decoded image, for a drawing backend. It is shared and
// must not be changed.
func (b *Bitmap) Pixels() *image.RGBA {
	if b == nil {
		return nil
	}
	return b.pixels
}

// ImageFit follows CSS object-fit with centered object-position.
type ImageFit string

const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)

func bitmapRects(bounds Rect, width, height int, fit ImageFit) (Rect, Rect, error) {
	source := Rect{W: float64(width), H: float64(height)}
	if fit == "" || fit == ImageFill {
		return source, bounds, nil
	}
	contain := math.Min(bounds.W/source.W, bounds.H/source.H)
	scale := contain
	switch fit {
	case ImageContain:
	case ImageCover:
		scale = math.Max(bounds.W/source.W, bounds.H/source.H)
	case ImageNone:
		scale = 1
	case ImageScaleDown:
		scale = math.Min(1, contain)
	default:
		return Rect{}, Rect{}, fmt.Errorf("unknown image fit %q", fit)
	}
	destination := Rect{bounds.X + (bounds.W-source.W*scale)/2, bounds.Y + (bounds.H-source.H*scale)/2, source.W * scale, source.H * scale}
	return source, destination, nil
}

// DrawBitmap paints an image with centered fitting and rounded clipping. Alpha
// pixels reveal the existing canvas, and WithOpacity can fade the whole image.
// A nil/empty bitmap or nonpositive box draws nothing.
func (r *Renderer) DrawBitmap(bounds Rect, bitmap *Bitmap, fit ImageFit, radius float64) error {
	width, height := bitmap.Size()
	if width == 0 || height == 0 || bounds.W <= 0 || bounds.H <= 0 {
		return nil
	}
	for _, value := range []float64{bounds.X, bounds.Y, bounds.W, bounds.H, radius} {
		if !finite(value) {
			return fmt.Errorf("image bounds and radius must be finite")
		}
	}
	source, destination, err := bitmapRects(bounds, width, height, fit)
	if err != nil {
		return err
	}
	if bitmap.svg != nil {
		// An SVG is drawn as a vector, as it is when its animations have finished.
		r.clip(bounds, math.Max(0, radius), func() { err = bitmap.svg.paint(r, destination, math.Inf(1), false, svgInkFor(r)) })
		return err
	}
	r.clip(bounds, math.Max(0, radius), func() {
		if r.gpu != nil {
			r.gpu.Bitmap(bitmap.pixels, source, destination)
		} else if r.skia != nil {
			err = r.skia.DrawRGBA(bitmap.pixels.Pix, width, height, bitmap.pixels.Stride, skiaBox(source), skiaBox(destination))
		} else {
			err = r.drawCairoBitmap(bitmap, source, destination)
		}
	})
	return err
}

// DrawBitmapClipped paints a fitted bitmap while restricting it to clip, in
// logical coordinates. The image still uses bounds for object-fit sizing, so
// two clipped draws of aligned images stay registered across a split. The
// clip is axis-aligned and empty clips paint nothing. An invalid clip returns
// an error; a nil/empty bitmap or nonpositive bounds paints nothing.
func (r *Renderer) DrawBitmapClipped(bounds, clip Rect, bitmap *Bitmap, fit ImageFit, radius float64) error {
	for _, value := range []float64{clip.X, clip.Y, clip.W, clip.H} {
		if !finite(value) {
			return fmt.Errorf("image clip must be finite")
		}
	}
	if clip.W <= 0 || clip.H <= 0 {
		return nil
	}
	if width, height := bitmap.Size(); width == 0 || height == 0 || bounds.W <= 0 || bounds.H <= 0 {
		return nil
	}
	var err error
	r.clip(clip, 0, func() { err = r.DrawBitmap(bounds, bitmap, fit, radius) })
	return err
}

// cairoPixels is the bitmap in the order Cairo reads its pixels.
func (b *Bitmap) cairoPixels() []byte {
	b.once.Do(func() {
		b.bgra = make([]byte, len(b.pixels.Pix))
		for i := 0; i < len(b.bgra); i += 4 {
			p := b.pixels.Pix[i : i+4]
			copy(b.bgra[i:i+4], []byte{p[2], p[1], p[0], p[3]})
		}
	})
	return b.bgra
}

func (r *Renderer) drawCairoBitmap(bitmap *Bitmap, source, destination Rect) error {
	bgra := bitmap.cairoPixels()
	var pin runtime.Pinner
	pin.Pin(&bgra[0])
	defer pin.Unpin()
	width, height := bitmap.Size()
	surface := native.c.SurfaceForData(&bgra[0], 0, int32(width), int32(height), int32(bitmap.pixels.Stride))
	defer native.c.SurfaceDestroy(surface)
	if status := native.c.SurfaceStatus(surface); status != 0 {
		return fmt.Errorf("bitmap surface status %d", status)
	}
	r.clip(destination, 0, func() {
		native.c.Translate(r.context, destination.X, destination.Y)
		native.c.Scale(r.context, destination.W/source.W, destination.H/source.H)
		native.c.SourceSurface(r.context, surface, -source.X, -source.Y)
		pattern := native.c.GetSource(r.context)
		native.c.PatternFilter(pattern, 4) // CAIRO_FILTER_BILINEAR.
		native.c.PatternExtend(pattern, 3) // CAIRO_EXTEND_PAD avoids transparent edge fringes.
		native.c.Paint(r.context)
	})
	runtime.KeepAlive(bitmap)
	return nil
}
