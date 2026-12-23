package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// What recording costs the CPU (#314, phase 1: under 10% of a frame), measured without the
// noise of the GPU and of a loaded machine's clock: each gallery's frame is drawn many times
// over (testing.Benchmark) with nothing submitted to the GPU (gpudraw.Backend.Dry), plainly,
// while it is recorded, and recorded without drawing as a retained frame is. It prints and
// checks nothing; run it with FLUIDUI_FRAME_SCENARIOS=1.
func TestRecordingCost(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" || os.Getenv("FLUIDUI_FRAME_SCENARIOS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 FLUIDUI_FRAME_SCENARIOS=1 to measure")
	}
	const width, height, scale = scenarioWidth, scenarioHeight, scenarioScale
	for _, c := range replayCases() {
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
		}
		draw()
		var frame, again gpudraw.Recording
		b.Record(&frame, true)
		draw()
		b.StopRecording()
		// a frame drawn, and the same frame drawn while it is recorded (nothing submitted to
		// the GPU in either: Dry); and recorded without drawing, as retained frames are
		plain := testing.Benchmark(func(tb *testing.B) {
			for range tb.N {
				b.Dry(draw)
			}
		}).NsPerOp()
		drawing := testing.Benchmark(func(tb *testing.B) {
			for range tb.N {
				b.Record(&again, false)
				b.Dry(draw)
				b.StopRecording()
			}
		}).NsPerOp()
		dry := testing.Benchmark(func(tb *testing.B) {
			for range tb.N {
				b.Record(&again, true)
				draw()
				b.StopRecording()
			}
		}).NsPerOp()
		pct := func(v int64) float64 { return 100 * (float64(v)/float64(plain) - 1) }
		t.Logf("%-16s %4d entries  a frame %7.0fµs  recorded drawing %7.0fµs (%+.1f%%)  recorded without drawing %7.0fµs (%+.1f%%)",
			c.name, len(frame.Entries), float64(plain)/1e3, float64(drawing)/1e3, pct(drawing), float64(dry)/1e3, pct(dry))
		r.Close()
	}
}
