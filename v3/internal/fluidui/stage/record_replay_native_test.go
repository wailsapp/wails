package stage

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type replayCase struct {
	name  string
	build func() (*fluidui.UI, func(*fluidui.Renderer))
}

func replayCases() []replayCase {
	light, dark := fluidui.NeutralLight(), fluidui.NeutralDark()
	return []replayCase{
		{"variety", func() (*fluidui.UI, func(*fluidui.Renderer)) { return gallery.VarietyGallery(light) }},
		{"flex", func() (*fluidui.UI, func(*fluidui.Renderer)) { return gallery.FlexGallery(dark) }},
		{"overlays", func() (*fluidui.UI, func(*fluidui.Renderer)) { return gallery.OverlaysGallery(light, true) }},
		{"menus", func() (*fluidui.UI, func(*fluidui.Renderer)) { return gallery.MenuGallery(dark) }},
		{"scroll", func() (*fluidui.UI, func(*fluidui.Renderer)) { return gallery.ScrollGallery(light) }},
		{"media", func() (*fluidui.UI, func(*fluidui.Renderer)) { return gallery.MediaGallery(dark) }},
		{"content", func() (*fluidui.UI, func(*fluidui.Renderer)) { return gallery.ContentGallery(light) }},
		{"calendar", func() (*fluidui.UI, func(*fluidui.Renderer)) { return gallery.CalendarGallery(light) }},
		{"color picker", func() (*fluidui.UI, func(*fluidui.Renderer)) { return gallery.ColorPickerGallery(dark) }},
		{"rows", func() (*fluidui.UI, func(*fluidui.Renderer)) { return scenarioRows(), nil }},
		{"fluidui workspace", func() (*fluidui.UI, func(*fluidui.Renderer)) { return fluiduiWorkspace(), nil }},
	}
}

// A frame recorded without drawing and replayed is the frame drawn (#314, phase 1).
func TestRecordedFrameReplaysToTheSamePixels(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	const width, height = 1040, 760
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
				draw := func() {
					r.Clear()
					if paint != nil {
						paint(r)
					}
					if err := app.Layout(fluidui.Rect{W: width, H: height}); err != nil {
						t.Fatal(err)
					}
					app.DrawPrepared(r)
				}
				read := func() []byte {
					pix := make([]byte, 4*pw*ph)
					b.Image().ReadPixels(pix)
					return pix
				}
				draw() // (glyphs, icons and textures: the frames compared below find them cached)
				draw()
				want := read()

				var rec gpudraw.Recording
				b.Clear(color.NRGBA{R: 255, B: 255, A: 255})
				b.Record(&rec, true)
				draw()
				b.StopRecording()
				if got := read(); !bytes.Equal(got[:4], []byte{255, 0, 255, 255}) {
					t.Fatalf("a dry recording drew: first pixel %v", got[:4])
				}
				if len(rec.Entries) < 10 {
					t.Fatalf("only %d entries recorded", len(rec.Entries))
				}
				b.Replay(&rec)
				if x, y, n := firstDifference(read(), want, pw, b.Image().Bounds()); n > 0 {
					t.Fatalf("the replay of %d entries differs from the frame drawn in %d bytes, first at (%d,%d)", len(rec.Entries), n, x, y)
				}

				var drawn gpudraw.Recording
				b.Clear(color.NRGBA{R: 255, B: 255, A: 255})
				b.Record(&drawn, false)
				draw()
				b.StopRecording()
				if x, y, n := firstDifference(read(), want, pw, b.Image().Bounds()); n > 0 {
					t.Fatalf("the frame drawn while recording differs in %d bytes, first at (%d,%d)", n, x, y)
				}
				if len(drawn.Entries) != len(rec.Entries) {
					t.Fatalf("dry and drawn recordings differ: %d and %d entries", len(rec.Entries), len(drawn.Entries))
				}
				for i := range rec.Entries {
					if rec.Entries[i].Hash != drawn.Entries[i].Hash || rec.Entries[i].Ink != drawn.Entries[i].Ink {
						t.Fatalf("entry %d (op %d) differs between the dry and the drawn recording", i, rec.Entries[i].Op)
					}
				}
			})
		}
	}
}

// What recording adds to the CPU time of a frame (#314, phase 1: under 10%): the CPU the
// drawing thread spends, over blocks of frames drawn each way in turn (the wall time of a draw
// also waits for the render thread, which is not the frame's CPU). It prints and checks
// nothing; run it with FLUIDUI_FRAME_SCENARIOS=1.
func TestRecordingOverhead(t *testing.T) {
	if !hasThreadCPU {
		t.Skip("thread CPU clock unavailable on this platform")
	}
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" || os.Getenv("FLUIDUI_FRAME_SCENARIOS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 FLUIDUI_FRAME_SCENARIOS=1 to measure")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const width, height, scale, frames, blocks = scenarioWidth, scenarioHeight, scenarioScale, 30, 20
	for _, c := range replayCases() {
		pw, ph := width*scale, height*scale
		b, err := gpudraw.New(pw, ph, scale, "../assets/Inter.ttf")
		if err != nil {
			t.Fatal(err)
		}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, scale, fluidui.NeutralLight(), b)
		if err != nil {
			b.Close()
			t.Fatal(err)
		}
		app, paint := c.build()
		app.MeasureWidget = r.MeasureWidget
		app.Viewport = fluidui.Rect{W: width, H: height}
		if err := app.Layout(app.Viewport); err != nil {
			t.Fatal(err)
		}
		draw := func() {
			r.Clear()
			if paint != nil {
				paint(r)
			}
			app.DrawPrepared(r)
			b.Flush()
		}
		var rec gpudraw.Recording
		frame := func(mode int) {
			switch mode {
			case 1:
				b.Record(&rec, false)
				draw()
				b.StopRecording()
			case 2:
				b.Record(&rec, true)
				draw()
				b.StopRecording()
				b.Replay(&rec)
				b.Flush()
			default:
				draw()
			}
			pix := make([]byte, 4)
			b.Image().SubImage(image.Rect(0, 0, 1, 1)).(*gpu.Image).ReadPixels(pix) // (one frame at a time)
		}
		// each way in turn, ABC CBA, and each block compared with the plain one beside it: the
		// machine's load changes from block to block, the median of the ratios does not follow it
		var spent [3][]time.Duration
		for i := range blocks {
			modes := [3]int{0, 1, 2}
			if i%2 == 1 {
				modes = [3]int{2, 1, 0}
			}
			for _, m := range modes {
				before := threadCPU()
				for range frames {
					frame(m)
				}
				spent[m] = append(spent[m], threadCPU()-before)
			}
		}
		per := func(m int) time.Duration {
			s := slices.Clone(spent[m])
			slices.Sort(s)
			return (s[len(s)/2] / frames).Round(time.Microsecond)
		}
		pct := func(m int) float64 {
			var ratios []float64
			for i := range spent[m] {
				ratios = append(ratios, float64(spent[m][i])/float64(spent[0][i]))
			}
			slices.Sort(ratios)
			return 100 * (ratios[len(ratios)/2] - 1)
		}
		t.Logf("%-16s %5d entries  CPU a frame %8v  recording %8v (%+.1f%%)  recorded dry, all replayed %8v (%+.1f%%; production replays regions only)", c.name, len(rec.Entries), per(0), per(1), pct(1), per(2), pct(2))
		r.Close()
	}
}
