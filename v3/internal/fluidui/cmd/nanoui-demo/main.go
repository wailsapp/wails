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
	"github.com/wailsapp/wails/v3/internal/fluidui/nanoui"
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
	dark := flag.Bool("dark", false, "start with the NanoUI system dark palette")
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
	theme := nanoui.Light()
	if *dark {
		theme = nanoui.Dark()
	}
	view := fluidui.NewUI()
	view.SetSkin(nanoui.Skin())
	if err := view.AddTree(nanoui.NewShowcase()); err != nil {
		return err
	}
	if err := nanoui.MountVirtualListDemo(view); err != nil {
		return err
	}
	if err := view.Focus("nanoui-slider-focused"); err != nil {
		return err
	}

	const width, height = nanoui.ShowcaseWidth, nanoui.ShowcaseHeight
	scale := stage.DefaultRenderScale()
	surface := &demosurface.Surface{Theme: theme, Options: gpudraw.Options{SystemFonts: true}}
	renderer, err := surface.Resize(width, height, scale)
	if err != nil {
		return err
	}
	game := &nanouiGame{Stage: &stage.Stage{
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
	view.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
		if key != fluidui.KeyT {
			return false
		}
		*dark = !*dark
		next := nanoui.Light()
		if *dark {
			next = nanoui.Dark()
		}
		if err := game.SetTheme(next); err != nil {
			log.Print(err)
		}
		return true
	}
	if err := view.Layout(fluidui.Rect{W: width, H: height}); err != nil {
		return err
	}
	nanoui.PrepareVirtualListDemo(view)

	gpu.SetWindowSize(width, height)
	gpu.SetWindowSizeLimits(760, 560, 4096, 2160)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	gpu.SetWindowTitle("NanoUI · Native Widgets")
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary()}); err != nil {
		return err
	}
	if !game.verified || game.DrawCount == 0 || surface.Backend.Stats().DrawCalls == 0 {
		return fmt.Errorf("NanoUI demo ended without a verified rendered frame")
	}
	log.Printf("NanoUI showcase rendered %d frames", game.DrawCount)
	return nil
}

type nanouiGame struct {
	*stage.Stage
	policy   *gpudevice.Policy
	verified bool
}

func (g *nanouiGame) Update() error {
	if !g.verified {
		device, err := g.policy.Verify()
		if err != nil {
			return err
		}
		log.Printf("NanoUI renderer: %s", device.String())
		g.verified = true
	}
	return g.Stage.Update()
}
