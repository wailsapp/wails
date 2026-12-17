// liquid-glass runs the portable GPU material and Apple reference studies.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpuexport"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error { return runAtScale(stage.DefaultRenderScale()) }

func runAtScale(defaultScale float64) (runErr error) {
	width := flag.Int("width", 1180, "window width, 640–2400")
	height := flag.Int("height", 820, "window height, 520–1600")
	scale := flag.Float64("scale", defaultScale, "render scale, 0.5–2")
	frames := flag.Int("frames", 0, "exit after this many updates; 0 runs until closed")
	scene := flag.String("scene", "controls", "reference study: controls, music, or optics")
	animate := flag.Bool("animate", false, "animate the procedural backdrop")
	thickness := flag.Float64("thickness", 11, "glass thickness in logical pixels, 0.5–64; 0 uses the preset")
	bevelRadius := flag.Float64("bevel-radius", 9, "glass bevel radius in logical pixels, 0.5–64; 0 uses the preset")
	saturation := flag.Float64("saturation", -1, "glass color saturation, 0–3; -1 uses the material preset")
	software := flag.Bool("software", false, "bounded tests only: use a software graphics device")
	flag.BoolVar(software, "test-only-software", false, "alias for --software")
	capture := flag.String("capture", "", "export one GPU-rendered PNG during a bounded run")
	diagnostics := flag.String("diagnostics", "", "save bounded CPU submission timings and backend counters")
	font := flag.String("font", "assets/Inter.ttf", "font file")
	reduced := flag.Bool("reduced-transparency", false, "use an opaque material for greater contrast")
	if err := flag.CommandLine.Parse(os.Args[1:]); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if flag.NArg() != 0 || *width < 640 || *width > 2400 || *height < 520 || *height > 1600 || math.IsNaN(*scale) || math.IsInf(*scale, 0) || *scale < .5 || *scale > 2 || *frames < 0 {
		return fmt.Errorf("invalid arguments: width 640–2400, height 520–1600, scale 0.5–2, frames >= 0")
	}
	if math.IsNaN(*saturation) || math.IsInf(*saturation, 0) || *saturation != -1 && (*saturation < 0 || *saturation > 3) {
		return fmt.Errorf("invalid --saturation: use -1 for the material preset or a finite value from 0 to 3")
	}
	for _, optical := range []struct {
		name   string
		value  *float64
		preset float64
	}{{"thickness", thickness, 11}, {"bevel-radius", bevelRadius, 9}} {
		if *optical.value == 0 {
			*optical.value = optical.preset
		}
		if math.IsNaN(*optical.value) || math.IsInf(*optical.value, 0) || *optical.value < .5 || *optical.value > 64 {
			return fmt.Errorf("invalid --%s: use 0 for the preset or a finite value from 0.5 to 64 logical pixels", optical.name)
		}
	}
	if *capture != "" && *frames == 0 {
		*frames = 8
	}
	if *capture != "" && *frames < 2 {
		return fmt.Errorf("capture requires at least 2 updates; use --frames=2 or --frames=0 for the automatic limit")
	}
	if err := validateGlassRun(*software, *capture, *frames); err != nil {
		return err
	}
	fontPath, err := filepath.Abs(*font)
	if err != nil {
		return err
	}
	d, err := newGlassDemo(*scene, *reduced)
	if err != nil {
		return err
	}
	defer d.close()
	policy, err := gpudevice.Configure(*software)
	if err != nil {
		return err
	}
	d.animate = *animate
	d.material.Thickness, d.material.BevelRadius = *thickness, *bevelRadius
	if *saturation != -1 {
		d.saturation = *saturation
		d.material.Saturation = &d.saturation
	}
	d.sync()
	surface := &demosurface.Surface{Theme: d.theme, Options: gpudraw.Options{FontFile: fontPath, SystemFonts: true}}
	create := func(w, h int, density float64) (*fluidui.Renderer, error) {
		r, err := surface.Resize(w, h, density)
		if err != nil {
			return nil, err
		}
		d.backend, d.width, d.height = surface.Backend, float64(w), float64(h)
		d.layout()
		return r, nil
	}
	r, err := create(*width, *height, *scale)
	if err != nil {
		return err
	}
	game := &glassGame{Stage: &stage.Stage{UI: d.ui, Renderer: r, Paint: d.paint, Width: *width, Height: *height, FrameLimit: *frames, PaintOnUpdate: true, ResizeRendererWithScale: create, GPUFrame: func() *gpu.Image { return d.backend.Image() }}, policy: policy}
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "scale" {
			game.RenderScale = *scale
		}
	})
	if *frames > 0 {
		game.RenderScale = *scale
	}
	defer game.Close()
	samples := make([]stage.FrameMetrics, 0, 600)
	captured := false
	game.FrameObserver = func(frame stage.FrameMetrics) {
		if *diagnostics != "" && len(samples) < cap(samples) {
			samples = append(samples, frame)
		}
		if *capture != "" && !captured && frame.Update >= 2 {
			game.frameError = gpuexport.WritePNG(*capture, d.backend.Image(), game.device)
			captured = game.frameError == nil
		}
	}
	defer func() {
		if runErr == nil && *capture != "" && !captured {
			runErr = fmt.Errorf("no frame available for capture")
		}
		if *diagnostics != "" {
			variant := "regular"
			if d.material.Variant == fluidui.GlassClear {
				variant = "clear"
			}
			data, err := json.MarshalIndent(struct {
				Scope           string
				Device          gpudevice.Info `json:"device"`
				Initialized     bool           `json:"initialized"`
				DrawSubmissions uint64         `json:"backend_draw_submissions"`
				Scene           string
				LogicalWidth    float64
				LogicalHeight   float64
				Scale           float64
				Animate         bool
				Variant         string
				Saturation      float64
				Thickness       float64
				BevelRadius     float64
				Stats           gpudraw.Stats
				Frames          []stage.FrameMetrics
			}{
				Device: game.device, Initialized: game.device.Verified && game.DrawCount > 0, DrawSubmissions: d.backend.Stats().DrawCalls,
				Scope: "CPU submission only; GPU execution is asynchronous; scene and material settings describe final state",
				Scene: d.scene, LogicalWidth: d.width, LogicalHeight: d.height, Scale: *scale,
				Animate: d.animate, Variant: variant, Saturation: d.widgets["saturation"].Value,
				Thickness: d.material.Thickness, BevelRadius: d.material.BevelRadius,
				Stats: d.backend.Stats(), Frames: samples,
			}, "", "  ")
			if err == nil {
				err = writeFile(*diagnostics, append(data, '\n'))
			}
			if runErr == nil {
				runErr = err
			}
		}
	}()
	gpu.SetWindowTitle("Liquid Glass · GPU material studies")
	gpu.SetWindowSize(*width, *height)
	gpu.SetWindowSizeLimits(640, 520, 2400, 1600)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	gpu.SetTPS(60)
	if *frames == 0 {
		stage.SyncToDisplay()
	}
	gpu.SetRunnableOnUnfocused(*frames > 0)
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary()}); err != nil {
		return err
	}
	if game.frameError != nil {
		return game.frameError
	}
	if !game.device.Verified || game.DrawCount == 0 || d.backend.Stats().DrawCalls == 0 {
		return fmt.Errorf("glass demo ended without a verified GPU frame")
	}
	return runErr
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func writePNG(img image.Image, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err = png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// validateGlassRun applies the same bounded software and capture policy as the
// other application launchers, before graphics initialisation.
func validateGlassRun(software bool, capture string, frames int) error {
	if capture != "" && !software {
		return fmt.Errorf("--capture requires explicit --software; hardware readback is disabled")
	}
	if software && (frames < 1 || frames > 600) {
		return fmt.Errorf("--software requires 1-600 bounded updates")
	}
	return nil
}

type glassGame struct {
	*stage.Stage
	policy     *gpudevice.Policy
	device     gpudevice.Info
	frameError error
}

func (g *glassGame) Update() error {
	if g.frameError != nil {
		return g.frameError
	}
	if !g.device.Verified {
		device, err := g.policy.Verify()
		if err != nil {
			return err
		}
		g.device = device
		log.Printf("Glass GPU: %s", device.String())
	}
	return g.Stage.Update()
}
