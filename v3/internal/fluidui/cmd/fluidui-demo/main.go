package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/inpututil"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/transitioneditor"
	components "github.com/wailsapp/wails/v3/internal/templates/fluid-components/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	workspace := flag.Bool("workspace", false, "show the dockable FluidUI workspace study")
	study := flag.String("study", "", "show a Borealis study: workspace, controls, dynamic, transitions or morphs")
	familyName := flag.String("family", "borealis", "widget family: borealis or australis (Australis)")
	component := flag.String("component", "", "open a component ID from --list")
	search := flag.String("search", "", "filter the component catalogue")
	list := flag.Bool("list", false, "list available component examples and exit")
	inspect := flag.Bool("inspect", false, "open the live element inspector")
	showGallery := flag.Bool("gallery", false, "show the full FluidUI component gallery")
	dark := flag.Bool("dark", false, "use the dark theme")
	hintedText := flag.Bool("hinted-text", false, "use FreeType light hinting for cached glyphs (requires FreeType)")
	frames := flag.Int("frames", 0, "exit after a bounded number of updates; zero stays open")
	software := flag.Bool("test-only-software", false, "bounded tests only: run shaders on verified software rendering")
	section := flag.String("section", "", "scroll the gallery to a section ID before presenting")
	capture := flag.String("capture", "", "write one GPU-rendered PNG and exit")
	renderScale := flag.Float64("scale", 0, "pixels per logical pixel; zero follows the display")
	captureAfter := flag.Int("capture-after", 3, "with --capture, draw continuously and take the picture at this draw, for content that arrives late such as PDF thumbnails")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flag.Args())
	}
	family, err := catalogueFamily(*familyName)
	if err != nil {
		return err
	}
	if *list {
		listCatalogue(os.Stdout, *search, family)
		return nil
	}
	coreCatalogue := family == gallery.CatalogueAustralis
	if *component != "" {
		if *workspace || *study != "" {
			return fmt.Errorf("--component cannot be combined with --workspace or --study")
		}
		example, err := catalogueExample(*component, family)
		if err != nil {
			return err
		}
		coreCatalogue = example.Component != ""
		if !coreCatalogue {
			*showGallery = true
			*section = example.Section
		}
	}
	if coreCatalogue && (*workspace || *study != "") {
		return fmt.Errorf("workspace and studies use the Borealis family")
	}
	if *inspect && !coreCatalogue && !*workspace && *study == "" {
		*showGallery = true
	}
	if *search != "" && !coreCatalogue {
		*showGallery = true
	}
	if *inspect && *study != "" {
		return fmt.Errorf("--inspect supports the catalogue and workspace; studies have their own editing tools")
	}
	if *frames < 0 || *software && *frames == 0 {
		return fmt.Errorf("software rendering requires a positive frame limit")
	}
	if *capture != "" && *frames == 0 {
		*frames = max(8, *captureAfter+5)
	}
	if (*showGallery && *workspace) || (*study != "" && (*showGallery || *workspace)) {
		return fmt.Errorf("choose one of --gallery, --workspace or --study")
	}
	build := func(dark bool) (shownDemo, error) { return shown(fluiduidemo.NewApplication(dark)) }
	if *showGallery {
		build = func(dark bool) (shownDemo, error) { return shownGallery(components.New(dark)) }
	}
	if *workspace {
		build = func(dark bool) (shownDemo, error) { return shown(fluiduidemo.NewWorkspace(dark)) }
	}
	if *study != "" {
		build = func(dark bool) (shownDemo, error) { return shown(fluiduidemo.NewStudy(dark, *study)) }
	}
	var catalog *gallery.ComponentCatalog
	if coreCatalogue {
		build = func(dark bool) (shownDemo, error) {
			var err error
			catalog, err = newCatalogue(family, dark, *component, *search)
			if err != nil {
				return nil, err
			}
			return &fluiduidemo.Demo{UI: catalog.UI, Dark: dark}, nil
		}
	}
	app, err := build(*dark)
	if err != nil {
		return err
	}
	defer app.Close()
	if catalog != nil {
		defer catalog.Close()
	}
	if g, ok := app.(*components.Demo); ok && *search != "" {
		g.FilterCatalogue(*search)
	}
	if app.View().Motion == nil {
		app.View().Motion = borealis.Skin().Motion()
	}
	if reduced, err := stage.SystemReducedMotion(); err == nil {
		app.View().ReducedMotion = reduced
	}
	themeFor := fluiduidemo.ApplicationTheme
	if *showGallery || *workspace {
		themeFor = func(dark bool) fluidui.Theme {
			if dark {
				return borealis.Dark()
			}
			return borealis.Light()
		}
	}
	if coreCatalogue {
		themeFor = func(dark bool) fluidui.Theme { return catalogueTheme(family, dark) }
	}
	theme := themeFor(*dark)
	policy, err := gpudevice.Configure(*software)
	if err != nil {
		return err
	}
	width, height := 1280, 820
	if *showGallery || *workspace {
		width, height = 1440, 960
	}
	if *study != "" {
		width, height = 1440, 1000
	}
	if *study == "morphs" {
		width, height = 1280, 900
	}
	scale := stage.DefaultRenderScale()
	if *renderScale > 0 {
		scale = *renderScale
	}
	fontData, err := assets.Fonts.ReadFile("Inter.ttf")
	if err != nil {
		return err
	}
	fontName := "Inter"
	fontOptions := gpudraw.Options{FontData: fontData, SystemFonts: true}
	if *hintedText {
		fontOptions.Hinting = gpudraw.HintingLight
	}
	surface := &demosurface.Surface{Theme: theme, Options: fontOptions}
	renderer, err := surface.Resize(width, height, scale)
	if err != nil {
		return err
	}
	game := &fluiduiGame{Stage: &stage.Stage{UI: app.View(), Renderer: renderer, Width: width, Height: height, OnDemand: true, FrameLimit: *frames,
		Tick:                    app.Tick,
		GPUFrame:                func() *gpu.Image { return surface.Backend.Image() },
		ResizeRendererWithScale: surface.Resize,
	}, policy: policy, app: app}
	if *frames > 0 {
		game.RenderScale = scale
	}
	// Bounded captures retain their explicit fixtures; interactive demos follow
	// the desktop until the user chooses a theme in the demo controls.
	if *frames == 0 {
		fields := fluidui.PreferenceAll
		flag.Visit(func(f *flag.Flag) {
			if f.Name == "dark" {
				fields &^= fluidui.PreferenceColorScheme
			}
		})
		game.Preferences = stage.FollowSystemPreferences(themeFor(false), themeFor(true), fields)
		game.Preferences.OnChange = func(_ fluidui.SystemPreferences, resolved fluidui.Theme) {
			app.SetThemeState(resolved.Dark)
			surface.Theme = resolved
			if catalog != nil {
				if err := catalog.SetThemeState(resolved); err != nil {
					log.Print(err)
				}
			}
		}
	}

	if catalog != nil {
		catalog.OnThemeChange = func(theme fluidui.Theme) error {
			if err := game.SetTheme(theme); err != nil {
				return err
			}
			surface.Theme = theme
			app.SetThemeState(theme.Dark)
			return nil
		}
	}
	if *inspect {
		parent := "workspace"
		if *workspace {
			parent = "workspace-host"
		}
		if coreCatalogue {
			parent = "catalog-main"
		}
		editor, err := mountInspector(app.View(), parent, transitioneditor.Options{Animations: !app.View().ReducedMotion, Theme: func() fluidui.Theme { return surface.Theme }, Performance: func() transitioneditor.PerformanceSnapshot {
			frames, draws := game.FrameStats(), surface.Backend.Stats()
			return transitioneditor.PerformanceSnapshot{Device: game.deviceDescription, Draws: frames.Draws, Full: frames.Full, Partial: frames.Partial, Retained: frames.Nothing, RepaintedPixels: frames.RepaintedPixels, DrawP50: frames.DrawP50, DrawP95: frames.DrawP95, DrawCalls: draws.DrawCalls, TextureUploads: draws.TextureUploads}
		}})
		if err != nil {
			return err
		}
		if coreCatalogue {
			editor.SetTarget("catalog-page")
		} else if *section != "" {
			editor.SetTarget(*section)
		}
		if catalog != nil {
			catalog.OnSelect = func(string) {
				if err := editor.Refresh(); err != nil {
					log.Print(err)
				}
			}
		}
	}
	var captureErr error
	captured := false
	drawing := *capture != "" && *captureAfter > 3
	game.drawAlways = &drawing
	if *capture != "" {
		game.FrameObserver = func(metrics stage.FrameMetrics) {
			if captured || metrics.Draw < *captureAfter {
				return
			}
			captured = true
			drawing = false
			captureErr = saveFluidUIFrame(surface.Backend.Image(), *capture)
		}
	}
	defer game.Close()
	renderer.Font = fontName
	app.SetOnTheme(func(dark bool) {
		t := themeFor(dark)
		if err := game.SetTheme(t); err != nil {
			log.Print(err)
			return
		}
		surface.Theme = t
	})
	app.View().SetRendererMeasurer(renderer)
	if err = app.View().Layout(fluidui.Rect{W: float64(width), H: float64(height)}); err != nil {
		return err
	}
	if g, ok := app.(*components.Demo); ok && *section != "" {
		if err := g.ShowGallerySection(*section); err != nil {
			return err
		}
	} else if *section != "" {
		bounds, ok := app.View().Bounds(*section)
		if !ok {
			return fmt.Errorf("unknown gallery section %q", *section)
		}
		scrollID := "gallery"
		if *study == "controls" {
			scrollID = "study-controls-scroll"
		}
		if *study == "workspace" {
			scrollID = "study-workspace-scroll"
		}
		if *study == "dynamic" {
			scrollID = "study-dynamic-scroll"
		}
		scroll, ok := app.View().Lookup(scrollID)
		if !ok {
			return fmt.Errorf("section navigation requires a gallery or study view")
		}
		viewport, _ := app.View().Bounds(scrollID)
		if err := app.View().ScrollTo(scrollID, 0, bounds.Y-viewport.Y+scroll.ScrollY); err != nil {
			return err
		}
	}
	gpu.SetWindowSize(width, height)
	gpu.SetWindowSizeLimits(680, 420, 4096, 2160)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	title := "FluidUI · Workspace"
	if *showGallery {
		title = "FluidUI · Native UI Gallery"
	}
	if *workspace {
		title = "FluidUI · Dockable Workspace"
	}
	if *study != "" {
		title = "Borealis · " + *study + " study"
		if *study == "transitions" {
			title = "Borealis · Effects and morphs"
		}
		if *study == "morphs" {
			title = "Borealis · A/B morph editor"
		}
	}
	if coreCatalogue {
		title = string(family) + " · Component catalogue"
	}
	if *inspect {
		title += " · Inspector"
	}
	if *hintedText {
		title += " · Hinted " + fontName
	}
	gpu.SetWindowTitle(title)
	if *frames > 0 {
		gpu.SetRunnableOnUnfocused(true)
	}
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary(), InitUnfocused: *capture != ""}); err != nil {
		return err
	}
	stats := surface.Backend.Stats()
	if !game.verified || game.DrawCount == 0 || stats.DrawCalls == 0 {
		return fmt.Errorf("utility ended without a verified rendered frame")
	}
	if *capture != "" && !captured {
		return fmt.Errorf("no GPU frame was available for capture")
	}
	log.Printf("FluidUI rendered %d frames with %d draw submissions", game.DrawCount, stats.DrawCalls)
	return captureErr
}

func saveFluidUIFrame(source *gpu.Image, path string) error {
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

type fluiduiGame struct {
	*stage.Stage
	policy            *gpudevice.Policy
	app               shownDemo
	verified          bool
	deviceDescription string
	// drawAlways keeps drawing every frame until the picture is taken.
	drawAlways *bool
}

func (g *fluiduiGame) Update() error {
	if g.drawAlways != nil && *g.drawAlways {
		g.Invalidate()
	}
	if !g.verified {
		device, err := g.policy.Verify()
		if err != nil {
			return err
		}
		g.deviceDescription = device.String()
		log.Printf("FluidUI renderer: %s", device.String())
		g.verified = true
	}
	if err := g.Stage.Update(); err != nil {
		return err
	}
	if inpututil.IsMouseButtonJustPressed(gpu.MouseButtonRight) {
		x, y := gpu.CursorPosition()
		if g.app.PasteConsoleAt(float64(x), float64(y)) {
			g.Invalidate()
		}
	}
	if inpututil.IsKeyJustPressed(gpu.KeyGraveAccent) {
		g.app.ToggleConsole()
		g.Invalidate()
	}
	return nil
}

// shownDemo is what the launcher drives: the components gallery or one of the studies.
type shownDemo interface {
	View() *fluidui.UI
	Tick() bool
	Close()
	SetThemeState(dark bool)
	SetOnTheme(changed func(dark bool))
	ToggleConsole()
	PasteConsoleAt(x, y float64) bool
}

// shown and shownGallery keep a failed build a nil shownDemo, not a nil pointer in one.
func shown(d *fluiduidemo.Demo, err error) (shownDemo, error) {
	if err != nil {
		return nil, err
	}
	return d, nil
}

func shownGallery(d *components.Demo, err error) (shownDemo, error) {
	if err != nil {
		return nil, err
	}
	return d, nil
}
