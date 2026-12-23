package gpudraw

import (
	"image"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
)

func videoPresenterFixture(t *testing.T) (*Backend, *videoPresenter) {
	t.Helper()
	backend, err := New(32, 32, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { backend.Close() })
	presenter, err := backend.NewVideoPresenter()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { presenter.Close() })
	return backend, presenter.(*videoPresenter)
}

func TestVideoPresenterReusesTextureAndNeverCachesBitmaps(t *testing.T) {
	backend, v := videoPresenterFixture(t)
	frame := media.Frame{Pixels: image.NewRGBA(image.Rect(0, 0, 8, 4))}
	bounds := fluidui.Rect{W: 8, H: 4}
	if err := v.Present(frame, bounds, bounds); err != nil {
		t.Fatal(err)
	}
	texture := v.texture.image
	for i := range 120 {
		frame.Sequence = uint64(i + 1)
		frame.Pixels.Pix[0] = byte(i)
		if err := v.Present(frame, bounds, bounds); err != nil {
			t.Fatal(err)
		}
		if v.texture.image != texture {
			t.Fatal("video reallocated a same-size texture")
		}
	}
	if backend.Stats().TextureUploads != 121 || len(backend.bitmaps) != 0 {
		t.Fatalf("video upload/cache growth: %+v bitmaps=%d", backend.Stats(), len(backend.bitmaps))
	}
	for range 5 {
		if err := v.Present(frame, bounds, bounds); err != nil {
			t.Fatal(err)
		}
	}
	if backend.Stats().TextureUploads != 121 {
		t.Fatal("retained frame was reuploaded")
	}

}

func TestVideoPresenterReplacesTextureOnResizeAndCloses(t *testing.T) {
	_, v := videoPresenterFixture(t)
	frame := media.Frame{Pixels: image.NewRGBA(image.Rect(0, 0, 8, 4))}
	bounds := fluidui.Rect{W: 8, H: 4}
	if err := v.Present(frame, bounds, bounds); err != nil {
		t.Fatal(err)
	}
	texture := v.texture.image
	frame.Pixels = image.NewRGBA(image.Rect(0, 0, 4, 2))
	frame.Sequence++
	if err := v.Present(frame, fluidui.Rect{W: 4, H: 2}, bounds); err != nil {
		t.Fatal(err)
	}
	if v.texture.image == texture || v.texture.image.Bounds() != frame.Pixels.Bounds() {
		t.Fatal("resolution change did not replace texture")
	}
	if err := v.Close(); err != nil {
		t.Fatal(err)
	}
	if v.texture.image != nil {
		t.Fatal("Close kept texture")
	}
	if err := v.Present(frame, bounds, bounds); err == nil {
		t.Fatal("closed presenter accepted frame")
	}
}

func TestVideoPresenterRejectsMalformedFrameBeforeAllocation(t *testing.T) {
	b := &Backend{}
	presenter, _ := b.NewVideoPresenter()
	v := presenter.(*videoPresenter)
	if err := v.Present(media.Frame{}, fluidui.Rect{}, fluidui.Rect{}); err == nil {
		t.Fatal("empty frame accepted")
	}
	if v.texture.image != nil {
		t.Fatal("invalid frame allocated a GPU texture")
	}
	b.closed = true
	if _, err := b.NewVideoPresenter(); err == nil {
		t.Fatal("closed backend created presenter")
	}
	if err := v.Close(); err != nil {
		t.Fatal(err)
	}
}
