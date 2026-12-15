package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/utilities"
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
	tool := flag.String("tool", "files", "utility: files, diff, or json")
	path := flag.String("path", ".", "initial directory")
	dark := flag.Bool("dark", false, "use the neutral dark theme")
	frames := flag.Int("frames", 0, "exit after a bounded number of updates; zero stays open")
	software := flag.Bool("test-only-software", false, "bounded tests only: run shaders on verified software rendering")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	if *frames < 0 || *software && *frames == 0 {
		return fmt.Errorf("software rendering requires a positive frame limit")
	}
	app, title, err := newApplication(*tool, *path)
	if err != nil {
		return err
	}
	defer app.Close()
	theme := fluidui.NeutralLight()
	if *dark {
		theme = fluidui.NeutralDark()
	}
	policy, err := gpudevice.Configure(*software)
	if err != nil {
		return err
	}
	const width, height = 1100, 720
	scale := stage.DefaultRenderScale()
	surface := &demosurface.Surface{Theme: theme, Options: gpudraw.Options{FontFile: "assets/Inter.ttf", SystemFonts: true}}
	renderer, err := surface.Resize(width, height, scale)
	if err != nil {
		return err
	}
	game := &utilityGame{Stage: &stage.Stage{UI: app.View(), Renderer: renderer, Width: width, Height: height, OnDemand: true, FrameLimit: *frames,
		GPUFrame:                func() *gpu.Image { return surface.Backend.Image() },
		ResizeRendererWithScale: surface.Resize,
	}, app: app, policy: policy}
	if *frames > 0 {
		game.RenderScale = scale
	}
	defer game.Close()
	app.View().MeasureWidget = renderer.MeasureWidget
	if err = app.View().Layout(fluidui.Rect{W: width, H: height}); err != nil {
		return err
	}
	gpu.SetWindowSize(width, height)
	gpu.SetWindowSizeLimits(680, 420, 4096, 2160)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	gpu.SetWindowTitle(title + " · FluidUI")
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary()}); err != nil {
		return err
	}
	stats := surface.Backend.Stats()
	if !game.verified || game.DrawCount == 0 || stats.DrawCalls == 0 {
		return fmt.Errorf("utility ended without a verified rendered frame")
	}
	log.Printf("Utility rendered %d frames with %d draw submissions", game.DrawCount, stats.DrawCalls)
	return nil
}

type utilityGame struct {
	*stage.Stage
	app      application
	policy   *gpudevice.Policy
	verified bool
}

func (g *utilityGame) Update() error {
	if !g.verified {
		device, err := g.policy.Verify()
		if err != nil {
			return err
		}
		log.Printf("Utilities renderer: %s", device.String())
		g.verified = true
	}
	if g.app.Poll() {
		g.Invalidate()
	}
	return g.Stage.Update()
}

type application interface {
	View() *fluidui.UI
	Poll() bool
	Close()
}

func newApplication(tool, path string) (application, string, error) {
	switch tool {
	case "files":
		app, err := utilities.NewExplorer(path)
		return app, "File Explorer", err
	case "diff":
		app, err := utilities.NewDiffTool()
		return app, "Text Compare", err
	case "json":
		app, err := utilities.NewJSONTool()
		return app, "JSON Inspector", err
	default:
		return nil, "", fmt.Errorf("unknown utility %q (use files, diff or json)", tool)
	}
}
