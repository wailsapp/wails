package gpudraw

import (
	"fmt"
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

type videoPresenter struct {
	backend *Backend
	texture VideoTexture
	closed  bool
}

var _ fluidui.VideoFrameBackend = (*Backend)(nil)

// NewVideoPresenter allocates at most one texture per active video. It never
// enters the immutable bitmap cache. The owner must Close it before discarding
// the component; a replaced renderer needs a newly created presenter.
func (b *Backend) NewVideoPresenter() (fluidui.VideoPresenter, error) {
	if b == nil || b.closed {
		return nil, fmt.Errorf("video requires an open GPU backend")
	}
	return &videoPresenter{backend: b}, nil
}

func (v *videoPresenter) Present(frame media.Frame, source, destination fluidui.Rect) error {
	if v.closed || v.backend.closed {
		return fmt.Errorf("video presenter is closed")
	}
	if err := frame.Validate(); err != nil {
		return err
	}
	if v.texture.NeedsUpload(frame) {
		v.backend.Flush()
	}
	texture, changed, err := v.texture.Update(frame)
	if err != nil {
		return err
	}
	if b := v.backend; b.recording() {
		b.recCall(&Entry{Op: OpVideo, r: destination, f: [4]float64{source.X, source.Y, source.W, source.H}, x: videoCall{texture, v.texture.sequence}})
		defer b.recEnd()
	}
	if changed {
		v.backend.uploaded(frame.Pixels.Rect.Dx() * frame.Pixels.Rect.Dy())
	}
	v.backend.drawTexture(texture, source, destination, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	return nil
}

func (v *videoPresenter) Close() error {
	if v.closed {
		return nil
	}
	if !v.backend.closed {
		v.backend.Flush()
	}
	v.texture.Close()
	v.closed = true
	return nil
}
