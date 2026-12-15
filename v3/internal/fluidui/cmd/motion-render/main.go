// motion-render exports Forma UI through GPU shaders on an explicit software graphics device.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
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
	width := flag.Int("width", 1360, "logical viewport width")
	height := flag.Int("height", 880, "logical viewport height")
	scale := flag.Float64("scale", 1, "GPU target scale, between 0.5 and 2")
	dark := flag.Bool("dark", true, "neutral dark theme; use --dark=false for light")
	light := flag.Bool("light", false, "neutral light theme")
	startAt := flag.Float64("time", 2, "initial animation time in seconds, from 0 to 20")
	paused := flag.Bool("paused", false, "start with playback paused, matching the native --paused state")
	frames := flag.Int("frames", 1, "number of PNG animation frames, from 1 to 1800")
	fps := flag.Int("fps", 30, "animation frames per second, from 1 to 60")
	output := flag.String("output", "artifacts/motion-frames", "output directory for frame-000000.png and capture.json")
	pngPath := flag.String("png", "", "single-frame PNG destination (requires --frames=1)")
	shape := flag.String("shape", "", "initial study: helix, orbit, wave, or wails")
	tour := flag.Bool("tour", false, "demonstrate controls through UI pointer events (dark theme, at least 1050×800)")
	diagnostics := flag.String("diagnostics", "", "write verified device and completed export evidence as JSON")
	software := flag.Bool("software", false, "required: execute GPU shaders with a software graphics device")
	flag.BoolVar(software, "test-only-software", false, "alias for --software")
	font := flag.String("font", "assets/Inter.ttf", "Inter font file")
	flag.Parse()
	if !*software {
		return fmt.Errorf("PNG export requires explicit --software; hardware readback is disabled")
	}
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flag.Args())
	}
	if *width < 360 || *height < 360 || *width > 4096 || *height > 2160 || !finite(*scale) || *scale < .5 || *scale > 2 {
		return fmt.Errorf("width must be 360–4096, height 360–2160, and scale 0.5–2")
	}
	if !finite(*startAt) || *startAt < 0 || *startAt > 20 || *frames < 1 || *frames > 1800 || *fps < 1 || *fps > 60 {
		return fmt.Errorf("time must be 0–20 seconds, frames 1–1800, and fps 1–60")
	}
	if *pngPath != "" && *frames != 1 {
		return fmt.Errorf("--png requires --frames=1; use --output for an animation sequence")
	}
	if *tour && (*width < 1050 || *height < 800 || *light || !*dark) {
		return fmt.Errorf("--tour requires a dark starting theme and a viewport of at least 1050×800")
	}
	if *tour && *paused {
		return fmt.Errorf("--tour requires playback to start playing; omit --paused for the tour")
	}
	pixelWidth, pixelHeight := int(float64(*width)**scale), int(float64(*height)**scale)
	if int64(pixelWidth)*int64(pixelHeight) > gpudraw.MaxSurfacePixels {
		return fmt.Errorf("requested GPU target exceeds the %d-pixel surface limit", gpudraw.MaxSurfacePixels)
	}
	fontPath, err := filepath.Abs(*font)
	if err != nil {
		return err
	}
	theme := fluidui.NeutralDark()
	if !*dark || *light {
		theme = fluidui.NeutralLight()
	}
	demo, err := newExportDemo(theme, *shape, *startAt, *paused)
	if err != nil {
		return err
	}
	directory := *output
	if *pngPath != "" {
		directory = filepath.Dir(*pngPath)
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}
	walkthrough := motionTour{}
	evidence, err := gpuexport.Run(gpuexport.Options{
		Width: *width, Height: *height, Scale: *scale, FontFile: fontPath, Theme: theme,
		Frames: *frames, FPS: *fps, Title: "Forma GPU export", TestOnlySoftware: *software,
		Initialize: func(r *fluidui.Renderer) error {
			demo.UI.MeasureWidget = r.MeasureWidget
			return demo.Layout(fluidui.Rect{W: float64(*width), H: float64(*height)})
		},
		RenderFrame: func(r *fluidui.Renderer, frame int) error {
			elapsed := float64(frame) / float64(*fps)
			demo.Advance(elapsed)
			if *tour {
				if err := walkthrough.advance(demo, elapsed); err != nil {
					return fmt.Errorf("tour at %.2fs: %w", elapsed, err)
				}
			}
			if err := demo.Layout(fluidui.Rect{W: float64(*width), H: float64(*height)}); err != nil {
				return err
			}
			demo.PaintPrepared(r)
			demo.UI.DrawPrepared(r)
			return demo.RenderError()
		},
		FramePath: func(frame int) string {
			if *pngPath != "" {
				return *pngPath
			}
			return filepath.Join(directory, fmt.Sprintf("frame-%06d.png", frame))
		},
	})
	if err != nil {
		return err
	}
	if *diagnostics != "" {
		if err := gpuexport.WriteEvidence(*diagnostics, evidence); err != nil {
			return err
		}
	}
	if *pngPath != "" {
		log.Printf("Rendered %s with %s; %d framebuffer readback", *pngPath, evidence.Device.String(), evidence.Readbacks)
		return nil
	}
	metadata, err := json.MarshalIndent(struct {
		Renderer string             `json:"renderer"`
		GPU      gpuexport.Evidence `json:"gpu"`
		Width    int                `json:"width"`
		Height   int                `json:"height"`
		Scale    float64            `json:"scale"`
		Dark     bool               `json:"dark"`
		Start    float64            `json:"startTime"`
		Frames   int                `json:"frames"`
		FPS      int                `json:"fps"`
		Pattern  string             `json:"pattern"`
		Tour     bool               `json:"tour"`
		Paused   bool               `json:"paused"`
		Events   []tourEvent        `json:"events,omitempty"`
	}{"gpudraw + fluidui.NewGPURenderer", evidence, *width, *height, *scale, theme.Dark, *startAt, *frames, *fps, "frame-%06d.png", *tour, *paused, walkthrough.events}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(directory, "capture.json"), append(metadata, '\n'), 0644); err != nil {
		return err
	}
	log.Printf("Rendered %d FluidUI frames to %s with %s; %d framebuffer readbacks", *frames, directory, evidence.Device.String(), evidence.Readbacks)
	return nil
}

func newExportDemo(theme fluidui.Theme, shape string, startAt float64, paused bool) (*gallery.MotionDemo, error) {
	demo, err := gallery.NewMotionDemo(theme)
	if err != nil {
		return nil, err
	}
	if shape != "" {
		if err := demo.SetShape(shape); err != nil {
			return nil, err
		}
	}
	demo.Seek(startAt)
	demo.SetPlaying(!paused)
	return demo, nil
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// motionTour drives the same pointer handlers as the window adapter. Each cue
// validates the resulting application state, so a missed hit cannot pass as a
// successful demonstration. Times are elapsed capture seconds, not playhead time.
type motionTour struct {
	next   int
	events []tourEvent
}

type tourEvent struct {
	At       float64 `json:"elapsed"`
	Action   string  `json:"action"`
	Shape    string  `json:"shape"`
	Spread   float64 `json:"spread"`
	Playhead float64 `json:"playhead"`
	Dark     bool    `json:"dark"`
	Playing  bool    `json:"playing"`
}

func (tour *motionTour) advance(demo *gallery.MotionDemo, elapsed float64) error {
	for tour.next < 5 && elapsed >= float64(tour.next+1)*3 {
		action, err := runTourCue(demo, tour.next)
		if err != nil {
			return err
		}
		canvas, err := controlBounds(demo.UI, "motion-canvas")
		if err != nil {
			return err
		}
		demo.UI.PointerMove(canvas.X+canvas.W/2, canvas.Y+canvas.H/2)
		tour.events = append(tour.events, tourEvent{elapsed, action, demo.Field.Shape, demo.Field.Spread, demo.Field.Time, demo.Theme.Dark, demo.Playing})
		tour.next++
	}
	return nil
}

func runTourCue(demo *gallery.MotionDemo, cue int) (string, error) {
	switch cue {
	case 0, 2:
		shape := "orbit"
		if cue == 2 {
			shape = "wave"
		}
		if err := clickControl(demo.UI, "motion-"+shape); err != nil {
			return "", err
		}
		if demo.Field.Shape != shape {
			return "", fmt.Errorf("study click did not select %s", shape)
		}
		return "Select " + shape + " study", nil
	case 1:
		if err := dragSlider(demo.UI, "motion-spread", (demo.Field.Spread-.55)/.95, (1.3-.55)/.95); err != nil {
			return "", err
		}
		if math.Abs(demo.Field.Spread-1.3) > .011 {
			return "", fmt.Errorf("spread slider ended at %.3f, expected 1.30", demo.Field.Spread)
		}
		return "Drag spread slider to 130%", nil
	case 3:
		if err := clickControl(demo.UI, "motion-theme"); err != nil {
			return "", err
		}
		if demo.Theme.Dark {
			return "", fmt.Errorf("theme click did not enable light mode")
		}
		return "Switch to light mode", nil
	case 4:
		if err := clickControl(demo.UI, "motion-play"); err != nil {
			return "", err
		}
		if demo.Playing {
			return "", fmt.Errorf("pause click did not stop playback")
		}
		if err := dragSlider(demo.UI, "motion-seek", demo.Field.Time/20, .4); err != nil {
			return "", err
		}
		if demo.Playing || math.Abs(demo.Field.Time-8) > .011 {
			return "", fmt.Errorf("timeline scrub did not pause at 8 seconds")
		}
		return "Pause and scrub timeline to 8 seconds", nil
	default:
		return "", fmt.Errorf("unknown tour cue %d", cue)
	}
}

func controlBounds(app *fluidui.UI, id string) (fluidui.Rect, error) {
	b, ok := app.Bounds(id)
	if !ok || b.W <= 16 || b.H <= 0 || !app.Viewport.Contains(b.X+b.W/2, b.Y+b.H/2) {
		return fluidui.Rect{}, fmt.Errorf("control %s has no visible hit target", id)
	}
	return b, nil
}

func clickControl(app *fluidui.UI, id string) error {
	b, err := controlBounds(app, id)
	if err != nil {
		return err
	}
	x, y := b.X+b.W/2, b.Y+b.H/2
	app.PointerMove(x, y)
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	return nil
}

func dragSlider(app *fluidui.UI, id string, from, to float64) error {
	b, err := controlBounds(app, id)
	if err != nil {
		return err
	}
	// Sliders reserve an eight-pixel thumb radius at each end of the track.
	x, y := b.X+8+from*(b.W-16), b.Y+b.H/2
	target := b.X + 8 + to*(b.W-16)
	app.PointerMove(x, y)
	app.PointerDown(x, y)
	app.PointerMove(target, y)
	app.PointerUp(target, y)
	return nil
}
