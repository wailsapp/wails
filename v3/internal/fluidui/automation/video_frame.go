package automation

import (
	"image"

	"golang.org/x/image/draw"
)

// A window may resize while recording. Keep the first frame's video dimensions,
// fitting subsequent frames inside them without stretching or cropping. This
// runs on the encoder worker, never on the app's render goroutine.
func normalizeVideoFrame(img *image.RGBA, width, height int) image.Image {
	b := img.Bounds()
	if b.Dx() == width && b.Dy() == height {
		return img
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(dst, dst.Bounds(), image.Black, image.Point{}, draw.Src)
	w, h := width, height
	if int64(width)*int64(b.Dy()) <= int64(height)*int64(b.Dx()) {
		h = max(1, int(int64(b.Dy())*int64(width)/int64(b.Dx())))
	} else {
		w = max(1, int(int64(b.Dx())*int64(height)/int64(b.Dy())))
	}
	x, y := (width-w)/2, (height-h)/2
	draw.ApproxBiLinear.Scale(dst, image.Rect(x, y, x+w, y+h), img, b, draw.Src, nil)
	return dst
}
