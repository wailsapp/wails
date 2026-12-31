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
	"github.com/wailsapp/wails/v3/internal/fluidui/nova"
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
	frames := flag.Int("frames", 0, "exit after a bounded number of updates; zero stays open")
	software := flag.Bool("test-only-software", false, "use verified software rendering for bounded checks")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	if *frames < 0 || *software && *frames == 0 {
		return fmt.Errorf("software rendering requires a positive frame limit")
	}

	policy, err := gpudevice.Configure(*software)
	if err != nil {
		return err
	}
	view := fluidui.NewUI()
	if err := view.AddTree(nova.NewShowcase()); err != nil {
		return err
	}
	view.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
		if key == fluidui.KeyK && (mods.Control || mods.Meta) {
			return view.Focus("nova-command-search::input") == nil
		}
		return false
	}

	const width, height = nova.ShowcaseWidth, nova.ShowcaseHeight
	scale := stage.DefaultRenderScale()
	surface := &demosurface.Surface{Theme: nova.Dark(), Options: gpudraw.Options{SystemFonts: true}}
	renderer, err := surface.Resize(width, height, scale)
	if err != nil {
		return err
	}
	game := &novaGame{Stage: &stage.Stage{
		UI: view, Renderer: renderer, Width: width, Height: height,
		OnDemand: true, FrameLimit: *frames,
		GPUFrame:                func() *gpu.Image { return surface.Backend.Image() },
		ResizeRendererWithScale: surface.Resize,
	}, policy: policy}
	if *frames > 0 {
		game.RenderScale = scale
	}
	defer game.Close()

	view.MeasureWidget = renderer.MeasureWidget
	if err := view.Layout(fluidui.Rect{W: width, H: height}); err != nil {
		return err
	}
	if err := view.Focus("nova-edit::input"); err != nil {
		return err
	}
	if err := view.SetSelection("nova-edit::input", 8, 8); err != nil {
		return err
	}
	gpu.SetWindowSize(width, height)
	gpu.SetWindowSizeLimits(760, 560, 4096, 2160)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	gpu.SetWindowTitle("Nova · Dark Component Showcase")
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary()}); err != nil {
		return err
	}
	if !game.verified || game.DrawCount == 0 || surface.Backend.Stats().DrawCalls == 0 {
		return fmt.Errorf("Nova ended without a verified rendered frame")
	}
	log.Printf("Nova rendered %d frames", game.DrawCount)
	return nil
}

type novaGame struct {
	*stage.Stage
	policy   *gpudevice.Policy
	verified bool
}

func (g *novaGame) Update() error {
	if !g.verified {
		device, err := g.policy.Verify()
		if err != nil {
			return err
		}
		log.Printf("Nova renderer: %s", device.String())
		g.verified = true
	}
	return g.Stage.Update()
}
