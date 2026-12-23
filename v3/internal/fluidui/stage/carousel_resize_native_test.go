package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"testing"
)

type carouselResizeNativeFixture struct {
	game     *Stage
	field    *fluidui.Widget
	changes  []int
	scale    float64
	vertical bool
}

// This runs in the native graphics context with real renderer replacement. It
// verifies logical input and layout, without reading back the GPU framebuffer
// or claiming that it drove a physical desktop window resize.
func TestCarouselResizeNativeCancelsStaleDrag(t *testing.T) {
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			for _, vertical := range []bool{false, true} {
				t.Run(fmt.Sprintf("dark-%t/%gx/vertical-%t", theme.Dark, scale, vertical), func(t *testing.T) {
					f := newCarouselResizeNativeGame(t, theme, scale, vertical)
					f.checkDrag(t)
				})
			}
		}
	}
}

func newCarouselResizeNativeGame(t *testing.T, theme fluidui.Theme, scale float64, vertical bool) *carouselResizeNativeFixture {
	t.Helper()
	g, _, _ := newScaleNativeTestGame(t, 480, 360)
	g.Paint = nil
	g.RenderScale = scale
	g.Renderer.Theme = theme
	create := g.ResizeRendererWithScale
	g.ResizeRendererWithScale = func(width, height int, density float64) (*fluidui.Renderer, error) {
		r, err := create(width, height, density)
		if err == nil {
			r.Theme = theme
		}
		return r, err
	}
	f := &carouselResizeNativeFixture{game: g, scale: scale, vertical: vertical}
	widgets := []*fluidui.Widget{
		{ID: "root", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100), Padding: fluidui.AllEdges(48)}},
		{ID: "carousel", Parent: "root", Kind: fluidui.CarouselKind,
			Flex:     &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)},
			Carousel: &fluidui.CarouselOptions{Index: 1, Gap: 24, Vertical: vertical, ReducedMotion: true},
			OnEvent: func(e fluidui.Event) {
				if e.Type == fluidui.Change {
					f.changes = append(f.changes, e.Value.(fluidui.CarouselState).Index)
				}
			}},
		{ID: "first", Parent: "carousel", Kind: fluidui.FlexKind},
		{ID: "second", Parent: "carousel", Kind: fluidui.FlexKind},
		{ID: "third", Parent: "carousel", Kind: fluidui.FlexKind},
		{ID: "input", Parent: "second", Kind: fluidui.InputKind, Text: "retained",
			Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(12), Top: fluidui.Px(12), Width: fluidui.Px(160), Height: fluidui.Px(32)}},
	}
	for _, w := range widgets {
		if err := g.UI.Add(w); err != nil {
			t.Fatal(err)
		}
	}

	g.layout(480, 360)
	g.layout(480, 360)
	if g.layoutError != nil {
		t.Fatal(g.layoutError)
	}
	g.Draw(nil)
	f.field = widgets[len(widgets)-1]
	f.editInput(t, "!")
	if f.field.Text != "retained!" {
		t.Fatalf("initial input did not edit retained widget: %q", f.field.Text)
	}
	return f
}

func (f *carouselResizeNativeFixture) checkDrag(t *testing.T) {
	t.Helper()
	g := f.game
	x, y, endX, endY := carouselResizeNativeDragPoints(t, g, f.vertical)
	g.UI.PointerDown(x, y)
	g.UI.PointerMove(endX, endY)
	g.Invalidate()
	g.Draw(nil)
	owner, _ := g.UI.Bounds("carousel")
	dragged, _ := g.UI.Bounds("second")
	if dragged == owner {
		t.Fatal("test pointer did not begin a visible carousel drag")
	}
	old := g.Renderer

	g.layout(360, 280)
	g.layout(360, 280)
	if g.layoutError != nil {
		t.Fatal(g.layoutError)
	}
	if g.Renderer == old || g.UI.Viewport != (fluidui.Rect{W: 360, H: 280}) || g.GPUFrame().Bounds().Size() != image.Pt(int(360*f.scale), int(280*f.scale)) {
		t.Fatal("Game did not replace its native surface and commit the logical viewport")
	}
	g.UI.PointerUp(endX, endY)
	state, err := g.UI.CarouselState("carousel")
	if err != nil || state.Index != 1 || state.Count != 3 || len(f.changes) != 0 {
		t.Fatalf("stale release selected another slide: state=%+v changes=%v error=%v", state, f.changes, err)
	}
	owner, _ = g.UI.Bounds("carousel")
	selected, _ := g.UI.Bounds("second")
	if selected != owner || owner != (fluidui.Rect{X: 48, Y: 48, W: 264, H: 184}) || f.field.Text != "retained!" {
		t.Fatalf("resize kept a drag offset, failed to reflow, or lost child state: owner=%+v selected=%+v text=%q", owner, selected, f.field.Text)
	}
	g.Draw(nil)
	x, y, endX, endY = carouselResizeNativeDragPoints(t, g, f.vertical)
	g.UI.PointerDown(x, y)
	// A fresh short swipe has velocity; zero elapsed time intentionally has
	// none and would select the nearer current snap under momentum rules.
	g.UI.AnimationTime = .05
	g.UI.PointerMove(endX, endY)
	g.UI.AnimationTime = .10
	g.UI.PointerUp(endX, endY)
	state, err = g.UI.CarouselState("carousel")
	if err != nil || state.Index != 2 || len(f.changes) != 1 || f.changes[0] != 2 {
		t.Fatalf("fresh drag after resize failed: state=%+v changes=%v error=%v", state, f.changes, err)
	}
	if err := g.UI.CarouselPrevious("carousel"); err != nil {
		t.Fatal(err)
	}
	f.editInput(t, "?")
	if f.field.Text != "retained!?" {
		t.Fatalf("resized carousel replaced or detached its input widget: %q", f.field.Text)
	}
	g.Invalidate()
	g.Draw(nil)
	if g.layoutError != nil {
		t.Fatal(g.layoutError)
	}
}

func carouselResizeNativeDragPoints(t *testing.T, g *Stage, vertical bool) (x, y, endX, endY float64) {
	t.Helper()
	b, ok := g.UI.Bounds("carousel")
	if !ok {
		t.Fatal("missing carousel bounds")
	}
	x, y = b.X+b.W*.8, b.Y+b.H*.5
	endX, endY = x-80, y
	if vertical {
		x, y = b.X+b.W*.5, b.Y+b.H*.8
		endX, endY = x, y-80
	}
	return
}

func (f *carouselResizeNativeFixture) editInput(t *testing.T, text string) {
	t.Helper()
	app := f.game.UI
	b, ok := app.Bounds("input")
	if !ok {
		t.Fatal("missing retained input")
	}
	x, y := b.X+b.W/2, b.Y+b.H/2
	app.PointerMove(x, y)
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	app.KeyDown(fluidui.KeyEnd, false)
	app.TextInput(text)
}
