//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"testing"
)

func TestRetainedPolygonRevealMatchesFreshPixels(t *testing.T) {
	shapes := polygonClipShapes()
	shapes["degenerate"] = [][2]float64{{20, 210}, {30, 220}, {40, 230}, {50, 240}}
	shapes["self-crossing"] = [][2]float64{{20, 210}, {70, 250}, {20, 250}, {70, 210}}
	for name, points := range shapes {
		for _, scale := range []float64{1, 2} {
			for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
				t.Run(fmt.Sprintf("%s/%gx/dark=%t", name, scale, theme.Dark), func(t *testing.T) {
					// Retained integer scrolling supports coordinates on a 1/256 grid.
					grid := make([][2]float64, len(points))
					for i, point := range points {
						grid[i] = [2]float64{math.Round(point[0]*256) / 256, math.Round(point[1]*256) / 256}
					}
					actual, reference := inkBackend(t, scale), inkBackend(t, scale)
					actual.Clear(theme.Background)
					actual.clips = []clip{{box: fluidui.Rect{W: 100 * scale, H: 100 * scale}}}
					var previous Recording
					actual.Record(&previous, false)
					ink := color.NRGBA{R: 90, G: 120, B: 200, A: 160}
					actual.Polygon(grid, ink)
					actual.StopRecording()
					actual.frames.prev = previous
					var revealed Recording
					if !actual.copyRange(&revealed, reuseRange{from: 0, to: 1}, [2]float64{0, -200}, false) {
						t.Fatal("quantised polygon could not be revealed by retained scrolling")
					}
					actual.Replay(&revealed)
					actual.Flush()
					reference.Clear(theme.Background)
					reference.clips = actual.clips
					shifted := make([][2]float64, len(grid))
					for i, point := range grid {
						shifted[i] = [2]float64{point[0], point[1] - 200}
					}
					reference.Polygon(shifted, ink)
					reference.Flush()
					if !bytes.Equal(textImagePixels(actual.Image()), textImagePixels(reference.Image())) {
						t.Fatal("retained polygon reveal differs from a fresh frame")
					}
				})
			}
		}
	}
}
