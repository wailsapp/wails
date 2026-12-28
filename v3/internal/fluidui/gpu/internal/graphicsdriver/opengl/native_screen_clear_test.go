package opengl

import (
	"errors"
	"image"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/opengl/gl"
)

type screenClearRecorder struct {
	gl.Context
	operations []string
	colors     [][4]float32
	scissoring bool
	bound      uint32
	viewports  [][4]int32
}

func (r *screenClearRecorder) BindFramebuffer(_ uint32, framebuffer uint32) {
	r.bound = framebuffer
	r.operations = append(r.operations, "bind")
}

func (r *screenClearRecorder) Viewport(x, y, width, height int32) {
	r.viewports = append(r.viewports, [4]int32{x, y, width, height})
	r.operations = append(r.operations, "viewport")
}

func (r *screenClearRecorder) Disable(capability uint32) {
	if capability != gl.SCISSOR_TEST {
		panic("unexpected capability")
	}
	r.scissoring = false
	r.operations = append(r.operations, "disable-scissor")
}

func (r *screenClearRecorder) Enable(capability uint32) {
	if capability != gl.SCISSOR_TEST {
		panic("unexpected capability")
	}
	r.scissoring = true
	r.operations = append(r.operations, "enable-scissor")
}

func (r *screenClearRecorder) Clear(mask uint32) {
	if mask != nativeColorBufferBit || r.scissoring {
		panic("clear did not cover the whole color buffer")
	}
	r.operations = append(r.operations, "clear")
}

func (r *screenClearRecorder) setColor(red, green, blue, alpha float32) error {
	r.colors = append(r.colors, [4]float32{red, green, blue, alpha})
	r.operations = append(r.operations, "color")
	return nil
}

func TestNativeScreenClearOnceUntilPresent(t *testing.T) {
	r := &screenClearRecorder{scissoring: true}
	s := nativeScreenClearState{}
	if err := s.beforeDraw(r, false, r.setColor); err != nil {
		t.Fatal(err)
	}
	if len(r.operations) != 0 {
		t.Fatal("offscreen drawing cleared the framebuffer")
	}
	if err := s.beforeDraw(r, true, r.setColor); err != nil {
		t.Fatal(err)
	}
	want := []string{"color", "disable-scissor", "clear", "enable-scissor"}
	if !reflect.DeepEqual(r.operations, want) || !r.scissoring {
		t.Fatalf("clear operations %v", r.operations)
	}
	for _, mode := range []graphicsdriver.FlushMode{graphicsdriver.FlushModeIntermediate, graphicsdriver.FlushModePresent} {
		s.afterFlush(mode)
		before := len(r.operations)
		if err := s.beforeDraw(r, true, r.setColor); err != nil {
			t.Fatal(err)
		}
		additional := 0
		if mode == graphicsdriver.FlushModePresent {
			additional = len(want)
		}
		if len(r.operations) != before+additional {
			t.Fatalf("mode %v clear count changed unexpectedly", mode)
		}
	}
}

func TestNativeScreenClearPreservesTransparency(t *testing.T) {
	for _, transparent := range []bool{false, true} {
		r := &screenClearRecorder{scissoring: true}
		g := Graphics{}
		g.SetTransparent(transparent)
		if err := g.screenClear.beforeDraw(r, true, r.setColor); err != nil {
			t.Fatal(err)
		}
		alpha := float32(1)
		if transparent {
			alpha = 0
		}
		if !reflect.DeepEqual(r.colors, [][4]float32{{0, 0, 0, alpha}}) {
			t.Fatalf("transparent=%t colors=%v", transparent, r.colors)
		}
	}
}

func TestNativeScreenClearLoadFailureLeavesStateUntouched(t *testing.T) {
	r := &screenClearRecorder{scissoring: true}
	s := nativeScreenClearState{}
	want := errors.New("unavailable clear function")
	err := s.beforeDraw(r, true, func(float32, float32, float32, float32) error { return want })
	if !errors.Is(err, want) || s.cleared || !r.scissoring || len(r.operations) != 0 {
		t.Fatalf("failed clear changed state: err=%v cleared=%t operations=%v", err, s.cleared, r.operations)
	}
}

func TestDrawableViewportSamplesAfterClearAndStaysFixedUntilPresent(t *testing.T) {
	r := &screenClearRecorder{scissoring: true, bound: 7}
	c := &context{ctx: r, screenFramebuffer: 0, lastFramebuffer: 7}
	f := &framebuffer{native: 0, viewportWidth: 1200, viewportHeight: 900}
	s := nativeScreenClearState{}
	queries, actualHeight := 0, 881
	query := func(width, height int) (int, int) {
		queries++
		if r.bound != 0 || !s.cleared || !r.scissoring {
			t.Fatal("height queried before binding and clearing the backbuffer")
		}
		r.operations = append(r.operations, "height")
		return width, actualHeight
	}
	if err := s.prepare(c, f, r.setColor, query); err != nil {
		t.Fatal(err)
	}
	want := []string{"bind", "color", "disable-scissor", "clear", "enable-scissor", "height", "viewport"}
	if !reflect.DeepEqual(r.operations, want) {
		t.Fatalf("preparation order: %v", r.operations)
	}
	actualHeight = 940
	// An unrelated offscreen pass and intermediate flush must not change the
	// screen origin or clear away the background before the content is drawn.
	c.bindFramebuffer(7)
	s.afterFlush(graphicsdriver.FlushModeIntermediate)
	if err := s.prepare(c, f, r.setColor, query); err != nil {
		t.Fatal(err)
	}
	if queries != 1 || !reflect.DeepEqual(r.viewports, [][4]int32{{0, 0, 1200, 881}, {0, 0, 1200, 881}}) {
		t.Fatalf("frame changed drawable viewport: queries=%d viewports=%v", queries, r.viewports)
	}
	s.afterFlush(graphicsdriver.FlushModePresent)
	if err := s.prepare(c, f, r.setColor, query); err != nil {
		t.Fatal(err)
	}
	if queries != 2 || r.viewports[2] != [4]int32{0, 0, 1200, 940} {
		t.Fatalf("next frame did not refresh drawable viewport: queries=%d viewports=%v", queries, r.viewports)
	}
}

func TestResizedBackbufferDoesNotSwapOrAcknowledge(t *testing.T) {
	for _, change := range [][2]int{{1, 0}, {0, 1}, {-100, -120}} {
		s := nativeScreenClearState{cleared: true, drawableWidth: 800, drawableHeight: 600, frameWidth: 800, frameHeight: 600}
		swaps, acknowledgements := 0, 0
		swap := func() error { swaps++; acknowledgements++; return nil }
		query := func(w, h int) (int, int) { return w + change[0], h + change[1] }
		if err := s.present(query, swap); err != nil {
			t.Fatal(err)
		}
		if swaps != 0 || acknowledgements != 0 {
			t.Fatal("resized backbuffer was published")
		}
		if !s.redraw.Swap(false) {
			t.Fatal("resize during rendering did not request an immediate redraw")
		}
		s.afterFlush(graphicsdriver.FlushModePresent)
		if s.cleared || s.drawableWidth != 0 || s.drawableHeight != 0 || s.frameWidth != 0 || s.frameHeight != 0 {
			t.Fatal("skipped frame kept stale geometry")
		}
		// A fresh draw can present immediately; no debounce or resize-end gate.
		s.cleared, s.drawableWidth, s.drawableHeight = true, 800+change[0], 600+change[1]
		s.frameWidth, s.frameHeight = s.drawableWidth, s.drawableHeight
		stable := func(w, h int) (int, int) { return w, h }
		if err := s.present(stable, swap); err != nil {
			t.Fatal(err)
		}
		if swaps != 1 || acknowledgements != 1 {
			t.Fatal("replacement frame not presented")
		}
	}
}

func TestLayoutSizeMismatchDoesNotPublishStretchedFrame(t *testing.T) {
	for _, drawable := range [][2]int{{1201, 900}, {1200, 901}, {1300, 900}, {1200, 940}, {1100, 850}} {
		r := &screenClearRecorder{scissoring: true, bound: 7}
		c := &context{ctx: r, screenFramebuffer: 0, lastFramebuffer: 7}
		f := &framebuffer{native: 0, viewportWidth: 1200, viewportHeight: 900}
		g := &Graphics{}
		s := &g.screenClear
		query := func(int, int) (int, int) { return drawable[0], drawable[1] }
		if err := s.prepare(c, f, r.setColor, query); err != nil {
			t.Fatal(err)
		}
		if c.screenFrameWidth != f.viewportWidth || c.screenFrameHeight != f.viewportHeight || c.screenOutputWidth != drawable[0] || c.screenOutputHeight != drawable[1] {
			t.Fatalf("frame was not scaled to drawable: context=%+v drawable=%v", c, drawable)
		}
		if r.viewports[0] != [4]int32{0, 0, int32(drawable[0]), int32(drawable[1])} {
			t.Fatalf("viewport did not cover drawable: %v", r.viewports)
		}
		swaps := 0
		if err := s.present(query, func() error { swaps++; return nil }); err != nil {
			t.Fatal(err)
		}
		if swaps != 0 {
			t.Fatalf("stretched frame was presented: framebuffer=%dx%d drawable=%dx%d", f.viewportWidth, f.viewportHeight, drawable[0], drawable[1])
		}
		if !g.ConsumeResizeRedraw() || g.ConsumeResizeRedraw() {
			t.Fatal("discarded resize frame did not request exactly one immediate redraw")
		}
		// The replacement frame is eligible immediately after it is laid out
		// for the latest drawable; do not wait for the resize gesture to end.
		s.afterFlush(graphicsdriver.FlushModePresent)
		f.viewportWidth, f.viewportHeight = drawable[0], drawable[1]
		if err := s.prepare(c, f, r.setColor, query); err != nil {
			t.Fatal(err)
		}
		if err := s.present(query, func() error { swaps++; return nil }); err != nil {
			t.Fatal(err)
		}
		if swaps != 1 {
			t.Fatalf("replacement frame was not presented: framebuffer=%dx%d drawable=%dx%d", f.viewportWidth, f.viewportHeight, drawable[0], drawable[1])
		}
		if g.ConsumeResizeRedraw() {
			t.Fatal("completed replacement frame requested another immediate redraw")
		}
	}
}

func TestScaleScreenScissorCoversScaledEdges(t *testing.T) {
	for _, tc := range []struct {
		rect   image.Rectangle
		frame  image.Point
		output image.Point
		want   image.Rectangle
	}{
		{image.Rect(0, 0, 1200, 900), image.Pt(1200, 900), image.Pt(1300, 940), image.Rect(0, 0, 1300, 940)},
		{image.Rect(1, 1, 2, 2), image.Pt(1200, 900), image.Pt(1300, 940), image.Rect(1, 1, 3, 3)},
		{image.Rect(300, 200, 900, 700), image.Pt(1200, 900), image.Pt(600, 450), image.Rect(150, 100, 450, 350)},
	} {
		got := scaleScreenScissor(tc.rect, tc.frame.X, tc.frame.Y, tc.output.X, tc.output.Y)
		if got != tc.want {
			t.Fatalf("scale scissor %v from %v to %v = %v, want %v", tc.rect, tc.frame, tc.output, got, tc.want)
		}
	}
}

func TestNativePresentationRequiresDrawAndPropagatesSwapFailure(t *testing.T) {
	s := nativeScreenClearState{}
	query := func(w, h int) (int, int) { return w, h }
	want := errors.New("swap failed")
	swaps := 0
	swap := func() error { swaps++; return want }
	if err := s.present(query, swap); err != nil || swaps != 0 {
		t.Fatal("empty backbuffer was published")
	}
	s.cleared, s.drawableWidth, s.drawableHeight = true, 800, 600
	s.frameWidth, s.frameHeight = 800, 600
	if err := s.present(query, swap); !errors.Is(err, want) || swaps != 1 {
		t.Fatal("swap error was hidden")
	}
}
