package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime/pprof"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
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
		log.Print(err)
		os.Exit(1)
	}
}

func run() (runErr error) {
	view := flag.String("view", "flex", "gallery scene name")
	frames := flag.Int("frames", 0, "exit after this many updates (0 runs until closed)")
	cpuProfile := flag.String("cpu-profile", "", "write a Go CPU profile while the GPU demo runs")
	dark := flag.Bool("dark", false, "neutral dark theme")
	output := flag.String("png", "", "export a GPU-rendered PNG and exit (requires a graphics device)")
	diagnostics := flag.String("diagnostics", "", "write actual GPU device and rendering evidence as JSON")
	software := flag.Bool("software", false, "bounded tests only: execute GPU shaders with WARP or llvmpipe")
	scale := flag.Float64("scale", stage.DefaultRenderScale(), "device pixel ratio; defaults to the current display density")
	font := flag.String("font", "assets/Inter.ttf", "Inter font file")
	flag.BoolVar(software, "test-only-software", false, "alias for --software")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flag.Args())
	}
	if err := validateGalleryOptions(*output, *scale, *frames, *software); err != nil {
		return err
	}
	if *cpuProfile != "" {
		profile, err := os.Create(*cpuProfile)
		if err != nil {
			return err
		}
		if err := pprof.StartCPUProfile(profile); err != nil {
			profile.Close()
			return err
		}
		defer func() {
			pprof.StopCPUProfile()
			runErr = errors.Join(runErr, profile.Close())
		}()
	}
	path, err := galleryFont(*font, "gpu")
	if err != nil {
		return err
	}
	theme := fluidui.NeutralLight()
	if *dark {
		theme = fluidui.NeutralDark()
	}
	app, paint, err := gallery.GalleryView(*view, theme)
	if err != nil {
		return err
	}
	if *output != "" {
		evidence, err := gpuexport.Run(gpuexport.Options{
			Width: 772, Height: 636, Scale: *scale, FontFile: path, Theme: theme,
			Frames: 1, FPS: 60, Title: "Gallery GPU export", TestOnlySoftware: *software,
			Initialize: func(r *fluidui.Renderer) error {
				app.MeasureWidget = r.MeasureWidget
				return app.Layout(fluidui.Rect{W: 772, H: 636})
			},
			RenderFrame: func(r *fluidui.Renderer, _ int) error {
				r.Clear()
				paint(r)
				app.Draw(r)
				return nil
			},
			FramePath: func(int) string { return *output },
		})
		if *diagnostics != "" {
			err = errors.Join(err, gpuexport.WriteEvidence(*diagnostics, evidence))
		}
		if err == nil {
			log.Printf("GPU export: %s", evidence.Device.String())
		}
		return err
	}
	policy, err := gpudevice.Configure(*software)
	if err != nil {
		return err
	}
	var backend *gpudraw.Backend
	surface := &demosurface.Surface{Theme: theme, Options: gpudraw.Options{FontFile: path, SystemFonts: true}}
	createRenderer := func(w, h int, density float64) (*fluidui.Renderer, error) {
		r, err := surface.Resize(w, h, density)
		if err == nil {
			backend = surface.Backend
		}
		return r, err
	}
	r, err := createRenderer(772, 636, *scale)
	if err != nil {
		return err
	}
	game := &galleryGame{Stage: &stage.Stage{
		UI: app, Renderer: r, Paint: paint, Width: 772, Height: 636,
		FrameLimit: *frames, ResizeRendererWithScale: createRenderer,
		GPUFrame: func() *gpu.Image { return backend.Image() },
	}, policy: policy, report: galleryDiagnostics{Renderer: "GPU widget pipeline", ProcessID: os.Getpid()}}
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "scale" {
			game.RenderScale = *scale
		}
	})
	if *frames > 0 {
		game.RenderScale = *scale
	}
	defer game.Close()
	app.MeasureWidget = r.MeasureWidget
	if err = app.Layout(fluidui.Rect{W: 772, H: 636}); err != nil {
		return err
	}
	var lastBackend *gpudraw.Backend
	var last gpudraw.Stats
	game.FrameObserver = func(frame stage.FrameMetrics) {
		if lastBackend != backend {
			last, lastBackend = gpudraw.Stats{}, backend
		}
		stats := backend.Stats()
		game.report.RenderedFrames++
		game.report.DrawSubmissions += stats.DrawCalls - last.DrawCalls
		game.report.Primitives += stats.Primitives - last.Primitives
		last = stats
		if *diagnostics != "" && game.report.RenderedFrames == 1 {
			game.frameError = game.report.write(*diagnostics)
		}
	}
	if *diagnostics != "" {
		defer func() { runErr = errors.Join(runErr, game.report.write(*diagnostics)) }()
	}
	gpu.SetWindowSize(772, 636)
	stage.SyncToDisplay()
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	gpu.SetWindowSizeLimits(360, 360, 4096, 2160)
	gpu.SetWindowTitle("Australis - Go renderer")
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary()}); err != nil {
		return err
	}
	if game.frameError != nil {
		return game.frameError
	}
	if !game.report.Initialized || game.report.RenderedFrames == 0 || game.report.DrawSubmissions == 0 {
		return fmt.Errorf("gallery ended without a verified GPU frame")
	}
	return nil
}

type galleryGame struct {
	*stage.Stage
	policy     *gpudevice.Policy
	report     galleryDiagnostics
	frameError error
}

func (g *galleryGame) Update() error {
	if g.frameError != nil {
		return g.frameError
	}
	if !g.report.Initialized {
		device, err := g.policy.Verify()
		if err != nil {
			return err
		}
		g.report.Device, g.report.Initialized = device, true
		log.Printf("Gallery GPU: %s", device.String())
	}
	return g.Stage.Update()
}

type galleryDiagnostics struct {
	ProcessID       int            `json:"process_id"`
	Renderer        string         `json:"renderer"`
	Device          gpudevice.Info `json:"device"`
	Initialized     bool           `json:"initialized"`
	RenderedFrames  int            `json:"rendered_frames"`
	DrawSubmissions uint64         `json:"backend_draw_submissions"`
	Primitives      uint64         `json:"backend_primitives"`
}

func (d *galleryDiagnostics) write(path string) error {
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0644)
}

func validateGalleryOptions(output string, scale float64, frames int, software bool) error {
	if output != "" && !software {
		return fmt.Errorf("--png requires explicit --software; hardware readback is disabled")
	}
	if math.IsNaN(scale) || math.IsInf(scale, 0) || scale < .5 || scale > 2 || frames < 0 {
		return fmt.Errorf("scale must be 0.5-2 and frames must be nonnegative")
	}
	if software && output == "" && (frames < 1 || frames > 600) {
		return fmt.Errorf("--software requires --png or 1-600 bounded updates")
	}
	return nil
}

// GPU's empty path selects embedded Inter. CPU reference backends require a file.
func galleryFont(path, backend string) (string, error) {
	if path == "" {
		if backend == "gpu" {
			return "", nil
		}
		path = "assets/Inter.ttf"
	}
	return filepath.Abs(path)
}
