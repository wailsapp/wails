//go:build darwin && !ios

package main

import (
	"flag"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"time"

	demo "github.com/wailsapp/wails/v3/internal/fluidui/examples/accessibility"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func main() {
	dark := flag.Bool("dark", false, "dark theme")
	frames := flag.Int("frames", 0, "stop after a bounded capture run")
	output := flag.String("output", "", "native GPU PNG capture path")
	scale := flag.Float64("scale", 0, "fixed render scale; zero follows display")
	selftest := flag.Bool("selftest", false, "exercise native accessibility callbacks and exit")
	flag.Parse()
	if *scale < 0 || math.IsNaN(*scale) || math.IsInf(*scale, 0) || *frames < 0 {
		log.Fatal("scale and frames must be nonnegative and finite")
	}
	if *selftest && *frames < 48 {
		*frames = 48
	}
	if *frames > 0 {
		go func() { time.Sleep(30 * time.Second); log.Fatal("bounded demo timed out") }()
	}
	shutdown := &shutdownCheck{}
	app := application.New(application.Options{Services: []application.Service{application.NewService(shutdown)}, Name: "FluidUI Accessibility", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	var window *wailsui.Window
	var err error
	checked := false
	window, err = wailsui.NewWindow(app, wailsui.Options{
		Window: application.WebviewWindowOptions{Title: "Accessibility demo — FluidUI", Width: 1000, Height: 720, MinWidth: 960, MinHeight: 700},
		NewSession: func(m wailsui.Metrics) (wailsui.Session, error) {
			session, err := newSession(m, *dark, *frames, *output, *scale)
			if err == nil && *selftest {
				session.Game.(*captureGame).check = func(d *demo.Demo, frame int) error { return checkNative(window, d, frame, &checked) }
			}
			return session, err
		},
		OnError: func(err error) { log.Print(err); go app.Quit() },
	})
	if err != nil {
		log.Fatal(err)
	}
	shutdown.verify = func() error {
		select {
		case <-window.Done():
		default:
			return fmt.Errorf("renderer cleanup did not finish")
		}
		if err := window.Err(); err != nil {
			return err
		}
		if *selftest {
			if !checked {
				return fmt.Errorf("native accessibility checks incomplete")
			}
			fmt.Println("ACCESSIBILITY_DEMO_PASS native actions, shared state, orderly shutdown")
		}
		return nil
	}
	if err = app.Run(); err != nil {
		log.Fatal(err)
	}
}

type captureGame struct {
	*stage.Stage
	frames, updates int
	output          string
	finished        bool
	captureError    error
	demo            *demo.Demo
	check           func(*demo.Demo, int) error
}

func (g *captureGame) Update() error {
	if g.captureError != nil {
		return g.captureError
	}
	if g.finished {
		return gpu.Termination
	}
	g.updates++
	if g.check != nil {
		if err := g.check(g.demo, g.updates); err != nil {
			return err
		}
	}
	return g.Stage.Update()
}
func (g *captureGame) Draw(screen *gpu.Image) {
	g.Stage.Draw(screen)
	if g.frames <= 0 || g.updates < g.frames || g.finished {
		return
	}
	if g.output != "" {
		g.captureError = capture(g.GPUFrame(), g.output)
	}
	g.finished = true
}
func capture(source *gpu.Image, path string) error {
	pixels := image.NewRGBA(source.Bounds())
	source.ReadPixels(pixels.Pix)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = png.Encode(f, pixels)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
func newSession(m wailsui.Metrics, dark bool, frames int, output string, scale float64) (wailsui.Session, error) {
	d, err := demo.New()
	if err != nil {
		return wailsui.Session{}, err
	}
	theme := fluidui.NeutralLight()
	if dark {
		theme = fluidui.NeutralDark()
	}
	if reduced, err := stage.SystemReducedMotion(); err == nil {
		d.UI.ReducedMotion = reduced
	}
	var backend *gpudraw.Backend
	create := func(w, h int, density float64) (*fluidui.Renderer, error) {
		pw, ph := int(math.Ceil(float64(w)*density)), int(math.Ceil(float64(h)*density))
		b, err := gpudraw.New(pw, ph, density, "")
		if err != nil {
			return nil, err
		}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, density, theme, b)
		if err != nil {
			b.Close()
			return nil, err
		}
		d.UI.MeasureWidget = r.MeasureWidget
		backend = b
		return r, nil
	}
	density := m.Scale
	if scale > 0 {
		density = scale
	}
	r, err := create(m.Width, m.Height, density)
	if err != nil {
		return wailsui.Session{}, err
	}
	g := &captureGame{Stage: &stage.Stage{UI: d.UI, Renderer: r, Width: m.Width, Height: m.Height, ResizeRendererWithScale: create, RenderScale: scale, PaintOnDemand: true}, frames: frames, output: output, demo: d}
	g.GPUFrame = func() *gpu.Image { return backend.Image() }
	g.Tick = func() bool { d.Layout(g.Width, g.Height); return d.Refresh() }
	d.Layout(m.Width, m.Height)
	return wailsui.Session{Game: g, Accessibility: d.UI, Close: func() { g.Renderer.Close() }}, nil
}
