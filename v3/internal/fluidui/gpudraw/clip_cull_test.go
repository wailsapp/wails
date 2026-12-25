package gpudraw

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

func TestClippedQuadKeepsRawInkForScrollReveal(t *testing.T) {
	b := &Backend{scale: 1, width: 400, height: 300, shared: &resources{}}
	b.clips = []clip{{box: fluidui.Rect{W: 100, H: 100}}}
	var rec Recording
	b.Record(&rec, true)
	b.Fill(fluidui.Rect{X: 20, Y: 200, W: 30, H: 20}, 4, color.NRGBA{A: 255})
	b.StopRecording()
	entry := rec.Entries[0]
	if entry.Ink != ([4]float32{}) || entry.Raw != ([4]float32{19, 199, 51, 221}) {
		t.Fatalf("clipped fill lost raw ink: %+v", entry)
	}
	if b.Stats().Primitives != 0 {
		t.Fatal("clipped fill submitted geometry")
	}
	// Retained scrolling copies raw ink into the exposed part of the viewport.
	b.frames.prev = rec
	var moved Recording
	if !b.copyRange(&moved, reuseRange{from: 0, to: 1}, [2]float64{0, -180}, false) {
		t.Fatal("could not move the retained fill")
	}
	if got := moved.Entries[0].Ink; got != ([4]float32{19, 19, 51, 41}) {
		t.Fatalf("scroll did not reveal retained fill: %v", got)
	}
}

func TestClipCullingKeepsPortalCallbacksAndLimits(t *testing.T) {
	for _, limited := range []bool{false, true} {
		b := &Backend{scale: 1, width: 400, height: 300, shared: &resources{}, dry: true}
		called := false
		draw := func() {
			b.Clip(fluidui.Rect{X: 200, Y: 200, W: 30, H: 30}, 0, func() {
				b.Clip(fluidui.Rect{W: 30, H: 30}, 0, func() {
					called = true
					b.Fill(fluidui.Rect{W: 20, H: 20}, 0, color.NRGBA{A: 255})
					b.Portal(func() {
						b.Fill(fluidui.Rect{W: 20, H: 20}, 0, color.NRGBA{A: 255})
					})
				})
			})
		}
		if limited {
			b.Limit(fluidui.Rect{X: 100, Y: 100, W: 30, H: 30}, draw)
		} else {
			draw()
		}
		want := uint64(1)
		if limited {
			want = 0
		}
		if !called || b.Stats().Primitives != want {
			t.Fatalf("limited=%v callback=%v primitives=%d, want %d", limited, called, b.Stats().Primitives, want)
		}
	}
}

func TestClipCullingIsConservativeAtEdgesAndTransforms(t *testing.T) {
	for _, tc := range []struct {
		name string
		clip clip
		box  [4]float64
		want bool
	}{
		{"outside", clip{box: fluidui.Rect{W: 20, H: 20}}, [4]float64{40, 40, 50, 50}, true},
		{"fringe", clip{box: fluidui.Rect{W: 20, H: 20}}, [4]float64{20.25, 5, 20.5, 10}, false},
		{"transformed", clip{box: fluidui.Rect{W: 20, H: 20}, inverse: [6]float64{1, 0, 0, 1, -40, -40}}, [4]float64{40, 40, 50, 50}, false},
		{"outside clip", clip{box: fluidui.Rect{W: 20, H: 20}, outside: true}, [4]float64{40, 40, 50, 50}, false},
		{"large float32 edge", clip{box: fluidui.Rect{X: 1e7, W: 20, H: 20}}, [4]float64{1e7 + 20.5, 5, 1e7 + 21, 10}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &Backend{clips: []clip{tc.clip}}
			if got := b.clipsRect(tc.box[0], tc.box[1], tc.box[2], tc.box[3]); got != tc.want {
				t.Fatalf("culled=%v, want %v", got, tc.want)
			}
		})
	}
}

func TestClippedGradientAndJointKeepRawInk(t *testing.T) {
	for _, draw := range []func(*Backend){
		func(b *Backend) {
			b.FillVerticalGradient(fluidui.Rect{X: 200, Y: 200, W: 40, H: 20}, 4, color.NRGBA{A: 255}, color.NRGBA{R: 255, A: 255})
		},
		func(b *Backend) {
			b.Line([][2]float64{{200, 200}, {210, 210}, {220, 200}}, 2, color.NRGBA{A: 255})
		},
	} {
		var raw [4]float32
		for _, clipped := range []bool{false, true} {
			b := &Backend{scale: 1, width: 400, height: 300, shared: &resources{}}
			if clipped {
				b.clips = []clip{{box: fluidui.Rect{W: 100, H: 100}}}
			}
			var rec Recording
			b.Record(&rec, true)
			draw(b)
			b.StopRecording()
			if !clipped {
				raw = rec.Entries[0].Raw
			} else if rec.Entries[0].Raw != raw || rec.Entries[0].Ink != ([4]float32{}) || b.Stats().Primitives != 0 {
				t.Fatalf("clipped geometry changed raw ink: %+v; want %v", rec.Entries[0], raw)
			}
		}
	}
}

func TestClippedCachedTextKeepsRawInkWithoutRealizingGlyphs(t *testing.T) {
	cache := testFontCache(t)
	defer cache.close()
	b := &Backend{scale: 1, width: 400, height: 300, shared: &resources{}, text: cache}
	b.clips = []clip{{box: fluidui.Rect{W: 100, H: 100}}}
	b.textInks = map[textInkKey]inkBox{
		{label: "FluidUI", size: 14, weight: 400, h: 20}: {x0: 2, y0: 2, x1: 70, y1: 18, any: true},
	}
	var rec Recording
	b.Record(&rec, false)
	b.dry = true // Exercise normal text preparation without submitting to a GPU.
	b.Text(fluidui.Rect{X: 200, Y: 200, W: 80, H: 20}, "FluidUI", 14, 400, color.NRGBA{A: 255}, false, 0)
	b.StopRecording()
	if got := rec.Entries[0]; got.Raw != ([4]float32{202, 202, 270, 218}) || got.Ink != ([4]float32{}) {
		t.Fatalf("cached text lost raw ink: %+v", got)
	}
	if len(cache.seen) != 0 || b.Stats().Primitives != 0 {
		t.Fatal("clipped cached text realised glyphs or submitted geometry")
	}
}

type cullingTextEffect struct{ calls int }

func (e *cullingTextEffect) TextUnitStyle(string, int) (fluidui.Transform, float64, bool) {
	e.calls++
	return fluidui.Transform{Y: -200}, 1, true
}

func TestTextEffectEscapesStaticGlyphBoundsWithoutCachingThem(t *testing.T) {
	b := inkBackend(t, 1)
	b.dry = true
	b.clips = []clip{{box: fluidui.Rect{W: 100, H: 100}}}
	b.InkBegin()
	effect := &cullingTextEffect{}
	b.TextWithEffect(fluidui.Rect{X: 10, Y: 210, W: 80, H: 20}, "FluidUI", 14, 400, color.NRGBA{A: 255}, false, 0, effect)
	ink := b.InkEnd()
	if effect.calls == 0 || ink.W <= 0 || ink.Y >= 100 || b.Stats().Primitives == 0 {
		t.Fatalf("effect was culled before its transform: calls=%d ink=%v primitives=%d", effect.calls, ink, b.Stats().Primitives)
	}
	if len(b.textInks) != 0 {
		t.Fatal("dynamic glyph bounds entered the static text cache")
	}
}

func TestCullingBoundsFollowNestedClipsAndPortal(t *testing.T) {
	b := &Backend{scale: 1.25}
	check := func(left, middle, right bool) {
		t.Helper()
		for i, clipped := range []bool{left, middle, right} {
			x := float64(i*50 + 10)
			if got := b.clipsRect(x, 4, x+3, 8); got != clipped {
				t.Fatalf("x=%v: clipped=%v, want %v", x, got, clipped)
			}
		}
	}
	b.Limit(fluidui.Rect{W: 70, H: 32}, func() {
		check(false, false, true)
		b.Clip(fluidui.Rect{X: 25, W: 100, H: 32}, 2, func() {
			check(true, false, true)
			b.Portal(func() { check(false, false, true) })
			check(true, false, true)
		})
		check(false, false, true)
		b.Clip(fluidui.Rect{W: 20, H: 32}, 0, func() { check(false, true, true) })
	})
	check(false, false, false)
	b.Outside(fluidui.Rect{W: 10, H: 10}, 0, func() { check(false, false, false) })
}

func TestInkWidthsDuringResize(t *testing.T) {
	for _, tc := range []struct {
		center    bool
		direction fluidui.Direction
		want      float64
	}{
		{false, fluidui.LeftToRight, 0},
		{true, fluidui.LeftToRight, 88},
		{false, fluidui.RightToLeft, 88},
		{true, fluidui.RightToLeft, 88},
	} {
		key := textInkKey{center: tc.center, direction: tc.direction, w: 88}
		key.normalizeWidth()
		if key.w != tc.want {
			t.Fatalf("center=%v direction=%v: got width %v, want %v", tc.center, tc.direction, key.w, tc.want)
		}
	}
}
