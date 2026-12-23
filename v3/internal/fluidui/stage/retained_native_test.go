package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A frame drawn on the picture of the one before, only where they differ, is the frame drawn
// whole (#314, phase 2): hover, wheel and the clock change the galleries, and each frame is
// checked against a full drawing of it.
func TestRetainedFramesAreTheWholeFrames(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	const width, height, frames = 1040, 760, 80
	for _, scale := range []float64{1, 2} {
		for _, c := range replayCases() {
			t.Run(fmt.Sprintf("%s@%gx", c.name, scale), func(t *testing.T) {
				pw, ph := int(width*scale), int(height*scale)
				b, err := gpudraw.New(pw, ph, scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, scale, fluidui.NeutralLight(), b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app, paint := c.build()
				app.MeasureWidget = r.MeasureWidget
				app.Viewport = fluidui.Rect{W: width, H: height}
				whole, partial, nothing := 0, 0, 0
				for frame := range frames {
					x, y := float64(30+frame*37%(width-60)), float64(40+frame*53%(height-80))
					switch frame % 4 {
					case 0:
						app.PointerMove(x, y)
					case 3: // (a click: toggles, focus, menus and dialogs opening)
						app.PointerMove(x, y)
						app.PointerDown(x, y)
						app.PointerUp(x, y)
					case 1:
						app.Wheel(float64(100+frame*13%(width-200)), float64(100+frame*7%(height-200)), 0, 30)
					default:
						app.Update(time.Duration(frame) * 16 * time.Millisecond)
					}
					if err := app.Layout(app.Viewport); err != nil {
						t.Fatal(err)
					}
					b.BeginFrame()
					r.Clear()
					if paint != nil {
						paint(r)
					}
					app.DrawPrepared(r)
					report := b.EndFrame()
					switch {
					case report.Whole:
						whole++
					case len(report.Regions) > 0:
						partial++
					default:
						nothing++
					}
					if x, y, n, _ := b.VerifyFrame(); n > 0 {
						t.Fatalf("frame %d (%d regions %v) differs from the whole frame in %d bytes, first at (%d,%d)", frame, len(report.Regions), report.Regions, n, x, y)
					}
				}
				t.Logf("%d whole, %d partial, %d unchanged", whole, partial, nothing)
			})
		}
	}
}

// Game presents a retained frame drawn in part by copying only its regions: the copy is still
// the backend's picture, frame after frame.
func TestRetainedGameFramesAreThePicture(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	const width, height, scale = 900, 700, 2
	for _, c := range replayCases()[:4] {
		t.Run(c.name, func(t *testing.T) {
			b, err := gpudraw.New(width*scale, height*scale, scale, "../assets/Inter.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, width*scale, height*scale, scale, fluidui.NeutralLight(), b)
			if err != nil {
				b.Close()
				t.Fatal(err)
			}
			app, paint := c.build()
			g := &Stage{UI: app, Renderer: r, Paint: paint, Width: width, Height: height, OnDemand: true, VerifyPartial: true,
				GPUFrame: func() *gpu.Image { return b.Image() }, scaleState: scaleState{windowAnchored: true}}
			defer g.Close()
			g.UI.Viewport = fluidui.Rect{W: width, H: height}
			for frame := range 40 {
				x, y := float64(30+frame*37%(width-60)), float64(40+frame*53%(height-80))
				g.UI.PointerMove(x, y)
				if frame%4 == 3 {
					g.UI.PointerDown(x, y)
					g.UI.PointerUp(x, y)
				}
				g.Invalidate()
				g.Draw(nil)
				want, got := make([]byte, 4*width*scale*height*scale), make([]byte, 4*width*scale*height*scale)
				b.Image().ReadPixels(want)
				g.texture.ReadPixels(got)
				if x, y, n := firstDifference(got, want, width*scale, image.Rect(0, 0, width*scale, height*scale)); n > 0 {
					t.Fatalf("frame %d: the presented copy differs from the picture in %d bytes, first at (%d,%d)", frame, n, x, y)
				}
			}
			st := g.RetainedStats()
			if st.Differed != 0 || st.Verified == 0 {
				t.Fatalf("retained stats %+v", st)
			}
			t.Logf("%+v", st)
		})
	}
}

// The motion demo animates its scene every frame: each frame is still the whole frame.
func TestRetainedMotionFrames(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	const width, height, scale = 1360, 880, 1
	d, err := gallery.NewMotionDemo(fluidui.NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	b, err := gpudraw.New(width*scale, height*scale, scale, "")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, width*scale, height*scale, scale, fluidui.NeutralDark(), b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	d.UI.MeasureWidget = r.MeasureWidget
	clock := time.Duration(0)
	g := &Stage{UI: d.UI, Renderer: r, PaintPrepared: d.PaintPrepared, Width: width, Height: height, PaintOnUpdate: true,
		GPUFrame: func() *gpu.Image { return b.Image() }, UIClock: func() time.Duration { return clock }, scaleState: scaleState{windowAnchored: true}}
	defer g.Close()
	g.UI.Viewport = fluidui.Rect{W: width, H: height}
	for frame := range 240 {
		clock = time.Duration(frame) * time.Second / 60
		d.Advance(clock.Seconds())
		r.Theme = d.Theme
		g.updateComponents()
		if frame%7 == 3 {
			g.UI.PointerMove(float64(100+frame*13%1100), float64(100+frame*7%700))
		}
		g.frames++
		g.Invalidate()
		if err := g.renderFrame(); err != nil {
			t.Fatal(err)
		}
		if x, y, n, _ := b.VerifyFrame(); n > 0 {
			rec, items := b.Retained()
			for i, e := range rec.Entries {
				if float32(x) >= e.Ink[0] && float32(x) < e.Ink[2] && float32(y) >= e.Ink[1] && float32(y) < e.Ink[3] && !e.Op.Scope() && e.Op != gpudraw.OpEnd {
					t.Logf("  entry %d op %d ink %v item %+v", i, e.Op, e.Ink, items[i])
				}
			}
			t.Fatalf("frame %d differs from the whole frame in %d bytes, first at (%d,%d); %+v", frame, n, x, y, g.RetainedStats())
		}
	}
	t.Logf("%+v", g.RetainedStats())
}

// A layer drawn by a frame and then drawn into later in the same frame: the frame drawn again
// shows what the layer held each time it was drawn.
func TestRetainedFrameKeepsALayerAsItWasDrawn(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	b, err := gpudraw.New(200, 100, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	l, err := b.NewLayer(40, 40)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	layer := l.(*gpudraw.Backend)
	frame := func(shade uint8) {
		b.BeginFrame()
		b.Clear(color.NRGBA{A: 255})
		layer.Clear(color.NRGBA{R: shade, A: 255})
		_ = b.DrawLayer(layer, fluidui.Rect{W: 40, H: 40}, fluidui.Rect{X: 10, Y: 10, W: 40, H: 40})
		layer.Clear(color.NRGBA{G: shade, A: 255}) // (drawn again after the frame drew it)
		_ = b.DrawLayer(layer, fluidui.Rect{W: 40, H: 40}, fluidui.Rect{X: 100, Y: 10, W: 40, H: 40})
		b.EndFrame()
	}
	for i := range 6 {
		frame(uint8(100 + i*20))
		if x, y, n, _ := b.VerifyFrame(); n > 0 {
			t.Fatalf("frame %d differs from the whole frame in %d bytes, first at (%d,%d):%s", i, n, x, y, b.DescribeAt(x, y))
		}
		pix := make([]byte, 4*200*100)
		b.Image().ReadPixels(pix)
		if left, right := pix[4*(20*200+20):][:4], pix[4*(20*200+110):][:4]; left[0] != uint8(100+i*20) || right[1] != uint8(100+i*20) {
			t.Fatalf("frame %d shows %v and %v", i, left, right)
		}
	}
}

// A scroll area that scrolls moves its pixels and draws the rows it exposes (#314, phase 3):
// each frame is still the whole frame.
func TestRetainedScrollMovesPixels(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	const width, height = 900, 760
	cases := []struct {
		name  string
		build func() (*fluidui.UI, func(*fluidui.Renderer))
		at    [2]float64
	}{
		{"rows", func() (*fluidui.UI, func(*fluidui.Renderer)) { return scenarioRows(), nil }, [2]float64{300, 300}},
		{"scroll gallery", func() (*fluidui.UI, func(*fluidui.Renderer)) {
			return gallery.ScrollGallery(fluidui.NeutralLight())
		}, [2]float64{200, 300}},
		{"virtual grid of cards", func() (*fluidui.UI, func(*fluidui.Renderer)) { return scenarioCardGrid(), nil }, [2]float64{420, 400}},
	}
	for _, scale := range []float64{1, 2, 1.5} {
		for _, c := range cases {
			t.Run(fmt.Sprintf("%s@%gx", c.name, scale), func(t *testing.T) {
				pw, ph := int(width*scale), int(height*scale)
				b, err := gpudraw.New(pw, ph, scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, scale, fluidui.NeutralLight(), b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app, paint := c.build()
				app.MeasureWidget = r.MeasureWidget
				app.Viewport = fluidui.Rect{W: width, H: height}
				moved, steps := 0, 0
				var copied frameCopy
				defer copied.close()
				for frame := range 90 {
					dy := 37.
					if frame >= 60 {
						dy = -53
					}
					if frame%3 == 0 {
						app.Wheel(c.at[0], c.at[1], 0, dy)
					}
					app.StepScroll(1.0 / 60)
					if frame%11 == 5 {
						app.PointerMove(c.at[0]+float64(frame), c.at[1])
					}
					if err := app.Layout(app.Viewport); err != nil {
						t.Fatal(err)
					}
					b.BeginFrame()
					r.Clear()
					if paint != nil {
						paint(r)
					}
					app.DrawPrepared(r)
					report := b.EndFrame()
					moved += report.Moved
					if x, y, n := copied.check(b, report); n > 0 {
						t.Fatalf("frame %d (moved %d, regions %v): a copy taking its regions differs from the target in %d bytes, first at (%d,%d)", frame, report.Moved, report.Regions, n, x, y)
					}
					if os.Getenv("FLUIDUI_DEBUG_FRAMES") != "" {
						t.Logf("frame %d: whole %v (%s) moved %d pixels %d regions %v", frame, report.Whole, report.Why, report.Moved, report.Pixels, report.Regions)
					}
					x, y, n, s := b.VerifyFrame()
					if n > 0 {
						t.Fatalf("frame %d (moved %d, regions %v) differs from the whole frame in %d bytes, first at (%d,%d):%s", frame, report.Moved, report.Regions, n, x, y, b.DescribeAt(x, y))
					}
					if s > 0 {
						steps++
					}
				}
				t.Logf("%d scroll areas moved; %d frames differ by a step", moved, steps)
				if moved == 0 {
					t.Error("no scroll was moved")
				}
			})
		}
	}
}

// Horizontal scrolls and scroll areas within scroll areas, the inner, the outer or both
// scrolled in one frame: each frame is still the whole frame.
func TestRetainedScrollMovesNestedAndSideways(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	const width, height = 900, 700
	build := func() *fluidui.UI {
		app := fluidui.NewUI()
		add := func(w *fluidui.Widget) {
			if err := app.Add(w); err != nil {
				t.Fatal(err)
			}
		}
		add(&fluidui.Widget{ID: "side", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{X: 20, Y: 20, W: 840, H: 120}})
		for i := range 40 {
			add(&fluidui.Widget{ID: fmt.Sprintf("tile-%d", i), Parent: "side", Kind: fluidui.ButtonKind, Text: fmt.Sprintf("Tile %d", i), Bounds: fluidui.Rect{X: float64(i) * 130, Y: 10, W: 120, H: 80}})
		}
		add(&fluidui.Widget{ID: "outer", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{X: 20, Y: 160, W: 840, H: 520}})
		for i := range 30 {
			add(&fluidui.Widget{ID: fmt.Sprintf("o-%d", i), Parent: "outer", Kind: fluidui.ButtonKind, Variant: "outline", Text: fmt.Sprintf("Outer row %d", i), Bounds: fluidui.Rect{X: 8, Y: float64(i) * 40, W: 360, H: 32}})
		}
		add(&fluidui.Widget{ID: "inner", Parent: "outer", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{X: 400, Y: 20, W: 380, H: 300}})
		for i := range 30 {
			add(&fluidui.Widget{ID: fmt.Sprintf("i-%d", i), Parent: "inner", Kind: fluidui.ButtonKind, Text: fmt.Sprintf("Inner row %d", i), Bounds: fluidui.Rect{X: 8, Y: float64(i) * 36, W: 320, H: 30}})
		}
		return app
	}
	steps := []struct{ side, outer, inner float64 }{
		{37, 0, 0}, {81, 0, 0}, {81.5, 0, 0}, {40, 0, 0}, // sideways, by whole and half pixels
		{40, 0, 50}, {40, 0, 120}, // the inner alone
		{40, 60, 120}, {40, 200, 120}, // the outer alone (the inner moves with it)
		{40, 230, 30}, {40, 90, 250}, {40, 10.5, 251}, // both at once
	}
	for _, scale := range []float64{1, 2, 1.5} {
		t.Run(fmt.Sprintf("%gx", scale), func(t *testing.T) {
			pw, ph := int(width*scale), int(height*scale)
			b, err := gpudraw.New(pw, ph, scale, "../assets/Inter.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, scale, fluidui.NeutralLight(), b)
			if err != nil {
				b.Close()
				t.Fatal(err)
			}
			defer r.Close()
			app := build()
			app.MeasureWidget = r.MeasureWidget
			app.Viewport = fluidui.Rect{W: width, H: height}
			moved := 0
			var copied frameCopy
			defer copied.close()
			for frame, step := range append([]struct{ side, outer, inner float64 }{{}}, steps...) {
				for id, at := range map[string][2]float64{"side": {step.side, 0}, "outer": {0, step.outer}, "inner": {0, step.inner}} {
					if err := app.ScrollTo(id, at[0], at[1]); err != nil {
						t.Fatal(err)
					}
				}
				if err := app.Layout(app.Viewport); err != nil {
					t.Fatal(err)
				}
				b.BeginFrame()
				r.Clear()
				app.DrawPrepared(r)
				report := b.EndFrame()
				moved += report.Moved
				if x, y, n := copied.check(b, report); n > 0 {
					t.Fatalf("frame %d %+v (moved %d, regions %v): a copy taking its regions differs from the target in %d bytes, first at (%d,%d)", frame, step, report.Moved, report.Regions, n, x, y)
				}
				if x, y, n, _ := b.VerifyFrame(); n > 0 {
					t.Fatalf("frame %d %+v (moved %d, regions %v) differs from the whole frame in %d bytes, first at (%d,%d):%s", frame, step, report.Moved, report.Regions, n, x, y, b.DescribeAt(x, y))
				}
			}
			t.Logf("%d scroll areas moved", moved)
			if moved == 0 {
				t.Error("no scroll was moved")
			}
		})
	}
}

// Every part a frame would copy from the frame before is drawn again and compared with the
// copy (gpudraw check mode): the keys the widgets give cover what their drawing depends on.
func TestReusedPartsAreWhatTheyWouldDraw(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	const width, height, frames = 1040, 760, 120
	cases := append(replayCases(), replayCase{"fluidui-ish rows", func() (*fluidui.UI, func(*fluidui.Renderer)) { return scenarioRows(), nil }})
	for _, scale := range []float64{1, 2, 1.5} {
		for _, c := range cases {
			t.Run(fmt.Sprintf("%s@%gx", c.name, scale), func(t *testing.T) {
				pw, ph := int(width*scale), int(height*scale)
				b, err := gpudraw.New(pw, ph, scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, scale, fluidui.NeutralLight(), b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				b.SetReuseCheck(true)
				app, paint := c.build()
				app.MeasureWidget = r.MeasureWidget
				app.Viewport = fluidui.Rect{W: width, H: height}
				for frame := range frames {
					x, y := float64(30+frame*37%(width-60)), float64(40+frame*53%(height-80))
					switch frame % 5 {
					case 0:
						app.PointerMove(x, y)
					case 1:
						app.Wheel(x, y, 0, 40)
					case 2:
						app.PointerMove(x, y)
						app.PointerDown(x, y)
						app.PointerUp(x, y)
					case 3:
						app.KeyDown(fluidui.KeyTab, false)
					}
					app.StepScroll(1.0 / 60)
					app.Update(time.Duration(frame) * 16 * time.Millisecond)
					if err := app.Layout(app.Viewport); err != nil {
						t.Fatal(err)
					}
					b.BeginFrame()
					r.Clear()
					if paint != nil {
						paint(r)
					}
					app.DrawPrepared(r)
					b.EndFrame()
				}
				st := b.ReuseStats()
				t.Logf("%d parts checked, %d differed %v", st.Checked, st.Mismatched, st.MismatchIDs)
				if st.Mismatched > 0 {
					t.Errorf("%d parts drew otherwise than their copy: %v", st.Mismatched, st.MismatchIDs[:min(10, len(st.MismatchIDs))])
					for i := range min(4, len(st.MismatchWhy)) {
						t.Logf("  %s: %s", st.MismatchIDs[i], st.MismatchWhy[i])
					}
				}
			})
		}
	}
}

// scenarioCardGrid is a virtual grid of cards beside a fixed column, as a game library draws
// them: a shadow, a cover, a ring on the selected card and two lines of text under it.
func scenarioCardGrid() *fluidui.UI {
	items := make([]fluidui.GridItem, 80)
	for i := range items {
		items[i] = fluidui.GridItem{ID: fmt.Sprintf("card-%d", i), Data: i}
	}
	paint := func(r *fluidui.Renderer, item fluidui.GridItem, index int, b fluidui.Rect, s fluidui.GridItemState) {
		b = fluidui.Rect{X: b.X + 6, Y: b.Y + 7, W: b.W - 12, H: b.H - 7}
		cover := fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: b.H - 50}
		if s.Hovered {
			cover = fluidui.Rect{X: cover.X - 3, Y: cover.Y - 4, W: cover.W + 6, H: cover.H + 6}
		}
		r.Shadow(cover, 10, 18, color.NRGBA{0, 0, 0, 0x90})
		c := color.NRGBA{uint8(40 + index*37%200), uint8(60 + index*53%180), uint8(90 + index*71%160), 0xff}
		r.FillVerticalGradient(cover, 10, c, color.NRGBA{c.R / 3, c.G / 3, c.B / 3, 0xff})
		r.Border(cover, 10, 1, color.NRGBA{0xff, 0xff, 0xff, 0x14})
		if s.Selected {
			r.Border(fluidui.Rect{X: cover.X - 4, Y: cover.Y - 4, W: cover.W + 8, H: cover.H + 8}, 13, 2.5, color.NRGBA{0xff, 0x6a, 0x2b, 0xff})
		}
		r.Text(fluidui.Rect{X: b.X + 2, Y: b.Y + b.H - 42, W: b.W - 4, H: 20}, fmt.Sprintf("Game number %d", index), 14, 600, r.Theme.Foreground, false)
		r.Text(fluidui.Rect{X: b.X + 2, Y: b.Y + b.H - 21, W: b.W - 4, H: 18}, "Adventure", 12, 400, r.Theme.MutedForeground, false)
	}
	var grid *fluidui.VirtualGrid
	app := fluidui.NewUI()
	if err := app.AddTree(fluidui.FlexRow(
		fluidui.FlexColumn(fluidui.Text("Library").ID("brand")).ID("side").Width(fluidui.Px(160)).NoShrink(),
		fluidui.FlexColumn(
			fluidui.FlexRow(fluidui.Text("Games").ID("title").FontSize(26)).ID("head").Padding(30, 28, 14, 28),
			fluidui.FlexRow(
				fluidui.FlexColumn(
					fluidui.NewVirtualGrid(fluidui.VirtualGridOptions{
						Items: items, MinItemWidth: 188, ItemHeight: 310, Gap: 10, Label: "Games", Paint: paint,
						Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Grow: 1, Basis: fluidui.Px(0), Direction: fluidui.Column},
					}).ID("grid").Into(&grid),
				).ID("grid-box").Grow(1).Basis(fluidui.Px(0)).Padding(4, 12, 12, 28),
				fluidui.FlexColumn(fluidui.Text("Picked").ID("picked")).ID("details").Width(fluidui.Px(200)).NoShrink(),
			).ID("body").Grow(1).Basis(fluidui.Px(0)),
		).ID("main").Grow(1).Basis(fluidui.Px(0)),
	).ID("root").Fill()); err != nil {
		panic(err)
	}
	grid.Select("card-0")
	return app
}

// frameCopy is a copy of a retained backend's target that takes only what each frame reports
// changed (its regions, or all of it for a whole frame), as Stage.submitFrame copies a frame to
// the window: it is the frame only if the report names every pixel that changed.
type frameCopy struct{ img *gpu.Image }

func (c *frameCopy) close() {
	if c.img != nil {
		c.img.Dispose()
	}
}

// check copies the frame and compares the copy with the target: the bytes that differ, and
// where the first is.
func (c *frameCopy) check(b *gpudraw.Backend, report gpudraw.FrameReport) (x, y, n int) {
	target := b.Image()
	size := target.Bounds().Size()
	if c.img == nil || c.img.Bounds().Size() != size {
		c.close()
		c.img = gpu.NewImage(size.X, size.Y)
		report.Whole = true
	}
	regions := report.Regions
	if report.Whole {
		regions = []image.Rectangle{target.Bounds()}
	}
	for _, r := range regions {
		op := &gpu.DrawImageOptions{Blend: gpu.BlendCopy}
		op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
		c.img.DrawImage(target.SubImage(r).(*gpu.Image), op)
	}
	want := make([]byte, 4*size.X*size.Y)
	got := make([]byte, len(want))
	target.ReadPixels(want)
	c.img.ReadPixels(got)
	x, y = -1, -1
	for i := range want {
		if want[i] != got[i] {
			if n == 0 {
				x, y = (i/4)%size.X, (i/4)/size.X
			}
			n++
		}
	}
	return x, y, n
}
