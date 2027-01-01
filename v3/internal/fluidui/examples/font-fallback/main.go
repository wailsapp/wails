// Run from fluidui/.
package main

import (
	"errors"
	"flag"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/png"
	"log"
	"math"
	"os"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dark := flag.Bool("dark", false, "use the dark theme")
	system := flag.Bool("system-fonts", false, "also discover installed fallback fonts")
	capture := flag.String("capture", "", "save one native GPU frame and exit")
	flag.Parse()
	theme := fluidui.NeutralLight()
	if *dark {
		theme = fluidui.NeutralDark()
	}
	options := gpudraw.Options{FallbackFonts: []gpudraw.FontFile{
		{Path: "testdata/fonts/NotoSansArabic.ttf"},
		{Path: "gpu/text/testdata/MPLUS1p-Regular.ttf"},
	}, SystemFonts: *system, FontCache: &gpudraw.FontCache{}}
	handoff := fontHandoff{retain: options.FontCache.Retain}
	defer handoff.release()
	app := fluidui.NewUI()
	if err := app.Add(&fluidui.Widget{ID: "sample", Kind: fluidui.InputKind,
		Bounds: fluidui.Rect{X: 36, Y: 418, W: 648, H: 40}, Text: "Hello · 日本語 · مرحبا"}); err != nil {
		return err
	}
	var backend *gpudraw.Backend
	create := func(width, height int, scale float64) (*fluidui.Renderer, error) {
		return handoff.create(func() (*fluidui.Renderer, error) {
			b, r, err := createRenderer(width, height, scale, theme, options)
			if err == nil {
				backend = b
			}
			return r, err
		})
	}
	r, err := create(720, 506, stage.DefaultRenderScale())
	if err != nil {
		return err
	}
	g := &stage.Stage{UI: app, Renderer: r, Width: 720, Height: 506,
		Paint: func(r *fluidui.Renderer) {
			defer handoff.release()
			paint(r)
			app.Draw(r)
		}, PaintOnDemand: true,
		ResizeRendererWithScale: create, GPUFrame: func() *gpu.Image { return backend.Image() }}
	defer func() { g.Renderer.Close() }()
	var captureErr error
	captured := false
	if *capture != "" {
		g.FrameLimit = 8
		g.FrameObserver = func(stage.FrameMetrics) {
			captureErr = saveFrame(backend.Image(), *capture)
			captured = true
			g.FrameObserver = nil
		}
	}
	gpu.SetWindowSize(720, 506)
	gpu.SetWindowTitle("Font fallback · FluidUI")
	err = gpu.RunGameWithOptions(g, &gpu.RunGameOptions{InitUnfocused: *capture != ""})
	if *capture != "" && !captured {
		captureErr = fmt.Errorf("no GPU frame was available for capture")
	}
	return errors.Join(err, captureErr, backend.FontFallbackError())
}

func createRenderer(width, height int, scale float64, theme fluidui.Theme, options gpudraw.Options) (*gpudraw.Backend, *fluidui.Renderer, error) {
	w, h := int(math.Ceil(float64(width)*scale)), int(math.Ceil(float64(height)*scale))
	b, err := gpudraw.NewWithOptions(w, h, scale, options)
	if err != nil {
		return nil, nil, err
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, w, h, scale, theme, b)
	if err != nil {
		b.Close()
		return nil, nil, err
	}
	return b, r, nil
}

func paint(r *fluidui.Renderer) {
	r.Text(fluidui.Rect{X: 36, Y: 24, W: 648, H: 44}, "Every script. One baseline.", 28, 600, r.Theme.Foreground, false)
	r.Text(fluidui.Rect{X: 36, Y: 76, W: 648, H: 24}, "Inter + Noto Sans Arabic + M PLUS 1p", 14, 400, r.Theme.MutedForeground, false)
	for i, row := range []struct{ name, sample string }{
		{"LATIN", "Wails in motion · café"},
		{"MIXED SCRIPTS", "Hello · 日本語 · مرحبا"},
		{"COMBINING CHARACTERS", "か\u3099 · e\u0301 · 日本語"},
	} {
		y := 124 + float64(i)*86
		r.Fill(fluidui.Rect{X: 36, Y: y, W: 648, H: 74}, 12, r.Theme.Muted)
		r.Text(fluidui.Rect{X: 52, Y: y + 7, W: 616, H: 18}, row.name, 10, 500, r.Theme.MutedForeground, false)
		r.Text(fluidui.Rect{X: 52, Y: y + 27, W: 616, H: 36}, row.sample, 24, 400, r.Theme.Foreground, false)
	}
	r.Text(fluidui.Rect{X: 36, Y: 388, W: 648, H: 24}, "Try editing the sample", 13, 500, r.Theme.Foreground, false)
}

func saveFrame(source *gpu.Image, path string) error {
	pixels := image.NewRGBA(source.Bounds())
	source.ReadPixels(pixels.Pix)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(png.Encode(f, pixels), f.Close())
}
