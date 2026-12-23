// motion runs Forma, an interactive native motion playground.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime/pprof"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpuexport"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type motionGame struct {
	*stage.Stage
	demo                              *gallery.MotionDemo
	start                             time.Time
	exercise                          *motionExercise
	comparisonCapture                 bool
	comparisonWidth, comparisonHeight int
	policy                            *gpudevice.Policy
	device                            gpudevice.Info
	frameError                        error
}

func (g *motionGame) Layout(width, height int) (int, int) {
	if g.comparisonCapture {
		return g.comparisonWidth, g.comparisonHeight
	}
	if g.exercise != nil {
		width, height = g.exercise.width, g.exercise.height
	}
	return g.Stage.Layout(width, height)
}

func (g *motionGame) Update() error {
	if g.frameError != nil {
		return g.frameError
	}
	if !g.device.Verified {
		device, err := g.policy.Verify()
		if err != nil {
			return err
		}
		g.device = device
		log.Printf("Forma GPU: %s", device.String())
	}
	if !g.comparisonCapture {
		g.demo.Advance(time.Since(g.start).Seconds())
	}
	g.Renderer.Theme = g.demo.Theme
	return g.Stage.Update()
}

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() (runErr error) {
	width := flag.Int("width", 1360, "initial window width")
	height := flag.Int("height", 880, "initial window height")
	scale := flag.Float64("scale", stage.DefaultRenderScale(), "GPU target scale, between 0.5 and 2; defaults to the current display density")
	light := flag.Bool("light", false, "start with the light theme")
	software := flag.Bool("test-only-software", false, "bounded tests only: execute GPU shaders with WARP or llvmpipe")
	hardware := flag.Bool("hardware", false, "use hardware GPU rendering (the default)")
	font := flag.String("font", "assets/Inter.ttf", "Inter font file")
	startAt := flag.Float64("time", 2, "initial animation time in seconds, from 0 to 20")
	shape := flag.String("shape", "helix", "initial study: helix, orbit, wave, or wails")
	particles := flag.Int("particles", 0, "particle count: 64–4096, or 64–16384 for wails; 0 keeps the study default")
	trails := flag.Bool("trails", true, "draw particle trails; use --trails=false to disable")
	paused := flag.Bool("paused", false, "start with playback paused")
	frameLimit := flag.Int("frames", 0, "exit after this many updates (0 runs until closed)")
	diagnosticsPath := flag.String("diagnostics", "", "write bounded CPU submission timings and GPU command counters as JSON")
	cpuProfile := flag.String("cpu-profile", "", "write a Go CPU profile while the GPU application runs")
	exercise := flag.Bool("exercise", false, "run a bounded in-process drag, playback, theme, and logical-resize exercise")
	capturePath := flag.String("capture", "", "save GPU shader output as PNG; requires bounded updates")
	captureUpdate := flag.Int("capture-update", 2, "capture the first submitted frame at or after this update")
	comparisonCapture := flag.Bool("comparison-capture", false, "freeze initial UI state and ignore physical input; requires --software --paused --capture")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flag.Args())
	}
	if *width < 360 || *height < 360 || *width > 4096 || *height > 2160 || !finite(*scale) || *scale < .5 || *scale > 2 {
		return fmt.Errorf("width must be 360–4096, height 360–2160, and scale 0.5–2")
	}
	if !finite(*startAt) || *startAt < 0 || *startAt > 20 || *frameLimit < 0 {
		return fmt.Errorf("time must be 0–20 seconds and frames must be nonnegative")
	}
	if *software && *hardware {
		return fmt.Errorf("choose either --test-only-software or --hardware")
	}
	if *comparisonCapture {
		if err := validateComparisonCapture(*software, *paused, *exercise, *capturePath); err != nil {
			return err
		}
	}
	if *exercise {
		if *width < 1050 || *height < 800 {
			return fmt.Errorf("--exercise requires an initial viewport of at least 1050×800")
		}
		if *frameLimit == 0 {
			*frameLimit = exerciseFrames
		} else if *frameLimit < exerciseFrames || *frameLimit > 600 {
			return fmt.Errorf("--exercise requires --frames between %d and 600", exerciseFrames)
		}
	}
	if *capturePath != "" {
		if !*software {
			return fmt.Errorf("--capture requires explicit --software; hardware readback is disabled")
		}
		if *frameLimit == 0 {
			*frameLimit = 60
		}
		if err := validateCapture(*frameLimit, *captureUpdate, int(float64(*width)**scale), int(float64(*height)**scale)); err != nil {
			return err
		}
	}
	if err := validateSoftwareTest(*software, *frameLimit); err != nil {
		return err
	}
	policy, err := gpudevice.Configure(*software)
	if err != nil {
		return err
	}
	driver := "hardware required"
	if *software {
		driver = "explicit test-only software GPU shaders"
	}
	fontPath, err := filepath.Abs(*font)
	if err != nil {
		return err
	}
	theme := fluidui.NeutralDark()
	if *light {
		theme = fluidui.NeutralLight()
	}
	demo, err := gallery.NewMotionDemo(theme)
	if err != nil {
		return err
	}
	defer demo.Close()
	if err := configureMotionWorkload(demo, *shape, *particles, *trails); err != nil {
		return err
	}
	demo.Seek(*startAt)
	demo.SetPlaying(!*paused)
	var backend *gpudraw.Backend
	generation := 0
	surface := &demosurface.Surface{Theme: demo.Theme, Options: gpudraw.Options{FontFile: fontPath, SystemFonts: true}}
	createRenderer := func(w, h int, density float64) (*fluidui.Renderer, error) {
		r, err := surface.Resize(w, h, density)
		if err != nil {
			return nil, err
		}
		if backend != surface.Backend {
			generation++
		}
		backend = surface.Backend
		demo.UI.MeasureWidget = r.MeasureWidget
		return r, nil
	}
	r, err := createRenderer(*width, *height, *scale)
	if err != nil {
		return err
	}
	game := &motionGame{Stage: &stage.Stage{
		UI: demo.UI, Renderer: r, PaintPrepared: demo.PaintPrepared, Width: *width, Height: *height,
		FrameLimit: *frameLimit, ResizeRendererWithScale: createRenderer,
		PaintOnUpdate: true,
		GPUFrame:      func() *gpu.Image { return backend.Image() },
	}, demo: demo, start: time.Now(), policy: policy}
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "scale" {
			game.RenderScale = *scale
		}
	})
	if *frameLimit > 0 {
		game.RenderScale = *scale
	}
	defer game.Close()
	if *exercise {
		game.exercise = newMotionExercise(*width, *height)
		game.ScriptedInput = func(*fluidui.UI) error {
			return game.exercise.step(demo)
		}
	}
	if *comparisonCapture {
		game.configureComparisonCapture(*width, *height)
	}
	var diagnostics *motionDiagnostics
	if *diagnosticsPath != "" {
		diagnostics = newMotionDiagnostics(driver, motionWorkload{
			Shape: demo.Field.Shape, Particles: demo.Field.Count, Trails: demo.Field.Trails, Grid: demo.Field.Grid,
			StartTime: demo.Field.Time, Playing: demo.Playing, Dark: demo.Theme.Dark,
			Width: *width, Height: *height, Scale: *scale, UpdateLimit: *frameLimit, Exercise: *exercise,
		})
		defer func() {
			if game.exercise != nil {
				diagnostics.Exercise = game.exercise.completed
			}
			diagnostics.Device = game.device
			diagnostics.Initialized = game.device.Verified
			runErr = errors.Join(runErr, diagnostics.write(*diagnosticsPath))
		}()
	}
	{
		captured := false
		var captureErr error
		game.FrameObserver = func(frame stage.FrameMetrics) {
			if err := demo.RenderError(); err != nil {
				game.frameError = err
				return
			}
			if diagnostics != nil {
				diagnostics.record(frame, backend.Stats(), generation)
			}
			if *capturePath != "" && !captured && captureErr == nil && frame.Update >= *captureUpdate {
				captureErr = gpuexport.WritePNG(*capturePath, backend.Image(), game.device)
				captured = captureErr == nil
				game.frameError = captureErr
				if captured && diagnostics != nil {
					diagnostics.Readbacks++
				}
			}
		}
		defer func() {
			if *capturePath != "" && runErr == nil {
				if captureErr != nil {
					runErr = captureErr
				} else if !captured {
					runErr = fmt.Errorf("no frame was submitted at the requested capture update")
				}
			}
		}()
	}
	demo.Advance(0)
	gpu.SetWindowTitle("Forma · Motion playground")
	gpu.SetWindowSize(*width, *height)
	gpu.SetWindowSizeLimits(360, 360, 4096, 2160)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	gpu.SetVsyncEnabled(true)
	gpu.SetTPS(60)
	if *frameLimit == 0 {
		stage.SyncToDisplay()
	}
	// Bounded exercises and captures must finish even while another window has focus.
	gpu.SetRunnableOnUnfocused(*frameLimit > 0)
	if *cpuProfile != "" {
		profile, err := os.Create(*cpuProfile)
		if err != nil {
			return fmt.Errorf("create CPU profile: %w", err)
		}
		if err := pprof.StartCPUProfile(profile); err != nil {
			profile.Close()
			return fmt.Errorf("start CPU profile: %w", err)
		}
		defer func() {
			pprof.StopCPUProfile()
			if err := profile.Close(); err != nil && runErr == nil {
				runErr = fmt.Errorf("close CPU profile: %w", err)
			}
		}()
	}
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary()}); err != nil {
		return err
	}
	if game.frameError != nil {
		return game.frameError
	}
	if !game.device.Verified || game.DrawCount == 0 || backend.Stats().DrawCalls == 0 {
		return fmt.Errorf("motion ended without a verified GPU frame")
	}
	return nil
}

func validateComparisonCapture(software, paused, exercise bool, capture string) error {
	if !software || !paused || capture == "" || exercise {
		return fmt.Errorf("--comparison-capture requires --software --paused --capture and cannot be combined with --exercise")
	}
	return nil
}

// Keep the same initial state as motion-render --paused. The ordinary window
// path continues to poll physical input and advance its clocks unchanged.
func (g *motionGame) configureComparisonCapture(width, height int) {
	g.comparisonCapture = true
	g.comparisonWidth, g.comparisonHeight = width, height
	g.UIClock = func() time.Duration { return 0 }
	g.ScriptedInput = func(app *fluidui.UI) error {
		app.AnimationTime = 0
		return nil
	}
}

func validateSoftwareTest(software bool, frames int) error {
	if software && (frames < 1 || frames > 600) {
		return fmt.Errorf("--test-only-software requires 1-600 bounded updates")
	}
	return nil
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
