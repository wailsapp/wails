//go:build js && wasm

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"sync/atomic"
	"syscall/js"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/assets/cjk"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	components "github.com/wailsapp/wails/v3/internal/templates/fluid-components/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		js.Global().Call("fluiduiFailed", err.Error())
	}
}

func run() error {
	query := js.Global().Get("URLSearchParams").New(js.Global().Get("location").Get("search"))
	value := func(name string) string {
		v := query.Call("get", name)
		if v.IsNull() {
			return ""
		}
		return v.String()
	}
	dark := js.Global().Call("matchMedia", "(prefers-color-scheme: dark)").Get("matches").Bool()
	if theme := value("theme"); theme != "" {
		dark = theme == "dark"
	}
	var app shownDemo
	switch view := value("view"); view {
	case "", "gallery":
		d, err := components.New(dark)
		if err != nil {
			return err
		}
		app = d
	case "workspace", "controls", "dynamic", "transitions", "morphs":
		d, err := fluiduidemo.NewStudy(dark, view)
		if err != nil {
			return err
		}
		app = d
	default:
		return fmt.Errorf("unknown demo view %q", view)
	}
	defer app.Close()
	app.View().ReducedMotion, _ = stage.SystemReducedMotion()
	font, err := assets.Fonts.ReadFile("Inter.ttf")
	if err != nil {
		return err
	}
	themeFor := func(dark bool) fluidui.Theme {
		if dark {
			return borealis.Dark()
		}
		return borealis.Light()
	}
	surface := &demosurface.Surface{Theme: themeFor(dark), Options: gpudraw.Options{
		FontData: font,
	}}
	width, height := max(320, js.Global().Get("innerWidth").Int()), max(240, js.Global().Get("innerHeight").Int())
	renderer, err := surface.Resize(width, height, stage.DefaultRenderScale())
	if err != nil {
		return err
	}
	// CJK text renders with the primary and system fonts until the optional CJK
	// font arrives; then the renderer is rebuilt with it and the UI laid out again.
	// ?cjkfont=URL serves the font from elsewhere (it must be the pinned file);
	// ?cjkfont=off never loads it.
	var cjkFont atomic.Pointer[[]byte]
	cjkURL := cjk.URL
	if v := value("cjkfont"); v != "" {
		cjkURL = v
	}
	var game *stage.Stage
	cjkStarted := false
	tick := func() bool {
		if data := cjkFont.Swap(nil); data != nil {
			log.Printf("CJK fallback font loaded (%d bytes)", len(*data))
			surface.Options.FallbackFontData = []gpudraw.FontData{{Bytes: *data}}
			surface.Rebuild()
			game.RebuildRenderer()
		}
		return app.Tick()
	}
	game = &stage.Stage{UI: app.View(), Renderer: renderer, Width: width, Height: height, OnDemand: true,
		Tick: tick, GPUFrame: func() *gpu.Image { return surface.Backend.Image() }, ResizeRendererWithScale: surface.Resize}
	defer game.Close()
	game.Preferences = stage.FollowSystemPreferences(borealis.Light(), borealis.Dark(), fluidui.PreferenceAll)
	if value("theme") != "" {
		game.Preferences.Fields &^= fluidui.PreferenceColorScheme
	}
	game.Preferences.OnChange = func(_ fluidui.SystemPreferences, theme fluidui.Theme) { app.SetThemeState(theme.Dark) }
	app.SetOnTheme(func(dark bool) {
		if err := game.SetTheme(themeFor(dark)); err != nil {
			log.Print(err)
		}
	})
	app.View().MeasureWidget, app.View().MeasureTextBaseline = renderer.MeasureWidget, renderer.MeasureTextBaseline
	if err := app.View().Layout(fluidui.Rect{W: float64(width), H: float64(height)}); err != nil {
		return err
	}
	if section := value("section"); section != "" && (value("view") == "" || value("view") == "gallery") {
		g, ok := app.(*components.Demo)
		if !ok {
			return fmt.Errorf("section is for the gallery")
		}
		if err := g.ShowGallerySection(section); err != nil {
			return err
		}
	}
	if value("test") == "1" {
		var snapshot string
		inspect := js.FuncOf(func(js.Value, []js.Value) any {
			return snapshot
		})
		defer inspect.Release()
		js.Global().Set("fluiduiInspect", inspect)
		// Capture on the UI goroutine. The browser probe only reads this copy.
		game.FrameObserver = func(frame stage.FrameMetrics) {
			if !frame.Repainted && snapshot != "" {
				return
			}
			anchor, caret, _ := app.View().Selection(app.View().Focused())
			data, _ := json.Marshal(struct {
				Widgets            []fluidui.WidgetInfo `json:"widgets"`
				Dark               bool                 `json:"dark"`
				ReducedMotion      bool                 `json:"reducedMotion"`
				Selection          [2]int               `json:"selection"`
				GraphicsGeneration uint64               `json:"graphicsGeneration"`
			}{app.View().Inspect(), game.Renderer.Theme.Dark, app.View().ReducedMotion, [2]int{anchor, caret}, gpu.GraphicsContextGeneration()})
			snapshot = string(data)
			js.Global().Call("fluiduiReady")
		}
	} else {
		game.FrameObserver = func(stage.FrameMetrics) { js.Global().Call("fluiduiReady") }
	}
	// Start the download after the first frame, so it never delays it.
	observer := game.FrameObserver
	game.FrameObserver = func(frame stage.FrameMetrics) {
		observer(frame)
		if !cjkStarted && cjkURL != "off" {
			cjkStarted = true
			cjk.Fetch(cjkURL, func(data []byte, err error) {
				if err != nil {
					log.Printf("CJK fallback font unavailable: %v", err)
					return
				}
				cjkFont.Store(&data)
			})
		}
	}
	gpu.SetWindowSize(width, height)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeEnabled)
	stage.SyncToDisplay()
	return gpu.RunGame(game)
}

// shownDemo is what the page drives: the components gallery or one of the studies.
type shownDemo interface {
	View() *fluidui.UI
	Tick() bool
	Close()
	SetThemeState(dark bool)
	SetOnTheme(changed func(dark bool))
}
