package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	dark := flag.Bool("dark", false, "use the dark theme")
	frames := flag.Int("frames", 0, "exit after a bounded number of updates; zero stays open")
	software := flag.Bool("test-only-software", false, "bounded tests only: run shaders on verified software rendering")
	capture := flag.String("capture", "", "write one GPU-rendered PNG and exit")
	open := flag.String("open", "", "start on this demo ID (for example accordion)")
	script := flag.String("script", "", "drive the app with scripted pointer input, write frames to this directory, exit non-zero on failure")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	if (*capture != "" || *script != "") && *frames == 0 {
		*frames = 8
		if *script != "" {
			*frames = 4000
		}
	}
	if *frames < 0 || *software && *frames == 0 {
		return fmt.Errorf("software rendering requires a positive frame limit")
	}
	policy, err := gpudevice.Configure(*software)
	if err != nil {
		return err
	}
	offlineTiles = *script != "" || *capture != ""
	app, err := newApp()
	if err != nil {
		return err
	}
	app.dark = *dark
	if *open != "" {
		if _, ok := app.demos[*open]; !ok {
			return fmt.Errorf("unknown demo %q", *open)
		}
		app.sidebar.Select(*open)
	}
	const width, height = 1180, 760
	scale := stage.DefaultRenderScale()
	surface := &demosurface.Surface{Theme: themeFor(*dark), Options: gpudraw.Options{SystemFonts: true}}
	renderer, err := surface.Resize(width, height, scale)
	if err != nil {
		return err
	}
	g := &game{Stage: &stage.Stage{UI: app.ui, Renderer: renderer, Width: width, Height: height, OnDemand: true, FrameLimit: *frames,
		GPUFrame:                func() *gpu.Image { return surface.Backend.Image() },
		ResizeRendererWithScale: surface.Resize}, policy: policy}
	if *frames > 0 {
		g.RenderScale = scale
	}
	defer g.Close()
	app.onTheme = func(on bool) {
		if err := g.SetTheme(themeFor(on)); err != nil {
			log.Print(err)
		}
		g.Invalidate()
	}
	app.ui.Motion = fluidui.DefaultMotion()
	if reduced, err := stage.SystemReducedMotion(); err == nil {
		app.ui.ReducedMotion = reduced
	}
	app.ui.MeasureWidget = renderer.MeasureWidget
	app.ui.OnKey = app.onKey

	captured := false
	var captureErr error
	var driver *driver
	if *script != "" {
		driver = newDriver(app, *script)
		g.ScriptedInput = driver.Input
		g.UIClock = driver.clock // 1/60 s per frame, so animation samples are deterministic
	}
	g.FrameObserver = func(m stage.FrameMetrics) {
		switch {
		case driver != nil:
			driver.observe(surface.Backend.Image)
		case *capture != "" && !captured && m.Draw >= 3:
			captured = true
			captureErr = savePNG(surface.Backend.Image(), *capture)
		}
	}
	if err := app.ui.Layout(fluidui.Rect{W: width, H: height}); err != nil {
		return err
	}
	gpu.SetWindowSize(width, height)
	gpu.SetWindowSizeLimits(640, 420, 4096, 2160)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	gpu.SetWindowTitle("Australis")
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}
	if err := gpu.RunGameWithOptions(g, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary(), InitUnfocused: *capture != "" || *script != ""}); err != nil {
		return err
	}
	if !g.verified || g.DrawCount == 0 || surface.Backend.Stats().DrawCalls == 0 {
		return fmt.Errorf("the app ended without a verified rendered frame")
	}
	if *capture != "" && !captured {
		return fmt.Errorf("no GPU frame was available for capture")
	}
	if driver != nil {
		return driver.result()
	}
	return captureErr
}

type game struct {
	*stage.Stage
	policy   *gpudevice.Policy
	verified bool
}

func (g *game) Update() error {
	if !g.verified {
		if _, err := g.policy.Verify(); err != nil {
			return err
		}
		g.verified = true
	}
	return g.Stage.Update()
}

func savePNG(source *gpu.Image, path string) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	pixels := image.NewRGBA(source.Bounds())
	source.ReadPixels(pixels.Pix)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, pixels); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func themeFor(dark bool) fluidui.Theme {
	if dark {
		return fluidui.NeutralDark()
	}
	return fluidui.NeutralLight()
}
