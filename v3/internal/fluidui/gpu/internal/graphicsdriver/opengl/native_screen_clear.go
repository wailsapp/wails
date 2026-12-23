package opengl

import (
	"image"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/opengl/gl"
)

const nativeColorBufferBit = 0x00004000 // GL_COLOR_BUFFER_BIT.

type nativeScreenClearState struct {
	redraw         atomic.Bool
	transparent    bool
	cleared        bool
	drawableWidth  int
	drawableHeight int
	frameWidth     int
	frameHeight    int
}

// The game loop consumes this after flushing so a discarded resize frame is
// redrawn without the normal presentation wait. Atomic access also permits
// asynchronous command flushing when vsync is disabled.
func (g *Graphics) ConsumeResizeRedraw() bool { return g.screenClear.redraw.Swap(false) }

// Binding and clearing the native backbuffer can make EGL apply a pending
// resize. Query its extent afterwards and scale every screen draw to that
// captured drawable, including across intermediate command flushes.
func (s *nativeScreenClearState) prepare(ctx *context, f *framebuffer, setColor func(float32, float32, float32, float32) error, size func(int, int) (int, int)) error {
	ctx.bindFramebuffer(f.native)
	first := !s.cleared
	if err := s.beforeDraw(ctx.ctx, true, setColor); err != nil {
		return err
	}
	if first {
		s.drawableWidth, s.drawableHeight = size(f.viewportWidth, f.viewportHeight)
		s.frameWidth, s.frameHeight = f.viewportWidth, f.viewportHeight
	}
	ctx.setViewportForDrawable(f, s.drawableWidth, s.drawableHeight)
	return nil
}

// Clear the full drawable before drawing. glClear ignores the viewport and
// covers the entire current backbuffer when scissoring is disabled.
func (s *nativeScreenClearState) beforeDraw(ctx gl.Context, screen bool, setColor func(float32, float32, float32, float32) error) error {
	if !screen || s.cleared {
		return nil
	}
	alpha := float32(1)
	if s.transparent {
		alpha = 0
	}
	if err := setColor(0, 0, 0, alpha); err != nil {
		return err
	}
	ctx.Disable(gl.SCISSOR_TEST)
	defer ctx.Enable(gl.SCISSOR_TEST)
	ctx.Clear(nativeColorBufferBit)
	s.cleared = true
	return nil
}

func (s *nativeScreenClearState) afterFlush(mode graphicsdriver.FlushMode) {
	// Intermediate command flushes belong to this same backbuffer. Clearing on
	// each flush would erase already submitted pieces of the current frame.
	if mode == graphicsdriver.FlushModePresent {
		s.cleared = false
		s.drawableWidth, s.drawableHeight = 0, 0
		s.frameWidth, s.frameHeight = 0, 0
	}
}

// Publish only a frame laid out for the drawable being swapped. Stretching a
// stale viewport to cover a newer drawable makes text and controls wobble for
// one frame. Leave the front buffer and resize acknowledgement untouched so
// the next frame redraws at the latest size.
func (s *nativeScreenClearState) present(size func(int, int) (int, int), swap func() error) error {
	if !s.cleared {
		return nil
	}
	if s.drawableWidth != s.frameWidth || s.drawableHeight != s.frameHeight {
		s.redraw.Store(true)
		nativeTraceSkippedPresent(s.frameWidth, s.frameHeight, s.drawableWidth, s.drawableHeight)
		return nil
	}
	width, height := size(s.drawableWidth, s.drawableHeight)
	if width != s.drawableWidth || height != s.drawableHeight {
		s.redraw.Store(true)
		nativeTraceSkippedPresent(s.drawableWidth, s.drawableHeight, width, height)
		return nil
	}
	return swap()
}

// scaleScreenScissor maps a frame-space rectangle onto the drawable viewport.
// Rounding each edge outwards prevents a one-pixel strip from escaping a clip.
func scaleScreenScissor(r image.Rectangle, frameWidth, frameHeight, outputWidth, outputHeight int) image.Rectangle {
	if frameWidth <= 0 || frameHeight <= 0 || outputWidth <= 0 || outputHeight <= 0 {
		return r
	}
	x0, x1 := scaleScissorEdge(r.Min.X, frameWidth, outputWidth, false), scaleScissorEdge(r.Max.X, frameWidth, outputWidth, true)
	y0, y1 := scaleScissorEdge(r.Min.Y, frameHeight, outputHeight, false), scaleScissorEdge(r.Max.Y, frameHeight, outputHeight, true)
	return image.Rect(x0, y0, x1, y1)
}

func scaleScissorEdge(position, frameSize, outputSize int, roundUp bool) int {
	n := int64(position) * int64(outputSize)
	d := int64(frameSize)
	if roundUp && n > 0 {
		n += d - 1
	}
	return int(n / d)
}
