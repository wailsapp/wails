//go:build linux || darwin || windows

package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type resizeBenchmarkSample struct {
	width, height int
}

func resizeBenchmarkSamples() []resizeBenchmarkSample {
	const changing, settled = 120, 20
	samples := make([]resizeBenchmarkSample, changing+settled)
	for i := range changing {
		samples[i] = resizeBenchmarkSample{560 + (i*37)%541, 450 + (i*23)%501}
	}
	for i := changing; i < len(samples); i++ {
		samples[i] = resizeBenchmarkSample{samples[changing-1].width, samples[changing-1].height}
	}
	return samples
}

var resizeBenchmarkImage *image.RGBA

func resizeBenchmarkGame(b *testing.B, rebuilds *int) *Stage {
	b.Helper()
	const library = "../native/skia/chromium/" + skia.LibraryName
	if _, err := os.Stat(library); os.IsNotExist(err) {
		b.Skip("local Skia library is not built")
	}
	theme := fluidui.NeutralDark()
	create := func(width, height int) (*fluidui.Renderer, error) {
		*rebuilds++
		return fluidui.NewSkiaRenderer(uihost.Key{}, width, height, 1, theme, skia.Options{Library: library, FontFile: "../assets/Inter.ttf"})
	}
	r, err := create(772, 636)
	if err != nil {
		b.Fatal(err)
	}
	app, paint := gallery.FlexGallery(theme)
	app.MeasureWidget = r.MeasureWidget
	if err := app.Layout(fluidui.Rect{W: 772, H: 636}); err != nil {
		r.Close()
		b.Fatal(err)
	}
	*rebuilds = 0
	return &Stage{UI: app, Renderer: r, Paint: paint, Width: 772, Height: 636, ResizeRenderer: create, scaleState: scaleState{windowAnchored: true}}
}

func resizeBenchmarkRaster(g *Stage) {
	g.Renderer.Clear()
	if g.Paint != nil {
		g.Paint(g.Renderer)
	}
	g.UI.DrawPrepared(g.Renderer)
	resizeBenchmarkImage = g.Renderer.Image()
}

// One operation is a synthetic 120Hz resize burst: 120 distinct sizes followed
// by 20 settled ticks. It includes layout, CPU rasterization and copying pixels,
// but never opens a window, uploads a GPU texture or claims presentation timing.
func BenchmarkResizeBurstCPUReference(b *testing.B) {
	samples := resizeBenchmarkSamples()
	totalRebuilds, totalRasters := 0, 0
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		b.StopTimer()
		rebuilds := 0
		g := resizeBenchmarkGame(b, &rebuilds)
		b.StartTimer()
		for _, sample := range samples {
			g.layout(sample.width, sample.height)
			if g.layoutError != nil {
				b.Fatal(g.layoutError)
			}
			resizeBenchmarkRaster(g)
			totalRasters++
		}
		b.StopTimer()
		last := samples[len(samples)-1]
		if g.Width != last.width || g.Height != last.height || g.resize.pending {
			b.Fatal("resize did not settle")
		}
		totalRebuilds += rebuilds
		g.Renderer.Close()
		resizeBenchmarkImage = nil
	}
	b.ReportMetric(float64(totalRebuilds)/float64(b.N), "rebuilds/burst")
	b.ReportMetric(float64(totalRasters)/float64(b.N), "rasters/burst")
}
