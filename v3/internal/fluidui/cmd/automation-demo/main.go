// Command automation-demo presents a real MCP client operating a native GPU app.
package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"log"
	"math"
	"net"
	"net/http"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/appflags"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func main() {
	scale := flag.Float64("scale", stage.DefaultRenderScale(), "render density; follows display density unless explicitly set")
	directory := flag.String("capture-dir", "artifacts/automation-demo", "save the first rehearsal's screenshots and video here")
	frames := flag.Int("frames", 0, "exit after this many updates; zero replays until closed")
	flag.Parse()
	if err := runDemo(*scale, *directory, *frames, !appflags.IsSet(flag.CommandLine, "scale")); err != nil {
		log.Fatal(err)
	}
}

type rehearsalGame struct {
	*stage.Stage
	errors <-chan error
}

const rehearsalWidth, rehearsalHeight = 960, 680

// Keep the rehearsal's logical viewport fixed even when display density changes.
func (g *rehearsalGame) Layout(_, _ int) (int, int) {
	return g.Stage.Layout(rehearsalWidth, rehearsalHeight)
}

func (g *rehearsalGame) Update() error {
	select {
	case err := <-g.errors:
		return err
	default:
		return g.Stage.Update()
	}
}

func newRehearsalGame(scale float64, autoScale bool, frames int) (*stage.Stage, error) {
	app, paint, err := newDemoScene()
	if err != nil {
		return nil, err
	}
	var backend *gpudraw.Backend
	create := func(w, h int, renderScale float64) (*fluidui.Renderer, error) {
		pw, ph := int(math.Ceil(float64(w)*renderScale)), int(math.Ceil(float64(h)*renderScale))
		next, err := gpudraw.New(pw, ph, renderScale, "")
		if err != nil {
			return nil, err
		}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, renderScale, demoTheme(), next)
		if err != nil {
			next.Close()
			return nil, err
		}
		backend = next
		return r, nil
	}
	r, err := create(rehearsalWidth, rehearsalHeight, scale)
	if err != nil {
		return nil, err
	}
	game := &stage.Stage{UI: app, Renderer: r, Paint: paint, Width: rehearsalWidth, Height: rehearsalHeight,
		PaintOnDemand: true, FrameLimit: frames, ResizeRendererWithScale: create,
		GPUFrame: func() *gpu.Image { return backend.Image() }}
	if !autoScale {
		game.RenderScale = scale
	}
	app.MeasureWidget = r.MeasureWidget
	if reduced, err := stage.SystemReducedMotion(); err == nil {
		app.ReducedMotion = reduced
	}
	if err := app.Layout(fluidui.Rect{W: rehearsalWidth, H: rehearsalHeight}); err != nil {
		r.Close()
		return nil, err
	}
	return game, nil
}

func runDemo(scale float64, directory string, frames int, autoScale bool) error {
	game, err := newRehearsalGame(scale, autoScale, frames)
	if err != nil {
		return err
	}
	defer func() { game.Renderer.Close() }()
	session, err := automation.NewSession(directory)
	if err != nil {
		return err
	}
	session.Visuals = &automation.InputVisuals{}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		session.Close()
		return err
	}
	server := &http.Server{Handler: automation.HTTPHandler(session), ReadHeaderTimeout: 5 * time.Second}
	ctx, cancel := context.WithCancel(context.Background())
	defer func() { cancel(); server.Close(); session.Close() }()
	errors := make(chan error, 2)
	go func() {
		if err := server.Serve(listener); err != http.ErrServerClosed {
			errors <- err
		}
	}()
	endpoint := fmt.Sprintf("http://%s/mcp", listener.Addr())
	go func() {
		if err := runRehearsal(ctx, endpoint); err != nil && ctx.Err() == nil {
			errors <- err
		}
	}()
	log.Printf("Live agent demo: %s", endpoint)
	gpu.SetWindowSize(rehearsalWidth, rehearsalHeight)
	gpu.SetWindowTitle("FluidUI · An agent, at work · MCP active")
	gpu.SetRunnableOnUnfocused(true)
	gpu.SetVsyncEnabled(true)
	game.Automation = session
	return gpu.RunGame(&rehearsalGame{Stage: game, errors: errors})
}
