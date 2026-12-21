// Run from fluidui: CGO_ENABLED=0 go run ./examples/custom-element
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	frames := flag.Int("frames", 0, "exit after a bounded number of updates")
	software := flag.Bool("test-only-software", false, "use verified software rendering for bounded checks")
	flag.Parse()
	if flag.NArg() != 0 || *frames < 0 || *software && *frames == 0 {
		return fmt.Errorf("use a positive frame limit for software rendering")
	}
	policy, err := gpudevice.Configure(*software)
	if err != nil {
		return err
	}
	view := fluidui.NewUI()
	meter, state := newLevelMeter("level", "Output level", 65)
	disabled, _ := newLevelMeter("disabled", "Disabled output level", 35)
	disabled.Widget.Disabled = true
	animate := fluidui.Button("Toggle animation").ID("animate")
	animate.Widget.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Click {
			state.animate = !state.animate
		}
	}
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Padding: fluidui.AllEdges(28), AlignItems: fluidui.AlignStart},
		fluidui.NewText("Public custom elements", fluidui.TextProps{Size: 24, Weight: 600}).ID("title"),
		fluidui.NewText("Drag the level. Tab to focus; arrows adjust; Home/End set limits.", fluidui.TextProps{Size: 14}).ID("help"),
		meter, disabled, animate,
	).ID("root")
	if err := view.AddTree(root); err != nil {
		return err
	}
	defer view.Remove("root")
	const width, height = 720, 480
	surface := &demosurface.Surface{Theme: borealis.Light(), Options: gpudraw.Options{SystemFonts: true}}
	renderer, err := surface.Resize(width, height, stage.DefaultRenderScale())
	if err != nil {
		return err
	}
	game := &customGame{Stage: &stage.Stage{
		UI: view, Renderer: renderer, Width: width, Height: height, OnDemand: true, FrameLimit: *frames,
		GPUFrame: func() *gpu.Image { return surface.Backend.Image() }, ResizeRendererWithScale: surface.Resize,
	}, policy: policy}
	defer game.Close()
	view.MeasureWidget = renderer.MeasureWidget
	if err := view.Layout(fluidui.Rect{W: width, H: height}); err != nil {
		return err
	}
	gpu.SetWindowSize(width, height)
	gpu.SetWindowSizeLimits(420, 420, 2000, 1400)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	gpu.SetWindowTitle("FluidUI · Custom Element API")
	stage.SyncToDisplay()
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}
	return gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary()})
}

type customGame struct {
	*stage.Stage
	policy   *gpudevice.Policy
	verified bool
}

func (g *customGame) Update() error {
	if !g.verified {
		device, err := g.policy.Verify()
		if err != nil {
			return err
		}
		log.Printf("Custom element demo renderer: %s", device.String())
		g.verified = true
	}
	return g.Stage.Update()
}
