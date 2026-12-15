// render exports a gallery scene from the initialized GPU renderer.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpuexport"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	view := flag.String("view", "controls", "gallery reference scene")
	dark := flag.Bool("dark", false, "neutral dark theme")
	output := flag.String("png", "artifacts/go-light.png", "GPU framebuffer PNG destination")
	diagnostics := flag.String("diagnostics", "", "write actual GPU device and completed framebuffer export evidence as JSON")
	width := flag.Int("width", 772, "logical viewport width")
	height := flag.Int("height", 636, "logical viewport height")
	scale := flag.Float64("scale", 1, "device pixel ratio, between 0.5 and 2")
	font := flag.String("font", "assets/Inter.ttf", "Inter font file")
	software := flag.Bool("software", false, "test only: execute GPU shaders with a software graphics device")
	flag.BoolVar(software, "test-only-software", false, "alias for --software")
	flag.Parse()
	if !*software {
		return fmt.Errorf("PNG export requires explicit --software; hardware readback is disabled")
	}
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flag.Args())
	}
	if *output == "" {
		return fmt.Errorf("--png must name an output file")
	}
	fontPath, err := filepath.Abs(*font)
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
	evidence, err := gpuexport.Run(gpuexport.Options{
		Width: *width, Height: *height, Scale: *scale, FontFile: fontPath, Theme: theme,
		Frames: 1, FPS: 60, Title: "Gallery GPU export", TestOnlySoftware: *software,
		Initialize: func(r *fluidui.Renderer) error {
			app.MeasureWidget = r.MeasureWidget
			return app.Layout(fluidui.Rect{W: float64(*width), H: float64(*height)})
		},
		RenderFrame: func(r *fluidui.Renderer, _ int) error {
			r.Clear()
			paint(r)
			app.Draw(r)
			return nil
		},
		FramePath: func(int) string { return *output },
	})
	if err != nil {
		return err
	}
	if *diagnostics != "" {
		if err := gpuexport.WriteEvidence(*diagnostics, evidence); err != nil {
			return err
		}
	}
	log.Printf("Rendered %s with %s; %d GPU draw submissions, %d framebuffer readback", *output, evidence.Device.String(), evidence.DrawSubmissions, evidence.Readbacks)
	return nil
}
