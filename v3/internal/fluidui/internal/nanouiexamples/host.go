package nanouiexamples

import (
	"flag"
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/nanoui"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// App describes one native NanoUI example window.
type App struct {
	Title       string
	Width       int
	Height      int
	View        func() fluidui.Element
	Mount       func(*fluidui.UI) error
	AfterLayout func(*fluidui.UI)
	Tick        func() bool
}

// Run hosts an example in the same native FluidUI renderer used by nanoui-demo.
func Run(app App) error {
	dark := flag.Bool("dark", false, "start with the NanoUI system dark palette")
	frames := flag.Int("frames", 0, "exit after a bounded number of updates; zero stays open")
	software := flag.Bool("test-only-software", false, "use verified software rendering for bounded checks")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	if *frames < 0 || (*software && *frames == 0) {
		return fmt.Errorf("software rendering requires a positive frame limit")
	}
	if app.Title == "" || app.View == nil || app.Width <= 0 || app.Height <= 0 {
		return fmt.Errorf("example app needs a title, view, and positive window dimensions")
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
	if err := view.AddTree(app.View()); err != nil {
		return err
	}
	if app.Mount != nil {
		if err := app.Mount(view); err != nil {
			return err
		}
	}
	scale := stage.DefaultRenderScale()
	surface := &demosurface.Surface{Theme: theme, Options: gpudraw.Options{SystemFonts: true}}
	renderer, err := surface.Resize(app.Width, app.Height, scale)
	if err != nil {
		return err
	}
	game := &exampleGame{Stage: &stage.Stage{
		UI: view, Renderer: renderer, Width: app.Width, Height: app.Height,
		OnDemand: true, FrameLimit: *frames, Tick: app.Tick,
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
	if err := view.Layout(fluidui.Rect{W: float64(app.Width), H: float64(app.Height)}); err != nil {
		return err
	}
	if app.AfterLayout != nil {
		app.AfterLayout(view)
	}
	gpu.SetWindowSize(app.Width, app.Height)
	gpu.SetWindowSizeLimits(480, 360, 4096, 2160)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	gpu.SetWindowTitle("NanoUI · " + app.Title)
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary()}); err != nil {
		return err
	}
	if !game.verified || game.DrawCount == 0 || surface.Backend.Stats().DrawCalls == 0 {
		return fmt.Errorf("%s ended without a verified rendered frame", app.Title)
	}
	log.Printf("NanoUI %s rendered %d frames", app.Title, game.DrawCount)
	return nil
}

type exampleGame struct {
	*stage.Stage
	policy   *gpudevice.Policy
	verified bool
}

func (g *exampleGame) Update() error {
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
