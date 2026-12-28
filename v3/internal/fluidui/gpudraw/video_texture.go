package gpudraw

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

// VideoTexture is the common frame uploader for native and HTML video. It owns
// one mutable texture, never enters the bitmap cache, and is render-thread only.
// Flush commands sampling the old picture before calling Update with new pixels.
type VideoTexture struct {
	image    *gpu.Image
	sequence uint64
}

func (v *VideoTexture) NeedsUpload(frame media.Frame) bool {
	return v.image == nil || frame.Pixels != nil && v.image.Bounds().Size() != frame.Pixels.Rect.Size() || v.sequence != frame.Sequence
}
func (v *VideoTexture) Update(frame media.Frame) (*gpu.Image, bool, error) {
	if err := frame.Validate(); err != nil {
		return nil, false, err
	}
	changed := v.NeedsUpload(frame)
	if v.image == nil || v.image.Bounds().Size() != frame.Pixels.Rect.Size() {
		v.Close()
		v.image = gpu.NewImage(frame.Pixels.Rect.Dx(), frame.Pixels.Rect.Dy())
	}
	if changed {
		v.image.WritePixels(frame.Pixels.Pix)
		v.sequence = frame.Sequence
	}
	return v.image, changed, nil
}
func (v *VideoTexture) Close() {
	if v.image != nil {
		v.image.Dispose()
		v.image = nil
	}
}
