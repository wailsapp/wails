// Command flow-studio runs Flow Studio, a standalone showcase for FluidUI's
// native React Flow port. It is built only from public FluidUI packages:
// gpudraw, stage, fluidui and flow.
//
// From fluidui/:
//
//	CGO_ENABLED=0 go run -buildvcs=false ./cmd/flow-studio
//
// Ctrl+S saves the current graph to the JSON path shown in the sidebar;
// Ctrl+O loads it again. The canvas itself owns the editing interactions.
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
	"path/filepath"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	windowWidth  = 1460
	windowHeight = 920
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dark := flag.Bool("dark", true, "start with the FluidUI dark theme")
	frames := flag.Int("frames", 0, "exit after a bounded number of updates; zero stays open")
	capture := flag.String("capture", "", "write one GPU-rendered PNG and exit")
	scaleFlag := flag.Float64("scale", 0, "physical pixels per logical pixel; zero follows the monitor")
	file := flag.String("file", defaultSavePath, "default workflow JSON path")
	saveStart := flag.Bool("save", false, "save the starting workflow before presenting")
	loadStart := flag.Bool("load", false, "load the workflow file before presenting")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	if *frames < 0 {
		return fmt.Errorf("frames must not be negative")
	}
	if *capture != "" && *frames == 0 {
		*frames = 8
	}

	app, err := newStudio(*dark, *file)
	if err != nil {
		return err
	}
	scale := *scaleFlag
	if scale <= 0 {
		scale = stage.DefaultRenderScale()
	}
	theme := borealis.Light()
	if *dark {
		theme = borealis.Dark()
	}
	surface := &renderSurface{
		theme:   theme,
		options: gpudraw.Options{FontData: assets.Manrope, SystemFonts: true},
	}
	renderer, err := surface.resize(windowWidth, windowHeight, scale)
	if err != nil {
		return err
	}
	renderer.Font = "Manrope"
	app.ui.MeasureWidget = renderer.MeasureWidget

	game := &appGame{Stage: &stage.Stage{
		UI:         app.ui,
		Renderer:   renderer,
		Width:      windowWidth,
		Height:     windowHeight,
		OnDemand:   true,
		FrameLimit: *frames,
		GPUFrame:   func() *gpu.Image { return surface.backend.Image() },
		ResizeRendererWithScale: func(width, height int, scale float64) (*fluidui.Renderer, error) {
			r, err := surface.resize(width, height, scale)
			if err != nil {
				return nil, err
			}
			r.Font = "Manrope"
			app.ui.MeasureWidget = r.MeasureWidget
			return r, nil
		},
	}}
	defer game.Close()

	app.onTheme = func(dark bool) {
		next := borealis.Light()
		if dark {
			next = borealis.Dark()
		}
		if err := game.SetTheme(next); err != nil {
			log.Print(err)
		}
	}
	app.invalidate = game.Invalidate

	if *frames > 0 {
		game.RenderScale = scale
	}
	var captureErr error
	captured := false
	if *capture != "" {
		game.FrameObserver = func(metrics stage.FrameMetrics) {
			if captured || metrics.Draw < 3 {
				return
			}
			captured = true
			captureErr = saveFrame(surface.backend.Image(), *capture)
		}
	}
	if err := app.ui.Layout(fluidui.Rect{W: windowWidth, H: windowHeight}); err != nil {
		return err
	}
	if *loadStart {
		if err := app.loadWorkflow(); err != nil {
			return fmt.Errorf("load %s: %w", app.path, err)
		}
	}
	if *saveStart {
		app.fitView()
		if err := app.saveWorkflow(); err != nil {
			return fmt.Errorf("save %s: %w", app.path, err)
		}
	}
	gpu.SetWindowSize(windowWidth, windowHeight)
	gpu.SetWindowSizeLimits(1040, 720, 1920, 1200)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	gpu.SetWindowTitle("Flow Studio · FluidUI workflow editor")
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}

	runErr := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{
		GraphicsLibrary: graphicsLibrary(),
		InitUnfocused:   *capture != "",
	})
	if *capture != "" && !captured {
		captureErr = fmt.Errorf("no GPU frame was available for capture")
	}
	if runErr == nil && (!game.verified || game.DrawCount == 0 || surface.backend.Stats().DrawCalls == 0) {
		runErr = fmt.Errorf("the app ended without a verified GPU draw")
	}
	if runErr == nil {
		log.Printf("Flow Studio rendered %d frames with %d draw submissions", game.DrawCount, surface.backend.Stats().DrawCalls)
	}
	return errors.Join(runErr, captureErr)
}

// appGame verifies the actual graphics device after Ebitengine creates it.
type appGame struct {
	*stage.Stage
	verified bool
}

func (g *appGame) Update() error {
	if !g.verified {
		info, err := verifyGPU()
		if err != nil {
			return err
		}
		log.Printf("Flow Studio renderer: %s; device=%q", info.GraphicsLibrary, info.GraphicsDevice.Description)
		g.verified = true
	}
	return g.Stage.Update()
}

func verifyGPU() (gpu.DebugInfo, error) {
	var info gpu.DebugInfo
	gpu.ReadDebugInfo(&info)
	if !info.GraphicsDevice.Known || strings.TrimSpace(info.GraphicsDevice.Description) == "" {
		return info, fmt.Errorf("GPU device was not verified for %s; check the display and graphics driver", info.GraphicsLibrary)
	}
	if info.GraphicsLibrary != graphicsLibrary() {
		return info, fmt.Errorf("requested %s but initialized %s", graphicsLibrary(), info.GraphicsLibrary)
	}
	if info.GraphicsDevice.Software {
		return info, fmt.Errorf("hardware GPU required, but %s initialized software device %q",
			info.GraphicsLibrary, info.GraphicsDevice.Description)
	}
	return info, nil
}

func graphicsLibrary() gpu.GraphicsLibrary {
	switch runtime.GOOS {
	case "darwin":
		return gpu.GraphicsLibraryMetal
	case "windows":
		return gpu.GraphicsLibraryDirectX
	default:
		return gpu.GraphicsLibraryOpenGL
	}
}

// renderSurface owns the GPU backend and renderer. Ordinary resizes retain the
// renderer's glyph, shader and image caches; a density change replaces both.
type renderSurface struct {
	options  gpudraw.Options
	theme    fluidui.Theme
	backend  *gpudraw.Backend
	renderer *fluidui.Renderer
	scale    float64
}

func (s *renderSurface) resize(width, height int, scale float64) (*fluidui.Renderer, error) {
	w, h := int(math.Ceil(float64(width)*scale)), int(math.Ceil(float64(height)*scale))
	if s.renderer != nil && scale == s.scale {
		if err := s.renderer.Resize(w, h); err != nil {
			return nil, err
		}
		return s.renderer, nil
	}
	theme := s.theme
	if s.renderer != nil {
		theme = s.renderer.Theme
	}
	backend, err := gpudraw.NewWithOptions(w, h, scale, s.options)
	if err != nil {
		return nil, err
	}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, w, h, scale, theme, backend)
	if err != nil {
		backend.Close()
		return nil, err
	}
	if s.renderer != nil {
		renderer.Font = s.renderer.Font
	}
	s.backend, s.renderer, s.scale = backend, renderer, scale
	return renderer, nil
}

func saveFrame(source *gpu.Image, path string) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	pixels := image.NewRGBA(source.Bounds())
	source.ReadPixels(pixels.Pix)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(file, pixels); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
