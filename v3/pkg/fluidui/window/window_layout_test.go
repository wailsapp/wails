//go:build (windows || (darwin && !ios && cgo) || (linux && !android && !gtk3 && (cgo || purego || fluidui))) && !server

package window

import (
	"errors"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Layout tests require no native Cairo installation or GPU context.
type layoutBackend struct{ uihost.Backend[fluidui.Rect] }

func (*layoutBackend) Close()            {}
func (*layoutBackend) Clear(color.Color) {}

type layoutCounter struct {
	calls int
	size  fluidui.ElementSize
}

func (*layoutCounter) Measure(fluidui.ElementConstraints) fluidui.ElementSize {
	return fluidui.ElementSize{Width: 100, Height: 30}
}
func (c *layoutCounter) Layout(size fluidui.ElementSize)                   { c.calls++; c.size = size }
func (*layoutCounter) Paint(*fluidui.Renderer, fluidui.CustomPaintContext) {}

func newLayoutCounterUI(t *testing.T) (*fluidui.UI, *layoutCounter, *fluidui.Widget) {
	t.Helper()
	app, counter := fluidui.NewUI(), &layoutCounter{}
	element := fluidui.NewCustomElement(counter, fluidui.CustomElementOptions{}).ID("layout-counter").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(100), Height: fluidui.Px(30)})
	if err := app.AddTree(element); err != nil {
		t.Fatal(err)
	}
	return app, counter, element.Widget
}

func newViewLayoutTest(t *testing.T) (*viewGame, *layoutCounter, *fluidui.Widget) {
	t.Helper()
	app, counter, widget := newLayoutCounterUI(t)
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 240, 1, fluidui.NeutralLight(), &layoutBackend{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(renderer.Close)
	g := &viewGame{Stage: &stage.Stage{UI: app, Renderer: renderer, Width: 320, Height: 240, PaintOnDemand: true}, view: &View{UI: app, Theme: fluidui.NeutralLight()}}
	g.ResizeRenderer = func(int, int) (*fluidui.Renderer, error) { return renderer, nil }
	// Preserve eager initial layout and the first engine preparation.
	if err := g.layout(); err != nil {
		t.Fatal(err)
	}
	var hosted gpu.Game = g
	hosted.Layout(320, 240)
	counter.calls = 0
	return g, counter, widget
}

func TestHostedResizePreparesApplicationGeometryOnce(t *testing.T) {
	g, counter, widget := newViewLayoutTest(t)
	callbacks := 0
	g.view.Layout = func(w, h int) error {
		callbacks++
		if counter.calls != 0 {
			t.Fatal("shared layout ran before application geometry")
		}
		if g.UI.Viewport != (fluidui.Rect{W: float64(w), H: float64(h)}) {
			t.Fatal("callback saw old viewport")
		}
		widget.Flex.Width = fluidui.Px(float64(w) / 2)
		return nil
	}
	var hosted gpu.Game = g
	hosted.Layout(640, 480)
	if callbacks != 1 || counter.calls != 1 || counter.size.Width != 320 {
		t.Fatalf("callbacks=%d layouts=%d size=%+v", callbacks, counter.calls, counter.size)
	}
	if g.tick() {
		t.Fatal("resize triggered another Tick invalidation")
	}
	hosted.Layout(640, 480)
	if callbacks != 1 || counter.calls != 1 {
		t.Fatalf("unchanged size repeated work: callbacks=%d layouts=%d", callbacks, counter.calls)
	}
}

func TestHostedLayoutPreservesUpdateInvalidationAndCurrentUI(t *testing.T) {
	g, counter, widget := newViewLayoutTest(t)
	g.view.Update = func() bool { widget.Flex.Width = fluidui.Px(175); return true }
	if !g.tick() {
		t.Fatal("application change lost invalidation")
	}
	g.Invalidate()
	g.Layout(320, 240)
	if counter.calls != 1 || counter.size.Width != 175 {
		t.Fatalf("application geometry not laid out: %+v", counter)
	}
	replacement, next, _ := newLayoutCounterUI(t)
	g.UI = replacement
	g.Invalidate()
	g.Layout(320, 240)
	if next.calls != 1 || counter.calls != 1 {
		t.Fatalf("replacement layouts=%d old=%d", next.calls, counter.calls)
	}
}

func TestHostedLayoutErrorStopsBeforeResizeAndReachesUpdate(t *testing.T) {
	g, counter, _ := newViewLayoutTest(t)
	failure, calls := errors.New("application layout failed"), 0
	g.view.Layout = func(int, int) error { calls++; return failure }
	w, h := g.Layout(640, 480)
	if w != 320 || h != 240 || counter.calls != 0 {
		t.Fatalf("failed callback prepared layout: %dx%d calls=%d", w, h, counter.calls)
	}
	if err := g.Update(); !errors.Is(err, failure) {
		t.Fatalf("Update error=%v", err)
	}
	g.Layout(640, 480)
	if calls != 1 {
		t.Fatal("failed callback was retried")
	}
	g.Renderer.Clear()
	if !g.Renderer.GPU() {
		t.Fatal("callback failure closed the owned renderer")
	}
}

func TestHostedInitialLayoutCallbackAndFailure(t *testing.T) {
	g, counter, widget := newViewLayoutTest(t)
	calls := 0
	g.view.Layout = func(w, h int) error { calls++; widget.Flex.Width = fluidui.Px(float64(w) / 2); return nil }
	if err := g.layout(); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || counter.calls != 1 || counter.size.Width != 160 {
		t.Fatalf("initial callback=%d layouts=%d size=%+v", calls, counter.calls, counter.size)
	}
	failure := errors.New("initial geometry failed")
	g.view.Layout = func(int, int) error { return failure }
	if err := g.layout(); !errors.Is(err, failure) {
		t.Fatalf("initial layout error=%v", err)
	}
	if counter.calls != 1 {
		t.Fatal("initial callback failure ran shared layout")
	}
}

func TestNextFrameDelayKeepsTheDisplayForWhatIsMoving(t *testing.T) {
	g, _, _ := newViewLayoutTest(t)
	g.quietFrames = 2
	g.invalidateRequested.Store(true)
	if got := g.NextFrameDelay(); got != 0 {
		t.Fatalf("an invalidated view waits %v", got)
	}
	g.invalidateRequested.Store(false)
	g.quietFrames = 1
	if got := g.NextFrameDelay(); got != 0 {
		t.Fatalf("a view that just painted waits %v", got)
	}
}

func TestQuietViewsPollWhateverTheDisplayCanDo(t *testing.T) {
	view := &View{}
	if got := view.quietDelay(false); got >= 0 {
		t.Fatalf("a settled view asks for frames: %v", got)
	}
	if got := view.quietDelay(true); got != pollDelay() {
		t.Fatalf("pending work that paints nothing waits %v", got)
	}
	view.Update = func() bool { return false }
	if got := view.quietDelay(false); got != pollDelay() {
		t.Fatalf("an Update with no deadline waits %v", got)
	}
	view.NextUpdate = func() time.Duration { return 0 }
	if got := view.quietDelay(false); got != pollDelay() {
		t.Fatalf("a NextUpdate of zero that painted nothing waits %v", got)
	}
	view.NextUpdate = func() time.Duration { return time.Minute }
	if got := view.quietDelay(false); got != time.Minute {
		t.Fatalf("a deadline became %v", got)
	}
	view.NextUpdate = func() time.Duration { return -1 }
	if got := view.quietDelay(false); got >= 0 {
		t.Fatalf("a view waiting for input became %v", got)
	}
}

// Anchoring the window to its top-left corner is best-effort: when the X server
// cannot be reached, the shared layout must still run.
func TestHostedResizeLaysOutWhenAnchoringFails(t *testing.T) {
	t.Setenv("DISPLAY", ":65000")
	g, counter, _ := newViewLayoutTest(t)
	var hosted gpu.Game = g
	hosted.Layout(640, 480)
	if counter.calls != 1 {
		t.Fatalf("layouts=%d after a resize, want 1", counter.calls)
	}
}
