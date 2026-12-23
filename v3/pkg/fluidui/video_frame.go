package fluidui

import (
	"errors"
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

// VideoPresenter owns reusable GPU frame storage. Present consumes borrowed
// pixels synchronously and draws using the target backend's clipping/opacity.
// All calls, including Close, belong to the UI/render goroutine.
type VideoPresenter interface {
	Present(media.Frame, Rect, Rect) error
	Close() error
}

// VideoFrameBackend is optional: existing backends need not support video.
// Presenters are explicitly owned by the caller, independently of the backend.
type VideoFrameBackend interface {
	NewVideoPresenter() (VideoPresenter, error)
}

var ErrVideoPresentationUnsupported = errors.New("renderer does not support dynamic video frames")

func (r *Renderer) NewVideoPresenter() (VideoPresenter, error) {
	if backend, ok := r.gpu.(VideoFrameBackend); ok {
		return backend.NewVideoPresenter()
	}
	return nil, ErrVideoPresentationUnsupported
}

// DrawVideoFrame fits and clips a frame without adding it to the immutable
// bitmap cache. The presenter must belong to this renderer's backend.
func (r *Renderer) DrawVideoFrame(bounds Rect, presenter VideoPresenter, frame media.Frame, fit ImageFit, radius float64) error {
	if err := frame.Validate(); err != nil {
		return err
	}
	if presenter == nil {
		return ErrVideoPresentationUnsupported
	}
	if !validRenderBounds(bounds) || !finite(radius) {
		return fmt.Errorf("video bounds and radius must be finite and positive")
	}
	source, destination, err := bitmapRects(bounds, frame.Pixels.Rect.Dx(), frame.Pixels.Rect.Dy(), fit)
	if err != nil {
		return err
	}
	r.clip(bounds, math.Max(0, radius), func() { err = presenter.Present(frame, source, destination) })
	return err
}
