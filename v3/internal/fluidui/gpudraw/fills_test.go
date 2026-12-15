package gpudraw

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

func TestConsecutiveFillsOfOneColourAreOneEntry(t *testing.T) {
	b := &Backend{scale: 2, width: 400, height: 300, shared: &resources{}}
	var rec Recording
	b.Record(&rec, true)
	grey, white := color.NRGBA{156, 156, 156, 255}, color.NRGBA{255, 255, 255, 255}
	b.Fill(fluidui.Rect{W: 100, H: 100}, 0, white)
	for i := range 10 {
		b.Fill(fluidui.Rect{X: float64(i) * 6, W: 6, H: 6}, 0, grey)
	}
	b.Fill(fluidui.Rect{X: 90, W: 6, H: 6}, 2, grey) // (another radius: another entry)
	b.StopRecording()
	if len(rec.Entries) != 3 || rec.Entries[1].Op != OpFills || rec.Entries[1].pts[1]-rec.Entries[1].pts[0] != 10 {
		t.Fatalf("entries %d: %+v", len(rec.Entries), rec.Entries)
	}
	if ink := rec.Entries[1].Ink; ink[0] != 0 || ink[2] < 120 {
		t.Fatalf("a run's ink %v is not the union of its fills'", ink)
	}
	// a run hashes as a recording of the same fills does, whatever it was built from
	if h := rec.hash(&rec.Entries[1], [2]float64{}); h != rec.Entries[1].Hash {
		t.Fatalf("hash %x, built %x", h, rec.Entries[1].Hash)
	}
}

// BenchmarkFills draws a checkerboard (the colour picker's: 829 fills on a background) plainly and while it is
// recorded, without drawing (dry): the difference is what recording costs a fill.
func BenchmarkFills(b *testing.B) {
	for _, recording := range []bool{false, true} {
		name := "plain"
		if recording {
			name = "recorded"
		}
		b.Run(name, func(b *testing.B) {
			k := &Backend{scale: 2, width: 2720, height: 1760, shared: &resources{}}
			grey, white := color.NRGBA{156, 156, 156, 255}, color.NRGBA{255, 255, 255, 255}
			var rec Recording
			for range b.N {
				k.dry = true
				if recording {
					k.Record(&rec, true)
				}
				k.Fill(fluidui.Rect{X: 10, Y: 10, W: 276, H: 216}, 0, white)
				for y := range 36 {
					for x := range 46 {
						if (x+y)%2 == 0 {
							k.Fill(fluidui.Rect{X: 10 + float64(x)*6, Y: 10 + float64(y)*6, W: 6, H: 6}, 0, grey)
						}
					}
				}
				if recording {
					k.StopRecording()
				}
				k.vertices, k.indices = k.vertices[:0], k.indices[:0]
			}
		})
	}
}
