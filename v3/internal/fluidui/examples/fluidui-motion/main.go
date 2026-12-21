// Command fluidui-motion is the kitchen-sink tour of the shared motion system.
// It uses native FluidUI widgets only; no ASMR, HTML or browser is involved.
//
// From fluidui/:
//
//	CGO_ENABLED=0 go run -buildvcs=false ./examples/fluidui-motion
package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

const (
	windowWidth  = 1360
	windowHeight = 900
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

type app struct {
	ui         *fluidui.UI
	status     *fluidui.Widget
	spring     *springLab
	values     *valueLab
	builder    *builderLab
	timeline   *timelineLab
	flip       *flipLab
	presence   *presenceLab
	variants   []string
	keyframes  []string
	texts      []string
	wipes      []string
	inview     []string
	inviewPct  float64
	inviewN    int
	scrollV    animations.ScrollVelocityTracker
	cssPlaying bool
	cssQueue   []string
	cssNext    float64
	page       int
}

func newApp() (*app, error) {
	a := &app{ui: fluidui.NewUI()}
	a.ui.SetSkin(borealis.Skin())
	a.timeline = newTimelineLab(a)
	a.spring = newSpringLab(a)
	a.values = newValueLab(a)
	a.builder = newBuilderLab(a)
	a.flip = newFlipLab(a)
	a.presence = newPresenceLab(a)
	if err := a.buildTree(); err != nil {
		return nil, err
	}
	return a, nil
}

func (a *app) buildTree() error {
	header := a.header()
	board := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Wrap: fluidui.Wrap, Gap: 16,
		Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart,
	},
		a.easingSection(),
		a.presetSection(),
		a.spring.section(),
		a.values.section(),
		a.builder.timelineSection(),
		a.builder.pluginsSection(),
		a.keyframesSection(),
		a.timeline.section(),
		a.variantsSection(),
		a.gesturesSection(),
		a.textSection(),
		a.wipesSection(),
		a.presence.section(),
		a.inViewSection(),
		a.filtersSection(),
		a.flip.section(),
		a.apiSection(),
	).ID("motion-board")
	scroll := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, board).ID("motion-page").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)})
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(20), Gap: 14}, header, scroll).ID("motion-app")
	if err := a.ui.AddTree(root); err != nil {
		return err
	}
	// AddTree clones the element tree. Labs address mounted widgets by ID.
	a.status, _ = a.ui.Lookup("motion-status")
	a.presence.reset()
	a.builder.prime()
	a.spring.trigger(0)
	a.setStatus("Kitchen sink ready. Hover, press, drag and scroll.")
	return nil
}

func (a *app) header() fluidui.Element {
	reduced := fluidui.Switch().ID("reduced-motion").OnChange(func(on bool) {
		a.ui.ReducedMotion = on
		if on {
			a.setStatus("Reduced motion: transitions snap and text effects stop.")
		} else {
			a.setStatus("Reduced motion off: full animation restored.")
		}
	})
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Gap: 16, AlignItems: fluidui.AlignCenter, Wrap: fluidui.Wrap, NoShrink: true,
	},
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2, Grow: 1, MinWidth: fluidui.Px(280)},
			fluidui.NewText("FluidUI Motion Kitchen Sink", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("motion-title"),
			fluidui.NewText("Every shared motion API, live on native widgets: easing, springs, keyframes, timelines, variants, gestures, scroll, FLIP, filters, text and wipes.", fluidui.TextProps{Truncate: true}).ID("motion-copy"),
			fluidui.Text("Starting…").ID("motion-status").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		).ID("motion-heading"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Reduced motion", fluidui.TextProps{Truncate: true}).ID("reduced-label"),
			reduced,
			fluidui.Button("Replay everything").ID("replay-all").OnClick(func() {
				a.replayAll()
			}),
		).ID("motion-header-actions"),
	).ID("motion-header")
}

func (a *app) replayAll() {
	for _, id := range append(append(append(append([]string{}, a.texts...), a.wipes...), a.keyframes...), a.variants...) {
		_ = a.ui.ReplayMotion(id)
	}
	a.timeline.restart()
	a.spring.trigger(a.ui.AnimationTime)
	a.values.replay()
	a.flip.swap(a.ui.AnimationTime)
	a.builder.restart()
	a.builder.runPath(a.ui.AnimationTime)
	a.builder.setDraw(.75)
	a.playCSS("bounce")
	a.setStatus("Replayed text, wipes, keyframes, variants, timeline, spring, values, FLIP, the timeline builder and presets.")
}

func (a *app) setStatus(text string) {
	if a.status != nil {
		a.status.Text = text
	}
}

func (a *app) sectionElement(id, title, description string, children ...fluidui.Element) fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{Title: title, Description: description}, children...).ID(id).
		WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(610), Grow: 1, MinWidth: fluidui.Px(430), Gap: 12})
}

func row(id string, children ...fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter, Wrap: fluidui.Wrap}, children...).ID(id)
}

func run() error {
	timelineTime := flag.Float64("timeline-time", -1, "pause timeline at this time for inspection; negative keeps playback")
	timelineRate := flag.Float64("timeline-rate", 1, "initial timeline playback rate")
	preset := flag.String("preset", "", "play an Animate.css preset on startup")
	dark := flag.Bool("dark", true, "start with the FluidUI dark theme")
	frames := flag.Int("frames", 0, "exit after a bounded number of updates")
	capture := flag.String("capture", "", "write one GPU-rendered PNG and exit")
	scaleFlag := flag.Float64("scale", 0, "physical pixels per logical pixel; zero follows the monitor")
	scroll := flag.Float64("scroll", 0, "scroll the demo page to this offset before the first frame")
	flag.Parse()
	if *frames < 0 {
		return fmt.Errorf("frames must not be negative")
	}
	if *capture != "" && *frames == 0 {
		*frames = 120
	}
	a, err := newApp()
	if err != nil {
		return err
	}
	theme := borealis.Light()
	if *dark {
		theme = borealis.Dark()
	}
	scale := *scaleFlag
	if scale <= 0 {
		scale = stage.DefaultRenderScale()
	}
	width, height := int(math.Ceil(float64(windowWidth)*scale)), int(math.Ceil(float64(windowHeight)*scale))
	backend, err := gpudraw.NewWithOptions(width, height, scale, gpudraw.Options{FontData: assets.Manrope, SystemFonts: true})
	if err != nil {
		return err
	}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, width, height, scale, theme, backend)
	if err != nil {
		backend.Close()
		return err
	}
	renderer.Font = "Manrope"
	a.ui.MeasureWidget = renderer.MeasureWidget
	game := &stage.Stage{
		UI:         a.ui,
		Renderer:   renderer,
		Width:      windowWidth,
		Height:     windowHeight,
		OnDemand:   true,
		FrameLimit: *frames,
		GPUFrame:   func() *gpu.Image { return backend.Image() },
	}
	if *frames > 0 {
		// A bounded run uses a deterministic 60 Hz UI clock, so a capture at a
		// given draw sees the same motion state on every machine.
		simulatedFrames := 0
		game.UIClock = func() time.Duration {
			return time.Duration(simulatedFrames) * time.Second / 60
		}
		game.Tick = func() bool {
			simulatedFrames++
			return false
		}
	}
	defer game.Close()
	if err := a.ui.Layout(fluidui.Rect{W: windowWidth, H: windowHeight}); err != nil {
		return err
	}
	if err := a.inspectPreview(*preset, *timelineTime, *timelineRate); err != nil {
		return err
	}
	if *scroll > 0 {
		if err := a.ui.ScrollTo("motion-page", 0, *scroll); err != nil {
			return err
		}
	}
	if w, ok := a.ui.Lookup("inview-scroll"); ok {
		a.inviewScrolled(fluidui.ScrollOffset{Y: w.ScrollY})
	}

	var captureErr error
	captured := false
	if *capture != "" {
		game.FrameObserver = func(metrics stage.FrameMetrics) {
			if captured || metrics.Draw < 24 {
				return
			}
			captured = true
			captureErr = saveFrame(backend.Image(), *capture)
		}
	}
	gpu.SetWindowSize(windowWidth, windowHeight)
	gpu.SetWindowSizeLimits(980, 700, 1920, 1200)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	gpu.SetWindowTitle("FluidUI Motion Kitchen Sink")
	runErr := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{
		GraphicsLibrary: graphicsLibrary(),
		InitUnfocused:   *capture != "",
	})
	if *capture != "" && !captured {
		captureErr = fmt.Errorf("no GPU frame was available for capture")
	}
	if runErr == nil && game.DrawCount == 0 {
		runErr = fmt.Errorf("the app ended without a draw")
	}
	return errors.Join(runErr, captureErr)
}

func graphicsLibrary() gpu.GraphicsLibrary {
	switch runtime.GOOS {
	case "darwin":
		return gpu.GraphicsLibraryMetal
	case "windows":
		return gpu.GraphicsLibraryDirectX
	default:
		return gpu.GraphicsLibraryOpenGL
	}
}

func saveFrame(source *gpu.Image, path string) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	pixels := image.NewRGBA(source.Bounds())
	source.ReadPixels(pixels.Pix)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(file, pixels); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
