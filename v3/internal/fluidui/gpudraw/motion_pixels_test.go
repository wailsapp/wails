//go:build gpu_pixels

package gpudraw

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/damage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func TestCompositionWipeMasks(t *testing.T) {
	for _, shape := range []animations.WipeShape{animations.WipeRect, animations.WipeCircle, animations.WipeClock} {
		b, err := New(64, 64, 1, "../assets/Inter.ttf")
		if err != nil {
			t.Fatal(err)
		}
		box := fluidui.Rect{W: 64, H: 64}
		wipe := &animations.Wipe{Shape: shape, Progress: .5, OriginX: .5, OriginY: .5}
		b.Clear(color.NRGBA{})
		b.Compose(box, fluidui.Composition{Opacity: 1, Wipe: wipe}, func() {
			b.Fill(box, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		})
		pixels := textImagePixels(b.Image())
		alpha := func(x, y int) uint8 { return pixels[(y*64+x)*4+3] }
		switch shape {
		case animations.WipeRect:
			if alpha(8, 32) < 200 {
				t.Fatalf("rect wipe hid the made half: %d", alpha(8, 32))
			}
			if alpha(56, 32) > 16 {
				t.Fatalf("rect wipe showed the hidden half: %d", alpha(56, 32))
			}
		case animations.WipeCircle:
			if alpha(32, 32) < 200 {
				t.Fatalf("circle wipe hid its center: %d", alpha(32, 32))
			}
			if alpha(2, 2) > 16 {
				t.Fatalf("circle wipe showed a corner: %d", alpha(2, 2))
			}
		case animations.WipeClock:
			if alpha(56, 56) < 200 {
				t.Fatalf("clock wipe hid the revealed quadrant: %d", alpha(56, 56))
			}
			if alpha(6, 6) > 16 {
				t.Fatalf("clock wipe showed the hidden quadrant: %d", alpha(6, 6))
			}
		}
		if b.Stats().TextureUploads != 0 {
			t.Fatal("wipe uploaded a CPU texture")
		}
		b.Close()
	}
}

type translateTextEffect struct {
	x, y    float64
	opacity float64
}

func (e translateTextEffect) TextUnitStyle(string, int) (fluidui.Transform, float64, bool) {
	return fluidui.Transform{X: e.x, Y: e.y}, e.opacity, true
}

func glyphBounds(pixels []byte, width, height int) (minX, minY, maxX, maxY, maxAlpha int) {
	minX, minY = width, height
	maxX, maxY = -1, -1
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			a := int(pixels[(y*width+x)*4+3])
			if a > maxAlpha {
				maxAlpha = a
			}
			if a == 0 {
				continue
			}
			minX, minY, maxX, maxY = min(minX, x), min(minY, y), max(maxX, x), max(maxY, y)
		}
	}
	return
}

// A window records each frame dry and replays it, so text with an effect has to be an entry
// of the recording: without one it was measured and never drawn, and animated text was blank.
func TestTextEffectSurvivesARecordedFrame(t *testing.T) {
	b, err := New(220, 64, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 220, 64, 1, fluidui.NeutralDark(), b)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	box := fluidui.Rect{W: 220, H: 64}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	recorded := func(effect fluidui.TextEffect) (*Recording, []byte) {
		rec := &Recording{}
		b.Clear(color.NRGBA{})
		r.Flush()
		b.Record(rec, true)
		r.WithTextEffect(effect, func() { r.Text(box, "Motion", 34, 700, white, false) })
		r.Flush()
		b.StopRecording()
		b.Replay(rec)
		r.Flush()
		return rec, textImagePixels(b.Image())
	}
	first, pixels := recorded(translateTextEffect{x: 20, opacity: 1})
	left, _, right, _, alpha := glyphBounds(pixels, 220, 64)
	if right < 0 || alpha < 200 {
		t.Fatal("text with an effect was recorded and not drawn")
	}
	second, moved := recorded(translateTextEffect{x: 40, opacity: 1})
	if movedLeft, _, _, _, _ := glyphBounds(moved, 220, 64); movedLeft-left < 18 || movedLeft-left > 22 {
		t.Fatalf("the replay moved the glyphs %d, want about 20 (left %d, right %d)", movedLeft-left, left, right)
	}
	if len(first.Entries) == 0 || len(second.Entries) != len(first.Entries) {
		t.Fatalf("entries = %d and %d", len(first.Entries), len(second.Entries))
	}
	last := len(first.Entries) - 1
	if first.Entries[last].Hash == second.Entries[last].Hash {
		t.Fatal("two frames with different styles hash alike, so the second would not be drawn")
	}
	if ink := second.Entries[last].Ink; ink[2] <= ink[0] {
		t.Fatal("the entry has no ink, so a frame would not redraw over it")
	}
}

// Redrawing one region makes the destination a part of the target. The vertex stage places
// the particles itself, so they have to land where they do in a whole frame.
func TestParticlesStayPutInAPartialReplay(t *testing.T) {
	b, err := New(320, 240, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 240, 1, fluidui.NeutralDark(), b)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	bounds := fluidui.Rect{X: 40, Y: 30, W: 240, H: 180}
	field := fluidui.MotionField{Shape: "wails", Count: 4000, Time: 3}
	rec := &Recording{}
	b.Clear(color.NRGBA{})
	r.Flush()
	b.Record(rec, true)
	r.MotionField(bounds, field)
	r.Flush()
	b.StopRecording()
	b.Replay(rec)
	r.Flush()
	whole := textImagePixels(b.Image())
	b.Clear(color.NRGBA{})
	r.Flush()
	region := damage.Rect{X0: 40, Y0: 30, X1: 280, Y1: 210}
	b.ReplayRegions(rec, rec.Items(nil), []damage.Rect{region})
	r.Flush()
	part := textImagePixels(b.Image())
	different := 0
	for i := range whole {
		if whole[i] != part[i] {
			different++
		}
	}
	if different > len(whole)/1000 {
		t.Fatalf("%d of %d bytes differ between the whole frame and the region", different, len(whole))
	}
}

func TestTextMotionMovesGlyphsOnGPU(t *testing.T) {
	b, err := New(220, 64, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 220, 64, 1, fluidui.NeutralDark(), b)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	box := fluidui.Rect{W: 220, H: 64}
	draw := func(effect fluidui.TextEffect) []byte {
		b.Clear(color.NRGBA{})
		if effect == nil {
			r.Text(box, "Motion", 34, 700, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, false)
		} else {
			r.WithTextEffect(effect, func() {
				r.Text(box, "Motion", 34, 700, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, false)
			})
		}
		r.Flush()
		return textImagePixels(b.Image())
	}
	plain := draw(nil)
	plainMin, _, plainMax, _, plainAlpha := glyphBounds(plain, 220, 64)
	if plainMax < 0 || plainAlpha < 200 {
		t.Fatal("ordinary text did not paint")
	}
	moved := draw(translateTextEffect{x: 20, opacity: 1})
	movedMin, _, movedMax, _, _ := glyphBounds(moved, 220, 64)
	if movedMin-plainMin < 18 || movedMin-plainMin > 22 {
		t.Fatalf("glyph translation = %d, want about 20 (plain min %d, moved min %d)", movedMin-plainMin, plainMin, movedMin)
	}
	if movedMax < plainMin+80 {
		t.Fatal("moved text lost its run")
	}

	half := draw(translateTextEffect{opacity: .5})
	if _, _, _, _, alpha := glyphBounds(half, 220, 64); alpha > plainAlpha/2+8 || alpha < plainAlpha/2-8 {
		t.Fatalf("glyph opacity max = %d, want about %d", alpha, plainAlpha/2)
	}
}

func TestCompositionFilters(t *testing.T) {
	b, err := New(64, 64, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	box := fluidui.Rect{W: 64, H: 64}
	pixel := func(x, y int) [4]uint8 {
		pixels := textImagePixels(b.Image())
		o := (y*64 + x) * 4
		return [4]uint8{pixels[o], pixels[o+1], pixels[o+2], pixels[o+3]}
	}
	b.Clear(color.NRGBA{})
	b.Compose(box, fluidui.Composition{
		Opacity: 1,
		Filter:  fluidui.Filter{}.WithSaturation(0),
	}, func() { b.Fill(box, 0, color.NRGBA{R: 255, A: 255}) })
	got := pixel(32, 32)
	if got[0] != got[1] || got[1] != got[2] || got[3] < 250 {
		t.Fatalf("grayscale filter = %v", got)
	}

	b.Clear(color.NRGBA{})
	b.Compose(box, fluidui.Composition{
		Opacity: 1,
		Filter:  fluidui.Filter{}.WithBrightness(.5),
	}, func() { b.Fill(box, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255}) })
	got = pixel(32, 32)
	if got[0] < 125 || got[0] > 130 || got[3] < 250 {
		t.Fatalf("brightness filter = %v", got)
	}

	b.Clear(color.NRGBA{})
	b.Compose(box, fluidui.Composition{
		Opacity: 1,
		Filter:  fluidui.Filter{}.WithBlur(6),
	}, func() { b.Fill(fluidui.Rect{W: 32, H: 64}, 0, color.NRGBA{R: 255, A: 255}) })
	edge := pixel(36, 32)
	inside := pixel(8, 32)
	if edge[3] == 0 || edge[3] == 255 {
		t.Fatalf("blur did not feather the edge: edge=%v", edge)
	}
	if inside[3] < 250 {
		t.Fatalf("blur erased the interior: %v", inside)
	}
}
