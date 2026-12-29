package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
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
	component := flag.String("component", "button", "initial component ID; --list shows all IDs")
	list := flag.Bool("list", false, "list the native component catalogue and exit")
	listThemes := flag.Bool("list-themes", false, "list built-in theme IDs and exit")
	dark := flag.Bool("dark", false, "use the selected palette in dark mode")
	width := flag.Int("width", 1200, "logical window width")
	height := flag.Int("height", 800, "logical window height")
	preset := flag.String("theme", "neutral", "theme palette; --list-themes shows all IDs")
	radius := flag.String("radius", "", "override the preset's radius in logical pixels (zero for square)")
	scale := flag.Float64("scale", stage.DefaultRenderScale(), "device scale, 0.5 to 2; defaults to the current display density")
	font := flag.String("font", "assets/Inter.ttf", "font file")
	hintedText := flag.Bool("hinted-text", false, "use light-hinted glyph textures; requires the optional FreeType library")
	software := flag.Bool("software", false, "explicit WARP or llvmpipe shader execution for visual checks")
	frames := flag.Int("frames", 0, "exit after this many updates, zero runs until closed")
	capture := flag.String("capture", "", "capture this component's shader output; requires --software")
	all := flag.String("capture-all", "", "capture every catalog entry in this directory; requires --software")
	expanded := flag.Bool("expanded", false, "activate the selected example's popup, disclosure or notification")
	flag.Parse()
	if *listThemes {
		for _, preset := range fluidui.ThemePresets() {
			fmt.Printf("%-20s %s\n", preset, preset.Label())
		}
		return nil
	}
	if *list {
		for _, entry := range gallery.Components() {
			fmt.Printf("%-20s %s\n", entry.ID, entry.Name)
		}
		return nil
	}
	if err := validate(*width, *height, *scale, *frames, *software, *capture, *all); err != nil {
		return err
	}
	policy, err := gpudevice.Configure(*software)
	if err != nil {
		return err
	}
	if *capture != "" || *all != "" {
		if *frames == 0 {
			// Updates can outnumber draws when PNG encoding misses a frame.
			*frames = 120 + len(gallery.Components())*12
		}
	}
	mode := fluidui.LightMode
	if *dark {
		mode = fluidui.DarkMode
	}
	theme, err := catalogTheme(*preset, mode, *radius)
	if err != nil {
		return err
	}
	catalog, err := gallery.NewComponentCatalog(theme)
	if err != nil {
		return err
	}
	if err := catalog.Select(*component); err != nil {
		return err
	}
	var backend *gpudraw.Backend
	fontOptions := gpudraw.Options{FontFile: *font, SystemFonts: true}
	if *hintedText {
		fontOptions.Hinting = gpudraw.HintingLight
	}
	surface := &demosurface.Surface{Theme: catalog.Theme, Options: fontOptions}
	create := func(w, h int, density float64) (*fluidui.Renderer, error) {
		r, err := surface.Resize(w, h, density)
		if err == nil {
			backend = surface.Backend
		}
		return r, err
	}
	r, err := create(*width, *height, *scale)
	if err != nil {
		return err
	}
	game := &stage.Stage{UI: catalog.UI, Renderer: r, Width: *width, Height: *height, FrameLimit: *frames, ResizeRendererWithScale: create, OnDemand: true,
		GPUFrame: func() *gpu.Image { return backend.Image() }}
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "scale" {
			game.RenderScale = *scale
		}
	})
	if *frames > 0 {
		game.RenderScale = *scale
	}
	defer game.Close()
	gpuGame := &catalogGame{Stage: game, policy: policy}
	catalog.OnThemeChange = game.SetTheme
	prepare := func(id string) error {
		if err := catalog.Select(id); err != nil {
			return err
		}
		catalog.UI.MeasureWidget = game.Renderer.MeasureWidget
		if err := catalog.UI.Layout(fluidui.Rect{W: float64(*width), H: float64(*height)}); err != nil {
			return err
		}
		if *expanded {
			return expandExample(catalog)
		}
		return nil
	}
	if err := prepare(*component); err != nil {
		return err
	}
	var captureErr error
	completed := 0
	if *capture != "" || *all != "" {
		entries := []gallery.ComponentInfo{{ID: *component}}
		if *all != "" {
			entries = gallery.Components()
			if err := prepare(entries[0].ID); err != nil {
				return err
			}
		}
		game.UIClock = func() time.Duration { return 0 }
		game.ScriptedInput = func(*fluidui.UI) error { return nil }
		last := 0
		game.FrameObserver = func(metrics stage.FrameMetrics) {
			if captureErr != nil || completed >= len(entries) || metrics.Draw-last < 3 {
				return
			}
			path := *capture
			if *all != "" {
				path = filepath.Join(*all, entries[completed].ID+".png")
			}
			captureErr = writeCapture(path, backend.Image(), gpuGame.device)
			if captureErr != nil {
				game.FrameLimit = metrics.Update
				return
			}
			fmt.Println(path)
			completed++
			last = metrics.Draw
			if completed == len(entries) {
				game.FrameLimit = metrics.Update
				return
			}
			captureErr = prepare(entries[completed].ID)
		}
	}
	gpu.SetWindowTitle("Australis · Native Go · GPU")
	gpu.SetWindowSize(*width, *height)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	gpu.SetWindowSizeLimits(360, 360, 4096, 2160)
	stage.SyncToDisplay()
	// Bounded captures must finish even while another window has focus.
	gpu.SetRunnableOnUnfocused(*frames > 0)
	if err := gpu.RunGameWithOptions(gpuGame, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary()}); err != nil {
		return err
	}
	if captureErr != nil {
		return captureErr
	}
	if *all != "" && completed != len(gallery.Components()) || *capture != "" && completed == 0 {
		return fmt.Errorf("frame limit ended before all captures completed")
	}
	return nil
}

func catalogTheme(preset string, mode fluidui.ThemeMode, radius string) (fluidui.Theme, error) {
	theme, err := fluidui.NewTheme(fluidui.ThemePreset(preset), mode)
	if err != nil {
		return fluidui.Theme{}, err
	}
	if radius != "" {
		theme.Radius, err = strconv.ParseFloat(radius, 64)
		if err != nil {
			return fluidui.Theme{}, fmt.Errorf("invalid --radius: %w", err)
		}
	}
	return theme, theme.Validate()
}

func validate(width, height int, scale float64, frames int, software bool, capture, all string) error {
	if width < 360 || height < 360 || width > 4096 || height > 2160 || !(scale >= .5 && scale <= 2) || frames < 0 {
		return fmt.Errorf("invalid dimensions, scale or frame limit")
	}
	if capture != "" && all != "" {
		return fmt.Errorf("choose --capture or --capture-all")
	}
	if (capture != "" || all != "") && !software {
		return fmt.Errorf("framebuffer capture requires explicit --software; hardware readback is disabled")
	}
	return nil
}
