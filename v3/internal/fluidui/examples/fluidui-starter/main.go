// Command fluidui-starter runs Nimbus, the complete app built by the FluidUI
// tutorial. It uses only public FluidUI packages: gpudraw, stage and ui.
//
// From fluidui/:
//
//	CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-starter
//
// The host is tutorial section 4; bounded tests are section 10. See
// ../../docs/fluidui-tutorial.md and README.md.
package main

import (
	"errors"
	"flag"
	"fmt"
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
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	windowWidth  = 1280
	windowHeight = 840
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
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	if *frames < 0 {
		return fmt.Errorf("frames must not be negative")
	}
	if *capture != "" && *frames == 0 {
		*frames = 8 // an explicit capture is always bounded
	}

	app, err := newStudio(*dark)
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
	// The surface owns the GPU target and retains font/shader caches across
	// ordinary resizes. This is the public-API version of the demos' internal
	// helper, and it is all a FluidUI host needs.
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

	// Runtime theme switching is an ordinary Game.SetTheme call on the UI
	// goroutine. It invalidates the retained frame and keeps widget state.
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

	// An explicit capture fixes the startup density and exits after FrameLimit
	// updates, exactly like cmd/fluidui-demo's bounded test mode.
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
	gpu.SetWindowSize(windowWidth, windowHeight)
	gpu.SetWindowSizeLimits(960, 700, 1920, 1200)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	gpu.SetWindowTitle("Nimbus · FluidUI starter")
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
		log.Printf("Nimbus rendered %d frames with %d draw submissions", game.DrawCount, surface.backend.Stats().DrawCalls)
	}
	return errors.Join(runErr, captureErr)
}

// appGame verifies the actual graphics device after Ebitengine has created it.
// Device evidence replaces the requested backend name: a missing display, an
// unknown driver or an implicit software fallback fails instead of silently
// presenting a CPU image.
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
		log.Printf("Nimbus renderer: %s; device=%q", info.GraphicsLibrary, info.GraphicsDevice.Description)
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
		return info, fmt.Errorf("requested %s but initialised %s", graphicsLibrary(), info.GraphicsLibrary)
	}
	if info.GraphicsDevice.Software {
		return info, fmt.Errorf("hardware GPU required, but %s initialised software device %q",
			info.GraphicsLibrary, info.GraphicsDevice.Description)
	}
	return info, nil
}

// graphicsLibrary asks for the platform's native backend explicitly. Without
// this, a failed Metal/DirectX/OpenGL request can fall back to another library
// on some drivers, which makes startup failures much harder to diagnose.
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

// renderSurface owns the GPU backend and renderer (tutorial section 4). An ordinary resize calls
// Renderer.Resize in place so glyph, shader and image caches survive. A density
// change replaces both; Game then retires the previous renderer.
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
